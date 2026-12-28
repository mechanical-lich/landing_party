package systems

import (
	"github.com/mechanical-lich/landing_party/internal/chatter"
	"math"
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Exhaustion constants — all tunable.
const (
	sleepRollMinPct = 60 // exhaustion must be at least this % of max before idle sleep roll fires

	// Note: exhaustion recovery per sleep cycle lives in workerai
	// (sleepRecoveryPerCycle), where the sleep task applies it.
	sleepCycleLength   = 10 // turns per sleep cycle (proper bed)
	passoutCycleLength = 40 // turns per recovery cycle (no bed, 4× slower)

	// dayTireTurns: a person who lives by the day (colonist lives, a Life
	// and the campaign clock) gains a work point of exhaustion every this
	// many working turns, not every turn. A day of 18,000 ticks
	// (day_length_plan.md, stage 2) has a shift of up to 12 hours (the
	// guard's), 900 turns: 128 points, under the idle nap roll (60% of the
	// max) even for the lowest max a trait gives (fears_the_dark, 0.8 of
	// 300: 144), so nobody naps after a shift's work, and far from
	// collapsing; a night's 6 hours in a bed (45 cycles, 450 points)
	// clears it. A body without a day (robots, rival camps) tires every
	// turn as before.
	dayTireTurns = 7
)

// exhaustionPerAction maps task actions to the exhaustion added each colonist
// turn spent on that task. Actions absent from the map add no exhaustion.
var exhaustionPerAction = map[task.TaskAction]int{
	task_requests.DigAction:      1,
	task_requests.MineAction:     1,
	task_requests.BuildAction:    1,
	task_requests.PickupAction:   1,
	task_requests.RetrieveAction: 1,
	task_requests.ResearchAction: 1,
	task_requests.CraftAction:    1,
	task_requests.ForageAction:   1,
}

type NeedsSystem struct{}

func init() {
	// A person's bedtime (colonist lives, stage 1) uses the same rest.
	workerai.Rest = func(level *world.Level, entity *ecs.Entity) {
		nc, ok := entity.GetComponent(components.Needs).(*components.NeedsComponent)
		wc, ok2 := entity.GetComponent(components.Worker).(*components.WorkerComponent)
		ai, ok3 := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
		if !ok || !ok2 || !ok3 {
			return
		}
		assignRestTask(level, entity, wc, nc, ai)
		if wc.CurrentTask == nil && ai.State == "idle" {
			// No bed and no bag: at bedtime a person lies down on the floor
			// rather than stand all night. Lying down to sleep rests as fast
			// as a bed (a short night must cover a day's work); collapsing
			// from exhaustion stays the slow passout. They mind the floor
			// (slept on the floor, a mood).
			pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			t := &task.Task{Action: task_requests.PassoutAction, X: pc.GetX(), Y: pc.GetY(), Z: pc.GetZ(),
				Data: &task_requests.PassoutRequest{Required: sleepCycleLength}}
			t.Start()
			wc.CurrentTask = t
			ai.State = "task"
			emotes.Set(entity, emotes.Sleep, 5, 2)
		}
	}
}

var needsSystemRequires = []ecs.ComponentType{
	rlcomponents.Position,
	components.Worker,
	components.Needs,
	rlcomponents.MyTurn,
}

func (s *NeedsSystem) Requires() []ecs.ComponentType       { return needsSystemRequires }
func (s *NeedsSystem) UpdateSystem(data interface{}) error { return nil }

func (s *NeedsSystem) UpdateEntity(levelInterface interface{}, entity *ecs.Entity) error {
	if entity.HasComponent(rlcomponents.Dead) {
		return nil
	}

	level := levelInterface.(*world.Level)
	nc := entity.GetComponent(components.Needs).(*components.NeedsComponent)
	wc := entity.GetComponent(components.Worker).(*components.WorkerComponent)
	aiMemory := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)

	// Don't run needs for player-controlled colonists.
	if wc.RogueControlled {
		return nil
	}

	name := entityDisplayName(entity)

	// --- Hunger accumulation ---
	if nc.TickHungerBy(sickness.HungerMult(components.SicknessOf(entity))) && nc.Hunger < nc.MaxHunger {
		nc.Hunger++
	}
	workerai.TickUnderfed(entity, nc) // long hunger (wounds stage 3)
	if nc.IsStarving() && entity.HasComponent(rlcomponents.Health) {
		hc := entity.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
		hc.Health--
	}

	// --- Hunger task interrupt ---
	// Only for food there is: with none, a task (foraging, a haul of prey)
	// may be what brings some in. The hive's gatherers, hungry with the
	// stores empty, once dropped their forage for food that was not there,
	// every turn, and the hive starved by its own forage tasks (farmers by
	// choice, 2026-12-13).
	if nc.IsHungry() && wc.CurrentTask != nil && !wc.CurrentTask.Completed && wc.CurrentTask.Interruptible && workerai.FoodAvailable(level, entity) {
		chatter.Post(name, "Too hungry to continue, needs food.")
		wc.CurrentTask.ReQueue()
		wc.CurrentTask = nil
		aiMemory.State = "idle"
		emotes.Set(entity, emotes.Swirl, 10, 1)
	}

	// --- Hunger wakes a resting worker ---
	// Rest tasks can't be interrupted like work, and hunger keeps climbing through
	// them, so without this a worker sleeps through to starvation. Only wake for
	// food that exists: with none, rest is still the best thing they can do. Waking
	// keeps their exhaustion, so the usual rest rules take over again once fed.
	if nc.IsHungry() && isRestTask(wc.CurrentTask) && !workerai.IsDown(entity) && workerai.FoodAvailable(level, entity) {
		chatter.Post(name, "Woken by hunger, looking for food.")
		workerai.WakeFromRest(level, entity, wc)
		aiMemory.State = "idle"
	}

	// --- Hunger interrupts a drop-off ---
	// Food-seeking below starts only from idle, and a worker stuck carrying
	// something to a container it cannot reach (or crowded at one) never goes
	// idle: put the errand down and eat, while there is food to eat.
	if nc.IsHungry() && aiMemory.State == "dropoff" && workerai.FoodAvailable(level, entity) {
		chatter.Post(name, "Too hungry to finish carrying, looking for food.")
		workerai.AbandonDropOff(wc, aiMemory)
	}

	// --- Idle food-seeking ---
	// Only for food there is, as waking and dropping a carry above: with none,
	// findfood found nothing and set them idle again, and the next turn sent
	// them looking again, so they never took the work (foraging) that would
	// have fed them.
	if aiMemory.State == "idle" && nc.IsHungry() && !workerai.FoodAvailable(level, entity) {
		// Food-seeking returned before the sleep roll below, so a spent worker
		// with nothing to eat is sent to rest here, as before.
		if nc.Exhaustion >= nc.MaxExhaustion {
			assignRestTask(level, entity, wc, nc, aiMemory)
			return nil
		}
	} else if aiMemory.State == "idle" && nc.IsHungry() {
		aiMemory.TargetX = -1
		aiMemory.TargetY = -1
		aiMemory.State = "findfood"
		return nil
	}

	// --- Exhaustion accumulation ---
	if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
		if gain, ok := exhaustionPerAction[wc.CurrentTask.Action]; ok && nc.TickTire(tireEvery(entity)) {
			nc.Exhaustion += gain
			if nc.Exhaustion > nc.MaxExhaustion {
				nc.Exhaustion = nc.MaxExhaustion
			}
		}

		// Interrupt the task if exhaustion is maxed and the task allows it.
		if nc.Exhaustion >= nc.MaxExhaustion && wc.CurrentTask.Interruptible {
			chatter.Post(name, "Too exhausted to continue, needs rest.")
			wc.CurrentTask.ReQueue()
			wc.CurrentTask = nil
			aiMemory.State = "idle"
			emotes.Set(entity, emotes.Sleep, 5, 1)
		}
	}

	// --- Idle sleep roll ---
	// Only fires once exhaustion is meaningfully high (sleepRollMinPct of max).
	// Probability then scales linearly across the remaining range up to 100%.
	if aiMemory.State != "idle" {
		return nil
	}
	minExhaustion := nc.MaxExhaustion * sleepRollMinPct / 100
	if nc.Exhaustion < minExhaustion {
		return nil
	}
	// Map [minExhaustion, MaxExhaustion] → [0, 100] for the roll.
	pct := (nc.Exhaustion - minExhaustion) * 100 / (nc.MaxExhaustion - minExhaustion)
	if rand.Intn(100) >= pct {
		return nil
	}

	assignRestTask(level, entity, wc, nc, aiMemory)
	return nil
}

