package components

import "github.com/mechanical-lich/mlge/ecs"

// Pod is the component type of PodComponent.
const Pod ecs.ComponentType = "Pod"

// PodComponent is a maturing body (docs/brainstorm/hive_rework_plan.md, b):
// a unit of a typed doctrine that walked onto a tile and went into a pod
// there. Workers feed the pod its target's cost (a feed_station craft at the
// pod); once fed it ripens for Ripen ticks and the unit emerges as Into on
// the pod's tile. Killed, the unit is lost; cancelled, it comes back as
// From. The pod's Kin carries the unit's presence and settlement, and Into
// as its type, so it counts as a body of what it will be.
type PodComponent struct {
	// From is the unit's type going in, Into the type it matures into.
	From string `json:"from"`
	Into string `json:"into"`
	// ID is the unit's StableID, kept for the body that emerges.
	ID string `json:"id,omitempty"`
	// Fed: the target's cost has been delivered; Ripen is the ticks left
	// until the unit emerges (counted down only once fed); Cost is what was
	// delivered, dropped on the tile when a fed pod is cancelled.
	Fed   bool           `json:"fed,omitempty"`
	Ripen int            `json:"ripen,omitempty"`
	Cost  map[string]int `json:"cost,omitempty"`
}

func (p *PodComponent) GetType() ecs.ComponentType { return Pod }

// PodOf returns e's Pod component, or nil.
func PodOf(e *ecs.Entity) *PodComponent {
	if e == nil || !e.HasComponent(Pod) {
		return nil
	}
	return e.GetComponent(Pod).(*PodComponent)
}
