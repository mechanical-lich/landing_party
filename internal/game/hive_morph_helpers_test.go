package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// checkHiveMorph checks that every creature of the given blueprints on level
// is of the hive faction and of morph, with no type and no presence (a
// scenario's own hive, not a campaign presence's).
func checkHiveMorph(t *testing.T, level *world.Level, morph string, blueprints ...string) {
	t.Helper()
	want := map[string]bool{}
	for _, b := range blueprints {
		want[b] = true
	}
	n := 0
	for _, e := range level.Entities {
		if !want[e.Blueprint] {
			continue
		}
		n++
		f := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction
		k := components.KinOf(e)
		if f != "hive" || k == nil || k.Morph != morph || k.Type != "" || k.Presence != "" {
			t.Fatalf("%s: faction %q kin %+v, want hive %s", e.Blueprint, f, k, morph)
		}
	}
	if n == 0 {
		t.Errorf("no %v on the level", blueprints)
	}
}
