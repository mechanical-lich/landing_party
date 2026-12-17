package components

import "github.com/mechanical-lich/mlge/ecs"

// Built is the component type of BuiltComponent.
const Built ecs.ComponentType = "Built"

// BuiltComponent marks a fixture a settlement's people built
// (dismantling_plan.md, stage 1: "your own"). The build handler sets it on
// every fixture it places; the tutorial's supply pad carries it too. A
// fixture with no mark on a site was found there (a wreck's, a station's,
// a ruin's). Aboard the player's ship every fixture is the player's, mark
// or not.
type BuiltComponent struct {
	// By is the settlement that built it.
	By string `json:"by"`
}

func (b *BuiltComponent) GetType() ecs.ComponentType { return Built }

// MarkBuilt marks e as built by settlement by.
func MarkBuilt(e *ecs.Entity, by string) {
	if e == nil {
		return
	}
	if e.HasComponent(Built) {
		e.GetComponent(Built).(*BuiltComponent).By = by
		return
	}
	e.AddComponent(&BuiltComponent{By: by})
}

// BuiltBy is the settlement that built e, "" when nobody's people did (or
// it was built before the mark).
func BuiltBy(e *ecs.Entity) string {
	if e == nil || !e.HasComponent(Built) {
		return ""
	}
	return e.GetComponent(Built).(*BuiltComponent).By
}
