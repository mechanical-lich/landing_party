package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The ship's guns (ship_combat_plan.md, stage 1, piece 1).

// gunScene is the player's ship alongside a derelict, with n people awake,
// each held to labouring, a gun in the start room and munitions in the hold.
func gunScene(t *testing.T, n, munitions int) (*WorldManager, *playerShip, *campaign.Ship, *MainState, []*ecs.Entity) {
	t.Helper()
	_, wm, s, _, ms, _ := derelictScene(t, 0)
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if p := components.StasisPodOf(e); p != nil {
				p.Sleeper = nil // nobody aboard, whatever the seed rolled
			}
		}
	}
	sh := soleShip(wm)
	wakeCrew(t, wm, n)
	x, y, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "autocannon", x+3, y+1, ship.HullDeck) // clear of the way to the beds
	if munitions > 0 && sh.addToHold("munitions", munitions) != munitions {
		t.Fatal("no room for munitions")
	}
	for _, e := range sh.colonists() {
		workerai.SetJob(e, "labourer") // the player's choice: nobody volunteers for the guns
	}
	return wm, sh, s, ms, sh.colonists()
}

// draftAll drafts everyone awake aboard sh, or lets them go: someone drafted
// is never called to the guns.
func draftAll(sh *playerShip, on bool) {
	for _, e := range sh.colonists() {
		components.LifeOf(e).Drafted = on
	}
}

// called is who is called to the guns aboard sh.
func called(sh *playerShip) (out []*ecs.Entity) {
	for _, e := range sh.colonists() {
		if components.LifeOf(e).Called != "" {
			out = append(out, e)
		}
	}
	return out
}

// offShift sets the hour to one in e's free time.
func offShift(t *testing.T, wm *WorldManager, e *ecs.Entity) {
	t.Helper()
	for h := 0; h < 24; h++ {
		if lives.PhaseAt(colonistName(e), components.LifeOf(e), h) == lives.PhaseFree {
			setHour(wm, h)
			return
		}
	}
	t.Fatalf("%s has no free time", colonistName(e))
}

// mustFire orders the guns to fire.
func mustFire(t *testing.T, wm *WorldManager, sh *playerShip) {
	t.Helper()
	if why := wm.orderFire(sh); why != "" {
		t.Fatalf("the guns cannot fire: %s", why)
	}
}

// takeMunitions takes n munitions out of sh's hold.
func takeMunitions(sh *playerShip, n int) {
	storage.Deduct(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, map[string]int{gunsCfg().Munition: n})
}

// breachesOn counts the hull breaches on every deck of lvl.
func breachesOn(lvl *world.Level) int {
	n := 0
	for z := 0; z < lvl.GetDepth(); z++ {
		n += adriftBreaches(lvl, z)
	}
	return n
}

// A gun with nobody at it does nothing. With a Gunner at it, it fires at
// its rate for one munition a shot, the hits land on the derelict's own
// deck, and at no hull it stops by itself.
func TestGunnerFiresOnDerelict(t *testing.T) {
	wm, sh, target, ms, people := gunScene(t, 1, 40)
	gunner := people[0]
	workHour(t, wm, gunner)
	draftAll(sh, true) // nobody free to be called
	mustFire(t, wm, sh)
	shipTicks(wm, 400)
	draftAll(sh, false)
	if target.Hits != 0 || sh.munitions() != 40 {
		t.Fatalf("nobody at the gun: %d hits, %d munitions", target.Hits, sh.munitions())
	}

	was := breachesOn(ms.level)
	workerai.SetJob(gunner, jobGunner)
	workHour(t, wm, gunner)
	for i := 0; i < 400 && len(sh.gunShares()) == 0; i++ {
		shipTicks(wm, 1)
	}
	if len(sh.gunShares()) != 1 {
		t.Fatal("the Gunner is not at the gun")
	}
	from := target.Hits
	kind := gunsCfg().Kinds["autocannon"]
	shipTicks(wm, 5*kind.ReloadTicks)
	if got := target.Hits - from; got < 4 || got > 5 {
		t.Errorf("%d shots in five reloads, want 5", got)
	}
	for i := 0; i < 20*kind.ReloadTicks && sh.firing(); i++ {
		shipTicks(wm, 1)
	}
	want := (gunsCfg().HullFull + kind.Hull - 1) / kind.Hull
	if sh.firing() || target.HullLeft() != 0 || target.Hits != want {
		t.Errorf("firing %v, hull %d, %d hits (want %d)", sh.firing(), target.HullLeft(), target.Hits, want)
	}
	if got := sh.munitions(); got != 40-want {
		t.Errorf("%d munitions left, want %d", got, 40-want)
	}
	if target.Holes == 0 || breachesOn(ms.level)-was != target.Holes {
		t.Errorf("%d breaches opened, %d counted", breachesOn(ms.level)-was, target.Holes)
	}
	if why := wm.orderFire(sh); why == "" {
		t.Error("ordered to fire on a ship with no hull left")
	}
}

