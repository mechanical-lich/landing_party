// crew-convert makes a second set of character sheets from the Spaceplant
// people (its 32x48 body, hair, headwear, shirt, pants and shoes sheets),
// redrawn for this game: 24px cells, the dark outline, and the pose every
// other piece here is drawn in, so the shared arms and weapons fit them.
//
// It is run once. The sheets it writes are then kept by hand, so it refuses
// to write over them unless given -force.
//
//	go run ./cmd/crew-convert -spaceplant ../spaceplant
//
// What comes from where:
//
//   - Bodies: the bald crew body, in each of Spaceplant's skin tones, bald
//     and with each of its hair styles.
//   - Headwear: Spaceplant's caps, hats and helmets, moved onto the head.
//   - Shirts, pants and shoes: the crew uniform's shapes in each Spaceplant
//     garment's colours.
//   - Armour, capes and packs: Spaceplant has none of most of these, so the
//     game's own pieces stand in as placeholders. The marine and tactical
//     sets are tinted to Spaceplant's marine armour and tactical vest.
//   - Arms and weapons: the game's own sheets, shared.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/paperdoll"
)

const (
	cell = 24

	// A Spaceplant cell, and where the head sits in it and in ours.
	spW, spH         = 32, 48
	spHeadX, spHeadY = 9, 9
	headX, headY     = 5, 2
)

var (
	outline = color.NRGBA{0x26, 0x26, 0x26, 0xff}
	clear   = color.NRGBA{}
	// The human skin ramp clothes and bodies are drawn in, lightest first.
	skin = [3]color.NRGBA{{0xff, 0xd1, 0xa6, 0xff}, {0xfc, 0x98, 0x38, 0xff}, {0xb8, 0x6e, 0x28, 0xff}}
)

func main() {
	spaceplant := flag.String("spaceplant", "../spaceplant", "the Spaceplant project folder")
	build := flag.String("build", "mid", "which Spaceplant build to convert: mid or slim")
	force := flag.Bool("force", false, "write over sheets that are already there")
	flag.Parse()

	base, err := paperdoll.Load(paperdoll.ManifestPath)
	if err != nil {
		log.Fatalf("%s: %v (run from the project root)", paperdoll.ManifestPath, err)
	}
	var assets map[string]string
	readJSON("data/assets.json", &assets)
	sheetOf := func(texture string) *image.NRGBA { return load(assets[texture]) }
	src := sources{
		m:      base,
		bodies: sheetOf(base.Sheets.Bodies), heads: sheetOf(base.Sheets.Heads), outfits: sheetOf(base.Sheets.Outfits),
	}
	sp := func(layer string) *image.NRGBA {
		return load(filepath.Join(*spaceplant, "assets", "32x48", *build, layer+".png"))
	}

	out := &paperdoll.Manifest{
		CellSize: cell, Window: base.Window, Grips: base.Grips, Weapons: base.Weapons,
		BodyColumns: base.BodyColumns, OutfitColumns: base.OutfitColumns,
		Sheets: paperdoll.Sheets{Bodies: "crew_bodies", Heads: "crew_heads", Outfits: "crew_outfits",
			Arms: base.Sheets.Arms, Items: base.Sheets.Items},
		Bodies: map[string]paperdoll.Body{}, Heads: map[string]paperdoll.Head{},
		Torsos: map[string]paperdoll.Torso{}, Legs: map[string]paperdoll.Piece{},
		Feet: map[string]paperdoll.Piece{}, Backs: map[string]paperdoll.Piece{},
		Presets: map[string]paperdoll.Preset{},
	}

	bodies := makeBodies(src, out, sp("Body"), sp("Hair"))
	heads := makeHeads(src, out, sp("Headwear"))
	outfits := makeOutfits(src, out, sp("Shirt"), sp("Pants"), sp("Shoes"))
	makePresets(out)

	files := map[string]*image.NRGBA{
		"assets/entities/crew_bodies.png":  bodies,
		"assets/entities/crew_heads.png":   heads,
		"assets/entities/crew_outfits.png": outfits,
	}
	const manifestPath = "data/crew_layers.json"
	for path := range files {
		if _, err := os.Stat(path); err == nil && !*force {
			log.Fatalf("%s is already there, and is kept by hand; pass -force to write over it", path)
		}
	}
	for path, img := range files {
		f, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			log.Fatal(err)
		}
		f.Close()
		fmt.Println("wrote", path)
	}
	data, err := json.MarshalIndent(out, "", "    ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, append(data, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %s: %d bodies, %d heads, %d torsos, %d legs, %d feet, %d backs, %d presets\n", manifestPath,
		len(out.Bodies), len(out.Heads), len(out.Torsos), len(out.Legs), len(out.Feet), len(out.Backs), len(out.Presets))
}

