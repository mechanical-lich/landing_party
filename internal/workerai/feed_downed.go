package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Feeding the downed (wounds_sickness_plan.md, stage 3, piece 1;
// docs/developer/wounds.md): someone who is down and has no food of their
// own is brought some by another person. It all starts from the downed
// person's own turn (lieDown), which picks who brings it, so a level with
// nobody down runs exactly as it would without it.

// Where a downed person's next meal stands (WoundsComponent.Food), "" while
// they want none.
const (
	FoodFed    = "fed"     // not hungry since FoodBy fed them
	FoodOwn    = "own"     // they carry some, and eat it when hungry
	FoodComing = "coming"  // FoodBy is on the way with it
	FoodWait   = "waiting" // there is some, and nobody free yet
	FoodNone   = "none"    // no food in the stores or on anyone who could come
	FoodNobody = "nobody"  // there is some, and nobody to bring it
	FoodNoWay  = "no_way"  // whoever tried could not get it to them
)

// OnDownedUnfed, when set, hears that a downed person will starve with no
// food on the way: why is FoodNone, FoodNobody or FoodNoWay. Once a bout.
var OnDownedUnfed func(level *world.Level, e *ecs.Entity, why string)

// feedDowned is a downed body's turn at being fed: past the data's hunger
// mark, with nothing to eat in their bag, someone is sent to bring them a
// meal; when it is urgent and nobody can, the player is told.
func feedDowned(level *world.Level, e *ecs.Entity, wc *components.WoundsComponent, nc *components.NeedsComponent) {
	f := wounds.Get().Feeding
	if f.Hunger <= 0 || nc.MaxHunger <= 0 {
		return
	}
	if nc.Hunger <= f.Hunger {
		wc.FoodAlerted = false
		if wc.Food != FoodFed {
			wc.Food, wc.FoodBy = "", ""
		}
		return
	}
	switch by := feederOf(level, e); {
	case eatsOwn(level, e, nc):
		wc.Food, wc.FoodBy = FoodOwn, ""
		return
	case by != nil:
		wc.Food, wc.FoodBy = FoodComing, personName(by)
		return
	}
	urgent := nc.Hunger >= f.Urgent
	why := FoodWait
	switch {
	case Carried(level, e):
		// Fed once they are laid down.
	case level.Tick < wc.NoFoodUntil:
		why = FoodNoWay
	default:
		var by *ecs.Entity
		if by, why = bringerFor(level, e, urgent); by != nil {
			sendWithFood(level, by, e)
			wc.Food, wc.FoodBy = FoodComing, personName(by)
			return
		}
	}
	wc.Food, wc.FoodBy = why, ""
	if urgent && why != FoodWait && !wc.FoodAlerted {
		wc.FoodAlerted = true
		if OnDownedUnfed != nil {
			OnDownedUnfed(level, e, why)
		}
	}
}

// eatsOwn reports whether a downed person has food with them. A food item
// they eat when hungry (eatFromBag); raw food, with no other to be had, is
// eaten here by the same rule as anyone's (eatsRaw).
func eatsOwn(level *world.Level, e *ecs.Entity, nc *components.NeedsComponent) bool {
	inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	if !ok {
		return false
	}
	rawAt := -1
	if len(dietOf(e)) == 0 && eatsRaw(level, e) {
		rawAt = firstRaw(e, inv.Bag)
	}
	for i, it := range inv.Bag {
		if it != nil && it.HasComponent(rlcomponents.Food) {
			return true
		}
		amount, ok := rawFood(it)
		if i != rawAt || !ok {
			continue
		}
		if nc.IsHungry() {
			nc.Eat(amount)
			if eatOne(it) {
				inv.Bag = append(inv.Bag[:i], inv.Bag[i+1:]...)
			}
			NoteAte(level, e, it, amount)
		}
		return true
	}
	return false
}

// feederOf is who on the level is bringing target food.
func feederOf(level *world.Level, target *ecs.Entity) *ecs.Entity {
	for _, e := range level.Entities {
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || wc.CurrentTask == nil || wc.CurrentTask.Completed || e.HasComponent(rlcomponents.Dead) {
			continue
		}
		if r, ok := wc.CurrentTask.Data.(*task_requests.FeedDownedRequest); ok && r.Target == target {
			return e
		}
	}
	return nil
}

// How ready someone is to bring food, best first (bringReady); -1: not at
// all. The last three are only asked when it is urgent.
const (
	bringFree   = iota // awake with nothing to do
	bringAtWork        // at work that can be put down
	bringAsleep
	bringCalled // called to a post, hungry themselves, or sick in bed
)

// bringerFor is who brings e a meal: with a Medic at work on the level the
// Medic, else the nearest person of the settlement awake and free, as with
// carrying (medicRounds, carryWithoutMedic). When it is urgent, anyone: the
// free first, then those at work they can put down, then sleepers. nil and
// why not (FoodNone, FoodNobody; FoodWait while it is not urgent).
func bringerFor(level *world.Level, e *ecs.Entity, urgent bool) (*ecs.Entity, string) {
	sc, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent)
	x, y, z, ok2 := posOf(e)
	if !ok || !ok2 {
		return nil, FoodNobody
	}
	stocked := mealStore(level, e, x, y, z) != nil
	medic := !urgent && medicOn(level, sc.Name)
	reach := wounds.Get().Reach
	var best *ecs.Entity
	bestReady, bestD := 0, 0
	food := stocked
	for _, o := range level.Entities {
		if o == e || !components.IsColonyWorker(o, sc.Name) {
			continue
		}
		ox, oy, oz, ok := posOf(o)
		if !ok {
			continue
		}
		d := dist(x, y, z, ox, oy, oz)
		if d > reach || !canBring(o) {
			continue
		}
		if !stocked {
			if item, _ := mealInBag(level, o, e); item == "" {
				continue
			}
			food = true
		}
		ready := bringReady(o)
		if ready < 0 || !urgent && ready != bringFree || medic && !medicAtWork(o, sc.Name) {
			continue
		}
		if best == nil || ready < bestReady || ready == bestReady && d < bestD {
			best, bestReady, bestD = o, ready, d
		}
	}
	switch {
	case best != nil:
		return best, ""
	case !food:
		return nil, FoodNone
	case urgent:
		return nil, FoodNobody
	}
	return nil, FoodWait
}

