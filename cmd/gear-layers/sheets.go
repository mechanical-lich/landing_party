package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"log"
	"os"
	"path/filepath"

	"github.com/mechanical-lich/landing_party/internal/paperdoll"
)

// The sheets this tool writes are laid out for stacking with no arithmetic:
//
//   - Every piece sits in its cell on one shared frame, the soldier's: the
//     chin in column frameChinX, on row frameChinY. Pieces drawn on other
//     frames (the fantasy characters, the bare bodies) are moved to it here.
//     Outfits are moved further, so that they all stand on the same spot
//     and a torso from one meets the legs of another (see bodyShift).
//
//   - A torso has no front arm. The arm is its own piece, chosen by grip: the
//     resting arm travels with the outfit, and the arms sheet holds the arm
//     for each way of holding a weapon.
//
//   - There is one set of arms for every outfit. They hold no colour of
//     their own: their cloth is drawn in shades of red and painted in the
//     sleeve colour of whatever is worn, and their bare hands are painted
//     the same way for an outfit that is gloved.
//
//   - Arms hold no weapon either: a pixel most armours draw the same is the
//     weapon's, even where a few armours draw it a shade off.
//
//   - A cape is whole, in the back piece, and the back is its own slot: it
//     need not be the torso's. Its front, the band across the chest, is the
//     clasp piece beside it, drawn over whatever torso is worn.
//
//   - A hooded cloak is one head piece: the hood, with its cape and the band
//     across the chest in two more cells below the heads.
//
//   - A robe or dress is whole, as legs, with a gap in the hem for the shoes.
//
// A character is drawn back, back arm, feet, legs, torso, head, weapon, front
// arm. Feet go under legs so that a skirt covers the shoes but for that gap.
const (
	frameChinX = soldierChinX
	frameChinY = wornChinY
)

// Columns of a body's row and of an outfit's row.
const (
	bodyHead = iota
	bodyTorso
	bodyLegs
	bodyFeet
)

const (
	colTorso = iota
	colLegs
	colFeet
	colBack
	colArm   // the resting front arm, drawn when nothing is held
	colClasp // the front of the back piece: a cape's band across the chest
	outfitCols
)

const headsPerRow = 8

// Texture names of the sheets, as data/assets.json lists them.
const (
	texBodies  = "colonist_bodies"
	texHeads   = "colonist_heads"
	texOutfits = "colonist_outfits"
	texArms    = "colonist_arms"
	texItems   = "colonist_items"
)

// Where the game keeps its own copies, which this tool must not write.
const (
	gameSheetDir    = "assets/entities"
	gameManifestDir = "data"
)

// windowColour marks the face window on the heads sheet: where a head piece
// was drawn with a face, that area is painted this colour, and the game
// shows the wearer's own face there instead.
var windowColour = color.NRGBA{0xff, 0x00, 0xff, 0xff}

// A grip is a way of holding a weapon, and so an arm pose. The existing
// weapons were each drawn in their own pose, so there is nearly a grip per
// weapon; weapons drawn to share a pose can share a grip.
type gripDef struct {
	name    string
	weapons []string // the first is the one the arms are taken from
}

var gripDefs = []gripDef{
	{"rifle", []string{"rifle"}},
	{"shotgun", []string{"shotgun"}},
	{"pistol", []string{"pistol"}},
	{"knife", []string{"knife"}},
	{"launcher", []string{"rocket_launcher"}},
	{"flamethrower", []string{"flamethrower"}},
	{"autorifle", []string{"autorifle"}},
	{"shield", []string{"pistol_shield"}},
	{"flag", []string{"pistol_flag_red", "pistol_flag_blue"}},
	{"sword", []string{"energy_sword", "laser_sword"}},
}

// The front arm of every armour hangs in this box of the soldier frame.
var armourFrontArm = rect{0, 12, 6, 17}

// sharedArmsFrom is the armour whose arms, drained to grey, every outfit
// without arms of its own borrows.
const sharedArmsFrom = "scout"

func rgb(c color.NRGBA) [3]uint8 { return [3]uint8{c.R, c.G, c.B} }

// withWindow returns a head piece with its face window painted in.
func withWindow(name string, headgear, face cell) cell {
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if headgear[y][x] == windowColour {
				log.Fatalf("head %q already uses the window colour", name)
			}
			if face[y][x].A != 0 {
				headgear[y][x] = windowColour
			}
		}
	}
	return headgear
}

