package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// The outfit template is a starting point for drawing new outfits that are
// made for layering from the start, in the style of the existing art. It is
// the scout armour taken apart the way a new outfit should be drawn:
//
//   - the torso has no arms, so nothing has to be erased when a weapon is held
//   - arms are separate, a back arm and a front arm for each grip
//   - the cloth is drained to grey, to be recoloured or tinted
//
// A character is then drawn back arm, torso, weapon, front arm.

// A grip is a way of holding things. Each weapon uses one; weapon is the one
// the template's arms for that grip are taken from, "" for empty hands.
type grip struct {
	name   string
	weapon string
}

var grips = []grip{
	{"rest", ""},
	{"one hand", "pistol"},
	{"two hands", "rifle"},
	{"shouldered", "rocket_launcher"},
}

// Greys the scout is drawn with that are metal, not cloth, and stay as they
// are when the template is tinted.
var scoutMetal = map[color.NRGBA]bool{
	{0x3d, 0x3d, 0x3d, 0xff}: true, {0x69, 0x69, 0x69, 0xff}: true, {0xf3, 0xf3, 0xf3, 0xff}: true,
}

// Where the scout's arms sit on its torso piece.
var (
	// The leading arm hangs down the front edge of the torso.
	templateFrontArm = rect{0, 13, 6, 17}
	// Arm pixels left of this column go in the front arm, the rest in the
	// back arm.
	templateArmSplit = 10
)

// The trailing hand rests on the belly, drawn over the torso. Each entry is a
// row and the columns the hand and its outline take up there.
var templateBackHand = []struct{ y, x0, x1 int }{{15, 12, 15}, {16, 11, 14}, {17, 13, 14}}

type outfitTemplate struct {
	torso, legs, feet, back cell
	arms                    [][2]cell // per grip: back arm, front arm
	weapons                 []cell    // per grip: the weapon its arms were taken from
	source                  []cell    // per grip: the scout sprite it should reassemble into
	rebuilt                 []cell
	wrong, erased           []int // per grip: pixels that differ, and body pixels the pose needs gone
}

// greyCloth drains the scout's cloth colours to grey so a piece can be
// recoloured or tinted. The brightest cloth colour becomes white, which keeps
// the shading between the darker ones.
func greyCloth(c cell) cell {
	base := 0
	for cloth := range scoutCloth {
		base = max(base, brightness(cloth))
	}
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if scoutCloth[c[y][x]] {
				v := uint8(min(255, brightness(c[y][x])*255/base))
				c[y][x] = color.NRGBA{v, v, v, 0xff}
			}
		}
	}
	return c
}

func buildTemplate(lib *library) outfitTemplate {
	si := setIndex("scout")
	p, row := lib.sets[si], sets[si].row
	t := outfitTemplate{legs: p.legs, feet: p.feet, back: p.back}

	// Take the arms off the torso. Where the leading arm was, the torso's
	// new front edge gets an outline; where the trailing hand lay on the
	// belly, cloth is painted in and the bottom edge is closed.
	torso := p.torso
	for y := templateFrontArm.y0; y <= templateFrontArm.y1; y++ {
		for x := templateFrontArm.x0; x <= templateFrontArm.x1; x++ {
			torso[y][x] = color.NRGBA{}
		}
		for x := 0; x < cellSize; x++ {
			if torso[y][x].A != 0 {
				torso[y][x] = outline
				break
			}
		}
	}
	for _, r := range templateBackHand {
		for x := r.x0; x <= r.x1; x++ {
			torso[r.y][x] = scoutBase
		}
	}
	last := templateBackHand[len(templateBackHand)-1]
	for x := last.x0; x <= last.x1; x++ {
		torso[last.y][x] = outline
	}
	t.torso = torso

	// The character with no arms: what every grip is drawn on top of.
	var armless cell
	over(&armless, p.back)
	over(&armless, p.legs)
	over(&armless, p.feet)
	over(&armless, torso)
	over(&armless, p.head)

	for _, g := range grips {
		col, weapon := 0, cell{}
		if g.weapon != "" {
			wi := weaponIndex(g.weapon)
			col, weapon = weapons[wi].col, lib.weapons[wi]
		}
		source := soldier(row, col, 0)

		// An arm pixel is anything the armed sprite has that the armless
		// character and the weapon do not account for.
		var backArm, frontArm cell
		erased := 0
		for y := 0; y < cellSize; y++ {
			for x := 0; x < cellSize; x++ {
				want := source[y][x]
				switch {
				case weapon[y][x].A != 0 || want == armless[y][x]:
				case want.A == 0:
					// Clear in the sprite: a problem only if the armless
					// character has something there.
					if armless[y][x].A != 0 {
						erased++
					}
				case x < templateArmSplit:
					frontArm[y][x] = want
				default:
					backArm[y][x] = want
				}
			}
		}

		rebuilt := armless
		over(&rebuilt, backArm)
		over(&rebuilt, weapon)
		over(&rebuilt, frontArm)

		t.arms = append(t.arms, [2]cell{backArm, frontArm})
		t.weapons = append(t.weapons, weapon)
		t.source = append(t.source, source)
		t.rebuilt = append(t.rebuilt, rebuilt)
		t.wrong = append(t.wrong, diffCount(rebuilt, source))
		t.erased = append(t.erased, erased)
	}
	return t
}

