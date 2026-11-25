package paperdoll

import (
	"encoding/json"
	"image"
	"image/draw"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"
)

const (
	dataDir   = "../../data/"
	assetsDir = "../../"
)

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

// loadPixels reads a PNG as straight RGBA.
func loadPixels(t *testing.T, path string) *Pixels {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	b := src.Bounds()
	img := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(img, img.Bounds(), src, b.Min, draw.Src)
	return &Pixels{W: b.Dx(), H: b.Dy(), Pix: img.Pix}
}

// loadSheets reads the five layer sheets by the paths assets.json gives the
// manifest's texture names.
func loadSheets(t *testing.T, m *Manifest) SheetPixels {
	t.Helper()
	var assets map[string]string
	readJSON(t, dataDir+"assets.json", &assets)
	sheet := func(texture string) *Pixels {
		path, ok := assets[texture]
		if !ok {
			t.Fatalf("texture %q is not in assets.json", texture)
		}
		return loadPixels(t, assetsDir+path)
	}
	return SheetPixels{
		Bodies: sheet(m.Sheets.Bodies), Heads: sheet(m.Sheets.Heads), Outfits: sheet(m.Sheets.Outfits),
		Arms: sheet(m.Sheets.Arms), Items: sheet(m.Sheets.Items),
	}
}

// Every piece the manifest names must lie on its sheet.
func TestManifestFitsSheets(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	size := m.CellSize
	fits := func(what string, p *Pixels, col, row int) {
		if col < 0 || row < 0 || (col+1)*size > p.W || (row+1)*size > p.H {
			t.Errorf("%s at column %d row %d is off its %dx%d sheet", what, col, row, p.W/size, p.H/size)
		}
	}
	bc := m.BodyColumns
	for name, b := range m.Bodies {
		fits("body "+name, sheets.Bodies, max(bc.Head, bc.Torso, bc.Legs, bc.Feet), b.Row)
	}
	for name, h := range m.Heads {
		fits("head "+name, sheets.Heads, h.Col, h.Row)
		if h.Cape != nil {
			fits("cape of "+name, sheets.Heads, h.Cape.Col, h.Cape.Row)
		}
		if h.Clasp != nil {
			fits("clasp of "+name, sheets.Heads, h.Clasp.Col, h.Clasp.Row)
		}
	}
	oc := m.OutfitColumns
	for name, o := range m.Torsos {
		fits("torso "+name, sheets.Outfits, oc.Torso, o.Row)
		fits("arm of "+name, sheets.Outfits, oc.Arm, o.Arm)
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
	fits("arms", sheets.Arms, 2*len(m.Grips)-1, 0)
	for name, w := range m.Weapons {
		fits("weapon "+name, sheets.Items, w.Col, 0)
		if w.Grip < 0 || w.Grip >= len(m.Grips) {
			t.Errorf("weapon %q is held in grip %d of %d", name, w.Grip, len(m.Grips))
		}
	}
	if len(m.Grips) == 0 {
		t.Error("the manifest names no grips")
	}
}

// A colonist's armour is drawn by tag: an item needs a tag that names a
// piece for its slot. This covers every item file.
func TestEveryColonistArmourHasAPiece(t *testing.T) {
	m := loadManifest(t)
	files, err := filepath.Glob(dataDir + "blueprints/items/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no item files: %v", err)
	}

	// Worn by the grey faction, which is not drawn in layers.
	notColonist := map[string]bool{"grey_field_harness": true, "grey_field_cowl": true}

	checked, backs := 0, 0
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
				t.Errorf("%s (%s, tags %v) names no piece on the layer sheets", name, it.Item.Slot, it.Armor.Tags)
			}
			checked++
			if it.Item.Slot == "back" {
				backs++
			}
		}
	}
	if checked == 0 {
		t.Fatal("no armour items read")
	}
	if backs == 0 {
		t.Error("there is nothing to wear on the back slot")
	}
}

// The colonist blueprint must point at pieces that exist, and every weapon
// look it had a sprite column for must have a weapon piece.
func TestColonistBlueprintPiecesExist(t *testing.T) {
	m := loadManifest(t)
	var entities map[string]struct {
		EquipmentAppearance *struct {
			Layers              bool
			Body, DefaultOutfit string
			WeaponColumns       map[string]int
		}
	}
	readJSON(t, dataDir+"blueprints/entities/colonists.json", &entities)
	ea := entities["colonist"].EquipmentAppearance
	if ea == nil || !ea.Layers {
		t.Fatal("colonist is not drawn in layers")
	}
	if _, ok := m.Bodies[ea.Body]; !ok {
		t.Errorf("body %q is not on the bodies sheet", ea.Body)
	}
	if _, ok := m.Presets[ea.DefaultOutfit]; !ok {
		t.Errorf("default outfit %q is not a preset", ea.DefaultOutfit)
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

// Arms are painted in the torso's sleeve colour, so every torso needs one.
// Every body needs a skin.
func TestArmsCanBePainted(t *testing.T) {
	m := loadManifest(t)
	for name, o := range m.Torsos {
		if o.Sleeve == ([3]uint8{}) {
			t.Errorf("torso %q has no sleeve colour", name)
		}
	}
	for name, b := range m.Bodies {
		if b.Skin == ([3][3]uint8{}) {
			t.Errorf("body %q has no skin", name)
		}
	}
}

// An empty pair of arm cells would draw a weapon with nothing holding it.
func TestEveryGripHasAnArm(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	for g, grip := range m.Grips {
		if opaque(sheets.Arms, m.CellSize, 2*g, 0)+opaque(sheets.Arms, m.CellSize, 2*g+1, 0) == 0 {
			t.Errorf("there is no arm for the %s grip", grip)
		}
	}
}

func opaque(p *Pixels, size, col, row int) int {
	n := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if p.At(col*size+x, row*size+y)[3] != 0 {
				n++
			}
		}
	}
	return n
}

// A preset must name pieces that exist, and no two pieces of a kind may sit
// on the same row: that would be one drawing under two names.
func TestPresetsNamePieces(t *testing.T) {
	m := loadManifest(t)
	if len(m.Presets) == 0 {
		t.Fatal("the manifest has no presets")
	}
	for name, p := range m.Presets {
		if _, ok := m.Heads[p.Head]; p.Head != "" && !ok {
			t.Errorf("preset %q: no head %q", name, p.Head)
		}
		if _, ok := m.Torsos[p.Torso]; p.Torso != "" && !ok {
			t.Errorf("preset %q: no torso %q", name, p.Torso)
		}
		if _, ok := m.Legs[p.Legs]; p.Legs != "" && !ok {
			t.Errorf("preset %q: no legs %q", name, p.Legs)
		}
		if _, ok := m.Feet[p.Feet]; p.Feet != "" && !ok {
			t.Errorf("preset %q: no feet %q", name, p.Feet)
		}
		if _, ok := m.Backs[p.Back]; p.Back != "" && !ok {
			t.Errorf("preset %q: no back %q", name, p.Back)
		}
	}
	rows := func(kind string, pieces map[string]Piece) {
		seen := map[int]string{}
		for name, p := range pieces {
			if other, ok := seen[p.Row]; ok {
				t.Errorf("%s %q and %q share row %d", kind, name, other, p.Row)
			}
			seen[p.Row] = name
		}
	}
	rows("legs", m.Legs)
	rows("feet", m.Feet)
	rows("back", m.Backs)
	seen := map[int]string{}
	for name, p := range m.Torsos {
		if other, ok := seen[p.Row]; ok {
			t.Errorf("torso %q and %q share row %d", name, other, p.Row)
		}
		seen[p.Row] = name
	}
}