// sheet is an image being filled cell by cell.
type sheet struct {
	img *image.NRGBA
}

func newSheet(cols, rows int) sheet {
	return sheet{image.NewNRGBA(image.Rect(0, 0, cols*cellSize, rows*cellSize))}
}

func (s sheet) put(cx, cy int, c cell) {
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			s.img.SetNRGBA(cx*cellSize+x, cy*cellSize+y, c[y][x])
		}
	}
}

func (s sheet) pixels() *paperdoll.Pixels {
	b := s.img.Bounds()
	return &paperdoll.Pixels{W: b.Dx(), H: b.Dy(), Pix: s.img.Pix}
}

// The rows of a torso beside the jaw: the shoulders and the line under the
// chin.
const neckTop, neckBottom = 11, 15

// closedNeck fills in a torso where its head used to sit. A torso was drawn
// around its own head: there is a notch in it for the jaw. Now that outfits
// are moved across to stand on one spot, the head is no longer over that
// notch, and it showed as a gap between the head and the shoulder. The notch
// is filled with the cloth beside it, and the outline the torso shared with
// its head, round the jaw, is dropped, since the head brings its own.
func closedNeck(torso cell, m mask, shift int) cell {
	cloth := func(c color.NRGBA) bool { return c.A != 0 && c != outline && !isSkin(c) }
	out := torso
	for y := neckTop; y <= neckBottom; y++ {
		// Drop the shared outline first, then see what cloth is left.
		for x := 0; x < cellSize; x++ {
			if m[y][x]&head != 0 {
				out[y][x] = color.NRGBA{}
			}
		}
		left, right := -1, -1
		for x := 0; x < cellSize; x++ {
			if out[y][x].A != 0 {
				if left < 0 {
					left = x
				}
				right = x
			}
		}
		if left < 0 {
			continue
		}
		for x := max(left-shift, 0); x <= right; x++ {
			if out[y][x].A != 0 || m[y][x]&head == 0 {
				continue
			}
			// The nearest cloth in the row, looking towards the back first.
			fill := color.NRGBA{}
			for d := 1; d < cellSize && fill.A == 0; d++ {
				if x+d < cellSize && cloth(torso[y][x+d]) {
					fill = torso[y][x+d]
				} else if x-d >= 0 && cloth(torso[y][x-d]) {
					fill = torso[y][x-d]
				}
			}
			out[y][x] = fill
		}
	}
	return out
}

// bodyShift is how far right an outfit's body is moved, after its chin is
// lined up, so that every outfit stands on the same spot. The sheets pose
// their figures differently: against the armour, the fantasy characters and
// the civilians stand three pixels to the left of their own heads, and the
// crew one. Lined up by the chin alone, a torso from one and legs from
// another did not meet. Heads stay lined up by the chin.
func bodyShift(s set) int {
	switch {
	case s.armour():
		return 0
	case s.hips:
		return 1
	}
	return 3
}

// framed moves a piece from the frame it was drawn on to the shared one, and
// counts any pixels pushed off the cell.
func framed(c cell, chinX, chinY int, lost *int) cell {
	dx, dy := frameChinX-chinX, frameChinY-chinY
	if dx == 0 && dy == 0 {
		return c
	}
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if c[y][x].A == 0 {
				continue
			}
			if nx, ny := x+dx, y+dy; nx < 0 || ny < 0 || nx >= cellSize || ny >= cellSize {
				*lost++
			}
		}
	}
	return shift(c, dx, dy)
}

