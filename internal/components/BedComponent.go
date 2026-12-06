package components

import "github.com/mechanical-lich/mlge/ecs"

// BedComponent marks an entity as a bed that workers can use to rest and heal.
type BedComponent struct {
	// Treatment: a treatment bed (wounds stage 1), the Medic's workplace.
	// Only the wounded sleep in one.
	Treatment bool `json:",omitempty"`
}

func (b *BedComponent) GetType() ecs.ComponentType { return Bed }

// IsTreatmentBed reports whether e is a treatment bed.
func IsTreatmentBed(e *ecs.Entity) bool {
	if e == nil || !e.HasComponent(Bed) {
		return false
	}
	return e.GetComponent(Bed).(*BedComponent).Treatment
}