// cells lists the template's pieces in sheet order, with their names, cloth
// drained to grey.
func (t outfitTemplate) cells() ([]cell, []string) {
	cells := []cell{t.torso, t.legs, t.feet, t.back}
	names := []string{"torso\n(no arms)", "legs", "feet", "back"}
	for i, g := range grips {
		cells = append(cells, t.arms[i][0], t.arms[i][1])
		names = append(names, g.name+"\nback arm", g.name+"\nfront arm")
	}
	for i := range cells {
		cells[i] = greyCloth(cells[i])
	}
	return cells, names
}

// assembled draws the template in a grip, grey or tinted, with its weapon.
func (t outfitTemplate) assembled(lib *library, gi int, by color.NRGBA) cell {
	si := setIndex("scout")
	paint := func(c cell) cell {
		c = greyCloth(c)
		for y := 0; y < cellSize; y++ {
			for x := 0; x < cellSize; x++ {
				// The drained cloth is a grey that is neither the outline
				// nor one of the metal greys the scout is drawn with.
				if p := c[y][x]; p.A != 0 && p.R == p.G && p.G == p.B && p != outline && !scoutMetal[p] {
					c[y][x] = color.NRGBA{uint8(int(p.R) * int(by.R) / 255), uint8(int(p.G) * int(by.G) / 255), uint8(int(p.B) * int(by.B) / 255), 0xff}
				}
			}
		}
		return c
	}
	var out cell
	over(&out, paint(t.back))
	over(&out, paint(t.legs))
	over(&out, paint(t.feet))
	over(&out, paint(t.arms[gi][0]))
	// The back arm goes behind the torso, except the hand, which rests on it.
	over(&out, paint(t.torso))
	over(&out, paint(t.arms[gi][0]))
	over(&out, paint(lib.sets[si].head))
	over(&out, t.weapons[gi])
	over(&out, paint(t.arms[gi][1]))
	return out
}

// writeTemplate writes the template sheet (the art to copy and draw over) and
// a labelled guide, and reports how well the pieces reassemble.
func writeTemplate(lib *library, dir string) ([]string, error) {
	t := buildTemplate(lib)
	fmt.Println("outfit template, reassembled against the scout sprite:")
	for i, g := range grips {
		fmt.Printf("  %-12s %3d pixels differ, %3d body pixels the pose removes\n", g.name, t.wrong[i], t.erased[i])
	}

	cells, names := t.cells()
	art := newSheet(len(cells), 1)
	for i, c := range cells {
		art.put(i, 0, c)
	}
	artPath := filepath.Join(dir, "outfit_template.png")
	if err := writePNG(art.img, artPath); err != nil {
		return nil, err
	}

	guidePath := filepath.Join(dir, "outfit_template_guide.png")
	if err := writePNG(templateGuide(lib, t, cells, names), guidePath); err != nil {
		return nil, err
	}
	return []string{artPath, guidePath}, nil
}

// Guide drawing.

// The colours the assembled template is shown in: as drawn, then two tints.
var templateTints = []color.NRGBA{{0xff, 0xff, 0xff, 0xff}, {0x5a, 0xa0, 0xe6, 0xff}, {0xd9, 0x6a, 0x4a, 0xff}}

