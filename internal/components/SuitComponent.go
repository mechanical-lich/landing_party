package components

import "github.com/mechanical-lich/mlge/ecs"

// Suit is the component type of SuitComponent.
const Suit ecs.ComponentType = "Suit"

// SuitComponent is a space suit (hull_breach_plan.md, stage 1). On the suit
// item it says what wearing it does; on a person it is the suit they wear,
// over their ordinary gear, taken from a rack for work in vacuum and put
// back after (workerai's suit rule). A worn suit is not in any slot or bag:
// it lives here until it is handed back, and becomes an item again then.
type SuitComponent struct {
	// Blueprint is the suit item worn (on a person); empty on the item.
	Blueprint string `json:",omitempty"`
	// Skills are what the suit grants while worn (vacuum_resist): copied
	// from the item's Skills when it is put on.
	Skills []string `json:",omitempty"`
	// WorkMult multiplies the wearer's work rate (slower in a suit); 0 is 1.
	WorkMult float64 `json:",omitempty"`
	// CarryMult multiplies what the wearer can carry; 0 is 1.
	CarryMult float64 `json:",omitempty"`
	// Armour is the colonist_layers armour tag the wearer is drawn in on
	// all four armour slots while suited (the owner's suit, column 17).
	Armour string `json:",omitempty"`
}

func (s *SuitComponent) GetType() ecs.ComponentType { return Suit }

// SuitOf returns e's Suit component, or nil.
func SuitOf(e *ecs.Entity) *SuitComponent {
	if e == nil || !e.HasComponent(Suit) {
		return nil
	}
	return e.GetComponent(Suit).(*SuitComponent)
}

// WornSuit is the suit a person wears, or nil when they wear none (a suit
// item's own component is not a worn suit).
func WornSuit(e *ecs.Entity) *SuitComponent {
	if s := SuitOf(e); s != nil && s.Blueprint != "" {
		return s
	}
	return nil
}