// armourArms cuts an armour's arms from the source sprites. The torso loses
// the box its front arm hangs in; then the arm for a pose is whatever that
// pose's sprite has which the armless character and the weapon do not. rest
// is the arm with nothing held, arms the arm per grip, and leftover the body
// pixels, per grip, that a pose leaves clear and stacking cannot remove.
//
// An armour's trailing hand rests on its belly and is left as part of its
// torso, which its own arms are drawn to suit. bothHands takes that hand off
// too, so the arms carry both: that is what another outfit needs to borrow.
func armourArms(lib *library, si int, bothHands bool) (torso, rest cell, arms []cell, leftover []int) {
	s, p := sets[si], lib.sets[si]
	torso = p.torso
	for y := armourFrontArm.y0; y <= armourFrontArm.y1; y++ {
		for x := armourFrontArm.x0; x <= armourFrontArm.x1; x++ {
			torso[y][x] = color.NRGBA{}
		}
	}
	if bothHands {
		for _, r := range templateBackHand {
			for x := r.x0; x <= r.x1; x++ {
				torso[r.y][x] = color.NRGBA{}
			}
		}
	}
	var armless cell
	over(&armless, p.back)
	over(&armless, p.legs)
	over(&armless, p.feet)
	over(&armless, torso)
	over(&armless, p.face)
	over(&armless, p.head)

	pose := func(col int, weapon cell) (arm cell, left int) {
		source := soldier(s.row, col, 0)
		for y := 0; y < cellSize; y++ {
			for x := 0; x < cellSize; x++ {
				want := source[y][x]
				switch {
				case weapon[y][x].A != 0 || want == armless[y][x]:
				case want.A == 0:
					if armless[y][x].A != 0 {
						left++
					}
				default:
					arm[y][x] = want
				}
			}
		}
		return arm, left
	}
	rest, _ = pose(0, cell{})
	for _, g := range gripDefs {
		wi := weaponIndex(g.weapons[0])
		arm, left := pose(weapons[wi].col, lib.weapons[wi])
		arms = append(arms, arm)
		leftover = append(leftover, left)
	}
	return torso, rest, arms, leftover
}

// A trailing hand is a small patch of skin to the back of the torso: at most
// this many pixels. More than that is a bare chest, which is left alone.
const trailingHandMax = 8

// withoutTrailingHand takes an outfit's trailing hand, the one resting on its
// belly or hip, off its torso and adds it to the resting arm. While a weapon
// is held the shared arms bring both hands, so the outfit's own must go.
// Cloth is painted where the hand was, along with any outline that only
// separated the hand from the cloth around it.
func withoutTrailingHand(torso cell, rest *cell, chinX int, cloth color.NRGBA) cell {
	type pt struct{ x, y int }
	var hand []pt
	for y := 12; y <= 18; y++ {
		for x := chinX + 4; x < cellSize; x++ {
			if isSkin(torso[y][x]) {
				hand = append(hand, pt{x, y})
			}
		}
	}
	if len(hand) == 0 || len(hand) > trailingHandMax {
		return torso
	}
	out := torso
	inside := func(x, y int) bool { return x >= 0 && y >= 0 && x < cellSize && y < cellSize }
	for _, h := range hand {
		rest[h.y][h.x] = torso[h.y][h.x]
		out[h.y][h.x] = cloth
		for _, d := range []pt{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			x, y := h.x+d.x, h.y+d.y
			if !inside(x, y) || torso[y][x] != outline {
				continue
			}
			// An outline on the torso's own edge stays.
			edge := false
			for _, e := range []pt{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				if nx, ny := x+e.x, y+e.y; !inside(nx, ny) || torso[ny][nx].A == 0 {
					edge = true
				}
			}
			if !edge {
				rest[y][x] = outline
				out[y][x] = cloth
			}
		}
	}
	return out
}

func opaqueCount(c cell) int {
	n := 0
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if c[y][x].A != 0 {
				n++
			}
		}
	}
	return n
}

// touches reports whether any of the pixels around x, y satisfies is.
// corners says whether the diagonal neighbours count.
func touches(x, y int, corners bool, is func(x, y int) bool) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if (dx == 0 && dy == 0) || (!corners && dx != 0 && dy != 0) {
				continue
			}
			if nx, ny := x+dx, y+dy; nx >= 0 && ny >= 0 && nx < cellSize && ny < cellSize && is(nx, ny) {
				return true
			}
		}
	}
	return false
}

// wholeCape gathers a cape into the back piece. The masks put only the part
// of a cape below the belt there, and leave the part over the shoulder with
// the torso, which cuts the cape in two. Behind the trailing shoulder a torso
// holds only that hand and what hangs on the back, so everything there that
// is not skin joins the back piece. The outline goes with it; an outline the
// cape shares with the torso stays in both.
func wholeCape(torso, back cell, chinX int) (cell, cell) {
	if opaqueCount(back) == 0 {
		return torso, back
	}
	behind := chinX + 6
	cape := func(x, y int) bool {
		c := torso[y][x]
		return x >= behind && c.A != 0 && c != outline && !isSkin(c)
	}
	body := func(x, y int) bool {
		c := torso[y][x]
		return c.A != 0 && c != outline && !cape(x, y)
	}
	out := torso
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			switch {
			case cape(x, y):
				back[y][x] = torso[y][x]
				out[y][x] = color.NRGBA{}
			case torso[y][x] == outline && touches(x, y, true, cape):
				back[y][x] = outline
				if !touches(x, y, false, body) {
					out[y][x] = color.NRGBA{}
				}
			}
		}
	}
	return out, back
}

