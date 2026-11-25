// doll-viewer is a stand-alone tool for trying out the layered character
// pieces: pick a body, a head, a torso, legs, feet, a back piece and a weapon,
// or a preset that picks them all, and see the character exactly as the game draws it (it uses the game's own renderer,
// internal/paperdoll).
//
// Run from the project root (so data/ and assets/ are found):
//
//	go run ./cmd/doll-viewer
//
// Controls
//
//	Click            pick a piece; a preset picks its head, torso, legs, feet and back
//	Mouse wheel      scroll the list under the pointer
//	1 2 3 4 5        show all pieces / scifi / fantasy / modern / alien
//	R                random outfit from the sets shown
//	D                back to the colonist default
//	Space            pause the walk animation
//	F5               reload the sheets and manifest from disk
//
// It also reloads by itself whenever a sheet or the manifest changes on disk,
// so edits saved from Aseprite show up without touching the viewer.
//
// To view another set of sheets, such as the crew set made from the
// Spaceplant people:
//
//	go run ./cmd/doll-viewer -manifest data/crew_layers.json
//
// To write one frame to a file and exit, without touching the window:
//
//	go run ./cmd/doll-viewer -shot out.png -look preset=viking,torso=marine,weapon=rifle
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

	// What a colonist is drawn with when nothing is equipped
	// (data/blueprints/entities/colonists.json).
	defaultBody   = "man"
	defaultOutfit = "crew blue"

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
	colTitle      = color.RGBA{0xa0, 0xc8, 0xff, 0xff}
	colText       = color.RGBA{0xdc, 0xe2, 0xf0, 0xff}
	colDim        = color.RGBA{0x8a, 0x92, 0xa8, 0xff}
	colSelected   = color.RGBA{0x3d, 0x5a, 0x8c, 0xff}
	colHover      = color.RGBA{0x32, 0x37, 0x48, 0xff}
	colWarn       = color.RGBA{0xff, 0xc8, 0x60, 0xff}
)

// slot is one of the lists: a preset, which picks pieces, and the seven
// things a look is made of.
type slot int

const (
	slotPreset slot = iota
	slotBody
	slotHead
	slotTorso
	slotLegs
	slotFeet
	slotBack
	slotWeapon
	slotCount
)

var slotTitles = [slotCount]string{"Preset", "Body", "Head", "Torso", "Legs", "Feet", "Back", "Weapon"}

// What the empty choice is called in each list.
var slotNone = [slotCount]string{"", "", "(bare head)", "(bare body)", "(bare body)", "(bare body)", "(nothing)", "(empty hands)"}

// entry is one row of a list. name is what goes in the look; "" is nothing.
type entry struct {
	name string
	kind string // scifi, fantasy, modern, alien; "" for rows that are always shown
}

type viewer struct {
	m      *paperdoll.Manifest
	all    [slotCount][]entry // every choice, in sheet order
	shown  [slotCount][]entry // those passing the kind filter
	pick   [slotCount]string
	scroll [slotCount]int
	kind   string // "" shows every set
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
	v.filter("")
	v.loaded = modTimes(watched(m))
	v.status = "Loaded " + time.Now().Format("15:04:05")
	return v
}

// setManifest builds the lists of choices from a manifest.
func (v *viewer) setManifest(m *paperdoll.Manifest) {
	v.m = m
	v.all = [slotCount][]entry{}

	// Each list is in sheet order.
	bodies := make([]string, 0, len(m.Bodies))
	for name := range m.Bodies {
		bodies = append(bodies, name)
	}
	sort.Slice(bodies, func(i, j int) bool { return m.Bodies[bodies[i]].Row < m.Bodies[bodies[j]].Row })
	for _, b := range bodies {
		v.all[slotBody] = append(v.all[slotBody], entry{name: b})
	}

	heads := make([]string, 0, len(m.Heads))
	for name := range m.Heads {
		heads = append(heads, name)
	}
	sort.Slice(heads, func(i, j int) bool {
		a, b := m.Heads[heads[i]], m.Heads[heads[j]]
		return a.Row < b.Row || (a.Row == b.Row && a.Col < b.Col)
	})
	v.all[slotHead] = []entry{{}}
	for _, name := range heads {
		v.all[slotHead] = append(v.all[slotHead], entry{name: name, kind: m.Heads[name].Kind})
	}

	torsos := map[string]paperdoll.Piece{}
	for name, t := range m.Torsos {
		torsos[name] = paperdoll.Piece{Row: t.Row, Kind: t.Kind}
	}
	for s, pieces := range map[slot]map[string]paperdoll.Piece{slotTorso: torsos, slotLegs: m.Legs, slotFeet: m.Feet, slotBack: m.Backs} {
		names := make([]string, 0, len(pieces))
		for name := range pieces {
			names = append(names, name)
		}
		sort.Slice(names, func(i, j int) bool { return pieces[names[i]].Row < pieces[names[j]].Row })
		v.all[s] = []entry{{}}
		for _, name := range names {
			v.all[s] = append(v.all[s], entry{name: name, kind: pieces[name].Kind})
		}
	}

	presets := make([]string, 0, len(m.Presets))
	for name := range m.Presets {
		presets = append(presets, name)
	}
	sort.Strings(presets)
	for _, name := range presets {
		v.all[slotPreset] = append(v.all[slotPreset], entry{name: name, kind: m.Presets[name].Kind})
	}

	weapons := make([]string, 0, len(m.Weapons))
	for name := range m.Weapons {
		weapons = append(weapons, name)
	}
	sort.Slice(weapons, func(i, j int) bool { return m.Weapons[weapons[i]].Col < m.Weapons[weapons[j]].Col })
	v.all[slotWeapon] = []entry{{}}
	for _, w := range weapons {
		v.all[slotWeapon] = append(v.all[slotWeapon], entry{name: w})
	}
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
	for _, texture := range []string{m.Sheets.Bodies, m.Sheets.Heads, m.Sheets.Outfits, m.Sheets.Arms, m.Sheets.Items} {
		path, ok := assets[texture].(string)
		if !ok {
			return nil, fmt.Errorf("texture %q is not in %s", texture, assetsPath)
		}
		files[texture] = path
	}
	return files, nil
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
		found := false
		for _, e := range v.all[s] {
			if e.name == v.pick[s] {
				found = true
			}
		}
		if !found {
			v.pick[s] = ""
			if slot(s) == slotBody && len(v.all[s]) > 0 {
				v.pick[s] = v.all[s][0].name
			}
		}
	}
	scroll := v.scroll
	v.filter(v.kind)
	for s := range scroll {
		v.scroll[s] = max(0, min(scroll[s], len(v.shown[s])-rowsVisible()))
	}
	v.loaded = times
	v.status, v.failed = "Reloaded "+time.Now().Format("15:04:05"), false
}

