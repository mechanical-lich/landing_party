// gear-layers pulls finished character sprites on the entity sheets apart
// into paper-doll layers: bodies, headgear, outfits and weapons.
//
//	go run ./cmd/gear-layers
//
// It is a one-time splitter, run once for each batch of finished sprites. Its
// output is a starting point: the game's own sheets (assets/entities/
// colonist_*.png and data/colonist_layers.json) are maintained by hand after
// the split, and new art is drawn already separated. So this tool never
// writes them. It writes into art/gear_layers/extracted:
//
//	colonist_bodies.png   bare bodies: head, torso, legs, feet
//	colonist_heads.png    headgear; magenta marks the face window
//	colonist_outfits.png  torso (no front arm), legs, feet, back, resting arm
//	colonist_arms.png     the arm for each grip: a shared row, then armour's own
//	colonist_items.png    weapons
//	colonist_layers.json  where each piece sits on its sheet
//
// Every piece is placed in its cell on one shared frame (see sheets.go), so
// the game stacks them with no offsets.
//
// Pieces wanted in the game are copied across by hand, with their manifest
// entries. It also writes three previews under art/gear_layers, which show
// the pieces put back together and mixed: preview.png (scifi armour),
// preview_fantasy.png and preview_modern.png.
//
// A character drawn bare-headed is a person, not headgear: their hair and
// face become a body, on the bare torso of the matching build and skin. So do
// the aliens. Only real headgear (helmets, hoods, hats, crowns) is a head
// piece.
//
// Most head pieces cover the head: a helmet, a hood or a head of hair replaces
// the wearer's hair. A crown, tiara or cap is an ornament instead: only the
// ornament is kept, and it sits on the wearer's own hair.
//
// A head piece never brings a face: where the source character's face was is
// a window, and the body's own face shows through it. So an open helmet, a
// hood or a head of hair keeps the wearer's face, and a closed helmet hides it.
//
// A character is drawn back, legs, feet, torso, head, arms, weapon. Armour has
// its own arms for each weapon; any other torso borrows a generic arm, tinted
// to its sleeve, and hides its own resting hand while it holds one. A worn
// piece replaces the body piece for that slot, and the back piece (a cape)
// comes with the torso. The second walk frame is not stored: it is the first
// one with everything above the feet moved down a pixel.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const cellSize = 24

// Where things sit on the scifi sheet, in cells.
const (
	soldierRows   = 14 // rows 0-13 share the weapon columns
	weaponColStep = 2  // each weapon is two frames wide
	nudeRow       = 38
	nudeFirstCol  = 24
)

// The column the chin sits in differs by a pixel between drawings. A head is
// slid sideways by the difference so the face lands on the neck it is put on.
const (
	soldierChinX = 8
	nudeChinX    = 9
	fantasyChinX = 9
)

// The row the chin sits on. The bare bodies' faces are drawn a pixel higher
// than everyone else's, so a body's face is dropped a row to sit in the face
// window of a head piece.
const (
	nudeChinY = 12
	wornChinY = 13
)

type cell [cellSize][cellSize]color.NRGBA

// Region bits a mask pixel can belong to. Outline pixels shared by two pieces
// are put in both so neither loses its edge when worn alone.
const (
	head = 1 << iota
	torso
	legs
	feet
	back
)

type mask [cellSize][cellSize]uint8

// parseMask builds a mask from one run-length string per row, e.g. "18H6T".
// H head, T torso, L legs, F feet, K back, B head+torso, W torso+legs,
// A legs+feet, X left out.
func parseMask(rows []string) mask {
	if len(rows) != cellSize {
		log.Fatalf("mask has %d rows, want %d", len(rows), cellSize)
	}
	bits := map[byte]uint8{'H': head, 'T': torso, 'L': legs, 'F': feet, 'K': back,
		'B': head | torso, 'W': torso | legs, 'A': legs | feet, 'X': 0}
	var m mask
	for y, row := range rows {
		x, n := 0, 0
		for i := 0; i < len(row); i++ {
			c := row[i]
			if c >= '0' && c <= '9' {
				n = n*10 + int(c-'0')
				continue
			}
			b, ok := bits[c]
			if !ok {
				log.Fatalf("mask row %d: unknown region %q", y, c)
			}
			for ; n > 0; n-- {
				if x >= cellSize {
					log.Fatalf("mask row %d is wider than %d", y, cellSize)
				}
				m[y][x] = b
				x++
			}
		}
		if x != cellSize {
			log.Fatalf("mask row %d covers %d px, want %d", y, x, cellSize)
		}
	}
	return m
}

func repeatRows(s string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = s
	}
	return out
}

func joinRows(parts ...[]string) []string {
	var out []string
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Scifi armour masks. Each armour drawing needs its own, because the packs,
// helmets and shoulders sit in different places. Rows on the sheet come in
// pairs that are the same drawing in different colours, so a mask usually
// serves two sets. All of them cut the head from the torso along the same
// chin line as the nude bodies, which is what lets pieces from different
// drawings sit together.

// lowerBody is rows 15-23 of the scifi masks: hands and hips, legs, then the
// boots, whose top edge on row 20 belongs to the legs as well.
// waist is row 18, where the outline under the leading hand belongs to both.
func lowerBody(waist string) []string {
	return joinRows(repeatRows("24T", 3), []string{waist, "24L", "24A"}, repeatRows("24F", 3))
}

// packMask fits scout, marine, tactical and stealth: a rounded helmet with a
// backpack and an antenna behind it.
var packMask = parseMask(joinRows(
	repeatRows("24H", 5),
	[]string{
		"21H3T",       // 5: antenna tip, past the helmet scope
		"20H4T",       // 6
		"19H5T",       // 7
		"19H5T",       // 8
		"18H1B5T",     // 9
		"17H1B6T",     // 10
		"15H1B8T",     // 11
		"13H1B10T",    // 12
		"7T1B4H1B11T", // 13: chin between the arm and the shoulder
		"8T4B12T",     // 14: line under the chin
	},
	lowerBody("13L4W7L"),
))

// suitMask fits enviro and heat_resistant: a bubble helmet with a tall tank
// on the back.
var suitMask = parseMask(joinRows(
	repeatRows("24H", 3),
	[]string{
		"16H1B7T",     // 3: top of the tank
		"17H1B6T",     // 4
		"17H1B6T",     // 5
		"18H1B5T",     // 6
		"18H1B5T",     // 7
		"18H1B5T",     // 8
		"18H1B5T",     // 9
		"17H7T",       // 10
		"15H1B8T",     // 11
		"14H1B9T",     // 12
		"7T1B4H1B11T", // 13
		"9T3B12T",     // 14
	},
	lowerBody("13L4W7L"),
))

// hornMask fits heavy and super_heavy: a horned helmet with a tusk in front
// and a spiked shoulder behind.
var hornMask = parseMask(joinRows(
	repeatRows("24H", 5),
	[]string{
		"19H5T",       // 5: shoulder spike
		"18H6T",       // 6
		"16H8T",       // 7
		"14H1B9T",     // 8
		"15H4B5T",     // 9: helmet and shoulder share this outline
		"7T1B7H1B8T",  // 10: arm starts in front of the jaw
		"7T1B6H1B9T",  // 11
		"8T1B3H1B11T", // 12
		"8T1B3H1B11T", // 13
		"9T3B12T",     // 14
	},
	lowerBody("13L5W6L"),
))

// visorMask fits radiation and super_radiation: a visored helmet with a hose
// running from the back of it down to the shoulder.
var visorMask = parseMask(joinRows(
	repeatRows("24H", 9),
	[]string{
		"15H4B5H",     // 9: shoulder outline, hose behind it
		"15H1B8T",     // 10: the hose meets the shoulder
		"7T1B6H1B9T",  // 11
		"8T1B3H1B11T", // 12
		"8T1B3H1B11T", // 13
		"9T3B12T",     // 14
	},
	lowerBody("13L5W6L"),
))

// soldierMask fits the plain soldier on the sheet's top row: an open helmet
// that shows the face, a small pack and a short antenna.
var soldierMask = parseMask(joinRows(
	repeatRows("24H", 3),
	[]string{
		"19H5T",       // 3: antenna tip
		"18H6T",       // 4
		"17H1B6T",     // 5
		"17H1B6T",     // 6
		"24H",         // 7
		"24H",         // 8
		"24H",         // 9
		"17H1B6T",     // 10
		"15H1B8T",     // 11
		"6T1B6H1B10T", // 12
		"7T1B4H1B11T", // 13
		"8T4B12T",     // 14
	},
	lowerBody("13L4W7L"),
))

// The alien races and the bare-headed soldiers stand on that same soldier
// body, so only their heads are new. These masks cut the head; the body they
// leave is not used.

// alienRows is a head mask over the soldier body: rows 0-9 shared, then the
// jaw rows 10-14, which differ by race.
func alienRows(upper []string, jaw ...string) mask {
	return parseMask(joinRows(upper, jaw, lowerBody("13L4W7L")))
}

// antennaUpper is rows 0-9 where the soldier's antenna rises behind the head.
var antennaUpper = joinRows(repeatRows("24H", 7), []string{"19H5T", "18H6T", "17H7T"})

var (
	// crestMask: a human-shaped face with pointed ears.
	crestMask = alienRows(antennaUpper, "16H1B7T", "15H1B8T", "6T1B6H1B10T", "7T1B4H1B11T", "8T4B12T")
	// finMask: a long reptile jaw that reaches down past the shoulder.
	finMask = alienRows(antennaUpper, "16H1B7T", "15H1B8T", "5T1B8H1B9T", "5T1B7H1B10T", "5T7B12T")
	// tendrilMask: a wide face with two tendrils hanging under the chin.
	tendrilMask = alienRows(antennaUpper, "16H1B7T", "15H1B8T", "5T1B7H1B10T", "4T1B7H1B11T", "7T1B1H1B1H1B12T")
	// Bare human soldiers, with a bulkier pack behind the head.
	gingerMask = alienRows(joinRows(repeatRows("24H", 8), []string{"17H7T", "16H1B7T"}),
		"14H1B9T", "15H1B8T", "6T1B6H1B10T", "7T1B4H1B11T", "8T4B12T")
	blondMask = alienRows(joinRows(repeatRows("24H", 8), []string{"17H1B6T", "17H1B6T"}),
		"17H1B6T", "15H1B8T", "6T1B6H1B10T", "7T1B4H1B11T", "8T4B12T")
)

// withoutKnife leaves out the knife the second race on each row is holding;
// those races have no unarmed pose, and the knife pose is the one that leaves
// the head clear.
func withoutKnife(m mask) mask {
	for y := 5; y <= 13; y++ {
		for x := 0; x <= 4; x++ {
			m[y][x] = 0
		}
	}
	return m
}

func alienHead(name string, col, row int, m mask) set {
	return set{name: name, col: col, row: row, mask: m, chinX: soldierChinX, alien: true, headOnly: true, solid: true}
}

// soldierHair is a bare human head: hair that takes the wearer's face.
func soldierHair(name string, col, row int, m mask) set {
	return set{name: name, col: col, row: row, mask: m, chinX: soldierChinX, alien: true, headOnly: true}
}

// The second race on each alien row starts at column 18; its knife pose is
// three poses in.
const secondRaceKnife = 24

var alienHeads = []set{
	alienHead("red crest", 0, 21, crestMask),
	alienHead("white crest", secondRaceKnife, 21, withoutKnife(crestMask)),
	alienHead("blue fin", 0, 22, finMask),
	alienHead("green fin", secondRaceKnife, 22, withoutKnife(finMask)),
	alienHead("orange alien", 0, 23, tendrilMask),
	alienHead("magenta alien", secondRaceKnife, 23, withoutKnife(tendrilMask)),
	soldierHair("soldier ginger", 0, 2, gingerMask),
	soldierHair("soldier blond", 0, 3, blondMask),
}

// A race is an alien body: the bare man recoloured to the race's skin, under
// the head of the set of the same name.
type race struct {
	name string
	skin [3]color.NRGBA
}

// The human skin ramp, lightest first. A body's skin is given as what each
// of these becomes.
var humanSkin = [3]color.NRGBA{{0xff, 0xd1, 0xa6, 0xff}, {0xfc, 0x98, 0x38, 0xff}, {0xb8, 0x6e, 0x28, 0xff}}

var darkSkin = [3]color.NRGBA{{0xfc, 0x98, 0x38, 0xff}, {0xb8, 0x6e, 0x28, 0xff}, {0x87, 0x51, 0x1e, 0xff}}

func hex(v uint32) color.NRGBA { return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff} }

