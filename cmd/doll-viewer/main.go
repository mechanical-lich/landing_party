// doll-viewer is a stand-alone tool for trying out the layered character
// pieces: pick a build, a body, hair, clothes, an armour set and a weapon, or
// an outfit that picks the clothes, and see the character exactly as the game
// draws it (it uses the game's own renderer, internal/paperdoll).
//
// Run from the project root (so data/ and assets/ are found):
//
//	go run ./cmd/doll-viewer
//
// Controls
//
//	Click            pick a piece; an outfit picks its hat, shirt, pants and shoes
//	Mouse wheel      scroll the list under the pointer
//	R                random person, clothes and weapon
//	D                back to the colonist default
//	Space            pause the walk animation
//	F5               reload the sheets and manifest from disk
//
// It also reloads by itself whenever a sheet or the manifest changes on disk,
// so edits saved from Aseprite show up without touching the viewer.
//
// The Head, Torso, Legs and Feet lists hold the clothes for that slot and,
// below them, the armour sets with a piece for it, as the game's slots do:
// armour is worn over the clothes, so picking armour covers them and picking
// clothes takes the armour off. Pieces of different sets mix freely.
//
// -look takes any of: outfit, build, body, hair, hat, shirt, pants, shoes
// (clothes), head, torso, legs, feet (armour, one set's piece each), armour (a
// whole set), back and weapon. To write one frame to a file and exit, without
// touching the window:
//
//	go run ./cmd/doll-viewer -shot out.png -look build=slim,body=dark,armour=marine,weapon=rifle
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math/rand"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/mlge/resource"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

const (
	screenW = 1500
	screenH = 800

	// What a colonist wears when nothing is equipped
	// (data/blueprints/entities/colonists.json); its build, body and hair
	// are rolled, so the viewer starts on the first of each.
	defaultOutfit = "uniform"

	previewW  = 420
	listTop   = 96
	listPad   = 8
	rowH      = 16
	walkTicks = 30
)

var (
	colBackground = color.RGBA{0x1b, 0x1d, 0x26, 0xff}
	colPanel      = color.RGBA{0x26, 0x29, 0x36, 0xff}
	colTile       = color.RGBA{0x3a, 0x4a, 0x3c, 0xff}
	colAbove      = color.RGBA{0x2c, 0x33, 0x2e, 0xff}
	colTitle      = color.RGBA{0xa0, 0xc8, 0xff, 0xff}
	colText       = color.RGBA{0xdc, 0xe2, 0xf0, 0xff}
	colDim        = color.RGBA{0x8a, 0x92, 0xa8, 0xff}
	colSelected   = color.RGBA{0x3d, 0x5a, 0x8c, 0xff}
	colHover      = color.RGBA{0x32, 0x37, 0x48, 0xff}
	colWarn       = color.RGBA{0xff, 0xc8, 0x60, 0xff}
	colArmour     = color.RGBA{0xb8, 0xd8, 0xb0, 0xff}
)

// slot is one of the lists: an outfit, which picks clothes, and the things a
// look is made of. The four body slots hold clothes and armour both.
type slot int

const (
	slotOutfit slot = iota
	slotBuild
	slotBody
	slotHair
	slotHat
	slotShirt
	slotPants
	slotShoes
	slotBack
	slotWeapon
	slotCount
)

var slotTitles = [slotCount]string{"Outfit", "Build", "Body", "Hair", "Head", "Torso", "Legs", "Feet", "Back", "Weapon"}

// slotKeys are what -look calls each list; a body slot's key picks its
// clothes.
var slotKeys = [slotCount]string{"outfit", "build", "body", "hair", "hat", "shirt", "pants", "shoes", "back", "weapon"}

// What the empty choice is called in each list.
var slotNone = [slotCount]string{"", "", "", "(bald)", "(no hat)", "(no shirt)", "(no pants)", "(barefoot)", "(nothing)", "(empty hands)"}

// The armour pieces, one per slot, which the armour list sets together.
const (
	pieceHead = iota
	pieceTorso
	pieceLegs
	pieceFeet
	pieceCount
)

