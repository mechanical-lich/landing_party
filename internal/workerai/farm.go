package workerai

import (
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/progression"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/sickness"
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

// QueueVatWork queues what a vat or plot needs from a Farmer in s's
// queue: a harvest when it is ripe, a tend when its tending is about to run
// out, a sowing when a plot has a crop chosen and its seed is in the stores
// (stage 2), unless one is already queued for it. Work waits for a Farmer
// like every job's (decision 2 of the lives plan's jobs).
func QueueVatWork(level *world.Level, s *settlement.Settlement, vat *ecs.Entity, now int) {
	v := components.VatOf(vat)
	if v == nil || s == nil {
		return
	}
	pc := vat.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	var action task.TaskAction
	required := 0
	var cost map[string]int
	f := lives.Get().Farm
	switch {
	case lives.VatRipe(v):
		action, required = task_requests.HarvestAction, f.HarvestWork
	case lives.VatNeedsTending(v, now):
		action, required = task_requests.TendAction, f.TendWork
	case lives.VatNeedsSowing(v):
		c := lives.CropOf(v)
		cost = map[string]int{c.Seed: 1}
		if !sowQueued(s, x, y, z) && (level == nil || !checkSettlementStorageForCraft(level, s.Name, cost)) {
			return // no seed in the stores: the plot waits (the food line says so)
		}
		action, required = task_requests.SowAction, f.SowWork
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
		Data: task_requests.FarmRequest{Required: max(1, required), Cost: cost}})
}

// sowQueued reports whether a sowing is already queued at (x, y, z).
func sowQueued(s *settlement.Settlement, x, y, z int) bool {
	for _, t := range s.Tasks.GetTasks() {
		if !t.Completed && t.Action == task_requests.SowAction && t.X == x && t.Y == y && t.Z == z {
			return true
		}
	}
	return false
}

// CancelSowing drops a sowing queued at (x, y, z) that nobody has started
// (the player chose another crop for the plot).
func CancelSowing(s *settlement.Settlement, x, y, z int) {
	if s == nil {
		return
	}
	for _, t := range s.Tasks.GetTasks() {
		if !t.Completed && !t.InProgress && t.Action == task_requests.SowAction && t.X == x && t.Y == y && t.Z == z {
			t.Complete()
		}
	}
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

// handleFarmTask works a tend, a harvest or a sowing: to the vat or plot
// (for a sowing, with its seed fetched from the stores first), the work,
// then the vat tended, the plot sown, or the crop in the Farmer's bag.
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
	case t.Action == task_requests.SowAction && !sowMatches(v, fr):
		dropDelivered(level, fr.Delivered, t.X, t.Y, t.Z)
		CompleteTaskWithMessage(entity, t, "Nothing to sow there") // DRAFT
		aiMemory.State = "idle"
		return
	}
	if t.Action == task_requests.SowAction {
		delivered, paid := deliverMaterials(level, entity, wc, aiMemory, fr.Cost, fr.Delivered, t.X, t.Y, t.Z)
		fr.Delivered = delivered
		t.Data = fr
		if !paid || wc.CurrentTask == nil {
			return
		}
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
	name := growerName(vat)
	switch t.Action {
	case task_requests.TendAction:
		lives.TendVat(v, now)
		CompleteTaskWithMessage(entity, t, "Tended the "+name) // DRAFT
		aiMemory.State = "idle"
		return
	case task_requests.SowAction:
		lives.SowVat(v, now)
		CompleteTaskWithMessage(entity, t, "Sowed the "+name) // DRAFT
		aiMemory.State = "idle"
		return
	}
	crop := lives.CropOf(v)
	item, _ := lives.YieldOf(v)
	n := lives.HarvestVat(v, now)
	if n > 0 && item != "" {
		giveFarmItem(entity, item, n, t.X, t.Y, t.Z)
		if crop != nil && crop.SeedBack > 0 {
			giveFarmItem(entity, crop.Seed, crop.SeedBack, t.X, t.Y, t.Z)
		}
		if OnHarvest != nil {
			OnHarvest(level, vat, n)
		}
	}
	CompleteTaskWithMessage(entity, t, "Harvested the "+name) // DRAFT
	aiMemory.State = "idle"
}

// sowMatches reports whether a sowing still fits its plot: a crop chosen,
// not yet sown, and the seed the task fetches is that crop's.
func sowMatches(v *components.VatComponent, fr task_requests.FarmRequest) bool {
	c := lives.CropOf(v)
	return lives.VatNeedsSowing(v) && c != nil && fr.Cost[c.Seed] > 0
}