var races = []race{
	{"red crest", humanSkin},
	{"white crest", [3]color.NRGBA{hex(0x3cbcfc), hex(0x528dba), hex(0x345f80)}},
	{"blue fin", [3]color.NRGBA{hex(0x3cbcfc), hex(0x3e84c6), hex(0x2f6496)}},
	{"green fin", [3]color.NRGBA{hex(0x77c763), hex(0x517a46), hex(0x3f5e36)}},
	{"orange alien", humanSkin},
	{"magenta alien", [3]color.NRGBA{hex(0xffa6fb), hex(0xd141ca), hex(0x9e3199)}},
	// The crew's aliens.
	{"alien blue", [3]color.NRGBA{hex(0xb8dcff), hex(0x7fb7eb), hex(0x5a8fc0)}},
	{"alien ridged", [3]color.NRGBA{hex(0xc26546), hex(0x944d35), hex(0x693626)}},
	{"alien tan", darkSkin},
	{"alien tan 2", darkSkin},
}

// people are the characters drawn bare-headed. Each becomes a human body:
// their own head on the bare man or woman, light or dark as they were drawn.
var people = []struct {
	name  string
	woman bool
}{
	{"peasant", false}, {"maiden", true}, {"monk", false}, {"monk plum", false},
	{"barbarian", false}, {"butcher", false}, {"villager", false}, {"villager f", true},
	{"labourer", false}, {"priestess", true}, {"priest", false},
	{"crew brown", true}, {"crew ginger", false}, {"crew grey", false}, {"crew white", false},
	{"crew dark", false}, {"crew bald", false}, {"crew black", false}, {"crew red", true},
	{"granny", true}, {"vicar", false}, {"duellist", true}, {"lady", true}, {"girl", true}, {"old man", false},
	{"soldier ginger", false}, {"soldier blond", false},
}

// rampTo maps the human skin ramp onto a body's skin; nil when it is the same.
func rampTo(skin [3]color.NRGBA) map[color.NRGBA]color.NRGBA {
	if skin == humanSkin {
		return nil
	}
	m := map[color.NRGBA]color.NRGBA{}
	for i, c := range humanSkin {
		m[c] = skin[i]
	}
	return m
}

// nudeMask fits all four nude sprites.
var nudeMask = parseMask(joinRows(
	repeatRows("24H", 11),
	[]string{
		"14H1B2T1B6H", // 11: shoulder, with long hair behind it
		"8T1B4H1B10T", // 12
		"9T4B11T",     // 13: line under the chin
	},
	repeatRows("24T", 4),
	[]string{"6T18L", "24L", "24L", "24A"}, // 18: trailing hand hangs past the hip
	repeatRows("24F", 2),
))

// Fantasy masks. The fantasy humans are each drawn once, but on one body
// template, so they share a base mask. A character then needs only the rows
// where it differs, plus the boxes its weapon sits in, which are left out.

// rect is a box of pixels, edges included.
type rect struct{ x0, y0, x1, y1 int }

var fantasyRows = joinRows(
	repeatRows("24H", 12),
	[]string{
		"7T1B6H1B9T",  // 12: shoulders either side of the jaw
		"8T1B4H1B10T", // 13
		"9T4B11T",     // 14: line under the chin
		"24T",         // 15
		"24T",         // 16
		"16W8K",       // 17: belt belongs to tunic and legs; cape behind
	},
	[]string{"16L8K", "16L8K", "16A8K"}, // hem, then the boot tops
	repeatRows("16F8K", 3),
)

// fantasyMask is the shared template with some rows replaced and the weapon
// boxes left out.
func fantasyMask(rows map[int]string, drop ...rect) mask {
	all := append([]string(nil), fantasyRows...)
	for y, row := range rows {
		all[y] = row
	}
	m := parseMask(all)
	for _, r := range drop {
		for y := r.y0; y <= r.y1; y++ {
			for x := r.x0; x <= r.x1; x++ {
				m[y][x] = 0
			}
		}
	}
	return m
}

// Rows 17 and 18 for characters whose trailing hand hangs below the belt.
var lowHand = map[int]string{17: "14W4T6K", 18: "16L2T6K"}

// A set is one outfit cut into pieces.
type set struct {
	name     string
	fantasy  bool // which sheet it is on
	col, row int  // cell of its first frame
	mask     mask
	chinX    int
	headOnly bool         // torso and legs are hidden behind a shield or bow
	auto     *fantasyChar // mask is worked out from the sprite when it loads
	modern   bool         // a crew member or civilian on the scifi sheet
	scalp    bool         // bald: the whole head is skin, not just the face
	hips     bool         // stands with the hands at the hips, like the bare bodies
	alien    bool         // an alien or bare soldier head from the scifi sheet's later rows
	// ornament lists the colours of a crown, tiara or cap that sits on the
	// wearer's own head. Only those pixels are kept; the hair it was drawn
	// with is dropped, and the wearer's hair shows instead.
	ornament []color.NRGBA
	// solid marks a whole head, such as an alien's: its face is its own, so
	// no window is cut for the wearer's face.
	solid bool
}

// armour reports whether the set is one of the scifi armour rows, which are
// the only ones with weapon columns.
func (s set) armour() bool { return !s.fantasy && !s.modern && !s.alien }

// kind names the group a set is previewed with.
func (s set) kind() string {
	switch {
	case s.fantasy:
		return "fantasy"
	case s.modern:
		return "modern"
	case s.alien:
		return "alien"
	}
	return "scifi"
}

func scifiSet(name string, row int, m mask) set {
	return set{name: name, row: row, mask: m, chinX: soldierChinX}
}

