// doll-viewer is a stand-alone tool for trying out the layered character
// pieces: pick a body, a head, a torso, legs, feet and a weapon, and see the
// character exactly as the game draws it (it uses the game's own renderer,
// internal/paperdoll).
//
// Run from the project root (so data/ and assets/ are found):
//
//	go run ./cmd/doll-viewer
//
// Controls
//
//	Click            pick a piece
//	Shift+click      wear that set on the head, torso, legs and feet at once
//	Mouse wheel      scroll the list under the pointer
//	1 2 3 4          show all sets / scifi / fantasy / modern
//	R                random outfit from the sets shown
//	D                back to the colonist default
//	Space            pause the walk animation
//
// To write one frame to a file and exit, without touching the window:
//
//	go run ./cmd/doll-viewer -shot out.png -look head=viking,torso=marine,weapon=rifle
package main

import (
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

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/mlge/resource"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

const (
	screenW = 1280
	screenH = 800

	sheetName = "colonist_layers"

	// What a colonist is drawn with when nothing is equipped
	// (data/blueprints/entities/colonists.json).
	defaultBody   = "man"
	defaultOutfit = "crew ginger"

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

// slot is one of the six things a look is made of.
type slot int

const (
	slotBody slot = iota
	slotHead
	slotTorso
	slotLegs
	slotFeet
	slotWeapon
	slotCount
)

var slotTitles = [slotCount]string{"Body", "Head", "Torso", "Legs", "Feet", "Weapon"}

// What the empty choice is called in each list.
var slotNone = [slotCount]string{"", "(bare head)", "(bare body)", "(bare body)", "(bare body)", "(empty hands)"}

// wornSlots are the slots a set can be worn on.
var wornSlots = []slot{slotHead, slotTorso, slotLegs, slotFeet}

// entry is one row of a list. name is what goes in the look; "" is nothing.
type entry struct {
	name string
	kind string // scifi, fantasy, modern; "" for rows that are always shown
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

	shot    string // file to write one frame to; "" runs the window
	shotDue int
}

func newViewer(m *paperdoll.Manifest) *viewer {
	v := &viewer{m: m}

	bodies := make([]string, 0, len(m.Bodies))
	for name := range m.Bodies {
		bodies = append(bodies, name)
	}
	sort.Slice(bodies, func(i, j int) bool { return m.Bodies[bodies[i]].Col < m.Bodies[bodies[j]].Col })
	for _, b := range bodies {
		v.all[slotBody] = append(v.all[slotBody], entry{name: b})
	}

	sets := make([]string, 0, len(m.Sets))
	for name := range m.Sets {
		sets = append(sets, name)
	}
	sort.Slice(sets, func(i, j int) bool { return m.Sets[sets[i]].Row < m.Sets[sets[j]].Row })
	for _, s := range wornSlots {
		v.all[s] = []entry{{}}
		for _, name := range sets {
			// Only a head can come from a set whose body is hidden.
			if s == slotHead || m.Wearable(name) {
				v.all[s] = append(v.all[s], entry{name: name, kind: m.Sets[name].Kind})
			}
		}
	}

	weapons := make([]string, 0, len(m.Weapons))
	for name := range m.Weapons {
		weapons = append(weapons, name)
	}
	sort.Slice(weapons, func(i, j int) bool { return m.Weapons[weapons[i]] < m.Weapons[weapons[j]] })
	v.all[slotWeapon] = []entry{{}}
	for _, w := range weapons {
		v.all[slotWeapon] = append(v.all[slotWeapon], entry{name: w})
	}

	v.reset()
	v.filter("")
	return v
}

func (v *viewer) reset() {
	v.pick = [slotCount]string{slotBody: defaultBody, slotTorso: defaultOutfit, slotLegs: defaultOutfit, slotFeet: defaultOutfit}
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
		Sheet: sheetName, Body: v.pick[slotBody], Head: v.pick[slotHead], Torso: v.pick[slotTorso],
		Legs: v.pick[slotLegs], Feet: v.pick[slotFeet], Weapon: v.pick[slotWeapon],
	}
}

// applyLook reads "head=viking,torso=marine" into the picks.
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
		}
		if !found {
			return fmt.Errorf("look %q: unknown slot %q", part, key)
		}
	}
	return nil
}

