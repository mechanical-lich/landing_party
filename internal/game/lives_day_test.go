package game

import (
	"testing"
	"time"

	"github.com/mechanical-lich/landing_party/internal/combat"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/world"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// shipTicks runs the world n frames with the ship in the background, the
// campaign clock with it.
func shipTicks(wm *WorldManager, n int) {
	for i := 0; i < n; i++ {
		wm.TickBackground(nil)
	}
}

// setHour puts the campaign clock at hour h of today.
func setHour(wm *WorldManager, h int) {
	wm.Campaign.StarTick = lives.TickOfHour(h) + 1
}

// Every person aboard holds a job of the data, chosen by themselves, and has
// a mood; the starting crew are not all one job.
func TestLivesJobsChosen(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	setHour(wm, 9)
	shipTicks(wm, 30)
	jobs := map[string]int{}
	for _, e := range soleShip(wm).colonists() {
		l := components.LifeOf(e)
		if l.Job == "" || lives.Get().Job(l.Job) == nil || l.JobSetBy != "" {
			t.Fatalf("%s: job %q set by %q", colonistName(e), l.Job, l.JobSetBy)
		}
		if l.Mood <= 0 || l.Mood > 100 {
			t.Errorf("%s: mood %d", colonistName(e), l.Mood)
		}
		jobs[l.Job]++
	}
	if jobs["cook"] > 0 || jobs["researcher"] > 0 || jobs["minder"] > 0 {
		t.Errorf("a job with no workplace aboard was taken: %v", jobs)
	}
	t.Logf("jobs aboard: %v", jobs)
}

// Work waits for its worker: a dig order is not taken by labourers, and is
// taken once someone is made a miner; off shift a miner does not take it.
func TestLivesWorkWaitsForItsJob(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	crew := soleShip(wm).colonists()
	for _, e := range crew {
		workerai.SetJob(e, "labourer")
	}
	s := settlement.Settlements[soleShip(wm).name()]
	// The rubble between the start room and the room above it.
	x, y, z := rubbleNear(t, ms)
	dig := &task.Task{Action: task_requests.DigAction, X: x, Y: y, Z: z,
		Data: task_requests.DigRequest{X: x, Y: y, Z: z, Required: 30}}
	s.Tasks.AddTask(dig)
	setHour(wm, 10)
	shipTicks(wm, 200)
	if dig.InProgress || dig.Completed {
		t.Fatal("a labourer took a dig order")
	}
	// Off shift, a miner leaves it.
	setHour(wm, 20)
	workerai.SetJob(crew[0], "miner")
	shipTicks(wm, 60)
	if dig.InProgress || dig.Completed {
		t.Fatalf("a miner dug off shift (phase %s)", workerai.PhaseOf(crew[0]))
	}
	setHour(wm, 9)
	shipTicks(wm, 30)
	wc := crew[0].GetComponent(components.Worker).(*components.WorkerComponent)
	for i := 0; i < 2000 && !dig.Completed && wc.CurrentTask != dig; i++ {
		shipTicks(wm, 1)
	}
	if !dig.Completed && wc.CurrentTask != dig {
		t.Fatalf("the miner did not take the dig order on shift (phase %s, task %+v)", workerai.PhaseOf(crew[0]), wc.CurrentTask)
	}
}

// rubbleNear is a rubble-blocked doorway of the ship's start room.
func rubbleNear(t *testing.T, ms *MainState) (int, int, int) {
	t.Helper()
	// The nearest to the start room's centre: one of its side doorways (the
	// one up to the crew's pods is open, ftl_travel_plan.md stage 1).
	hx, hy, _ := ship.HullCenter()
	bx, by, best := 0, 0, -1
	for y := 30; y < 70; y++ {
		for x := 30; x < 70; x++ {
			tile := ms.level.GetTilePtr(x, y, 0)
			if tile != nil && !tile.Middle.IsEmpty() && worldTileName(tile.Middle.Type) == "rubble_pile" {
				if d := absI(x-hx) + absI(y-hy); best < 0 || d < best {
					bx, by, best = x, y, d
				}
			}
		}
	}
	if best < 0 {
		t.Fatal("no rubble aboard")
	}
	return bx, by, 0
}

// The day: at a sleeping hour the tired go to bed or the floor; at a free
// hour nobody works; a day aboard with no seat is a night with no free
// time, a mood.
func TestLivesDayPhases(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	crew := soleShip(wm).colonists()
	setHour(wm, 9)
	shipTicks(wm, 30)
	for _, e := range crew {
		e.GetComponent(components.Needs).(*components.NeedsComponent).Exhaustion = 0 // rested: free time is spent awake, bedtime still sends them to bed
	}
	// Each person's own bedtime (shifts differ): put the clock there.
	e := crew[0]
	l := components.LifeOf(e)
	sh, _ := lives.ShiftOf(colonistName(e), l)
	bed := lives.Bedtime(sh)
	free := sh.End
	setHour(wm, free)
	shipTicks(wm, 25)
	if p := workerai.PhaseOf(e); p != lives.PhaseFree {
		t.Fatalf("at %d: %s", free, p)
	}
	if wc := e.GetComponent(components.Worker).(*components.WorkerComponent); wc.CurrentTask != nil && wc.CurrentTask.Action != task_requests.MoveHereAction &&
		wc.CurrentTask.Action != task_requests.SleepAction && wc.CurrentTask.Action != task_requests.PassoutAction {
		t.Errorf("working in free time: %s", wc.CurrentTask.Action) // resting when tired is allowed
	}
	setHour(wm, bed)
	wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
	resting := func() bool {
		return wc.CurrentTask != nil && (wc.CurrentTask.Action == task_requests.SleepAction || wc.CurrentTask.Action == task_requests.PassoutAction)
	}
	for i := 0; i < 60 && !resting(); i++ {
		shipTicks(wm, 1)
	}
	if !resting() {
		t.Fatalf("at bedtime %d: task %+v", bed, wc.CurrentTask)
	}
	if !lives.HasMood(l, lives.MoodNoFreeTime) {
		t.Errorf("no seat aboard, yet no 'no free time': %+v", l.Moods)
	}
}

// Mood: a reason lifts or lowers it and expires; work speed follows it.
func TestLivesMoodReasons(t *testing.T) {
	l := &components.LifeComponent{Traits: []string{"cheerful"}}
	lives.RecomputeMood(l, 0)
	if l.Mood != 55 {
		t.Fatalf("cheerful base: %d", l.Mood)
	}
	lives.AddMood(l, lives.MoodSawDeath, 100)
	if l.Mood != 40 {
		t.Errorf("after a death: %d", l.Mood)
	}
	lives.RecomputeMood(l, 100+3*lives.TicksPerDay) // saw_death lasts three days
	if l.Mood != 55 || len(l.Moods) != 0 {
		t.Errorf("after it passed: %d %v", l.Mood, l.Moods)
	}
	if m := lives.WorkMult(0); m < 0.79 || m > 0.81 {
		t.Errorf("work at 0: %v", m)
	}
	if m := lives.WorkMult(50); m != 1 {
		t.Errorf("work at 50: %v", m)
	}
	if m := lives.WorkMult(100); m < 1.09 || m > 1.11 {
		t.Errorf("work at 100: %v", m)
	}
}

// A cook on shift with a stove keeps a meal cooking while the stock is
// short; a seat gives free time its mood; a meal at a table is a mood.
func TestLivesCookSeatTable(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	cx, cy, cz := shipHullCenter()
	place := func(bp string, dx, dy int) *ecs.Entity {
		e := placeEntity(t, ms, bp, cx+dx, cy+dy, cz)
		return e
	}
	// Corners of the start room that block no bunk, doorway or path.
	place("stove", 2, 1)
	place("bench", -3, 2)
	place("dining_table", 2, 2)
	crew := soleShip(wm).colonists()
	cook := crew[0]
	workerai.SetJob(cook, "cook")
	setHour(wm, 10)
	shipTicks(wm, 400)
	s := settlement.Settlements[soleShip(wm).name()]
	cooking := false
	for _, tk := range s.Tasks.GetTasks() {
		if cr, ok := tk.Data.(task_requests.CraftRequest); ok && cr.RecipeID == "cook_meal" {
			cooking = true
		}
	}
	if !cooking {
		for _, e := range crew {
			if wc := e.GetComponent(components.Worker).(*components.WorkerComponent); wc.CurrentTask != nil {
				if cr, ok := wc.CurrentTask.Data.(task_requests.CraftRequest); ok && cr.RecipeID == "cook_meal" {
					cooking = true
				}
			}
		}
	}
	if !cooking {
		t.Error("the cook queued no meal")
	}
	// Free time at the bench.
	e := crew[1]
	l := components.LifeOf(e)
	sh, _ := lives.ShiftOf(colonistName(e), l)
	setHour(wm, sh.End)
	shipTicks(wm, lives.Get().Day.FreeTurns*10+300) // a turn every 10 ticks, and the walk to the bench
	if !lives.HasMood(l, lives.MoodFreeTime) {
		t.Errorf("no free time had at the bench: %+v (phase %s)", l.Moods, workerai.PhaseOf(e))
	}
	// Hungry, with a ration in the bag and a table near: eats at the table.
	setHour(wm, sh.Start)
	nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
	nc.Hunger = nc.HungerThreshold + 5
	// The table's corner is reached along the room's open front row (the
	// bunks and the stove close it from above): start them there, as the
	// crew this test was written with happened to be, so whose free time
	// ended where does not decide it. Placed on the level (a position set
	// alone leaves the level's index where they were: a passer-by then
	// swapped them out of the row), on its first free tile from cx-2.
	for x := cx - 2; x < cx+2; x++ {
		if ms.level.GetSolidEntityAt(x, cy+2, cz) == nil {
			ms.level.PlaceEntity(x, cy+2, cz, e)
			break
		}
	}
	for i := 0; i < 3000 && !lives.HasMood(l, lives.MoodAteAtTable); i++ {
		shipTicks(wm, 1)
	}
	if !lives.HasMood(l, lives.MoodAteAtTable) {
		t.Errorf("did not eat at the table: %+v hunger %d", l.Moods, nc.Hunger)
	}
}

// Drafted: the day is set aside, a non-guard takes a mood hit and aims
// worse; standing down restores it.
func TestLivesDraft(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	e := soleShip(wm).colonists()[0]
	workerai.SetJob(e, "labourer")
	l := components.LifeOf(e)
	setDrafted(e, true)
	if !l.Drafted || !lives.HasMood(l, lives.MoodDrafted) {
		t.Fatalf("drafted %v moods %+v", l.Drafted, l.Moods)
	}
	setHour(wm, 2) // a sleeping hour: drafted people do not sleep it
	shipTicks(wm, 30)
	if wc := e.GetComponent(components.Worker).(*components.WorkerComponent); wc.CurrentTask != nil &&
		wc.CurrentTask.Action == task_requests.SleepAction {
		t.Error("a drafted person went to bed")
	}
	sc := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
	dex := sc.Dex
	restore := combatDraftedAim(e)
	if sc.Dex != dex-4 {
		t.Errorf("drafted aim: dex %d, was %d", sc.Dex, dex)
	}
	restore()
	if sc.Dex != dex {
		t.Errorf("aim not restored: %d", sc.Dex)
	}
	setDrafted(e, false)
	if l.Drafted {
		t.Error("still drafted")
	}
}

func worldTileName(typ int) string { return world.TileDefinitions[typ].Name }

func shipHullCenter() (int, int, int) { return ship.HullCenter() }

// placeEntity puts a blueprint's entity on the level at a free tile near
// (x, y, z).
func placeEntity(t *testing.T, ms *MainState, bp string, x, y, z int) *ecs.Entity {
	t.Helper()
	x, y, z = freeLandingTile(ms.level, x, y, z)
	e, err := factory.Create(bp, x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	ms.level.AddEntity(e)
	return e
}

func combatDraftedAim(e *ecs.Entity) func() { return combat.DraftedAim(e) }

// The day's cost: a ship of 30 people (the crew and every sleeper woken)
// stepped for two days, timed with and without the day (lives.Now nil).
// Logged, not asserted (timing varies by machine); the stage report quotes it.
func TestLivesDayCost(t *testing.T) {
	if testing.Short() {
		t.Skip("timing")
	}
	_, wm := livesExpedition(t, 5)
	runShip(wm.Campaign).RosterCap = 0
	for _, p := range soleShip(wm).pods() {
		if components.StasisPodOf(p).Sleeper == nil {
			continue
		}
		if _, err := wm.WakeSleeper(p); err != nil {
			t.Fatal(err)
		}
	}
	n := len(soleShip(wm).colonists())
	const ticks = 1500
	start := time.Now()
	shipTicks(wm, ticks)
	with := time.Since(start)
	clock := lives.Now
	lives.Now = nil
	start = time.Now()
	shipTicks(wm, ticks)
	without := time.Since(start)
	lives.Now = clock
	t.Logf("%d people, %d ticks: with the day %v (%v a tick), without %v (%v a tick)",
		n, ticks, with, with/ticks, without, without/ticks)
}

// Off shift, what a person carries is put away before free time and sleep
// (day length plan, after the owner's review): a crafter's made metal
// reaches the hold that evening, not the next morning.
func TestLivesStoreCarriedOffShift(t *testing.T) {
	for _, phase := range []string{"free", "sleep"} {
		t.Run(phase, func(t *testing.T) {
			_, wm := livesExpedition(t, 5)
			e := soleShip(wm).colonists()[0]
			workerai.SetJob(e, "crafter")
			metal, err := factory.Create("metal", 0, 0, 0)
			if err != nil {
				t.Fatal(err)
			}
			metal.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 2
			bagOf(e).Bag = append(bagOf(e).Bag, metal)
			held := holdCount(wm, "metal")
			l := components.LifeOf(e)
			sh, _ := lives.ShiftOf(colonistName(e), l)
			h := sh.End // free time begins
			if phase == "sleep" {
				h = (sh.Start + 23) % 24 // the hour before the shift: asleep
			}
			setHour(wm, h)
			shipTicks(wm, 2)
			if got := workerai.PhaseOf(e).String(); got != map[string]string{"free": "free time", "sleep": "sleeping hours"}[phase] {
				t.Fatalf("phase %q at hour %d", got, h)
			}
			for i := 0; i < 1500 && holdCount(wm, "metal") < held+2; i++ {
				shipTicks(wm, 1)
			}
			if got := holdCount(wm, "metal"); got != held+2 {
				t.Errorf("hold metal %d, want %d: the carried metal was not put away off shift", got, held+2)
			}
		})
	}
}
