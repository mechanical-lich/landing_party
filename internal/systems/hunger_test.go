package systems

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// hungryForager is a hungry worker of a settlement with no stores, holding
// an interruptible forage when foraging, a ration in the bag when fed.
func hungryForager(foraging, fed bool) (*ecs.Entity, *components.WorkerComponent, *rlcomponents.AIMemoryComponent) {
	e := &ecs.Entity{}
	nc := &components.NeedsComponent{MaxHunger: 100, Hunger: 80, HungerThreshold: 70, StarveThreshold: 90, MaxExhaustion: 300}
	wc := &components.WorkerComponent{}
	mem := &rlcomponents.AIMemoryComponent{State: "idle"}
	if foraging {
		tk := &task.Task{Action: task_requests.ForageAction, Interruptible: true}
		tk.Start()
		wc.CurrentTask = tk
		mem.State = "task"
	}
	inv := &rlcomponents.InventoryComponent{}
	if fed {
		ration := &ecs.Entity{Blueprint: "ration_pack"}
		ration.AddComponent(&rlcomponents.FoodComponent{Amount: 40})
		inv.Bag = append(inv.Bag, ration)
	}
	e.AddComponent(&rlcomponents.PositionComponent{})
	e.AddComponent(wc)
	e.AddComponent(nc)
	e.AddComponent(mem)
	e.AddComponent(inv)
	e.AddComponent(&components.SettlementComponent{Name: "hunger_test"})
	return e, wc, mem
}

// Hunger sends a worker for food, or off their work, only when there is food
// to find. The hive's gatherers, hungry with the stores empty, once dropped
// their forage every turn and went looking for food that was not there; the
// look found none and left them idle, and the next turn sent them looking
// again, so nobody foraged and the hive starved by its own forage tasks
// (farmers by choice, 2026-12-13).
func TestHungerWithNoFoodKeepsWorking(t *testing.T) {
	prev := lives.Now
	lives.Now = func() int { return 0 }
	t.Cleanup(func() { lives.Now = prev })
	lvl := world.NewLevel(1, 1, 1)
	sys := &NeedsSystem{}

	e, wc, _ := hungryForager(true, false)
	_ = sys.UpdateEntity(lvl, e)
	if wc.CurrentTask == nil {
		t.Error("a hungry forager with no food anywhere put the forage down")
	}
	e, _, mem := hungryForager(false, false)
	_ = sys.UpdateEntity(lvl, e)
	if mem.State == "findfood" {
		t.Error("a hungry idle worker with no food anywhere went looking for it, and not for work")
	}

	// With food in the bag, hunger comes first, as before.
	e, wc, _ = hungryForager(true, true)
	_ = sys.UpdateEntity(lvl, e)
	if wc.CurrentTask != nil {
		t.Error("a hungry forager with a ration kept foraging")
	}
	e, _, mem = hungryForager(false, true)
	_ = sys.UpdateEntity(lvl, e)
	if mem.State != "findfood" {
		t.Errorf("a hungry idle worker with a ration did not go to eat: state %q", mem.State)
	}
}
