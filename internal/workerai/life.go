package workerai

import (
	"slices"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Colonist lives, stage 1: a job and a day (docs/developer/lives.md). Only a
// worker with a Life lives by it, and only while the campaign clock runs
// (lives.Now); everyone else works as before.

// Rest sends a worker to its best rest (bed, bag, the floor): the needs
// system's, which sets it (it imports this package).
var Rest func(level *world.Level, entity *ecs.Entity)

// lifeIdleReconsider is how long a person on shift stands idle with work
// queued that their job does not take before they reconsider their job.
const lifeIdleReconsider = 60

// lifeOf is e's Life when the day applies to it: a person, with a clock.
func lifeOf(e *ecs.Entity) *components.LifeComponent {
	if !lives.Active() {
		return nil
	}
	return components.LifeOf(e)
}

// personName is e's own name.
func personName(e *ecs.Entity) string {
	if e.HasComponent(rlcomponents.Description) {
		return e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
	}
	return ""
}

// PhaseOf is where e is in its day now (PhaseNone for anyone without one).
func PhaseOf(e *ecs.Entity) lives.Phase {
	l := lifeOf(e)
	if l == nil {
		return lives.PhaseNone
	}
	return lives.PhaseAt(personName(e), l, lives.HourNow())
}

// recipeIsFood reports whether a recipe makes food (the cook's, not the
// crafter's), by its output blueprint.
var foodOutputs = map[string]bool{}

func recipeIsFood(recipeID string) bool {
	r, ok := getRecipe(recipeID)
	if !ok {
		return false
	}
	if v, seen := foodOutputs[r.Output]; seen {
		return v
	}
	food := false
	if e, err := createEntity(r.Output); err == nil && e != nil {
		food = e.HasComponent(rlcomponents.Food)
	}
	foodOutputs[r.Output] = food
	return food
}

// taskIsFood reports whether t is a craft of food.
func taskIsFood(t *task.Task) bool {
	if t.Action != task_requests.CraftAction {
		return false
	}
	switch cr := t.Data.(type) {
	case task_requests.CraftRequest:
		return recipeIsFood(cr.RecipeID)
	case *task_requests.CraftRequest:
		return recipeIsFood(cr.RecipeID)
	}
	return false
}

// taskStation is a craft task's station ("" for anything else).
func taskStation(t *task.Task) string {
	if t.Action != task_requests.CraftAction {
		return ""
	}
	id := ""
	switch cr := t.Data.(type) {
	case task_requests.CraftRequest:
		id = cr.RecipeID
	case *task_requests.CraftRequest:
		id = cr.RecipeID
	}
	if r, ok := getRecipe(id); ok {
		return r.Station
	}
	return ""
}

// TaskStation is the crafting station a craft task is worked at ("" for
// any other task).
func TaskStation(t *task.Task) string { return taskStation(t) }

// Unpowered, when set, reports a task whose workstation has no power (the
// damaged opening aboard, expedition_setup_plan.md stage 0): nobody takes
// it until the power is back.
var Unpowered func(level *world.Level, t *task.Task) bool

// jobTakesTask reports whether job j takes queue task t.
func jobTakesTask(j *lives.Job, t *task.Task) bool {
	return j.Takes(string(t.Action), taskIsFood(t), taskStation(t))
}

// JobsTaking is the ids of the jobs whose work queue task t is, in the
// data's order: none for a ground click (anyone takes it) or work no job
// names. It reads only; the hover's "nobody here is a Miner" names them.
func JobsTaking(t *task.Task) []string {
	if t == nil || task_requests.PlayerSent(t.Action) {
		return nil
	}
	var out []string
	d := lives.Get()
	for i := range d.Jobs {
		if jobTakesTask(&d.Jobs[i], t) {
			out = append(out, d.Jobs[i].ID)
		}
	}
	return out
}

// jobTakes reports whether a person with l takes queue task t now: the
// player's own clicks always; a drafted person attacks; else only what the
// job takes.
func jobTakes(level *world.Level, l *components.LifeComponent, t *task.Task) bool {
	return jobTakesAs(effectiveJob(level, l), l, t)
}

// jobTakesAs is jobTakes with the person's job on the level given (j).
func jobTakesAs(j *lives.Job, l *components.LifeComponent, t *task.Task) bool {
	if task_requests.PlayerSent(t.Action) {
		return true
	}
	if l.Drafted {
		return t.Action == task_requests.AttackAction
	}
	if j == nil {
		return false
	}
	return jobTakesTask(j, t)
}

// lifeTaskFilter is pickAffordableTask's filter for a person (nil for
// anyone else: every task the allowed actions let through).
// Shunned, when set, reports a tile nobody will work at: near a thing an
// FTL hop left aboard, not on it (the order to destroy it is taken).
var Shunned func(level *world.Level, x, y, z int) bool

func lifeTaskFilter(level *world.Level, entity *ecs.Entity) func(*task.Task) bool {
	l := lifeOf(entity)
	if l == nil {
		return nil
	}
	foes := feudPositions(level, entity, l)
	reach := lives.Get().Friction.FeudReach
	j := effectiveJob(level, l) // a post job off its ship labours (ship stations, stage 2a)
	return func(t *task.Task) bool {
		if !jobTakesAs(j, l, t) {
			return false
		}
		if Shunned != nil && Shunned(level, t.X, t.Y, t.Z) { // a room nobody will work in (FTL plan, stage 5)
			return false
		}
		for _, p := range foes { // a feud: never a task beside the other's
			if p[2] == t.Z && abs(p[0]-t.X) <= reach && abs(p[1]-t.Y) <= reach {
				return false
			}
		}
		return true
	}
}

// feudPositions is where the people l feuds with are working (their
// task's tile) or standing, on the level.
func feudPositions(level *world.Level, entity *ecs.Entity, l *components.LifeComponent) [][3]int {
	if len(l.Ties) == 0 || level == nil {
		return nil
	}
	var out [][3]int
	for _, o := range level.Entities {
		if o == entity || components.LifeOf(o) == nil || !lives.Feuding(l, components.EnsureStableID(o)) {
			continue
		}
		if wc, ok := o.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.CurrentTask != nil && !wc.CurrentTask.Completed {
			out = append(out, [3]int{wc.CurrentTask.X, wc.CurrentTask.Y, wc.CurrentTask.Z})
		} else if pc, ok := o.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent); ok {
			out = append(out, [3]int{pc.GetX(), pc.GetY(), pc.GetZ()})
		}
	}
	return out
}

