package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/generation"
)

// loadPlanetLabData is LoadPlanetLabData for a test: the generation data the
// title screen loads, and the structure runner it registers taken off again
// when the test ends (as sitescripttest does). Left in place, every level a
// later test of the same process builds runs its stamps' and station
// modules' real scripts, and comes out unlike the same level built alone.
func loadPlanetLabData(t *testing.T) {
	t.Helper()
	if err := LoadPlanetLabData(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { generation.SetStructureRunner(nil) })
}
