package skills

import "github.com/mechanical-lich/mlge/ecs"

// The radiation skills (RadiationSystem): resist is immunity, granted by any
// one piece of the enviro, radiation or super radiation gear or held
// innately; heal turns radiated ground into healing (innate only).
const (
	RadiationResist = "radiation_resist"
	RadiationHeal   = "radiation_heal"
)

// RadiationProtected reports whether radiated ground does e no harm: it
// holds radiation_resist or radiation_heal, innately or from what it wears.
// The damage, the routes (internal/path) and the choice of work all read
// this one check (radiation_avoidance_plan.md).
func RadiationProtected(e *ecs.Entity) bool {
	return Has(e, RadiationResist) || Has(e, RadiationHeal)
}