func fantasySet(name string, col, row int, m mask) set {
	return set{name: name, fantasy: true, col: col, row: row, mask: m, chinX: fantasyChinX}
}

// The ten armour rows the colonist blueprint maps, in its order, then a test
// batch from the fantasy sheet.
var sets = []set{
	scifiSet("scout", 4, packMask),
	scifiSet("marine", 5, packMask),
	scifiSet("tactical", 6, packMask),
	scifiSet("stealth", 7, packMask),
	scifiSet("enviro", 8, suitMask),
	scifiSet("heat_resistant", 9, suitMask),
	scifiSet("heavy", 10, hornMask),
	scifiSet("super_heavy", 11, hornMask),
	scifiSet("radiation", 12, visorMask),
	scifiSet("super_radiation", 13, visorMask),
	scifiSet("trooper", 0, soldierMask), // "soldier" is a civilian in the modern set

	fantasySet("bandit", 0, 2, fantasyMask(nil, rect{0, 6, 5, 13})), // dagger
	fantasySet("hood", 1, 2, fantasyMask(nil)),
	fantasySet("peasant", 2, 2, fantasyMask(nil)),
	fantasySet("maiden", 3, 2, fantasyMask(map[int]string{12: "7T1B6H1B3T6H"})), // hair tip past the shoulder
	fantasySet("hat", 4, 2, fantasyMask(lowHand, rect{0, 8, 4, 11})),            // pipe
	fantasySet("guard", 12, 2, fantasyMask(nil, // spear, keeping the hand on it
		rect{0, 0, 5, 11}, rect{0, 12, 4, 13}, rect{0, 17, 4, 23})),
	fantasySet("viking", 6, 0, fantasyMask(map[int]string{ // fur mantle starts beside the helmet
		9: "18H6T", 10: "19H5T", 11: "16H8T", 17: lowHand[17], 18: lowHand[18],
	}, rect{0, 7, 3, 7}, rect{0, 8, 5, 13}, rect{0, 16, 5, 19})), // axe
	{name: "knight", fantasy: true, col: 14, row: 2, chinX: fantasyChinX, headOnly: true,
		mask: parseMask(joinRows(
			repeatRows("6X18H", 11),
			[]string{"6X10H8X", "7X7H10X", "8X5H11X", "9X3H12X"},
			repeatRows("24X", 9),
		))},
}

// fantasyChar is a fantasy character whose mask is the shared template plus
// whatever the sprite itself shows: a weapon in the leading hand is found and
// left out, and a low trailing hand is spotted. The fields correct the cases
// that gets wrong.
type fantasyChar struct {
	name     string
	col, row int
	headOnly bool
	rows     map[int]string // template rows to replace
	keep     []rect         // boxes wrongly taken for weapon
	drop     []rect         // more boxes to leave out
	manual   bool           // rows is the whole mask; do not look for a weapon
	chinX    int            // chin column, when the body is not the usual build
	modern   bool           // on the scifi sheet
	scalp    bool           // bald: the whole head is skin, not just the face
	hips     bool           // stands with the hands at the hips, like the bare bodies
	// ornament lists the colours of a crown, tiara or cap that sits on the
	// wearer's own head. Only those pixels are kept; the hair it was drawn
	// with is dropped, and the wearer's hair shows instead.
	ornament []color.NRGBA
	// solid marks a whole head, such as an alien's: its face is its own, so
	// no window is cut for the wearer's face.
	solid bool
}

// The leading hand, which stays when the weapon it holds is left out.
const handTop, handBottom = 14, 16

// leadingRun is the first run of pixels in a row. apart says it stops by
// column limit, short of the body, with a gap after it, which is how a held
// weapon looks.
func leadingRun(c cell, y, limit int) (end int, apart bool) {
	x := 0
	for x < cellSize && c[y][x].A == 0 {
		x++
	}
	if x == cellSize {
		return -1, false
	}
	for x < cellSize && c[y][x].A != 0 {
		x++
	}
	end = x - 1
	return end, end <= limit && (x == cellSize || c[y][x].A == 0)
}

// weaponEdge finds the column a held weapon reaches to, from the rows where
// it stands apart from the body. It takes the most common edge, so a spear's
// crosspiece does not widen it.
func weaponEdge(c cell, limit int) (edge int, found bool) {
	var votes [cellSize]int
	for y := 0; y < cellSize; y++ {
		if y >= handTop-1 && y <= handBottom {
			continue
		}
		if end, apart := leadingRun(c, y, limit); apart {
			votes[end]++
		}
	}
	best, rows := 0, 0
	for x, n := range votes {
		rows += n
		if n > best {
			edge, best = x, n
		}
	}
	return edge, rows >= 2
}

var skinBase = color.NRGBA{0xfc, 0x98, 0x38, 0xff}

// shiftMask moves a mask dx pixels right, repeating its first column.
func shiftMask(m mask, dx int) mask {
	if dx == 0 {
		return m
	}
	var out mask
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			out[y][x] = m[y][min(max(x-dx, 0), cellSize-1)]
		}
	}
	return out
}

func (fc *fantasyChar) mask(c cell) mask {
	// Some characters stand a pixel or two further right; the template and
	// everything measured against it moves with them.
	dx := 0
	if fc.chinX != 0 && !fc.manual {
		dx = fc.chinX - fantasyChinX
	}
	rows := map[int]string{}
	if !fc.manual && (c[17][15+dx] == skinBase || c[17][16+dx] == skinBase) {
		rows[17], rows[18] = lowHand[17], lowHand[18]
	}
	for y, r := range fc.rows {
		rows[y] = r
	}
	plain := shiftMask(fantasyMask(rows), dx)
	m := plain
	if edge, found := weaponEdge(c, 5+dx); found && !fc.manual {
		for y := 0; y < cellSize; y++ {
			if y >= handTop && y <= handBottom {
				continue
			}
			end, apart := leadingRun(c, y, 5+dx)
			if !apart {
				end = edge // the weapon touches the body here
			}
			for x := 0; x <= end; x++ {
				m[y][x] = 0
			}
		}
	}
	for _, r := range fc.keep {
		for y := r.y0; y <= r.y1; y++ {
			for x := r.x0; x <= r.x1; x++ {
				m[y][x] = plain[y][x]
			}
		}
	}
	for _, r := range fc.drop {
		for y := r.y0; y <= r.y1; y++ {
			for x := r.x0; x <= r.x1; x++ {
				m[y][x] = 0
			}
		}
	}
	return m
}

// wholeMask turns a full list of mask rows into the map fantasyChar takes.
func wholeMask(parts ...[]string) map[int]string {
	rows := map[int]string{}
	for y, r := range joinRows(parts...) {
		rows[y] = r
	}
	return rows
}

// The staff carriers lean the staff across the body, so its foot stands in
// front of the leading boot where the gap test cannot see it.
var (
	shamanStaff = []rect{{0, 17, 6, 23}}
	monkStaff   = []rect{{0, 12, 5, 12}, {0, 13, 4, 13}, {0, 17, 6, 18}}
)

// The barbarian and the butcher are a broader build, drawn further right.
var (
	barbarianRows = wholeMask(
		repeatRows("8X16H", 12),
		[]string{"7X3T1B6H1B6T", "5X6T1B4H1B7T", "5X7T4B8T", "5X19T", "5X19T", "9X15W"},
		[]string{"8X16L", "8X16L", "8X16A"},
		repeatRows("8X16F", 3),
	)
	butcherRows = wholeMask(
		repeatRows("8X16H", 12),
		[]string{"6X3T1B6H1B7T", "4X6T1B4H1B8T", "4X7T4B9T", "4X20T", "4X20T", "8X16W"},
		[]string{"8X16L", "8X16L", "8X16A"},
		repeatRows("8X16F", 3),
	)
)

// The rangers hold a dagger flat against the hood, with no gap to find it by.
var rangerDagger = []rect{{0, 6, 5, 11}, {0, 12, 4, 13}}