// canBring reports a person who may bring someone food at all: people, not
// robots (as with carrying), on their feet and under nobody's direct hand.
func canBring(o *ecs.Entity) bool {
	wc := o.GetComponent(components.Worker).(*components.WorkerComponent)
	if IsDown(o) || wc.RogueControlled || !wounds.Takes(o.Blueprint) {
		return false
	}
	l := lifeOf(o)
	return l == nil || !l.Drafted && l.Withdrawn <= lives.Now()
}

// bringReady is how ready o is to go now.
func bringReady(o *ecs.Entity) int {
	wc := o.GetComponent(components.Worker).(*components.WorkerComponent)
	ai, ok := o.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	if !ok {
		return -1
	}
	ready := bringFree
	switch t := wc.CurrentTask; {
	case t == nil || t.Completed:
		if ai.State != "idle" {
			return -1 // eating, or putting something away: free in a moment
		}
	case t.Action == task_requests.SleepAction || t.Action == task_requests.PassoutAction:
		ready = bringAsleep
	case t.Interruptible && !task_requests.PlayerSent(t.Action):
		ready = bringAtWork
	default:
		return -1
	}
	if ready == bringFree && PhaseOf(o) == lives.PhaseSleep {
		ready = bringAsleep // on the way to bed
	}
	if nc, ok := o.GetComponent(components.Needs).(*components.NeedsComponent); ok && nc.IsHungry() {
		return bringCalled
	}
	if l := lifeOf(o); l != nil && l.Called != "" || SickWantsBed(o) {
		return bringCalled
	}
	return ready
}

// sendWithFood has by put down what they are at and bring target a meal.
func sendWithFood(level *world.Level, by, target *ecs.Entity) {
	wc := by.GetComponent(components.Worker).(*components.WorkerComponent)
	if t := wc.CurrentTask; t != nil && !t.Completed {
		if t.Action == task_requests.SleepAction || t.Action == task_requests.PassoutAction {
			WakeFromRest(level, by, wc)
		} else {
			t.ReQueue()
		}
	}
	x, y, z, _ := posOf(target)
	assign(by, task_requests.FeedDownedAction, x, y, z, &task_requests.FeedDownedRequest{Target: target})
}

// mealStore is the nearest container of e's settlement to (x, y, z) holding
// what e would eat: food, else (none in reach) raw food, by the rules anyone
// eats by.
func mealStore(level *world.Level, e *ecs.Entity, x, y, z int) *ecs.Entity {
	sc, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent)
	if !ok {
		return nil
	}
	if s := FindClosestStorageWithComponent(level, sc.Name, rlcomponents.Food, x, y, z); s != nil {
		return s
	}
	return closestStorageWithRaw(level, e, sc.Name, x, y, z)
}

// mealInBag is what by carries that would feed target: a food item, else raw
// food when target would eat it raw. "" for none.
func mealInBag(level *world.Level, by, target *ecs.Entity) (item string, n int) {
	inv, ok := by.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	if !ok {
		return "", 0
	}
	for _, it := range inv.Bag {
		if it != nil && it.HasComponent(rlcomponents.Food) {
			return it.Blueprint, 1
		}
	}
	if !eatsRaw(level, target) {
		return "", 0
	}
	if i := firstRaw(target, inv.Bag); i >= 0 {
		it := inv.Bag[i]
		amount, _ := rawFood(it)
		return it.Blueprint, min(rawMeal(amount), it.GetComponent(components.Material).(*components.MaterialComponent).Quantity)
	}
	return "", 0
}