const (
	guideScale = 8
	guideGap   = 14
	guideLabel = 32
	guideTitle = 20
)

// Rows and the column every piece is lined up on.
const (
	guideChinRow  = 13 // the chin sits on this row
	guideWaistRow = 18 // torso ends, legs begin
	guideAnkleRow = 20 // legs end, feet begin
	guideChinCol  = soldierChinX
)

func templateGuide(lib *library, t outfitTemplate, cells []cell, names []string) image.Image {
	step := cellSize*guideScale + guideGap
	rowH := guideTitle + cellSize*guideScale + guideLabel
	perRow := 6
	pieceRows := (len(cells) + perRow - 1) / perRow
	width := guideGap + perRow*step
	height := guideGap + (pieceRows+len(templateTints))*rowH + 2*guideTitle + 50
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.NRGBA{0x2b, 0x2d, 0x3a, 0xff}}, image.Point{}, draw.Src)

	text := func(x, y int, s string, c color.NRGBA) {
		d := font.Drawer{Dst: img, Src: &image.Uniform{c}, Face: basicfont.Face7x13, Dot: fixed.P(x, y)}
		d.DrawString(s)
	}
	fill := func(r image.Rectangle, c color.NRGBA) { draw.Draw(img, r, &image.Uniform{c}, image.Point{}, draw.Src) }
	white, dim := color.NRGBA{0xff, 0xff, 0xff, 0xff}, color.NRGBA{0xb8, 0xbc, 0xd0, 0xff}
	lineCol := color.NRGBA{0xff, 0xc8, 0x60, 0x90}

	// put draws one cell enlarged, with the pixel grid and the guide lines.
	put := func(c cell, ox, oy int, label string) {
		size := cellSize * guideScale
		fill(image.Rect(ox, oy, ox+size, oy+size), color.NRGBA{0x46, 0x48, 0x5c, 0xff})
		for i := 1; i < cellSize; i++ {
			grid := color.NRGBA{0x50, 0x53, 0x68, 0xff}
			fill(image.Rect(ox+i*guideScale, oy, ox+i*guideScale+1, oy+size), grid)
			fill(image.Rect(ox, oy+i*guideScale, ox+size, oy+i*guideScale+1), grid)
		}
		for y := 0; y < cellSize; y++ {
			for x := 0; x < cellSize; x++ {
				if c[y][x].A != 0 {
					fill(image.Rect(ox+x*guideScale, oy+y*guideScale, ox+(x+1)*guideScale, oy+(y+1)*guideScale), c[y][x])
				}
			}
		}
		// Guide lines: under the chin, the waist, the ankle, and the chin column.
		for _, row := range []int{guideChinRow + 1, guideWaistRow, guideAnkleRow + 1} {
			draw.Draw(img, image.Rect(ox, oy+row*guideScale, ox+size, oy+row*guideScale+1), &image.Uniform{lineCol}, image.Point{}, draw.Over)
		}
		draw.Draw(img, image.Rect(ox+guideChinCol*guideScale, oy, ox+guideChinCol*guideScale+1, oy+size), &image.Uniform{lineCol}, image.Point{}, draw.Over)
		for li, line := range splitLines(label) {
			text(ox, oy+size+13+li*13, line, dim)
		}
	}

	y := guideGap
	text(guideGap, y+13, "Outfit template: the pieces, one cell each (cloth in grey, to recolour)", white)
	y += guideTitle
	for i, c := range cells {
		put(c, guideGap+(i%perRow)*step, y+(i/perRow)*rowH, names[i])
	}
	y += pieceRows * rowH

	text(guideGap, y+13, "Assembled: back arm, torso, weapon, front arm. Grey as drawn, then tinted.", white)
	y += guideTitle
	for ti, by := range templateTints {
		for gi, g := range grips {
			label := g.name
			if g.weapon != "" {
				label += "\n" + g.weapon
			}
			put(t.assembled(lib, gi, by), guideGap+gi*step, y+ti*rowH, label)
		}
	}
	y += len(templateTints) * rowH

	text(guideGap, y+13, "Guide lines: the row under the chin, the waist (torso ends), the ankle (legs end), and the chin column.", dim)
	text(guideGap, y+28, "Keep outlines #262626. Skin #ffd1a6 #fc9838 #b86e28 is recoloured to the wearer; use it for skin only.", dim)
	return img
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