var pieceNames = [pieceCount]string{"head", "torso", "legs", "feet"}

// pieceOf is the armour piece a body slot's list holds, and -1 for the
// other lists.
func pieceOf(s slot) int {
	switch s {
	case slotHat:
		return pieceHead
	case slotShirt:
		return pieceTorso
	case slotPants:
		return pieceLegs
	case slotShoes:
		return pieceFeet
	}
	return -1
}

// entry is one row of a list. name is what goes in the look; "" is nothing.
// An armour row names a set; a heading row is a label, not a choice.
type entry struct {
	name    string
	armour  bool
	heading bool
}

type viewer struct {
	m      *paperdoll.Manifest
	all    [slotCount][]entry // every choice, in sheet order
	pick   [slotCount]string
	armour [pieceCount]string // the armour worn, piece by piece
	scroll [slotCount]int
	ticks  int
	paused bool

	shot      string // file to write one frame to; "" runs the window
	shotAfter int    // ticks to wait before writing it
	shotDue   int

	loaded map[string]time.Time // when each watched file was last changed, as loaded
	status string               // what the last reload did
	failed bool                 // the last reload did not go through
}

func newViewer(m *paperdoll.Manifest) *viewer {
	v := &viewer{}
	v.setManifest(m)
	v.reset()
	v.loaded = modTimes(watched(m))
	v.status = "Loaded " + time.Now().Format("15:04:05")
	return v
}

// byColumn lists a table's names in sheet order.
func byColumn(table map[string]int) []string {
	names := make([]string, 0, len(table))
	for name := range table {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := table[names[i]], table[names[j]]
		return a < b || (a == b && names[i] < names[j])
	})
	return names
}

// setManifest builds the lists of choices from a manifest.
func (v *viewer) setManifest(m *paperdoll.Manifest) {
	v.m = m
	v.all = [slotCount][]entry{}
	list := func(s slot, names []string, none bool) {
		if none {
			v.all[s] = append(v.all[s], entry{})
		}
		for _, n := range names {
			v.all[s] = append(v.all[s], entry{name: n})
		}
	}
	sorted := func(names []string) []string { sort.Strings(names); return names }

	outfits := make([]string, 0, len(m.Outfits))
	for name := range m.Outfits {
		outfits = append(outfits, name)
	}
	list(slotOutfit, sorted(outfits), false)
	builds := make([]string, 0, len(m.Builds))
	for name := range m.Builds {
		builds = append(builds, name)
	}
	list(slotBuild, sorted(builds), false)
	list(slotBody, byColumn(m.Bodies), false)
	list(slotHair, byColumn(m.Hair), true)
	hats := map[string]int{}
	for name, h := range m.Hats {
		hats[name] = h.Col
	}
	list(slotHat, byColumn(hats), true)
	list(slotShirt, byColumn(m.Shirts), true)
	list(slotPants, byColumn(m.Pants), true)
	list(slotShoes, byColumn(m.Shoes), true)
	list(slotBack, byColumn(m.Backs), true)
	list(slotWeapon, byColumn(m.Weapons), true)

	// Below the clothes, the armour sets with a piece for that slot.
	drawn := armourDrawn(m)
	for _, s := range []slot{slotHat, slotShirt, slotPants, slotShoes} {
		piece := pieceOf(s)
		v.all[s] = append(v.all[s], entry{name: "armour", heading: true})
		for _, set := range byColumn(m.Armour) {
			if drawn[piece][set] {
				v.all[s] = append(v.all[s], entry{name: set, armour: true})
			}
		}
	}
}

