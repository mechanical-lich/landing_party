package director

import (
	"slices"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/research"
)

// shipbuildingTechs are the Shipbuilding tree (getting_a_ship_plan.md,
// decision 26) and the FTL drive's research that hangs from it: the
// player's own orders, never a director's; and the ship guns' three (ship_combat_plan.md,
// stage 1), the same.
var shipbuildingTechs = []string{"shipbuilding", "yard_machinery", "heavy_yards", "ftl_drive_construction", "ship_gunnery", "beam_weapons", "torpedoes"}

// The settlement director never researches the Shipbuilding techs nor Ship
// Gunnery, with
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

// Every doctrine's settlement director passes the three gun techs over, even with
// them put in its tree, everything else in the tree known but one tech, which
// it does research.
func TestEveryDirectorLeavesGunneryToThePlayer(t *testing.T) {
	const open = "encyclopedia"
	guns := []string{"ship_gunnery", "beam_weapons", "torpedoes"}
	n := 0
	for id, doc := range campaign.LoadFactionData().Doctrines {
		if doc.Settlement == nil || doc.Settlement.Director == nil {
			continue
		}
		walks := false
		for _, p := range doc.Settlement.Director.Priorities {
			walks = walks || p.Research
		}
		if !walks {
			continue
		}
		n++
		s, o := testSite(t, 2, map[string]int{"metal": 400, "crystal": 200, "biomass": 200})
		o.instant = true
		st := *s.Doctrine
		st.Research = append(append(slices.Clone(doc.Settlement.Research), guns...), open)
		s.Doctrine = &st
		s.Known = nil
		for _, k := range st.Research {
			if k != open && !slices.Contains(guns, k) {
				s.Known = append(s.Known, k)
			}
		}
		s.Known = append(s.Known, "tactical_systems")
		// Each is open: once with none of them known, once with the first.
		for _, known := range [][]string{nil, guns[:1]} {
			s.Known = append(s.Known, known...)
			d := New(1)
			for tick := 0; tick < 40; tick++ {
				d.Plan(s, tick*100)
			}
		}
		for _, tech := range guns {
			if slices.Contains(o.log, "research:"+tech) {
				t.Errorf("%s: the director researched %s", id, tech)
			}
		}
		if !slices.Contains(o.log, "research:"+open) {
			t.Errorf("%s: the director researched nothing open to it: %v", id, o.log)
		}
	}
	if n < 4 {
		t.Errorf("%d doctrines with a research rung", n)
	}
}
