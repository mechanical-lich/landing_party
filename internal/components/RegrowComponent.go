package components

import "github.com/mechanical-lich/mlge/ecs"

// Regrow is the component type of RegrowComponent.
const Regrow ecs.ComponentType = "Regrow"

// RegrowComponent counts a stump's growth back into what it was (the
// hive's plant wall: hive_rework_plan.md, e): Ticks is how long it has
// grown.
type RegrowComponent struct {
	Ticks int `json:"ticks,omitempty"`
}

func (r *RegrowComponent) GetType() ecs.ComponentType { return Regrow }