// armourDrawn says, for each armour piece, which sets have it drawn: a set
// may leave a slot empty (a harness with no greaves). It reads one build's
// sheets from disk; if they cannot be read, every set counts as drawn.
func armourDrawn(m *paperdoll.Manifest) [pieceCount]map[string]bool {
	var out [pieceCount]map[string]bool
	for i := range out {
		out[i] = map[string]bool{}
		for set := range m.Armour {
			out[i][set] = true
		}
	}
	files, err := sheetFiles(m)
	if err != nil {
		return out
	}
	var sheets paperdoll.Sheets
	for _, b := range m.Builds {
		sheets = b
		break
	}
	for i, texture := range []string{sheets.ArmourHead, sheets.ArmourTorso, sheets.ArmourLegs, sheets.ArmourFeet} {
		f, err := os.Open(files[texture])
		if err != nil {
			continue
		}
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			continue
		}
		for set, col := range m.Armour {
			out[i][set] = drawnCell(img, col*m.CellW, m.CellW, m.CellH)
		}
	}
	return out
}

// drawnCell reports whether a cell of img has any pixel drawn.
func drawnCell(img image.Image, x0, w, h int) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Min.Y+h && y < b.Max.Y; y++ {
		for x := b.Min.X + x0; x < b.Min.X+x0+w && x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				return true
			}
		}
	}
	return false
}

// Reloading -------------------------------------------------------------------

const assetsPath = "data/assets.json"

// How often, in ticks, the files are checked for changes.
const watchTicks = 30

// sheetFiles maps each layer sheet's texture name to its file.
func sheetFiles(m *paperdoll.Manifest) (map[string]string, error) {
	data, err := os.ReadFile(assetsPath)
	if err != nil {
		return nil, err
	}
	var assets map[string]any
	if err := json.Unmarshal(data, &assets); err != nil {
		return nil, fmt.Errorf("%s: %w", assetsPath, err)
	}
	files := map[string]string{}
	for _, texture := range textures(m) {
		path, ok := assets[texture].(string)
		if !ok {
			return nil, fmt.Errorf("texture %q is not in %s", texture, assetsPath)
		}
		files[texture] = path
	}
	return files, nil
}

// textures lists every sheet texture the manifest names, in every build.
func textures(m *paperdoll.Manifest) []string {
	var out []string
	for _, b := range m.Builds {
		for _, t := range []string{b.Body, b.Hair, b.Hats, b.Shirts, b.Pants, b.Shoes,
			b.ArmourHead, b.ArmourTorso, b.ArmourLegs, b.ArmourFeet, b.Back, b.BackFront, b.Weapons} {
			if t != "" {
				out = append(out, t)
			}
		}
	}
	sort.Strings(out)
	return out
}

// watched lists the files a reload reads: the manifest, the asset list and
// the sheets.
func watched(m *paperdoll.Manifest) []string {
	paths := []string{paperdoll.ManifestPath, assetsPath}
	if files, err := sheetFiles(m); err == nil {
		for _, path := range files {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}

func modTimes(paths []string) map[string]time.Time {
	out := map[string]time.Time{}
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil {
			out[path] = info.ModTime()
		}
	}
	return out
}

// changedOnDisk reports whether any watched file differs from when it was
// loaded.
func (v *viewer) changedOnDisk() bool {
	now := modTimes(watched(v.m))
	if len(now) != len(v.loaded) {
		return true
	}
	for path, t := range now {
		if !t.Equal(v.loaded[path]) {
			return true
		}
	}
	return false
}

// reload reads the manifest and the sheets again. Nothing is replaced unless
// all of it reads: a file caught half-written keeps the previous version on
// screen, and the next check tries again.
func (v *viewer) reload() {
	fail := func(err error) {
		// The reason goes to the terminal; the window only has room to say
		// that it happened.
		log.Printf("reload failed: %v", err)
		v.status, v.failed = "Reload failed at "+time.Now().Format("15:04:05")+": kept the previous version", true
	}
	m, err := paperdoll.Load(paperdoll.ManifestPath)
	if err != nil {
		fail(err)
		return
	}
	files, err := sheetFiles(m)
	if err != nil {
		fail(err)
		return
	}
	// Note the times before reading, so a save that lands mid-read is seen
	// as a change next time.
	times := modTimes(watched(m))
	images := map[string]image.Image{}
	for texture, path := range files {
		f, err := os.Open(path)
		if err != nil {
			fail(err)
			return
		}
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			fail(fmt.Errorf("%s: %w", path, err))
			return
		}
		images[texture] = img
	}

	for texture, img := range images {
		if old := resource.Textures[texture]; old != nil {
			old.Deallocate()
		}
		resource.Textures[texture] = ebiten.NewImageFromImage(img)
	}
	paperdoll.Use(m)
	paperdoll.Reset()

	// Keep what was picked where it still exists.
	v.setManifest(m)
	for s := range v.pick {
		if !v.has(slot(s), v.pick[s], false) {
			v.pick[s] = v.first(slot(s))
		}
		v.scroll[s] = max(0, min(v.scroll[s], len(v.all[s])-rowsVisible()))
	}
	for i, a := range v.armour {
		if _, ok := m.Armour[a]; !ok {
			v.armour[i] = ""
		}
	}
	v.loaded = times
	v.status, v.failed = "Reloaded "+time.Now().Format("15:04:05"), false
}

