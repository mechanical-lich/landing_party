package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/airlock"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Using an airlock (ship_stations_plan.md, "Using the airlock").

// lockDoors is the inner and outer door of the one airlock on lvl.
func lockDoors(t *testing.T, lvl *world.Level) (inner, outer *ecs.Entity) {
	t.Helper()
	inner, outer, room := airlockDoorsOf(lvl)
	if len(airlock.Doors(lvl)) != 2 || len(room) == 0 {
		t.Fatal("no airlock of two doors with a room between")
	}
	return inner, outer
}

// lockRoom is the floor between them.
func lockRoom(lvl *world.Level) [][3]int {
	_, _, room := airlockDoorsOf(lvl)
	return room
}

// The owner's five steps, by orders alone: the party lands outside the
// airlock, forces the outer door (locked against them) and the chamber loses
// its air; they go in together, the door is ordered shut, the chamber has
// air again, the inner door is ordered open and they are in. The ship keeps
// its air throughout, and no door moves without an order.
func TestBoardingThroughTheAirlock(t *testing.T) {
	_, wm, _, ms, party, _ := gantryScene(t, 4)
	lvl := ms.level
	for _, e := range presenceBodies(lvl, "fp777") {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	setHour(wm, 9)
	for _, e := range party {
		setDrafted(e, true) // off shift, they answer no order
	}
	inner, outer := lockDoors(t, lvl)
	gantry := gantryTiles(lvl, doorPlaces(lvl), findCompartments(lvl, nil))
	for _, e := range party {
		if x, y, z, _ := entityXYZ(e); !gantry[[3]int{x, y, z}] || !workerai.AirProtected(e) {
			t.Fatalf("a party member at %d,%d: on the gantry %v, protected %v", x, y, gantry[[3]int{x, y, z}], workerai.AirProtected(e))
		}
	}
	for _, e := range airlock.Doors(lvl) {
		if ms.airlockHeld(e) != (e == outer) {
			t.Errorf("held %v, outer %v", ms.airlockHeld(e), e == outer)
		}
	}
	chamber := lockRoom(lvl)
	if len(chamber) != 6 {
		t.Fatalf("%d tiles of chamber", len(chamber))
	}
	air := func() bool { return !lvl.Airless(chamber[0][0], chamber[0][1], chamber[0][2]) }
	hull := lvl.Regions["boarding_ship"][0]
	until := func(what string, limit int, ok func() bool) {
		t.Helper()
		for i := 0; i < limit && !ok(); i++ {
			stepRun(wm, ms, 1)
			if lvl.Airless(hull[0], hull[1], hull[2]) {
				t.Fatalf("%s: the ship lost its air", what)
			}
		}
		if !ok() {
			t.Fatalf("%s: not in %d ticks", what, limit)
		}
	}
	stepRun(wm, ms, 20)
	if !air() {
		t.Fatal("the chamber starts without air")
	}
	// The inner door cannot be reached from outside: the order waits.
	ms.clickAirlock(inner)
	ix, iy, iz, _ := entityXYZ(inner)
	stepRun(wm, ms, 60)
	if why := ms.taskWaitingAt(ix, iy, iz); airlock.IsOpen(inner) || why != "nobody can reach the door" {
		t.Errorf("the inner door from outside: open %v, waiting %q", airlock.IsOpen(inner), why)
	}
	ms.clickAirlock(outer) // forced: it is held
	until("force the outer door", 3000, func() bool { return airlock.IsOpen(outer) })
	until("the chamber empties", 30, func() bool { return !air() })
	if ms.airlockHeld(outer) {
		t.Error("the lock still holds after it was forced")
	}
	// Not left standing: the way in would open the ship to space.
	for _, q := range ms.MainSettlement.Tasks.GetTasks() {
		if q.X == ix && q.Y == iy && q.Action == task_requests.OpenDoorAction {
			q.Complete()
		}
	}
	in := func() int {
		n := 0
		for _, e := range party {
			if x, y, z, _ := entityXYZ(e); containsTile(chamber, [3]int{x, y, z}) {
				n++
			}
		}
		return n
	}
	for _, c := range chamber[:len(party)] {
		ms.MainSettlement.Tasks.AddTask(&task.Task{X: c[0], Y: c[1], Z: c[2], Escalated: true})
	}
	until("into the chamber", 1500, func() bool { return in() == len(party) })
	stepRun(wm, ms, 600)
	if !airlock.IsOpen(outer) {
		t.Error("the outer door shut with no order")
	}
	ms.clickAirlock(outer)
	until("the outer door is shut", 500, func() bool { return !airlock.IsOpen(outer) })
	if air() {
		t.Error("air in the chamber as its door shuts")
	}
	until("the chamber refills", refillTicks(airCfg(), len(chamber))+20, air)
	if airlock.IsOpen(inner) {
		t.Error("the inner door opened with no order")
	}
	ms.clickAirlock(inner)
	until("the inner door is open", 500, func() bool { return airlock.IsOpen(inner) })
	ms.MainSettlement.Tasks.AddTask(&task.Task{X: hull[0] - 4, Y: hull[1], Z: hull[2], Escalated: true})
	until("aboard", 2000, func() bool {
		for _, e := range party {
			x, y, z, _ := entityXYZ(e)
			if !gantry[[3]int{x, y, z}] && !containsTile(chamber, [3]int{x, y, z}) && [3]int{x, y, z} != [3]int{ix, iy, iz} {
				return true
			}
		}
		return false
	})
}

// Every hull boarded and each of the player's own: with one door open the
// other holds the ship's air, with both forced open the ship has none and
// says so, and shut again each refills in a time by its size.
func TestAirlockDoorsAndTheAir(t *testing.T) {
	useContentTables(t)
	for _, k := range boardedClasses {
		for seed := int64(1); seed <= 10; seed++ {
			lvl := boardedHull(t, k.class, k.w, k.h, seed)
			at := lvl.Regions["boarding_ship"][0]
			what := fmt.Sprintf("%s %dx%d seed %d", k.class, k.w, k.h, seed)
			if !finishBoardedHull(lvl, at[0]-k.w/2, at[1]-k.h/2, k.w, k.h, at[2]) {
				t.Errorf("%s: no room for a landing outside", what)
				continue
			}
			inner, outer := lockDoors(t, lvl)
			var a deckAir
			a.update(lvl, nil, 0)
			room := lockRoom(lvl)
			ch, refill := room[0], refillTicks(airCfg(), len(room))
			ix, iy, _, _ := entityXYZ(inner)
			ox, oy, _, _ := entityXYZ(outer)
			aboard := [3]int{ix - (ox-ix)/ship.ChamberReach, iy - (oy-iy)/ship.ChamberReach, at[2]}
			look := func(step string, chamber, aired bool) {
				t.Helper()
				if c, s := !lvl.Airless(ch[0], ch[1], ch[2]), !lvl.Airless(aboard[0], aboard[1], aboard[2]); c != chamber || s != aired || (len(a.in) > 0) == aired {
					t.Errorf("%s, %s: air in the chamber %v, the ship %v, %d rooms told of", what, step, c, s, len(a.in))
				}
			}
			step := func(n int) {
				for i := 0; i < n; i++ {
					a.step(lvl, nil)
				}
			}
			look("shut", true, true)
			airlock.Open(outer)
			step(10)
			look("outer open", false, true)
			airlock.Shut(outer)
			step(10)
			look("outer just shut", false, true)
			step(refill + 10)
			look("refilled", true, true)
			airlock.Open(inner)
			step(10)
			look("inner open", true, true)
			airlock.Open(outer)
			step(10)
			look("both open", false, false)
			airlock.Shut(outer)
			step(refill + 20)
			look("both open, then the outer shut", false, false)
			step(airCfg().RefillTicks)
			look("the ship refilled", true, true)
		}
	}
}

// An order to open waits for nothing but somebody to reach the door: with
// the outer door open, the inner one opens to an order and the ship's air
// goes. A close waits for the doorway to be clear.
func TestAirlockOrdersHaveNoInterlock(t *testing.T) {
	_, wm, _, ms, party, _ := gantryScene(t, 1)
	lvl := ms.level
	for _, e := range presenceBodies(lvl, "fp777") {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	setHour(wm, 9)
	inner, outer := lockDoors(t, lvl)
	setDrafted(party[0], true) // answers whatever the hour
	hull := lvl.Regions["boarding_ship"][0]
	airlock.Open(outer)
	stepRun(wm, ms, 10)
	ms.clickAirlock(inner)
	for i := 0; i < 1500 && !airlock.IsOpen(inner); i++ {
		stepRun(wm, ms, 1)
	}
	if !airlock.IsOpen(inner) || !airlock.IsOpen(outer) {
		t.Fatalf("inner open %v, outer open %v, want both", airlock.IsOpen(inner), airlock.IsOpen(outer))
	}
	stepRun(wm, ms, 20)
	if !lvl.Airless(hull[0], hull[1], hull[2]) {
		t.Error("both doors open and the ship has air")
	}
	x, y, z, _ := entityXYZ(outer)
	at := lvl.Regions["starting_floor"][0]
	lvl.PlaceEntity(at[0], at[1], at[2], party[0])
	guest, err := factory.Create("colonist", x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	guest.RemoveComponent(rlcomponents.Initiative)
	guest.AddComponent(&rlcomponents.InitiativeComponent{DefaultValue: 1 << 30, Ticks: 1 << 30})
	lvl.AddEntity(guest)
	ms.clickAirlock(outer)
	stepRun(wm, ms, 60)
	if w := ms.taskWaitingAt(x, y, z); !airlock.IsOpen(outer) || w != "someone is in the doorway" {
		t.Errorf("a close on somebody in the doorway: open %v, waits for %q", airlock.IsOpen(outer), w)
	}
}

// An airlock door built aboard a ship is the same as its own: shut, and
// opened by order. One built on the ground opens by itself, as it always
// has.
func TestBuiltAirlockDoor(t *testing.T) {
	builds, _ := useRealCosts(t)
	for _, aboard := range []bool{true, false} {
		c := newE2EColony(t)
		lvl := c.ms.level
		if aboard {
			lvl.Air = world.NewAirMap(lvl.Width, lvl.Height, lvl.GetDepth())
		}
		c.addChest(t, 2, 0, map[string]int{"metal": 20, "crystal": 10})
		x, y := e2eWidth-3, 2
		c.ms.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.BuildAction, X: x, Y: y, Z: 0,
			Data: task_requests.BuildRequest{Type: "airlock", X: x, Y: y, Z: 0, Required: builds["airlock"].BuildTime}})
		var door *ecs.Entity
		c.tickUntil(t, "an airlock door built", func() bool {
			if e := lvl.GetSolidEntityAt(x, y, 0); e != nil && e.Blueprint == "airlock" {
				door = e
			}
			return door != nil
		})
		d := door.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
		if got := airlock.At(lvl, x, y, 0) == door; got != aboard || d.Locked != aboard {
			t.Fatalf("aboard %v: an airlock door %v, locked %v", aboard, got, d.Locked)
		}
		if !aboard {
			continue
		}
		c.ms.clickAirlock(door) // not held: opens to an order
		c.tickUntil(t, "it opens", func() bool { return airlock.IsOpen(door) })
	}
}

// Two airlock doors make an airlock of a room of any size between them, and
// it refills by its size, never slower than refill_ticks. One alone onto
// space has no buffer.
func TestAirlockOfAnySize(t *testing.T) {
	cfg := airCfg()
	const h, home = 7, 12
	for _, deep := range []int{1, 3, 9} {
		w := deep + home + 4
		lvl := world.NewLevel(w, h, 1)
		wall := func(x, y int) bool {
			return y == 0 || y == h-1 || x == 1 || x == deep+2 || x == w-1
		}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				lvl.SetFloor(x, y, 0, "hull_floor", 0)
				if x == 0 {
					lvl.SetMiddle(x, y, 0, "space", 0)
				} else if wall(x, y) {
					lvl.SetMiddle(x, y, 0, "hull_wall", 0)
				}
			}
		}
		var doors []*ecs.Entity
		for _, x := range []int{1, deep + 2} {
			lvl.ClearMiddle(x, 3, 0)
			e, err := factory.Create("airlock", x, 3, 0)
			if err != nil {
				t.Fatal(err)
			}
			airlock.Fit(e)
			lvl.AddEntity(e)
			doors = append(doors, e)
		}
		outer, inner := doors[0], doors[1]
		var a deckAir
		a.update(lvl, nil, 0)
		look := func(step string, room, aired bool, told int) {
			t.Helper()
			if r, s := !lvl.Airless(2, 3, 0), !lvl.Airless(w-2, 3, 0); r != room || s != aired || len(a.in) != told {
				t.Errorf("%d deep, %s: air in the room %v, the ship %v, %d told of", deep, step, r, s, len(a.in))
			}
		}
		step := func(n int) {
			for i := 0; i < n; i++ {
				a.step(lvl, nil)
			}
		}
		n := refillTicks(cfg, deep*(h-2))
		if n > cfg.RefillTicks || deep == 1 && n >= cfg.RefillTicks {
			t.Errorf("%d tiles refill in %d ticks of %d", deep*(h-2), n, cfg.RefillTicks)
		}
		look("shut", true, true, 0)
		airlock.Open(outer)
		step(10)
		look("the outer open", false, true, 0)
		airlock.Shut(outer)
		step(n - 20)
		look("refilling", false, true, 0)
		step(40)
		look("refilled", true, true, 0)
		airlock.Open(outer)
		airlock.Open(inner)
		step(10)
		look("both open", false, false, 1)
	}
}

