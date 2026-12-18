// Package sitescript runs the Mechanical BASIC scripts that lay out a site's
// map: the structure scripts (data/scripts/structures/<name>.basic, each a
// generate(x, y, w, h)) and the scenarios' setup scripts (on_setup()). It
// holds the built-in functions those scripts call (script.go), the mirror
// that reflects a structure's coordinates (mirror.go) and the loot tables
// its containers fill from (loot.go).
//
// It writes to a world.Level and knows nothing of the game's MainState:
// the game, its Star Map tools and cmd/structure-viewer all build through
// RunStructure, RunStructureWith and RunSetup. The AI scripts' bindings
// are elsewhere (internal/systems).
package sitescript

import (
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// entityPos is e's position, if it has one.
func entityPos(e *ecs.Entity) (*rlcomponents.PositionComponent, bool) {
	if e == nil || !e.HasComponent(rlcomponents.Position) {
		return nil, false
	}
	pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return pc, ok
}
