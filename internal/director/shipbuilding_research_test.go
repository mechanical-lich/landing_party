package director

import (
	"slices"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/research"
)

// shipbuildingTechs are the Shipbuilding tree (getting_a_ship_plan.md,
// decision 26) and the FTL drive's research that hangs from it: the
// player's own orders, never a director's.
var shipbuildingTechs = []string{"shipbuilding", "yard_machinery", "heavy_yards", "ftl_drive_construction"}

// The settlement director never researches the Shipbuilding techs, with
// every other tech of the colony's tree known, a lab standing and the
// materials in stock; the one ordinary tech left open it does research.
func TestDirectorLeavesShipbuildingToThePlayer(t *testing.T) {
	s, o := testSite(t, 2, map[string]int{"metal": 400, "metal_ore": 50, "crystal": 200, "wood": 40, "fruit": 20,
		"radioactive_material": 40, "machine_parts": 10})
	o.instant = true
	for _, k := range s.Doctrine.Research {
		tech, ok := research.GetTech(k)
		if !ok {
			t.Fatalf("the colony's tree names %q, not in research.json", k)
		}
		if slices.Contains(shipbuildingTechs, k) {
			if !tech.ManualOnly {
				t.Errorf("%s is not manual_only", k)
			}
			continue
		}
		if k != "encyclopedia" {
			s.Known = append(s.Known, k)
		}
	}
	for _, k := range shipbuildingTechs {
		if !slices.Contains(s.Doctrine.Research, k) {
			t.Errorf("%s is not in the colony's tree", k)
		}
	}
	d := New(1)
	for tick := 0; tick < 40; tick++ {
		d.Plan(s, tick*100)
	}
	for _, l := range o.log {
		for _, k := range shipbuildingTechs {
			if l == "research:"+k {
				t.Errorf("the director researched %s", k)
			}
		}
	}
	if !slices.Contains(o.log, "research:encyclopedia") {
		t.Errorf("the director researched nothing open to it: %v", o.log)
	}
}