type sources struct {
	m                      *paperdoll.Manifest
	bodies, heads, outfits *image.NRGBA
}

// Bodies ----------------------------------------------------------------------

var toneNames = []string{"pale", "tan", "brown", "dark", "olive"}

// makeBodies draws the bald crew body in each Spaceplant skin tone, bald and
// under each Spaceplant hair style. The first tone with the first hair is
// also "man", the body colonists are given.
func makeBodies(src sources, out *paperdoll.Manifest, spBody, spHair *image.NRGBA) *image.NRGBA {
	bald, ok := src.m.Bodies["crew bald"]
	if !ok {
		log.Fatal("no bald body to start from")
	}
	hairs := spHair.Bounds().Dx() / spW
	sheet := image.NewNRGBA(image.Rect(0, 0, 4*cell, len(toneNames)*(hairs+1)*cell))
	bc := src.m.BodyColumns
	row := 0
	for t, tone := range toneNames {
		// The tone is the colour of the Spaceplant body's chest.
		mid := spBody.NRGBAAt(t*spW+16, 26)
		ramp := [3]color.NRGBA{scale(mid, 1.15), mid, scale(mid, 0.72)}
		for h := -1; h < hairs; h++ {
			name := tone + " bald"
			if h >= 0 {
				name = fmt.Sprintf("%s hair %d", tone, h+1)
			}
			for _, col := range []int{bc.Head, bc.Torso, bc.Legs, bc.Feet} {
				c := cut(src.bodies, col, bald.Row)
				for k := range skin {
					swap(c, skin[k], ramp[k])
				}
				if col == bc.Head && h >= 0 {
					wear(c, moved(spHair, h))
				}
				put(sheet, col, row, c)
			}
			b := paperdoll.Body{Row: row, Kind: "human"}
			for k := range ramp {
				b.Skin[k] = [3]uint8{ramp[k].R, ramp[k].G, ramp[k].B}
			}
			out.Bodies[name] = b
			if t == 0 && h == 0 {
				out.Bodies["man"] = b
			}
			row++
		}
	}
	return sheet
}

// moved is a Spaceplant head piece (hair or headwear) in one of our cells,
// placed by the two heads' corners. Our head is nearer the top of its cell
// than Spaceplant's, so a tall piece is pushed down to leave room for its
// outline, and sits lower on the head.
func moved(sheet *image.NRGBA, index int) *image.NRGBA {
	c := image.NewNRGBA(image.Rect(0, 0, cell, cell))
	top := spH
	for y := 0; y < spH && top == spH; y++ {
		for x := 0; x < spW; x++ {
			if sheet.NRGBAAt(index*spW+x, y).A != 0 {
				top = y
				break
			}
		}
	}
	down := max(0, 1-(top-spHeadY+headY))
	for y := 0; y < spH; y++ {
		for x := 0; x < spW; x++ {
			p := sheet.NRGBAAt(index*spW+x, y)
			tx, ty := x-spHeadX+headX, y-spHeadY+headY+down
			if p.A != 0 && tx >= 0 && ty >= 0 && tx < cell && ty < cell {
				p.A = 0xff
				c.SetNRGBA(tx, ty, p)
			}
		}
	}
	return c
}

