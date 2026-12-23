package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"

	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// Air aboard (ship_stations_plan.md, stage 2b): compartments, a breached
// room without air, the doorways as seals, the refill after a patch.

// roomTilesAirless counts r's interior tiles without air, and its size.
func roomTilesAirless(lvl *world.Level, r ship.Room) (none, all int) {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			all++
			if lvl.Airless(x, y, ship.HullDeck) {
				none++
			}
		}
	}
	return none, all
}

// Every hull: with no breach, air everywhere; a breach in the engine room
// empties the engine room alone (its doorways keep air, the rooms beside
// it keep theirs); patched, it refills in the time for its size.
func TestAirByCompartmentEveryHull(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		t.Run(v.ID, func(t *testing.T) {
			_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
			sh := soleShip(wm)
			lvl := sh.level()
			n := stationsCfg().SampleTicks
			sh.updateAir(lvl, n)
			if lvl.Air == nil || lvl.Air.Any() {
				t.Fatalf("a sound ship has tiles without air (map %v)", lvl.Air != nil)
			}
			h := sh.hull()
			eng := h.EngineRoom()
			breach(lvl, nil, eng, 1)
			at := sh.breaches()
			if len(at) != 1 {
				t.Fatalf("%d breaches, want 1", len(at))
			}
			sh.updateAir(lvl, n)
			if none, all := roomTilesAirless(lvl, eng); none != all {
				t.Fatalf("engine room: %d of %d tiles without air", none, all)
			}
			for _, r := range h.Rooms() {
				if r.Index == eng.Index {
					continue
				}
				if none, _ := roomTilesAirless(lvl, r); none != 0 {
					t.Fatalf("room %d (%d,%d): %d tiles without air, the breach is in the engine room", r.Index, r.X, r.Y, none)
				}
			}
			for _, dw := range h.Doorways() {
				if dw.Joins(eng) && lvl.Airless(dw.X, dw.Y, ship.HullDeck) {
					t.Fatalf("doorway %d,%d of the engine room has no air (the room beside it has)", dw.X, dw.Y)
				}
			}
			workerai.PatchBreach(lvl, at[0][0], at[0][1], at[0][2])
			comps := findCompartments(lvl, h)
			refill := refillTicks(airCfg(), len(comps.list[comps.at(eng.X+1, eng.Y+1, ship.HullDeck)].tiles)) // by its size
			for done := 0; done < refill; done += n {
				sh.updateAir(lvl, n)
				if done+n < refill && !lvl.Airless(eng.X+1, eng.Y+1, ship.HullDeck) {
					t.Fatalf("the engine room has air %d ticks after the patch, want %d", done+n, refill)
				}
			}
			sh.updateAir(lvl, n)
			if lvl.Air.Any() {
				t.Fatalf("tiles still without air %d ticks after the patch", refill+n)
			}
		})
	}
}

// A door seals; a compartment open at the level's edge or onto a tile
// with nothing to stand on has no air.
func TestAirDoorsAndOpenEdges(t *testing.T) {
	lvl := world.NewLevel(12, 5, 1)
	for y := 0; y < 5; y++ {
		for x := 0; x < 12; x++ {
			if y == 0 || y == 4 || x == 0 || x == 11 || x == 5 {
				lvl.SetFloor(x, y, 0, "hull_floor", 0)
				lvl.SetMiddle(x, y, 0, "hull_wall", 0)
				continue
			}
			lvl.SetFloor(x, y, 0, "hull_floor", 0)
		}
	}
	lvl.ClearMiddle(5, 2, 0) // a gap in the middle wall
	comps := findCompartments(lvl, nil)
	if a, b := comps.at(2, 2, 0), comps.at(8, 2, 0); a < 0 || a != b {
		t.Fatalf("the two halves joined by a gap are compartments %d and %d", a, b)
	}
	if comps.list[comps.at(2, 2, 0)].vented {
		t.Fatal("a closed room is open to space")
	}
	// Space beyond the right wall's gap: open.
	lvl.SetMiddle(11, 2, 0, "space", 0)
	comps = findCompartments(lvl, nil)
	if !comps.list[comps.at(2, 2, 0)].vented {
		t.Fatal("a compartment open onto space has air")
	}
	// A door in the middle gap seals the left half from it.
	door, err := factory.Create("airlock", 5, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	lvl.AddEntity(door)
	comps = findCompartments(lvl, nil)
	if a, b := comps.at(2, 2, 0), comps.at(8, 2, 0); a == b || comps.list[a].vented || !comps.list[b].vented {
		t.Fatalf("with a door between: compartments %d and %d, left open %v, right open %v", a, b, comps.list[a].vented, comps.list[b].vented)
	}
}

// airRun is breachRun on the colony ship with its engine room breached at
// one corner and its air looked at: one Labourer awake, out of any gear
// that resists vacuum.
func airRun(t *testing.T) (*WorldManager, *MainState, *ecs.Entity) {
	t.Helper()
	_, wm, ms, e := breachRun(t, ship.ColonyID, 1)
	sh := soleShip(wm)
	sh.updateAir(sh.level(), stationsCfg().SampleTicks)
	return wm, ms, e
}

// engineMiddle is a free floor tile inside the engine room.
func engineMiddle(t *testing.T, sh *playerShip) (int, int) {
	t.Helper()
	r := sh.hull().EngineRoom()
	lvl := sh.level()
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			if lvl.GetSolidEntityAt(x, y, ship.HullDeck) == nil && !world.IsSpaceTile(lvl.GetTilePtr(x, y, ship.HullDeck)) && lvl.Airless(x, y, ship.HullDeck) {
				return x, y
			}
		}
	}
	t.Fatal("no free tile in the engine room")
	return 0, 0
}

