package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlentity"
	"github.com/mechanical-lich/mlge/ecs"
)

// EnterPod is the game's hook for a person who has walked to the stasis pod
// at (x, y, z) (ftl_travel_plan.md, stage 1): true when the game takes them
// into it (they leave the level at the end of the step). nil: nobody enters.
var EnterPod func(level *world.Level, entity *ecs.Entity, x, y, z int) bool

// stasisGiveUp is how many turns a walk to a pod may fail to advance before
// it is given up.
const stasisGiveUp = 30

// handleStasisTask walks a person to their pod; beside it, the game puts
// them in. A pod that cannot be reached, or that the game refuses (someone
// else got there first), ends the walk.
func handleStasisTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	req, ok := t.Data.(task_requests.StasisRequest)
	pc, hasPos := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !ok || !hasPos {
		CompleteTaskWithMessage(entity, t, "No pod to go to") // DRAFT
		aiMemory.State = "idle"
		return
	}
	if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), req.X, req.Y, req.Z, 1, 1, 0) {
		if EnterPod != nil && EnterPod(level, entity, req.X, req.Y, req.Z) {
			return // taken in at the end of the step
		}
		CompleteTaskWithMessage(entity, t, "The pod is taken") // DRAFT
		aiMemory.State = "idle"
		return
	}
	if moved, _ := MoveTowardsTarget(level, entity, req.AX, req.AY, req.Z); moved || floodStep(level, entity, pc, req.AX, req.AY) {
		wc.ApproachFailTicks = 0
		return
	}
	if wc.ApproachFailTicks++; wc.ApproachFailTicks >= stasisGiveUp {
		wc.ApproachFailTicks = 0
		CompleteTaskWithMessage(entity, t, "Could not reach a pod") // DRAFT
		aiMemory.State = "idle"
	}
}

// floodStep takes one step toward (ax, ay) on the walker's deck by a flood
// from there over open floor, past solid structures (beds, pods) and through
// people (swapping with a worker in the way). The pathfinder plans through
// a bed and then refuses the plan; a walk across the ship's crowded start
// room needs this. false when no step brings them nearer.
func floodStep(level *world.Level, entity *ecs.Entity, pc *rlcomponents.PositionComponent, ax, ay int) bool {
	z := pc.GetZ()
	open := func(x, y int) bool {
		t := level.GetTilePtr(x, y, z)
		if t == nil || t.IsSolid() || t.IsWater() || t.Floor.IsEmpty() || world.IsSpaceTile(t) {
			return false
		}
		e := level.GetSolidEntityAt(x, y, z)
		return e == nil || e == entity || e.HasComponent(components.Worker)
	}
	const reach = 40
	dist := map[[2]int]int{{ax, ay}: 0}
	queue := [][2]int{{ax, ay}}
	here := [2]int{pc.GetX(), pc.GetY()}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if c == here || dist[c] > reach {
			break
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if _, seen := dist[n]; seen || (n != here && !open(n[0], n[1])) {
				continue
			}
			dist[n] = dist[c] + 1
			queue = append(queue, n)
		}
	}
	d0, ok := dist[here]
	if !ok {
		return false
	}
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		n := [2]int{here[0] + d[0], here[1] + d[1]}
		if dn, ok := dist[n]; !ok || dn >= d0 {
			continue
		}
		if b := level.GetSolidEntityAt(n[0], n[1], z); b != nil && b != entity {
			if tryColonistSwap(level, entity, pc, n[0], n[1], z) {
				return true
			}
			continue
		}
		if TryStep(level, entity, d[0], d[1], 0) {
			rlentity.Face(entity, d[0], d[1])
			return true
		}
	}
	return false
}
