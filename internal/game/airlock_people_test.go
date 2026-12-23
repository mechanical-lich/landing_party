package game

import (
	"math/rand"
	"testing"
	"time"

	"github.com/mechanical-lich/landing_party/internal/airlock"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// People working an airlock on their way through (ship_stations_plan.md,
// "People work the airlock themselves").

// lockScene is a party on the gantry of a rival's ship, drafted, its crew
// dead.
type lockScene struct {
	t            *testing.T
	wm           *WorldManager
	ms           *MainState
	lvl          *world.Level
	party        []*ecs.Entity
	inner, outer *ecs.Entity
	chamber      [][3]int
	hull         [3]int
	ticks        int
	waits        map[string]bool // every line somebody waited with
}

func newLockScene(t *testing.T, n int) *lockScene {
	t.Helper()
	return lockSceneWith(t, n, nil)
}

// lockSceneWith is newLockScene with one of the crew alive, put in foe.
func lockSceneWith(t *testing.T, n int, foe **ecs.Entity) *lockScene {
	t.Helper()
	_, wm, _, ms, party, _ := gantryScene(t, n)
	s := &lockScene{t: t, wm: wm, ms: ms, lvl: ms.level, party: party, waits: map[string]bool{}}
	for i, e := range presenceBodies(s.lvl, "fp777") {
		if i == 0 && foe != nil {
			*foe = e
			e.RemoveComponent(rlcomponents.Initiative) // it stands there
			continue
		}
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	setHour(wm, 9)
	for _, e := range party {
		setDrafted(e, true)
	}
	// Stopped orders come back after five seconds of the game's time.
	start := time.Now()
	task.SetClock(func() time.Time { return start.Add(time.Duration(s.ticks) * time.Second / 60) })
	t.Cleanup(func() { task.SetClock(nil) })
	s.inner, s.outer = lockDoors(t, s.lvl)
	s.chamber = lockRoom(s.lvl)
	s.hull = s.lvl.Regions["boarding_ship"][0]
	s.run(1)
	return s
}

// run steps n ticks, holding the rules at each: never both doors open, the
// ship never without air, nobody hurt by the want of it.
func (s *lockScene) run(n int) {
	s.t.Helper()
	for i := 0; i < n; i++ {
		stepRun(s.wm, s.ms, 1)
		s.ticks++
		if airlock.IsOpen(s.inner) && airlock.IsOpen(s.outer) {
			s.t.Fatalf("tick %d: both doors open", s.ticks)
		}
		if s.lvl.Airless(s.hull[0], s.hull[1], s.hull[2]) {
			s.t.Fatalf("tick %d: the ship lost its air", s.ticks)
		}
		for _, e := range s.party {
			if l := workerai.AirlockLine(e); l != "" {
				s.waits[l] = true
			}
			if workerai.CaughtWithoutAir(s.lvl, e) {
				s.t.Fatalf("tick %d: %s caught without air", s.ticks, colonistName(e))
			}
		}
	}
}

func (s *lockScene) until(what string, limit int, ok func() bool) int {
	s.t.Helper()
	from := s.ticks
	for i := 0; i < limit && !ok(); i++ {
		s.run(1)
	}
	if !ok() {
		for _, e := range s.party {
			x, y, z, _ := entityXYZ(e)
			wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
			s.t.Logf("%s at %d,%d,%d task %+v %q", colonistName(e), x, y, z, wc.CurrentTask, workerai.AirlockLine(e))
		}
		s.t.Fatalf("%s: not in %d ticks (inner open %v, outer open %v)", what, limit, airlock.IsOpen(s.inner), airlock.IsOpen(s.outer))
	}
	return s.ticks - from
}

func (s *lockScene) force() {
	s.t.Helper()
	s.ms.clickAirlock(s.outer)
	s.until("force the door", 3000, func() bool { return airlock.IsOpen(s.outer) })
}

// send orders one Move Here a person onto n free tiles round (x, y).
func (s *lockScene) send(x, y, z int) {
	s.t.Helper()
	left := len(s.party)
	for r := 0; r < 6 && left > 0; r++ {
		for dy := -r; dy <= r && left > 0; dy++ {
			for dx := -r; dx <= r && left > 0; dx++ {
				if max(dx, -dx, dy, -dy) != r || classifyAir(s.lvl, x+dx, y+dy, z) != airFloor || s.lvl.GetSolidEntityAt(x+dx, y+dy, z) != nil || !s.sameSide(x, y, x+dx, y+dy) {
					continue
				}
				s.ms.MainSettlement.Tasks.AddTask(&task.Task{X: x + dx, Y: y + dy, Z: z, Escalated: true})
				left--
			}
		}
	}
	if left > 0 {
		s.t.Fatalf("no room for %d round %d,%d", left, x, y)
	}
}

// sameSide reports two tiles both inside the ship, or both out on the gantry.
func (s *lockScene) sameSide(ax, ay, bx, by int) bool {
	return s.outside(ax, ay) == s.outside(bx, by) && !containsTile(s.chamber, [3]int{bx, by, s.hull[2]})
}

func (s *lockScene) outside(x, y int) bool {
	return gantryTiles(s.lvl, doorPlaces(s.lvl), findCompartments(s.lvl, nil))[[3]int{x, y, s.hull[2]}]
}

func (s *lockScene) count(in func(p [3]int) bool) int {
	n := 0
	for _, e := range s.party {
		if x, y, z, _ := entityXYZ(e); in([3]int{x, y, z}) {
			n++
		}
	}
	return n
}

func (s *lockScene) aboard(p [3]int) bool {
	ix, iy, iz, _ := entityXYZ(s.inner)
	ox, oy, _, _ := entityXYZ(s.outer)
	return !containsTile(s.chamber, p) && p != [3]int{ix, iy, iz} && p != [3]int{ox, oy, iz} && !s.outside(p[0], p[1])
}

// A party ordered into a rival's ship waits for its locked door, which says
// so; forced, they go in by themselves, the ship's air kept, every door shut
// behind them, their space suits on; and ordered back they come out the
// same way.
func TestPartyWalksThroughTheAirlock(t *testing.T) {
	for _, n := range []int{1, 3, 5} {
		s := newLockScene(t, n)
		s.send(s.hull[0]-4, s.hull[1], s.hull[2])
		s.run(400)
		if got := s.count(func(p [3]int) bool { return s.outside(p[0], p[1]) }); got != n || airlock.IsOpen(s.outer) {
			t.Fatalf("%d of %d still outside a locked door, open %v", got, n, airlock.IsOpen(s.outer))
		}
		said := false
		for i := 0; i < 20 && !said; i++ {
			for _, q := range s.ms.MainSettlement.Tasks.GetTasks() {
				said = said || s.ms.taskWaitingAt(q.X, q.Y, q.Z) == "the airlock is locked: force it"
			}
			s.run(1)
		}
		if !said {
			t.Errorf("%d: no order beyond the lock says it is locked", n)
		}
		s.force()
		in := s.until("aboard", 4000, func() bool { return s.count(s.aboard) == n })
		s.until("both doors shut", 300, func() bool { return !airlock.IsOpen(s.inner) && !airlock.IsOpen(s.outer) })
		t.Logf("%d in, %d ticks from the door forced; waits %v", n, in, s.waits)
		s.run(600)
		for _, e := range s.party {
			if !workerai.AirProtected(e) {
				t.Errorf("%s took their suit off aboard", colonistName(e))
			}
		}
		if got := s.count(s.aboard); got != n {
			t.Errorf("%d of %d stayed aboard", got, n)
		}
		s.waits = map[string]bool{}
		at := s.lvl.Regions["starting_floor"][0]
		s.send(at[0], at[1], at[2])
		out := s.until("back out", 4000, func() bool {
			return s.count(func(p [3]int) bool { return s.outside(p[0], p[1]) }) == n
		})
		s.until("both doors shut again", 300, func() bool { return !airlock.IsOpen(s.inner) && !airlock.IsOpen(s.outer) })
		t.Logf("%d out in %d ticks; waits %v", n, out, s.waits)
	}
}

// moveHere orders somebody to (x, y, z) as the player's click does.
func (s *lockScene) moveHere(p [3]int) *task.Task {
	q := &task.Task{X: p[0], Y: p[1], Z: p[2], Escalated: true}
	s.ms.MainSettlement.Tasks.AddTask(q)
	return q
}

func (s *lockScene) put(e *ecs.Entity, p [3]int) { s.lvl.PlaceEntity(p[0], p[1], p[2], e) }

func (s *lockScene) at(e *ecs.Entity) [3]int {
	x, y, z, _ := entityXYZ(e)
	return [3]int{x, y, z}
}

// besideDoor is the tile next to e on the side the ship, or space, is.
func (s *lockScene) besideDoor(e *ecs.Entity) [3]int {
	p := s.at(e)
	for _, d := range fourSides {
		n := [3]int{p[0] + d[0], p[1] + d[1], p[2]}
		if !containsTile(s.chamber, n) && classifyAir(s.lvl, n[0], n[1], n[2]) == airFloor {
			return n
		}
	}
	s.t.Fatal("no floor beside the door")
	return p
}

// An attack ordered on somebody inside waits for the lock and leaves the
// party free to force it; then they go in to them.
func TestAttackPastTheAirlockWaitsForTheLock(t *testing.T) {
	var target *ecs.Entity
	s := lockSceneWith(t, 1, &target)
	inv := s.party[0].GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	inv.LeftHand, inv.RightHand = nil, nil // no gun: shots pass through doors
	hc := target.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	hc.MaxHealth, hc.Health = 10000, 10000
	s.put(target, [3]int{s.hull[0], s.hull[1], s.hull[2]})
	q := &task.Task{Action: task_requests.AttackAction, Data: target, X: s.hull[0], Y: s.hull[1], Z: s.hull[2], Escalated: true}
	s.ms.MainSettlement.Tasks.AddTask(q)
	said := false
	for i := 0; i < 100; i++ {
		s.run(1)
		said = said || s.ms.taskWaitingAt(q.X, q.Y, q.Z) == "the airlock is locked: force it"
	}
	if !said || airlock.IsOpen(s.outer) {
		t.Errorf("an attack past the lock: said so %v, door open %v", said, airlock.IsOpen(s.outer))
	}
	s.force()
	s.until("in to the enemy", 1500, func() bool { return s.aboard(s.at(s.party[0])) })
}

// A door the player ordered open is left open by whoever walks through, and
// says so; another door waits for it. Ordered shut, it is one like any other.
func TestDoorOrderedOpenStaysOpen(t *testing.T) {
	s := newLockScene(t, 1)
	s.force()
	if components.AirlockDoorOf(s.outer).ByOrder {
		t.Error("a forced door counts as ordered open")
	}
	s.ms.clickAirlock(s.outer)
	s.until("shut by order", 500, func() bool { return !airlock.IsOpen(s.outer) })
	s.ms.clickAirlock(s.outer)
	s.until("open by order", 500, func() bool { return airlock.IsOpen(s.outer) })
	held := func() bool {
		for _, l := range s.ms.airlockHover(s.outer) {
			if l == "Held open by your order." {
				return true
			}
		}
		return false
	}
	if !held() {
		t.Error("the door does not say whose order holds it open")
	}
	s.moveHere(s.besideDoor(s.inner))
	s.until("waits at the inner door", 500, func() bool { return s.waits["Airlock: waiting, the outer door is open"] })
	s.run(400)
	if !airlock.IsOpen(s.outer) || !containsTile(s.chamber, s.at(s.party[0])) {
		t.Errorf("held open %v, they stand at %v", airlock.IsOpen(s.outer), s.at(s.party[0]))
	}
	s.ms.clickAirlock(s.outer)
	s.until("goes on in once it is ordered shut", 1500, func() bool { return s.aboard(s.at(s.party[0])) })
	if held() || components.AirlockDoorOf(s.outer).ByOrder {
		t.Error("the order still holds a door shut again")
	}
}

// Nobody opens the door onto space on somebody unprotected in the chamber,
// and whoever waits names them.
func TestOuterDoorWaitsForTheUnprotected(t *testing.T) {
	s := newLockScene(t, 2)
	s.force()
	s.ms.clickAirlock(s.outer)
	s.until("shut again", 500, func() bool { return !airlock.IsOpen(s.outer) })
	s.until("the chamber has air", 400, func() bool { return !s.lvl.Airless(s.chamber[0][0], s.chamber[0][1], s.chamber[0][2]) })
	bare, goer := s.party[0], s.party[1]
	stripVacuumGear(bare)
	if workerai.AirProtected(bare) {
		t.Fatal("still protected")
	}
	s.put(bare, s.chamber[0])
	bare.RemoveComponent(rlcomponents.Initiative)
	bare.AddComponent(&rlcomponents.InitiativeComponent{DefaultValue: 1 << 30, Ticks: 1 << 30})
	s.put(goer, s.besideDoor(s.inner))
	s.moveHere(s.besideDoor(s.outer))
	want := "Airlock: waiting for " + colonistName(bare) + ", who has no suit"
	s.until("waits for them", 600, func() bool { return s.waits[want] })
	s.run(300)
	if airlock.IsOpen(s.outer) || s.outside(s.at(goer)[0], s.at(goer)[1]) {
		t.Error("the outer door opened on somebody with no suit")
	}
	s.put(bare, [3]int{s.hull[0], s.hull[1], s.hull[2]})
	s.until("out once they are gone", 1200, func() bool { return s.outside(s.at(goer)[0], s.at(goer)[1]) })
}

// Somebody caught without air in the chamber does not wait for it to refill:
// they open the inner door, and the ship's air fills it.
func TestCaughtInTheChamber(t *testing.T) {
	s := newLockScene(t, 1)
	e := s.party[0]
	airlock.Open(s.outer)
	s.lvl.Airlocks.Look()
	stripVacuumGear(e)
	s.put(e, s.chamber[0])
	for i := 0; i < 80 && !s.aboard(s.at(e)); i++ {
		stepRun(s.wm, s.ms, 1)
		if airlock.IsOpen(s.inner) && airlock.IsOpen(s.outer) {
			t.Fatal("both doors open")
		}
	}
	if workerai.CaughtWithoutAir(s.lvl, e) || airlock.IsOpen(s.outer) {
		t.Errorf("at %v after 80 ticks, no air %v, outer open %v", s.at(e), workerai.CaughtWithoutAir(s.lvl, e), airlock.IsOpen(s.outer))
	}
}

// Someone who waits too long for the same thing lets their order go back in
// the queue, still to be done.
func TestAirlockGivesUpWaiting(t *testing.T) {
	s := newLockScene(t, 1)
	s.force()
	components.AirlockDoorOf(s.outer).ByOrder = true
	q := s.moveHere(s.besideDoor(s.inner))
	line := "Airlock: waiting, the outer door is open"
	s.until("waits", 500, func() bool { return s.waits[line] })
	n := s.until("gives up", 1500, func() bool { return !q.InProgress })
	if turns := n / 10; q.Completed || turns < airCfg().AirlockGiveUp-2 || turns > airCfg().AirlockGiveUp+2 {
		t.Errorf("done %v after %d turns, want back in the queue after %d", q.Completed, turns, airCfg().AirlockGiveUp)
	}
	if l := workerai.AirlockLine(s.party[0]); l != "" {
		t.Errorf("still says %q", l)
	}
}

// A door opened and shut between two looks at the air empties the chamber
// all the same, and a look between two takes nothing off a refill.
func TestAirlockDoorMovedBetweenLooks(t *testing.T) {
	s := newLockScene(t, 1)
	air := func() bool { return !s.lvl.Airless(s.chamber[0][0], s.chamber[0][1], s.chamber[0][2]) }
	refill := refillTicks(airCfg(), len(s.chamber))
	for phase := 0; phase < 10; phase++ {
		s.until("air", refill+20, air)
		s.run(1)
		airlock.Open(s.outer)
		s.lvl.Airlocks.Look()
		airlock.Shut(s.outer)
		s.lvl.Airlocks.Look()
		if air() {
			t.Fatalf("phase %d: a door opened and shut went unnoticed", phase)
		}
		if n := s.until("refills", refill+20, air); n < refill-10 || n > refill+10 {
			t.Errorf("phase %d: refilled in %d ticks, want about %d", phase, n, refill)
		}
	}
}

// Every ship of the player's has its airlock noted. Someone sent into the
// chamber opens the door, goes in and leaves it as it is; sent back they
// shut it behind them. No way leads out where there is nothing to stand on.
func TestOwnAirlockIsWalkedThrough(t *testing.T) {
	walked := false
	for _, v := range expedition.Get().Vessels {
		_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
		sh := soleShip(wm)
		lvl := sh.level()
		sh.updateAir(lvl, 0)
		inner, outer := lockDoors(t, lvl)
		if lvl.Airlocks.Rooms() != 1 || !lvl.Airlocks.Own {
			t.Fatalf("%s: %d airlocks noted, own %v", v.ID, lvl.Airlocks.Rooms(), lvl.Airlocks.Own)
		}
		components.AirlockDoorOf(inner).Held = true
		if !fspath.AirlockDoorWorks(lvl.Airlocks, inner) {
			t.Errorf("%s: another's lock counts on a ship of the player's", v.ID)
		}
		components.AirlockDoorOf(inner).Held = false
		if v.ID != "military" {
			continue
		}
		walked = true
		wakeCrew(t, wm, 1)
		setHour(wm, 9)
		e := sh.colonists()[0]
		setDrafted(e, true)
		room := lockRoom(lvl)
		ms := sh.ms
		go1 := func(p [3]int) bool {
			ms.MainSettlement.Tasks.AddTask(&task.Task{X: p[0], Y: p[1], Z: p[2], Escalated: true})
			for i := 0; i < 2500; i++ {
				stepRun(wm, ms, 1)
				if airlock.IsOpen(outer) {
					t.Fatal("the outer door opened")
				}
				if x, y, z, _ := entityXYZ(e); [3]int{x, y, z} == p {
					return true
				}
			}
			return false
		}
		x0, y0, z0, _ := entityXYZ(e)
		if !go1(room[0]) || !airlock.IsOpen(inner) {
			t.Fatalf("sent into the chamber: inner door open %v", airlock.IsOpen(inner))
		}
		if !go1([3]int{x0, y0, z0}) || airlock.IsOpen(inner) {
			t.Errorf("sent back: inner door open %v", airlock.IsOpen(inner))
		}
	}
	if !walked {
		t.Error("nobody walked it")
	}
}

// Nothing is noted where there is no airlock door aboard a ship, an airlock
// built on the ground (a plain door there) or none: nobody's way or step
// changes there.
func TestNoAirlockNotedOnTheGround(t *testing.T) {
	builds, _ := useRealCosts(t)
	c := newE2EColony(t)
	c.addChest(t, 2, 0, map[string]int{"metal": 20, "crystal": 10})
	x, y := e2eWidth-3, 2
	c.ms.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.BuildAction, X: x, Y: y, Z: 0,
		Data: task_requests.BuildRequest{Type: "airlock", X: x, Y: y, Z: 0, Required: builds["airlock"].BuildTime}})
	c.tickUntil(t, "an airlock door built", func() bool {
		if c.ms.level.Airlocks != nil {
			t.Fatal("an airlock noted on the ground")
		}
		e := c.ms.level.GetSolidEntityAt(x, y, 0)
		return e != nil && e.Blueprint == "airlock"
	})
	if c.ms.level.Airlocks != nil || fspath.AirlocksFor(c.ms.level, c.colonist) != nil {
		t.Error("an airlock noted on the ground")
	}
}