// isRestTask reports whether t is a live sleep or passout task.
func isRestTask(t *task.Task) bool {
	if t == nil || t.Completed {
		return false
	}
	return t.Action == task_requests.SleepAction || t.Action == task_requests.PassoutAction
}

// assignRestTask finds the best available rest option (known bed → visible bed
// → passout) and assigns it directly to the worker, bypassing the colony queue.
func assignRestTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, nc *components.NeedsComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)

	bedX, bedY, bedZ, found := findBed(level, entity, pc, nc)
	if found && workerai.NoWayToBed(level, entity, bedX, bedY, bedZ) {
		return // the caller lays them down where they are (wounds stage 3)
	}
	if found {
		t := &task.Task{
			Action: task_requests.SleepAction,
			X:      bedX, Y: bedY, Z: bedZ,
			Data: &task_requests.SleepRequest{
				X: bedX, Y: bedY, Z: bedZ,
				Required: sleepCycleLength,
			},
		}
		t.Start()
		wc.CurrentTask = t
		aiMemory.State = "task"
		emotes.Set(entity, emotes.Sleep, 5, 2)
		return
	}

	// No bed available. A sleeping bag lets the colonist bed down in place with
	// full (bed-quality) recovery instead of collapsing — used at the same point
	// a bed would be, not only when maxed out.
	if hasSleepingBag(entity) {
		t := &task.Task{
			Action: task_requests.PassoutAction,
			X:      pc.GetX(), Y: pc.GetY(), Z: pc.GetZ(),
			Data: &task_requests.PassoutRequest{Required: sleepCycleLength, Bedroll: true},
		}
		t.Start()
		wc.CurrentTask = t
		aiMemory.State = "task"
		emotes.Set(entity, emotes.Sleep, 5, 2)
		return
	}

	// No bag in hand — fetch one from settlement storage if available, then rest
	// with it next cycle (mirrors the find_food fetch).
	if entity.HasComponent(components.Settlement) {
		scName := entity.GetComponent(components.Settlement).(*components.SettlementComponent).Name
		if sleepingBagInStorage(level, scName) {
			// Clear any stale target left by a prior task so HandleFindBedroll
			// runs its storage search (mirrors the find_food transition above).
			aiMemory.TargetX = -1
			aiMemory.TargetY = -1
			aiMemory.State = "findbedroll"
			return
		}
	}

	// No bed and no sleeping bag anywhere: only pass out when fully maxed —
	// otherwise the colonist pushes through until a bed appears or exhaustion peaks.
	if nc.Exhaustion < nc.MaxExhaustion {
		return
	}
	t := &task.Task{
		Action: task_requests.PassoutAction,
		X:      pc.GetX(), Y: pc.GetY(), Z: pc.GetZ(),
		Data: &task_requests.PassoutRequest{Required: passoutCycleLength},
	}
	t.Start()
	wc.CurrentTask = t
	aiMemory.State = "task"
	chatter.Post(entityDisplayName(entity), "Passed out from exhaustion.")
}

