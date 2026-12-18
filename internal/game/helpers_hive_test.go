package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The hive: test levels, adults, pods, and the morph checks.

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

func hasEntity(level *world.Level, e *ecs.Entity) bool {
	for _, x := range level.Entities {
		if x == e {
			return true
		}
	}
	return false
}

// hiveTestLevel is a small level of resin (x < 8) and bare ground, with a
// hive settlement "hive:site" registered for the test.
func hiveTestLevel(t *testing.T) (*world.Level, *settlement.Settlement) {
	t.Helper()
	lvl := world.NewLevel(16, 12, 3)
	for x := 0; x < 16; x++ {
		for y := 0; y < 12; y++ {
			floor := "hive_resin"
			if x >= 8 {
				floor = "alien_ground"
			}
			lvl.SetFloor(x, y, 1, floor, 0)
		}
	}
	st := &settlement.Settlement{Name: "hive:site", CenterX: 4, CenterY: 6, CenterZ: 1}
	settlement.Settlements[st.Name] = st
	t.Cleanup(func() { delete(settlement.Settlements, st.Name) })
	return lvl, st
}

// spawnHiveAdult is a crew body of typ of presence fp1 in settlement
// hive:site.
func spawnHiveAdult(t *testing.T, lvl *world.Level, bp, typ string, x int) *ecs.Entity {
	t.Helper()
	e, err := factory.Create(bp, x, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	enrolHiveWorker(e, "hive:site")
	factory.ApplyType(e, typ, "fp1")
	lvl.AddEntity(e)
	return e
}

// podsTestLevel is hiveTestLevel with the content tables loaded and the
// presence fp1 known to be settlement hive:site's.
func podsTestLevel(t *testing.T) *world.Level {
	t.Helper()
	useContentTables(t)
	lvl, st := hiveTestLevel(t)
	presenceSettlement["fp1"] = st.Name
	t.Cleanup(func() { delete(presenceSettlement, "fp1") })
	return lvl
}
