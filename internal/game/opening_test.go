package game

import (
	"testing"
	"time"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The damaged opening (expedition_setup_plan.md, stage 0).

// openingOn: a new human run in this test opens damaged, as the game's do
// (the package's TestMain gives the older tests a sound ship).
func openingOn(t *testing.T) {
	t.Helper()
	prev := soundOpening
	soundOpening = false
	t.Cleanup(func() { soundOpening = prev })
}

// tickClock gives the task clock game time, as the game does (Game sets
// task.SetClock), so a stopped order waits its delay in ticks rather than
// in wall seconds a headless loop never spends. The returned func advances
// it a tick.
func tickClock(t *testing.T) func() {
	t.Helper()
	base, ticks := time.Now(), 0
	task.SetClock(func() time.Time { return base.Add(time.Duration(ticks) * time.Second / 60) })
	t.Cleanup(func() { task.SetClock(nil) })
	return func() { ticks++ }
}

// newOpeningRun is a new human run with the damaged opening and nobody
// awake.
func newOpeningRun(t *testing.T, seed int64) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	openingOn(t)
	noWakeOnSeed(t)
	loadTutorialData(t) // the maps and scenarios, for a level built
	isolateSettlements(t)
	c, wm, err := newExpedition("Opening", seed, false)
	if err != nil {
		t.Fatal(err)
	}
	return c, wm
}

// shipCount counts the ship level's entities of blueprint bp.
func shipCount(wm *WorldManager, bp string) int {
	n := 0
	for _, list := range [][]*ecs.Entity{soleShip(wm).level().StaticEntities, soleShip(wm).level().Entities} {
		for _, e := range list {
			if e != nil && e.Blueprint == bp {
				n++
			}
		}
	}
	return n
}

// A new human run opens damaged: the drive down, the part on the landfall
// system, a few dead with graves and failed pods, dark pods behind sealed
// doors, the shield worn, the light low; within every floor.
func TestOpeningLaid(t *testing.T) {
	cfg := campaign.OpeningConfiguration()
	for _, seed := range []int64{1, 2, 3, 4, 5, 6, 7, 8} {
		c, wm := newOpeningRun(t, seed)
		op := runShip(c).Opening
		if !runShip(c).DriveDown() || op.PartAt != c.StartID {
			t.Fatalf("seed %d: opening %+v, start %s", seed, op, c.StartID)
		}
		if d := soleShip(wm).drive(); d == nil || d.Blueprint != driveDownBlueprint || shipCount(wm, auxBlueprint) != 1 {
			t.Fatalf("seed %d: drive %v, generators %d", seed, d, shipCount(wm, auxBlueprint))
		}
		dead := len(op.Dead)
		if dead < cfg.DeadMin || dead > cfg.DeadMax || shipCount(wm, failedPodBlueprint) != dead || shipCount(wm, graveMarkerBlueprint) != dead {
			t.Fatalf("seed %d: %d dead, %d failed pods, %d graves", seed, dead, shipCount(wm, failedPodBlueprint), shipCount(wm, graveMarkerBlueprint))
		}
		alive, wakeable, dark := 0, 0, 0
		for _, p := range soleShip(wm).pods() {
			sp := components.StasisPodOf(p)
			if sp.Sleeper != nil {
				alive++
				if sp.Unpowered {
					dark++
				} else {
					wakeable++
				}
			}
		}
		if alive != lives.Get().Sleepers-dead || alive < cfg.MinSurvivors || wakeable < cfg.MinWakeable || dark == 0 {
			t.Fatalf("seed %d: alive %d, wakeable %d, dark %d", seed, alive, wakeable, dark)
		}
		if shipCount(wm, sealedDoorBlueprint) == 0 {
			t.Fatalf("seed %d: no sealed doors", seed)
		}
		if n := shipCount(wm, debrisBlueprint); n < cfg.DebrisMin || n > cfg.DebrisMax {
			t.Fatalf("seed %d: %d debris", seed, n)
		}
		if s := soleShip(wm).shieldCondition(); s < cfg.ShieldMin-1 || s > cfg.ShieldMax {
			t.Fatalf("seed %d: shield %d", seed, s)
		}
		if soleShip(wm).level().FixedAmbient != cfg.AuxAmbient {
			t.Fatalf("seed %d: ambient %d", seed, soleShip(wm).level().FixedAmbient)
		}
		// The crew's own room is lit.
		for _, p := range podsIn(soleShip(wm).pods(), ship.PodRooms()[0]) {
			if components.StasisPodOf(p).Unpowered {
				t.Fatalf("seed %d: a dark pod in the crew's own room", seed)
			}
		}
	}
}