// lifeIdle is the day's say over an idle person: true when it kept them from
// queue work this turn (off shift: bed, a seat, or standing), false when they
// may take work (on shift, drafted, or no day at all).
func lifeIdle(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) bool {
	l := lifeOf(entity)
	if l == nil || l.Drafted {
		return false
	}
	if KeepsToBed(level, entity) {
		sickIdle(level, entity, wc, aiMemory, l) // too sick to work (wounds stage 3)
		return true
	}
	now := lives.Now()
	if l.Withdrawn > now {
		return true // keeping to themselves (stage 3): no work
	}
	phase := lives.PhaseAt(personName(entity), l, lives.HourNow())
	if phase != lives.PhaseSleep && !IsDown(entity) {
		// Wounds stage 1: a Medic on shift does their rounds; with no Medic at
		// work, anyone awake and free carries the downed to a bed.
		if sc, ok := entity.GetComponent(components.Settlement).(*components.SettlementComponent); ok {
			if phase == lives.PhaseWork && l.WorkingJob() == MedicJob {
				medicRounds(level, entity, sc.Name)
				return true
			}
			if carryWithoutMedic(level, entity, sc.Name) {
				return true
			}
		}
	}
	if phase == lives.PhaseSleep || phase == lives.PhaseFree {
		// Off shift, what they carry is put away first (a crafter's made
		// metal, a forager's fibre), so the colony can use it, or the player
		// beam it up, before morning (day length plan, after the owner's
		// review). On shift the idle state does the same.
		if sc, ok := entity.GetComponent(components.Settlement).(*components.SettlementComponent); ok &&
			startReturningMaterials(level, entity, wc, aiMemory, sc.Name) {
			return true
		}
	}
	switch phase {
	case lives.PhaseSleep:
		if Rest != nil {
			Rest(level, entity) // bedtime: to bed (or the floor) until the shift
		}
		return true
	case lives.PhaseFree:
		spendFreeTime(level, entity, l, now)
		return true
	}
	if l.WorkingJob() == "minder" {
		mindYoung(level, entity) // a minder on shift stays by the young (stage 4)
		return true
	}
	return false
}

// spendFreeTime walks a person to the nearest seat (a bench, a table) and,
// beside it, counts their free time: enough of it is a mood, with company
// or solitude by their traits. With no seat they stand where they are.
func spendFreeTime(level *world.Level, entity *ecs.Entity, l *components.LifeComponent, now int) {
	if l.FreeDay == 0 {
		l.FreeDay, l.FreeTicks, l.SeatsOut = 1, 0, nil // this evening's free time begins
	}
	talk(level, entity, l, now)
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	seat := nearestSeat(level, entity, l, pc.GetX(), pc.GetY(), pc.GetZ())
	if seat == nil {
		return
	}
	spc := seat.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), spc.GetX(), spc.GetY(), spc.GetZ(), 1, 1, 0) {
		moved, found := MoveTowardsTarget(level, entity, spc.GetX(), spc.GetY(), spc.GetZ())
		steps := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).CurrentSteps
		if found && !moved && len(steps) == 0 {
			// The first step was refused and the path dropped with it (a wall
			// beside them on the only route found): see where it ran.
			steps = pathTo(level, entity, spc.GetX(), spc.GetY(), spc.GetZ())
		}
		if !found || fspath.CrossesSolid(level, steps) {
			// No way there without digging (behind rubble, a sealed door):
			// passed over until bedtime, so the next seat is tried, or none.
			l.SeatsOut = append(l.SeatsOut, [3]int{spc.GetX(), spc.GetY(), spc.GetZ()})
			return
		}
		if moved {
			return
		}
		if !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), spc.GetX(), spc.GetY(), spc.GetZ(), 2, 2, 0) {
			return // cannot get there: no free time at a seat
		}
	}
	l.FreeTicks++
	if l.FreeTicks != lives.Get().Day.FreeTurns {
		return
	}
	lives.AddMood(l, lives.MoodFreeTime, now)
	lives.DropMood(l, lives.MoodNoFreeTime, now)
	noteSeat(level, seat, l, now) // the rec room, the small comforts (ship stations stage 1)
	emotes.Set(entity, emotes.FaceHappy, 5, 1)
	if friendNear(level, entity, l) {
		lives.AddMood(l, lives.MoodFriendNear, now)
	}
	if v, ok := lives.TraitMood(l, lives.MoodCompany); ok && v != 0 {
		others := personsNear(level, entity, 3)
		r := lives.Get().Mood.Reasons
		switch {
		case others > 0 && v > 0:
			lives.AddMoodValue(l, lives.MoodCompany, v, r[lives.MoodCompany].Ticks, now)
		case others > 0 && v < 0:
			lives.AddMoodValue(l, lives.MoodSolitude, v, r[lives.MoodSolitude].Ticks, now)
		}
	}
}

// pathTo is the path a walker would plan from where it stands to x,y,z
// (nil if none), without taking it.
func pathTo(level *world.Level, entity *ecs.Entity, x, y, z int) []int {
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	from, _ := level.GetTileAt(pc.GetX(), pc.GetY(), pc.GetZ()).(*world.Tile)
	to, _ := level.GetTileAt(x, y, z).(*world.Tile)
	if from == nil || to == nil {
		return nil
	}
	return fspath.GetPossiblePathForEntity(level, entity, from, to, nil)
}

// leisureKeeps reports whether free time keeps blocker where they stand
// against mover: nobody moves on someone beside a seat in their free time
// (the spot is theirs, as a station is a worker's); and someone out for
// their own free time (no task) moves nobody on within two of a seat, nor
// once they are within two of one themselves, where spendFreeTime counts
// their free time when they cannot get nearer. Newcomers to a bench with
// one free tile beside it once moved its sitter on, each in turn, and none
// had their free time (day length plan, after the owner's review).
func leisureKeeps(level *world.Level, mover, blocker *ecs.Entity) bool {
	if atLeisureWithin(level, blocker, 1) {
		return true
	}
	if wc, ok := mover.GetComponent(components.Worker).(*components.WorkerComponent); !ok || wc.CurrentTask != nil || PhaseOf(mover) != lives.PhaseFree {
		return false
	}
	return atLeisureWithin(level, mover, 2) || atLeisureWithin(level, blocker, 2)
}

// atLeisureWithin reports whether e is in their free time within reach of
// a seat.
func atLeisureWithin(level *world.Level, e *ecs.Entity, reach int) bool {
	if PhaseOf(e) != lives.PhaseFree {
		return false
	}
	pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return ok && nearestOf(level, lives.Get().Day.Seats, pc.GetX(), pc.GetY(), pc.GetZ(), reach) != nil
}

