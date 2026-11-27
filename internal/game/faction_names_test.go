package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The hive is named openly (the hidden identity was dropped, 2026-11-27):
// its Star Map label and tag, its stage, its alerts and its bodies carry
// its own names, and the HUD, the inspector and the Encyclopedia name its
// faction and blueprint as they do every other faction's (the greys' and a
// rival colony's included, which the old rule also hid).
func TestFactionsNamedPlainly(t *testing.T) {
	observerRunActive = false
	fd := campaign.LoadFactionData()
	hive := fd.Doctrine("hive")
	top := len(hive.Stages) - 1
	if got := hive.StageName(top); got != "overgrowth" {
		t.Errorf("top stage = %q, want overgrowth (DRAFT)", got)
	}
	loc := &campaign.Location{ID: "x", Name: "Kepler"}
	if m := hive.MorphAt(loc); m.Name != "Hive" || m.Singular != "hive" || m.Tag != "HIVE" || m.Blueprint != "xeno" {
		t.Errorf("hive morph = %+v", m)
	}
	if g := fd.Doctrine("greyish").MorphAt(loc); g.Name != "Greys" {
		t.Errorf("greys keep their morph's name, got %+v", g)
	}
	for _, s := range []string{hive.OrbitAlert(loc), hive.RaidAlert(loc), hive.LaunchAlert(loc)} {
		if !strings.Contains(strings.ToLower(s), "hive") {
			t.Errorf("alert does not name the hive: %q", s)
		}
	}
	// The humans' factions by their race's word (the reframe), every other
	// by its key.
	for f, want := range map[string]string{"hive": "hive", "greyish": "greyish", "colony": "humans", "autonz": "autonz"} {
		if got := hudFactionLabel(f); got != want {
			t.Errorf("HUD faction line for %s = %q, want %q", f, got, want)
		}
	}

	// The Encyclopedia card: faction and id for every faction.
	for bp, want := range map[string]string{"hive_node": "hive", "greyish": "greyish", "colonist": "humans"} {
		desc := factory.GetDescription(bp)
		if desc == nil {
			t.Errorf("no blueprint %s", bp)
			continue
		}
		found := false
		for _, a := range encyclopediaAttrs(desc) {
			if a[0] == "Faction" && a[1] == want {
				found = true
			}
		}
		if !found || !strings.Contains(synthDescription(bp, desc), "Faction: "+want) {
			t.Errorf("%s card does not name its faction %s", bp, want)
		}
	}

	// A top-stage hive on a level: its bodies carry their type's name and
	// the inspector names faction and blueprint.
	ms, site := hiveTestSite(t, 7, 30, top, 0)
	materialiseFactions(ms.campaign, site, ms.level, ms.scenario)
	names := map[string]bool{}
	inspected := 0
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(rlcomponents.Description) {
				continue
			}
			dc := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent)
			if dc.Faction != "hive" {
				continue
			}
			names[dc.Name] = true
			inspected++
			_, lines := inspectEntity(ms.campaign, ms.level, e)
			text := strings.Join(lines, "\n")
			if !strings.Contains(text, "Faction: hive") || !strings.Contains(text, "Blueprint: "+e.Blueprint) {
				t.Errorf("inspector on %s does not name faction and blueprint:\n%s", e.Blueprint, text)
			}
		}
	}
	if inspected == 0 {
		t.Fatal("fixture: no hive entity")
	}
	for n := range names {
		if strings.Contains(strings.ToLower(n), "xeno") {
			t.Errorf("a hive body is still named %q", n)
		}
	}
	if !names["Mother Plant"] {
		t.Errorf("no Mother Plant by name among %v", names)
	}
}
