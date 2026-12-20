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