// Aboard a ship with an airlock a rival's people plan as if none were noted,
// and a prisoner works none.
func TestAirlocksOnlyForThePlayersPeople(t *testing.T) {
	s := newLockScene(t, 1)
	s.force()
	e := s.party[0]
	from := s.lvl.GetTilePtr(s.at(e)[0], s.at(e)[1], s.at(e)[2])
	to := s.lvl.GetTilePtr(s.hull[0]-4, s.hull[1], s.hull[2])
	route := func() []int {
		fspath.ResetFrameCounter()
		return fspath.GetPossiblePathForEntity(s.lvl, e, from, to, nil)
	}
	if len(route()) == 0 {
		t.Fatal("no way in for one of the player's")
	}
	sc := e.GetComponent(components.Settlement).(*components.SettlementComponent)
	name := sc.Name
	sc.Name = "greys:" + name
	theirs := route()
	sc.Name = name
	locks := s.lvl.Airlocks
	s.lvl.Airlocks = nil
	before := route()
	s.lvl.Airlocks = locks
	if len(theirs) != len(before) {
		t.Fatalf("a rival's way is %d steps, %d with no airlock noted", len(theirs), len(before))
	}
	for i := range theirs {
		if theirs[i] != before[i] {
			t.Fatalf("a rival's way differs at step %d", i)
		}
	}
	e.AddComponent(&components.PrisonerComponent{Held: name})
	if fspath.AirlocksFor(s.lvl, e) != nil {
		t.Error("a prisoner works the airlock")
	}
}