// The order to fire calls one person to the guns at once, on shift or off,
// a job the player gave them or not, and the guns fire. When it ends they
// are back at their own job, which was never changed.
func TestOrderToFireCallsSomebody(t *testing.T) {
	for _, off := range []bool{false, true} {
		wm, sh, target, _, people := gunScene(t, 1, 40)
		if off {
			offShift(t, wm, people[0])
		} else {
			workHour(t, wm, people[0])
		}
		mustFire(t, wm, sh)
		who := called(sh)
		if len(who) != 1 || who[0] != sh.gunCalled {
			t.Fatalf("off shift %v: %d called at the order", off, len(who))
		}
		if got := sh.gunnerLine(); !strings.Contains(got, "is called to the guns") {
			t.Errorf("the panel says %q", got)
		}
		shipTicks(wm, 500)
		if target.Hits == 0 || len(called(sh)) != 1 {
			t.Errorf("off shift %v: %d hits, %d called after 500 ticks", off, target.Hits, len(called(sh)))
		}
		wm.holdFire(sh, "")
		l := components.LifeOf(who[0])
		if len(called(sh)) != 0 || l.Job != "labourer" || l.JobSetBy != "player" {
			t.Errorf("after the order: %d called, job %q set by %q", len(called(sh)), l.Job, l.JobSetBy)
		}
		if off && workerai.PhaseOf(who[0]) == lives.PhaseWork {
			t.Error("still working off shift after the order")
		}
		hits := target.Hits
		shipTicks(wm, 300)
		if target.Hits != hits || len(sh.gunShares()) != 0 {
			t.Error("someone is at the guns after the order ended")
		}
	}
}

// A Gunner off shift is called before anyone else; one on shift needs no
// call.
func TestOrderToFireCallsTheGunnerFirst(t *testing.T) {
	wm, sh, _, _, people := gunScene(t, 3, 40)
	g := people[len(people)-1]
	workerai.SetJob(g, jobGunner)
	offShift(t, wm, g)
	mustFire(t, wm, sh)
	if sh.gunCalled != g {
		t.Error("the Gunner off shift is not the one called")
	}
	wm.holdFire(sh, "")
	workHour(t, wm, g)
	mustFire(t, wm, sh)
	if sh.gunCalled != nil {
		t.Error("someone is called with the Gunner on shift")
	}
}

// Nobody asleep, drafted or out of reach of a gun is called; the panel says
// so, and whoever can come is called as soon as they can.
func TestNobodyCanComeToTheGuns(t *testing.T) {
	wm, sh, target, _, people := gunScene(t, 1, 40)
	workHour(t, wm, people[0])
	bed := func(e *ecs.Entity) {
		e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = &task.Task{Action: task_requests.SleepAction, InProgress: true}
	}
	for _, e := range sh.colonists() {
		bed(e)
	}
	pods := len(sh.colonists())
	mustFire(t, wm, sh)
	if n := len(called(sh)); n != 0 {
		t.Fatalf("%d called from their beds", n)
	}
	if got := sh.gunnerLine(); !strings.Contains(got, "Nobody awake") {
		t.Errorf("the panel says %q", got)
	}
	wm.holdFire(sh, "")
	for _, e := range sh.colonists() {
		e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = nil
	}

	draftAll(sh, true)
	mustFire(t, wm, sh)
	shipTicks(wm, 100)
	if len(called(sh)) != 0 || target.Hits != 0 {
		t.Error("someone drafted was called")
	}
	draftAll(sh, false)
	shipTicks(wm, 100)
	if len(called(sh)) != 1 {
		t.Error("nobody called once they could come")
	}
	if len(sh.colonists()) != pods {
		t.Error("someone was woken from the pods")
	}
	wm.holdFire(sh, "")

	g := sh.guns()[0]
	sh.level().RemoveEntity(g)
	placeEntity(t, sh.ms, "autocannon", 0, 0, ship.HullDeck) // out in space
	mustFire(t, wm, sh)
	if len(called(sh)) != 0 {
		t.Error("someone was called to a gun nobody can reach")
	}
}

