package components

import "github.com/mechanical-lich/mlge/ecs"

// Vat is the component type of VatComponent.
const Vat ecs.ComponentType = "Vat"

// VatComponent is an algae vat's crop (farming_plan.md, stage 1): it grows
// by the campaign clock (lives.Now) while tended, so it grows the same live,
// in the background and in transit. lives.VatGrow keeps the account.
type VatComponent struct {
	// Grown is the ticks it has grown (ripe at the farm rules' grow_days).
	Grown int `json:"grown,omitempty"`
	// Last is the clock when Grown was last brought up to date.
	Last int `json:"last,omitempty"`
	// TendedUntil is when the Farmer's last tend runs out: it grows only
	// before then.
	TendedUntil int `json:"tended_until,omitempty"`
}

func (v *VatComponent) GetType() ecs.ComponentType { return Vat }

// VatOf returns e's Vat component, or nil.
func VatOf(e *ecs.Entity) *VatComponent {
	if e == nil || !e.HasComponent(Vat) {
		return nil
	}
	return e.GetComponent(Vat).(*VatComponent)
}
