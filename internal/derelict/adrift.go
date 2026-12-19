package derelict

import (
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// AdriftRules is data/derelicts.json's "adrift" block: how derelicts adrift
// in space are rolled (getting_a_ship_plan.md, section 4 and stage 3). The
// campaign rolls them; the game builds a derelict's deck from its look.
type AdriftRules struct {
	// ClassWeights weights the hull a derelict is built as (crashed_ship's
	// class).
	ClassWeights map[string]int `json:"class_weights"`
	// CivMakes is how many hull styles a dead star-age people built in.
	CivMakes int `json:"civ_makes"`
	// FellDecayDays is how many days since a people fell or left its ships
	// are stained, failing and derelict.
	FellDecayDays []int `json:"fell_decay_days"`
	// Clear is how far a derelict's place keeps from every other place;
	// PlaceAttempts how many tries it gets before the derelict is left out.
	Clear         float64 `json:"clear"`
	PlaceAttempts int     `json:"place_attempts"`
	// HopBack is how far short of its destination a rival ship whose hop
	// went wrong is left adrift.
	HopBack float64 `json:"hop_back"`
	// NoHelmDecay is the decay from which a hull has lost its helm (a scrap
	// hull never has one).
	NoHelmDecay int `json:"no_helm_decay"`
}

// AdriftData is the adrift rules, with defaults where the file has none.
func AdriftData() AdriftRules {
	r := AdriftRules{
		ClassWeights:  map[string]int{"scout": 30, "freighter": 30, "colony": 20, "warship": 20},
		CivMakes:      2,
		FellDecayDays: []int{365, 3650, 10950},
		Clear:         12,
		PlaceAttempts: 64,
		HopBack:       6,
		NoHelmDecay:   Derelict,
	}
	if d := Get(); d != nil && d.Adrift != nil {
		a := d.Adrift
		if len(a.ClassWeights) > 0 {
			r.ClassWeights = a.ClassWeights
		}
		if a.CivMakes > 0 {
			r.CivMakes = a.CivMakes
		}
		if len(a.FellDecayDays) == 3 {
			r.FellDecayDays = a.FellDecayDays
		}
		if a.Clear > 0 {
			r.Clear = a.Clear
		}
		if a.PlaceAttempts > 0 {
			r.PlaceAttempts = a.PlaceAttempts
		}
		if a.HopBack > 0 {
			r.HopBack = a.HopBack
		}
		if a.NoHelmDecay > 0 {
			r.NoHelmDecay = a.NoHelmDecay
		}
	}
	return r
}

// HasHelm reports whether a hull of look still has its helm: not a scrap
// hull, and not one decayed past NoHelmDecay (getting_a_ship_plan.md,
// stage 3: such a hull is salvage unless the player builds a helm).
func HasHelm(look Look) bool {
	return look.Make != "scrap" && look.Decay < AdriftData().NoHelmDecay
}

// Pick draws a key from weights in sorted key order (the rolls' own rule,
// for callers outside the package).
func Pick(rng *rand.Rand, weights map[string]int) string { return pick(rng, weights) }

// HullAirlock stands an airlock in the wall cell (x, y, z) of a hull of
// look, drawn as its make's door: working (outcome DoorWorks), dead (sealed,
// forced by the repair order: DoorDead) or none (DoorOpen). The cell's wall
// is taken out first. It returns the door, nil for none.
func HullAirlock(level *world.Level, look Look, x, y, z, outcome int) *ecs.Entity {
	level.ClearMiddle(x, y, z)
	if t := level.GetTilePtr(x, y, z); t != nil && t.Floor.IsEmpty() {
		level.SetFloor(x, y, z, HullFloor, world.TileVariantAt(HullFloor, x, y, z))
	}
	wreckDoor(level, world.PendingPlace{Kind: look.Kind, Make: look.Make}, cell{x, y, z}, outcome)
	for _, e := range EntitiesIn(level, x, y, z, 1, 1) {
		if e.HasComponent(rlcomponents.Door) {
			return e
		}
	}
	return nil
}