// The guns stop for want of munitions, and go on when there are some.
func TestGunsRunOutOfMunitions(t *testing.T) {
	wm, sh, target, _, people := gunScene(t, 1, 2)
	workerai.SetJob(people[0], jobGunner)
	workHour(t, wm, people[0])
	mustFire(t, wm, sh)
	shipTicks(wm, 1200)
	if len(called(sh)) != 0 {
		t.Error("someone kept at guns with nothing to fire")
	}
	if target.Hits != 2 || !sh.firing() || sh.munitions() != 0 {
		t.Fatalf("%d hits on 2 munitions, firing %v", target.Hits, sh.firing())
	}
	sh.addToHold("munitions", 1)
	shipTicks(wm, 30)
	if target.Hits != 3 {
		t.Errorf("%d hits after one more munition, want 3", target.Hits)
	}
}

// No guns on auxiliary power (decision 4 of the plan).
func TestGunsNeedTheDrivesPower(t *testing.T) {
	wm, sh, target, _, people := gunScene(t, 1, 10)
	workerai.SetJob(people[0], jobGunner)
	workHour(t, wm, people[0])
	mustFire(t, wm, sh)
	sh.rec.Opening = &campaign.Opening{DriveDown: true}
	shipTicks(wm, 800)
	if target.Hits != 0 {
		t.Errorf("%d hits on auxiliary power", target.Hits)
	}
}

// The guns never fire on a ship with anyone aboard: the order is refused,
// and someone going aboard ends it.
func TestGunsHoldWithSomeoneAboard(t *testing.T) {
	wm, sh, target, ms, people := gunScene(t, 2, 40)
	mustFire(t, wm, sh)
	if len(called(sh)) != 1 {
		t.Error("nobody called")
	}
	if err := wm.BeamDown(people[1]); err != nil {
		t.Fatal(err)
	}
	shipTicks(wm, 20)
	if sh.firing() {
		t.Fatal("still ordered to fire with one of ours aboard")
	}
	if len(called(sh)) != 0 || components.LifeOf(people[1]).Called != "" {
		t.Error("someone is still called to the guns")
	}
	if why := wm.orderFire(sh); !strings.Contains(why, "your people") {
		t.Errorf("ordered to fire with one of ours aboard: %q", why)
	}
	if err := wm.BeamUp(people[1]); err != nil {
		t.Fatal(err)
	}
	pod := placeEntity(t, ms, "stasis_pod", 0, 0, ms.level.SurfaceZ)
	components.StasisPodOf(pod).Sleeper = &components.Person{Name: "Someone"}
	if why := wm.orderFire(sh); !strings.Contains(why, "asleep") {
		t.Errorf("ordered to fire with a sleeper aboard: %q", why)
	}
	components.StasisPodOf(pod).Sleeper = nil
	target.Owner = "greys"
	if why := wm.orderFire(sh); why == "" {
		t.Error("ordered to fire on a ship with an owner")
	}
}

