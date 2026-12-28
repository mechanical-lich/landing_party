package workerai

import (
	"math"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Catching a sickness (wounds_sickness_plan.md, stage 3, piece 4;
// docs/developer/wounds.md, "Sickness"): from a sick world's air, from someone
// near, from a spore pod's burst, and (piece 5) from a raw meal. Every roll is sickness.Chance, never the
// shared source, and on a world that is not sick, with nobody catching about,
// nothing here does anything.

// catchingFor is the ticks a level stays marked as having someone whose
// sickness passes on, after their turn: longer than any turn takes.
const catchingFor = 50

// KeepsOutSickness reports whether what e wears (or is) keeps a sickness in
// the air out, and their own in: the whole enviro outfit, or a space suit.
func KeepsOutSickness(e *ecs.Entity) bool { return ResistsVacuum(e) }

// AirRisk reports whether e, on level, could fall sick from its air as they
// are now.
func AirRisk(level *world.Level, e *ecs.Entity) bool {
	return level != nil && level.Sick != nil && sickness.Catches(e) &&
		sickness.CanCatch(components.SicknessOf(e), level.Sick.Kind) && !KeepsOutSickness(e)
}

// tickCatching is a turn of what e may catch where they stand.
func tickCatching(level *world.Level, e *ecs.Entity) {
	if level == nil {
		return
	}
	if len(sickness.Passing(components.SicknessOf(e))) > 0 && !KeepsOutSickness(e) {
		level.CatchingUntil = level.Tick + catchingFor
	}
	if AirRisk(level, e) {
		// A day's chance, spread over the day's turns: part of a day is that
		// part of the chance, and nothing has to be counted.
		day := wounds.Get().TurnsPerDay
		p := 1 - math.Pow(1-sickness.Get().AirChance, 1/float64(max(day, 1)))
		if sickness.Chance("air", components.EnsureStableID(e), level.Sick.Site, level.Tick) < p {
			sickness.Catch(sickness.Of(e), components.Caught{Kind: level.Sick.Kind, By: components.CaughtFromAir,
				Cause: level.Sick.Place, Site: level.Sick.Site})
		}
	}
	if level.Tick < level.CatchingUntil {
		tickNear(level, e)
	}
}

// tickNear counts e's turns of the day near someone whose sickness passes on.
// The turn that makes the hour is the day's one chance of catching it.
func tickNear(level *world.Level, e *ecs.Entity) {
	if !sickness.Catches(e) || KeepsOutSickness(e) {
		return
	}
	from, kind := catchingNear(level, e)
	if from == nil {
		return
	}
	day := int(level.Tick / lives.TicksPerDay)
	if lives.Now != nil {
		day = lives.Now() / lives.TicksPerDay
	}
	sc, near := sickness.Of(e), sickness.Get().Near
	if sc.NearDay != day {
		sc.Near, sc.NearDay = 0, day
	}
	if sc.Near++; sc.Near == near.Turns() && sickness.Chance("near", components.EnsureStableID(e), kind, day) < near.Chance {
		sickness.Catch(sc, components.Caught{Kind: kind, By: components.CaughtFromPerson, Cause: "from " + personName(from)}) // DRAFT
	}
}

// catchingNear is the first person near enough to e, nothing solid between,
// with a sickness that passes on and that e can catch, and its kind.
func catchingNear(level *world.Level, e *ecs.Entity) (*ecs.Entity, string) {
	x, y, z, ok := posOf(e)
	if !ok {
		return nil, ""
	}
	reach := sickness.Get().Near.Tiles
	for _, o := range level.Entities {
		if o == e || !Sick(o) || o.HasComponent(rlcomponents.Dead) {
			continue
		}
		ox, oy, oz, ok := posOf(o)
		if !ok || oz != z || max(abs(ox-x), abs(oy-y)) > reach || KeepsOutSickness(o) {
			continue
		}
		for _, kind := range sickness.Passing(components.SicknessOf(o)) {
			if sickness.CanCatch(components.SicknessOf(e), kind) && openBetween(level, x, y, ox, oy, z) {
				return o, kind
			}
		}
	}
	return nil, ""
}

// openBetween reports whether no wall or shut door stands on the line from
// (x0, y0) to (x1, y1), the ends left out.
func openBetween(level *world.Level, x0, y0, x1, y1, z int) bool {
	n := max(abs(x1-x0), abs(y1-y0))
	for i := 1; i < n; i++ {
		at := func(a, b int) int { return a + int(math.Round(float64((b-a)*i)/float64(n))) }
		x, y := at(x0, x1), at(y0, y1)
		t := level.GetTilePtr(x, y, z)
		if t == nil || !t.Middle.IsEmpty() && world.TileDefinitions[t.Middle.Type].Solid {
			return false
		}
		if o := level.GetSolidEntityAt(x, y, z); o != nil && o.HasComponent(rlcomponents.Door) &&
			!o.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).Open {
			return false
		}
	}
	return true
}

// ateRaw is a meal of item: a raw food of the data's may give its sickness.
// The outfit does not come into it.
func ateRaw(level *world.Level, e, item *ecs.Entity) {
	if level == nil || item == nil || !sickness.Catches(e) {
		return
	}
	r, ok := sickness.Get().Raw[item.Blueprint]
	if !ok || !sickness.CanCatch(components.SicknessOf(e), r.Kind) {
		return
	}
	if sickness.Chance("raw", components.EnsureStableID(e), item.Blueprint, level.Tick) < r.Chance {
		sickness.Catch(sickness.Of(e), components.Caught{Kind: r.Kind, By: components.CaughtFromFood,
			Cause: "raw " + strings.ToLower(wounds.CauseName(item))}) // DRAFT
	}
}

// Burst is attacker's hit on e: a blueprint of the data's bursts (a spore pod)
// may give its sickness.
func Burst(level *world.Level, attacker, e *ecs.Entity) {
	b, ok := sickness.Get().Bursts[attacker.Blueprint]
	if !ok || e.HasComponent(rlcomponents.Dead) || !sickness.Catches(e) || KeepsOutSickness(e) ||
		!sickness.CanCatch(components.SicknessOf(e), b.Kind) {
		return
	}
	x, y, z, _ := posOf(attacker)
	if sickness.Chance("burst", components.EnsureStableID(e), x, y, z, level.Tick) < b.Chance {
		sickness.Catch(sickness.Of(e), components.Caught{Kind: b.Kind, By: components.CaughtFromBurst,
			Cause: "a " + strings.ToLower(wounds.CauseName(attacker))}) // DRAFT
	}
}
