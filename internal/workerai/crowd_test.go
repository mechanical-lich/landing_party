package workerai

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The start room's idle crowd (day length plan, after the owner's review):
// people standing about with nothing to do step aside for one of their own
// on the move, or swap with them where there is no room to step.

const crowdFaction = "crowd_test"

// crowdPerson places a solid person of the test colony at (x,y): idle, or
// busy (holding a task) when busy is set.
func crowdPerson(lvl *world.Level, x, y int, busy bool) *ecs.Entity {
	e, wc, mem := physicalWorker(lvl, x, y)
	e.AddComponent(&rlcomponents.SolidComponent{})
	e.AddComponent(&rlcomponents.DescriptionComponent{Name: "p", Faction: crowdFaction})
	mem.State = "idle"
	if busy {
		wc.CurrentTask = &task.Task{Action: "build", X: x, Y: y, InProgress: true}
		mem.State = "task"
	}
	return e
}

// crowdFurniture places a solid thing that is not a person (a bed).
func crowdFurniture(lvl *world.Level, x, y int) {
	e := &ecs.Entity{Blueprint: "test_bed"}
	e.AddComponent(&rlcomponents.PositionComponent{X: x, Y: y})
	e.AddComponent(&rlcomponents.SolidComponent{})
	lvl.AddEntity(e)
}

// walkThrough moves e toward (tx,ty) a step a tick, as the worker system
// does (a swapped person's cooldown runs down each tick), and returns the
// ticks it took, or -1.
func walkThrough(lvl *world.Level, e *ecs.Entity, people []*ecs.Entity, tx, ty, maxTicks int) int {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	for i := 0; i < maxTicks; i++ {
		if pc.GetX() == tx && pc.GetY() == ty {
			return i
		}
		fspath.ResetFrameCounter()
		for _, p := range people {
			if wc := p.GetComponent(components.Worker).(*components.WorkerComponent); wc.SwapCooldown > 0 {
				wc.SwapCooldown--
			}
		}
		MoveTowardsTarget(lvl, e, tx, ty, 0)
	}
	return -1
}

// Two rooms joined by a doorway, the doorway and the tiles on both sides of
// it full of idle people, beds along the walls: a worker crosses from one
// room to the other in about the walk's length.
func TestCrowd_WorkerCrossesRoomAndDoorwayOfIdlePeople(t *testing.T) {
	lvl := physicalLevel(t, 17, 9)
	for y := 0; y < 9; y++ {
		if y != 4 {
			setWall(lvl, 8, y, 0) // the wall between the rooms; the doorway at (8,4)
		}
	}
	for x := 0; x < 17; x++ {
		setWall(lvl, x, 0, 0)
		setWall(lvl, x, 8, 0)
	}
	for _, b := range [][2]int{{3, 1}, {4, 1}, {3, 7}, {4, 7}, {12, 1}, {13, 7}} {
		crowdFurniture(lvl, b[0], b[1])
	}
	var people []*ecs.Entity
	for x := 5; x <= 11; x++ {
		for y := 2; y <= 6; y++ {
			if x == 8 && y != 4 {
				continue // wall
			}
			people = append(people, crowdPerson(lvl, x, y, false))
		}
	}
	mover := crowdPerson(lvl, 1, 4, false)
	mover.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).State = "task"
	mover.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = &task.Task{Action: "build", X: 15, Y: 4, InProgress: true}

	ticks := walkThrough(lvl, mover, people, 15, 4, 60)
	require.NotEqual(t, -1, ticks, "the worker did not cross the crowd in 60 ticks")
	assert.LessOrEqual(t, ticks, 30, "14 tiles took %d ticks", ticks)

	// Nobody was pushed onto furniture or into a wall, and two people never
	// share a tile.
	seen := map[[2]int]bool{}
	for _, p := range append(people, mover) {
		pc := p.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		k := [2]int{pc.GetX(), pc.GetY()}
		assert.False(t, seen[k], "two people at %v", k)
		seen[k] = true
		assert.False(t, tileAt(lvl, k[0], k[1], 0).IsSolid(), "a person in a wall at %v", k)
	}
}

// An idle person in the way steps to a free tile off the mover's route; the
// mover then steps where they stood.
func TestCrowd_IdlePersonStepsAside(t *testing.T) {
	lvl := physicalLevel(t, 9, 5)
	mover := crowdPerson(lvl, 1, 2, false)
	idle := crowdPerson(lvl, 2, 2, false)
	// Planned through them: a person of one's own costs little.
	moved, found := MoveTowardsTarget(lvl, mover, 7, 2, 0)
	require.True(t, found)
	require.True(t, moved)
	mpc := mover.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	ipc := idle.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	assert.Equal(t, [2]int{2, 2}, [2]int{mpc.GetX(), mpc.GetY()}, "the mover took the tile")
	assert.Equal(t, 2, ipc.GetX(), "stepped to the side, not along the route")
	assert.NotEqual(t, 2, ipc.GetY())
	assert.Zero(t, idle.GetComponent(components.Worker).(*components.WorkerComponent).SwapCooldown, "a step aside is no swap")
}

