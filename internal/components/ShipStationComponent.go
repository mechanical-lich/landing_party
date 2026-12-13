package components

import "github.com/mechanical-lich/mlge/ecs"

// ShipStation is the component type of a ship's station or living fixture
// (ship_stations_plan.md, stage 1).
const ShipStation ecs.ComponentType = "ShipStation"

// ShipStationComponent marks a fixture drawn on the ship stations sheet: a
// working station, a living fixture or a store. It does nothing by itself
// in stage 1; the room it stands in is named by its department, and its
// look (normal, dark, derelict, corrupt) is its Appearance's sheet.
type ShipStationComponent struct {
	// Department is the room it makes ("Bridge", "Mess hall"), "" for none.
	Department string `json:",omitempty"`
	// AuxDark: it is dark while the ship runs on auxiliary power.
	AuxDark bool `json:",omitempty"`
}

func (c *ShipStationComponent) GetType() ecs.ComponentType { return ShipStation }

// ShipStationOf is e's ship station component, nil when it has none.
func ShipStationOf(e *ecs.Entity) *ShipStationComponent {
	if e == nil || !e.HasComponent(ShipStation) {
		return nil
	}
	return e.GetComponent(ShipStation).(*ShipStationComponent)
}