// personsNear counts the other people within r of e on its level.
func personsNear(level *world.Level, e *ecs.Entity, r int) int {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	n := 0
	for _, o := range level.Entities {
		if o == e || components.LifeOf(o) == nil || o.HasComponent(rlcomponents.Dead) || !o.HasComponent(rlcomponents.Position) {
			continue
		}
		opc := o.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if opc.GetZ() == pc.GetZ() && abs(opc.GetX()-pc.GetX()) <= r && abs(opc.GetY()-pc.GetY()) <= r {
			n++
		}
	}
	return n
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// nearestOf is the nearest entity of one of the blueprints on z within
// reach (Chebyshev), static or not.
func nearestOf(level *world.Level, blueprints []string, x, y, z, reach int) *ecs.Entity {
	if len(blueprints) == 0 {
		return nil
	}
	want := map[string]bool{}
	for _, b := range blueprints {
		want[b] = true
	}
	var best *ecs.Entity
	bestD := reach + 1
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if !want[e.Blueprint] || !e.HasComponent(rlcomponents.Position) || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if pc.GetZ() != z {
				continue
			}
			d := max(abs(pc.GetX()-x), abs(pc.GetY()-y))
			if d < bestD {
				best, bestD = e, d
			}
		}
	}
	return best
}

// TickLife is a person's turn of the day, before their state runs: their
// job (chosen at once if they have none, reconsidered at dawn unless the
// player set it), the hungry mood, a shift's start (wake) and end (put work
// down), and a guard's or a cook's own work on shift. Nothing for anyone
// without a day.
func TickLife(level *world.Level, entity *ecs.Entity) {
	l := lifeOf(entity)
	if l == nil || !entity.HasComponents(components.Worker, components.Settlement) {
		return
	}
	wc := entity.GetComponent(components.Worker).(*components.WorkerComponent)
	aiMemory, _ := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	sname := entity.GetComponent(components.Settlement).(*components.SettlementComponent).Name
	now := lives.Now()
	day, hour := now/lives.TicksPerDay, lives.HourNow()
	d := lives.Get()

	// Every third turn: expired reasons go, an enemy near is noted (events
	// recompute at once).
	wc.LifeTurns++
	chore := wc.LifeTurns%3 == 0
	if chore {
		lives.RecomputeMood(l, now)
		noteEnemyNear(level, entity, l, now)
		breakingPoint(level, entity, l, wc, now)
		changedPresence(level, entity, l)
	}

	// The job.
	busy := wc.CurrentTask != nil && !wc.CurrentTask.Completed // not mid-task: finish it in this job first
	if l.Job == "" || !jobHeld(level, l) ||
		(!busy && l.JobSetBy == "" && hour >= d.Day.Dawn && l.JobDay < day) ||
		(!busy && l.JobSetBy == "" && wc.IdleTicks >= lifeIdleReconsider) ||
		(!busy && l.JobSetBy == "" && chore && wc.MedicDay != day+1 && !IsDown(entity) && MedicWanted(level, sname)) ||
		(!busy && l.JobSetBy == "" && chore && wc.PostDay != day+1 && !IsDown(entity) && PostCall(level, sname)) {
		if MedicWanted(level, sname) {
			wc.MedicDay = day + 1 // the hurt want a Medic: rethink once today
		}
		if chore && PostCall(level, sname) {
			wc.PostDay = day + 1 // a ship's post wants someone: rethink once today (ship stations, stage 2a)
		}
		ChooseJob(level, entity, l, sname, day)
		wc.IdleTicks = 0
	}

	// Hunger is a mood while it lasts.
	if nc, ok := entity.GetComponent(components.Needs).(*components.NeedsComponent); ok {
		if nc.IsHungry() {
			if !lives.HasMood(l, lives.MoodHungry) {
				lives.AddMood(l, lives.MoodHungry, now)
			}
		} else if lives.HasMood(l, lives.MoodHungry) {
			lives.DropMood(l, lives.MoodHungry, now)
		}
	}

	phase := lives.PhaseAt(personName(entity), l, hour)
	if l.Drafted {
		phase = lives.PhaseWork
	}
	// A night with no free time at a seat is a mood, noted as sleep begins.
	if phase == lives.PhaseSleep && l.FreeDay != 0 {
		if l.FreeTicks < d.Day.FreeTurns {
			lives.AddMood(l, lives.MoodNoFreeTime, now)
		}
		l.FreeDay, l.FreeTicks, l.SeatsOut = 0, 0, nil // weighed
	}
	if phase == lives.PhaseSleep {
		wc.Post, wc.PostsOut = "", nil // off their post; tomorrow every post is tried again
	}
	keeps := KeepsToBed(level, entity) // too sick to work: in bed at any hour (wounds stage 3)
	t := wc.CurrentTask
	resting := t != nil && !t.Completed && (t.Action == task_requests.SleepAction || t.Action == task_requests.PassoutAction)
	if !resting {
		stepOffBed(level, entity) // awake on a bed's tile (swapped there past a sleeper): off it
	}
	switch {
	case phase != lives.PhaseSleep && resting && !keeps:
		// The shift starts (or free time does): up, once half rested.
		if nc, ok := entity.GetComponent(components.Needs).(*components.NeedsComponent); ok && nc.Exhaustion*2 <= nc.MaxExhaustion {
			WakeFromRest(level, entity, wc)
			if aiMemory != nil {
				aiMemory.State = "idle"
			}
		}
	case (phase != lives.PhaseWork || keeps) && t != nil && !t.Completed && !resting && t.Interruptible &&
		!task_requests.PlayerSent(t.Action):
		// The shift is over, or they are too sick: the work goes back to the queue.
		t.ReQueue()
		wc.CurrentTask = nil
		if aiMemory != nil {
			aiMemory.State = "idle"
		}
	}

	if phase != lives.PhaseWork || !chore || keeps {
		return
	}
	sharedWork(level, entity, l, wc)
	s := settlement.Settlements[sname]
	if s == nil {
		return
	}
	switch {
	case l.WorkingJob() == "guard" || l.Drafted:
		guardPatrol(level, s, d.Day.GuardRadius)
	case l.WorkingJob() == "cook":
		stockMeals(level, s)
	}
}

// personHash spreads people's 30-tick chores over the ticks.
func personHash(e *ecs.Entity) uint32 {
	var h uint32 = 2166136261
	for _, c := range personName(e) {
		h = (h ^ uint32(c)) * 16777619
	}
	return h
}

// jobOpen reports whether a job's workplace stands on the level (or it
// needs none).
func jobOpen(level *world.Level, j *lives.Job) bool {
	if len(j.Workplaces) == 0 {
		return true
	}
	want := map[string]bool{}
	for _, b := range j.Workplaces {
		want[b] = true
	}
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if want[e.Blueprint] && !e.HasComponent(rlcomponents.Dead) {
				return true
			}
		}
	}
	return false
}

