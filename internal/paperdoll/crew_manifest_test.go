package paperdoll

import (
	"path/filepath"
	"testing"
)

// The crew sheets (made from the Spaceplant people by cmd/crew-convert) are a
// second set the game can be pointed at instead of the colonist sheets. They
// must stand in for them completely: every piece on its sheet, every armour
// item and the colonist blueprint finding their pieces, and every preset and
// weapon drawing.
func TestCrewSheetsStandInForTheColonistSheets(t *testing.T) {
	m, err := Load(dataDir + "crew_layers.json")
	if err != nil {
		t.Fatal(err)
	}
	sheets := loadSheets(t, m)
	size := m.CellSize
	fits := func(what string, p *Pixels, col, row int) {
		if col < 0 || row < 0 || (col+1)*size > p.W || (row+1)*size > p.H {
			t.Errorf("%s at column %d row %d is off its sheet", what, col, row)
		}
	}
	bc, oc := m.BodyColumns, m.OutfitColumns
	for name, b := range m.Bodies {
		fits("body "+name, sheets.Bodies, max(bc.Head, bc.Torso, bc.Legs, bc.Feet), b.Row)
		if b.Skin == ([3][3]uint8{}) {
			t.Errorf("body %q has no skin", name)
		}
	}
	for name, h := range m.Heads {
		fits("head "+name, sheets.Heads, h.Col, h.Row)
	}
	for name, o := range m.Torsos {
		fits("torso "+name, sheets.Outfits, oc.Torso, o.Row)
		fits("arm of "+name, sheets.Outfits, oc.Arm, o.Arm)
		if o.Sleeve == ([3]uint8{}) {
			t.Errorf("torso %q has no sleeve colour", name)
		}
		if opaque(sheets.Outfits, size, oc.Torso, o.Row) == 0 {
			t.Errorf("torso %q is an empty cell", name)
		}
	}
	for name, o := range m.Legs {
		fits("legs "+name, sheets.Outfits, oc.Legs, o.Row)
	}
	for name, o := range m.Feet {
		fits("feet "+name, sheets.Outfits, oc.Feet, o.Row)
	}
	for name, o := range m.Backs {
		fits("back "+name, sheets.Outfits, max(oc.Back, oc.Clasp), o.Row)
	}

	// Every armour item a colonist can wear.
	files, _ := filepath.Glob(dataDir + "blueprints/items/*.json")
	notColonist := map[string]bool{"grey_field_harness": true, "grey_field_cowl": true}
	checked := 0
	for _, file := range files {
		var items map[string]struct {
			Item  struct{ Slot string }
			Armor *struct{ Tags []string }
		}
		readJSON(t, file, &items)
		for name, it := range items {
			if it.Armor == nil || notColonist[name] {
				continue
			}
			found := false
			for _, tag := range it.Armor.Tags {
				switch it.Item.Slot {
				case "head":
					_, found = m.Heads[tag]
				case "back":
					_, found = m.Backs[tag]
				case "torso":
					_, found = m.Torsos[tag]
				case "legs":
					_, found = m.Legs[tag]
				case "feet":
					_, found = m.Feet[tag]
				}
				if found {
					break
				}
			}
			if !found {
				t.Errorf("%s (%s, tags %v) names no piece on the crew sheets", name, it.Item.Slot, it.Armor.Tags)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no armour items read")
	}

	// The colonist blueprint's body and default outfit.
	var entities map[string]struct {
		EquipmentAppearance *struct{ Body, DefaultOutfit string }
	}
	readJSON(t, dataDir+"blueprints/entities/colonists.json", &entities)
	ea := entities["colonist"].EquipmentAppearance
	if _, ok := m.Bodies[ea.Body]; !ok {
		t.Errorf("the colonist's body %q is not on the crew sheets", ea.Body)
	}
	if _, ok := m.Presets[ea.DefaultOutfit]; !ok {
		t.Errorf("the colonist's default outfit %q is not a crew preset", ea.DefaultOutfit)
	}

	// Every preset names real pieces and draws, with every weapon, without
	// leaving a head's face window showing.
	for name, p := range m.Presets {
		if _, ok := m.Heads[p.Head]; p.Head != "" && !ok {
			t.Errorf("preset %q: no head %q", name, p.Head)
		}
		if _, ok := m.Torsos[p.Torso]; !ok {
			t.Errorf("preset %q: no torso %q", name, p.Torso)
		}
		if _, ok := m.Legs[p.Legs]; !ok {
			t.Errorf("preset %q: no legs %q", name, p.Legs)
		}
		if _, ok := m.Feet[p.Feet]; !ok {
			t.Errorf("preset %q: no feet %q", name, p.Feet)
		}
		for weapon := range m.Weapons {
			look := p.Look(ea.Body)
			look.Weapon = weapon
			got := m.Compose(sheets, look)
			if got == nil {
				t.Fatalf("preset %q does not draw", name)
			}
			if n := count(got, m.Window); n > 0 {
				t.Errorf("preset %q with %s: %d window pixels showing", name, weapon, n)
			}
		}
	}
	if len(m.Bodies) < 2 || len(m.Presets) == 0 {
		t.Errorf("the crew sheets have %d bodies and %d presets", len(m.Bodies), len(m.Presets))
	}
}