// wear draws a piece over a cell and outlines it where it meets nothing.
func wear(c, piece *image.NRGBA) {
	draw.Draw(c, c.Bounds(), piece, image.Point{}, draw.Over)
	outlined(c, piece)
}

// outlined gives a piece its dark edge: every empty pixel of c beside one
// of the piece's.
func outlined(c, piece *image.NRGBA) {
	for y := 0; y < cell; y++ {
		for x := 0; x < cell; x++ {
			if c.NRGBAAt(x, y).A != 0 {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if q := image.Pt(x+d[0], y+d[1]); q.In(c.Bounds()) && piece.NRGBAAt(q.X, q.Y).A != 0 {
					c.SetNRGBA(x, y, outline)
					break
				}
			}
		}
	}
}

// Heads -----------------------------------------------------------------------

var headwear = []string{"scrub cap", "crew hat", "officer cap", "hardhat", "security hat", "marine helmet", "eva helmet"}

// The armour sets the game's items name.
var armourSets = []string{"scout", "marine", "tactical", "stealth", "enviro", "heat_resistant", "heavy", "super_heavy", "radiation", "super_radiation"}

// makeHeads moves Spaceplant's headwear onto the head, as ornaments (they
// sit on the wearer's own head and hair), and brings the game's own armour
// helmets over as placeholders.
func makeHeads(src sources, out *paperdoll.Manifest, spHeadwear *image.NRGBA) *image.NRGBA {
	const cols = 8
	n := len(headwear) + len(armourSets)
	sheet := image.NewNRGBA(image.Rect(0, 0, cols*cell, ((n+cols-1)/cols)*cell))
	i := 0
	place := func(name string, c *image.NRGBA, h paperdoll.Head) {
		h.Col, h.Row = i%cols, i/cols
		put(sheet, h.Col, h.Row, c)
		out.Heads[name] = h
		i++
	}
	for k, name := range headwear {
		piece := moved(spHeadwear, k)
		c := image.NewNRGBA(piece.Bounds())
		wear(c, piece)
		place(name, c, paperdoll.Head{Kind: "modern", Ornament: true})
	}
	marine := dominant(moved(spHeadwear, 5))
	for _, set := range armourSets {
		h, ok := src.m.Heads[set]
		if !ok {
			log.Fatalf("no %s helmet to stand in", set)
		}
		c := cut(src.heads, h.Col, h.Row)
		if set == "marine" {
			tint(c, marine, src.m.Window)
		}
		place(set, c, paperdoll.Head{Kind: "scifi", Scalp: h.Scalp, Ornament: h.Ornament})
	}
	return sheet
}

// Outfits ---------------------------------------------------------------------

type garment struct {
	name  string
	index int // column on the Spaceplant sheet
}

var (
	shirts = []garment{{"lab coat", 0}, {"crew shirt", 1}, {"officer shirt", 2}, {"engineer shirt", 3},
		{"security shirt", 4}, {"combat armour", 5}, {"tactical vest", 6}, {"marine armour", 7}}
	pants = []garment{{"scrubs", 0}, {"uniform trousers", 1}, {"pressed trousers", 2}, {"work trousers", 3},
		{"security trousers", 4}, {"combat trousers", 5}}
	shoes = []garment{{"scrub shoes", 0}, {"crew shoes", 1}, {"officer shoes", 2}, {"work boots", 3},
		{"security boots", 4}, {"combat boots", 5}}
)