// OpenJobs is the jobs open on the level, in data order.
func OpenJobs(level *world.Level) []*lives.Job {
	var out []*lives.Job
	d := lives.Get()
	for i := range d.Jobs {
		if jobOpen(level, &d.Jobs[i]) {
			out = append(out, &d.Jobs[i])
		}
	}
	return out
}

// JobHolders counts the people of a settlement on the level holding job,
// other than except.
func JobHolders(level *world.Level, sname, job string, except *ecs.Entity) int {
	n := 0
	for _, e := range level.Entities {
		if e == except || !components.IsColonyWorker(e, sname) {
			continue
		}
		if l := components.LifeOf(e); l != nil && l.Job == job {
			n++
		}
	}
	return n
}

// ChooseJob is a person's own choice of job, among the jobs open on their
// level and under their cap: aptitude (the job's stat), the traits it likes,
// the colony's queued work it takes, less those who already hold it, less a
// disliked job. Labourer (the default) always has a little draw.
func ChooseJob(level *world.Level, entity *ecs.Entity, l *components.LifeComponent, sname string, day int) {
	d := lives.Get()
	l.JobDay = day
	if isTeen(l) { // a teen labours until grown (decision 20)
		l.Job, l.JobSetBy = d.DefaultJob(), ""
		return
	}
	if l.JobSetBy != "" && jobHeld(level, l) {
		return
	}
	l.JobSetBy = ""
	var queue []*task.Task
	if s := settlement.Settlements[sname]; s != nil {
		queue = s.Tasks.GetTasks()
	}
	disliked := lives.Disliked(personName(entity), l.Age)
	best, bestScore := d.DefaultJob(), -1e9
	for _, j := range OpenJobs(level) {
		holders := JobHolders(level, sname, j.ID, entity)
		if lives.JobCap != nil {
			if c := lives.JobCap(j.ID); c > 0 && holders >= c {
				continue
			}
		}
		if postJob(j) && !postWanted(level, entity, j) {
			continue // a ship's post draws nobody while it wants nobody, or out of reach (ship stations, stage 2a)
		}
		if otherShiftEmpty(level, sname, j, entity) {
			continue // the empty shift is filled first (ship stations, stage 2b)
		}
		if j.ID == "minder" { // minding needs someone to mind (stage 4)
			n := youngOn(level)
			if n == 0 {
				continue
			}
		}
		score := aptitude(entity, j.Stat)
		if j.ID == "minder" {
			score += float64(min(youngOn(level), 6))
		}
		if postJob(j) && holders == 0 {
			// A post that wants someone and has nobody counts as work
			// waiting, as much as a job's queue can (ship stations, stage 2a).
			score += 6 + 5
		}
		if j.ID == MedicJob { // wounds stage 1: the hurt are the Medic's work
			if n := woundedOn(level, sname); n > 0 {
				score += float64(min(2*n, 6))
				if holders == 0 {
					score += 5
				}
			}
		}
		for _, tid := range j.Traits {
			for _, have := range l.Traits {
				if have == tid {
					score += 3
				}
			}
		}
		demand := 0
		for _, t := range queue {
			if t.Completed || t.InProgress {
				continue
			}
			if jobTakesTask(j, t) {
				demand++
			}
		}
		score += float64(min(demand, 6)) - 2*float64(holders)
		if demand > 0 && holders == 0 {
			score += 5 // work waiting and nobody in the job: someone should notice it
		}
		if j.Default {
			score += 1
		} else if demand == 0 && len(j.Actions) > 0 && !j.Keep {
			score -= 2 // nothing queued for it
		}
		if j.ID == disliked {
			score -= 4
		}
		if score > bestScore {
			best, bestScore = j.ID, score
		}
	}
	l.Job = best
	now := lives.Now()
	if best == disliked {
		lives.AddMood(l, lives.MoodDislikedJob, now)
	} else {
		lives.DropMood(l, lives.MoodDislikedJob, now)
	}
}

// SetJob is the player's choice of job for a person ("" gives the choice back
// to them).
func SetJob(entity *ecs.Entity, job string) {
	l := components.LifeOf(entity)
	if l == nil {
		return
	}
	now := 0
	if lives.Now != nil {
		now = lives.Now()
	}
	if job == "" {
		l.JobSetBy = ""
		l.JobDay = -1 // choose again at once
		return
	}
	if lives.Get().Job(job) == nil || (isTeen(l) && job != lives.Get().DefaultJob()) {
		return // a teen labours until grown
	}
	l.Job, l.JobSetBy = job, "player"
	if job == lives.Disliked(personName(entity), l.Age) {
		lives.AddMood(l, lives.MoodDislikedJob, now)
	} else {
		lives.DropMood(l, lives.MoodDislikedJob, now)
	}
	if wc, ok := entity.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.CurrentTask != nil &&
		!wc.CurrentTask.Completed && wc.CurrentTask.Interruptible {
		wc.CurrentTask.ReQueue()
		wc.CurrentTask = nil
	}
}

// aptitude is how a stat suits a job: half a point a point above 10.
func aptitude(e *ecs.Entity, stat string) float64 {
	if stat == "" || !e.HasComponent(rlcomponents.Stats) {
		return 0
	}
	sc := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
	v := 10
	switch stat {
	case "Str":
		v = sc.Str
	case "Dex":
		v = sc.Dex
	case "Int":
		v = sc.Int
	case "Con":
		v = sc.Con
	}
	return float64(v-10) / 2
}

// guardPatrol queues an attack on every hostile within radius of the
// colony's centre that no queued attack names yet (the player's guard rung).
func guardPatrol(level *world.Level, s *settlement.Settlement, radius int) {
	named := map[*ecs.Entity]bool{}
	for _, t := range s.Tasks.GetTasks() {
		if t.Action == task_requests.AttackAction && !t.Completed {
			if e, ok := t.Data.(*ecs.Entity); ok {
				named[e] = true
			}
		}
		if t.Action == task_requests.CatchAction && !t.Completed { // to be caught alive (farming stage 3)
			if r, ok := t.Data.(*task_requests.AnimalRequest); ok && r.Animal != nil {
				named[r.Animal] = true
			}
		}
	}
	for _, e := range level.Entities {
		if named[e] || e.HasComponent(rlcomponents.Dead) || !components.IsDefaultAttackTarget(e) || !e.HasComponent(rlcomponents.Position) {
			continue
		}
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if pc.GetZ() != s.CenterZ || abs(pc.GetX()-s.CenterX) > radius || abs(pc.GetY()-s.CenterY) > radius {
			continue
		}
		s.Tasks.AddTask(&task.Task{Action: task_requests.AttackAction, Data: e, X: pc.GetX(), Y: pc.GetY(), Z: pc.GetZ()})
	}
}