// The reload button, beside the title.
var reloadButton = image.Rect(120, 6, 220, 26)

func (v *viewer) reset() {
	v.pick = [slotCount]string{slotBody: defaultBody}
	v.wear(defaultOutfit)
	v.pick[slotHead], v.pick[slotBack] = "", ""
}

// wear picks a preset's head, torso, legs, feet and back.
func (v *viewer) wear(preset string) {
	p, ok := v.m.Presets[preset]
	if !ok {
		return
	}
	v.pick[slotPreset] = preset
	v.pick[slotHead], v.pick[slotTorso], v.pick[slotLegs] = p.Head, p.Torso, p.Legs
	v.pick[slotFeet], v.pick[slotBack] = p.Feet, p.Back
}

// filter shows only the sets of one kind; "" shows them all.
func (v *viewer) filter(kind string) {
	v.kind = kind
	for s := range v.all {
		v.shown[s] = v.shown[s][:0]
		for _, e := range v.all[s] {
			if kind == "" || e.kind == "" || e.kind == kind {
				v.shown[s] = append(v.shown[s], e)
			}
		}
		v.scroll[s] = 0
	}
}

func (v *viewer) look() paperdoll.Look {
	return paperdoll.Look{
		Body: v.pick[slotBody], Head: v.pick[slotHead], Torso: v.pick[slotTorso],
		Legs: v.pick[slotLegs], Feet: v.pick[slotFeet], Back: v.pick[slotBack], Weapon: v.pick[slotWeapon],
	}
}

// applyLook reads "preset=viking,torso=marine" into the picks, in order.
func (v *viewer) applyLook(spec string) error {
	if spec == "" {
		return nil
	}
	for _, part := range strings.Split(spec, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			return fmt.Errorf("look %q: want slot=name", part)
		}
		found := false
		for s, title := range slotTitles {
			if !strings.EqualFold(title, strings.TrimSpace(key)) {
				continue
			}
			found = true
			value = strings.TrimSpace(value)
			known := false
			for _, e := range v.all[s] {
				if e.name == value {
					known = true
				}
			}
			if !known {
				return fmt.Errorf("look %q: no %s piece called %q", part, strings.ToLower(title), value)
			}
			v.pick[s] = value
			if slot(s) == slotPreset {
				v.wear(value)
			}
		}
		if !found {
			return fmt.Errorf("look %q: unknown slot %q", part, key)
		}
	}
	return nil
}