// The rest of the humans on the fantasy sheet, left to right, row by row.
// The two archers are missing: the drawn bow and arrow cross the face, so
// there is no clean head, torso or legs to take.
var fantasyChars = []fantasyChar{
	{name: "knight blue", col: 0, row: 0, headOnly: true},
	{name: "ranger", col: 1, row: 0, drop: rangerDagger},
	{name: "mage red", col: 3, row: 0},
	{name: "cleric", col: 4, row: 0},
	{name: "shaman", col: 5, row: 0, drop: shamanStaff},
	{name: "monk", col: 7, row: 0, drop: monkStaff},
	{name: "paladin", col: 8, row: 0, headOnly: true},
	{name: "knight red", col: 9, row: 0, headOnly: true},
	{name: "ranger teal", col: 10, row: 0, drop: rangerDagger},
	{name: "mage lilac", col: 12, row: 0},
	{name: "witch", col: 13, row: 0},
	{name: "wolf hood", col: 14, row: 0, drop: shamanStaff},
	{name: "raider", col: 15, row: 0},
	{name: "monk plum", col: 16, row: 0, drop: monkStaff},
	{name: "templar", col: 17, row: 0, headOnly: true},

	{name: "barbarian", col: 5, row: 2, manual: true, rows: barbarianRows, chinX: 12, scalp: true},
	{name: "butcher", col: 6, row: 2, manual: true, rows: butcherRows, chinX: 11},
	{name: "priest", col: 7, row: 2},
	{name: "wizard", col: 8, row: 2},
	{name: "queen", col: 9, row: 2, ornament: crown},
	{name: "prince", col: 10, row: 2, ornament: tiara},
	{name: "princess", col: 11, row: 2, ornament: tiara},
	{name: "guard f", col: 13, row: 2},
	{name: "guard blue", col: 15, row: 2},
	{name: "guard blu f", col: 16, row: 2},
	{name: "knight blu2", col: 17, row: 2, headOnly: true},

	{name: "nomad", col: 0, row: 4},
	{name: "nomad pale", col: 1, row: 4},
	{name: "villager", col: 2, row: 4},
	{name: "villager f", col: 3, row: 4},
	{name: "merchant", col: 4, row: 4, ornament: fez},
	{name: "labourer", col: 5, row: 4},
	{name: "turban", col: 6, row: 4},
	{name: "priestess", col: 7, row: 4},
	{name: "pharaoh", col: 8, row: 4},
	{name: "elder", col: 9, row: 4},
	{name: "noble", col: 10, row: 4, ornament: tiara},
	{name: "sun hat", col: 11, row: 4},
	{name: "hoplite", col: 12, row: 4},
	{name: "hoplite f", col: 13, row: 4},
	{name: "hoplite helm", col: 14, row: 4, headOnly: true},
	{name: "amazon", col: 15, row: 4},
	{name: "amazon f", col: 16, row: 4},
	{name: "amazon helm", col: 17, row: 4, headOnly: true},
}

// The uniformed crew near the bottom of the scifi sheet are one body with
// twelve heads, each drawn in a red, a blue and a yellow shirt. They stand
// like the nude bodies, hands at the hips, with nothing held.
var crewRows = wholeMask(
	repeatRows("24H", 12),
	[]string{
		"14H1B2T1B6H", // 12: shoulder, with long hair behind it
		"8T1B4H1B10T", // 13
		"9T4B11T",     // 14: line under the chin
	},
	repeatRows("24T", 4),
	[]string{"24W", "24L", "24A"}, // 19: belt, then trousers down to the boot tops
	repeatRows("24F", 2),
)

// crewRowsWith is crewRows with some rows replaced.
func crewRowsWith(rows map[int]string) map[int]string {
	out := map[int]string{}
	for y, r := range crewRows {
		out[y] = r
	}
	for y, r := range rows {
		out[y] = r
	}
	return out
}

const (
	crewRow1, crewRow2 = 33, 35
	civilianRow        = 38
	shirtBlue          = 2 // columns past a head's first, which is red
	shirtYellow        = 4
)

func crew(name string, col, row int) fantasyChar {
	return fantasyChar{name: name, col: col, row: row, modern: true, manual: true, hips: true, rows: crewRows, chinX: nudeChinX}
}

// wholeHead marks an alien whose head is used whole, face and all.
func wholeHead(fc fantasyChar) fantasyChar {
	fc.scalp, fc.solid = true, true
	return fc
}

// bald marks a character whose head above the face is bare skin too.
func bald(fc fantasyChar) fantasyChar {
	fc.scalp = true
	return fc
}

// civilian is drawn on the fantasy body template, chinX saying how far right.
func civilian(name string, col, chinX int, fc fantasyChar) fantasyChar {
	fc.name, fc.col, fc.row, fc.chinX, fc.modern = name, col, civilianRow, chinX, true
	return fc
}

var modernChars = []fantasyChar{
	// Each head brings a shirt; the first three cover the three colours.
	crew("crew brown", 0, crewRow1),
	crew("crew ginger", 6+shirtBlue, crewRow1),
	crew("crew grey", 12+shirtYellow, crewRow1),
	crew("crew white", 18, crewRow1),
	crew("crew dark", 24, crewRow1),
	bald(crew("crew bald", 30, crewRow1)),
	crew("alien blue", 0, crewRow2),
	crew("crew black", 6, crewRow2),
	wholeHead(crew("alien ridged", 12, crewRow2)), // the ridged brow is skin
	crew("crew red", 18, crewRow2),
	wholeHead(crew("alien tan", 24, crewRow2)),
	wholeHead(crew("alien tan 2", 30, crewRow2)),

	civilian("cowboy", 0, 10, fantasyChar{keep: []rect{{0, 1, 8, 10}}}), // hat brim curls clear of the crown
	civilian("police", 2, 11, fantasyChar{}),
	civilian("nun", 4, 10, fantasyChar{drop: []rect{{0, 9, 5, 13}, {6, 11, 6, 11}}}), // cross held against the veil
	civilian("detective", 6, 10, fantasyChar{}),
	civilian("granny", 8, 9, fantasyChar{}),
	civilian("professor", 10, 10, fantasyChar{}),
	civilian("soldier", 12, 11, fantasyChar{}),
	civilian("vicar", 14, 11, fantasyChar{drop: []rect{{0, 10, 7, 11}}}), // arms of the cross
	civilian("duellist", 16, 9, fantasyChar{drop: monkStaff}),
	{name: "lady", col: 18, row: civilianRow, modern: true, manual: true, hips: true, rows: crewRows, chinX: nudeChinX},
	{name: "girl", col: 20, row: civilianRow, modern: true, manual: true, hips: true, chinX: nudeChinX,
		rows: crewRowsWith(map[int]string{13: "8T1B4H1B4T6H"})}, // ponytail past the shoulder
	civilian("old man", 22, 11, fantasyChar{scalp: true}),
}

func init() {
	sets = append(sets, alienHeads...)
	defer func() {
		// Heads and outfits are looked up by set name, so each must be its own.
		seen := map[string]bool{}
		for _, s := range sets {
			if seen[s.name] {
				log.Fatalf("two sets are called %q", s.name)
			}
			seen[s.name] = true
		}
	}()
	for _, list := range [][]fantasyChar{fantasyChars, modernChars} {
		for i := range list {
			fc := &list[i]
			chinX := fantasyChinX
			if fc.chinX != 0 {
				chinX = fc.chinX
			}
			sets = append(sets, set{name: fc.name, fantasy: !fc.modern, modern: fc.modern, col: fc.col, row: fc.row,
				chinX: chinX, headOnly: fc.headOnly, auto: fc, scalp: fc.scalp, hips: fc.hips, ornament: fc.ornament, solid: fc.solid})
		}
	}
}

type weapon struct {
	name string
	col  int // weapon column, as in EquipmentAppearance.WeaponColumns
}

// Named as the game's weapon items name their look (Weapon.Display).
var weapons = []weapon{
	{"rifle", 1},
	{"shotgun", 2},
	{"pistol", 3},
	{"knife", 4},
	{"rocket_launcher", 5},
	{"flamethrower", 6},
	{"autorifle", 7},
	{"pistol_shield", 8},
	{"pistol_flag_red", 9},
	{"pistol_flag_blue", 10},
	{"energy_sword", 11},
	{"laser_sword", 12},
}

var nudeNames = []string{"woman", "man", "woman dark", "man dark"}

// Skin is a three-shade ramp. Outfits are drawn light-skinned, so
// dark-skinned wearers get those pixels moved one step down the ramp.
var skinToDark = map[color.NRGBA]color.NRGBA{
	{0xff, 0xd1, 0xa6, 0xff}: {0xfc, 0x98, 0x38, 0xff},
	{0xfc, 0x98, 0x38, 0xff}: {0xb8, 0x6e, 0x28, 0xff},
	{0xb8, 0x6e, 0x28, 0xff}: {0x87, 0x51, 0x1e, 0xff},
}

func darkSkinned(nude int) bool { return nude >= 2 }

func setIndex(name string) int {
	for i, s := range sets {
		if s.name == name {
			return i
		}
	}
	log.Fatalf("no set %q", name)
	return -1
}

// Some fantasy characters are drawn dark-skinned, a step down the same ramp.
// Their pieces are stored light like the rest, so one piece can go on any
// body.
var (
	skinShade   = color.NRGBA{0xb8, 0x6e, 0x28, 0xff}
	skinToLight = map[color.NRGBA]color.NRGBA{
		{0x78, 0x48, 0x1a, 0xff}: skinShade,
		{0x87, 0x51, 0x1e, 0xff}: skinShade,
		skinShade:                skinBase,
		skinBase:                 {0xff, 0xd1, 0xa6, 0xff},
	}
)

// drawnDark reports whether a sprite's face is mostly the shade colour, which
// on a light face only edges the base colour.
func drawnDark(c cell) bool {
	shade, base := 0, 0
	for y := 5; y <= 13; y++ {
		for x := 6; x <= 15; x++ {
			switch c[y][x] {
			case skinShade:
				shade++
			case skinBase:
				base++
			}
		}
	}
	return shade > base
}

var scifiSheet, fantasySheet image.Image

func grab(sheet image.Image, cx, cy int) cell {
	var c cell
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			c[y][x] = color.NRGBAModel.Convert(sheet.At(cx*cellSize+x, cy*cellSize+y)).(color.NRGBA)
		}
	}
	return c
}

