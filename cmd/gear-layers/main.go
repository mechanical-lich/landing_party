// gear-layers is a prototype that pulls character sprites on the entity sheets
// apart into paper-doll layers: a head, torso, legs and back piece per body or
// outfit, and a weapon piece per weapon.
//
//	go run ./cmd/gear-layers
//
// It writes the game's files:
//
//	assets/entities/colonist_layers.png  the layer sheet, 24px cells, one frame each
//	data/colonist_layers.json            where each piece sits on that sheet
//
// and three previews under art/gear_layers, which show the pieces put back
// together and mixed: preview.png (scifi armour), preview_fantasy.png and
// preview_modern.png.
//
// A character is drawn back, legs, feet, torso, head, arms, weapon. A worn
// piece replaces the body piece for that slot, and the back piece (a cape)
// comes with the torso. The second walk frame is not stored: it is the first
// one with everything above the feet moved down a pixel.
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
}

// armour reports whether the set is one of the scifi armour rows, which are
// the only ones with weapon columns.
func (s set) armour() bool { return !s.fantasy && !s.modern }

// kind names the group a set is previewed with.
func (s set) kind() string {
	switch {
	case s.fantasy:
		return "fantasy"
	case s.modern:
		return "modern"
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
	{name: "queen", col: 9, row: 2},
	{name: "prince", col: 10, row: 2},
	{name: "princess", col: 11, row: 2},
	{name: "guard f", col: 13, row: 2},
	{name: "guard blue", col: 15, row: 2},
	{name: "guard blu f", col: 16, row: 2},
	{name: "knight blu2", col: 17, row: 2, headOnly: true},

	{name: "nomad", col: 0, row: 4},
	{name: "nomad pale", col: 1, row: 4},
	{name: "villager", col: 2, row: 4},
	{name: "villager f", col: 3, row: 4},
	{name: "merchant", col: 4, row: 4},
	{name: "labourer", col: 5, row: 4},
	{name: "turban", col: 6, row: 4},
	{name: "priestess", col: 7, row: 4},
	{name: "pharaoh", col: 8, row: 4},
	{name: "elder", col: 9, row: 4},
	{name: "noble", col: 10, row: 4},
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
	return fantasyChar{name: name, col: col, row: row, modern: true, manual: true, rows: crewRows, chinX: nudeChinX}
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
	bald(crew("alien ridged", 12, crewRow2)), // the ridged brow is skin
	crew("crew red", 18, crewRow2),
	bald(crew("alien tan", 24, crewRow2)),
	bald(crew("alien tan 2", 30, crewRow2)),

	civilian("cowboy", 0, 10, fantasyChar{keep: []rect{{0, 1, 8, 10}}}), // hat brim curls clear of the crown
	civilian("police", 2, 11, fantasyChar{}),
	civilian("nun", 4, 10, fantasyChar{drop: []rect{{0, 9, 5, 13}, {6, 11, 6, 11}}}), // cross held against the veil
	civilian("detective", 6, 10, fantasyChar{}),
	civilian("granny", 8, 9, fantasyChar{}),
	civilian("professor", 10, 10, fantasyChar{}),
	civilian("soldier", 12, 11, fantasyChar{}),
	civilian("priest", 14, 11, fantasyChar{drop: []rect{{0, 10, 7, 11}}}), // arms of the cross
	civilian("duellist", 16, 9, fantasyChar{drop: monkStaff}),
	{name: "lady", col: 18, row: civilianRow, modern: true, manual: true, rows: crewRows, chinX: nudeChinX},
	{name: "girl", col: 20, row: civilianRow, modern: true, manual: true, chinX: nudeChinX,
		rows: crewRowsWith(map[int]string{13: "8T1B4H1B4T6H"})}, // ponytail past the shoulder
	civilian("old man", 22, 11, fantasyChar{scalp: true}),
}

func init() {
	for _, list := range [][]fantasyChar{fantasyChars, modernChars} {
		for i := range list {
			fc := &list[i]
			chinX := fantasyChinX
			if fc.chinX != 0 {
				chinX = fc.chinX
			}
			sets = append(sets, set{name: fc.name, fantasy: !fc.modern, modern: fc.modern, col: fc.col, row: fc.row,
				chinX: chinX, headOnly: fc.headOnly, auto: fc, scalp: fc.scalp})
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

type parts struct{ head, torso, legs, feet, back cell }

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

// splitWeapon separates what a weapon column adds to the unarmed sprite into
// the weapon itself and the sleeves. A pixel is weapon if it is the same in
// every soldier row; what is left changes with the armour, so it is sleeve.
// The heavier weapons change the pose, so some of the unarmed body has to go
// before the sleeves are drawn: erase marks those pixels. arms and erase are
// indexed by sheet row.
func splitWeapon(col int) (weaponPx cell, arms, erase [soldierRows]cell) {
	var unarmed, armed [soldierRows]cell
	for r := 0; r < soldierRows; r++ {
		unarmed[r] = soldier(r, 0, 0)
		armed[r] = soldier(r, col, 0)
	}
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			first := armed[0][y][x]
			same, changed := true, 0
			for r := 0; r < soldierRows; r++ {
				if armed[r][y][x] != first {
					same = false
				}
				if armed[r][y][x] != unarmed[r][y][x] {
					changed++
				}
				if unarmed[r][y][x].A != 0 && armed[r][y][x].A == 0 {
					erase[r][y][x] = color.NRGBA{0xff, 0xff, 0xff, 0xff}
				}
			}
			if changed == 0 {
				continue
			}
			if same && first.A != 0 && changed >= soldierRows-1 {
				weaponPx[y][x] = first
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

type library struct {
	nudes   []parts
	src     []cell // each set's sprite as it was cut up
	sets    []parts
	weapons []cell
	arms    [][]cell // [set][weapon]; empty for sets with no sleeves drawn
	erase   [][]cell // [set][weapon]; body pixels the weapon pose removes
}

// outfit names what a character wears, as indexes into sets. -1 means
// nothing in that slot.
type outfit struct {
	nude                            int
	head, torso, legs, feet, weapon int
}

func (lib *library) compose(o outfit) cell {
	skin := func(c cell) cell {
		if darkSkinned(o.nude) {
			return recolour(c, skinToDark)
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
	if o.head >= 0 {
		h := lib.sets[o.head].head
		if darkSkinned(o.nude) {
			h = sets[o.head].recolourFace(h, skinToDark)
		}
		over(&out, slide(h, neckX-sets[o.head].chinX))
	} else {
		over(&out, slide(body.head, neckX-nudeChinX))
	}
	if o.weapon >= 0 {
		if o.torso >= 0 && len(lib.arms[o.torso]) > 0 {
			gone := lib.erase[o.torso][o.weapon]
			for y := 0; y < cellSize; y++ {
				for x := 0; x < cellSize; x++ {
					if gone[y][x].A != 0 {
						out[y][x] = color.NRGBA{}
					}
				}
			}
			over(&out, skin(lib.arms[o.torso][o.weapon]))
		}
		over(&out, lib.weapons[o.weapon])
	}
	return out
}

func build() *library {
	lib := &library{}
	for i := range nudeNames {
		lib.nudes = append(lib.nudes, split(grab(scifiSheet, nudeFirstCol+i*2, nudeRow), nudeMask))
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
		p := split(c, s.mask)
		if s.headOnly {
			p = parts{head: p.head}
		}
		lib.src = append(lib.src, c)
		lib.sets = append(lib.sets, p)
	}
	lib.arms = make([][]cell, len(sets))
	lib.erase = make([][]cell, len(sets))
	for _, w := range weapons {
		px, arms, erase := splitWeapon(w.col)
		lib.weapons = append(lib.weapons, px)
		for i, s := range sets {
			if s.armour() {
				lib.arms[i] = append(lib.arms[i], arms[s.row])
				lib.erase[i] = append(lib.erase[i], erase[s.row])
			}
		}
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
			got := lib.compose(outfit{nude: 0, head: i, torso: i, legs: i, feet: i, weapon: wi})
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
		got := lib.compose(outfit{nude: 0, head: i, torso: i, legs: i, feet: i, weapon: -1})
		kind := ""
		if s.headOnly {
			got, kind = lib.sets[i].head, "head only"
		}
		fmt.Printf("  %-16s %7d  %s\n", s.name, diffCount(got, lib.src[i]), kind)
	}
}

// Columns of a set's row on the layer sheet. Each weapon then takes two more:
// its sleeves and what it erases.
const (
	colHead = iota
	colTorso
	colLegs
	colFeet
	colBack
	colFirstWeapon
)

// manifest tells the game where each piece sits on the layer sheet. Columns
// and rows are in cells.
type manifest struct {
	CellSize int
	Columns  struct{ Head, Torso, Legs, Feet, Back, FirstWeapon, PerWeapon int }
	// Bodies have head, torso, legs and feet side by side from Col.
	Bodies    map[string]manifestBody
	WeaponRow int
	Weapons   map[string]int // column on WeaponRow, and index for a set's sleeve columns
	Sets      map[string]manifestSet
}

type manifestBody struct{ Row, Col, ChinX int }

type manifestSet struct {
	Row      int
	ChinX    int
	Kind     string // scifi, fantasy or modern
	HeadOnly bool   `json:",omitempty"`
	Sleeves  bool   `json:",omitempty"` // has sleeve and erase cells for every weapon
}

func writeLayerSheet(lib *library, sheetPath, manifestPath string) error {
	const bodyRow, weaponRow, firstSetRow = 0, 1, 2
	cols := max(len(lib.nudes)*4, len(lib.weapons), colFirstWeapon+2*len(lib.weapons))
	img := image.NewNRGBA(image.Rect(0, 0, cols*cellSize, (firstSetRow+len(sets))*cellSize))
	put := func(cx, cy int, c cell) {
		for y := 0; y < cellSize; y++ {
			for x := 0; x < cellSize; x++ {
				img.SetNRGBA(cx*cellSize+x, cy*cellSize+y, c[y][x])
			}
		}
	}
	m := manifest{CellSize: cellSize, WeaponRow: weaponRow,
		Bodies: map[string]manifestBody{}, Weapons: map[string]int{}, Sets: map[string]manifestSet{}}
	m.Columns.Head, m.Columns.Torso, m.Columns.Legs, m.Columns.Feet = colHead, colTorso, colLegs, colFeet
	m.Columns.Back, m.Columns.FirstWeapon, m.Columns.PerWeapon = colBack, colFirstWeapon, 2

	for i, p := range lib.nudes {
		put(i*4, bodyRow, p.head)
		put(i*4+1, bodyRow, p.torso)
		put(i*4+2, bodyRow, p.legs)
		put(i*4+3, bodyRow, p.feet)
		m.Bodies[nudeNames[i]] = manifestBody{Row: bodyRow, Col: i * 4, ChinX: nudeChinX}
	}
	for i, w := range lib.weapons {
		put(i, weaponRow, w)
		m.Weapons[weapons[i].name] = i
	}
	for si, p := range lib.sets {
		row := firstSetRow + si
		put(colHead, row, p.head)
		put(colTorso, row, p.torso)
		put(colLegs, row, p.legs)
		put(colFeet, row, p.feet)
		put(colBack, row, p.back)
		for wi := range lib.arms[si] {
			put(colFirstWeapon+2*wi, row, lib.arms[si][wi])
			put(colFirstWeapon+2*wi+1, row, lib.erase[si][wi])
		}
		s := sets[si]
		m.Sets[s.name] = manifestSet{Row: row, ChinX: s.chinX, Kind: s.kind(), HeadOnly: s.headOnly, Sleeves: len(lib.arms[si]) > 0}
	}
	if err := writePNG(img, sheetPath); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(manifestPath, append(data, '\n'), 0o644)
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
	sheetOut := flag.String("sheet", "assets/entities/colonist_layers.png", "layer sheet to write")
	manifestOut := flag.String("manifest", "data/colonist_layers.json", "layer sheet manifest to write")
	out := flag.String("out", "art/gear_layers", "directory to write the previews to")
	flag.Parse()

	scifiSheet = loadPNG(*scifi)
	fantasySheet = loadPNG(*fantasy)

	lib := build()
	check(lib)

	if err := writeLayerSheet(lib, *sheetOut, *manifestOut); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", *sheetOut)
	fmt.Println("wrote", *manifestOut)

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