// Aboard another's ship with no rack for it a space suit stays on, where
// there is air as well: they can go back out by the airlock.
func TestSuitStaysOnAboardARival(t *testing.T) {
	s := newLockScene(t, 1)
	e := s.party[0]
	stripVacuumGear(e)
	suit, err := factory.Create(workerai.SuitBlueprint, 0, 0, 0)
	if err != nil || !workerai.PutOnSuit(e, suit) {
		t.Fatalf("no suit on: %v", err)
	}
	s.force()
	s.moveHere([3]int{s.hull[0] - 4, s.hull[1], s.hull[2]})
	s.until("aboard", 1500, func() bool { return s.aboard(s.at(e)) })
	s.run(300)
	if components.WornSuit(e) == nil {
		t.Fatal("the suit came off aboard")
	}
	out := s.besideDoor(s.outer)
	s.moveHere(out)
	s.until("back out", 1500, func() bool { return s.at(e) == out })
}

// Orders in and out at once, given as others are still on their way: nobody
// is left waiting at the airlock for good, and the rules hold throughout.
func TestCrowdBothWaysThroughTheAirlock(t *testing.T) {
	crowds := []int64{1, 2, 3}
	for _, seed := range crowds {
		r := rand.New(rand.NewSource(seed))
		s := newLockScene(t, 3+int(seed)%3)
		s.force()
		in, out := airlockSide(s.lvl, false)[:15], airlockSide(s.lvl, true)
		for round := 0; round < 8; round++ {
			var mine []*task.Task
			for range s.party {
				side := in
				if r.Intn(2) == 0 {
					side = out
				}
				mine = append(mine, s.moveHere(side[r.Intn(len(side))]))
				s.run(r.Intn(60))
			}
			s.until("every order done", 4000, func() bool {
				for _, q := range mine {
					if !q.Completed {
						return false
					}
				}
				return true
			})
		}
	}
}