// soldier returns frame f of a scifi soldier row holding the weapon in column w.
func soldier(row, w, f int) cell { return grab(scifiSheet, w*weaponColStep+f, row) }

// original returns a set's first frame as drawn on its sheet.
func (s set) original() cell {
	if s.fantasy {
		return grab(fantasySheet, s.col, s.row)
	}
	return grab(scifiSheet, s.col, s.row)
}

// parts are the pieces of one outfit. head is the headgear or hair alone; face
// is the source character's face, cut out of it.
type parts struct{ head, face, torso, legs, feet, back cell }

// split cuts a sprite into its pieces.
func split(c cell, m mask) parts {
	var p parts
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			px := c[y][x]
			if px.A == 0 {
				continue
			}
			if m[y][x]&head != 0 {
				p.head[y][x] = px
			}
			if m[y][x]&torso != 0 {
				p.torso[y][x] = px
			}
			if m[y][x]&legs != 0 {
				p.legs[y][x] = px
			}
			if m[y][x]&feet != 0 {
				p.feet[y][x] = px
			}
			if m[y][x]&back != 0 {
				p.back[y][x] = px
			}
		}
	}
	return p
}

// over draws top onto base.
func over(base *cell, top cell) {
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if top[y][x].A != 0 {
				base[y][x] = top[y][x]
			}
		}
	}
}

func recolour(c cell, m map[color.NRGBA]color.NRGBA) cell {
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if to, ok := m[c[y][x]]; ok {
				c[y][x] = to
			}
		}
	}
	return c
}

// Hair and cloth are often drawn in the same colours as skin. On a head only
// the face is taken for skin, a box measured from the chin, unless the
// character is bald. Below the chin line everything in those colours is.
const (
	faceLeft, faceRight = -2, 6 // columns either side of the chin column
	faceTop, faceBottom = 6, 14
)

func (s set) faceAt(x, y int) bool {
	return s.scalp || (y >= faceTop && y <= faceBottom && x >= s.chinX+faceLeft && x <= s.chinX+faceRight)
}

// recolourFace recolours the skin of a head piece.
func (s set) recolourFace(c cell, m map[color.NRGBA]color.NRGBA) cell {
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if to, ok := m[c[y][x]]; ok && s.faceAt(x, y) {
				c[y][x] = to
			}
		}
	}
	return c
}

// recolourSkin recolours the skin of a whole sprite: the face on the pixels
// that belong only to the head, everything elsewhere.
func (s set) recolourSkin(c cell, m map[color.NRGBA]color.NRGBA) cell {
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			to, ok := m[c[y][x]]
			if !ok {
				continue
			}
			if s.mask[y][x] == head && !s.faceAt(x, y) {
				continue
			}
			c[y][x] = to
		}
	}
	return c
}

// Ornament colours.
var (
	gold      = color.NRGBA{0xea, 0xff, 0x00, 0xff}
	gemRed    = color.NRGBA{0xcf, 0x32, 0x32, 0xff}
	gemBright = color.NRGBA{0xff, 0x3d, 0x3d, 0xff}
	fezRed    = color.NRGBA{0xba, 0x1a, 0x1a, 0xff}
	fezBright = color.NRGBA{0xff, 0x00, 0x00, 0xff}

	crown = []color.NRGBA{gold, gemRed, gemBright}
	tiara = []color.NRGBA{gold}
	fez   = []color.NRGBA{fezRed, fezBright}
)

// ornamentOnly keeps the pixels of a head piece in the ornament's colours,
// and the outline pixels that touch them.
func ornamentOnly(headPiece cell, colours []color.NRGBA) cell {
	is := func(x, y int) bool {
		if x < 0 || y < 0 || x >= cellSize || y >= cellSize {
			return false
		}
		for _, c := range colours {
			if headPiece[y][x] == c {
				return true
			}
		}
		return false
	}
	var out cell
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			switch {
			case is(x, y):
				out[y][x] = headPiece[y][x]
			case headPiece[y][x] == outline:
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if is(x+dx, y+dy) {
							out[y][x] = outline
						}
					}
				}
			}
		}
	}
	return out
}

// splitFace cuts the face out of a head piece. On each row of the face box
// the face runs from the first skin pixel to the last, which takes the eyes
// and mouth between them with it. Beards, scarves and visors hold no skin, so
// they stay with the headgear.
func (s set) splitFace(headPiece cell) (headgear, face cell) {
	headgear = headPiece
	for y := faceTop; y <= faceBottom; y++ {
		first, last := -1, -1
		for x := max(s.chinX+faceLeft, 0); x <= min(s.chinX+faceRight, cellSize-1); x++ {
			if isSkin(headPiece[y][x]) {
				if first < 0 {
					first = x
				}
				last = x
			}
		}
		for x := first; first >= 0 && x <= last; x++ {
			face[y][x] = headPiece[y][x]
			headgear[y][x] = color.NRGBA{}
		}
	}
	return headgear, face
}

// shift moves a piece dx pixels sideways and dy down.
func shift(c cell, dx, dy int) cell {
	if dx == 0 && dy == 0 {
		return c
	}
	var out cell
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if sx, sy := x-dx, y-dy; sx >= 0 && sx < cellSize && sy >= 0 && sy < cellSize {
				out[y][x] = c[sy][sx]
			}
		}
	}
	return out
}

// slide moves a piece dx pixels sideways.
func slide(c cell, dx int) cell {
	if dx == 0 {
		return c
	}
	var out cell
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if sx := x - dx; sx >= 0 && sx < cellSize {
				out[y][x] = c[y][sx]
			}
		}
	}
	return out
}

// bounce makes the second walk frame: everything above the feet drops a pixel.
func bounce(c cell) cell {
	var out cell
	for y := 1; y <= cellSize-3; y++ {
		out[y] = c[y-1]
	}
	out[cellSize-2] = c[cellSize-2]
	out[cellSize-1] = c[cellSize-1]
	return out
}

func diffCount(a, b cell) int {
	n := 0
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if a[y][x] != b[y][x] && (a[y][x].A != 0 || b[y][x].A != 0) {
				n++
			}
		}
	}
	return n
}

// weaponMajority is how many of the soldier rows must draw a pixel the same
// for it to be taken as the weapon's. The sheet is not consistent: a knife or
// a flag pole is a shade different on a few armours. Those few are overruled,
// so there is one weapon and the arms hold only arm.
const weaponMajority = 9

// splitWeapon separates what a weapon column adds to the unarmed sprite into
// the weapon itself and the sleeves. A pixel is weapon if most soldier rows
// draw it in the same colour, and that colour is not skin; what is left
// changes with the armour, so it is sleeve. The heavier weapons change the
// pose, so some of the unarmed body has to go before the sleeves are drawn:
// erase marks those pixels. arms and erase are indexed by sheet row.
func splitWeapon(col int) (weaponPx cell, arms, erase [soldierRows]cell) {
	var unarmed, armed [soldierRows]cell
	for r := 0; r < soldierRows; r++ {
		unarmed[r] = soldier(r, 0, 0)
		armed[r] = soldier(r, col, 0)
	}
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			changed := 0
			count := map[color.NRGBA]int{}
			for r := 0; r < soldierRows; r++ {
				if armed[r][y][x] != unarmed[r][y][x] {
					changed++
					if armed[r][y][x].A != 0 {
						count[armed[r][y][x]]++
					}
				}
				if unarmed[r][y][x].A != 0 && armed[r][y][x].A == 0 {
					erase[r][y][x] = color.NRGBA{0xff, 0xff, 0xff, 0xff}
				}
			}
			if changed == 0 {
				continue
			}
			var common color.NRGBA
			most := 0
			for c, n := range count {
				if n > most {
					common, most = c, n
				}
			}
			if most >= weaponMajority && !isSkin(common) {
				weaponPx[y][x] = common
				continue
			}
			for r := 0; r < soldierRows; r++ {
				if armed[r][y][x] != unarmed[r][y][x] {
					arms[r][y][x] = armed[r][y][x]
				}
			}
		}
	}
	return
}

// Generic arms. Only the scifi armour is drawn holding each weapon. Every
// other torso borrows one arm per weapon, taken from the scout's sleeves with
// the armour colour drained out so it can be tinted to whatever is worn.

// genericFrom is the armour row the generic arms are taken from.
const genericFrom = 4 // scout

// The scout's cloth colours; the lightest stands for a sleeve's base colour.
var (
	scoutCloth = map[color.NRGBA]bool{
		{0x50, 0x7d, 0x45, 0xff}: true, {0x6c, 0xa8, 0x5d, 0xff}: true, {0x36, 0x54, 0x2e, 0xff}: true,
		{0xb8, 0x96, 0x00, 0xff}: true, {0xd9, 0xbb, 0x36, 0xff}: true, {0x88, 0x70, 0x00, 0xff}: true,
	}
	scoutBase = color.NRGBA{0x50, 0x7d, 0x45, 0xff}
)

type genericArm struct {
	cloth cell // grey, to be tinted with the torso's sleeve colour
	plain cell // skin and metal, drawn as they are
	erase cell // body pixels the pose removes
}

