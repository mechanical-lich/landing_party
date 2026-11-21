package paperdoll

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"testing"
)

const dataDir = "../../data/"

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func loadManifest(t *testing.T) *Manifest {
	t.Helper()
	m, err := Load(dataDir + "colonist_layers.json")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Every piece the manifest names must lie on the sheet.
func TestManifestFitsSheet(t *testing.T) {
	m := loadManifest(t)
	f, err := os.Open("../../assets/entities/colonist_layers.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	cols, rows := cfg.Width/m.CellSize, cfg.Height/m.CellSize

	lastCol := m.Columns.FirstWeapon + len(m.Weapons)*m.Columns.PerWeapon - 1
	for name, s := range m.Sets {
		if s.Row >= rows {
			t.Errorf("set %q is on row %d of %d", name, s.Row, rows)
		}
		if s.Sleeves && lastCol >= cols {
			t.Errorf("set %q has sleeves out to column %d of %d", name, lastCol, cols)
		}
	}
	for name, b := range m.Bodies {
		if b.Row >= rows || b.Col+3 >= cols {
			t.Errorf("body %q at column %d row %d is off the %dx%d sheet", name, b.Col, b.Row, cols, rows)
		}
	}
	for name, col := range m.Weapons {
		if col >= cols || m.WeaponRow >= rows {
			t.Errorf("weapon %q at column %d is off the sheet", name, col)
		}
	}
}

// A colonist's armour is drawn by tag, so every armour item a colonist can
// wear needs a tag that names a set, and one with a body for the slots below
// the head.
func TestEveryColonistArmourHasASet(t *testing.T) {
	m := loadManifest(t)
	var items map[string]struct {
		Item  struct{ Slot string }
		Armor *struct{ Tags []string }
	}
	readJSON(t, dataDir+"blueprints/items/armor.json", &items)

	// Worn by the grey faction, which is not drawn in layers.
	notColonist := map[string]bool{"grey_field_harness": true, "grey_field_cowl": true}

	checked := 0
	for name, it := range items {
		if it.Armor == nil || notColonist[name] {
			continue
		}
		found := false
		for _, tag := range it.Armor.Tags {
			if _, ok := m.Sets[tag]; ok && (it.Item.Slot == "head" || m.Wearable(tag)) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s (%s, tags %v) names no set on the layer sheet", name, it.Item.Slot, it.Armor.Tags)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no armour items read")
	}
}

// The colonist blueprint must point at pieces that exist, and every weapon
// look it had a sprite column for must have a weapon piece.
func TestColonistBlueprintPiecesExist(t *testing.T) {
	m := loadManifest(t)
	var entities map[string]struct {
		EquipmentAppearance *struct {
			Layers, Body, DefaultOutfit string
			WeaponColumns               map[string]int
		}
	}
	readJSON(t, dataDir+"blueprints/entities/colonists.json", &entities)
	ea := entities["colonist"].EquipmentAppearance
	if ea == nil || ea.Layers == "" {
		t.Fatal("colonist is not drawn in layers")
	}
	var assets map[string]string
	readJSON(t, dataDir+"assets.json", &assets)
	if assets[ea.Layers] == "" {
		t.Errorf("layer sheet %q is not in assets.json", ea.Layers)
	}
	if _, ok := m.Bodies[ea.Body]; !ok {
		t.Errorf("body %q is not on the layer sheet", ea.Body)
	}
	if !m.Wearable(ea.DefaultOutfit) {
		t.Errorf("default outfit %q is not a wearable set", ea.DefaultOutfit)
	}
	for look := range ea.WeaponColumns {
		if _, ok := m.Weapons[look]; !ok {
			t.Errorf("weapon look %q has a sprite column but no weapon piece", look)
		}
	}
}

// Every weapon a colonist can craft should show in the hand. The two listed
// have no sprite on the source sheet, so they are known to draw as empty
// hands.
func TestCraftableWeaponsHaveALook(t *testing.T) {
	m := loadManifest(t)
	var weapons map[string]struct {
		Weapon *struct{ Display string }
	}
	readJSON(t, dataDir+"blueprints/items/weapons.json", &weapons)
	var recipes map[string]struct{ Output string }
	readJSON(t, dataDir+"crafting_recipes.json", &recipes)

	noSprite := map[string]bool{"stun_baton": true, "plasma_cutter": true}
	for _, r := range recipes {
		w, ok := weapons[r.Output]
		if !ok || w.Weapon == nil {
			continue
		}
		look := w.Weapon.Display
		if look == "" {
			look = r.Output
		}
		if _, ok := m.Weapons[look]; !ok && !noSprite[r.Output] {
			t.Errorf("%s shows as %q, which has no weapon piece", r.Output, look)
		}
	}
}
