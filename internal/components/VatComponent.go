package components

import "github.com/mechanical-lich/mlge/ecs"

// Vat is the component type of VatComponent.
const Vat ecs.ComponentType = "Vat"

// VatComponent is a grower's crop (farming_plan.md): an algae vat (stage 1),
// or a farm plot or grow tray sown with a crop (stage 2). It grows by the
// campaign clock (lives.Now) while tended, so it grows the same live, in the
// background and in transit. lives.VatGrow keeps the account.
type VatComponent struct {
	// Grown is the ticks it has grown (ripe at its crop's grow days).
	Grown int `json:"grown,omitempty"`
	// Last is the clock when Grown was last brought up to date.
	Last int `json:"last,omitempty"`
	// TendedUntil is when the Farmer's last tend runs out: it grows only
	// before then.
	TendedUntil int `json:"tended_until,omitempty"`

	// Plot (from the blueprint) is a farm plot or grow tray: it grows the
	// crop sown in it (stage 2), not algae. Tray (from the blueprint) is a
	// grow tray: the tray gives its crop what it needs (the farm rules'
	// tray_climate), not the ground (the biome's climate).
	Plot bool `json:"plot,omitempty"`
	Tray bool `json:"tray,omitempty"`
	// Crop is the species chosen for a plot ("" none yet); Sown whether it
	// is in the ground (sown, growing or ripe) or waits to be sown.
	Crop string `json:"crop,omitempty"`
	Sown bool   `json:"sown,omitempty"`
	// Owner is the settlement that built it, whose Farmers work it ("" the
	// player's: the ship's own vat, a vat placed or saved before owners).
	Owner string `json:"owner,omitempty"`
}

func (v *VatComponent) GetType() ecs.ComponentType { return Vat }

// VatOf returns e's Vat component, or nil.
func VatOf(e *ecs.Entity) *VatComponent {
	if e == nil || !e.HasComponent(Vat) {
		return nil
	}
	return e.GetComponent(Vat).(*VatComponent)
}
