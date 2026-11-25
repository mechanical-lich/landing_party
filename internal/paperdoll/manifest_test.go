package paperdoll

import (
	"encoding/json"
	"image"
	"image/draw"
	_ "image/png"
	"os"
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
	for name, o := range m.Outfits {
		fits("outfit "+name, sheets.Outfits, max(oc.Torso, oc.Legs, oc.Feet, oc.Back, oc.Arm, oc.Clasp), o.Row)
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

// A colonist's armour is drawn by tag: a head item needs a tag that names a
// head, and the rest a tag that names an outfit.
func TestEveryColonistArmourHasAPiece(t *testing.T) {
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
			if it.Item.Slot == "head" {
				_, found = m.Heads[tag]
			} else {
				_, found = m.Outfits[tag]
			}
			if found {
				break
			}
		}
		if !found {
			t.Errorf("%s (%s, tags %v) names no piece on the layer sheets", name, it.Item.Slot, it.Armor.Tags)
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
	if _, ok := m.Outfits[ea.DefaultOutfit]; !ok {
		t.Errorf("default outfit %q is not on the outfits sheet", ea.DefaultOutfit)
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

// Arms are painted in the outfit's sleeve colour, so every outfit needs
// one. Every body needs a skin.
func TestArmsCanBePainted(t *testing.T) {
	m := loadManifest(t)
	for name, o := range m.Outfits {
		if o.Sleeve == ([3]uint8{}) {
			t.Errorf("outfit %q has no sleeve colour", name)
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