// stockMeals queues a meal recipe at a stove while the settlement's meals
// in storage (every meal item, counted together) are fewer than its people
// and none is being cooked. The recipe is the first of the day rules' meal
// recipes the stores can pay for (algae before biomass: farming_plan.md),
// else the first; a queued one the stores can no longer pay for gives way
// to one they can.
func stockMeals(level *world.Level, s *settlement.Settlement) {
	r := lives.Get().Day
	if len(r.MealRecipes) == 0 {
		return
	}
	isMealRecipe := map[string]bool{}
	for _, id := range r.MealRecipes {
		isMealRecipe[id] = true
	}
	var queued *task.Task
	for _, t := range s.Tasks.GetTasks() {
		if t.Completed || t.Action != task_requests.CraftAction {
			continue
		}
		if cr, ok := t.Data.(task_requests.CraftRequest); ok && isMealRecipe[cr.RecipeID] {
			queued = t
			break
		}
	}
	isMeal := map[string]bool{}
	for _, id := range r.MealItems {
		isMeal[id] = true
	}
	people, meals := 0, 0
	for _, e := range level.Entities {
		if components.IsColonyWorker(e, s.Name) && components.LifeOf(e) != nil {
			people++
		}
		if e.HasComponent(components.Storage) {
			sc := e.GetComponent(components.Storage).(*components.StorageComponent)
			if sc.OwnedBy == s.Name {
				for _, it := range sc.Items {
					if it != nil && isMeal[it.Blueprint] {
						meals++
					}
				}
			}
		}
	}
	if meals >= people && queued == nil {
		return
	}
	pick, ok := "", false
	var recipe crafting.Recipe
	for _, id := range r.MealRecipes {
		rc, found := getRecipe(id)
		if !found {
			continue
		}
		if pick == "" {
			pick, recipe = id, rc
		}
		if checkSettlementStorageForCraft(level, s.Name, rc.Cost) {
			pick, recipe, ok = id, rc, true
			break
		}
	}
	if queued != nil {
		cr := queued.Data.(task_requests.CraftRequest)
		if queued.InProgress || !ok || cr.RecipeID == pick || len(cr.Delivered) > 0 {
			return // being cooked, or nothing better to cook
		}
		queued.Complete() // the stores cannot pay for it: cook what they can
		if meals >= people {
			return
		}
	}
	var stove *ecs.Entity
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if e.Blueprint == r.MealStation && e.HasComponent(rlcomponents.Position) {
				stove = e
			}
		}
	}
	if stove == nil || pick == "" {
		return
	}
	pc := stove.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	s.Tasks.AddTask(&task.Task{
		Action: task_requests.CraftAction,
		X:      pc.GetX(), Y: pc.GetY(), Z: pc.GetZ(),
		Data: task_requests.CraftRequest{RecipeID: pick, WorkbenchX: pc.GetX(), WorkbenchY: pc.GetY(),
			WorkbenchZ: pc.GetZ(), Required: recipe.BuildTime},
	})
}

// NoteRest is the end of a person's rest: in a bed (or a bedroll) or on the
// floor, a mood either way.
func NoteRest(level *world.Level, entity *ecs.Entity, inBed bool) {
	l := lifeOf(entity)
	if l == nil {
		return
	}
	partner := lives.Partner(l)
	eachPersonNear(level, entity, 4, func(o *ecs.Entity, ol *components.LifeComponent) {
		TieEvent(entity, l, o, ol, lives.TieSlept) // slept near
		if partner != "" && components.EnsureStableID(o) == partner && near(entity, o, 2) {
			lives.AddMood(l, lives.MoodPartnerNear, lives.Now()) // a couple, side by side (stage 4)
		}
	})
	now := lives.Now()
	if inBed {
		lives.AddMood(l, lives.MoodSleptInBed, now)
		lives.DropMood(l, lives.MoodSleptRough, now)
	} else {
		lives.AddMood(l, lives.MoodSleptRough, now)
		lives.DropMood(l, lives.MoodSleptInBed, now)
	}
}

// tableFor is the dining table a hungry person carrying food walks to (nil
// when none is in reach or they are beside one already: eat now).
func tableFor(level *world.Level, entity *ecs.Entity) *ecs.Entity {
	if lifeOf(entity) == nil {
		return nil
	}
	r := lives.Get().Day
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	t := nearestOf(level, r.Tables, pc.GetX(), pc.GetY(), pc.GetZ(), r.TableReach)
	if t == nil {
		return nil
	}
	tpc := t.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), tpc.GetX(), tpc.GetY(), tpc.GetZ(), 1, 1, 0) {
		return nil
	}
	return t
}

// besideTable reports whether e stands at a dining table (within 2: the
// tiles round a table fill up).
func besideTable(level *world.Level, e *ecs.Entity) bool {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return nearestOf(level, lives.Get().Day.Tables, pc.GetX(), pc.GetY(), pc.GetZ(), 2) != nil // at it, or one seat along
}

// HandleEatAtTable walks a hungry person with food to a dining table; beside
// it (or when it cannot be reached) they eat (back to findfood, which eats
// from the bag first).
func HandleEatAtTable(level *world.Level, entity *ecs.Entity) {
	aiMemory := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	wc := entity.GetComponent(components.Worker).(*components.WorkerComponent)
	tx, ty, tz := aiMemory.TargetX, aiMemory.TargetY, aiMemory.TargetZ
	if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), tx, ty, tz, 1, 1, 0) {
		wc.TableTries = 0
		aiMemory.State, aiMemory.TargetX, aiMemory.TargetY = "findfood", -2, -2 // -2: eat here, no table walk
		return
	}
	if moved, _ := MoveTowardsTarget(level, entity, tx, ty, tz); moved {
		wc.TableTries = 0
		return
	}
	// Blocked (others round the table, a closed door): try a few turns, then
	// eat where they stand.
	if wc.TableTries++; wc.TableTries >= 6 {
		wc.TableTries = 0
		aiMemory.State, aiMemory.TargetX, aiMemory.TargetY = "findfood", -2, -2
	}
}

// ateHere notes a person's meal: at a table it is a mood.
func ateHere(level *world.Level, entity *ecs.Entity) {
	l := lifeOf(entity)
	if l == nil || !besideTable(level, entity) {
		return
	}
	lives.AddMood(l, lives.MoodAteAtTable, lives.Now())
	noteMess(level, entity, l, lives.Now()) // in the mess, with the galley in reach (ship stations stage 1)
	eachPersonNear(level, entity, 2, func(o *ecs.Entity, ol *components.LifeComponent) {
		TieEvent(entity, l, o, ol, lives.TieAte) // ate together
	})
}

