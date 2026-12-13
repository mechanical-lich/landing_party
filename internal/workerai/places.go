package workerai

import (
	"slices"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The ship's living fixtures (ship_stations_plan.md, stage 1, section 5;
// docs/developer/lives.md, "The ship's living fixtures"). They are the
// day's seats and tables and the needs' beds, found and used as those are;
// data/lives.json "places" names which give a mood of their own: a meal in
// the mess, free time in the rec room, a place of one's own, and the small
// comforts.

// Bed classes for findBed: the sleeper's own, nobody's (or an owner no
// longer on the level), someone else's.
const (
	BedOwn = iota
	BedFree
	BedTheirs
)

// BedClass is which of the three bed b is to self. Someone without a life
// (a robot, a rival camp) finds every bed free, as before beds were owned.
func BedClass(level *world.Level, self, b *ecs.Entity) int {
	bc, ok := b.GetComponent(components.Bed).(*components.BedComponent)
	if !ok || bc.Owner == "" || lifeOf(self) == nil {
		return BedFree
	}
	if bc.Owner == components.EnsureStableID(self) {
		return BedOwn
	}
	if personOnLevel(level, bc.Owner) == nil {
		return BedFree // its owner is gone: dead, in a pod or away
	}
	return BedTheirs
}

// personOnLevel is the living person with that stable id on level, nil
// when there is none.
func personOnLevel(level *world.Level, id string) *ecs.Entity {
	for _, e := range level.Entities {
		if e == nil || components.LifeOf(e) == nil || e.HasComponent(rlcomponents.Dead) {
			continue
		}
		if sc, ok := e.GetComponent(components.StableID).(*components.StableIDComponent); ok && sc.ID == id {
			return e
		}
	}
	return nil
}

// bedAt is the bed at (x, y, z), nil for none.
func bedAt(level *world.Level, x, y, z int) *ecs.Entity {
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(components.Bed) {
				continue
			}
			if bx, by, bz, ok := posOf(e); ok && bx == x && by == y && bz == z {
				return e
			}
		}
	}
	return nil
}

// ClaimBed makes the bed at (x, y, z) the sleeper's when it is free (no
// owner, or one no longer on the level) and they own no other bed on the
// level. A treatment bed is nobody's. Only people own beds.
func ClaimBed(level *world.Level, entity *ecs.Entity, x, y, z int) {
	if lifeOf(entity) == nil {
		return
	}
	b := bedAt(level, x, y, z)
	if b == nil || components.IsTreatmentBed(b) || BedClass(level, entity, b) != BedFree {
		return
	}
	id := components.EnsureStableID(entity)
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, o := range list {
			if bc, ok := o.GetComponent(components.Bed).(*components.BedComponent); ok && o != b && bc.Owner == id {
				return // they have a bed of their own here
			}
		}
	}
	bc := b.GetComponent(components.Bed).(*components.BedComponent)
	bc.Owner, bc.OwnerName = id, personName(entity)
}

// noteQuarters is a person's waking in the bed at (x, y, z): in their own
// bed with a locker and a keepsake within reach, a place of their own; in
// any bed with a wash unit within reach, a small comfort.
func noteQuarters(level *world.Level, entity *ecs.Entity, x, y, z int) {
	l := lifeOf(entity)
	b := bedAt(level, x, y, z)
	if l == nil || b == nil {
		return
	}
	p := lives.Get().Places
	now := lives.Now()
	if BedClass(level, entity, b) == BedOwn && components.EnsureStableID(entity) == b.GetComponent(components.Bed).(*components.BedComponent).Owner &&
		nearestOf(level, p.Lockers, x, y, z, p.QuartersReach) != nil && nearestOf(level, p.Keepsakes, x, y, z, p.QuartersReach) != nil {
		lives.AddMood(l, lives.MoodOwnQuarters, now)
	}
	if nearestOf(level, p.Wash, x, y, z, p.ComfortReach) != nil {
		lives.AddMood(l, lives.MoodComforts, now)
	}
}

// noteMess is a meal eaten beside a mess table with the galley in reach.
func noteMess(level *world.Level, entity *ecs.Entity, l *components.LifeComponent, now int) {
	p := lives.Get().Places
	x, y, z, _ := posOf(entity)
	t := nearestOf(level, p.MessTables, x, y, z, 2) // at it, or one seat along (besideTable)
	if t == nil {
		return
	}
	tx, ty, tz, _ := posOf(t)
	if nearestOf(level, p.Galley, tx, ty, tz, p.GalleyReach) != nil {
		lives.AddMood(l, lives.MoodAteInMess, now)
	}
}

// noteSeat is free time earned at seat: the rec room's, and the small
// comforts of a lounge chair or a view port in reach.
func noteSeat(level *world.Level, seat *ecs.Entity, l *components.LifeComponent, now int) {
	p := lives.Get().Places
	if slices.Contains(p.RecSeats, seat.Blueprint) {
		lives.AddMood(l, lives.MoodRecRoom, now)
	}
	x, y, z, _ := posOf(seat)
	if slices.Contains(p.Lounges, seat.Blueprint) || nearestOf(level, p.Views, x, y, z, p.ComfortReach) != nil {
		lives.AddMood(l, lives.MoodComforts, now)
	}
}
