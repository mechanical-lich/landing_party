package components

import (
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Prisoner is the component type of a person the player holds
// (getting_a_ship_plan.md, "Surrender and the brig"; docs/developer/prisoners.md).
const Prisoner ecs.ComponentType = "Prisoner"

// How a prisoner was taken (decision 31: one who surrendered joins when let
// out; one taken down fighting may refuse).
const (
	TakenSurrendered = "surrendered"
	TakenFought      = "fought"
)

// PrisonerComponent marks a person held by the player: taken off a rival
// ship's crew, they attack nobody, do no work and eat the holder's food.
// What they were (their faction and their crew's presence) is kept for a
// break-out.
type PrisonerComponent struct {
	// Held is the player's settlement that holds them: the boarding party's
	// on a deck not yet the player's, the ship's once it is.
	Held string `json:"held"`
	// Taken is how: TakenSurrendered or TakenFought.
	Taken string `json:"taken"`
	// Faction is their faction when taken, Doctrine its doctrine (to arm
	// them again); Presence their crew's presence
	// (its Kin presence, cleared while held so they are not counted as its
	// crew able to fight).
	Faction  string `json:"faction,omitempty"`
	Doctrine string `json:"doctrine,omitempty"`
	Presence string `json:"presence,omitempty"`
	// Ship is the ship they were taken on, as it was called then; Day the
	// star date.
	Ship string `json:"ship,omitempty"`
	Day  int    `json:"day,omitempty"`
	// Asked is set once they have been asked to join (Let out); Refused is
	// their answer, kept from then on (decision 31).
	Asked   bool `json:"asked,omitempty"`
	Refused bool `json:"refused,omitempty"`
	// KillOrdered: the player's explicit Attack order names them (the only
	// way one taken down is killed: decision 28).
	KillOrdered bool `json:"kill_ordered,omitempty"`
	// NoEscortUntil is the level tick before which nobody tries again to
	// take them to a cell (after a walk there failed). Live only.
	NoEscortUntil uint64 `json:"-"`
}

func (p *PrisonerComponent) GetType() ecs.ComponentType { return Prisoner }

// Fought reports a prisoner taken down fighting.
func (p *PrisonerComponent) Fought() bool { return p != nil && p.Taken == TakenFought }

// PrisonerOf returns e's Prisoner component, or nil.
func PrisonerOf(e *ecs.Entity) *PrisonerComponent {
	if e == nil || !e.HasComponent(Prisoner) {
		return nil
	}
	return e.GetComponent(Prisoner).(*PrisonerComponent)
}

// HeldBy reports a living prisoner held by settlement name.
func HeldBy(e *ecs.Entity, name string) bool {
	p := PrisonerOf(e)
	return p != nil && p.Held == name && !e.HasComponent(rlcomponents.Dead)
}