// The reload button, beside the title.
var reloadButton = image.Rect(120, 6, 220, 26)

// has reports whether name is a choice in slot s; armour says whether it is
// asked for as an armour set.
func (v *viewer) has(s slot, name string, armour bool) bool {
	for _, e := range v.all[s] {
		if e.name == name && e.armour == armour && !e.heading {
			return true
		}
	}
	return false
}

// first is what a list falls back to: nothing where nothing is a choice, and
// the first entry where it is not (a build, a body, an outfit).
func (v *viewer) first(s slot) string {
	if len(v.all[s]) == 0 {
		return ""
	}
	return v.all[s][0].name
}

func (v *viewer) reset() {
	for s := range v.pick {
		v.pick[s] = v.first(slot(s))
	}
	v.armour = [pieceCount]string{}
	if len(v.all[slotHair]) > 1 {
		v.pick[slotHair] = v.all[slotHair][1].name
	}
	v.wear(defaultOutfit)
}

// wear picks an outfit's hat, shirt, pants and shoes.
func (v *viewer) wear(outfit string) {
	o, ok := v.m.Outfits[outfit]
	if !ok {
		return
	}
	v.pick[slotOutfit] = outfit
	v.pick[slotHat], v.pick[slotShirt], v.pick[slotPants], v.pick[slotShoes] = o.Hat, o.Shirt, o.Pants, o.Shoes
}

// putOn wears a whole armour set's pieces, where it has them; "" takes all
// armour off.
func (v *viewer) putOn(set string) {
	for _, s := range []slot{slotHat, slotShirt, slotPants, slotShoes} {
		piece := pieceOf(s)
		v.armour[piece] = ""
		if set != "" && v.has(s, set, true) {
			v.armour[piece] = set
		}
	}
}

func (v *viewer) look() paperdoll.Look {
	return paperdoll.Look{
		Build: v.pick[slotBuild], Body: v.pick[slotBody], Hair: v.pick[slotHair],
		Hat: v.pick[slotHat], Shirt: v.pick[slotShirt], Pants: v.pick[slotPants], Shoes: v.pick[slotShoes],
		Head: v.armour[pieceHead], Torso: v.armour[pieceTorso], Legs: v.armour[pieceLegs], Feet: v.armour[pieceFeet],
		Back: v.pick[slotBack], Weapon: v.pick[slotWeapon],
	}
}

// applyLook reads "build=slim,armour=marine,head=enviro" into the picks, in
// order.
func (v *viewer) applyLook(spec string) error {
	if spec == "" {
		return nil
	}
	for _, part := range strings.Split(spec, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			return fmt.Errorf("look %q: want slot=name", part)
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		if key == "armour" {
			if _, ok := v.m.Armour[value]; !ok && value != "" {
				return fmt.Errorf("look %q: no armour set called %q", part, value)
			}
			v.putOn(value)
			continue
		}
		found := false
		for i, n := range pieceNames {
			for s := slot(0); s < slotCount; s++ {
				if n == key && pieceOf(s) == i {
					found = true
					if value != "" && !v.has(s, value, true) {
						return fmt.Errorf("look %q: no armour set with a %s piece called %q", part, key, value)
					}
					v.armour[i] = value
				}
			}
		}
		for s, k := range slotKeys {
			if k != key {
				continue
			}
			found = true
			if !v.has(slot(s), value, false) {
				return fmt.Errorf("look %q: no %s called %q", part, key, value)
			}
			v.choose(slot(s), entry{name: value})
		}
		if !found {
			return fmt.Errorf("look %q: unknown slot %q", part, key)
		}
	}
	return nil
}

