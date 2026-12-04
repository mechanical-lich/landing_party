package components

import "github.com/mechanical-lich/mlge/ecs"

// ChoppableComponent marks an entity a worker takes down for its Drops.
// Forage marks a wild plant (materials_plan.md, decision 2): it is gathered
// by the forage order (the Labourer's), not the mine order; everything else
// choppable (crystals, rocks, wrecks) is still mined.
type ChoppableComponent struct {
	Health int
	Forage bool `json:",omitempty"`
	// Gathered is the blueprint a foraged plant leaves where it stood (its
	// stump or picked look: GatheredComponent); "" leaves nothing.
	Gathered string `json:",omitempty"`
}

func (c *ChoppableComponent) GetType() ecs.ComponentType { return Choppable }

// IsForageable reports whether e is a wild plant gathered by the forage
// order.
func IsForageable(e *ecs.Entity) bool {
	if e == nil || !e.HasComponent(Choppable) {
		return false
	}
	return e.GetComponent(Choppable).(*ChoppableComponent).Forage
}