// Someone working (holding a task) is not told to step aside; nor are the
// down, the rooted, or people of another settlement.
func TestCrowd_OnlyTheIdleStepAside(t *testing.T) {
	lvl := physicalLevel(t, 9, 5)
	mover := crowdPerson(lvl, 1, 2, false)
	busy := crowdPerson(lvl, 2, 2, true)
	route := []int{}
	assert.False(t, tryStepAside(lvl, mover, route, 2, 2, 0), "a busy person stepped aside")
	_ = busy

	lvl = physicalLevel(t, 9, 5)
	mover = crowdPerson(lvl, 1, 2, false)
	rooted := crowdPerson(lvl, 2, 2, false)
	rooted.GetComponent(components.Worker).(*components.WorkerComponent).Rooted = true
	assert.False(t, tryStepAside(lvl, mover, route, 2, 2, 0), "a rooted person stepped aside")

	lvl = physicalLevel(t, 9, 5)
	mover = crowdPerson(lvl, 1, 2, false)
	down := crowdPerson(lvl, 2, 2, false)
	down.AddComponent(&components.WoundsComponent{Down: true})
	assert.False(t, tryStepAside(lvl, mover, route, 2, 2, 0), "a downed person stepped aside")

	lvl = physicalLevel(t, 9, 5)
	mover = crowdPerson(lvl, 1, 2, false)
	other := crowdPerson(lvl, 2, 2, false)
	other.GetComponent(components.Settlement).(*components.SettlementComponent).Name = "elsewhere"
	assert.False(t, tryStepAside(lvl, mover, route, 2, 2, 0), "a stranger stepped aside")
}

// In a one-wide corridor there is no tile to step to: they swap, as before.
func TestCrowd_CorridorSwaps(t *testing.T) {
	lvl := physicalLevel(t, 9, 3)
	for x := 0; x < 9; x++ {
		setWall(lvl, x, 0, 0)
		setWall(lvl, x, 2, 0)
	}
	mover := crowdPerson(lvl, 1, 1, false)
	idle := crowdPerson(lvl, 2, 1, false)
	moved, _ := MoveTowardsTarget(lvl, mover, 7, 1, 0)
	require.True(t, moved)
	ipc := idle.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	assert.Equal(t, [2]int{1, 1}, [2]int{ipc.GetX(), ipc.GetY()}, "swapped into the mover's tile")
	assert.Equal(t, 3, idle.GetComponent(components.Worker).(*components.WorkerComponent).SwapCooldown)
}

// A route is planned through people rather than through furniture: a bed
// costs a wall, a person of one's own little (the start room's crowd was
// refused as "no path" when the search chose a bed beside them).
func TestCrowd_RoutePlannedThroughPeopleNotFurniture(t *testing.T) {
	lvl := physicalLevel(t, 9, 5)
	for x := 0; x < 9; x++ {
		setWall(lvl, x, 0, 0)
		setWall(lvl, x, 4, 0)
	}
	// The way east: past one bed at (3,1) or (3,2), or past two people at
	// (3,3) and (4,3). Priced alike (1000 each) the search took a bed and
	// the route was refused.
	crowdFurniture(lvl, 3, 1)
	crowdFurniture(lvl, 3, 2)
	crowdPerson(lvl, 3, 3, false)
	crowdPerson(lvl, 4, 3, false)
	mover := crowdPerson(lvl, 1, 2, false)
	_, found := MoveTowardsTarget(lvl, mover, 6, 2, 0)
	assert.True(t, found, "no path past two people beside the beds")
}

// A worker swapped off their work (someone else's way lay through them)
// keeps their task and walks back to it: the task state moves anyone out of
// reach of their work back to it (the owner's question, day length plan,
// after the owner's review).
func TestCrowd_SwappedWorkerReturnsToTheirWork(t *testing.T) {
	fakeBuildable(t, map[string]int{})
	lvl := physicalLevel(t, 9, 3)
	for x := 0; x < 9; x++ {
		setWall(lvl, x, 0, 0)
	}
	// A hall one wide (beds along row 2, but for the build site at (3,2)):
	// the builder at (3,1) works the build at (3,2).
	for x := 0; x < 9; x++ {
		if x != 3 {
			crowdFurniture(lvl, x, 2)
		}
	}
	builder := crowdPerson(lvl, 3, 1, true)
	bwc := builder.GetComponent(components.Worker).(*components.WorkerComponent)
	tk := buildTask(3, 2, 1000)
	bwc.CurrentTask = tk
	mover := crowdPerson(lvl, 1, 1, false)
	people := []*ecs.Entity{builder, mover}
	HandleTaskState(lvl, builder)
	before := tk.Data.(task_requests.BuildRequest).Progress
	require.Greater(t, before, 0, "the builder did not start")

	// The mover walks east along row 1, through the builder.
	swapped := false
	bpc := builder.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	for i := 0; i < 20; i++ {
		fspath.ResetFrameCounter()
		for _, p := range people {
			if wc := p.GetComponent(components.Worker).(*components.WorkerComponent); wc.SwapCooldown > 0 {
				wc.SwapCooldown--
			}
		}
		MoveTowardsTarget(lvl, mover, 7, 1, 0)
		if bpc.GetX() != 3 || bpc.GetY() != 1 {
			swapped = true
		}
		HandleTaskState(lvl, builder)
	}
	require.True(t, swapped, "the builder was never moved off their spot")
	assert.Same(t, tk, bwc.CurrentTask, "the builder lost their task")
	assert.LessOrEqual(t, max(abs(bpc.GetX()-3), abs(bpc.GetY()-2)), 1, "the builder is not back at their work: at %d,%d", bpc.GetX(), bpc.GetY())
	assert.Greater(t, tk.Data.(task_requests.BuildRequest).Progress, before+5, "the work did not go on")
}