// Nobody unprotected routes into a room without air; suited, they do. Work
// there is suited work (decision 25).
func TestAirKeepsTheUnprotectedOut(t *testing.T) {
	wm, _, e := airRun(t)
	sh := soleShip(wm)
	lvl := sh.level()
	x, y := engineMiddle(t, sh)
	from := lvl.GetTilePtr(posX(e), posY(e), ship.HullDeck)
	if lvl.Airless(posX(e), posY(e), ship.HullDeck) {
		t.Fatal("the woken Labourer stands without air")
	}
	to := lvl.GetTilePtr(x, y, ship.HullDeck)
	if steps := fspath.GetPossiblePathForEntity(lvl, e, from, to, nil); steps != nil {
		t.Fatalf("an unprotected person has a route into the engine room without air (%d steps)", len(steps))
	}
	suit, err := factory.Create(workerai.SuitBlueprint, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	workerai.PutOnSuit(e, suit)
	if steps := fspath.GetPossiblePathForEntity(lvl, e, from, to, nil); steps == nil {
		t.Fatal("a suited person has no route into the engine room")
	}
	drive := sh.drive()
	dx, dy, dz, _ := entityXYZ(drive)
	if !workerai.TaskInVacuum(lvl, &task.Task{X: dx, Y: dy, Z: dz}) {
		t.Fatal("work at the drive in an engine room without air is not suited work")
	}
}

// One caught without air walks out to air, and a short dash leaves no
// wound (decisions 24 and 25).
func TestCaughtWithoutAirWalksOut(t *testing.T) {
	wm, _, e := airRun(t)
	sh := soleShip(wm)
	lvl := sh.level()
	x, y := engineMiddle(t, sh)
	moveTo(lvl, e, x, y, ship.HullDeck)
	hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	full := hc.Health
	tick := tickClock(t)
	out := false
	for i := 0; i < 3000 && !out; i++ {
		tick()
		wm.TickBackground(nil)
		out = !lvl.Airless(posX(e), posY(e), ship.HullDeck)
	}
	if !out {
		t.Fatalf("still without air at (%d,%d) after 3000 ticks", posX(e), posY(e))
	}
	for i := 0; i < 100; i++ { // a few more turns: the exposure ends
		tick()
		wm.TickBackground(nil)
	}
	if lost := full - hc.Health; lost > full/5 {
		t.Fatalf("walking out of the engine room cost %d of %d health", lost, full)
	}
	if wc := components.WoundsOf(e); wc != nil && len(wc.List) > 0 {
		t.Fatalf("a short dash out left a wound: %v", wc.List)
	}
}

// Held without air, a person loses a health every harm_turns of their
// turns; got out, the loss names a vacuum wound; kept there, they die "of
// lack of air" (decision 24).
func TestAirHarmWoundAndDeath(t *testing.T) {
	wm, _, e := airRun(t)
	sh := soleShip(wm)
	lvl := sh.level()
	x, y := engineMiddle(t, sh)
	moveTo(lvl, e, x, y, ship.HullDeck)
	wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
	wc.RogueControlled = true // held there: the player's direct control does not flee
	hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	full := hc.Health
	tick := tickClock(t)
	for i := 0; i < 20000 && full-hc.Health < full*2/5; i++ {
		tick()
		wm.TickBackground(nil)
	}
	if lost := full - hc.Health; lost < full*2/5 {
		t.Fatalf("lost %d of %d health in 20000 ticks without air", lost, full)
	}
	ax, ay := sh.hull().StartRoom().X+1, sh.hull().StartRoom().Y+1
	for lvl.GetSolidEntityAt(ax, ay, ship.HullDeck) != nil {
		ax++
	}
	moveTo(lvl, e, ax, ay, ship.HullDeck)
	for i := 0; i < 100; i++ {
		tick()
		wm.TickBackground(nil)
	}
	wd := components.WoundsOf(e)
	if wd == nil || len(wd.List) != 1 || wd.List[0].Kind != "vacuum" || wd.List[0].Severity != "serious" {
		t.Fatalf("after losing two fifths of their health without air, wounds %+v, want one serious vacuum wound", wd)
	}
	moveTo(lvl, e, x, y, ship.HullDeck)
	for i := 0; i < 40000 && !e.HasComponent(rlcomponents.Dead) && hc.Health > 0; i++ {
		tick()
		wm.TickBackground(nil)
	}
	if hc.Health > 0 {
		t.Fatalf("alive at %d health after 40000 ticks without air", hc.Health)
	}
	if wd := components.WoundsOf(e); wd == nil || wd.DiedOf != "lack of air" {
		t.Fatalf("died of %q, want lack of air", wd.DiedOf)
	}
}

// A pod in a room without air will not open (decision 26).
func TestPodWillNotOpenWithoutAir(t *testing.T) {
	wm, _, _ := airRun(t)
	sh := soleShip(wm)
	lvl := sh.level()
	room := sh.hull().PodRooms()[0]
	breach(lvl, nil, room, 1)
	sh.updateAir(lvl, stationsCfg().SampleTicks)
	var pod *ecs.Entity
	for _, p := range podsIn(sh.pods(), room) {
		if components.StasisPodOf(p).Sleeper != nil {
			pod = p
			break
		}
	}
	if pod == nil {
		t.Fatal("no sleeper in the crew's pod room")
	}
	if got := wm.wakeReason(pod); got != noAirPod {
		t.Fatalf("waking a pod without air: %q, want %q", got, noAirPod)
	}
}

func posX(e *ecs.Entity) int { x, _, _, _ := entityXYZ(e); return x }
func posY(e *ecs.Entity) int { _, y, _, _ := entityXYZ(e); return y }