// giveFarmItem puts n of a material into the Farmer's bag (a harvest, the
// seed it gives back); it goes to the stores like any carried material.
func giveFarmItem(entity *ecs.Entity, blueprint string, n, x, y, z int) {
	out, err := factory.Create(blueprint, x, y, z)
	if err != nil {
		return
	}
	if out.HasComponent(components.Material) {
		out.GetComponent(components.Material).(*components.MaterialComponent).Quantity = n
	}
	entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).AddItem(out)
}

// growerName is a vat's or plot's name in a message ("algae vat", "farm
// plot", "grow tray").
func growerName(e *ecs.Entity) string {
	if e != nil && e.HasComponent(rlcomponents.Description) {
		if n := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name; n != "" {
			return strings.ToLower(n)
		}
	}
	return "vat"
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

// riskyRaw reports a raw food that e, who can fall sick, does better without
// while there is any other: one that can give a sickness (Gut rot). For
// anyone who catches nothing, no food is, and they choose as if there were no
// such thing.
func riskyRaw(e, item *ecs.Entity) bool {
	_, risky := sickness.Get().Raw[item.Blueprint]
	return risky && sickness.Catches(e)
}

// firstRaw is the index of the raw food eater takes from a bag: the first
// that is safe for them, else the first; -1 for none.
func firstRaw(eater *ecs.Entity, bag []*ecs.Entity) int {
	first := -1
	for i, it := range bag {
		if _, ok := rawFood(it); !ok {
			continue
		}
		if !riskyRaw(eater, it) {
			return i
		}
		if first < 0 {
			first = i
		}
	}
	return first
}

// closestStorageWithRaw is the nearest store of settlementName holding raw
// food that is safe for eater, else the nearest holding any.
func closestStorageWithRaw(level *world.Level, eater *ecs.Entity, settlementName string, x, y, z int) *ecs.Entity {
	if s := closestStorageWithRawThat(level, settlementName, x, y, z, func(it *ecs.Entity) bool { return !riskyRaw(eater, it) }); s != nil {
		return s
	}
	return closestStorageWithRawThat(level, settlementName, x, y, z, func(*ecs.Entity) bool { return true })
}

func closestStorageWithRawThat(level *world.Level, settlementName string, x, y, z int, wanted func(*ecs.Entity) bool) *ecs.Entity {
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
			if _, ok := rawFood(it); ok && wanted(it) {
				if d := storageDist(e, sc, x, y, z); closest == nil || d < minDist {
					closest, minDist = e, d
				}
				break
			}
		}
	}
	return closest
}

// takeRaw takes one unit of raw food for eater from storage (the stack stays
// while any is left): the item and what it fed. What is safe for them goes
// before what can sicken them (riskyRaw); then raw food with no eat mood
// (fruit) before raw food with one (algae).
func takeRaw(sc *components.StorageComponent, eater *ecs.Entity) (*ecs.Entity, int) {
	better := func(a, b *ecs.Entity) bool { // a before b
		if ra, rb := riskyRaw(eater, a), riskyRaw(eater, b); ra != rb {
			return rb
		}
		return !rawMood(a) && rawMood(b)
	}
	best := -1
	for i, it := range sc.Items {
		if _, ok := rawFood(it); !ok {
			continue
		}
		if best < 0 || better(it, sc.Items[best]) {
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
// algae mash), what a raw meal may give (Gut rot) and the food line's count.
func NoteAte(level *world.Level, entity *ecs.Entity, item *ecs.Entity, amount int) {
	if l := components.LifeOf(entity); l != nil && item != nil && lives.Now != nil {
		// Not fussy: vat food's own moods pass them by (farming stage 3).
		if id, ok := lives.Get().Farm.EatMoods[item.Blueprint]; ok && !(lives.IsVatFood(item.Blueprint) && lives.VatUnbothered(l)) {
			lives.AddMood(l, id, lives.Now())
		}
		lives.NoteVatMeal(l, item.Blueprint, lives.Now())
	}
	ateRaw(level, entity, item) // Gut rot (wounds stage 3)
	if OnAte != nil && components.LifeOf(entity) != nil {
		OnAte(level, entity, amount)
	}
}

// StockMealsForTest runs the cook's stocking rule once (tests).
func StockMealsForTest(level *world.Level, s *settlement.Settlement) { stockMeals(level, s) }
