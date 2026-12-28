package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// baseWorkStat is the stat value at which a worker performs a task at the
// reference rate of 1.0 progress/tick — the speed every handler used before
// stat scaling existed. Fresh colonists start with all stats at 10, so their
// pacing is unchanged; progression and high-stat chassis (e.g. the Str-12
// excavator robot) only ever speed work up, never below this baseline.
const baseWorkStat = 10.0

const (
	// minWorkRate keeps stat scaling a pure bonus: the original balance is the
	// slowest a task can ever go, so low/unset stats never regress pacing.
	minWorkRate = 1.0
	// maxWorkRate guards against absurd progress jumps if stats ever climb far
	// past the colonist cap.
	maxWorkRate = 3.0
)

// baseCarryCapacity is how many stack units a worker with baseline Str carries
// on a gather trip. Only the gather planner enforces it; haul, pickup orders and
// crafted output ignore it so no existing flow can get stuck on a full bag.
const baseCarryCapacity = 20

// CarryCapacity returns the stack units the entity may carry on a gather trip:
// baseCarryCapacity scaled by Str, floored at the baseline so low or unset
// stats are never a penalty.
//
// A worn space suit cuts it by its CarryMult (hull_breach_plan.md), never
// below one unit.
func CarryCapacity(entity *ecs.Entity) int {
	capacity := baseCarryCapacity
	if entity.HasComponent(rlcomponents.Stats) {
		sc := entity.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
		capacity = max(baseCarryCapacity, int(float64(baseCarryCapacity)*float64(sc.Str)/baseWorkStat))
	}
	if ws := components.WornSuit(entity); ws != nil && ws.CarryMult > 0 {
		capacity = max(1, int(float64(capacity)*ws.CarryMult))
	}
	if m := wounds.CarryMult(components.WoundsOf(entity)); m < 1 {
		capacity = max(1, int(float64(capacity)*m)) // a break (wounds stage 1)
	}
	return capacity
}

// carryUnits is what one bag item counts for: a stack's quantity, or 1 for a
// non-stackable item.
func carryUnits(item *ecs.Entity) int {
	if item.HasComponent(components.Material) {
		return item.GetComponent(components.Material).(*components.MaterialComponent).Quantity
	}
	return 1
}

// CarryUsed sums the stack units in the entity's bag.
func CarryUsed(entity *ecs.Entity) int {
	if !entity.HasComponent(rlcomponents.Inventory) {
		return 0
	}
	used := 0
	for _, item := range entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
		used += carryUnits(item)
	}
	return used
}

// carryFree returns the room left in the bag, 0 when it is already overfull.
func carryFree(entity *ecs.Entity) int {
	free := CarryCapacity(entity) - CarryUsed(entity)
	if free < 0 {
		return 0
	}
	return free
}

// workRate returns the per-tick progress multiplier for the named governing
// stat ("Str", "Int", "Dex", "Con"). Entities without a StatsComponent (or an
// unrecognised stat) fall back to the baseline rate.
func workRate(entity *ecs.Entity, stat string) float64 {
	if !entity.HasComponent(rlcomponents.Stats) {
		return minWorkRate
	}
	sc := entity.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
	v := 0
	switch stat {
	case "Str":
		v = sc.Str
	case "Int":
		v = sc.Int
	case "Dex":
		v = sc.Dex
	case "Con":
		v = sc.Con
	}
	rate := float64(v) / baseWorkStat
	if rate < minWorkRate {
		return minWorkRate
	}
	if rate > maxWorkRate {
		return maxWorkRate
	}
	return rate
}

// workStep advances the worker's fractional work carry by the governing stat's
// rate and returns the whole number of progress steps to apply this tick
// (always >= 1, since workRate is floored at 1.0). Sub-unit fractions bank on
// the WorkerComponent so a rate of e.g. 1.3 averages out across ticks instead
// of truncating to 1 every tick.
func workStep(wc *components.WorkerComponent, entity *ecs.Entity, stat string) int {
	rate := workRate(entity, stat) * moodMult(entity)
	if wc.WorkMult > 0 {
		rate *= wc.WorkMult
	}
	wc.WorkCarry += rate
	steps := int(wc.WorkCarry)
	wc.WorkCarry -= float64(steps)
	return steps
}