// cloaks are the hooded outfits. A hood is the top of a cloak: the cape down
// the back and the band across the chest are the same garment, so they go
// with the hood as one head piece, not with the torso. The cleric is not one:
// that is a hat, with a cape that is the outfit's own back piece.
var cloaks = map[string]bool{
	"hood": true, "ranger": true, "ranger teal": true, "mage red": true, "mage lilac": true,
	"shaman": true, "wolf hood": true, "nomad": true, "nomad pale": true,
}

// The rows of a torso a cloak's band can cross: the shoulders and upper
// chest. Below that a pixel in the cloak's colour is taken for the tunic.
const claspTop, claspBottom = 11, 14

// withoutClasp takes the cloak's band off a torso: the pixels across the
// shoulders and upper chest in the colours of the hood or cape. The outline
// goes with it; an outline it shares with the tunic stays in both.
func withoutClasp(torso, hood, cape cell, chinX int) (cell, cell) {
	cloth := map[color.NRGBA]bool{}
	for _, piece := range []cell{hood, cape} {
		for y := 0; y < cellSize; y++ {
			for x := 0; x < cellSize; x++ {
				if c := piece[y][x]; c.A != 0 && c != outline && !isSkin(c) {
					cloth[c] = true
				}
			}
		}
	}
	band := func(x, y int) bool { return y >= claspTop && y <= claspBottom && cloth[torso[y][x]] }
	tunic := func(x, y int) bool {
		c := torso[y][x]
		return c.A != 0 && c != outline && !band(x, y)
	}
	var clasp cell
	out := torso
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			switch {
			case band(x, y):
				clasp[y][x] = torso[y][x]
				out[y][x] = color.NRGBA{}
			case torso[y][x] == outline && touches(x, y, true, band):
				clasp[y][x] = outline
				if !touches(x, y, false, tunic) {
					out[y][x] = color.NRGBA{}
				}
			}
		}
	}
	return out, clasp
}

// A dress or robe hangs past the ankle: its cloth carries on into the rows
// the masks give to the feet, so the "feet" piece is really the hem with the
// shoes in it. This many hem pixels in those rows makes it one.
const skirtMin = 6

// wholeSkirt makes a robe or dress one piece. All its cloth becomes legs,
// down to the hem; only the shoes, with their outline, stay as feet. That
// leaves a gap in the hem where the shoes were, and since legs are drawn over
// feet, whatever shoes are worn show through it.
func wholeSkirt(legs, feet cell) (cell, cell) {
	const ankle = guideAnkleRow + 1 // the first row that is feet alone
	cloth := map[color.NRGBA]bool{}
	for y := 0; y < ankle; y++ {
		for x := 0; x < cellSize; x++ {
			if c := legs[y][x]; c.A != 0 && c != outline && !isSkin(c) {
				cloth[c] = true
			}
		}
	}
	hem := func(x, y int) bool { return y >= ankle && cloth[feet[y][x]] }
	n := 0
	for y := ankle; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if hem(x, y) {
				n++
			}
		}
	}
	if n < skirtMin {
		return legs, feet
	}
	shoe := func(x, y int) bool {
		c := feet[y][x]
		return y >= ankle && c.A != 0 && c != outline && !cloth[c]
	}
	out := feet
	for y := ankle; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			c := feet[y][x]
			if c.A == 0 || shoe(x, y) || (c == outline && touches(x, y, true, shoe)) {
				continue
			}
			legs[y][x] = c
			out[y][x] = color.NRGBA{}
		}
	}
	// The row the two pieces share above the ankle is all skirt now.
	for y := 0; y < ankle; y++ {
		for x := 0; x < cellSize; x++ {
			out[y][x] = color.NRGBA{}
		}
	}
	return legs, out
}

func isRace(name string) bool {
	for _, r := range races {
		if r.name == name {
			return true
		}
	}
	return false
}

