package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/airlock"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The orders on an airlock's doors (ship_stations_plan.md, "Using the
// airlock"): Open, Close and Force, the player's, taken by anyone who can
// reach the door from where they are. One that nobody can reach, or a close
// on somebody in the doorway, stays in the queue and says why (DoorWaiting).
// An open or a close is done on reaching the door; a forcing takes work.
// What opening a door does to the air is the player's to mind.

// airlockBuild is the build.json entry of an airlock door. Aboard a ship (a
// level with an air map) it is built as the ship's own are; on the ground,
// where bases and stations use it as a plain door, it opens by itself.
const airlockBuild = "airlock"

// doorReach is how many tiles the search round a door walks at most.
const doorReach = 4000

// doorTaskReady reports whether entity may take t now: true for any task
// that is not a door order.
func doorTaskReady(level *world.Level, entity *ecs.Entity, t *task.Task) bool {
	if !task_requests.IsDoorAction(t.Action) {
		return true
	}
	if doorHeldUp(level, t) != "" {
		return false
	}
	_, ok := doorSide(level, entity, t)
	return ok
}

// doorHeldUp is what keeps door order t from being done, whoever does it.
func doorHeldUp(level *world.Level, t *task.Task) string {
	e := airlock.At(level, t.X, t.Y, t.Z)
	if t.Action == task_requests.CloseDoorAction && airlock.IsOpen(e) && airlock.Blocked(level, e) {
		return "someone is in the doorway" // DRAFT
	}
	return ""
}

// DoorWaiting is why door order t waits for want of the door or of anyone
// among workers who can do it; "" for another task or when somebody can.
func DoorWaiting(level *world.Level, workers []*ecs.Entity, t *task.Task) string {
	if t == nil || !task_requests.IsDoorAction(t.Action) || t.InProgress {
		return ""
	}
	if why := doorHeldUp(level, t); why != "" {
		return why
	}
	for _, w := range workers {
		if IsDown(w) {
			continue
		}
		if _, ok := doorSide(level, w, t); ok {
			return ""
		}
	}
	return "nobody can reach the door" // DRAFT
}

// doorSide is the tile beside t's door that entity can walk to, on
// whichever side of it they are; ok false when they can reach neither. A
// door gone is reached by anyone, to find it so.
func doorSide(level *world.Level, entity *ecs.Entity, t *task.Task) (at [3]int, ok bool) {
	x, y, z, has := posOf(entity)
	if !has {
		return at, false
	}
	if airlock.At(level, t.X, t.Y, t.Z) == nil {
		return [3]int{x, y, z}, true
	}
	here := [3]int{x, y, z}
	if here == [3]int{t.X, t.Y, t.Z} { // in the doorway: off it, either side
		for _, d := range airlock.Sides {
			n := [3]int{x + d[0], y + d[1], z}
			if standable(level, n[0], n[1], n[2]) && level.GetSolidEntityAt(n[0], n[1], n[2]) == nil && airStepOK(level, entity, n[0], n[1], n[2]) {
				return n, true
			}
		}
		return at, false
	}
	bare := !AirProtected(entity)
	for _, d := range airlock.Sides {
		start := [3]int{t.X + d[0], t.Y + d[1], t.Z}
		if !standable(level, start[0], start[1], start[2]) {
			continue
		}
		if start == here {
			return start, true
		}
		if bare && level.Airless(start[0], start[1], start[2]) {
			continue
		}
		seen := map[[3]int]bool{start: true, {t.X, t.Y, t.Z}: true} // each side by itself, never through the door
		queue := [][3]int{start}
		for len(queue) > 0 && len(seen) < doorReach {
			c := queue[0]
			queue = queue[1:]
			next := make([][3]int, 0, 5)
			for _, s := range airlock.Sides {
				next = append(next, [3]int{c[0] + s[0], c[1] + s[1], c[2]})
			}
			if tile := level.GetTilePtr(c[0], c[1], c[2]); tile != nil && !tile.Middle.IsEmpty() {
				if def := world.TileDefinitions[tile.Middle.Type]; def.StairsUp {
					next = append(next, [3]int{c[0], c[1], c[2] + 1})
				} else if def.StairsDown {
					next = append(next, [3]int{c[0], c[1], c[2] - 1})
				}
			}
			for _, n := range next {
				if n == here {
					return start, true
				}
				if seen[n] || !standable(level, n[0], n[1], n[2]) || blockedAt(level, n[0], n[1], n[2]) ||
					bare && level.Airless(n[0], n[1], n[2]) {
					continue
				}
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return at, false
}

// handleDoorTask walks a person to an airlock's door and opens, shuts or
// forces it. What holds the order up since it was taken puts it back in the
// queue.
func handleDoorTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	done := func() {
		t.Complete()
		wc.CurrentTask = nil
		aiMemory.State = "idle"
	}
	e := airlock.At(level, t.X, t.Y, t.Z)
	if e == nil || airlock.IsOpen(e) != (t.Action == task_requests.CloseDoorAction) {
		if e != nil && t.Action == task_requests.OpenDoorAction {
			components.AirlockDoorOf(e).ByOrder = true // open for somebody on their way: open by order now
		}
		done() // gone, or as it was wanted already
		return
	}
	side, ok := doorSide(level, entity, t)
	if !ok || doorHeldUp(level, t) != "" && !Blocking(entity, t) {
		t.ReQueue()
		wc.CurrentTask = nil
		aiMemory.State = "idle"
		return
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if Blocking(entity, t) || !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), t.X, t.Y, t.Z, 1, 1, 0) {
		if moved, _ := MoveTowardsTarget(level, entity, side[0], side[1], side[2]); moved || floodStep(level, entity, pc, side[0], side[1]) {
			wc.ApproachFailTicks = 0
			return
		}
		if wc.ApproachFailTicks++; wc.ApproachFailTicks >= helmGiveUp {
			wc.ApproachFailTicks = 0
			t.Stop() // back in the queue, after the others
			wc.CurrentTask = nil
			aiMemory.State = "idle"
		}
		return
	}
	switch t.Action {
	case task_requests.CloseDoorAction:
		moveDoor(level, e, false)
	case task_requests.ForceDoorAction:
		req, _ := t.Data.(task_requests.DoorRequest)
		req.Progress += multStep(wc, entity, 1)
		t.Data = req
		if req.Progress < req.Required {
			return
		}
		moveDoor(level, e, true) // not held open: whoever goes on in shuts it behind them
		wakeOrders(entity)
	default:
		moveDoor(level, e, true)
		components.AirlockDoorOf(e).ByOrder = true // open until an order shuts it
	}
	done()
}

// wakeOrders puts entity's settlement's orders that were waiting to be tried
// again back in the queue now: a forced door is the way in for those beyond
// it.
func wakeOrders(entity *ecs.Entity) {
	sc, ok := entity.GetComponent(components.Settlement).(*components.SettlementComponent)
	if !ok {
		return
	}
	s := settlement.Settlements[sc.Name]
	if s == nil {
		return
	}
	for _, t := range s.Tasks.GetTasks() {
		if t.ManuallyStopped && !t.InProgress && !t.Completed {
			t.ManuallyStopped = false
		}
	}
}

// Blocking reports entity standing in the doorway of t's door.
func Blocking(entity *ecs.Entity, t *task.Task) bool {
	x, y, z, ok := posOf(entity)
	return ok && x == t.X && y == t.Y && z == t.Z
}
