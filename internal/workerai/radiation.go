package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// keptOffRadiation is the work aimed at a tile that a worker picking its own
// work leaves, unprotected, where the tile is radiated
// (radiation_avoidance_plan.md, section 2): gathering, fetching, hauling,
// building and the like. A target that moves (an attack, a catch) and work
// at a station are not among them.
var keptOffRadiation = map[task.TaskAction]bool{
	task_requests.ForageAction: true, task_requests.MineAction: true, task_requests.DigAction: true,
	task_requests.RetrieveAction: true, task_requests.PickupAction: true, task_requests.RelocateAction: true,
	task_requests.BuildAction: true, task_requests.ConvertAction: true, task_requests.TakeApartAction: true,
	task_requests.CollectAction: true, task_requests.TendAction: true, task_requests.HarvestAction: true,
	task_requests.SowAction: true,
}

// radiationKeepsOff reports whether entity leaves t to someone protected:
// t is work the game chose (not an order the player gave by hand), aimed at
// a target on radiated ground, and entity has no protection from it. The
// player's order is always taken (section 3).
func radiationKeepsOff(level *world.Level, entity *ecs.Entity, t *task.Task, settlementName string) bool {
	if t == nil || !keptOffRadiation[t.Action] || world.RadiatedTarget(level, t.X, t.Y, t.Z) == 0 {
		return false
	}
	if skills.RadiationProtected(entity) {
		return false
	}
	return !settlement.Settlements[settlementName].Ordered(t)
}

// RadiationKeepsOff is radiationKeepsOff, for the game's hover and tests.
func RadiationKeepsOff(level *world.Level, entity *ecs.Entity, t *task.Task, settlementName string) bool {
	return radiationKeepsOff(level, entity, t, settlementName)
}

// radiatedWay reports whether e, unprotected, could only get to (x, y, z)
// over radiated ground (its route goes round where there is a way round). The
// Medic does not cross it for someone on their feet, nor someone sick to a bed
// (wounds stage 3). The ground between is looked at first, so that nowhere
// clean costs a route.
func radiatedWay(level *world.Level, e *ecs.Entity, x, y, z int) bool {
	if skills.RadiationProtected(e) {
		return false
	}
	const margin = 3
	ex, ey, ez, ok := posOf(e)
	if !ok || !radiationIn(level, min(ex, x)-margin, min(ey, y)-margin, min(ez, z), max(ex, x)+margin, max(ey, y)+margin, max(ez, z)) {
		return false
	}
	if max(abs(ex-x), abs(ey-y)) <= 1 && ez == z {
		return false // there already
	}
	way := pathTo(level, e, x, y, z)
	if len(way) == 0 {
		return true // no way, or no route to be had this frame: not chanced
	}
	for _, id := range way {
		if t := level.GetTilePtrIndex(id); t != nil && t.Radiation > 0 {
			return true
		}
	}
	return false
}

// radiationIn reports a radiated tile in the box.
func radiationIn(level *world.Level, x0, y0, z0, x1, y1, z1 int) bool {
	for z := z0; z <= z1; z++ {
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if t := level.GetTilePtr(x, y, z); t != nil && t.Radiation > 0 {
					return true
				}
			}
		}
	}
	return false
}
