package director

import (
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// Radiation and the director's own choices (radiation_avoidance_plan.md,
// section 2): a target on radiated ground (world.RadiatedTarget) is ordered
// only when someone protected can take it, and the workers leave it to them
// (workerai.radiationKeepsOff); with nobody protected it is left alone, so
// the unprotected are not sent onto it and no order sits unclaimed. A
// target on clean ground reached across radiation is still ordered: the
// route goes round (internal/path).

// shield notes who among the colonists is protected from radiation.
func (snap *snapshot) shield() {
	snap.shielded, snap.allShielded = false, len(snap.colonists) > 0
	for _, e := range snap.colonists {
		if skills.RadiationProtected(e) {
			snap.shielded = true
		} else {
			snap.allShielded = false
		}
	}
}

// keepOff reports whether the target at (x, y, z) is on radiated ground
// with nobody protected to take it.
func (snap *snapshot) keepOff(lvl *world.Level, x, y, z int) bool {
	return !snap.shielded && world.RadiatedTarget(lvl, x, y, z) > 0
}

// buildOff reports whether a structure's footprint tile (x, y, z) is
// radiated while anyone is unprotected: a structure is used long after it
// is built (a bed, a plot, a store), so it goes on clean ground unless
// everyone is protected.
func (snap *snapshot) buildOff(lvl *world.Level, x, y, z int) bool {
	return !snap.allShielded && world.RadiatedTarget(lvl, x, y, z) > 0
}

// unitKeepsOff reports whether unit, sent to stand on (x, y, z) itself (a
// relay drone deploying), would be on radiated ground unprotected.
func unitKeepsOff(lvl *world.Level, unit *ecs.Entity, x, y, z int) bool {
	return !skills.RadiationProtected(unit) && world.RadiatedTarget(lvl, x, y, z) > 0
}
