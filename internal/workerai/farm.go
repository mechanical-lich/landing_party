package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/progression"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Farming, stage 1 (docs/brainstorm/farming_plan.md, docs/developer/
// farming.md): a Farmer tends and harvests algae vats; algae is eaten raw
// when nothing better is in reach.

// OnAte, when set, is told of what a person ate (food points), for the
// food line. OnHarvest is told of a harvest and what it gave.
var (
	OnAte     func(level *world.Level, entity *ecs.Entity, amount int)
	OnHarvest func(level *world.Level, vat *ecs.Entity, n int)
)

// farmNow is the campaign clock (0 with none).
func farmNow() int {
	if lives.Now == nil {
		return 0
	}
	return lives.Now()
}

// VatAt is the vat on (x, y, z), nil for none.
func VatAt(level *world.Level, x, y, z int) *ecs.Entity {
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if components.VatOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			return e
		}
	}
	return nil
}

// Vats is the level's vats.
func Vats(level *world.Level) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if components.VatOf(e) != nil && !e.HasComponent(rlcomponents.Dead) && e.HasComponent(rlcomponents.Position) {
				out = append(out, e)
			}
		}
	}
	return out
}

// QueueVatWork queues what a vat needs from a Farmer in s's queue: a
// harvest when it is ripe, a tend when its tending is about to run out,
// unless one is already queued for it. Work waits for a Farmer like every
// job's (decision 2 of the lives plan's jobs).
func QueueVatWork(s *settlement.Settlement, vat *ecs.Entity, now int) {
	v := components.VatOf(vat)
	if v == nil || s == nil {
		return
	}
	pc := vat.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	var action task.TaskAction
	required := 0
	f := lives.Get().Farm
	switch {
	case lives.VatRipe(v):
		action, required = task_requests.HarvestAction, f.HarvestWork
	case lives.VatNeedsTending(v, now):
		action, required = task_requests.TendAction, f.TendWork
	default:
		return
	}
	for _, t := range s.Tasks.GetTasks() {
		if !t.Completed && task_requests.IsFarmAction(t.Action) && t.X == x && t.Y == y && t.Z == z {
			if t.Action == action || t.InProgress {
				return
			}
			t.Complete() // a tend overtaken by ripeness: the harvest replaces it
		}
	}
	s.Tasks.AddTask(&task.Task{Action: action, X: x, Y: y, Z: z,
		Data: task_requests.FarmRequest{Required: max(1, required)}})
}

// farmStep is a work step at a vat: Con, and the worker's FarmMult (the
// green thumb).
func farmStep(wc *components.WorkerComponent, entity *ecs.Entity) int {
	rate := workRate(entity, "Con") * moodMult(entity)
	if wc.WorkMult > 0 {
		rate *= wc.WorkMult
	}
	if wc.FarmMult > 0 {
		rate *= wc.FarmMult
	}
	wc.WorkCarry += rate
	steps := int(wc.WorkCarry)
	wc.WorkCarry -= float64(steps)
	return steps
}

// handleFarmTask works a tend or a harvest: to the vat, the work, then the
// vat tended, or emptied with the crop in the Farmer's bag.
func handleFarmTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	fr, _ := t.Data.(task_requests.FarmRequest)
	vat := VatAt(level, t.X, t.Y, t.Z)
	v := components.VatOf(vat)
	now := farmNow()
	switch {
	case v == nil:
		CompleteTaskWithMessage(entity, t, "No vat there") // DRAFT
		aiMemory.State = "idle"
		return
	case t.Action == task_requests.HarvestAction && !lives.VatRipe(v):
		CompleteTaskWithMessage(entity, t, "Nothing to harvest yet") // DRAFT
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
	fr.Progress += farmStep(wc, entity)
	t.Data = fr
	if fr.Progress < fr.Required {
		return
	}
	progression.AwardXP(entity, "Con", progression.XPPerTask)
	if t.Action == task_requests.TendAction {
		lives.TendVat(v, now)
		CompleteTaskWithMessage(entity, t, "Tended the algae vat") // DRAFT
		aiMemory.State = "idle"
		return
	}
	n := lives.HarvestVat(v, now)
	crop := lives.Get().Farm.Crop
	if n > 0 && crop != "" {
		if out, err := factory.Create(crop, t.X, t.Y, t.Z); err == nil {
			if out.HasComponent(components.Material) {
				out.GetComponent(components.Material).(*components.MaterialComponent).Quantity = n
			}
			entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).AddItem(out)
		}
		if OnHarvest != nil {
			OnHarvest(level, vat, n)
		}
	}
	CompleteTaskWithMessage(entity, t, "Harvested the algae vat") // DRAFT
	aiMemory.State = "idle"
}