func brightness(c color.NRGBA) int { return (int(c.R)*299 + int(c.G)*587 + int(c.B)*114) / 1000 }

// scoutHand is where the scout's leading hand and wrist sit. A knife or a
// sword is held in that hand without moving it, so it is not among the
// pixels the weapon changes; the generic arm takes it anyway, because the
// torso borrowing the arm has its own hand hidden.
var scoutHand = rect{0, 13, 7, 17}

// makeGenericArm builds the generic arm for one weapon from the scout's
// sleeves, what the pose erases, and the scout holding it.
func makeGenericArm(sleeves, erase, armed cell) genericArm {
	g := genericArm{erase: erase}
	base := brightness(scoutBase)
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			c := sleeves[y][x]
			if c.A == 0 && y >= scoutHand.y0 && y <= scoutHand.y1 && x <= scoutHand.x1 {
				c = armed[y][x]
			}
			switch {
			case c.A == 0:
			case scoutCloth[c]:
				v := uint8(min(255, brightness(c)*255/base))
				g.cloth[y][x] = color.NRGBA{v, v, v, 0xff}
			default:
				g.plain[y][x] = c
			}
		}
	}
	return g
}

// tint multiplies a grey piece by a colour.
func tint(c cell, by color.NRGBA) cell {
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if p := c[y][x]; p.A != 0 {
				c[y][x] = color.NRGBA{uint8(int(p.R) * int(by.R) / 255), uint8(int(p.G) * int(by.G) / 255), uint8(int(p.B) * int(by.B) / 255), 0xff}
			}
		}
	}
	return c
}

// rub clears the pixels of c that mask marks.
func rub(c *cell, mask cell) {
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if mask[y][x].A != 0 {
				c[y][x] = color.NRGBA{}
			}
		}
	}
}

// handBox is where a torso's own leading hand and forearm sit, or false for
// the armour, which is drawn holding each weapon already.
func (s set) handBox() (rect, bool) {
	switch {
	case s.armour() || s.headOnly:
		return rect{}, false
	case s.hips:
		return rect{0, 15, 6, 18}, true
	}
	return rect{0, handTop - 1, s.chinX - 4, handBottom}, true
}

var (
	outline   = color.NRGBA{0x26, 0x26, 0x26, 0xff}
	white     = color.NRGBA{0xff, 0xff, 0xff, 0xff}
	plainGrey = color.NRGBA{0xb4, 0xb4, 0xb4, 0xff}
)

func isSkin(c color.NRGBA) bool {
	_, dark := skinToLight[c]
	_, light := skinToDark[c]
	return dark || light
}

// sleeveColour picks the colour to tint the generic arm for a torso: the
// commonest cloth colour around its shoulder and upper arm, else anywhere on
// it.
func (s set) sleeveColour(torso cell) color.NRGBA {
	commonest := func(x0, y0, x1, y1 int) (color.NRGBA, bool) {
		count := map[color.NRGBA]int{}
		for y := y0; y <= y1; y++ {
			for x := max(x0, 0); x <= min(x1, cellSize-1); x++ {
				c := torso[y][x]
				if c.A != 0 && c != outline && !isSkin(c) && brightness(c) > 50 {
					count[c]++
				}
			}
		}
		var best color.NRGBA
		n := 0
		for c, k := range count {
			if k > n || (k == n && brightness(c) > brightness(best)) {
				best, n = c, k
			}
		}
		return best, n > 0
	}
	if c, ok := commonest(s.chinX-7, 12, s.chinX-1, 17); ok {
		return c
	}
	if c, ok := commonest(0, 0, cellSize-1, cellSize-1); ok {
		return c
	}
	return plainGrey
}

type library struct {
	nudes     []parts                       // the bare bodies, then the races
	bodyNames []string                      // their names
	skins     [][3]color.NRGBA              // each body's skin ramp
	ramps     []map[color.NRGBA]color.NRGBA // human skin to that body's; nil when the same
	bodyKinds []string                      // human or alien
	wasDark   []bool                        // [set]; drawn dark-skinned and stored light
	isBody    []bool                        // [set]; its head became a body, so it is not a head piece
	src       []cell                        // each set's sprite as it was cut up
	sets      []parts
	weapons   []cell
	arms      [][]cell      // [set][weapon]; empty for sets with no sleeves drawn
	erase     [][]cell      // [set][weapon]; body pixels the weapon pose removes
	generic   []genericArm  // [weapon]; the arm for torsos with no sleeves of their own
	hand      []cell        // [set]; the torso's own leading hand, hidden when it holds a weapon
	sleeve    []color.NRGBA // [set]; the colour the generic arm is tinted for this torso
}

// outfit names what a character wears, as indexes into sets. -1 means
// nothing in that slot.
type outfit struct {
	nude                            int
	head, torso, legs, feet, weapon int
	// ownFace keeps the face the head piece was drawn with instead of
	// showing the body's. Only the check against the source sheet wants it.
	ownFace bool
}

func (lib *library) compose(o outfit) cell {
	ramp := lib.ramps[o.nude]
	skin := func(c cell) cell {
		if ramp != nil {
			return recolour(c, ramp)
		}
		return c
	}
	body := lib.nudes[o.nude]
	neckX := nudeChinX
	var out cell
	if o.torso >= 0 {
		neckX = sets[o.torso].chinX
		over(&out, lib.sets[o.torso].back)
	}
	if o.legs >= 0 {
		over(&out, skin(lib.sets[o.legs].legs))
	} else {
		over(&out, body.legs)
	}
	if o.feet >= 0 {
		over(&out, skin(lib.sets[o.feet].feet))
	} else {
		over(&out, body.feet)
	}
	if o.torso >= 0 {
		over(&out, skin(lib.sets[o.torso].torso))
	} else {
		over(&out, body.torso)
	}
	if o.head >= 0 && len(sets[o.head].ornament) > 0 {
		// An ornament sits on the wearer's own head, which is a row higher
		// than the head the ornament was drawn on.
		over(&out, slide(body.head, neckX-nudeChinX))
		over(&out, shift(lib.sets[o.head].head, neckX-sets[o.head].chinX, nudeChinY-wornChinY))
	} else if o.head >= 0 {
		dx := neckX - sets[o.head].chinX
		// The face window: the source face as an underlay, then the body's
		// own face wherever it reaches, then the headgear around it.
		face := slide(lib.sets[o.head].face, dx)
		over(&out, skin(face))
		if !o.ownFace {
			own := shift(body.head, neckX-nudeChinX, wornChinY-nudeChinY)
			for y := 0; y < cellSize; y++ {
				for x := 0; x < cellSize; x++ {
					if face[y][x].A != 0 && own[y][x].A != 0 {
						out[y][x] = own[y][x]
					}
				}
			}
		}
		h := lib.sets[o.head].head
		if ramp != nil {
			h = sets[o.head].recolourFace(h, ramp)
		}
		over(&out, slide(h, dx))
	} else {
		over(&out, slide(body.head, neckX-nudeChinX))
	}
	if o.weapon >= 0 {
		if o.torso >= 0 && len(lib.arms[o.torso]) > 0 {
			rub(&out, lib.erase[o.torso][o.weapon])
			over(&out, skin(lib.arms[o.torso][o.weapon]))
		} else {
			// No sleeves of its own: hide its resting hand and borrow the
			// generic arm, tinted to the sleeve, or to skin on a bare torso.
			colour := lib.skins[o.nude][1]
			if o.torso >= 0 {
				colour = lib.sleeve[o.torso]
				rub(&out, lib.hand[o.torso])
			}
			g := lib.generic[o.weapon]
			rub(&out, g.erase)
			over(&out, tint(g.cloth, colour))
			over(&out, skin(g.plain))
		}
		over(&out, lib.weapons[o.weapon])
	}
	return out
}

// addBody adds a bare body.
func (lib *library) addBody(name, kind string, p parts, skin [3]color.NRGBA) {
	lib.nudes = append(lib.nudes, p)
	lib.bodyNames = append(lib.bodyNames, name)
	lib.bodyKinds = append(lib.bodyKinds, kind)
	lib.skins = append(lib.skins, skin)
	lib.ramps = append(lib.ramps, rampTo(skin))
}

// bodyHead makes a set's head into a body's: its hair and its own face put
// back together, in the body's skin, and moved from the head it was drawn on
// to where a bare body's chin sits.
func (lib *library) bodyHead(i int, ramp map[color.NRGBA]color.NRGBA) cell {
	s, p := sets[i], lib.sets[i]
	face, hair := p.face, p.head
	if ramp != nil {
		face, hair = recolour(face, ramp), s.recolourFace(hair, ramp)
	}
	var out cell
	over(&out, face)
	over(&out, hair)
	return shift(out, nudeChinX-s.chinX, nudeChinY-wornChinY)
}