// gloved reports whether an outfit covers the hands: its resting arm shows
// no skin. The shared arms are drawn bare-handed, and the game paints their
// hands in the sleeve colour for an outfit like that.
func gloved(rest cell) bool {
	drawn := false
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if rest[y][x].A != 0 {
				drawn = true
				if isSkin(rest[y][x]) {
					return false
				}
			}
		}
	}
	return drawn
}

// A drainable pixel is cloth: it will be repainted in a sleeve colour.
type drainable struct {
	arm   cell
	cloth [cellSize][cellSize]bool
}

// gripCloth picks out one grip's arm from each armour of a drawing, and finds
// its cloth. The armours are the same drawing in different colours, so a pixel
// they colour differently is cloth, and one they all colour the same (a
// visor, a strap, an outline) is fixed. With only one armour to go by, all
// but outline and skin is taken for cloth.
func gripCloth(each [][]cell, gi int) drainable {
	d := drainable{arm: each[0][gi]}
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			c := d.arm[y][x]
			if c.A == 0 || c == outline || isSkin(c) {
				continue
			}
			d.cloth[y][x] = len(each) == 1
			for _, other := range each[1:] {
				if other[gi][y][x] != c {
					d.cloth[y][x] = true
				}
			}
		}
	}
	return d
}

// drained takes the colour out of an arm. Its cloth becomes shades of pure
// red, full red where it was the outfit's sleeve colour: the game reads red
// as "sleeve" and paints the wearer's sleeve colour at that brightness. Red
// is used because arms also hold skin, outline and fixed details, which stay
// as they are.
func drained(d drainable, sleeve color.NRGBA) cell {
	base := max(brightness(sleeve), 1)
	arm := d.arm
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if d.cloth[y][x] {
				v := uint8(min(255, max(brightness(arm[y][x])*255/base, 48)))
				arm[y][x] = color.NRGBA{v, 0, 0, 0xff}
			}
		}
	}
	return arm
}