// rawFood is what one unit of item feeds a person eating it raw (algae),
// and whether it can be eaten so.
func rawFood(item *ecs.Entity) (int, bool) {
	if item == nil || !item.HasComponent(components.Material) {
		return 0, false
	}
	n, ok := lives.Get().Farm.RawFood[item.Blueprint]
	if !ok || n <= 0 || item.GetComponent(components.Material).(*components.MaterialComponent).Quantity <= 0 {
		return 0, false
	}
	return n, true
}

// eatsRaw reports whether entity would eat raw food now: no food item in
// their bag or the stores. Materials stage 1: anyone, not only a person
// with a life, so an observer run's and a rival colony's people eat fruit
// too (a settlement with a diet never asks: HandleFindFood).
func eatsRaw(level *world.Level, entity *ecs.Entity) bool {
	if len(lives.Get().Farm.RawFood) == 0 {
		return false
	}
	if entity.HasComponent(rlcomponents.Inventory) {
		for _, it := range entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
			if it != nil && it.HasComponent(rlcomponents.Food) {
				return false
			}
		}
	}
	if !entity.HasComponent(components.Settlement) {
		return true
	}
	sc := entity.GetComponent(components.Settlement).(*components.SettlementComponent)
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return FindClosestStorageWithComponent(level, sc.Name, rlcomponents.Food, pc.GetX(), pc.GetY(), pc.GetZ()) == nil
}

// closestStorageWithRaw is the nearest store of settlementName holding raw
// food.
func closestStorageWithRaw(level *world.Level, settlementName string, x, y, z int) *ecs.Entity {
	var closest *ecs.Entity
	minDist := 99999
	for _, e := range level.Entities {
		if !e.HasComponent(components.Storage) {
			continue
		}
		sc := e.GetComponent(components.Storage).(*components.StorageComponent)
		if sc.OwnedBy != settlementName {
			continue
		}
		for _, it := range sc.Items {
			if _, ok := rawFood(it); ok {
				if d := storageDist(e, sc, x, y, z); closest == nil || d < minDist {
					closest, minDist = e, d
				}
				break
			}
		}
	}
	return closest
}

// takeRaw takes one unit of raw food from storage (the stack stays while
// any is left): the item and what it fed. Raw food with no eat mood (fruit)
// is taken before raw food with one (algae).
func takeRaw(sc *components.StorageComponent) (*ecs.Entity, int) {
	best := -1
	for i, it := range sc.Items {
		if _, ok := rawFood(it); !ok {
			continue
		}
		if best < 0 || rawMood(sc.Items[best]) && !rawMood(it) {
			best = i
		}
	}
	if best < 0 {
		return nil, 0
	}
	it := sc.Items[best]
	amount, _ := rawFood(it)
	if eatOne(it) {
		sc.Items = append(sc.Items[:best], sc.Items[best+1:]...)
	}
	return it, amount
}

// rawMood reports whether eating item gives a mood (raw algae does, fruit
// does not).
func rawMood(item *ecs.Entity) bool {
	_, ok := lives.Get().Farm.EatMoods[item.Blueprint]
	return ok
}

// NoteAte is the after of any meal: the mood the item gives (raw algae,
// algae mash) and the food line's count.
func NoteAte(level *world.Level, entity *ecs.Entity, item *ecs.Entity, amount int) {
	if l := components.LifeOf(entity); l != nil && item != nil && lives.Now != nil {
		if id, ok := lives.Get().Farm.EatMoods[item.Blueprint]; ok {
			lives.AddMood(l, id, lives.Now())
		}
	}
	if OnAte != nil && components.LifeOf(entity) != nil {
		OnAte(level, entity, amount)
	}
}

// StockMealsForTest runs the cook's stocking rule once (tests).
func StockMealsForTest(level *world.Level, s *settlement.Settlement) { stockMeals(level, s) }