// Someone left idle in the chamber with its door open shuts it once somebody
// waits at the other, from either side; not before, and not a door the
// player ordered open.
func TestIdleInTheChamberShutsItForOthers(t *testing.T) {
	for _, in := range []bool{true, false} {
		for _, byOrder := range []bool{false, true} {
			s := newLockScene(t, 2)
			s.force()
			s.ms.clickAirlock(s.outer)
			s.until("shut again", 500, func() bool { return !airlock.IsOpen(s.outer) })
			idle, goer := s.party[0], s.party[1]
			open, shut := s.inner, s.outer // coming in
			if !in {
				open, shut = s.outer, s.inner
			}
			// As far from the open door as the chamber goes.
			o, far := s.at(open), s.chamber[0]
			for _, c := range s.chamber {
				if abs(c[0]-o[0])+abs(c[1]-o[1]) > abs(far[0]-o[0])+abs(far[1]-o[1]) {
					far = c
				}
			}
			s.put(idle, far)
			s.put(goer, s.besideDoor(shut))
			airlock.Open(open)
			components.AirlockDoorOf(open).ByOrder = byOrder
			s.lvl.Airlocks.Look()
			s.run(200)
			if !airlock.IsOpen(open) || s.at(idle) != far {
				t.Fatalf("in %v: the door shut with nobody waiting", in)
			}
			to := s.besideDoor(open)
			q := &task.Task{X: to[0], Y: to[1], Z: to[2], Escalated: true}
			q.Start()
			goer.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = q
			if byOrder {
				s.run(400)
				if !airlock.IsOpen(open) || s.at(goer) == to {
					t.Errorf("in %v: a door ordered open was shut", in)
				}
				continue
			}
			n := s.until("through", 1000, func() bool { return s.at(goer) == to })
			t.Logf("in %v: through in %d ticks", in, n)
		}
	}
}

// With somebody waiting on either side of the chamber, whoever is idle in it
// does not shut a door on the one who has just opened it: both get through.
func TestIdleInTheChamberLetsBothSidesThrough(t *testing.T) {
	s := newLockScene(t, 3)
	s.force()
	s.ms.clickAirlock(s.outer)
	s.until("shut again", 500, func() bool { return !airlock.IsOpen(s.outer) })
	in, out := s.besideDoor(s.inner), s.besideDoor(s.outer)
	for _, c := range s.chamber {
		if s.lvl.GetSolidEntityAt(c[0], c[1], c[2]) == nil && c[1] != s.at(s.outer)[1] {
			s.put(s.party[0], c) // out of the way between the doors
			break
		}
	}
	s.put(s.party[1], in)
	s.put(s.party[2], out)
	var orders []*task.Task
	for i, to := range [][3]int{out, in} {
		q := &task.Task{X: to[0], Y: to[1], Z: to[2], Escalated: true}
		q.Start()
		s.party[i+1].GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = q
		orders = append(orders, q)
	}
	s.until("both through", 1500, func() bool { return orders[0].Completed && orders[1].Completed })
}