// makeOutfits recolours the crew uniform's torso, trousers and shoes to each
// Spaceplant garment, and brings over the game's armour and back pieces.
func makeOutfits(src sources, out *paperdoll.Manifest, spShirt, spPants, spShoes *image.NRGBA) *image.NRGBA {
	oc := src.m.OutfitColumns
	rows := max(len(shirts)+len(armourSets), len(pants)+len(armourSets), len(shoes)+len(armourSets), len(src.m.Backs))
	sheet := image.NewNRGBA(image.Rect(0, 0, 6*cell, rows*cell))

	uniform, ok := src.m.Torsos["blue uniform"]
	if !ok {
		log.Fatal("no crew uniform to start from")
	}
	uniformBlue := color.NRGBA{uniform.Sleeve[0], uniform.Sleeve[1], uniform.Sleeve[2], 0xff}
	trousers, shoe := src.m.Legs["khaki trousers"], src.m.Feet["brown crew shoes"]

	// Shirts. A Spaceplant shirt has sleeves either side of a chest, which
	// may be another colour (a vest) and carry a badge or stripe.
	torsoRow := 0
	for _, g := range shirts {
		sleeve := dominantIn(spShirt, g.index, func(x, y int) bool { return x < 11 || x > 20 })
		chest := dominantIn(spShirt, g.index, func(x, y int) bool { return x >= 12 && x <= 19 })
		accent, hasAccent := brightest(spShirt, g.index, chest, sleeve)

		c := cut(src.outfits, oc.Torso, uniform.Row)
		for y := 0; y < cell; y++ {
			for x := 0; x < cell; x++ {
				p := c.NRGBAAt(x, y)
				switch {
				case p.A == 0 || p == outline || isSkin(p):
				case p == uniformBlue:
					// The chest is the middle of the body; the rest is sleeve
					// and shoulder.
					if x >= 9 && x <= 14 && y >= 14 {
						c.SetNRGBA(x, y, chest)
					} else {
						c.SetNRGBA(x, y, sleeve)
					}
				default: // the uniform's badge
					if hasAccent {
						c.SetNRGBA(x, y, accent)
					} else {
						c.SetNRGBA(x, y, chest)
					}
				}
			}
		}
		put(sheet, oc.Torso, torsoRow, c)
		arm := cut(src.outfits, oc.Arm, uniform.Arm)
		swap(arm, uniformBlue, sleeve)
		put(sheet, oc.Arm, torsoRow, arm)
		out.Torsos[g.name] = paperdoll.Torso{Row: torsoRow, Kind: "modern", Arm: torsoRow,
			Sleeve: [3]uint8{sleeve.R, sleeve.G, sleeve.B}}
		torsoRow++
	}
	legsRow := 0
	for _, g := range pants {
		c := cut(src.outfits, oc.Legs, trousers.Row)
		tint(c, dominantIn(spPants, g.index, nil), src.m.Window)
		put(sheet, oc.Legs, legsRow, c)
		out.Legs[g.name] = paperdoll.Piece{Row: legsRow, Kind: "modern"}
		legsRow++
	}
	feetRow := 0
	for _, g := range shoes {
		c := cut(src.outfits, oc.Feet, shoe.Row)
		tint(c, dominantIn(spShoes, g.index, nil), src.m.Window)
		put(sheet, oc.Feet, feetRow, c)
		out.Feet[g.name] = paperdoll.Piece{Row: feetRow, Kind: "modern"}
		feetRow++
	}

	// Armour: the game's own, as placeholders. Marine and tactical take the
	// colour of Spaceplant's marine armour and tactical vest.
	tints := map[string]color.NRGBA{
		"marine":   dominantIn(spShirt, 7, nil),
		"tactical": dominantIn(spShirt, 6, func(x, y int) bool { return x >= 12 && x <= 19 }),
	}
	for _, set := range armourSets {
		t, ok := src.m.Torsos[set]
		if !ok {
			log.Fatalf("no %s armour to stand in", set)
		}
		to, hasTint := tints[set]
		piece := func(col, row int) *image.NRGBA {
			c := cut(src.outfits, col, row)
			if hasTint {
				tint(c, to, src.m.Window)
			}
			return c
		}
		put(sheet, oc.Torso, torsoRow, piece(oc.Torso, t.Row))
		put(sheet, oc.Arm, torsoRow, piece(oc.Arm, t.Arm))
		nt := paperdoll.Torso{Row: torsoRow, Kind: "scifi", Arm: torsoRow, Sleeve: t.Sleeve, Gloved: t.Gloved}
		if hasTint {
			nt.Sleeve = [3]uint8{to.R, to.G, to.B}
		}
		out.Torsos[set] = nt
		torsoRow++

		put(sheet, oc.Legs, legsRow, piece(oc.Legs, src.m.Legs[set].Row))
		out.Legs[set] = paperdoll.Piece{Row: legsRow, Kind: "scifi"}
		legsRow++
		put(sheet, oc.Feet, feetRow, piece(oc.Feet, src.m.Feet[set].Row))
		out.Feet[set] = paperdoll.Piece{Row: feetRow, Kind: "scifi"}
		feetRow++
	}

	// Capes and packs: the game's own, as they are.
	names := make([]string, 0, len(src.m.Backs))
	for name := range src.m.Backs {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return src.m.Backs[names[i]].Row < src.m.Backs[names[j]].Row })
	for i, name := range names {
		b := src.m.Backs[name]
		put(sheet, oc.Back, i, cut(src.outfits, oc.Back, b.Row))
		put(sheet, oc.Clasp, i, cut(src.outfits, oc.Clasp, b.Row))
		out.Backs[name] = paperdoll.Piece{Row: i, Kind: b.Kind}
	}
	return sheet
}

