package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// The hooks derelict_layout_test.go reads the looks through. On dev, where
// the golden was written, each was a no-op: names as they are, no station
// dressing, no forced looks.

// derelictBaseName is the tile a look is of.
var derelictBaseName = world.TileBase

// dressStationForTest dresses a station site as the game does once it is
// set up.
func dressStationForTest(level *world.Level, params map[string]any, seed int64) {
	generation.DressStation(level, params, seed)
}

// layPendingForTest places the growths, as a site's build does last.
func layPendingForTest(level *world.Level) { derelict.LayPending(level) }

// derelictForceModes are the looks TestDerelictLayoutUnchanged builds with:
// as rolled, the worst, and a clean standard hull.
var derelictForceModes = []string{"rolled", "worst", "clean"}

// forceDerelictLooks makes every rolled look mode's, until the test ends.
func forceDerelictLooks(t *testing.T, mode string) {
	t.Helper()
	saved := derelict.Force
	t.Cleanup(func() { derelict.Force = saved })
	switch mode {
	case "worst":
		derelict.Force = func(l derelict.Look) derelict.Look {
			l.Decay, l.Corruption = derelict.Derelict, derelict.Consuming
			return l
		}
	case "clean":
		derelict.Force = func(l derelict.Look) derelict.Look {
			l.Decay, l.Corruption = derelict.Clean, derelict.None
			if l.Kind == derelict.Ship {
				l.Make = "standard"
			}
			return l
		}
	default:
		derelict.Force = nil
	}
}

// forceDerelictDecay forces every rolled look's decay, until the test ends.
func forceDerelictDecay(t *testing.T, decay int) {
	t.Helper()
	saved := derelict.Force
	t.Cleanup(func() { derelict.Force = saved })
	derelict.Force = func(l derelict.Look) derelict.Look {
		l.Decay = decay
		return l
	}
}

// forceDerelictMode forces the looks of a stage 2 mode: as rolled, a decay
// by name (stained, failing, derelict), or the worst look.
func forceDerelictMode(t *testing.T, mode string) {
	t.Helper()
	switch mode {
	case "stained":
		forceDerelictDecay(t, derelict.Stained)
	case "failing":
		forceDerelictDecay(t, derelict.Failing)
	case "derelict":
		forceDerelictDecay(t, derelict.Derelict)
	default:
		forceDerelictLooks(t, mode)
	}
}

// cleanAsDev lays a clean place as dev did, until the test ends: every
// station on the frame its plan names, with no live grid, no woken
// defences, no doors in its doorways and no doors in a wreck's (what a
// clean place gains in stage 2, checked apart).
func cleanAsDev(t *testing.T) {
	t.Helper()
	savedFrame := generation.ForceFrame
	r := derelict.Rules()
	savedGrid, savedDef, savedDoors := r.GridLivePct, r.Defences, r.WreckDoors
	savedWorks, savedOpen := r.DoorwayWorks, r.DoorwayOpen
	t.Cleanup(func() {
		generation.ForceFrame = savedFrame
		r.GridLivePct, r.Defences, r.WreckDoors = savedGrid, savedDef, savedDoors
		r.DoorwayWorks, r.DoorwayOpen = savedWorks, savedOpen
	})
	generation.ForceFrame = func(planned string) string { return planned }
	r.GridLivePct, r.Defences, r.WreckDoors = nil, nil, 0
	// A clean station's doorways open, as dev built them.
	r.DoorwayWorks = append([]int{0}, savedWorks[1:]...)
	r.DoorwayOpen = append([]int{100}, savedOpen[1:]...)
}