func build() *library {
	lib := &library{}
	for i, name := range nudeNames {
		skin := humanSkin
		if darkSkinned(i) {
			skin = darkSkin
		}
		lib.addBody(name, "human", split(grab(scifiSheet, nudeFirstCol+i*2, nudeRow), nudeMask), skin)
	}
	for i, s := range sets {
		c := s.original()
		dark := !s.armour() && drawnDark(c)
		if s.auto != nil {
			// The mask looks for skin, so it is worked out on a light copy.
			light := c
			if dark {
				light = recolour(c, skinToLight)
			}
			s.mask = s.auto.mask(light)
			sets[i].mask = s.mask
		}
		if dark {
			c = s.recolourSkin(c, skinToLight)
		}
		lib.wasDark = append(lib.wasDark, dark)
		p := split(c, s.mask)
		if s.headOnly {
			p = parts{head: p.head}
		}
		if !s.solid {
			p.head, p.face = s.splitFace(p.head)
		}
		if len(s.ornament) > 0 {
			// No face window: the wearer's whole head is drawn under it.
			p.head, p.face = ornamentOnly(p.head, s.ornament), cell{}
		}
		lib.src = append(lib.src, c)
		lib.sets = append(lib.sets, p)
	}
	// The bare bodies in build order: woman, man, then the same two dark.
	const woman, man, dark = 0, 1, 2
	lib.isBody = make([]bool, len(sets))

	// Each person: their own head on the bare body of their build and skin.
	for _, who := range people {
		i := setIndex(who.name)
		base, skin := man, humanSkin
		if who.woman {
			base = woman
		}
		if lib.wasDark[i] {
			base, skin = base+dark, darkSkin
		}
		p := lib.nudes[base]
		p.head = lib.bodyHead(i, rampTo(skin))
		lib.addBody(who.name, "human", p, skin)
		lib.isBody[i] = true
	}
	// Each alien race: the bare man in the race's skin, under its head.
	for _, r := range races {
		i := setIndex(r.name)
		ramp := rampTo(r.skin)
		p := lib.nudes[man]
		if ramp != nil {
			p.torso, p.legs, p.feet = recolour(p.torso, ramp), recolour(p.legs, ramp), recolour(p.feet, ramp)
		}
		p.head = lib.bodyHead(i, ramp)
		lib.addBody(r.name, "alien", p, r.skin)
		lib.isBody[i] = true
	}

	lib.arms = make([][]cell, len(sets))
	lib.erase = make([][]cell, len(sets))
	for _, w := range weapons {
		px, arms, erase := splitWeapon(w.col)
		lib.weapons = append(lib.weapons, px)
		lib.generic = append(lib.generic, makeGenericArm(arms[genericFrom], erase[genericFrom], soldier(genericFrom, w.col, 0)))
		for i, s := range sets {
			if s.armour() {
				lib.arms[i] = append(lib.arms[i], arms[s.row])
				lib.erase[i] = append(lib.erase[i], erase[s.row])
			}
		}
	}
	for i, s := range sets {
		var hand cell
		if box, ok := s.handBox(); ok {
			for y := box.y0; y <= box.y1; y++ {
				for x := box.x0; x <= box.x1; x++ {
					if lib.sets[i].torso[y][x].A != 0 {
						hand[y][x] = white
					}
				}
			}
		}
		lib.hand = append(lib.hand, hand)
		lib.sleeve = append(lib.sleeve, s.sleeveColour(lib.sets[i].torso))
	}
	return lib
}

// check reports how far the rebuilt sprites are from the sheets' own.
func check(lib *library) {
	fmt.Println("scifi full sets rebuilt against the sheet (pixels that differ, of 576):")
	fmt.Printf("  %-16s %-14s %7s %7s\n", "armour", "weapon", "frame 1", "frame 2")
	for i, s := range sets {
		if !s.armour() {
			continue
		}
		for wi := -1; wi < len(weapons); wi++ {
			name, col := "unarmed", 0
			if wi >= 0 {
				name, col = weapons[wi].name, weapons[wi].col
			}
			got := lib.compose(outfit{nude: 0, head: i, torso: i, legs: i, feet: i, weapon: wi, ownFace: true})
			fmt.Printf("  %-16s %-14s %7d %7d\n", s.name, name,
				diffCount(got, soldier(s.row, col, 0)),
				diffCount(bounce(got), soldier(s.row, col, 1)))
		}
	}
	fmt.Println("fantasy and modern sets rebuilt against the sheet (pixels left out as weapon or shield):")
	for i, s := range sets {
		if s.armour() {
			continue
		}
		got := lib.compose(outfit{nude: 0, head: i, torso: i, legs: i, feet: i, weapon: -1, ownFace: true})
		kind := ""
		if s.headOnly {
			got, kind = lib.sets[i].head, "head only"
			over(&got, lib.sets[i].face)
		}
		fmt.Printf("  %-16s %7d  %s\n", s.name, diffCount(got, lib.src[i]), kind)
	}
}

func writePNG(img image.Image, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// Preview drawing.

type previewRow struct {
	title  string
	cells  []cell
	labels []string
}

const (
	gap     = 6
	titleH  = 18
	labelH  = 28
	marginX = 12
)

// writePreview lays rows out wrapCols cells wide, each pixel drawn scale wide.
func writePreview(rows []previewRow, path string, wrapCols, scale int) error {
	step := cellSize*scale + gap
	lineH := cellSize*scale + labelH
	height := gap
	for _, r := range rows {
		height += titleH + lineH*((len(r.cells)+wrapCols-1)/wrapCols)
	}
	img := image.NewNRGBA(image.Rect(0, 0, marginX*2+wrapCols*step, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.NRGBA{0x2b, 0x2d, 0x3a, 0xff}}, image.Point{}, draw.Src)
	text := func(x, y int, s string, c color.NRGBA) {
		d := font.Drawer{Dst: img, Src: &image.Uniform{c}, Face: basicfont.Face7x13, Dot: fixed.P(x, y)}
		d.DrawString(s)
	}
	top := gap
	for _, r := range rows {
		text(marginX, top+12, r.title, color.NRGBA{0xff, 0xff, 0xff, 0xff})
		top += titleH
		for ci, c := range r.cells {
			ox, oy := marginX+(ci%wrapCols)*step, top+(ci/wrapCols)*lineH
			draw.Draw(img, image.Rect(ox, oy, ox+cellSize*scale, oy+cellSize*scale),
				&image.Uniform{color.NRGBA{0x46, 0x48, 0x5c, 0xff}}, image.Point{}, draw.Src)
			for y := 0; y < cellSize; y++ {
				for x := 0; x < cellSize; x++ {
					if c[y][x].A == 0 {
						continue
					}
					draw.Draw(img, image.Rect(ox+x*scale, oy+y*scale, ox+(x+1)*scale, oy+(y+1)*scale),
						&image.Uniform{c[y][x]}, image.Point{}, draw.Src)
				}
			}
			if ci < len(r.labels) {
				for li, line := range strings.Split(r.labels[ci], "\n") {
					text(ox, oy+cellSize*scale+12+li*12, line, color.NRGBA{0xb8, 0xbc, 0xd0, 0xff})
				}
			}
		}
		top += lineH * ((len(r.cells) + wrapCols - 1) / wrapCols)
	}
	return writePNG(img, path)
}

// short trims a set name to fit under a preview cell.
func short(i int) string {
	name := strings.ReplaceAll(sets[i].name, "super_", "s.")
	name = strings.ReplaceAll(name, "heat_resistant", "heat")
	return strings.ReplaceAll(name, "radiation", "rad")
}

func weaponIndex(name string) int {
	for i, w := range weapons {
		if w.name == name {
			return i
		}
	}
	log.Fatalf("no weapon %q", name)
	return -1
}

// setIndexes lists the sets of one kind. wearable leaves out sets that only
// have a head.
func setIndexes(kind string, wearable bool) []int {
	var out []int
	for i, s := range sets {
		if s.kind() == kind && !(wearable && s.headOnly) {
			out = append(out, i)
		}
	}
	return out
}

// perSet makes a row with one cell per listed set.
func perSet(title string, which []int, f func(n, i int) (cell, string)) previewRow {
	r := previewRow{title: title}
	for n, i := range which {
		c, label := f(n, i)
		r.cells = append(r.cells, c)
		r.labels = append(r.labels, label)
	}
	return r
}

const man, woman, womanDark, manDark = 1, 0, 2, 3

func scifiPreview(lib *library) []previewRow {
	scifi := setIndexes("scifi", false)
	n := len(scifi)
	rifle, sword := weaponIndex("rifle"), weaponIndex("energy_sword")

	rows := []previewRow{
		perSet("From the sheet, holding a rifle", scifi, func(_, i int) (cell, string) {
			return soldier(sets[i].row, weapons[rifle].col, 0), short(i)
		}),
		perSet("Rebuilt from layers (full set, should match the row above)", scifi, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: man, head: i, torso: i, legs: i, feet: i, weapon: rifle}), short(i)
		}),
		perSet("Pieces: head", scifi, func(_, i int) (cell, string) { return lib.sets[i].head, short(i) }),
		perSet("Pieces: torso", scifi, func(_, i int) (cell, string) { return lib.sets[i].torso, short(i) }),
		perSet("Pieces: legs", scifi, func(_, i int) (cell, string) { return lib.sets[i].legs, short(i) }),
	}

	gear := previewRow{title: "Pieces: weapons, then the scout sleeves that go with each"}
	for i, w := range weapons {
		gear.cells = append(gear.cells, lib.weapons[i])
		gear.labels = append(gear.labels, w.name)
	}
	for i, w := range weapons {
		gear.cells = append(gear.cells, lib.arms[scifi[0]][i])
		gear.labels = append(gear.labels, "sleeves\n"+w.name)
	}
	rows = append(rows, gear)

	rows = append(rows,
		perSet("Helmet only, "+nudeNames[man], scifi, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: man, head: i, torso: -1, legs: -1, feet: -1, weapon: -1}), short(i)
		}),
		perSet("Torso and legs, bare head, "+nudeNames[woman], scifi, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: woman, head: -1, torso: i, legs: i, feet: i, weapon: -1}), short(i)
		}),
		perSet("Torso only with a rifle, "+nudeNames[manDark], scifi, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: manDark, head: -1, torso: i, legs: -1, feet: -1, weapon: rifle}), short(i)
		}),
		// Each helmet on a torso from another drawing, legs from a third.
		perSet("Mixed drawings: helmet / torso / legs, "+nudeNames[womanDark], scifi, func(k, i int) (cell, string) {
			t, l := scifi[(k+2)%n], scifi[(k+6)%n]
			return lib.compose(outfit{nude: womanDark, head: i, torso: t, legs: l, feet: l, weapon: -1}),
				short(i) + "\n" + short(t) + "/" + short(l)
		}),
		perSet("Mixed drawings with weapons, "+nudeNames[man], scifi, func(k, i int) (cell, string) {
			t, l := scifi[(k+4)%n], scifi[(k+7)%n]
			return lib.compose(outfit{nude: man, head: i, torso: t, legs: l, feet: l, weapon: k % len(weapons)}),
				short(i) + "\n" + short(t) + "/" + short(l)
		}),
	)

	walk := previewRow{title: "Second walk frame: made by shifting (left of each pair) against the sheet's own (right)"}
	for _, k := range []int{0, 4, 6, 8} {
		i := scifi[k]
		got := lib.compose(outfit{nude: man, head: i, torso: i, legs: i, feet: i, weapon: sword})
		walk.cells = append(walk.cells, bounce(got), soldier(sets[i].row, weapons[sword].col, 1))
		walk.labels = append(walk.labels, short(i)+"\nshifted", "sheet")
	}
	rows = append(rows, walk)
	return rows
}