// rawMeal is how many units of a raw food feeding amount each make a meal.
func rawMeal(amount int) int {
	return max(1, (lives.Get().Farm.MealWorth+amount-1)/amount)
}

// takeMeal takes a meal for target from store into by's bag: a food item, else
// a meal's worth of raw food (by takeRaw's order).
func takeMeal(store *components.StorageComponent, by, target *ecs.Entity) (item string, n int) {
	inv, ok := by.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	if !ok {
		return "", 0
	}
	if it := store.TakeOneWithComponent(rlcomponents.Food); it != nil {
		inv.AddItem(it)
		return it.Blueprint, 1
	}
	it, amount := takeRaw(store, target)
	if it == nil {
		return "", 0
	}
	n = 1
	if more := min(rawMeal(amount)-1, store.CountResource(it.Blueprint)); more > 0 && store.DeductResource(it.Blueprint, more) {
		n += more
	}
	giveFarmItem(by, it.Blueprint, n, 0, 0, 0)
	return it.Blueprint, n
}

// handleFeedDownedTask: with no food in their bag the bringer fetches a meal
// from the nearest store, walks to the downed person and, after a little
// work beside them, feeds them. Given up when they get up, die or cannot be
// reached; what was fetched stays in the bringer's bag.
func handleFeedDownedTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	r, ok := t.Data.(*task_requests.FeedDownedRequest)
	done := func(msg string) {
		CompleteTaskWithMessage(entity, t, msg)
		aiMemory.State = "idle"
		wc.ApproachFailTicks = 0
	}
	if !ok || r.Target == nil || r.Target.HasComponent(rlcomponents.Dead) || !IsDown(r.Target) {
		done("No one to feed") // DRAFT
		return
	}
	giveUp := func(msg string) {
		components.WoundsOf(r.Target).NoFoodUntil = level.Tick + carryRetry
		done(msg)
	}
	if r.Turns++; r.Turns > carryMaxTurns {
		giveUp("Could not get the food to them") // DRAFT
		return
	}
	cx, cy, cz, _ := posOf(entity)
	if !r.Fetched {
		if r.Item, r.N = mealInBag(level, entity, r.Target); r.Item == "" {
			store := mealStore(level, r.Target, cx, cy, cz)
			if store == nil {
				done("No food to bring") // DRAFT
				return
			}
			sx, sy, sz, _ := posOf(store)
			if !rlai.WithinRange(cx, cy, cz, sx, sy, sz, 1, 1, 0) {
				if walkTo(level, entity, wc, sx, sy, sz) {
					giveUp("Could not reach the food") // DRAFT
				}
				return
			}
			r.Item, r.N = takeMeal(store.GetComponent(components.Storage).(*components.StorageComponent), entity, r.Target)
		}
		r.Fetched = r.Item != ""
		wc.ApproachFailTicks = 0
		return
	}
	tx, ty, tz, _ := posOf(r.Target)
	if !rlai.WithinRange(cx, cy, cz, tx, ty, tz, 1, 1, 0) {
		if walkTo(level, entity, wc, tx, ty, tz) {
			giveUp("Could not get the food to them") // DRAFT
		}
		return
	}
	r.Progress++
	emotes.Set(entity, emotes.Dots3, 2, 1)
	if r.Progress < wounds.Get().Feeding.Turns {
		return
	}
	if !feedFromHand(level, entity, r.Target, r.Item, r.N) {
		r.Fetched, r.Item, r.N, r.Progress = false, "", 0, 0 // it is gone: fetch another
		return
	}
	done("Fed " + personName(r.Target)) // DRAFT
}

// feedFromHand gives target n of item from by's bag to eat; false when none
// is there.
func feedFromHand(level *world.Level, by, target *ecs.Entity, item string, n int) bool {
	inv, ok := by.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	nc, ok2 := target.GetComponent(components.Needs).(*components.NeedsComponent)
	if !ok || !ok2 {
		return false
	}
	ate, fed := (*ecs.Entity)(nil), 0
	for i := 0; i < len(inv.Bag) && n > 0; {
		it := inv.Bag[i]
		amount := 0
		if it != nil && it.Blueprint == item {
			if it.HasComponent(rlcomponents.Food) {
				amount = it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount
			} else {
				amount, _ = rawFood(it)
			}
		}
		if amount <= 0 {
			i++
			continue
		}
		ate, fed, n = it, fed+amount, n-1
		if eatOne(it) {
			inv.Bag = append(inv.Bag[:i], inv.Bag[i+1:]...)
		}
	}
	if ate == nil {
		return false
	}
	nc.Eat(fed)
	NoteAte(level, target, ate, fed)
	if wc := components.WoundsOf(target); wc != nil {
		wc.Food, wc.FoodBy, wc.FoodAlerted = FoodFed, personName(by), false
	}
	emotes.Set(target, emotes.Heart, 6, 2)
	return true
}