// makePresets names whole outfits: Spaceplant's jobs, and the armour sets.
// "crew blue" is the outfit colonists are given, kept under that name so the
// colonist blueprint works with either set of sheets.
func makePresets(out *paperdoll.Manifest) {
	job := func(name, head, torso, legs, feet string) {
		out.Presets[name] = paperdoll.Preset{Kind: "modern", Head: head, Torso: torso, Legs: legs, Feet: feet}
	}
	job("crew blue", "", "crew shirt", "uniform trousers", "crew shoes")
	job("crew", "crew hat", "crew shirt", "uniform trousers", "crew shoes")
	job("scientist", "scrub cap", "lab coat", "scrubs", "scrub shoes")
	job("officer", "officer cap", "officer shirt", "pressed trousers", "officer shoes")
	job("engineer", "hardhat", "engineer shirt", "work trousers", "work boots")
	job("security", "security hat", "security shirt", "security trousers", "security boots")
	job("soldier", "marine helmet", "combat armour", "combat trousers", "combat boots")
	job("spacewalker", "eva helmet", "marine armour", "combat trousers", "combat boots")
	for _, set := range armourSets {
		out.Presets[set] = paperdoll.Preset{Kind: "scifi", Head: set, Torso: set, Legs: set, Feet: set}
	}
}

// Colours -----------------------------------------------------------------------

func isSkin(p color.NRGBA) bool { return p == skin[0] || p == skin[1] || p == skin[2] }

func scale(c color.NRGBA, by float64) color.NRGBA {
	f := func(v uint8) uint8 { return uint8(min(255, float64(v)*by)) }
	return color.NRGBA{f(c.R), f(c.G), f(c.B), 0xff}
}

