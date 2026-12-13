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