// createEntity makes a blueprint's entity (to read what a recipe makes).
var createEntity = func(bp string) (*ecs.Entity, error) { return factory.Create(bp, 0, 0, 0) }

// keepSleeping reports a person in their sleeping hours: their rest does not
// end when they are rested, only when their shift starts (TickLife wakes
// them) or hunger does.
func keepSleeping(e *ecs.Entity) bool {
	return PhaseOf(e) == lives.PhaseSleep
}

// Stage 2: ties.

// eachPersonNear calls f for every other living person within r of e on
// its level.
func eachPersonNear(level *world.Level, e *ecs.Entity, r int, f func(*ecs.Entity, *components.LifeComponent)) {
	if level == nil || !e.HasComponent(rlcomponents.Position) {
		return
	}
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	for _, o := range level.Entities {
		ol := components.LifeOf(o)
		if o == e || ol == nil || o.HasComponent(rlcomponents.Dead) || !o.HasComponent(rlcomponents.Position) {
			continue
		}
		opc := o.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if opc.GetZ() == pc.GetZ() && abs(opc.GetX()-pc.GetX()) <= r && abs(opc.GetY()-pc.GetY()) <= r {
			f(o, ol)
		}
	}
}

// TieEvent is a tie event between two people, and their moment, if it
// brings one, told to the game.
func TieEvent(a *ecs.Entity, al *components.LifeComponent, b *ecs.Entity, bl *components.LifeComponent, event string) {
	an, bn := personName(a), personName(b)
	m := lives.Event(al, components.EnsureStableID(a), an, bl, components.EnsureStableID(b), bn, event)
	if m == "" {
		return
	}
	if m == lives.TieCloseFriend {
		emotes.Set(a, emotes.Hearts, 8, 2)
		emotes.Set(b, emotes.Hearts, 8, 2)
	} else {
		emotes.Set(a, emotes.FaceAngry, 8, 2)
		emotes.Set(b, emotes.FaceAngry, 8, 2)
	}
	if lives.OnMoment != nil {
		lives.OnMoment(m, an, bn)
	}
}

// talk: in free time, a person may talk with someone near also at leisure
// (free time, or eating), a pair at most once a cooldown; warm, or sour
// between clashing traits.
func talk(level *world.Level, entity *ecs.Entity, l *components.LifeComponent, now int) {
	r := lives.Get().Ties
	if r.TalkReach <= 0 {
		return
	}
	done := false
	eachPersonNear(level, entity, r.TalkReach, func(o *ecs.Entity, ol *components.LifeComponent) {
		if done || (PhaseOf(o) != lives.PhaseFree && !eating(o)) {
			return
		}
		mine := lives.TieOf(l, components.EnsureStableID(o))
		if mine != nil && mine.LastTalk > 0 && now-mine.LastTalk < r.TalkCooldown {
			return
		}
		if int(talkRoll(entity, o, now)%100) >= r.TalkChance {
			return
		}
		done = true
		lives.Meet(l, components.EnsureStableID(o), personName(o)).LastTalk = now
		lives.Meet(ol, components.EnsureStableID(entity), personName(entity)).LastTalk = now
		// Low opinion and low mood together: an argument, maybe a brawl
		// (stage 3).
		if lives.Argues(l, components.EnsureStableID(entity), ol, components.EnsureStableID(o)) {
			Argue(level, entity, l, o, ol, now)
			return
		}
		ev := lives.TieTalk
		if lives.Clash(l, ol) {
			ev = lives.TieSourTalk
		}
		TieEvent(entity, l, o, ol, ev)
		if ev == lives.TieTalk {
			emotes.Set(entity, emotes.Heart, 4, 1)
		} else {
			emotes.Set(entity, emotes.Anger, 4, 1)
		}
	})
}

// talkRoll is a repeatable roll for a pair at a tick (no draw from the
// simulation's random source, which the soaks pin).
func talkRoll(a, b *ecs.Entity, now int) uint32 {
	h := personHash(a) ^ (personHash(b) * 16777619) ^ uint32(now)*2654435761
	h ^= h >> 15
	return h * 2246822519
}

// eating reports a person walking to a table or eating.
func eating(e *ecs.Entity) bool {
	ai, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	return ok && (ai.State == "eat_table" || ai.State == "findfood")
}

// sharedWork: working beside another of the same job is a tie (worked
// together); attacking beside another person is (fought side by side).
func sharedWork(level *world.Level, entity *ecs.Entity, l *components.LifeComponent, wc *components.WorkerComponent) {
	t := wc.CurrentTask
	if t == nil || t.Completed {
		return
	}
	attack := t.Action == task_requests.AttackAction
	reach := 3
	if attack {
		reach = 4
	}
	eachPersonNear(level, entity, reach, func(o *ecs.Entity, ol *components.LifeComponent) {
		owc, ok := o.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || owc.CurrentTask == nil || owc.CurrentTask.Completed {
			return
		}
		switch {
		case attack && owc.CurrentTask.Action == task_requests.AttackAction:
			TieEvent(entity, l, o, ol, lives.TieFought)
		case !attack && ol.Job == l.Job && owc.CurrentTask.Action == t.Action:
			TieEvent(entity, l, o, ol, lives.TieWorked)
		}
	})
}

// friendNear reports a friend or close friend within the near reach.
func friendNear(level *world.Level, e *ecs.Entity, l *components.LifeComponent) bool {
	found := false
	eachPersonNear(level, e, lives.Get().Ties.NearReach, func(o *ecs.Entity, _ *components.LifeComponent) {
		if t := lives.TieOf(l, components.EnsureStableID(o)); t != nil && lives.IsFriend(lives.TieLevelOf(t.Opinion).ID) {
			found = true
		}
	})
	return found
}

// noteEnemyNear gives a person the enemy-near mood when an enemy of theirs
// is within the near reach.
func noteEnemyNear(level *world.Level, e *ecs.Entity, l *components.LifeComponent, now int) {
	if len(l.Ties) == 0 {
		return
	}
	near := false
	eachPersonNear(level, e, lives.Get().Ties.NearReach, func(o *ecs.Entity, _ *components.LifeComponent) {
		if t := lives.TieOf(l, components.EnsureStableID(o)); t != nil && lives.TieLevelOf(t.Opinion).ID == lives.TieEnemy {
			near = true
		}
	})
	if near {
		lives.AddMood(l, lives.MoodEnemyNear, now)
	}
}

// Stage 3: friction.

