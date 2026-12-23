package game

import (
	"github.com/mechanical-lich/landing_party/internal/airlock"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// The player's orders on an airlock's doors (ship_stations_plan.md, "Using
// the airlock"). A click on a shut door orders it opened, or forced where
// its lock is another ship's; a click on an open one orders it closed.
// Nothing opens or shuts by itself, and no door waits for another. The work
// is workerai/door_orders.go's, the air's coming and going air.go's.

// airlockHeld reports the airlock door e locked against the player: a
// rival ship's door onto space, not yet forced.
func (s *MainState) airlockHeld(e *ecs.Entity) bool {
	ad := components.AirlockDoorOf(e)
	return ad != nil && ad.Held && !s.aboardShip()
}

// clickAirlock is a click on the airlock door e.
func (s *MainState) clickAirlock(e *ecs.Entity) {
	switch {
	case airlock.IsOpen(e):
		s.orderDoor(e, task_requests.CloseDoorAction)
	case s.airlockHeld(e):
		s.orderDoor(e, task_requests.ForceDoorAction)
	default:
		s.orderDoor(e, task_requests.OpenDoorAction)
	}
}

// orderDoor queues action on the airlock door e, in place of any other
// order on it.
func (s *MainState) orderDoor(e *ecs.Entity, action task.TaskAction) {
	x, y, z, ok := entityXYZ(e)
	if !ok || s.MainSettlement == nil {
		return
	}
	for _, t := range append([]*task.Task(nil), s.MainSettlement.Tasks.GetTasks()...) {
		if t.Completed || t.X != x || t.Y != y || t.Z != z || !task_requests.IsDoorAction(t.Action) {
			continue
		}
		if t.Action == action {
			return
		}
		t.Complete()
	}
	req := task_requests.DoorRequest{}
	line := "Airlock: open ordered." // DRAFT
	switch action {
	case task_requests.CloseDoorAction:
		line = "Airlock: close ordered." // DRAFT
	case task_requests.ForceDoorAction:
		req.Required = max(derelict.Rules().ForceWork, 1)
		line = "Airlock: ordered forced open." // DRAFT
	}
	t := &task.Task{Action: action, Data: req, X: x, Y: y, Z: z, Escalated: true}
	s.MainSettlement.Tasks.AddTask(t)
	message.PostMessage("Orders", line)
}

// airlockHover is the hover panel's lines on an airlock door, nil for
// anything else. DRAFT.
func (s *MainState) airlockHover(e *ecs.Entity) []string {
	if components.AirlockDoorOf(e) == nil {
		return nil
	}
	var out []string
	if ontoSpace(s.level, e) {
		out = append(out, "Onto space.")
	}
	switch {
	case airlock.IsOpen(e):
		return append(out, "Click to have it closed.")
	case s.airlockHeld(e):
		return append(out, "Locked against you. Click to have it forced open.")
	}
	return append(out, "Click to have it opened.")
}

// ontoSpace reports a door with space on one side of it, or a platform
// outside the hull.
func ontoSpace(lvl *world.Level, e *ecs.Entity) bool {
	x, y, z, ok := entityXYZ(e)
	if !ok {
		return false
	}
	var doors map[[3]int]bool
	for _, d := range fourSides {
		t := [3]int{x + d[0], y + d[1], z}
		if openVoid(lvl, t[0], t[1], t[2]) {
			return true
		}
		if classifyAir(lvl, t[0], t[1], t[2]) != airFloor {
			continue
		}
		if doors == nil {
			doors = doorPlaces(lvl)
		}
		if closedSides(lvl, doors, t) <= 1 {
			return true
		}
	}
	return false
}

// forceDoorTool is the Force a door cursor mode: a dead door, or an airlock
// door locked against the player.
type forceDoorTool struct {
	host *MainState
}

func (t *forceDoorTool) Mode() gui.CursorModeType { return gui.CursorModeForceDoor }

func (t *forceDoorTool) Enter() {
	t.host.SetContext("Force a door", "Click a dead door, or an airlock door locked against you.", "") // DRAFT
}

func (t *forceDoorTool) Exit() { t.host.SetContext("", "", "") }

func (t *forceDoorTool) Hover(x, y, z int) {
	if e := deadDoorAt(t.host.level, x, y, z); e != nil {
		t.host.SetContextEntity("Force a door", "A Labourer forces it open. It stays open for good.", e) // DRAFT
		return
	}
	switch e := airlock.At(t.host.level, x, y, z); {
	case e == nil:
		t.Enter()
	case t.host.airlockHeld(e):
		t.host.SetContextEntity("Force a door", "Someone who can reach it forces it open.", e) // DRAFT
	default:
		t.host.SetContextEntity("Force a door", "It is not locked against you: click it to open or close it.", e) // DRAFT
	}
}

func (t *forceDoorTool) Click(x, y, z int) {
	if !t.host.ordersHere() || t.host.MainSettlement == nil {
		return
	}
	if e := deadDoorAt(t.host.level, x, y, z); e != nil {
		t.host.addRepairTask(e)
	} else if e := airlock.At(t.host.level, x, y, z); e != nil {
		t.host.clickAirlock(e)
	}
}

// deadDoorAt is the dead door on (x, y, z), nil for none.
func deadDoorAt(level *world.Level, x, y, z int) *ecs.Entity {
	if level == nil {
		return nil
	}
	for _, e := range derelict.EntitiesIn(level, x, y, z, 1, 1) {
		if derelict.IsDeadDoor(e) {
			return e
		}
	}
	return nil
}

// airlockDoorsOf is the first door of an airlock on lvl onto space and the
// first into the ship, and the floor of the room between them: the room
// both are on. For vmtest and the tests.
func airlockDoorsOf(lvl *world.Level) (inner, outer *ecs.Entity, room [][3]int) {
	for _, e := range airlock.Doors(lvl) {
		if on := ontoSpace(lvl, e); on && outer == nil {
			outer = e
		} else if !on && inner == nil {
			inner = e
		}
	}
	if inner == nil || outer == nil {
		return inner, outer, nil
	}
	// Walked from the inner door out: the side that comes to the outer one.
	ix, iy, z, _ := entityXYZ(inner)
	ox, oy, _, _ := entityXYZ(outer)
	doors := doorPlaces(lvl)
	for _, d := range fourSides {
		seen := map[[3]int]bool{}
		queue, met := [][3]int{{ix + d[0], iy + d[1], z}}, false
		var tiles [][3]int
		for len(queue) > 0 {
			t := queue[0]
			queue = queue[1:]
			if t == [3]int{ox, oy, z} {
				met = true
			}
			if seen[t] || doors[t] || classifyAir(lvl, t[0], t[1], t[2]) != airFloor {
				continue
			}
			seen[t] = true
			tiles = append(tiles, t)
			for _, s := range fourSides {
				queue = append(queue, [3]int{t[0] + s[0], t[1] + s[1], z})
			}
		}
		if met {
			sortTiles(tiles)
			return inner, outer, tiles
		}
	}
	return inner, outer, nil
}

// vmAirlockState is the vmtest sidecar's "airlock": the doors of the
// airlock on the level in view, "inner" and "outer", and the room between
// ("chamber"); nil with none.
func (s *MainState) vmAirlockState() map[string]any {
	inner, outer, room := airlockDoorsOf(s.level)
	var out map[string]any
	for name, e := range map[string]*ecs.Entity{"inner": inner, "outer": outer} {
		if e == nil {
			continue
		}
		if out == nil {
			out = map[string]any{}
		}
		x, y, z, _ := entityXYZ(e)
		out[name] = map[string]any{"open": airlock.IsOpen(e), "held": s.airlockHeld(e), "at": []int{x, y, z}, "waiting": s.taskWaitingAt(x, y, z)}
	}
	if len(room) > 0 {
		n := 0
		for _, c := range colonyWorkersOn(s.level, s.colonyName()) {
			if x, y, z, ok := entityXYZ(c); ok && containsTile(room, [3]int{x, y, z}) {
				n++
			}
		}
		out["chamber"] = map[string]any{"air": !s.level.Airless(room[0][0], room[0][1], room[0][2]), "people": n, "tiles": len(room)}
	}
	return out
}

func containsTile(list [][3]int, t [3]int) bool {
	for _, o := range list {
		if o == t {
			return true
		}
	}
	return false
}