// Aboard the player's own ship the inner door opens to a click and lets
// someone of any job into the chamber and shuts on a close order; no order
// on the outer one is taken from inside the ship.
func TestOwnAirlockTakesOrders(t *testing.T) {
	_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: "military", Crew: "standard"})
	sh := soleShip(wm)
	ms, lvl := sh.ms, sh.level()
	wakeCrew(t, wm, 2)
	setHour(wm, 9)
	inner, outer := lockDoors(t, lvl)
	if ms.airlockHeld(inner) || ms.airlockHeld(outer) {
		t.Error("the ship's own airlock is held against its crew")
	}
	for _, e := range sh.colonists() {
		workerai.SetJob(e, workerai.MedicJob)
	}
	ox, oy, oz, _ := entityXYZ(outer)
	ms.clickAirlock(outer)
	stepRun(wm, ms, 100)
	if w := ms.taskWaitingAt(ox, oy, oz); airlock.IsOpen(outer) || !strings.HasPrefix(w, "nobody") {
		t.Errorf("the outer door from inside the ship: open %v, waiting %q", airlock.IsOpen(outer), w)
	}
	ms.clickAirlock(inner)
	for i := 0; i < 3000 && !airlock.IsOpen(inner); i++ {
		stepRun(wm, ms, 1)
	}
	if !airlock.IsOpen(inner) {
		t.Fatal("nobody opened the inner door")
	}
	ms.clickAirlock(inner)
	closed := false
	for i := 0; i < 200 && !closed; i++ {
		stepRun(wm, ms, 1)
		closed = !airlock.IsOpen(inner)
	}
	if !closed {
		t.Error("nobody closed the inner door")
	}
}

