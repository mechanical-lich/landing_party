package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// TakeHelm is the game's hook for a person who has reached the helm at
// (x, y, z) of a ship that is not the player's (getting_a_ship_plan.md,
// stage 1): it says what came of it, a line for the person's task ("" when
// the ship is the player's now). nil: nothing comes of it.
var TakeHelm func(level *world.Level, entity *ecs.Entity, x, y, z int) string

// helmGiveUp is how many turns a walk to the helm may fail to advance
// before it is given up.
const helmGiveUp = 30

// handleHelmTask walks a person to the helm; beside it, the game takes it
// (or says why the ship is not theirs yet), and the order is done.
func handleHelmTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	req, ok := t.Data.(task_requests.HelmRequest)
	pc, hasPos := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !ok || !hasPos {
		CompleteTaskWithMessage(entity, t, "No helm to take") // DRAFT
		aiMemory.State = "idle"
		return
	}
	if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), req.X, req.Y, req.Z, 1, 1, 0) {
		msg := ""
		if TakeHelm != nil {
			msg = TakeHelm(level, entity, req.X, req.Y, req.Z)
		}
		if msg == "" {
			t.Complete()
		} else {
			CompleteTaskWithMessage(entity, t, msg)
		}
		wc.CurrentTask = nil
		aiMemory.State = "idle"
		return
	}
	if moved, _ := MoveTowardsTarget(level, entity, req.AX, req.AY, req.Z); moved || floodStep(level, entity, pc, req.AX, req.AY) {
		wc.ApproachFailTicks = 0
		return
	}
	if wc.ApproachFailTicks++; wc.ApproachFailTicks >= helmGiveUp {
		wc.ApproachFailTicks = 0
		CompleteTaskWithMessage(entity, t, "Could not reach the helm") // DRAFT
		aiMemory.State = "idle"
	}
}