// mineStep is workStep for mining: the worker's MineMult on top (the greys'
// salvage rigs speed their mine work, live only).
func mineStep(wc *components.WorkerComponent, entity *ecs.Entity) int {
	return multStep(wc, entity, wc.MineMult)
}

// digStep is workStep for digging: the worker's DigMult on top (the greys'
// tunnelling, from their type).
func digStep(wc *components.WorkerComponent, entity *ecs.Entity) int {
	return multStep(wc, entity, wc.DigMult)
}

// multStep is a Str workStep with an extra multiplier m (0 or 1: none).
func multStep(wc *components.WorkerComponent, entity *ecs.Entity, m float64) int {
	if m <= 0 || m == 1 {
		return workStep(wc, entity, "Str")
	}
	rate := workRate(entity, "Str") * m * moodMult(entity)
	if wc.WorkMult > 0 {
		rate *= wc.WorkMult
	}
	wc.WorkCarry += rate
	steps := int(wc.WorkCarry)
	wc.WorkCarry -= float64(steps)
	return steps
}

// boreOn is a boring worker's dig carried on (the greys' tunnelling bore: a
// type's bore): after (tx, ty, tz) is dug from (wx, wy), up to Bore-1 more
// tiles straight on in the same direction are cleared, while each is solid
// rock: never ore (the mine work takes that), a structure or open ground.
func boreOn(level *world.Level, wc *components.WorkerComponent, wx, wy, tx, ty, tz int) {
	if wc.Bore <= 1 {
		return
	}
	dx, dy := tx-wx, ty-wy
	if dx < -1 || dx > 1 || dy < -1 || dy > 1 || dx == 0 && dy == 0 || dx != 0 && dy != 0 {
		return // only straight on from an orthogonal neighbour
	}
	x, y := tx, ty
	for i := 1; i < wc.Bore; i++ {
		x, y = x+dx, y+dy
		t := level.GetTilePtr(x, y, tz)
		if t == nil || t.Middle.IsEmpty() || world.DepositDrop(world.TileDefinitions[t.Middle.Type].Name) != "" {
			return
		}
		if level.GetEntityAt(x, y, tz) != nil {
			return
		}
		clearTileRadiation(t)
		level.ClearMiddle(x, y, tz)
		level.InvalidateSunColumn(x, y)
	}
}

// moodMult is a person's mood's work speed (colonist lives, stage 1), times
// a worn space suit's (hull_breach_plan.md: slower in a suit), times their
// wounds' (wounds stage 1: cuts and burns), times their sickness's and being
// underfed (stage 3); 1 for anyone without any of them.
func moodMult(entity *ecs.Entity) float64 {
	return lifeMult(entity) * suitWorkMult(entity) * woundWorkMult(entity) * sickWorkMult(entity) * underfedWorkMult(entity)
}

// suitWorkMult is a worn suit's work speed, 1 without one.
func suitWorkMult(entity *ecs.Entity) float64 {
	if ws := components.WornSuit(entity); ws != nil && ws.WorkMult > 0 {
		return ws.WorkMult
	}
	return 1
}

// lifeMult is a person's mood's work speed, 1 for anyone without a day.
func lifeMult(entity *ecs.Entity) float64 {
	if l := lifeOf(entity); l != nil {
		m := lives.WorkMult(l.Mood)
		if isTeen(l) && lives.Get().Family.TeenWork > 0 {
			m *= lives.Get().Family.TeenWork
		}
		return m
	}
	return 1
}

// BuildSpeed, when set, is the multiplier on build work at (x, y, z) of
// level (the game's: a shipyard's welding arms near a yard tile; 0 or 1 for
// none). Read only on a level with a shipyard.
var BuildSpeed func(level *world.Level, x, y, z int) float64

// buildSpeedAt is BuildSpeed's multiplier, 0 (none) on a level with no
// shipyard or with no hook.
func buildSpeedAt(level *world.Level, x, y, z int) float64 {
	if BuildSpeed == nil || level == nil || len(level.Yards) == 0 {
		return 0
	}
	return BuildSpeed(level, x, y, z)
}
