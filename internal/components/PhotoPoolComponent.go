package components

import "github.com/mechanical-lich/mlge/ecs"

// PhotoPool is the component type of PhotoPoolComponent.
const PhotoPool ecs.ComponentType = "PhotoPool"

// PhotoPoolComponent is a hive's photosynthesis pool (the hive's food; day
// length plan): it gathers biomass by the campaign clock, PerDay a day up
// to Cap, and a Pool Tender carries it to the hive's biomass pools once
// CollectAt or more has gathered. The pool is no store: the hive eats
// nothing from it until it is carried.
type PhotoPoolComponent struct {
	PerDay    float64 `json:"per_day,omitempty"`
	Cap       int     `json:"cap,omitempty"`
	CollectAt int     `json:"collect_at,omitempty"`
	// Stored is the biomass gathered and not yet collected; Last the clock
	// when it was last brought up to date.
	Stored float64 `json:"stored,omitempty"`
	Last   int     `json:"last,omitempty"`
	// Owner is the settlement that grew it, whose Pool Tenders collect.
	Owner string `json:"owner,omitempty"`
}

func (p *PhotoPoolComponent) GetType() ecs.ComponentType { return PhotoPool }

// PhotoPoolOf returns e's PhotoPool component, or nil.
func PhotoPoolOf(e *ecs.Entity) *PhotoPoolComponent {
	if e == nil || !e.HasComponent(PhotoPool) {
		return nil
	}
	return e.GetComponent(PhotoPool).(*PhotoPoolComponent)
}