// choose picks a row of slot s, as a click does. Armour goes on over the
// clothes; clothes take the slot's armour off, as does an outfit.
func (v *viewer) choose(s slot, e entry) {
	piece := pieceOf(s)
	switch {
	case e.heading:
	case e.armour:
		v.armour[piece] = e.name
	case s == slotOutfit:
		v.wear(e.name)
		v.armour = [pieceCount]string{}
	default:
		v.pick[s] = e.name
		if piece >= 0 {
			v.armour[piece] = ""
			v.pick[slotOutfit] = "" // the clothes no longer match the outfit
		}
	}
}

// selected reports whether row e of slot s is what is worn.
func (v *viewer) selected(s slot, e entry) bool {
	piece := pieceOf(s)
	switch {
	case e.heading:
		return false
	case e.armour:
		return v.armour[piece] == e.name
	case piece >= 0 && v.armour[piece] != "":
		return false // armour covers the clothes
	}
	return e.name == v.pick[s]
}

// randomise picks a random person and outfit, and for each body slot armour
// from a random set half the time.
func (v *viewer) randomise() {
	pick := func(s slot, keep func(entry) bool) {
		var rows []entry
		for _, e := range v.all[s] {
			if keep(e) {
				rows = append(rows, e)
			}
		}
		if len(rows) > 0 {
			v.choose(s, rows[rand.Intn(len(rows))])
		}
	}
	clothes := func(e entry) bool { return !e.armour && !e.heading }
	for _, s := range []slot{slotBuild, slotBody, slotHair, slotOutfit, slotBack, slotWeapon} {
		pick(s, clothes)
	}
	for _, s := range []slot{slotHat, slotShirt, slotPants, slotShoes} {
		if rand.Intn(2) == 0 {
			pick(s, func(e entry) bool { return e.armour })
		}
	}
}

// Layout of the lists, right of the preview.

func listRect(s slot) image.Rectangle {
	w := (screenW - previewW - listPad) / int(slotCount)
	x := previewW + int(s)*w
	return image.Rect(x, listTop, x+w-listPad, screenH-listPad)
}

// rowsVisible leaves room for the title above and the scroll hint below.
func rowsVisible() int { return (screenH - listPad - listTop - 22 - 16) / rowH }

// rowAt returns which shown row of a list is under the pointer.
func (v *viewer) rowAt(s slot, mx, my int) (int, bool) {
	r := listRect(s)
	if !image.Pt(mx, my).In(r) || my < r.Min.Y+22 {
		return 0, false
	}
	i := (my-r.Min.Y-22)/rowH + v.scroll[s]
	return i, i < len(v.all[s])
}

func (v *viewer) Layout(_, _ int) (int, int) { return screenW, screenH }