// sleepingBagInStorage reports whether any settlement-owned container holds a
// sleeping bag the colonist could go fetch.
func sleepingBagInStorage(level *world.Level, settlementName string) bool {
	for _, e := range level.Entities {
		if e == nil || !e.HasComponent(components.Storage) {
			continue
		}
		sc := e.GetComponent(components.Storage).(*components.StorageComponent)
		if sc.OwnedBy == settlementName && sc.HasItem("sleeping_bag") {
			return true
		}
	}
	return false
}

// hasSleepingBag reports whether the colonist is carrying a sleeping bag.
func hasSleepingBag(entity *ecs.Entity) bool {
	if !entity.HasComponent(rlcomponents.Inventory) {
		return false
	}
	inv := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	for _, item := range inv.Bag {
		if item != nil && item.Blueprint == "sleeping_bag" {
			return true
		}
	}
	return false
}

// findBed returns the position of the best bed for this colonist: their known
// bed if it still exists, otherwise the nearest visible bed. Updates nc.LastBed
// when a new bed is discovered. A person's own bed comes first, then a bed
// nobody has, and only then another's (ship stations stage 1:
// workerai.BedClass), so nobody sleeps on the floor where they did not
// before.
func findBed(level *world.Level, self *ecs.Entity, pc *rlcomponents.PositionComponent, nc *components.NeedsComponent) (x, y, z int, found bool) {
	cx, cy, cz := pc.GetX(), pc.GetY(), pc.GetZ()
	if x, y, z, ok := workerai.SickBed(level, self); ok {
		return x, y, z, true // too sick to work: a treatment bed before their own (wounds stage 3)
	}
	claimed := claimedBeds(level, self)

	// Try the bed the colonist has used before, unless someone else has it.
	if nc.HasKnownBed {
		if bedExistsAt(level, nc.LastBedX, nc.LastBedY, nc.LastBedZ) && !claimed[[3]int{nc.LastBedX, nc.LastBedY, nc.LastBedZ}] &&
			(workerai.MayUseTreatmentBed(level, self) || !treatmentBedAt(level, nc.LastBedX, nc.LastBedY, nc.LastBedZ)) &&
			bedClassAt(level, self, nc.LastBedX, nc.LastBedY, nc.LastBedZ) != workerai.BedTheirs {
			return nc.LastBedX, nc.LastBedY, nc.LastBedZ, true
		}
		if !bedExistsAt(level, nc.LastBedX, nc.LastBedY, nc.LastBedZ) {
			nc.HasKnownBed = false
		}
	}

	// Find the nearest currently-visible bed (check both entity lists), by
	// class first: their own, nobody's, another's.
	bestDist, bestClass := -1, 0
	bx, by, bz := 0, 0, 0
	for _, ents := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range ents {
			if !e.HasComponent(components.Bed) || !e.HasComponent(rlcomponents.Position) {
				continue
			}
			if components.IsTreatmentBed(e) && !workerai.MayUseTreatmentBed(level, self) {
				continue // a treatment bed is for the wounded and the badly sick (wounds stages 1 and 3)
			}
			epc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			ex, ey, ez := epc.GetX(), epc.GetY(), epc.GetZ()
			if ez != cz || !level.GetVisible(ex, ey, ez) || claimed[[3]int{ex, ey, ez}] {
				continue
			}
			dx, dy := ex-cx, ey-cy
			dist := dx*dx + dy*dy
			class := workerai.BedClass(level, self, e)
			if bestDist < 0 || class < bestClass || class == bestClass && dist < bestDist {
				bestDist, bestClass = dist, class
				bx, by, bz = ex, ey, ez
			}
		}
	}

	if bestDist >= 0 {
		nc.LastBedX, nc.LastBedY, nc.LastBedZ = bx, by, bz
		nc.HasKnownBed = true
		return bx, by, bz, true
	}

	return 0, 0, 0, false
}