// The same seed lays the same opening; another seed another.
func TestOpeningBySeed(t *testing.T) {
	look := func(seed int64) (campaign.Opening, int, int) {
		c, wm := newOpeningRun(t, seed)
		return *runShip(c).Opening, shipCount(wm, debrisBlueprint), soleShip(wm).shieldCondition()
	}
	a, ad, as := look(21)
	b, bd, bs := look(21)
	if a.PartAt != b.PartAt || len(a.Dead) != len(b.Dead) || ad != bd || as != bs {
		t.Fatalf("seed 21 twice: %+v/%d/%d vs %+v/%d/%d", a, ad, as, b, bd, bs)
	}
	for i := range a.Dead {
		if a.Dead[i] != b.Dead[i] {
			t.Fatalf("the dead differ: %v vs %v", a.Dead, b.Dead)
		}
	}
}

// Observer runs, other races and the sound switch open as before.
func TestOpeningOnlyHumans(t *testing.T) {
	isolateSettlements(t)
	noWakeOnSeed(t)
	c, wm, err := newExpedition("Sound", 3, false) // the package's sound switch
	if err != nil {
		t.Fatal(err)
	}
	if runShip(c).Opening != nil || runShip(c).DriveDown() || soleShip(wm).drive() == nil || soleShip(wm).drive().Blueprint != driveBlueprint {
		t.Fatalf("a sound run: %+v", runShip(c).Opening)
	}
	openingOn(t)
	c, _, err = newExpeditionOpts("Greys", 3, false, campaign.GenOptions{Doctrine: "greyish"})
	if err != nil {
		t.Fatal(err)
	}
	if runShip(c).Opening != nil {
		t.Fatal("another race opened damaged")
	}
	c, _, err = newExpeditionOpts("Observer", 3, false, campaign.GenOptions{Observer: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Ships) != 0 {
		t.Fatal("an observer run has a ship to open damaged")
	}
}

// While the drive is down: no FTL (regular speed still goes), no scan, a
// dark pod cannot be woken or slept in, and the powered workstations'
// work waits.
func TestOpeningDriveDownRules(t *testing.T) {
	c, wm := newOpeningRun(t, 4)
	if err := wm.BeginJourney(c.StartID, campaign.ModeFTL); err == nil || wm.AnyInTransit() {
		t.Fatal("an FTL journey with the drive down")
	}
	if scanRefuses(runShip(c)) == "" {
		t.Fatal("the scanner sweeps on auxiliary power")
	}
	var dark *ecs.Entity
	for _, p := range soleShip(wm).pods() {
		if sp := components.StasisPodOf(p); sp.Unpowered && sp.Sleeper != nil {
			dark = p
			break
		}
	}
	if dark == nil {
		t.Fatal("no dark pod")
	}
	if _, err := wm.WakeSleeper(dark); err == nil {
		t.Fatal("woke a sleeper in a dark room")
	}
	lvl := soleShip(wm).level()
	craft := &task.Task{Action: task_requests.CraftAction, Data: task_requests.CraftRequest{RecipeID: "repair_shield"}}
	research := &task.Task{Action: task_requests.ResearchAction}
	build := &task.Task{Action: task_requests.BuildAction}
	if !wm.unpoweredWork(lvl, craft) || !wm.unpoweredWork(lvl, research) || wm.unpoweredWork(lvl, build) {
		t.Fatalf("powered work aboard: craft %v research %v build %v", wm.unpoweredWork(lvl, craft), wm.unpoweredWork(lvl, research), wm.unpoweredWork(lvl, build))
	}
	if err := wm.BeginJourney(c.StartID, campaign.ModeRegular); err != nil || !wm.AnyInTransit() {
		t.Fatalf("regular speed refused: %v", err)
	}
}

// The repair end to end aboard: the order waits for the part; with it in
// the hold a Labourer fits it, and the power comes back: FTL, the scanner,
// the sealed doors open, the dark pods can be woken, the light is up.
func TestOpeningRepair(t *testing.T) {
	useRealCosts(t)
	c, wm := newOpeningRun(t, 5)
	ship, err := wm.EnterShip()
	if err != nil {
		t.Fatal(err)
	}
	wakeCrew(t, wm, 1)
	e := soleShip(wm).colonists()[0]
	workerai.SetJob(e, "labourer")
	ship.addRepairTask(soleShip(wm).drive())
	if !soleShip(wm).driveRepairOrdered() {
		t.Fatal("no repair order")
	}
	for i := 0; i < 1500; i++ {
		wm.TickBackground(nil)
	}
	if !runShip(c).DriveDown() {
		t.Fatal("the drive was repaired without its part")
	}
	if !soleShip(wm).putPartAboard() || !soleShip(wm).partAboard() {
		t.Fatal("the part did not go aboard")
	}
	fitted := false
	tick := tickClock(t)
	for i := 0; i < 20000 && runShip(c).DriveDown(); i++ {
		tick()
		wm.TickBackground(nil)
		if d := soleShip(wm).drive(); d != nil && d.Blueprint == driveDownBlueprint && soleShip(wm).partFitted(d) {
			fitted = true
		}
	}
	if runShip(c).DriveDown() {
		t.Fatalf("the drive was not repaired (job %s)", components.LifeOf(e).Job)
	}
	t.Logf("part seen fitted before the end: %v", fitted)
	if shipCount(wm, sealedDoorBlueprint) != 0 || soleShip(wm).level().FixedAmbient != restoredShipAmbience || scanRefuses(runShip(c)) != "" {
		t.Fatal("the power did not come back")
	}
	if d := soleShip(wm).drive(); d == nil || d.Blueprint != driveBlueprint {
		t.Fatalf("drive %v", d)
	}
	for _, p := range soleShip(wm).pods() {
		if components.StasisPodOf(p).Unpowered {
			t.Fatal("a pod still dark")
		}
	}
	if openingRefuses(runShip(wm.Campaign), campaign.ModeFTL) != "" || runShip(c).Opening.RestoredDay != c.Day() {
		t.Fatal("FTL still refused")
	}
}

// The part's wreck lies on its world, near the landing, on ground it walks
// to; clearing it puts the part in the clearer's hands.
func TestOpeningPartOnWorld(t *testing.T) {
	c, wm := newOpeningRun(t, 6)
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	ms := wm.Current()
	if ms == nil {
		t.Fatal("start system not built")
	}
	var wreck *ecs.Entity
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == campaign.DriveWreckBlueprint {
				wreck = e
			}
		}
	}
	if wreck == nil {
		t.Fatal("no wreck on the landfall system")
	}
	ax, ay, az := findStartingPlaza(ms.level, ms.level.SurfaceZ, 5)
	pc := wreck.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	d := max(abs(pc.GetX()-ax), abs(pc.GetY()-ay))
	cfg := campaign.OpeningConfiguration()
	if pc.GetZ() != az || d > cfg.PartDistanceMax+2 {
		t.Fatalf("wreck at %d,%d,%d, landing %d,%d,%d", pc.GetX(), pc.GetY(), pc.GetZ(), ax, ay, az)
	}
	if !reachable(ms.level, ax, ay, az, pc.GetX(), pc.GetY()) {
		t.Fatal("the wreck is not on ground the landing walks to")
	}
}