// Nobody takes the Gunner's job by their own choice, with a gun aboard or
// without, firing or not (the order to fire calls someone); the job is not open where there
// is no gun, tactical console or not.
func TestNobodyChoosesGunnerWithoutGuns(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	choose := func(when string) (n int) {
		t.Helper()
		for _, e := range sh.colonists() {
			l := components.LifeOf(e)
			for day := 1; day < 4; day++ {
				workerai.ChooseJob(sh.level(), e, l, sh.name(), day)
				if l.Job == jobGunner {
					n++
				}
			}
			l.Job = ""
		}
		return n
	}
	x, y, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "tactical_console", x-3, y+2, ship.HullDeck)
	open := func() bool {
		return slices.ContainsFunc(workerai.OpenJobs(sh.level()), func(j *lives.Job) bool { return j.ID == jobGunner })
	}
	sh.rec.FireOn = "ship99" // even so
	if open() || wm.postWanted(sh.level(), jobGunner, false) || choose("no gun") != 0 {
		t.Error("a Gunner's work on a ship with no gun")
	}
	sh.rec.FireOn = ""
	placeEntity(t, sh.ms, "autocannon", x-3, y+3, ship.HullDeck)
	if !open() {
		t.Error("the job is not open with a gun aboard")
	}
	if wm.postWanted(sh.level(), jobGunner, false) || choose("a gun at rest") != 0 {
		t.Error("someone took the job with the guns at rest")
	}
	sh.rec.FireOn = "ship99"
	if wm.postWanted(sh.level(), jobGunner, false) || choose("firing") != 0 {
		t.Error("someone took the job for good with the guns ordered to fire")
	}
}

// One Gunner at the tactical console works every gun aboard; at a gun, that
// one. A second stands at a gun only while nobody is at the console. A
// bridge officer stands in at the console, for half, and never at a gun.
func TestTacticalConsoleWorksEveryGun(t *testing.T) {
	wm, sh, _, _, people := gunScene(t, 2, 40)
	x, y, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "autocannon", x+3, y-1, ship.HullDeck)
	a, b := people[0], people[1]
	workerai.SetJob(a, jobGunner)
	workerai.SetJob(b, "labourer")
	workHour(t, wm, a)
	shipTicks(wm, 400)
	if got := sh.gunShares(); len(got) != 1 {
		t.Fatalf("one Gunner at the guns works %v", got)
	}
	console := placeEntity(t, sh.ms, "tactical_console", x+1, y, ship.HullDeck)
	a.GetComponent(components.Worker).(*components.WorkerComponent).Post = "" // relieved: they choose again
	shipTicks(wm, 400)
	shares := sh.gunShares()
	guns := 0
	for _, g := range sh.guns() {
		gx, gy, gz, _ := entityXYZ(g)
		if shares[[3]int{gx, gy, gz}] == 1 {
			guns++
		}
	}
	if guns != 2 || !nearStation(a, []*ecs.Entity{console}) {
		t.Fatalf("a Gunner at the console works %d of 2 guns", guns)
	}

	// The Pilot, the helm behind rubble: stands in at the console, and only
	// while the guns fire.
	workerai.SetJob(a, "labourer")
	workerai.SetJob(b, jobPilot)
	workHour(t, wm, b)
	shipTicks(wm, 600)
	if got := sh.gunShares(); len(got) != 0 {
		t.Fatalf("the Pilot works guns at rest: %v", got)
	}
	mustFire(t, wm, sh)
	sh.endGunCall()
	sh.gunCallWait = 1 << 30 // nobody called: the Pilot alone
	b.GetComponent(components.Worker).(*components.WorkerComponent).Post = ""
	shipTicks(wm, 600)
	if len(sh.gunShares()) == 0 {
		t.Error("the Pilot does not stand in at the console with the guns firing")
	}
	for at, v := range sh.gunShares() {
		if v != stationsCfg().CoverShare {
			t.Errorf("the Pilot works %v at %.1f", at, v)
		}
	}
}