// Two people walking one way in a one-wide hall with a nook beside it, the
// one behind taking its turn first: the one behind once moved the one ahead
// into the nook and stepped up, then the one ahead (out of the nook, its way
// through the one behind) moved them back the same way, every turn, and
// neither got anywhere (farmers by choice, 2026-12-13: two crew at the end
// of their shift on their way to one bench). One just moved aside or
// swapped displaces nobody for a few turns: the one ahead goes on.
func TestCrowd_SingleFileWalkersDoNotTradePlaces(t *testing.T) {
	lvl := physicalLevel(t, 12, 5)
	for x := 0; x < 12; x++ {
		if x != 3 {
			setWall(lvl, x, 1, 0) // but for the nook at (3,1)
		}
		setWall(lvl, x, 3, 0)
	}
	setWall(lvl, 3, 0, 0)
	behind := crowdPerson(lvl, 2, 2, false)
	ahead := crowdPerson(lvl, 3, 2, false)
	people := []*ecs.Entity{behind, ahead}
	bpc := behind.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	apc := ahead.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	for i := 0; i < 40 && !(apc.GetX() == 10 && bpc.GetX() == 9); i++ {
		fspath.ResetFrameCounter()
		for _, p := range people {
			wc := p.GetComponent(components.Worker).(*components.WorkerComponent)
			wc.SwapCooldown = max(0, wc.SwapCooldown-1)
			wc.Displaced = max(0, wc.Displaced-1)
		}
		MoveTowardsTarget(lvl, behind, 9, 2, 0)
		MoveTowardsTarget(lvl, ahead, 10, 2, 0)
	}
	assert.Equal(t, [2]int{10, 2}, [2]int{apc.GetX(), apc.GetY()}, "the one ahead did not get there")
	assert.Equal(t, [2]int{9, 2}, [2]int{bpc.GetX(), bpc.GetY()}, "the one behind did not get there")
}

// A sleeper who climbed into bed from a corner wakes beside the bed, not in
// the corner, once furniture stands on both sides it was reached past:
// routes run on the four sides, so the corner is a pocket with no way out (a
// Refiner woke into the corner by the start room's teleporter after a press
// was placed, and stood there all day; farmers by choice, 2026-12-13). The
// same goes for someone stepped off a bed.
func TestOffBedNotIntoAClosedCorner(t *testing.T) {
	lvl := physicalLevel(t, 9, 9)
	crowdFurniture(lvl, 4, 5) // beside the corner (4,4)
	crowdFurniture(lvl, 5, 4)
	sleeper := crowdPerson(lvl, 5, 5, false)
	sr := &task_requests.SleepRequest{X: 5, Y: 5, Z: 0, PrevX: 4, PrevY: 4, PrevZ: 0, OnBed: true}
	dismountSleeper(lvl, sleeper, sr)
	pc := sleeper.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	assert.NotEqual(t, [2]int{4, 4}, [2]int{pc.GetX(), pc.GetY()}, "woke into the closed corner")
	assert.Equal(t, 1, max(abs(pc.GetX()-5), abs(pc.GetY()-5)), "not beside the bed: at %d,%d", pc.GetX(), pc.GetY())

	// Past a person the corner is open: they move.
	lvl = physicalLevel(t, 9, 9)
	crowdFurniture(lvl, 4, 5)
	crowdPerson(lvl, 5, 4, false)
	sleeper = crowdPerson(lvl, 5, 5, false)
	sr = &task_requests.SleepRequest{X: 5, Y: 5, Z: 0, PrevX: 4, PrevY: 4, PrevZ: 0, OnBed: true}
	dismountSleeper(lvl, sleeper, sr)
	pc = sleeper.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	assert.Equal(t, [2]int{4, 4}, [2]int{pc.GetX(), pc.GetY()}, "not back where they climbed on")
}