// reachable: a 4-way walk on deck z from (ax, ay) reaches (x, y).
func reachable(lvl *world.Level, ax, ay, z, x, y int) bool {
	seen := map[[2]int]bool{{ax, ay}: true}
	q := [][2]int{{ax, ay}}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		if p == [2]int{x, y} {
			return true
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{p[0] + d[0], p[1] + d[1]}
			t := lvl.GetTilePtr(n[0], n[1], z)
			if seen[n] || t == nil || t.IsSolid() || t.IsWater() || world.IsSpaceTile(t) || t.Floor.IsEmpty() {
				continue
			}
			seen[n] = true
			q = append(q, n)
		}
	}
	return false
}

// The first trip's cost (the brief's food check): a regular-speed journey
// from the Wreck Site to the part's world, asleep (as taught) and with
// three awake (against it), on several seeds. Asleep it costs no food;
// awake the hold's rations and the vat must carry three to the landing.
func TestOpeningFirstTripFood(t *testing.T) {
	for _, seed := range []int64{1, 2, 3} {
		for _, awake := range []int{0, 3} {
			c, wm := newOpeningRun(t, seed)
			wakeCrew(t, wm, awake)
			pl := c.Plan(runShip(c), c.StartID, campaign.ModeRegular)
			rations := holdCount(wm, "ration_pack")
			fuel := holdCount(wm, "fuel")
			if err := wm.BeginJourney(c.StartID, campaign.ModeRegular); err != nil {
				t.Fatal(err)
			}
			days0 := c.Day()
			maxHunger := 0
			for i, n := 0, runShip(c).Transit.Ticks+history.TicksPerDay; wm.AnyInTransit() && i < n; i++ {
				wm.TickBackground(nil)
				for _, e := range soleShip(wm).colonists() {
					if n, ok := e.GetComponent(components.Needs).(*components.NeedsComponent); ok && n.Hunger > maxHunger {
						maxHunger = n.Hunger
					}
				}
			}
			if wm.AnyInTransit() || runShip(c).LocationID != c.StartID {
				t.Fatalf("seed %d: did not arrive", seed)
			}
			dead := 0
			for _, e := range soleShip(wm).colonists() {
				if e.HasComponent(rlcomponents.Dead) {
					dead++
				}
			}
			alive := len(soleShip(wm).colonists()) - dead
			t.Logf("seed %d, %d awake: distance fuel %d, %d days (plan %d to %d), fuel %d -> %d, rations %d -> %d, algae in hold %d, peak hunger %d, %d alive of %d",
				seed, awake, pl.Fuel, c.Day()-days0, pl.MinDays(), pl.MaxDays(), fuel, holdCount(wm, "fuel"), rations, holdCount(wm, "ration_pack"), holdCount(wm, "algae"), maxHunger, alive, awake)
			if alive != awake {
				t.Errorf("seed %d: %d of %d awake died on the first trip", seed, awake-alive, awake)
			}
			if awake == 0 && holdCount(wm, "ration_pack") != rations {
				t.Errorf("seed %d: the asleep trip ate rations", seed)
			}
		}
	}
}

