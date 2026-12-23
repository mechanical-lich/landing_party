package world

import "github.com/mechanical-lich/mlge/ecs"

// The airlocks aboard a ship, for the people who walk through them
// (docs/brainstorm/ship_stations_plan.md, "People work the airlock
// themselves"). The air code (internal/game/air.go) notes them each time it
// finds the rooms: an airlock is a room, whole, with two airlock doors or
// more, none of them onto a smaller room. The routes (internal/path) and the
// steps (internal/workerai/airlock_use.go) read them. Nil on any level with
// no airlock door aboard a ship, where nothing here is asked. Not saved.

// Airlocks is a level's airlocks.
type Airlocks struct {
	// Own is a ship of the player's: a lock on its doors counts for nothing.
	Own bool
	// Steps is what going through an airlock counts for on a route, in
	// steps, both doors together; GiveUp how many of a person's turns they
	// wait at one for the same thing.
	Steps, GiveUp int
	// Look finds the air again now: called whenever one of its doors moves,
	// so a door opened and shut between two looks is not missed.
	Look func()

	rooms []*AirlockRoom
	door  map[[3]int]*AirlockRoom
	in    map[[3]int]*AirlockRoom
}

// AirlockRoom is one airlock: the floor between its doors, and the doors.
type AirlockRoom struct {
	Tiles [][3]int
	Doors []*ecs.Entity
}

// Add notes a room, its doors standing at (at[i]).
func (a *Airlocks) Add(r *AirlockRoom, at [][3]int) {
	if a.door == nil {
		a.door, a.in = map[[3]int]*AirlockRoom{}, map[[3]int]*AirlockRoom{}
	}
	a.rooms = append(a.rooms, r)
	for _, t := range r.Tiles {
		a.in[t] = r
	}
	for _, t := range at {
		a.door[t] = r
	}
}

// Rooms is how many airlocks there are.
func (a *Airlocks) Rooms() int {
	if a == nil {
		return 0
	}
	return len(a.rooms)
}

// AnyDoor reports whether is holds for any airlock's door.
func (a *Airlocks) AnyDoor(is func(e *ecs.Entity) bool) bool {
	for _, r := range a.rooms {
		for _, d := range r.Doors {
			if is(d) {
				return true
			}
		}
	}
	return false
}

// RoomOf is the airlock whose door stands at t, nil for none.
func (a *Airlocks) RoomOf(t [3]int) *AirlockRoom {
	if a == nil {
		return nil
	}
	return a.door[t]
}

// RoomAt is the airlock whose floor t is, nil for none.
func (a *Airlocks) RoomAt(t [3]int) *AirlockRoom {
	if a == nil {
		return nil
	}
	return a.in[t]
}