func luma(c color.NRGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

// vivid is how far a colour is from grey, 0 to 1.
func vivid(c color.NRGBA) float64 {
	hi, lo := max(c.R, c.G, c.B), min(c.R, c.G, c.B)
	if hi == 0 {
		return 0
	}
	return float64(hi-lo) / float64(hi)
}

// dominantIn is the commonest colour of a Spaceplant cell, within a region
// (nil for the whole cell).
func dominantIn(sheet *image.NRGBA, index int, in func(x, y int) bool) color.NRGBA {
	count := map[color.NRGBA]int{}
	for y := 0; y < spH; y++ {
		for x := 0; x < spW; x++ {
			if p := sheet.NRGBAAt(index*spW+x, y); p.A != 0 && (in == nil || in(x, y)) {
				p.A = 0xff
				count[p]++
			}
		}
	}
	return commonest(count)
}

func dominant(c *image.NRGBA) color.NRGBA {
	count := map[color.NRGBA]int{}
	for y := 0; y < cell; y++ {
		for x := 0; x < cell; x++ {
			if p := c.NRGBAAt(x, y); p.A != 0 && p != outline {
				count[p]++
			}
		}
	}
	return commonest(count)
}

func commonest(count map[color.NRGBA]int) color.NRGBA {
	var best color.NRGBA
	most := 0
	for c, n := range count {
		// Ties go to the lighter colour, so the result does not depend on
		// map order.
		if n > most || (n == most && luma(c) > luma(best)) {
			best, most = c, n
		}
	}
	return best
}

// brightest finds a garment's badge or stripe: its most vivid colour that is
// neither of its cloth colours.
func brightest(sheet *image.NRGBA, index int, not ...color.NRGBA) (color.NRGBA, bool) {
	count := map[color.NRGBA]int{}
	for y := 0; y < spH; y++ {
		for x := 0; x < spW; x++ {
			if p := sheet.NRGBAAt(index*spW+x, y); p.A != 0 {
				p.A = 0xff
				count[p]++
			}
		}
	}
	var best color.NRGBA
	found := false
	for c, n := range count {
		if n < 2 || c == not[0] || c == not[1] || vivid(c) < 0.55 {
			continue
		}
		if !found || vivid(c) > vivid(best) || (vivid(c) == vivid(best) && luma(c) > luma(best)) {
			best, found = c, true
		}
	}
	return best, found
}

// tint recolours a piece's cloth to a colour, keeping each pixel as much
// lighter or darker than the piece's main colour as it was. Outline, skin,
// greys and a head's face window are left alone.
func tint(c *image.NRGBA, to color.NRGBA, window [3]uint8) {
	cloth := func(p color.NRGBA) bool {
		return p.A != 0 && p != outline && !isSkin(p) && !(p.R == window[0] && p.G == window[1] && p.B == window[2])
	}
	count := map[color.NRGBA]int{}
	for y := 0; y < cell; y++ {
		for x := 0; x < cell; x++ {
			if p := c.NRGBAAt(x, y); cloth(p) && vivid(p) > 0.15 {
				count[p]++
			}
		}
	}
	if len(count) == 0 {
		// A piece all in greys, such as black trousers: tint those.
		for y := 0; y < cell; y++ {
			for x := 0; x < cell; x++ {
				if p := c.NRGBAAt(x, y); cloth(p) {
					count[p]++
				}
			}
		}
	}
	if len(count) == 0 {
		return
	}
	main := luma(commonest(count))
	for y := 0; y < cell; y++ {
		for x := 0; x < cell; x++ {
			if p := c.NRGBAAt(x, y); count[p] > 0 {
				c.SetNRGBA(x, y, scale(to, luma(p)/max(main, 1)))
			}
		}
	}
}

// Cells -------------------------------------------------------------------------

func cut(sheet *image.NRGBA, col, row int) *image.NRGBA {
	c := image.NewNRGBA(image.Rect(0, 0, cell, cell))
	draw.Draw(c, c.Bounds(), sheet, image.Pt(col*cell, row*cell), draw.Src)
	return c
}

func put(sheet *image.NRGBA, col, row int, c *image.NRGBA) {
	draw.Draw(sheet, image.Rect(col*cell, row*cell, (col+1)*cell, (row+1)*cell), c, image.Point{}, draw.Src)
}

func swap(c *image.NRGBA, from, to color.NRGBA) {
	for y := 0; y < cell; y++ {
		for x := 0; x < cell; x++ {
			if c.NRGBAAt(x, y) == from {
				c.SetNRGBA(x, y, to)
			}
		}
	}
}

func load(path string) *image.NRGBA {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		log.Fatalf("%s: %v", path, err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	// Clear pixels carry no colour.
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] == 0 {
			copy(img.Pix[i:i+4], []byte{clear.R, clear.G, clear.B, clear.A})
		}
	}
	return img
}

func readJSON(path string, v any) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		log.Fatalf("%s: %v", path, err)
	}
}