func (v *viewer) randomise() {
	for s := range v.shown {
		if slot(s) == slotBody || slot(s) == slotPreset || len(v.shown[s]) == 0 {
			continue
		}
		v.pick[s] = v.shown[s][rand.Intn(len(v.shown[s]))].name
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
	return i, i < len(v.shown[s])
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
			v.scroll[s] = max(0, min(v.scroll[s], len(v.shown[s])-rowsVisible()))
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		for s := slot(0); s < slotCount; s++ {
			i, ok := v.rowAt(s, mx, my)
			if !ok {
				continue
			}
			name := v.shown[s][i].name
			v.pick[s] = name
			if s == slotPreset {
				v.wear(name)
			} else if s != slotBody && s != slotWeapon {
				// The pieces no longer match the preset.
				v.pick[slotPreset] = ""
			}
		}
	}
	for key, kind := range map[ebiten.Key]string{ebiten.Key1: "", ebiten.Key2: "scifi", ebiten.Key3: "fantasy", ebiten.Key4: "modern", ebiten.Key5: "alien"} {
		if inpututil.IsKeyJustPressed(key) {
			v.filter(kind)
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

// notes says what the picked pieces cannot do, so a rough result is not a
// surprise.
func (v *viewer) notes() []string {
	var out []string
	if w, ok := v.m.Weapons[v.pick[slotWeapon]]; ok && w.Grip >= 0 && w.Grip < len(v.m.Grips) {
		note := "Held in the " + v.m.Grips[w.Grip] + " grip"
		switch torso, worn := v.m.Torsos[v.pick[slotTorso]]; {
		case !worn:
			note += ", arms bare."
		case torso.Gloved:
			note += ", arms and gloves painted in the outfit's sleeve colour."
		default:
			note += ", sleeves painted in the outfit's sleeve colour, hands bare."
		}
		out = append(out, note)
	}
	if head, ok := v.m.Heads[v.pick[slotHead]]; ok && head.Ornament {
		out = append(out, "This head piece is an ornament: it sits on the body's own head and hair.")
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
	kind := v.kind
	if kind == "" {
		kind = "all"
	}
	mlge_text.Draw(screen, fmt.Sprintf("Showing: %s   [1] all  [2] scifi  [3] fantasy  [4] modern  [5] alien   [R] random  [D] default  [Space] pause", kind),
		11, previewW, 14, colDim)
	mlge_text.Draw(screen, fmt.Sprintf("head=%s  torso=%s  legs=%s  feet=%s  back=%s  weapon=%s",
		orDash(look.Head), orDash(look.Torso), orDash(look.Legs), orDash(look.Feet), orDash(look.Back), orDash(look.Weapon)), 11, previewW, 36, colText)
	for i, n := range v.notes() {
		mlge_text.Draw(screen, n, 11, previewW, 56+i*16, colWarn)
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
	size := v.m.CellSize
	put := func(img *ebiten.Image, x, y, scale int, label string) {
		w := float32(size * scale)
		vector.DrawFilledRect(screen, float32(x), float32(y), w, w, colTile, false)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(float64(scale), float64(scale))
		op.GeoM.Translate(float64(x), float64(y))
		screen.DrawImage(img, op)
		if label != "" {
			mlge_text.Draw(screen, label, 11, x, y+size*scale+4, colDim)
		}
	}
	// The big previews fill a 160px square, leaving room for the 1x-3x row
	// beside them, left of the lists.
	big := max(1, 160/size)
	put(first, 12, 60, big, "frame 1")
	put(second, 12+size*big+12, 60, big, "frame 2 (made by the renderer)")

	walking := first
	if !v.paused && (v.ticks/walkTicks)%2 == 1 {
		walking = second
	}
	y := 60 + size*big + 40
	put(walking, 12, y, big, "walking")
	// The sizes it is seen at in play.
	x := 12 + size*big + 12
	for _, scale := range []int{1, 2, 3} {
		put(walking, x, y, scale, fmt.Sprintf("%dx", scale))
		x += size*scale + 12
	}
}

func (v *viewer) drawList(screen *ebiten.Image, s slot, mx, my int) {
	r := listRect(s)
	vector.DrawFilledRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), colPanel, false)
	mlge_text.Draw(screen, fmt.Sprintf("%s (%d)", slotTitles[s], len(v.shown[s])), 12, r.Min.X+6, r.Min.Y+4, colTitle)

	hover, hovering := v.rowAt(s, mx, my)
	for i := v.scroll[s]; i < len(v.shown[s]) && i < v.scroll[s]+rowsVisible(); i++ {
		e := v.shown[s][i]
		y := r.Min.Y + 22 + (i-v.scroll[s])*rowH
		switch {
		case e.name == v.pick[s]:
			vector.DrawFilledRect(screen, float32(r.Min.X), float32(y), float32(r.Dx()), rowH, colSelected, false)
		case hovering && hover == i:
			vector.DrawFilledRect(screen, float32(r.Min.X), float32(y), float32(r.Dx()), rowH, colHover, false)
		}
		label, col := e.name, colText
		if e.name == "" {
			label, col = slotNone[s], colDim
		}
		mlge_text.Draw(screen, label, 11, r.Min.X+6, y+2, col)
	}
	if len(v.shown[s]) > rowsVisible() {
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
	lookSpec := flag.String("look", "", "pieces to start with, e.g. head=viking,torso=marine,weapon=rifle")
	manifest := flag.String("manifest", paperdoll.ManifestPath, "the layer manifest to view, e.g. data/crew_layers.json")
	flag.Parse()
	paperdoll.ManifestPath = *manifest

	if err := resource.LoadAssetsFromJSON("data/assets.json"); err != nil {
		log.Fatal(err)
	}
	m := paperdoll.Get()
	if m == nil {
		log.Fatalf("no manifest at %s; run from the project root", paperdoll.ManifestPath)
	}
	for _, texture := range []string{m.Sheets.Bodies, m.Sheets.Heads, m.Sheets.Outfits, m.Sheets.Arms, m.Sheets.Items} {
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