// nearestSeat is the nearest seat within 30 that no one l feuds with sits
// by; a rec room's seat before a nearer one that is fewer than rec_prefer
// tiles nearer (ship stations stage 1).
func nearestSeat(level *world.Level, entity *ecs.Entity, l *components.LifeComponent, x, y, z int) *ecs.Entity {
	foes := feudPositions(level, entity, l)
	want := map[string]bool{}
	for _, b := range lives.Get().Day.Seats {
		want[b] = true
	}
	p := lives.Get().Places
	var best, rec *ecs.Entity
	bestD, recD := 31, 31
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if !want[e.Blueprint] || !e.HasComponent(rlcomponents.Position) {
				continue
			}
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if pc.GetZ() != z {
				continue
			}
			taken := slices.Contains(l.SeatsOut, [3]int{pc.GetX(), pc.GetY(), pc.GetZ()})
			for _, p := range foes {
				if p[2] == z && abs(p[0]-pc.GetX()) <= 2 && abs(p[1]-pc.GetY()) <= 2 {
					taken = true
				}
			}
			d := max(abs(pc.GetX()-x), abs(pc.GetY()-y))
			if !taken && d < bestD {
				best, bestD = e, d
			}
			if !taken && d < recD && slices.Contains(p.RecSeats, e.Blueprint) {
				rec, recD = e, d
			}
		}
	}
	if rec != nil && recD-bestD < p.RecPrefer {
		return rec
	}
	return best
}

// Argue is an argument between two people: each thinks less of the other
// (their friction traits scaling it) and takes the argued mood; if it
// qualifies, it comes to blows.
func Argue(level *world.Level, a *ecs.Entity, al *components.LifeComponent, b *ecs.Entity, bl *components.LifeComponent, now int) {
	f := lives.Get().Friction
	aID, bID := components.EnsureStableID(a), components.EnsureStableID(b)
	an, bn := personName(a), personName(b)
	brawl := lives.Brawls(al, aID, bl, bID)
	lives.Sour(al, bID, bn, f.ArgueOpinion)
	lives.Sour(bl, aID, an, f.ArgueOpinion)
	lives.AddMood(al, lives.MoodArgued, now)
	lives.AddMood(bl, lives.MoodArgued, now)
	emotes.Set(a, emotes.Anger, 8, 2)
	emotes.Set(b, emotes.Anger, 8, 2)
	if !brawl {
		trouble(lives.TroubleArgument, an, bn)
		noteFoes(a, al, b, bl)
		return
	}
	for i := 0; i < f.BrawlBlows; i++ {
		blow(b, f.BrawlDamage)
		blow(a, f.BrawlDamage)
	}
	// A brawl leaves each a minor wound (wounds stage 1).
	if d := wounds.Get(); len(d.Severities) == 3 {
		wounds.Inflict(a, d.BrawlKind, wounds.Minor(), bn, now/lives.TicksPerDay)
		wounds.Inflict(b, d.BrawlKind, wounds.Minor(), an, now/lives.TicksPerDay)
	}
	lives.Sour(al, bID, bn, f.BrawlOpinion)
	lives.Sour(bl, aID, an, f.BrawlOpinion)
	lives.AddMood(al, lives.MoodBrawled, now)
	lives.AddMood(bl, lives.MoodBrawled, now)
	emotes.Set(a, emotes.FaceAngry, 10, 2)
	emotes.Set(b, emotes.FaceAngry, 10, 2)
	trouble(lives.TroubleBrawl, an, bn)
	noteFoes(a, al, b, bl)
}

// noteFoes posts the enemies moment if an argument made them so.
func noteFoes(a *ecs.Entity, al *components.LifeComponent, b *ecs.Entity, bl *components.LifeComponent) {
	ta := lives.TieOf(al, components.EnsureStableID(b))
	tb := lives.TieOf(bl, components.EnsureStableID(a))
	if ta == nil || tb == nil || ta.Moment == lives.TieEnemy {
		return
	}
	if lives.TieLevelOf(ta.Opinion).ID == lives.TieEnemy && lives.TieLevelOf(tb.Opinion).ID == lives.TieEnemy {
		ta.Moment, tb.Moment = lives.TieEnemy, lives.TieEnemy
		if lives.OnMoment != nil {
			lives.OnMoment(lives.TieEnemy, personName(a), personName(b))
		}
	}
}

// blow takes dmg off e's health, never below 1 (a brawl injures, never
// kills).
func blow(e *ecs.Entity, dmg int) {
	hc, ok := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	if !ok {
		return
	}
	hc.Health = max(1, hc.Health-dmg)
}

func trouble(kind, a, b string) {
	if lives.OnTrouble != nil {
		lives.OnTrouble(kind, a, b)
	}
}

// breakingPoint: a person below the break mood breaks, once a day at most:
// withdraws (no work for a while), binges, picks a fight or breaks
// something. Letting it out lifts the mood a little.
func breakingPoint(level *world.Level, entity *ecs.Entity, l *components.LifeComponent, wc *components.WorkerComponent, now int) {
	f := lives.Get().Friction
	day := now / lives.TicksPerDay
	// A changed person (FTL plan, stage 5) breaks without the low mood.
	if (l.Mood >= f.BreakMood && !l.Changed) || l.BrokeDay == day+1 || l.Withdrawn > now {
		return
	}
	l.BrokeDay = day + 1
	name := personName(entity)
	kind := lives.BreakKind(personHash(entity) ^ uint32(day)*2654435761)
	switch kind {
	case lives.TroubleBinge:
		if !binge(level, entity) {
			kind = lives.TroubleWithdraw
		}
	case lives.TroubleArgument:
		var other *ecs.Entity
		var ol *components.LifeComponent
		eachPersonNear(level, entity, 6, func(o *ecs.Entity, oll *components.LifeComponent) {
			if other == nil {
				other, ol = o, oll
			}
		})
		if other == nil {
			kind = lives.TroubleWithdraw
			break
		}
		Argue(level, entity, l, other, ol, now)
		lives.AddMood(l, lives.MoodBrokeDown, now)
		return // Argue told of it
	case lives.TroubleSmash:
		if !smash(level, entity, f) {
			kind = lives.TroubleWithdraw
		}
	}
	if kind == lives.TroubleWithdraw {
		l.Withdrawn = now + f.BreakTicks
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed && wc.CurrentTask.Interruptible {
			wc.CurrentTask.ReQueue()
			wc.CurrentTask = nil
		}
		emotes.Set(entity, emotes.Cloud, 10, 2)
	}
	lives.AddMood(l, lives.MoodBrokeDown, now)
	trouble(kind, name, "")
}

