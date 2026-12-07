package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The Pool Tender's collecting (the hive's food; owner, 2026-12-06): at
// the photosynthesis pool on the task's tile, some work, then what the pool
// has gathered (as much as the bag takes) into the bag, and on to a Biomass
// Pool to store it (startReturningMaterials, as any idle worker stores what
// it carries). game/photo_pool.go grows the pools and orders the collecting.

// collectItem is what a photosynthesis pool gathers.
const collectItem = "biomass"

// PhotoPoolAt is the photosynthesis pool on (x, y, z), nil for none.
func PhotoPoolAt(level *world.Level, x, y, z int) *ecs.Entity {
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if components.PhotoPoolOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			return e
		}
	}
	return nil
}

func handleCollectTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	cr, _ := t.Data.(task_requests.CollectRequest)
	pool := PhotoPoolAt(level, t.X, t.Y, t.Z)
	p := components.PhotoPoolOf(pool)
	if p == nil || int(p.Stored) < 1 {
		CompleteTaskWithMessage(entity, t, "Nothing to collect there") // DRAFT
		aiMemory.State = "idle"
		return
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), t.X, t.Y, t.Z, 1, 1, 0) {
		if moved, pathFound := MoveTowardsTarget(level, entity, t.X, t.Y, t.Z); !moved {
			releaseTaskAfterFailedMove(wc, pathFound)
			aiMemory.State = "idle"
		}
		return
	}
	cr.Progress += farmStep(wc, entity)
	t.Data = cr
	if cr.Progress < cr.Required {
		return
	}
	n := min(int(p.Stored), max(1, CarryCapacity(entity)-CarryUsed(entity)))
	p.Stored -= float64(n)
	giveFarmItem(entity, collectItem, n, t.X, t.Y, t.Z)
	CompleteTaskWithMessage(entity, t, "Collected from the photosynthesis pool") // DRAFT
	aiMemory.State = "idle"
	if sc, ok := entity.GetComponent(components.Settlement).(*components.SettlementComponent); ok {
		startReturningMaterials(level, entity, wc, aiMemory, sc.Name) // to a Biomass Pool
	}
}
