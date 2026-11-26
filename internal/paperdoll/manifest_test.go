package paperdoll

import (
	"encoding/json"
	"image"
	"image/draw"
	_ "image/png"
	"os"
	"sort"
	"strings"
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

// loadSheets reads a build's sheets by the paths assets.json gives the
// manifest's texture names.
func loadSheets(t *testing.T, m *Manifest, build string) SheetPixels {
	t.Helper()
	var assets map[string]string
	readJSON(t, dataDir+"assets.json", &assets)
	names, ok := m.Builds[build]
	if !ok {
		t.Fatalf("no build %q", build)
	}
	sheet := func(texture string) *Pixels {
		if texture == "" {
			return nil
		}
		path, ok := assets[texture]
		if !ok {
			t.Fatalf("texture %q is not in assets.json", texture)
		}
		return loadPixels(t, assetsDir+path)
	}
	return SheetPixels{
		Body: sheet(names.Body), Hair: sheet(names.Hair), Hats: sheet(names.Hats),
		Shirts: sheet(names.Shirts), Pants: sheet(names.Pants), Shoes: sheet(names.Shoes),
		ArmourHead: sheet(names.ArmourHead), ArmourTorso: sheet(names.ArmourTorso),
		ArmourLegs: sheet(names.ArmourLegs), ArmourFeet: sheet(names.ArmourFeet),
		Back: sheet(names.Back), BackFront: sheet(names.BackFront), Weapons: sheet(names.Weapons),
	}
}

// builds lists the manifest's builds in order.
func builds(m *Manifest) []string {
	var out []string
	for b := range m.Builds {
		out = append(out, b)
	}
	sort.Strings(out)
	return out
}

// opaque counts the drawn pixels in column col of a one-row sheet.
func opaque(m *Manifest, p *Pixels, col int) int {
	n := 0
	for y := 0; y < m.CellH; y++ {
		for x := 0; x < m.CellW; x++ {
			if p.At(col*m.CellW+x, y)[3] > 0 {
				n++
			}
		}
	}
	return n
}

// Every build has every sheet, one row of cells tall, and every piece the
// manifest names is drawn on it, in every build. An armour set may leave a
// slot empty (a harness with no greaves), but not its head and torso.
func TestManifestFitsSheets(t *testing.T) {
	m := loadManifest(t)
	if m.CellW <= 0 || m.CellH < m.CellW {
		t.Fatalf("cell is %dx%d: want a cell at least as tall as it is wide", m.CellW, m.CellH)
	}
	if len(m.Builds) == 0 {
		t.Fatal("no builds")
	}
	hats := map[string]int{}
	for name, h := range m.Hats {
		hats[name] = h.Col
	}
	for _, b := range builds(m) {
		s := loadSheets(t, m, b)
		check := func(sheetName string, sheet *Pixels, table map[string]int, mayBeEmpty bool) {
			if sheet == nil {
				t.Errorf("%s: no %s sheet", b, sheetName)
				return
			}
			if sheet.H != m.CellH {
				t.Errorf("%s %s sheet is %d tall, want one row of %d", b, sheetName, sheet.H, m.CellH)
			}
			for name, col := range table {
				switch {
				case (col+1)*m.CellW > sheet.W:
					t.Errorf("%s %s %q is column %d, past the sheet's edge", b, sheetName, name, col)
				case !mayBeEmpty && opaque(m, sheet, col) == 0:
					t.Errorf("%s %s %q is column %d, which is empty", b, sheetName, name, col)
				}
			}
		}
		check("body", s.Body, m.Bodies, false)
		check("hair", s.Hair, m.Hair, false)
		check("hat", s.Hats, hats, false)
		check("shirt", s.Shirts, m.Shirts, false)
		check("pants", s.Pants, m.Pants, false)
		check("shoes", s.Shoes, m.Shoes, false)
		check("head armour", s.ArmourHead, m.Armour, false)
		check("torso armour", s.ArmourTorso, m.Armour, false)
		check("leg armour", s.ArmourLegs, m.Armour, true)
		check("foot armour", s.ArmourFeet, m.Armour, true)
		check("weapon", s.Weapons, m.Weapons, false)
		check("back", s.Back, m.Backs, false)
		check("back front", s.BackFront, m.Backs, false)
	}
}

// No two pieces of a kind may share a column: that would be one drawing
// under two names.
func TestPiecesHaveTheirOwnColumns(t *testing.T) {
	m := loadManifest(t)
	hats := map[string]int{}
	for name, h := range m.Hats {
		hats[name] = h.Col
	}
	for kind, table := range map[string]map[string]int{"body": m.Bodies, "hair": m.Hair, "hat": hats,
		"shirt": m.Shirts, "pants": m.Pants, "shoes": m.Shoes, "armour": m.Armour, "back": m.Backs, "weapon": m.Weapons} {
		seen := map[int]string{}
		for name, col := range table {
			if other, ok := seen[col]; ok {
				t.Errorf("%s %q and %q are both column %d", kind, name, other, col)
			}
			seen[col] = name
		}
	}
}

// An outfit must name clothes that exist.
func TestOutfitsNamePieces(t *testing.T) {
	m := loadManifest(t)
	for name, o := range m.Outfits {
		if _, ok := m.Hats[o.Hat]; o.Hat != "" && !ok {
			t.Errorf("outfit %q: no hat %q", name, o.Hat)
		}
		for kind, pair := range map[string]struct {
			piece string
			table map[string]int
		}{"shirt": {o.Shirt, m.Shirts}, "pants": {o.Pants, m.Pants}, "shoes": {o.Shoes, m.Shoes}} {
			if _, ok := pair.table[pair.piece]; pair.piece != "" && !ok {
				t.Errorf("outfit %q: no %s %q", name, kind, pair.piece)
			}
		}
	}
}

// A colonist's armour is drawn by tag: every armour item for the head,
// torso, legs or feet needs a tag that names a set with a piece for its
// slot, in every build.
func TestEveryArmourItemHasAPiece(t *testing.T) {
	m := loadManifest(t)
	var items map[string]struct {
		Item  struct{ Slot string }
		Armor *struct{ Tags []string }
	}
	readJSON(t, dataDir+"blueprints/items/armor.json", &items)
	sheets := map[string]SheetPixels{}
	for _, b := range builds(m) {
		sheets[b] = loadSheets(t, m, b)
	}
	checked := 0
	for name, it := range items {
		if it.Armor == nil {
			continue
		}
		col, found := -1, false
		for _, tag := range it.Armor.Tags {
			if col, found = m.Armour[tag]; found {
				break
			}
		}
		if !found {
			t.Errorf("%s (%s, tags %v) names no armour set", name, it.Item.Slot, it.Armor.Tags)
			continue
		}
		for b, s := range sheets {
			sheet := map[string]*Pixels{"head": s.ArmourHead, "torso": s.ArmourTorso, "legs": s.ArmourLegs, "feet": s.ArmourFeet}[it.Item.Slot]
			if sheet == nil {
				t.Errorf("%s is worn on %q, which has no armour sheet", name, it.Item.Slot)
				continue
			}
			if opaque(m, sheet, col) == 0 {
				t.Errorf("%s: the %s build has no %s piece in column %d", name, b, it.Item.Slot, col)
			}
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no armour items read")
	}
}

// Every weapon a person can hold shows in the hand, by its blueprint name or
// its Display. The ones listed are creature parts and beams, drawn without a
// held sprite.
func TestEveryWeaponHasALook(t *testing.T) {
	m := loadManifest(t)
	var weapons map[string]struct {
		Weapon *struct{ Display string }
	}
	readJSON(t, dataDir+"blueprints/items/weapons.json", &weapons)
	notHeld := map[string]bool{"tentacles": true, "spit_gland": true, "lob_gland": true, "sentinel_emitter": true,
		"grey_lance": true, "grey_emitter_beam": true}
	for name, w := range weapons {
		if w.Weapon == nil || notHeld[name] {
			continue
		}
		_, byName := m.Weapons[name]
		_, byDisplay := m.Weapons[w.Weapon.Display]
		if !byName && !byDisplay {
			t.Errorf("%s (Display %q) has no weapon piece", name, w.Weapon.Display)
		}
	}
}

// The colonist blueprint must ask for a build, body, hair and outfit that
// exist, or for one to be rolled.
func TestColonistBlueprintPiecesExist(t *testing.T) {
	m := loadManifest(t)
	var entities map[string]struct {
		EquipmentAppearance *struct {
			Layers                    bool
			Build, Body, Hair, Outfit string
		}
	}
	readJSON(t, dataDir+"blueprints/entities/colonists.json", &entities)
	ea := entities["colonist"].EquipmentAppearance
	if ea == nil || !ea.Layers {
		t.Fatal("colonist is not drawn in layers")
	}
	known := func(field, value string, has bool) {
		if value != "*" && !has {
			t.Errorf("colonist %s %q is not in the manifest", strings.ToLower(field), value)
		}
	}
	_, b := m.Builds[ea.Build]
	known("Build", ea.Build, b)
	_, b = m.Bodies[ea.Body]
	known("Body", ea.Body, b)
	_, b = m.Hair[ea.Hair]
	known("Hair", ea.Hair, b || ea.Hair == "")
	_, b = m.Outfits[ea.Outfit]
	known("Outfit", ea.Outfit, b || ea.Outfit == "")
}

// Every cape and pack has a back piece, by one of its tags.
func TestEveryBackItemHasAPiece(t *testing.T) {
	m := loadManifest(t)
	var items map[string]struct {
		Item  struct{ Slot string }
		Armor *struct{ Tags []string }
	}
	readJSON(t, dataDir+"blueprints/items/capes.json", &items)
	checked := 0
	for name, it := range items {
		if it.Item.Slot != "back" || it.Armor == nil {
			continue
		}
		found := false
		for _, tag := range it.Armor.Tags {
			if _, found = m.Backs[tag]; found {
				break
			}
		}
		if !found {
			t.Errorf("%s (tags %v) names no back piece", name, it.Armor.Tags)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no back items read")
	}
}
