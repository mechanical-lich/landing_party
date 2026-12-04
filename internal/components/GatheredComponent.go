package components

import "github.com/mechanical-lich/mlge/ecs"

// Gathered is the component type of GatheredComponent.
const Gathered ecs.ComponentType = "Gathered"

// GatheredComponent marks a wild plant after it was foraged (materials
// stage 1): it stays where it stood in its gathered look (a stump, a picked
// tree), is not foraged again, and is cleared when a structure is built on
// its tile. RegrowInto, when set, is the plant it grows back into
// RegrowDays after it was gathered (a picked fruit tree's fruit), by the
// campaign clock: ReadyAt is that clock's tick.
type GatheredComponent struct {
	RegrowInto string `json:",omitempty"`
	RegrowDays int    `json:",omitempty"`
	ReadyAt    int    `json:",omitempty"`
}

func (g *GatheredComponent) GetType() ecs.ComponentType { return Gathered }

// GatheredOf returns e's Gathered component, or nil.
func GatheredOf(e *ecs.Entity) *GatheredComponent {
	if e == nil || !e.HasComponent(Gathered) {
		return nil
	}
	return e.GetComponent(Gathered).(*GatheredComponent)
}