func fantasyPreview(lib *library) []previewRow {
	scifi := setIndexes("scifi", false)
	all := setIndexes("fantasy", false)
	worn := setIndexes("fantasy", true) // sets with a torso and legs

	return []previewRow{
		perSet("From the fantasy sheet", all, func(_, i int) (cell, string) { return sets[i].original(), short(i) }),
		perSet("Rebuilt from layers, weapon left out (head only where a shield or bow hides the body)", all, func(_, i int) (cell, string) {
			if sets[i].headOnly {
				return lib.sets[i].head, short(i)
			}
			return lib.compose(outfit{nude: man, head: i, torso: i, legs: i, feet: i, weapon: -1}), short(i)
		}),
		perSet("Fantasy head on scifi armour", all, func(k, i int) (cell, string) {
			a := scifi[k%len(scifi)]
			return lib.compose(outfit{nude: man, head: i, torso: a, legs: a, feet: a, weapon: -1}), short(i) + "\n" + short(a)
		}),
		perSet("Fantasy clothes on a bare body, bare head, "+nudeNames[woman], worn, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: woman, head: -1, torso: i, legs: i, feet: i, weapon: -1}), short(i)
		}),
		perSet("Scifi helmet on fantasy clothes", worn, func(k, i int) (cell, string) {
			a := scifi[(k*3+1)%len(scifi)]
			return lib.compose(outfit{nude: man, head: a, torso: i, legs: i, feet: i, weapon: -1}), short(a) + "\n" + short(i)
		}),
		perSet("Fantasy pieces mixed with each other: head / torso / legs", all, func(k, i int) (cell, string) {
			t, l := worn[(k+7)%len(worn)], worn[(k+19)%len(worn)]
			return lib.compose(outfit{nude: man, head: i, torso: t, legs: l, feet: l, weapon: -1}),
				short(i) + "\n" + short(t)
		}),
		perSet("Whole outfit on a dark-skinned body", worn, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: manDark, head: i, torso: i, legs: i, feet: i, weapon: -1}), short(i)
		}),
	}
}

func modernPreview(lib *library) []previewRow {
	scifi := setIndexes("scifi", false)
	fantasy := setIndexes("fantasy", true)
	all := setIndexes("modern", false)
	n := len(all)

	return []previewRow{
		perSet("From the scifi sheet: crew, then civilians", all, func(_, i int) (cell, string) { return sets[i].original(), short(i) }),
		perSet("Rebuilt from layers, weapon left out", all, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: man, head: i, torso: i, legs: i, feet: i, weapon: -1}), short(i)
		}),
		perSet("Pieces: head", all, func(_, i int) (cell, string) { return lib.sets[i].head, short(i) }),
		perSet("Pieces: torso, legs and back together", all, func(_, i int) (cell, string) {
			var c cell
			over(&c, lib.sets[i].back)
			over(&c, lib.sets[i].legs)
			over(&c, lib.sets[i].torso)
			return c, short(i)
		}),
		perSet("Modern head on scifi armour", all, func(k, i int) (cell, string) {
			a := scifi[k%len(scifi)]
			return lib.compose(outfit{nude: man, head: i, torso: a, legs: a, feet: a, weapon: -1}), short(i) + "\n" + short(a)
		}),
		perSet("Scifi helmet on modern clothes", all, func(k, i int) (cell, string) {
			a := scifi[(k*3+1)%len(scifi)]
			return lib.compose(outfit{nude: man, head: a, torso: i, legs: i, feet: i, weapon: -1}), short(a) + "\n" + short(i)
		}),
		perSet("Fantasy head on modern clothes", all, func(k, i int) (cell, string) {
			h := fantasy[(k*5)%len(fantasy)]
			return lib.compose(outfit{nude: man, head: h, torso: i, legs: i, feet: i, weapon: -1}), short(h) + "\n" + short(i)
		}),
		perSet("Modern head on fantasy clothes", all, func(k, i int) (cell, string) {
			t := fantasy[(k*7+3)%len(fantasy)]
			return lib.compose(outfit{nude: man, head: i, torso: t, legs: t, feet: t, weapon: -1}), short(i) + "\n" + short(t)
		}),
		perSet("Modern pieces mixed with each other: head, then torso, legs from a third", all, func(k, i int) (cell, string) {
			t, l := all[(k+5)%n], all[(k+13)%n]
			return lib.compose(outfit{nude: man, head: i, torso: t, legs: l, feet: l, weapon: -1}),
				short(i) + "\n" + short(t)
		}),
		perSet("Clothes on a bare body, bare head, "+nudeNames[womanDark], all, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: womanDark, head: -1, torso: i, legs: i, feet: i, weapon: -1}), short(i)
		}),
		perSet("Whole outfit on a dark-skinned body", all, func(_, i int) (cell, string) {
			return lib.compose(outfit{nude: manDark, head: i, torso: i, legs: i, feet: i, weapon: -1}), short(i)
		}),
	}
}

func loadPNG(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatalf("%s: %v", path, err)
	}
	return img
}

func main() {
	scifi := flag.String("scifi", "assets/entities/oryx_16bit_scifi_creatures.png", "scifi sprite sheet")
	fantasy := flag.String("fantasy", "assets/entities/oryx_16bit_fantasy_creatures.png", "fantasy sprite sheet")
	extracted := flag.String("extracted", "art/gear_layers/extracted", "directory to write the four layer sheets and their manifest to")
	out := flag.String("out", "art/gear_layers", "directory to write the previews to")
	flag.Parse()

	scifiSheet = loadPNG(*scifi)
	fantasySheet = loadPNG(*fantasy)

	lib := build()
	check(lib)

	// The game's sheets are edited by hand; writing here would undo that.
	if dir := filepath.Clean(*extracted); dir == gameSheetDir || dir == gameManifestDir {
		log.Fatalf("%s holds the game's hand-maintained sheets; choose another -extracted directory", dir)
	}
	written, err := writeSheets(lib, *extracted, filepath.Join(*extracted, "colonist_layers.json"))
	if err != nil {
		log.Fatal(err)
	}
	for _, path := range written {
		fmt.Println("wrote", path)
	}

	templated, err := writeTemplate(lib, filepath.Join(*out, "template"))
	if err != nil {
		log.Fatal(err)
	}
	for _, path := range templated {
		fmt.Println("wrote", path)
	}

	write := func(name string, err error) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("wrote", filepath.Join(*out, name))
	}
	write("preview.png", writePreview(scifiPreview(lib), filepath.Join(*out, "preview.png"), 10, 5))
	write("preview_fantasy.png", writePreview(fantasyPreview(lib), filepath.Join(*out, "preview_fantasy.png"), 18, 3))
	write("preview_modern.png", writePreview(modernPreview(lib), filepath.Join(*out, "preview_modern.png"), 12, 4))
}