// bedClassAt is workerai.BedClass of the bed at (x, y, z) (free when
// there is none).
func bedClassAt(level *world.Level, self *ecs.Entity, x, y, z int) int {
	for _, ents := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range ents {
			if !e.HasComponent(components.Bed) || !e.HasComponent(rlcomponents.Position) {
				continue
			}
			epc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if epc.GetX() == x && epc.GetY() == y && epc.GetZ() == z {
				return workerai.BedClass(level, self, e)
			}
		}
	}
	return workerai.BedFree
}

// bedExistsAt reports whether a bed entity is still present at (x, y, z).
func bedExistsAt(level *world.Level, x, y, z int) bool {
	for _, ents := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range ents {
			if !e.HasComponent(components.Bed) || !e.HasComponent(rlcomponents.Position) {
				continue
			}
			epc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if epc.GetX() == x && epc.GetY() == y && epc.GetZ() == z {
				return true
			}
		}
	}
	return false
}

// entityDisplayName returns the colonist's individual name or "Colonist".
func entityDisplayName(entity *ecs.Entity) string {
	if entity.HasComponent(rlcomponents.Description) {
		dc := entity.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent)
		if dc.Name != "" {
			return dc.Name
		}
	}
	return "Colonist"
}

// claimedBeds is the beds other workers on the level are sleeping in or on
// their way to, or that a downed person is being carried to (a bed holds
// one), so a crowd does not all pick the nearest.
func claimedBeds(level *world.Level, self *ecs.Entity) map[[3]int]bool {
	return workerai.BedClaims(level, self)
}

// treatmentBedAt reports a treatment bed at (x, y, z).
func treatmentBedAt(level *world.Level, x, y, z int) bool {
	for _, ents := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range ents {
			if !components.IsTreatmentBed(e) || !e.HasComponent(rlcomponents.Position) {
				continue
			}
			epc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if epc.GetX() == x && epc.GetY() == y && epc.GetZ() == z {
				return true
			}
		}
	}
	return false
}

// tireEvery is the working turns a point of exhaustion takes for entity:
// dayTireTurns for a person living by the day (fewer with Spore lung), else 1.
func tireEvery(entity *ecs.Entity) int {
	if lives.Active() && components.LifeOf(entity) != nil {
		// A sickness in the lungs tires them sooner (wounds stage 3).
		return max(int(math.Round(dayTireTurns/sickness.TireMult(components.SicknessOf(entity)))), 1)
	}
	return 1
}