func (v *viewer) randomise() {
	for s := range v.shown {
		if slot(s) == slotBody || len(v.shown[s]) == 0 {
			continue
		}
		v.pick[s] = v.shown[s][rand.Intn(len(v.shown[s]))].name
	}
}

// Layout of the six lists, right of the preview.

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
			if ebiten.IsKeyPressed(ebiten.KeyShift) && s != slotBody && s != slotWeapon {
				for _, w := range wornSlots {
					if w == slotHead || name == "" || v.m.Wearable(name) {
						v.pick[w] = name
					}
				}
			}
		}
	}
	for key, kind := range map[ebiten.Key]string{ebiten.Key1: "", ebiten.Key2: "scifi", ebiten.Key3: "fantasy", ebiten.Key4: "modern"} {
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
	return nil
}

// notes says what the picked pieces cannot do, so a rough result is not a
// surprise.
func (v *viewer) notes() []string {
	var out []string
	torso, worn := v.m.Sets[v.pick[slotTorso]]
	if v.pick[slotWeapon] != "" && !(worn && torso.Sleeves) {
		out = append(out, "This torso has no sleeves for weapons: the weapon is drawn without an arm holding it.")
	}
	head, hasHead := v.m.Sets[v.pick[slotHead]]
	neck := v.m.Bodies[v.pick[slotBody]].ChinX
	if worn {
		neck = torso.ChinX
	}
	chin := v.m.Bodies[v.pick[slotBody]].ChinX
	if hasHead {
		chin = head.ChinX
	}
	if dx := neck - chin; dx != 0 {
		out = append(out, fmt.Sprintf("The head is slid %+d px to meet this torso's neck.", dx))
	}
	return out
}

func (v *viewer) Draw(screen *ebiten.Image) {
	screen.Fill(colBackground)
	look := v.look()
	first, second := paperdoll.Image(look, false), paperdoll.Image(look, true)

	mlge_text.Draw(screen, "Doll viewer", 16, 12, 10, colTitle)
	kind := v.kind
	if kind == "" {
		kind = "all"
	}
	mlge_text.Draw(screen, fmt.Sprintf("Showing: %s sets   [1] all  [2] scifi  [3] fantasy  [4] modern   [R] random  [D] default  [Space] pause   Shift+click wears a whole set", kind),
		11, previewW, 14, colDim)
	mlge_text.Draw(screen, fmt.Sprintf("head=%s  torso=%s  legs=%s  feet=%s  weapon=%s",
		orDash(look.Head), orDash(look.Torso), orDash(look.Legs), orDash(look.Feet), orDash(look.Weapon)), 11, previewW, 36, colText)
	for i, n := range v.notes() {
		mlge_text.Draw(screen, n, 11, previewW, 56+i*16, colWarn)
	}

	if first == nil || second == nil {
		mlge_text.Draw(screen, "Nothing to draw: the layer sheet or manifest is missing.", 12, 12, 60, colWarn)
	} else {
		v.drawPreview(screen, first, second)
	}

	mx, my := ebiten.CursorPosition()
	for s := slot(0); s < slotCount; s++ {
		v.drawList(screen, s, mx, my)
	}

	if v.shot != "" && v.shotDue == 0 && v.ticks > 2 {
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
	const big = 8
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
	lookSpec := flag.String("look", "", "pieces to start with, e.g. head=viking,torso=marine,weapon=rifle")
	flag.Parse()

	if err := resource.LoadAssetsFromJSON("data/assets.json"); err != nil {
		log.Fatal(err)
	}
	m := paperdoll.Get()
	if m == nil {
		log.Fatalf("no manifest at %s; run from the project root, after go run ./cmd/gear-layers", paperdoll.ManifestPath)
	}
	if resource.Textures[sheetName] == nil {
		log.Fatalf("texture %q is not in data/assets.json", sheetName)
	}

	v := newViewer(m)
	if err := v.applyLook(*lookSpec); err != nil {
		log.Fatal(err)
	}
	v.shot = *shot

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Landing Party: doll viewer")
	if err := ebiten.RunGame(v); err != nil {
		log.Fatal(err)
	}
}
