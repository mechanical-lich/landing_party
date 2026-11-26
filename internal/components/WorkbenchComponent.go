package components

import "github.com/mechanical-lich/mlge/ecs"

type CraftingStationComponent struct {
	StationID string `json:"StationID"`
	// Material is what the station's prints are made of, chosen on its
	// panel (the autonz' material selector: autonz_materials_plan.md); ""
	// for its doctrine's first material, or the director's choice.
	Material string `json:"Material,omitempty"`
}

func (c *CraftingStationComponent) GetType() ecs.ComponentType {
	return CraftingStation
}