// writeSheets writes the five sheets into dir, and the manifest.
func writeSheets(lib *library, dir, manifestPath string) ([]string, error) {
	m := paperdoll.Manifest{CellSize: cellSize, Window: rgb(windowColour),
		Bodies: map[string]paperdoll.Body{}, Heads: map[string]paperdoll.Head{},
		Torsos: map[string]paperdoll.Torso{}, Legs: map[string]paperdoll.Piece{}, Feet: map[string]paperdoll.Piece{},
		Backs: map[string]paperdoll.Piece{}, Presets: map[string]paperdoll.Preset{},
		Weapons: map[string]paperdoll.Weapon{}}
	m.Sheets = paperdoll.Sheets{Bodies: texBodies, Heads: texHeads, Outfits: texOutfits, Arms: texArms, Items: texItems}
	m.BodyColumns = paperdoll.BodyColumns{Head: bodyHead, Torso: bodyTorso, Legs: bodyLegs, Feet: bodyFeet}
	m.OutfitColumns = paperdoll.OutfitColumns{Torso: colTorso, Legs: colLegs, Feet: colFeet, Back: colBack, Arm: colArm, Clasp: colClasp}
	lost := 0

	// Bodies were drawn with the chin a column right of the soldier's, and
	// the head a row higher.
	bodies := newSheet(4, len(lib.nudes))
	for i, p := range lib.nudes {
		bodies.put(bodyHead, i, framed(p.head, nudeChinX, nudeChinY, &lost))
		bodies.put(bodyTorso, i, framed(p.torso, nudeChinX, frameChinY, &lost))
		bodies.put(bodyLegs, i, framed(p.legs, nudeChinX, frameChinY, &lost))
		bodies.put(bodyFeet, i, framed(p.feet, nudeChinX, frameChinY, &lost))
		skin := lib.skins[i]
		m.Bodies[lib.bodyNames[i]] = paperdoll.Body{Row: i, Kind: lib.bodyKinds[i],
			Skin: [3][3]uint8{rgb(skin[0]), rgb(skin[1]), rgb(skin[2])}}
	}

	// A set whose head became a body has no head piece.
	headCount, outfitCount := 0, 0
	for i, s := range sets {
		if !lib.isBody[i] {
			headCount++
		}
		if !s.headOnly {
			outfitCount++
		}
	}
	// Heads fill a grid; below it each cloak has a row for the rest of the
	// garment: its cape, then its clasp.
	headRows := (headCount + headsPerRow - 1) / headsPerRow
	cloakCount := 0
	for _, s := range sets {
		if cloaks[s.name] {
			cloakCount++
		}
	}
	heads := newSheet(headsPerRow, headRows+cloakCount)
	cloakRow := headRows
	outfits := newSheet(outfitCols, outfitCount)

	// There is one set of arms, for every outfit: the scout's, with both
	// hands and no colour of its own. Each grip has two cells: the back arm,
	// drawn behind the torso, and the front arm, drawn over the weapon. Arms
	// cut from finished sprites are all front.
	//
	// The scout is one of several armours that are the same drawing in
	// different colours; comparing them tells its cloth from fixed detail.
	arms := newSheet(2*len(gripDefs), 1)
	shared := setIndex(sharedArmsFrom)
	var each [][]cell
	first := -1
	for si, s := range sets {
		if s.armour() && s.mask == sets[shared].mask {
			if first < 0 {
				first = si
			}
			_, _, both, _ := armourArms(lib, si, true)
			each = append(each, both)
		}
	}
	for gi := range gripDefs {
		arms.put(2*gi+1, 0, drained(gripCloth(each, gi), lib.sleeve[first]))
	}

	var clipped []string // outfits that lost pixels off the edge of their cells
	row, headAt := 0, 0
	for si, p := range lib.sets {
		s := sets[si]
		if !lib.isBody[si] {
			hc, hr := headAt%headsPerRow, headAt/headsPerRow
			heads.put(hc, hr, framed(withWindow(s.name, p.head, p.face), s.chinX, frameChinY, &lost))
			m.Heads[s.name] = paperdoll.Head{Row: hr, Col: hc, Kind: s.kind(), Ornament: len(s.ornament) > 0, Scalp: s.scalp}
			headAt++
		}
		if s.headOnly {
			continue
		}
		lostBefore := lost
		// Each set is split into pieces of its own name on its own row, and
		// a preset that puts them back together.
		o := paperdoll.Torso{Row: row, Kind: s.kind(), Arm: row, Sleeve: rgb(lib.sleeve[si])}
		piece := paperdoll.Piece{Row: row, Kind: s.kind()}
		preset := paperdoll.Preset{Kind: s.kind(), Torso: s.name, Legs: s.name, Feet: s.name}
		// Where this outfit's body goes on the frame: by its chin, then
		// across to stand where the armour stands.
		bodyX := s.chinX - bodyShift(s)
		torso, rest := p.torso, cell{}
		if !s.armour() {
			torso = closedNeck(torso, s.mask, bodyShift(s))
		}
		legsPiece, feetPiece, backPiece := p.legs, p.feet, p.back
		if !s.armour() {
			torso, backPiece = wholeCape(torso, backPiece, s.chinX)
			legsPiece, feetPiece = wholeSkirt(legsPiece, feetPiece)
		}
		if s.armour() {
			// Its second hand stays on its torso: it rests where the shared
			// arms put theirs, so they cover it.
			torso, rest, _, _ = armourArms(lib, si, false)
		} else {
			// Its resting hand and forearm become its arm piece.
			hand := lib.hand[si]
			for y := 0; y < cellSize; y++ {
				for x := 0; x < cellSize; x++ {
					if hand[y][x].A != 0 {
						rest[y][x] = torso[y][x]
						torso[y][x] = color.NRGBA{}
					}
				}
			}
			torso = withoutTrailingHand(torso, &rest, s.chinX, lib.sleeve[si])
		}
		// An alien's uniform is drawn with the alien's own hands, which
		// are not gloves.
		o.Gloved = gloved(rest) && !isRace(s.name)
		if cloaks[s.name] {
			// The hood takes the rest of the cloak with it: the cape, and
			// the band of it that crosses the chest.
			var clasp cell
			torso, clasp = withoutClasp(torso, p.head, backPiece, s.chinX)
			heads.put(0, cloakRow, framed(backPiece, bodyX, frameChinY, &lost))
			heads.put(1, cloakRow, framed(clasp, bodyX, frameChinY, &lost))
			h := m.Heads[s.name]
			h.Cape, h.Clasp = &paperdoll.Cell{Col: 0, Row: cloakRow}, &paperdoll.Cell{Col: 1, Row: cloakRow}
			m.Heads[s.name] = h
			backPiece = cell{}
			cloakRow++
		}
		// A cape has a front: the band of it that crosses the chest. It
		// goes with the cape, not the torso it was drawn on.
		var clasp cell
		if !s.armour() && opaqueCount(backPiece) > 0 {
			torso, clasp = withoutClasp(torso, cell{}, backPiece, s.chinX)
		}
		outfits.put(colClasp, row, framed(clasp, bodyX, frameChinY, &lost))
		outfits.put(colTorso, row, framed(torso, bodyX, frameChinY, &lost))
		if opaqueCount(backPiece) > 0 {
			m.Backs[s.name] = piece
			preset.Back = s.name
		}
		outfits.put(colLegs, row, framed(legsPiece, bodyX, frameChinY, &lost))
		outfits.put(colFeet, row, framed(feetPiece, bodyX, frameChinY, &lost))
		outfits.put(colBack, row, framed(backPiece, bodyX, frameChinY, &lost))
		outfits.put(colArm, row, framed(rest, bodyX, frameChinY, &lost))
		if lost > lostBefore {
			clipped = append(clipped, fmt.Sprintf("%s %d", s.name, lost-lostBefore))
		}
		m.Torsos[s.name], m.Legs[s.name], m.Feet[s.name] = o, piece, piece
		if _, ok := m.Heads[s.name]; ok {
			preset.Head = s.name
		}
		m.Presets[s.name] = preset
		row++
	}
	if lost > 0 {
		fmt.Printf("moving pieces to the shared frame pushed %d pixels off their cells: %v\n", lost, clipped)
	}

	items := newSheet(len(lib.weapons), 1)
	for gi, g := range gripDefs {
		m.Grips = append(m.Grips, g.name)
		for _, name := range g.weapons {
			wi := weaponIndex(name)
			items.put(wi, 0, lib.weapons[wi])
			m.Weapons[name] = paperdoll.Weapon{Col: wi, Grip: gi}
		}
	}
	if len(m.Weapons) != len(weapons) {
		return nil, fmt.Errorf("%d weapons have a grip, of %d", len(m.Weapons), len(weapons))
	}

	checkStacking(lib, &m, paperdoll.SheetPixels{Bodies: bodies.pixels(), Heads: heads.pixels(),
		Outfits: outfits.pixels(), Arms: arms.pixels(), Items: items.pixels()})

	var written []string
	for _, out := range []struct {
		name string
		s    sheet
	}{{texBodies, bodies}, {texHeads, heads}, {texOutfits, outfits}, {texArms, arms}, {texItems, items}} {
		path := filepath.Join(dir, out.name+".png")
		if err := writePNG(out.s.img, path); err != nil {
			return nil, err
		}
		written = append(written, path)
	}
	data, err := json.MarshalIndent(m, "", "    ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(manifestPath, append(data, '\n'), 0o644); err != nil {
		return nil, err
	}
	return append(written, manifestPath), nil
}