func (v *viewer) Update() error {
	v.ticks++
	if v.shot != "" {
		// Taking a shot ignores the mouse and keys, but still follows the
		// files, so a shot taken late shows what is on disk by then.
		if v.ticks%watchTicks == 0 && v.changedOnDisk() {
			v.reload()
		}
		if v.shotDue > 0 && v.ticks > v.shotDue {
			return ebiten.Termination
		}
		return nil
	}

	mx, my := ebiten.CursorPosition()
	if _, wheel := ebiten.Wheel(); wheel != 0 {
		for s := slot(0); s < slotCount; s++ {
			if !image.Pt(mx, my).In(listRect(s)) {
				continue
			}
			v.scroll[s] -= int(wheel * 3)
			v.scroll[s] = max(0, min(v.scroll[s], len(v.all[s])-rowsVisible()))
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		for s := slot(0); s < slotCount; s++ {
			i, ok := v.rowAt(s, mx, my)
			if !ok {
				continue
			}
			v.choose(s, v.all[s][i])
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		v.randomise()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyD) {
		v.reset()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		v.paused = !v.paused
	}
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && image.Pt(mx, my).In(reloadButton)
	if clicked || inpututil.IsKeyJustPressed(ebiten.KeyF5) || (v.ticks%watchTicks == 0 && v.changedOnDisk()) {
		v.reload()
	}
	return nil
}

// notes says what the picked pieces hide, so a missing piece is not a
// surprise.
func (v *viewer) notes() []string {
	var out []string
	l := v.look()
	if l.Head != "" && (l.Hair != "" || l.Hat != "") {
		out = append(out, "The helmet hides the hair and hat.")
	} else if h, ok := v.m.Hats[l.Hat]; ok && h.HidesHair && l.Hair != "" {
		out = append(out, "This hat covers the head: the hair does not show.")
	}
	return out
}

func (v *viewer) Draw(screen *ebiten.Image) {
	screen.Fill(colBackground)
	look := v.look()
	first, second := paperdoll.Image(look, false), paperdoll.Image(look, true)

	mlge_text.Draw(screen, "Doll viewer", 16, 12, 10, colTitle)
	// The reload button and what the last load did.
	mx, my := ebiten.CursorPosition()
	button := colPanel
	if image.Pt(mx, my).In(reloadButton) {
		button = colSelected
	}
	vector.DrawFilledRect(screen, float32(reloadButton.Min.X), float32(reloadButton.Min.Y),
		float32(reloadButton.Dx()), float32(reloadButton.Dy()), button, false)
	mlge_text.Draw(screen, "Reload  [F5]", 11, reloadButton.Min.X+10, reloadButton.Min.Y+5, colText)
	status := colDim
	if v.failed {
		status = colWarn
	}
	line := v.status + "  (reloads when the sheets change)"
	if v.failed {
		line = v.status + "  (see the terminal)"
	}
	mlge_text.Draw(screen, line, 10, 12, 34, status)
	mlge_text.Draw(screen, "[R] random  [D] default  [Space] pause", 11, previewW, 14, colDim)
	mlge_text.Draw(screen, fmt.Sprintf("build=%s  body=%s  hair=%s  hat=%s  shirt=%s  pants=%s  shoes=%s",
		look.Build, look.Body, orDash(look.Hair), orDash(look.Hat), orDash(look.Shirt), orDash(look.Pants), orDash(look.Shoes)), 11, previewW, 36, colText)
	mlge_text.Draw(screen, fmt.Sprintf("armour: head=%s  torso=%s  legs=%s  feet=%s    back=%s  weapon=%s",
		orDash(look.Head), orDash(look.Torso), orDash(look.Legs), orDash(look.Feet), orDash(look.Back), orDash(look.Weapon)), 11, previewW, 52, colText)
	for i, n := range v.notes() {
		mlge_text.Draw(screen, n, 11, previewW, 70+i*16, colWarn)
	}

	if first == nil || second == nil {
		mlge_text.Draw(screen, "Nothing to draw: the layer sheet or manifest is missing.", 12, 12, 60, colWarn)
	} else {
		v.drawPreview(screen, first, second)
	}

	for s := slot(0); s < slotCount; s++ {
		v.drawList(screen, s, mx, my)
	}

	if v.shot != "" && v.shotDue == 0 && v.ticks > v.shotAfter {
		if err := writeFrame(screen, v.shot); err != nil {
			log.Fatal(err)
		}
		v.shotDue = v.ticks
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func (v *viewer) drawPreview(screen, first, second *ebiten.Image) {
	w, h := v.m.CellW, v.m.CellH
	// put draws a frame with the tile it stands on marked: the bottom w
	// pixels are the tile, and anything above rises into the tile above.
	put := func(img *ebiten.Image, x, y, scale int, label string) {
		sw, sh := float32(w*scale), float32(h*scale)
		vector.DrawFilledRect(screen, float32(x), float32(y), sw, sh-sw, colAbove, false)
		vector.DrawFilledRect(screen, float32(x), float32(y)+sh-sw, sw, sw, colTile, false)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(float64(scale), float64(scale))
		op.GeoM.Translate(float64(x), float64(y))
		screen.DrawImage(img, op)
		if label != "" {
			mlge_text.Draw(screen, label, 11, x, y+h*scale+4, colDim)
		}
	}
	// The big previews are as tall as fits 240px, leaving room for the
	// 1x-3x row beside them, left of the lists.
	big := max(1, 240/h)
	put(first, 12, 60, big, "frame 1")
	put(second, 12+w*big+12, 60, big, "frame 2 (made by the renderer)")

	walking := first
	if !v.paused && (v.ticks/walkTicks)%2 == 1 {
		walking = second
	}
	y := 60 + h*big + 40
	put(walking, 12, y, big, "walking")
	// The sizes it is seen at in play.
	x := 12 + w*big + 12
	for _, scale := range []int{1, 2, 3} {
		put(walking, x, y, scale, fmt.Sprintf("%dx", scale))
		x += w*scale + 12
	}
}

func (v *viewer) drawList(screen *ebiten.Image, s slot, mx, my int) {
	r := listRect(s)
	vector.DrawFilledRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), colPanel, false)
	choices := 0
	for _, e := range v.all[s] {
		if !e.heading {
			choices++
		}
	}
	mlge_text.Draw(screen, fmt.Sprintf("%s (%d)", slotTitles[s], choices), 12, r.Min.X+6, r.Min.Y+4, colTitle)

	hover, hovering := v.rowAt(s, mx, my)
	for i := v.scroll[s]; i < len(v.all[s]) && i < v.scroll[s]+rowsVisible(); i++ {
		e := v.all[s][i]
		y := r.Min.Y + 22 + (i-v.scroll[s])*rowH
		switch {
		case v.selected(s, e):
			vector.DrawFilledRect(screen, float32(r.Min.X), float32(y), float32(r.Dx()), rowH, colSelected, false)
		case hovering && hover == i:
			vector.DrawFilledRect(screen, float32(r.Min.X), float32(y), float32(r.Dx()), rowH, colHover, false)
		}
		label, col := e.name, colText
		switch {
		case e.heading:
			label, col = "— "+e.name+" —", colTitle
		case e.armour:
			col = colArmour
		case e.name == "":
			label, col = slotNone[s], colDim
		}
		mlge_text.Draw(screen, label, 11, r.Min.X+6, y+2, col)
	}
	if len(v.all[s]) > rowsVisible() {
		mlge_text.Draw(screen, "scroll for more", 9, r.Min.X+6, r.Max.Y-12, colDim)
	}
}

func writeFrame(screen *ebiten.Image, path string) error {
	b := screen.Bounds()
	img := image.NewRGBA(b)
	screen.ReadPixels(img.Pix)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func main() {
	shot := flag.String("shot", "", "write one frame to this PNG and exit")
	shotAfter := flag.Int("shot-after", 2, "ticks (60 a second) to wait before writing the shot")
	lookSpec := flag.String("look", "", "pieces to start with, e.g. build=slim,armour=marine,weapon=rifle")
	flag.Parse()

	if err := resource.LoadAssetsFromJSON("data/assets.json"); err != nil {
		log.Fatal(err)
	}
	m := paperdoll.Get()
	if m == nil {
		log.Fatalf("no manifest at %s; run from the project root", paperdoll.ManifestPath)
	}
	for _, texture := range textures(m) {
		if resource.Textures[texture] == nil {
			log.Fatalf("texture %q is not in data/assets.json", texture)
		}
	}

	v := newViewer(m)
	if err := v.applyLook(*lookSpec); err != nil {
		log.Fatal(err)
	}
	v.shot, v.shotAfter = *shot, *shotAfter

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Landing Party: doll viewer")
	if err := ebiten.RunGame(v); err != nil {
		log.Fatal(err)
	}
}
