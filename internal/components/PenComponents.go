package components

import "github.com/mechanical-lich/mlge/ecs"

// Kept and Trough are the component types of farming stage 3's animals
// (farming_plan.md, "Animals"; docs/developer/farming.md, "Stage 3").
const (
	Kept   ecs.ComponentType = "Kept"
	Trough ecs.ComponentType = "Trough"
)

// KeptComponent marks an animal caught alive (or born in a pen): it no
// longer runs its wild AI, nobody treats it as an enemy, and it lives in a
// pen the game recognises around a trough. lives.AnimalByID(Species) holds
// its numbers.
type KeptComponent struct {
	// Species is the kept animal's id (data/lives.json farm.animals).
	Species string `json:"species"`
	// Young is a young one born in a pen, grown up at GrowsAt (the
	// campaign clock); it neither breeds nor gives produce until then.
	Young   bool `json:"young,omitempty"`
	GrowsAt int  `json:"grows_at,omitempty"`
	// Led is true while a person carries it to a pen.
	Led bool `json:"led,omitempty"`
	// Owner is the settlement whose Farmers keep it.
	Owner string `json:"owner,omitempty"`
}

func (k *KeptComponent) GetType() ecs.ComponentType { return Kept }

// KeptOf returns e's Kept component, or nil.
func KeptOf(e *ecs.Entity) *KeptComponent {
	if e == nil || !e.HasComponent(Kept) {
		return nil
	}
	return e.GetComponent(Kept).(*KeptComponent)
}

// TroughComponent is a pen's trough and the pen's account: the feed in it,
// when its animals last ate, how long they have gone unfed, how far each
// species' breeding has come and the produce waiting to be collected. Like
// the vat it is brought up to the campaign clock, so a pen lives the same
// watched, in the background and in transit.
type TroughComponent struct {
	// Feed is the units of feed in it.
	Feed float64 `json:"feed,omitempty"`
	// Last is the clock when the account was last brought up to date.
	Last int `json:"last,omitempty"`
	// UnfedSince is when the feed ran out with animals in the pen (0: fed).
	UnfedSince int `json:"unfed_since,omitempty"`
	// Breed is the ticks of breeding each species has had (fed, in pairs,
	// with room), by species id.
	Breed map[string]int `json:"breed,omitempty"`
	// Produce is what waits to be collected, by item blueprint.
	Produce map[string]float64 `json:"produce,omitempty"`
	// Owner is the settlement that built it ("" the player's).
	Owner string `json:"owner,omitempty"`
}

func (t *TroughComponent) GetType() ecs.ComponentType { return Trough }

// TroughOf returns e's Trough component, or nil.
func TroughOf(e *ecs.Entity) *TroughComponent {
	if e == nil || !e.HasComponent(Trough) {
		return nil
	}
	return e.GetComponent(Trough).(*TroughComponent)
}
