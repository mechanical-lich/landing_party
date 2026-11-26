package workerai

import (
	"sort"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// handleReforgeTask is a unit reforging itself (autonz_materials_plan.md,
// "Reforging"): it fetches the cost (the metal ore its biomass gives way
// to) and carries it to its print station, works there, and comes out one
// material more metal (factory.Rematerial); the biomass replaced goes into
// its bag, and from there to storage as any leftover does. Nothing is made
// from nothing.
func handleReforgeTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	req, ok := wc.CurrentTask.Data.(task_requests.ReforgeRequest)
	if !ok {
		aiMemory.State = "idle"
		return
	}
	t := wc.CurrentTask
	delivered, paid := deliverMaterials(level, entity, wc, aiMemory, req.Cost, req.Delivered, req.StationX, req.StationY, req.StationZ)
	req.Delivered = delivered
	t.Data = req
	if !paid || wc.CurrentTask == nil {
		return
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), req.StationX, req.StationY, req.StationZ, 1, 1, 0) {
		if moved, pathFound := MoveTowardsTarget(level, entity, req.StationX, req.StationY, req.StationZ); !moved && !pathFound {
			CompleteTaskWithMessage(entity, t, "Can't reach the station to reforge")
			aiMemory.State = "idle"
		}
		return
	}
	req.Progress += workStep(wc, entity, "Str")
	t.Data = req
	if req.Progress < req.Required {
		return
	}
	if !factory.Rematerial(entity, req.To) {
		CompleteTaskWithMessage(entity, t, "Can't reforge")
		aiMemory.State = "idle"
		return
	}
	keys := make([]string, 0, len(req.Refund))
	for k := range req.Refund {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, bp := range keys {
		if n := req.Refund[bp]; n > 0 {
			if it, err := factory.Create(bp, 0, 0, 0); err == nil && entity.HasComponent(rlcomponents.Inventory) {
				if it.HasComponent(components.Material) {
					it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = n
				}
				entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).AddItem(it)
			}
		}
	}
	CompleteTaskWithMessage(entity, t, "Reforged")
	aiMemory.State = "idle"
}