// What a hit may never do, on every hull a derelict has at every decay: the
// helm and every door stand, the hull opens only at its outer wall, each
// hole can be reached from inside and patched to wall again.
func TestHitsLeaveTheShipBoardable(t *testing.T) {
	for _, class := range []string{"scout", "freighter", "warship", "colony"} {
		for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
			lvl := adriftDeck(t, &campaign.Derelict{Class: class, Make: "standard", Decay: decay, Corruption: derelict.None, Seed: 77 + int64(decay), Occupants: "none"})
			count := func(ok func(*ecs.Entity) bool) (n int) {
				for _, e := range allEntities(lvl) {
					if ok(e) {
						n++
					}
				}
				return n
			}
			helm := func(e *ecs.Entity) bool { return e.Blueprint == helmBlueprint }
			door := func(e *ecs.Entity) bool { return e.HasComponent(rlcomponents.Door) }
			helms, doors := count(helm), count(door)
			before := map[[3]int]bool{}
			tiles := func(fn func(x, y, z int)) {
				for z := 0; z < lvl.GetDepth(); z++ {
					for y := 0; y < lvl.Height; y++ {
						for x := 0; x < lvl.Width; x++ {
							fn(x, y, z)
						}
					}
				}
			}
			tiles(func(x, y, z int) { before[[3]int{x, y, z}] = workerAtBreach(lvl, x, y, z) })
			wm := &WorldManager{Campaign: &campaign.Campaign{Seed: 5}}
			rec := &campaign.Ship{ID: "ship9"}
			ms := &MainState{level: lvl}
			for i := 0; i < 40; i++ {
				wm.strike(rec, ms, gunsCfg().Kinds["autocannon"], "")
			}
			if rec.HullLeft() != 0 || rec.Holes == 0 {
				t.Errorf("%s decay %d: hull %d, %d holes after 40 hits", class, decay, rec.HullLeft(), rec.Holes)
			}
			if count(helm) != helms || count(door) != doors {
				t.Errorf("%s decay %d: helms %d to %d, doors %d to %d", class, decay, helms, count(helm), doors, count(door))
			}
			opened := 0
			tiles(func(x, y, z int) {
				if !workerAtBreach(lvl, x, y, z) || before[[3]int{x, y, z}] {
					return
				}
				opened++
				inside := false
				for _, d := range fourSides {
					inside = inside || classifyAir(lvl, x+d[0], y+d[1], z) == airFloor
				}
				if !inside || lvl.GetTilePtr(x, y, z).Floor.IsEmpty() {
					t.Errorf("%s decay %d: the hole at %d,%d,%d has no deck by it or under it", class, decay, x, y, z)
				}
			})
			if opened != rec.Holes {
				t.Errorf("%s decay %d: %d tiles opened, %d counted", class, decay, opened, rec.Holes)
			}
		}
	}
}

// What the guns did, and the order to fire, are saved: after a load the
// same hits land in the same places.
func TestGunsOrderAndDamageSaved(t *testing.T) {
	wm, sh, target, ms, _ := gunScene(t, 1, 40)
	mustFire(t, wm, sh)
	for i := 0; i < 5; i++ {
		wm.strike(target, ms, gunsCfg().Kinds["autocannon"], "")
	}
	loaded := reloadCampaign(t, wm)
	got := loaded.Campaign.ShipByID(target.ID)
	if got == nil || got.Hits != 5 || got.HullLost != target.HullLost || got.Holes != target.Holes {
		t.Fatalf("after a load: %+v", got)
	}
	lsh := soleShip(loaded)
	if lsh.rec.FireOn != target.ID {
		t.Errorf("the order after a load: %q", lsh.rec.FireOn)
	}
	if a, b := hitSource(1, target).Int63(), hitSource(1, got).Int63(); a != b {
		t.Error("the next hit rolls otherwise after a load")
	}
	if rec, _, lms := loaded.alongside(lsh); rec != got || breachesOn(lms.level) != breachesOn(ms.level) {
		t.Error("the deck is not alongside, or its holes are gone, after a load")
	}
	wm.holdFire(sh, "")
	loaded = reloadCampaign(t, wm)
	if rec, _, _ := loaded.alongside(soleShip(loaded)); rec == nil || rec.ID != target.ID {
		t.Error("holding fire: the deck is not alongside after a load")
	}
}

// The military ship starts with one gun and its munitions by it; no other
// vessel has either.
func TestMilitaryShipStartsArmed(t *testing.T) {
	useContentTables(t)
	for _, v := range expedition.Get().Vessels {
		_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
		sh := soleShip(wm)
		guns, n := len(sh.guns()), sh.munitions()
		if v.ID == "military" {
			if guns != 1 || n != 40 {
				t.Errorf("military: %d guns, %d munitions", guns, n)
			}
		} else if guns != 0 || n != 0 {
			t.Errorf("%s: %d guns, %d munitions", v.ID, guns, n)
		}
	}
}

// gunTech is the research the guns are behind.
const gunTech = "ship_gunnery"

// otherGunTechs is the research behind each of the other two guns.
var otherGunTechs = map[string]string{"beam_lance": "beam_weapons", "torpedo_tube": "torpedoes"}