// With both doors of a ship of the player's forced open, the room its
// airlock is on has no air and is named; the hull map's doorways hold the
// rest.
func TestOwnAirlockForcedOpenEmptiesItsRoom(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
		sh := soleShip(wm)
		lvl := sh.level()
		inner, outer := lockDoors(t, lvl)
		airlock.Open(outer)
		sh.updateAir(lvl, 10)
		if names, _ := sh.ms.airlessRooms(sh); len(names) != 0 {
			t.Errorf("%s: the outer door open and no air in %v", v.ID, names)
		}
		airlock.Open(inner)
		sh.updateAir(lvl, 10)
		if names, _ := sh.ms.airlessRooms(sh); len(names) != 1 || !strings.EqualFold(names[0], "Engine room") {
			t.Errorf("%s: both doors open and no air in %v, want the engine room", v.ID, names)
		}
	}
}

// A save keeps an airlock's doors as they stand and the orders on them.
func TestAirlockSaved(t *testing.T) {
	_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: "military", Crew: "standard"})
	sh := soleShip(wm)
	inner, outer := lockDoors(t, sh.level())
	airlock.Open(outer)
	components.AirlockDoorOf(outer).ByOrder = true
	components.AirlockDoorOf(inner).Held = true
	sh.ms.orderDoor(inner, task_requests.ForceDoorAction)
	tasks := sh.ms.MainSettlement.Tasks.GetTasks()
	forced := tasks[len(tasks)-1]
	req := forced.Data.(task_requests.DoorRequest)
	req.Progress = 5
	forced.Data = req

	sh = soleShip(reloadCampaign(t, wm))
	inner, outer = lockDoors(t, sh.level())
	if !airlock.IsOpen(outer) || outer.HasComponent(rlcomponents.Solid) || !components.AirlockDoorOf(outer).ByOrder {
		t.Errorf("the open outer door came back %+v", components.AirlockDoorOf(outer))
	}
	if airlock.IsOpen(inner) || !components.AirlockDoorOf(inner).Held {
		t.Errorf("the shut inner door came back %+v", components.AirlockDoorOf(inner))
	}
	found := false
	for _, q := range sh.ms.MainSettlement.Tasks.GetTasks() {
		if q.Action == task_requests.ForceDoorAction {
			got, ok := q.Data.(task_requests.DoorRequest)
			found = ok && got == req
		}
	}
	if !found {
		t.Error("the order to force it was lost, or its work")
	}
}