// binge eats a food item at once, hungry or not: from the bag, else from
// the nearest of the settlement's storage on the level.
func binge(level *world.Level, entity *ecs.Entity) bool {
	nc, _ := entity.GetComponent(components.Needs).(*components.NeedsComponent)
	if inv, ok := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok {
		for i, it := range inv.Bag {
			if it != nil && it.HasComponent(rlcomponents.Food) {
				inv.Bag = append(inv.Bag[:i], inv.Bag[i+1:]...)
				if nc != nil {
					nc.Eat(it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount)
				}
				NoteAte(level, entity, it, it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount)
				emotes.Set(entity, emotes.Drops, 8, 2)
				return true
			}
		}
	}
	sc, ok := entity.GetComponent(components.Settlement).(*components.SettlementComponent)
	if !ok {
		return false
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	st := FindClosestStorageWithComponent(level, sc.Name, rlcomponents.Food, pc.GetX(), pc.GetY(), pc.GetZ())
	if st == nil {
		return false
	}
	it := st.GetComponent(components.Storage).(*components.StorageComponent).TakeOneWithComponent(rlcomponents.Food)
	if it == nil {
		return false
	}
	if nc != nil {
		nc.Eat(it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount)
	}
	NoteAte(level, entity, it, it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount)
	emotes.Set(entity, emotes.Drops, 8, 2)
	return true
}

// smash knocks damage off the nearest structure with health within reach
// (never below 1): breaking something, never destroying it.
func smash(level *world.Level, entity *ecs.Entity, f lives.FrictionRules) bool {
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	var best *rlcomponents.HealthComponent
	bestD := f.BreakReach + 1
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if e.HasComponent(components.Worker) || !e.HasComponent(rlcomponents.Health) || !e.HasComponent(rlcomponents.Position) ||
				e.HasComponent(rlcomponents.Initiative) || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			epc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if epc.GetZ() != pc.GetZ() {
				continue
			}
			if d := max(abs(epc.GetX()-pc.GetX()), abs(epc.GetY()-pc.GetY())); d < bestD {
				best, bestD = e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent), d
			}
		}
	}
	if best == nil {
		return false
	}
	best.Health = max(1, best.Health-f.BreakDamage)
	emotes.Set(entity, emotes.FaceAngry, 8, 2)
	return true
}

// LifeTaskFilterForTest is lifeTaskFilter, for the game package's tests.
func LifeTaskFilterForTest(level *world.Level, e *ecs.Entity) func(*task.Task) bool {
	return lifeTaskFilter(level, e)
}

// Stage 4: families.

// near reports two entities within r on one z.
func near(a, b *ecs.Entity, r int) bool {
	pa, ok1 := a.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	pb, ok2 := b.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return ok1 && ok2 && pa.GetZ() == pb.GetZ() && abs(pa.GetX()-pb.GetX()) <= r && abs(pa.GetY()-pb.GetY()) <= r
}

// mindYoung walks a minder toward the nearest baby or child within 30,
// stopping within 2 of it.
func mindYoung(level *world.Level, e *ecs.Entity) {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	now := lives.Now()
	var best *ecs.Entity
	bestD := 31
	for _, o := range level.Entities {
		ol := components.LifeOf(o)
		if ol == nil || o.HasComponent(rlcomponents.Dead) || !lives.Young(lives.StageOf(ol, now)) {
			continue
		}
		opc := o.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if opc.GetZ() != pc.GetZ() {
			continue
		}
		if d := max(abs(opc.GetX()-pc.GetX()), abs(opc.GetY()-pc.GetY())); d < bestD {
			best, bestD = o, d
		}
	}
	if best == nil || bestD <= 2 {
		return
	}
	opc := best.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	MoveTowardsTarget(level, e, opc.GetX(), opc.GetY(), opc.GetZ())
}

// isTeen reports a person in their teens (a labourer, slower).
func isTeen(l *components.LifeComponent) bool {
	return l.Born != 0 && lives.StageOf(l, lives.Now()) == lives.StageTeen
}

// youngOn counts the babies and children on the level.
func youngOn(level *world.Level) int {
	if lives.Now == nil {
		return 0
	}
	now, n := lives.Now(), 0
	for _, e := range level.Entities {
		if l := components.LifeOf(e); l != nil && !e.HasComponent(rlcomponents.Dead) && lives.Young(lives.StageOf(l, now)) {
			n++
		}
	}
	return n
}

// LeanJob is the job a person would lean to on this level if they chose now
// with nothing queued and nobody else holding one: their aptitude and
// traits among the open jobs, less the job they dislike (for a sleeper's
// inspector: entity e carries their stats and life).
func LeanJob(level *world.Level, e *ecs.Entity, l *components.LifeComponent) string {
	d := lives.Get()
	disliked := lives.Disliked(personName(e), l.Age)
	best, bestScore := d.DefaultJob(), -1e9
	for _, j := range OpenJobs(level) {
		if j.ID == "minder" && youngOn(level) == 0 {
			continue
		}
		score := aptitude(e, j.Stat)
		for _, tid := range j.Traits {
			for _, have := range l.Traits {
				if have == tid {
					score += 3
				}
			}
		}
		if j.Default {
			score++
		}
		if j.ID == disliked {
			score -= 4
		}
		if score > bestScore {
			best, bestScore = j.ID, score
		}
	}
	return best
}

// stepOffBed moves a person who stands on a bed's tile while awake (a walker
// swapped onto it past a sleeper, or left there) to a free tile beside it:
// a bed is solid, and nobody paths off one.
func stepOffBed(level *world.Level, e *ecs.Entity) {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	var here []*ecs.Entity
	level.GetEntitiesAt(pc.GetX(), pc.GetY(), pc.GetZ(), &here)
	onBed := false
	for _, o := range here {
		onBed = onBed || o.HasComponent(components.Bed)
	}
	if !onBed {
		return
	}
	for _, d := range offBedSteps {
		if stepTo(level, e, pc.GetX(), pc.GetY(), pc.GetZ(), d[0], d[1]) {
			return
		}
	}
}

// changedPresence is a changed person's pull on those near them (FTL plan,
// stage 5): every turn of chores they sour a point on each person within
// the ties' near reach, and each of those warms a point toward them. Ties
// built on the friction rules: a feud, or a following.
func changedPresence(level *world.Level, entity *ecs.Entity, l *components.LifeComponent) {
	if !l.Changed {
		return
	}
	id, name := components.EnsureStableID(entity), personName(entity)
	eachPersonNear(level, entity, lives.Get().Ties.NearReach, func(o *ecs.Entity, ol *components.LifeComponent) {
		lives.Sour(l, components.EnsureStableID(o), personName(o), -1)
		if !ol.Changed {
			lives.ShiftOpinion(ol, id, name, 1)
		}
	})
}