// gunBuilds is everything the Gunnery category builds.
var gunBuilds = []string{"autocannon", "munitions_rack", "beam_lance", "torpedo_tube"}

// The autocannon, the munitions rack and munitions are locked until Ship
// Gunnery is known (the owner, 2026-12-23: "put guns behind the same tech"),
// and open after, on a ship that starts without it; the military ship starts
// with it, and no other.
func TestGunsBehindShipGunnery(t *testing.T) {
	useContentTables(t)
	for _, v := range expedition.Get().Vessels {
		c, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
		ms := soleShip(wm).ms
		if c.HasTech(gunTech) != (v.ID == "military") {
			t.Errorf("%s starts knowing %s: %v", v.ID, gunTech, c.HasTech(gunTech))
		}
		for _, bp := range []string{"autocannon", "munitions_rack"} {
			if ms.techLocked(bp) == c.HasTech(gunTech) {
				t.Errorf("%s: %s locked %v, the tech known %v", v.ID, bp, ms.techLocked(bp), c.HasTech(gunTech))
			}
		}
		ms.unlockTech(gunTech)
		if ms.techLocked("autocannon") || ms.techLocked("munitions_rack") {
			t.Errorf("%s: still locked after the research", v.ID)
		}
	}
	for bp, tech := range otherGunTechs {
		if b := construction.GetBuildable(bp); b.RequiredTech != tech {
			t.Errorf("%s needs %q, want %q", bp, b.RequiredTech, tech)
		}
		if r, ok := research.GetTech(tech); !ok || r.RequiresTech != gunTech {
			t.Errorf("%s follows %q", tech, r.RequiresTech)
		}
		for _, v := range expedition.Get().Vessels {
			if slices.Contains(v.Knowledge, tech) {
				t.Errorf("%s starts knowing %s", v.ID, tech)
			}
		}
	}
	if r, _ := crafting.GetRecipe("make_munitions"); r.RequiresTech != gunTech {
		t.Errorf("munitions need %q", r.RequiresTech)
	}
	if b := construction.GetBuildable("tactical_console"); b.RequiredTech != "" {
		t.Errorf("the tactical console needs %q", b.RequiredTech)
	}
}

// No doctrine's director builds a gun or a munitions rack, or makes
// munitions: the buildables are aboard a ship alone, in no doctrine's list,
// and no rung names them or the recipe. No doctrine researches their tech by
// itself: no walk lists it and it is manual_only (that a settlement director
// passes such a tech over: internal/director).
func TestDirectorsLeaveGunsAlone(t *testing.T) {
	useContentTables(t)
	for _, bp := range gunBuilds {
		b, ok := construction.FindBuildable(bp)
		if !ok || !b.ShipOnly {
			t.Errorf("%s: not a ship's buildable", bp)
		}
	}
	techs := []string{gunTech, "beam_weapons", "torpedoes"}
	for _, k := range techs {
		if tech, ok := research.GetTech(k); !ok || !tech.ManualOnly {
			t.Errorf("%s: %+v, want the player's own order", k, tech)
		}
	}
	r, ok := crafting.GetRecipe("make_munitions")
	if !ok || r.Output != "munitions" || r.Count != 10 {
		t.Errorf("the recipe: %+v", r)
	}
	fd := campaign.LoadFactionData()
	for id, d := range fd.Doctrines {
		// The abstract walk takes what it lists; only the humans' tree
		// (the player's, shared by the human rivals) offers the tech at all.
		for _, k := range techs {
			if slices.ContainsFunc(d.Research, func(r campaign.DoctrineTech) bool { return r.ID == k }) {
				t.Errorf("%s's research walk takes %s", id, k)
			}
			if got := d.Settlement.CanResearch(k); got != strings.HasPrefix(id, "colony") {
				t.Errorf("%s may research %s: %v", id, k, got)
			}
		}
		st := d.Settlement
		if st == nil {
			continue
		}
		for _, bp := range gunBuilds {
			if st.CanBuild(bp) {
				t.Errorf("%s may build %s", id, bp)
			}
		}
		if st.Director == nil {
			continue
		}
		for _, p := range st.Director.Priorities {
			if slices.Contains(gunBuilds, p.Build) || p.Craft == "make_munitions" {
				t.Errorf("%s's rung %s", id, p.ID)
			}
		}
	}
}