// checkStacking draws every armour with every weapon through the game's own
// compositor, from the sheets just made, and reports how far each is from the
// sprite it was cut from.
func checkStacking(lib *library, m *paperdoll.Manifest, sheets paperdoll.SheetPixels) {
	fmt.Println("stacked by the game's compositor against the source sprites (pixels that differ):")
	exact, total := 0, 0
	for _, s := range sets {
		if !s.armour() {
			continue
		}
		var off []string
		for wi := -1; wi < len(weapons); wi++ {
			name, col := "", 0
			if wi >= 0 {
				name, col = weapons[wi].name, weapons[wi].col
			}
			got := m.Compose(sheets, paperdoll.Look{Body: "man", Head: s.name, Torso: s.name, Legs: s.name, Feet: s.name, Weapon: name})
			source := soldier(s.row, col, 0)
			wrong := 0
			for y := 0; y < cellSize; y++ {
				for x := 0; x < cellSize; x++ {
					want := source[y][x]
					have := got.At(x, y)
					if want.A == 0 && have[3] == 0 {
						continue
					}
					if want.R != have[0] || want.G != have[1] || want.B != have[2] || want.A != have[3] {
						wrong++
					}
				}
			}
			total++
			if wrong == 0 {
				exact++
			} else {
				if name == "" {
					name = "unarmed"
				}
				off = append(off, fmt.Sprintf("%s %d", name, wrong))
			}
		}
		if len(off) > 0 {
			fmt.Printf("  %-16s %v\n", s.name, off)
		}
	}
	fmt.Printf("  %d of %d armour and weapon combinations are exact\n", exact, total)
}
