package components

import "github.com/mechanical-lich/mlge/ecs"

// BedComponent marks an entity as a bed that workers can use to rest and heal.
type BedComponent struct {
	// Treatment: a treatment bed (wounds stage 1), the Medic's workplace.
	// Only the wounded sleep in one.
	Treatment bool `json:",omitempty"`
	// Owner is the stable id of the person whose bed it is, OwnerName
	// their name (ship_stations_plan.md stage 1): the first person to
	// sleep in it with no bed of their own on the level, taken over when
	// the owner is no longer on the level (dead, in a pod or away).
	Owner     string `json:",omitempty"`
	OwnerName string `json:",omitempty"`
}

func (b *BedComponent) GetType() ecs.ComponentType { return Bed }

// IsTreatmentBed reports whether e is a treatment bed.
func IsTreatmentBed(e *ecs.Entity) bool {
	if e == nil || !e.HasComponent(Bed) {
		return false
	}
	return e.GetComponent(Bed).(*BedComponent).Treatment
}
