// Package airlock is a ship's airlock door (docs/brainstorm/
// ship_stations_plan.md, "Using the airlock"). There is one kind: opened and
// shut by order or by the player's people on their way through, letting the air through while open. Two of them round a
// room make an airlock, of whatever size; nothing ties one to the other.
// The air is internal/game/air.go's, the orders
// internal/workerai/door_orders.go's.
//
// A shut airlock door is Locked, so no walking up to it opens it and no route
// goes through it but those of people who can work it (internal/path); an open one is neither locked nor solid, and anyone
// passes.
package airlock

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Doors is the airlock doors on level.
func Doors(level *world.Level) []*ecs.Entity {
	if level == nil {
		return nil
	}
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if components.AirlockDoorOf(e) != nil && doorOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
				out = append(out, e)
			}
		}
	}
	return out
}

// At is the airlock door at (x, y, z), nil for none.
func At(level *world.Level, x, y, z int) *ecs.Entity {
	if level == nil {
		return nil
	}
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if components.AirlockDoorOf(e) != nil && doorOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			return e
		}
	}
	return nil
}

// Sides is the four sides of a tile.
var Sides = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// Fit makes e, a door, an airlock door, shut.
func Fit(e *ecs.Entity) {
	if doorOf(e) == nil {
		return
	}
	if components.AirlockDoorOf(e) == nil {
		e.AddComponent(&components.AirlockDoorComponent{})
	}
	Shut(e)
}

// IsOpen reports an open door.
func IsOpen(e *ecs.Entity) bool {
	d := doorOf(e)
	return d != nil && d.Open
}

// LetsAirThrough reports a door that holds no seal: an airlock's, open.
// Every other door holds its seal open or shut.
func LetsAirThrough(e *ecs.Entity) bool {
	return components.AirlockDoorOf(e) != nil && IsOpen(e)
}

// Open opens an airlock door. Its lock, if it was another's, is broken.
func Open(e *ecs.Entity) {
	d, ad := doorOf(e), components.AirlockDoorOf(e)
	if d == nil || ad == nil {
		return
	}
	d.Open, d.Locked, d.AutoOpened = true, false, false
	ad.Held, ad.ByOrder = false, false
	e.RemoveComponent(rlcomponents.Solid)
}

// Shut shuts an airlock door, locked.
func Shut(e *ecs.Entity) {
	d, ad := doorOf(e), components.AirlockDoorOf(e)
	if d == nil || ad == nil {
		return
	}
	ad.ByOrder = false
	d.Open, d.Locked, d.AutoOpened = false, true, false
	if !e.HasComponent(rlcomponents.Solid) {
		e.AddComponent(&rlcomponents.SolidComponent{})
	}
}

// Blocked reports somebody (alive, downed or not) in e's doorway: it cannot
// shut on them.
func Blocked(level *world.Level, e *ecs.Entity) bool {
	x, y, z, ok := pos(e)
	if !ok {
		return false
	}
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, b := range buf {
		if b != e && b.HasComponents(rlcomponents.Health, rlcomponents.Initiative) && !b.HasComponent(rlcomponents.Dead) {
			return true
		}
	}
	return false
}

func doorOf(e *ecs.Entity) *rlcomponents.DoorComponent {
	if e == nil || !e.HasComponent(rlcomponents.Door) {
		return nil
	}
	return e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
}

func pos(e *ecs.Entity) (x, y, z int, ok bool) {
	if e == nil || !e.HasComponent(rlcomponents.Position) {
		return 0, 0, 0, false
	}
	p := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return p.GetX(), p.GetY(), p.GetZ(), true
}