// No soft lock: once every lit pod is empty and nobody of the player's is
// awake anywhere, a dark pod opens by its manual release; before that it
// stays shut.
func TestOpeningEmergencyRelease(t *testing.T) {
	openingOn(t)
	_, wm := newSetupRun(t, 75, expedition.Picks{Vessel: "transport", Crew: "small"})
	var dark *ecs.Entity
	for _, p := range soleShip(wm).pods() {
		if sp := components.StasisPodOf(p); sp.Sleeper != nil && sp.Unpowered && dark == nil {
			dark = p
		}
	}
	if dark == nil {
		t.Fatal("no dark pod with a sleeper")
	}
	if wm.wakeReason(dark) != noPowerPod {
		t.Fatalf("a dark pod opens at the start: %q", wm.wakeReason(dark))
	}
	var awake []*ecs.Entity
	for _, p := range soleShip(wm).pods() {
		if sp := components.StasisPodOf(p); sp.Sleeper != nil && !sp.Unpowered {
			e, err := wm.WakeSleeper(p)
			if err != nil {
				t.Fatal(err)
			}
			awake = append(awake, e)
		}
	}
	if len(awake) == 0 {
		t.Fatal("nobody in a lit pod")
	}
	if wm.wakeReason(dark) != noPowerPod {
		t.Fatal("a dark pod opens while someone is awake")
	}
	for _, e := range awake {
		soleShip(wm).level().RemoveEntity(e) // all of them lost
	}
	if r := wm.wakeReason(dark); r != "" {
		t.Fatalf("soft lock: the dark pod still refuses (%q)", r)
	}
	if _, err := wm.WakeSleeper(dark); err != nil {
		t.Fatal(err)
	}
	if !runShip(wm.Campaign).DriveDown() {
		t.Fatal("the drive came back")
	}
}
