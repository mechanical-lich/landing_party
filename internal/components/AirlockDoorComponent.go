package components

import "github.com/mechanical-lich/mlge/ecs"

// AirlockDoor is the component type of an airlock door aboard a ship
// (ship_stations_plan.md, "Using the airlock").
const AirlockDoor ecs.ComponentType = "AirlockDoor"

// AirlockDoorComponent marks an airlock door: opened and shut by order, or by
// the player's people on their way through (workerai/airlock_use.go), never by
// walking up to it, and while open letting the air through
// (package airlock). Two of them round a room make an airlock. A door
// without it does as it always has.
type AirlockDoorComponent struct {
	// Held is a lock that is not the player's (a rival ship's door onto
	// space): it is forced before it opens to an order. It counts for
	// nothing on a ship of the player's.
	Held bool `json:",omitempty"`
	// ByOrder is a door the player ordered open: it stays open until an
	// order shuts it, whoever walks through.
	ByOrder bool `json:",omitempty"`
}

func (c *AirlockDoorComponent) GetType() ecs.ComponentType { return AirlockDoor }

// AirlockDoorOf is e's airlock door component, nil when it has none.
func AirlockDoorOf(e *ecs.Entity) *AirlockDoorComponent {
	if e == nil || !e.HasComponent(AirlockDoor) {
		return nil
	}
	return e.GetComponent(AirlockDoor).(*AirlockDoorComponent)
}
