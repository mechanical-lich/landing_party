package ship

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/mechanical-lich/landing_party/internal/airlock"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// Hulls (expedition_setup_plan.md, stage 2): each vessel's starting hull is
// an ASCII map in data/hulls.json. See docs/developer/the_ship.md, "Hulls".

// HullsPath is where the hulls are read from (tests set it absolute).
var HullsPath = "data/hulls.json"

// ColonyID is the colony ship's hull: the hull of every run with no vessel
// (another race's colony grid, a campaign built by hand) and the fallback
// when the file or a hull is missing.
const ColonyID = "colony"

// The map's fixed glyphs. A fixture glyph (a structure placed with the
// hull, such as a lab or a rack) is set by the file's "fixtures".
const (
	glyphVoid     = ' '
	glyphWall     = '#'
	glyphRubble   = '+' // a doorway blocked by rubble
	glyphOpen     = '/' // a doorway that starts open
	glyphFloor    = '.'
	glyphPod      = 'p'
	glyphBunk     = 'b' // a bed's lower tile, where it is placed
	glyphBunkHead = 'B' // the floor above a bed, its head
	glyphHold     = 'H'
	glyphDrive    = 'D'
	glyphAux      = 'A'
	glyphShield   = 'T'
	glyphVat      = 'V'
	glyphSuitRack = 'S' // the suit rack's spot (hull_breach_plan.md), at most one
)

// colonyMap is the colony ship's hull, built in so a run always has a hull
// (the file's colony is the same map).
var colonyMap = []string{
	"####################################",
	"#q.....#......#......#......#s.v.m.#",
	"#......#.pppp.#.pppp.#.pppp.#......#",
	"#.d..u.#......#k....T#......#..h...#",
	"#......+......+......+......#..c...#",
	"#......#.pppp.#.pppp.#.pppp.#......#",
	"#......#......#.....S#......#n.....#",
	"###+#######+######/######+######+###",
	"#.0.90.#......#..B.BB#..ew..#g.r...#",
	"#......#.pppp.#.Hb.bb#......#......#",
	"#......#......#......#..D...#......#",
	"#......+......+.BBBB./......+......#",
	"#......#.pppp.#.bbbb.#..A..l#......#",
	"#......#......#.....V#......#......#",
	"####################################",
}

// colonyCore is the colony map's old grid, which still draws from the
// shared random source as it did (HullDef.Core).
var colonyCore = []int{7, 0, 22, 15}

// colonyAirlock is the colony hull's airlock: the engine room's outer wall.
var colonyAirlock = []int{25, 14}

// HullDef is one hull in data/hulls.json.
type HullDef struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Map  []string `json:"map"`
	// Core is the map's part (x, y, w, h) built from the shared random
	// source, in the order it was before the rest was added; the rest's
	// variants and wall damage are hashed from their place, drawing nothing
	// (ship stations stage 1: the colony ship gained its flanks and still
	// builds and leaves the source as it did). None: the whole map draws.
	Core []int `json:"core,omitempty"`
	// Airlock is the map's outer wall tile (x, y) the inner door of the
	// ship's airlock stands in, its chamber built out from there
	// (SealedAirlock; ship_stations_plan.md, decision 34); none: no airlock.
	Airlock []int `json:"airlock,omitempty"`
}

// HullsFile is data/hulls.json.
type HullsFile struct {
	Fixtures map[string]string `json:"fixtures"` // glyph -> blueprint
	Hulls    []HullDef         `json:"hulls"`
	// ClaimedUsable is the fixture kinds the player's crew use aboard a
	// ship taken from another people (getting_a_ship_plan.md, section 3).
	ClaimedUsable []string `json:"claimed_usable"`
	// Shipyard is the shipyard's rules (getting_a_ship_plan.md, stage 4).
	Shipyard *ShipyardRules `json:"shipyard"`
}

// ShipyardRules are data/hulls.json's "shipyard" (DRAFT numbers): the least
// size of a ship (floor tiles closed in by its hull), how far from its yard
// a console belongs to it, and a welding arm's reach and speed.
type ShipyardRules struct {
	LeastSize    int     `json:"least_size"`
	ConsoleReach int     `json:"console_reach"`
	ArmReach     int     `json:"arm_reach"`
	ArmSpeed     float64 `json:"arm_speed"`
}

// defaultShipyard is ShipyardRules when the file has none.
var defaultShipyard = ShipyardRules{LeastSize: 20, ConsoleReach: 3, ArmReach: 6, ArmSpeed: 2}

// Fixture is a structure placed with the hull (a lab, a rack, a stack).
type Fixture struct {
	Blueprint string
	At        [3]int
}

// Room is one of the hull's rooms: its index (reading order of its
// top-left tile) and its interior.
type Room struct {
	Index int
	X, Y  int // its top-left interior tile
	W, H  int // its interior size
}

// In reports whether (x, y) is inside the room's interior.
func (r Room) In(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Doorway is a gap in a shared wall between two rooms.
type Doorway struct {
	X, Y int  // the doorway tile
	A, B int  // the rooms it joins (left or above, then right or below)
	Open bool // it starts open (no rubble)
}

// Joins reports whether the doorway opens into room r.
func (d Doorway) Joins(r Room) bool { return d.A == r.Index || d.B == r.Index }

// Hull is a parsed hull, placed at the centre of the ship level.
type Hull struct {
	ID, Name string
	OX, OY   int      // the map's top-left on the level
	grid     [][]byte // the map, padded to a rectangle
	rooms    []Room
	start    int
	engine   int
	podRooms []int // crew's own first
	pods     [][3]int
	bunks    [][3]int
	hold     [3]int
	drive    [3]int
	aux      [3]int
	shield   [3]int
	vat      [3]int
	suitRack *[3]int // nil: no rack spot
	airlock  *[3]int // its inner door; nil: no airlock
	airOut   [2]int  // the way out of it
	core     []int   // HullDef.Core
	fixtures []Fixture
	doorways []Doorway
	// deck is the deck the hull stands on: HullDeck for the hulls of
	// data/hulls.json, a claimed ship's own (Claimed).
	deck int
}

var (
	hullsMu   sync.Mutex
	hullsByID map[string]*Hull
	colony    *Hull
	usable    map[string]bool // HullsFile.ClaimedUsable
	yardRules ShipyardRules   // HullsFile.Shipyard
)

// Shipyard is the shipyard's rules.
func Shipyard() ShipyardRules {
	hullsMu.Lock()
	defer hullsMu.Unlock()
	loadHullsLocked()
	return yardRules
}

// UsableAboardClaimed reports whether the player's crew use a fixture of
// kind bp aboard a ship taken from another people.
func UsableAboardClaimed(bp string) bool {
	hullsMu.Lock()
	defer hullsMu.Unlock()
	loadHullsLocked()
	return usable[bp]
}

// Colony is the colony ship's hull.
func Colony() *Hull {
	hullsMu.Lock()
	defer hullsMu.Unlock()
	loadHullsLocked()
	return colony
}

// HullFor is the hull with id, or the colony's when there is none.
func HullFor(id string) *Hull {
	hullsMu.Lock()
	defer hullsMu.Unlock()
	loadHullsLocked()
	if h := hullsByID[id]; h != nil {
		return h
	}
	return colony
}

// HullIDs is every hull's id, in no particular order.
func HullIDs() []string {
	hullsMu.Lock()
	defer hullsMu.Unlock()
	loadHullsLocked()
	ids := make([]string, 0, len(hullsByID))
	for id := range hullsByID {
		ids = append(ids, id)
	}
	return ids
}

func loadHullsLocked() {
	if hullsByID != nil {
		return
	}
	hullsByID = map[string]*Hull{}
	usable = map[string]bool{}
	var f HullsFile
	if b, err := os.ReadFile(HullsPath); err != nil {
		log.Printf("[ship] %s: %v; the colony hull only", HullsPath, err)
	} else if err := json.Unmarshal(b, &f); err != nil {
		log.Printf("[ship] %s: %v; the colony hull only", HullsPath, err)
	}
	for _, d := range f.Hulls {
		h, err := ParseHull(d, f.Fixtures)
		if err != nil {
			log.Printf("[ship] hull %q: %v", d.ID, err)
			continue
		}
		hullsByID[d.ID] = h
	}
	for _, bp := range f.ClaimedUsable {
		usable[bp] = true
	}
	yardRules = defaultShipyard
	if f.Shipyard != nil {
		yardRules = *f.Shipyard
	}
	if hullsByID[ColonyID] == nil {
		h, err := ParseHull(HullDef{ID: ColonyID, Name: "Colony ship", Map: colonyMap, Core: colonyCore, Airlock: colonyAirlock}, nil)
		if err != nil {
			panic("ship: built-in colony hull: " + err.Error())
		}
		hullsByID[ColonyID] = h
	}
	colony = hullsByID[ColonyID]
}

// LoadHullsFile parses every hull in a file, failing on the first bad one
// (the hull test).
func LoadHullsFile(path string) (map[string]*Hull, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f HullsFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	out := map[string]*Hull{}
	for _, d := range f.Hulls {
		h, err := ParseHull(d, f.Fixtures)
		if err != nil {
			return nil, fmt.Errorf("hull %q: %w", d.ID, err)
		}
		out[d.ID] = h
	}
	return out, nil
}

func isWallish(c byte) bool  { return c == glyphWall || c == glyphRubble || c == glyphOpen }
func isFloorish(c byte) bool { return c != glyphVoid && !isWallish(c) }

// ParseHull reads a hull's map. Rooms are the floor regions between walls
// and must be rectangles; a doorway joins the two rooms either side of it;
// the start room holds the hold (H), the engine room the drive (D); the
// crew's own pod room is the pod room with an open doorway to the start
// room, filled first, then the other pod rooms in reading order.
func ParseHull(d HullDef, fixtures map[string]string) (*Hull, error) {
	w := 0
	for _, row := range d.Map {
		w = max(w, len(row))
	}
	hgt := len(d.Map)
	if w == 0 || hgt == 0 || w > LevelWidth-2 || hgt > LevelHeight-2 {
		return nil, fmt.Errorf("map size %dx%d", w, hgt)
	}
	h := &Hull{ID: d.ID, Name: d.Name, OX: (LevelWidth - w) / 2, OY: (LevelHeight - hgt) / 2, core: d.Core}
	if len(d.Core) != 0 && (len(d.Core) != 4 || d.Core[0] < 0 || d.Core[1] < 0 || d.Core[2] <= 0 || d.Core[3] <= 0 || d.Core[0]+d.Core[2] > w || d.Core[1]+d.Core[3] > hgt) {
		return nil, fmt.Errorf("core %v", d.Core)
	}
	h.grid = make([][]byte, hgt)
	for y, row := range d.Map {
		h.grid[y] = []byte(row + strings.Repeat(" ", w-len(row)))
	}
	at := func(x, y int) byte {
		if x < 0 || y < 0 || y >= hgt || x >= w {
			return glyphVoid
		}
		return h.grid[y][x]
	}
	pos := func(x, y int) [3]int { return [3]int{h.OX + x, h.OY + y, HullDeck} }

	// Rooms: 4-connected floor, each a rectangle.
	roomOf := make([][]int, hgt)
	for y := range roomOf {
		roomOf[y] = make([]int, w)
		for x := range roomOf[y] {
			roomOf[y][x] = -1
		}
	}
	for y := 0; y < hgt; y++ {
		for x := 0; x < w; x++ {
			if !isFloorish(at(x, y)) || roomOf[y][x] >= 0 {
				continue
			}
			idx := len(h.rooms)
			minX, minY, maxX, maxY, n := x, y, x, y, 0
			stack := [][2]int{{x, y}}
			roomOf[y][x] = idx
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				n++
				minX, minY, maxX, maxY = min(minX, p[0]), min(minY, p[1]), max(maxX, p[0]), max(maxY, p[1])
				for _, dd := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := p[0]+dd[0], p[1]+dd[1]
					if nx < 0 || ny < 0 || nx >= w || ny >= hgt || roomOf[ny][nx] >= 0 {
						continue
					}
					if c := at(nx, ny); c == glyphVoid {
						return nil, fmt.Errorf("floor at (%d,%d) open to space", p[0], p[1])
					} else if isFloorish(c) {
						roomOf[ny][nx] = idx
						stack = append(stack, [2]int{nx, ny})
					}
				}
				if p[0] == 0 || p[1] == 0 || p[0] == w-1 || p[1] == hgt-1 {
					return nil, fmt.Errorf("floor at (%d,%d) on the map's edge", p[0], p[1])
				}
			}
			if n != (maxX-minX+1)*(maxY-minY+1) {
				return nil, fmt.Errorf("room at (%d,%d) is not a rectangle", x, y)
			}
			o := pos(minX, minY)
			h.rooms = append(h.rooms, Room{Index: idx, X: o[0], Y: o[1], W: maxX - minX + 1, H: maxY - minY + 1})
		}
	}

	// Doorways: vertical walls' first (reading order), then horizontal
	// walls' (column by column), the colony grid's order, so its rubble is
	// laid as before.
	var vert, horiz []Doorway
	for y := 0; y < hgt; y++ {
		for x := 0; x < w; x++ {
			c := at(x, y)
			if c != glyphRubble && c != glyphOpen {
				continue
			}
			p := pos(x, y)
			dw := Doorway{X: p[0], Y: p[1], Open: c == glyphOpen}
			switch {
			case isFloorish(at(x-1, y)) && isFloorish(at(x+1, y)) && isWallish(at(x, y-1)) && isWallish(at(x, y+1)):
				dw.A, dw.B = roomOf[y][x-1], roomOf[y][x+1]
				vert = append(vert, dw)
			case isFloorish(at(x, y-1)) && isFloorish(at(x, y+1)) && isWallish(at(x-1, y)) && isWallish(at(x+1, y)):
				dw.A, dw.B = roomOf[y-1][x], roomOf[y+1][x]
				horiz = append(horiz, dw)
			default:
				return nil, fmt.Errorf("doorway at (%d,%d) is not between two rooms in a wall", x, y)
			}
			if dw.A == dw.B {
				return nil, fmt.Errorf("doorway at (%d,%d) joins a room to itself", x, y)
			}
		}
	}
	slices.SortStableFunc(horiz, func(a, b Doorway) int {
		if a.X != b.X {
			return a.X - b.X
		}
		return a.Y - b.Y
	})
	h.doorways = append(vert, horiz...)

	// The single spots, the pods, bunks and fixtures.
	singles := map[byte]*[3]int{glyphHold: &h.hold, glyphDrive: &h.drive, glyphAux: &h.aux, glyphShield: &h.shield, glyphVat: &h.vat}
	seen := map[byte]int{}
	podsByRoom := map[int][][3]int{}
	for y := 0; y < hgt; y++ {
		for x := 0; x < w; x++ {
			c := at(x, y)
			switch {
			case singles[c] != nil:
				*singles[c] = pos(x, y)
				seen[c]++
			case c == glyphSuitRack:
				if h.suitRack != nil {
					return nil, fmt.Errorf("a second suit rack at (%d,%d)", x, y)
				}
				p := pos(x, y)
				h.suitRack = &p
			case c == glyphPod:
				podsByRoom[roomOf[y][x]] = append(podsByRoom[roomOf[y][x]], pos(x, y))
			case c == glyphBunk:
				if at(x, y-1) != glyphBunkHead {
					return nil, fmt.Errorf("bunk at (%d,%d) without its head above", x, y)
				}
				h.bunks = append(h.bunks, pos(x, y))
			case c == glyphBunkHead:
				if at(x, y+1) != glyphBunk {
					return nil, fmt.Errorf("bunk head at (%d,%d) without its bunk below", x, y)
				}
			case c == glyphFloor || c == glyphVoid || isWallish(c):
			default:
				bp, ok := fixtures[string(c)]
				if !ok {
					return nil, fmt.Errorf("unknown glyph %q at (%d,%d)", c, x, y)
				}
				h.fixtures = append(h.fixtures, Fixture{Blueprint: bp, At: pos(x, y)})
			}
		}
	}
	for c := range singles {
		if seen[c] != 1 {
			return nil, fmt.Errorf("%d of %q (want exactly 1)", seen[c], c)
		}
	}
	h.start = h.roomAt(h.hold)
	h.engine = h.roomAt(h.drive)
	if h.start == h.engine {
		return nil, fmt.Errorf("the hold and the drive share a room")
	}
	crew := -1
	for _, dw := range h.doorways {
		if !dw.Open {
			continue
		}
		other := -1
		switch h.start {
		case dw.A:
			other = dw.B
		case dw.B:
			other = dw.A
		}
		if other >= 0 && len(podsByRoom[other]) > 0 && (crew < 0 || other < crew) {
			crew = other
		}
	}
	if crew < 0 {
		return nil, fmt.Errorf("no pod room with an open doorway to the start room")
	}
	h.podRooms = []int{crew}
	for _, r := range h.rooms {
		if r.Index != crew && len(podsByRoom[r.Index]) > 0 {
			h.podRooms = append(h.podRooms, r.Index)
		}
	}
	for _, r := range h.podRooms {
		h.pods = append(h.pods, podsByRoom[r]...)
	}
	if len(d.Airlock) != 0 {
		ok := len(d.Airlock) == 2
		if ok {
			h.airOut, ok = h.wayOut(d.Airlock[0], d.Airlock[1])
		}
		if !ok {
			return nil, fmt.Errorf("airlock %v is not an outer wall with floor straight inside it and room for its chamber outside", d.Airlock)
		}
		h.airlock = &[3]int{h.OX + d.Airlock[0], h.OY + d.Airlock[1], HullDeck}
	}
	return h, nil
}

// wayOut is the way out to space through the map's wall at (x, y): floor
// straight inside it, and open space outside with room for an airlock's
// chamber. ok false when there is none.
func (h *Hull) wayOut(x, y int) (out [2]int, ok bool) {
	at := func(x, y int) byte {
		if x < 0 || y < 0 || y >= len(h.grid) || x >= len(h.grid[0]) {
			return glyphVoid
		}
		return h.grid[y][x]
	}
	if at(x, y) != glyphWall {
		return out, false
	}
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		clear := isFloorish(at(x-d[0], y-d[1]))
		for k := 1; k <= chamberDeep+1; k++ {
			for side := -chamberHalf - 1; side <= chamberHalf+1; side++ {
				clear = clear && at(x+d[0]*k+d[1]*side, y+d[1]*k+d[0]*side) == glyphVoid
			}
		}
		if clear {
			return d, true
		}
	}
	return out, false
}

// AirlockSpot is where the inner door of the ship's airlock stands; ok false
// with none.
func (h *Hull) AirlockSpot() (at [3]int, ok bool) {
	if h.airlock == nil {
		return at, false
	}
	return *h.airlock, true
}

// The airlock chamber's floor: chamberDeep tiles out from the hull, and
// chamberHalf either side of its doors.
const (
	chamberDeep = 2
	chamberHalf = 1

	// ChamberReach is how far the chamber and its outer wall stand out from
	// the hull, ChamberSide how far either side of the doors.
	ChamberReach = chamberDeep + 1
	ChamberSide  = chamberHalf + 1
)

// SealedAirlock builds an airlock on the hull, out from its wall tile at
// (x, y, z) in the direction (dx, dy): the inner door in that wall, a small
// chamber outside it closed in by hull wall, and the outer door across from
// the inner one. Both doors are shut and locked: they move by order
// (package airlock), and with either open the other still holds the ship's
// air. It needs open
// space 2*chamberHalf+3 wide and chamberDeep+1 deep, and draws nothing from
// any random source. It returns the two doors.
func SealedAirlock(level *world.Level, x, y, z, dx, dy int) (inner, outer *ecs.Entity) {
	for k := 1; k <= chamberDeep+1; k++ {
		for side := -chamberHalf - 1; side <= chamberHalf+1; side++ {
			tx, ty := x+dx*k+dy*side, y+dy*k+dx*side
			level.ClearMiddle(tx, ty, z) // out of the vacuum
			level.SetFloor(tx, ty, z, "hull_floor", world.TileVariantAt("hull_floor", tx, ty, z))
			if k > chamberDeep || side < -chamberHalf || side > chamberHalf {
				level.SetMiddle(tx, ty, z, "hull_wall", world.TileVariantAt("hull_wall", tx, ty, z))
			}
		}
	}
	ax, ay := x+dx-absInt(dy)*chamberHalf, y+dy-absInt(dx)*chamberHalf // the chamber's floor, its top left
	w, h := 2*chamberHalf+1, chamberDeep
	if dx != 0 {
		w, h = chamberDeep, 2*chamberHalf+1
	}
	ax, ay = ax+min(dx, 0)*(chamberDeep-1), ay+min(dy, 0)*(chamberDeep-1)
	level.AddRoom(ax, ay, z, w, h, "Airlock") // DRAFT
	return airlockDoor(level, x, y, z), airlockDoor(level, x+dx*(chamberDeep+1), y+dy*(chamberDeep+1), z)
}

func absInt(n int) int { return max(n, -n) }

// airlockDoor stands a shut airlock door in the wall at (x, y, z).
func airlockDoor(level *world.Level, x, y, z int) *ecs.Entity {
	e, err := factory.Create("airlock", x, y, z)
	if err != nil {
		log.Printf("[ship] airlock: %v", err)
		return nil
	}
	airlock.Fit(e)
	level.ClearMiddle(x, y, z)
	level.AddEntity(e)
	return e
}

func (h *Hull) roomAt(p [3]int) int {
	for _, r := range h.rooms {
		if r.In(p[0], p[1]) {
			return r.Index
		}
	}
	return -1
}

// W and H are the map's size.
func (h *Hull) W() int { return len(h.grid[0]) }
func (h *Hull) H() int { return len(h.grid) }

// Glyph is the map's glyph at level tile (x, y) (a space off the map).
func (h *Hull) Glyph(x, y int) byte {
	lx, ly := x-h.OX, y-h.OY
	if lx < 0 || ly < 0 || ly >= len(h.grid) || lx >= len(h.grid[0]) {
		return glyphVoid
	}
	return h.grid[ly][lx]
}

// Center is the centre tile of the start room (crew spawn + camera).
func (h *Hull) Center() (x, y, z int) {
	r := h.StartRoom()
	return r.X + r.W/2, r.Y + r.H/2, h.deck
}

// Claimed is the hull of a ship taken from another people
// (getting_a_ship_plan.md, stage 1): its deck is the hull its people built,
// stamped on a level of its own, so there is no map. id is its make (the
// people's class), name what the player reads; (x, y, z) is the hull's
// middle, where the crew gather and the camera looks. Its one room is that
// tile alone: it has no pods, bunks, hold or drive spots of its own.
func Claimed(id, name string, x, y, z int) *Hull {
	return &Hull{
		ID: id, Name: name, OX: x, OY: y,
		grid:  [][]byte{{glyphFloor}},
		rooms: []Room{{Index: 0, X: x, Y: y, W: 1, H: 1}},
		deck:  z,
	}
}

// MaxPods is how many pods the starting hull has room for.
func (h *Hull) MaxPods() int { return len(h.pods) }

// PodSpots is the tiles of n stasis pods, at most MaxPods, in fill order:
// the crew's own room first, then the others in reading order, each
// room's pods in reading order.
func (h *Hull) PodSpots(n int) [][3]int {
	return slices.Clone(h.pods[:min(max(n, 0), len(h.pods))])
}

// BunkSpots is where the beds go, each by its lower tile (its head is the
// tile above), in reading order.
func (h *Hull) BunkSpots() [][3]int { return slices.Clone(h.bunks) }

// HoldSpot is where the hold (a teleporter pad) stands.
func (h *Hull) HoldSpot() [3]int { return h.hold }

// ShieldSpot is where the transit shield stands.
func (h *Hull) ShieldSpot() [3]int { return h.shield }

// VatSpot is where the starting algae vat stands.
func (h *Hull) VatSpot() [3]int { return h.vat }

// SuitRackSpot is where the starting suit rack stands (hull_breach_plan.md,
// decision 4); ok false when the map has none.
func (h *Hull) SuitRackSpot() (at [3]int, ok bool) {
	if h.suitRack == nil {
		return at, false
	}
	return *h.suitRack, true
}

// DriveSpot is where the FTL drive stands.
func (h *Hull) DriveSpot() [3]int { return h.drive }

// AuxSpot is where the auxiliary generator stands.
func (h *Hull) AuxSpot() [3]int { return h.aux }

// Fixtures is the structures placed with the hull, in reading order.
func (h *Hull) Fixtures() []Fixture { return slices.Clone(h.fixtures) }

// Rooms is every room, by index.
func (h *Hull) Rooms() []Room { return slices.Clone(h.rooms) }

// PodRooms is the pod rooms in fill order: the first is the crew's own
// (its doorway to the start room open).
func (h *Hull) PodRooms() []Room {
	out := make([]Room, 0, len(h.podRooms))
	for _, i := range h.podRooms {
		out = append(out, h.rooms[i])
	}
	return out
}

// StartRoom is the room the crew wake in, with the hold and the bunks.
func (h *Hull) StartRoom() Room { return h.rooms[h.start] }

// EngineRoom is the room the FTL drive stands in.
func (h *Hull) EngineRoom() Room { return h.rooms[h.engine] }

// RoomOf is the room whose interior holds (x, y).
func (h *Hull) RoomOf(x, y int) (Room, bool) {
	if i := h.roomAt([3]int{x, y, HullDeck}); i >= 0 {
		return h.rooms[i], true
	}
	return Room{}, false
}

// Doorways is every doorway, in a fixed order.
func (h *Hull) Doorways() []Doorway { return slices.Clone(h.doorways) }

// outer reports whether map tile (x, y) touches space (or the map's edge)
// on any of its eight sides: the outer hull, never damaged.
// drawn reports whether the map's (x, y) draws from the shared random
// source (it is in the core, or there is none).
func (h *Hull) drawn(x, y int) bool {
	c := h.core
	return len(c) == 0 || x >= c[0] && x < c[0]+c[2] && y >= c[1] && y < c[1]+c[3]
}

// variant is a tile's variant at the map's (lx, ly): drawn in the core,
// hashed from its place outside it.
func (h *Hull) variant(name string, lx, ly int) int {
	if h.drawn(lx, ly) {
		return world.RandomTileVariant(name)
	}
	return world.TileVariantAt(name, h.OX+lx, h.OY+ly, HullDeck)
}

// coreEdge reports whether the map's (x, y) is on the core's edge: the old
// outer hull, a wall that drew as one (a doorway put in it since draws
// nothing more).
func (h *Hull) coreEdge(x, y int) bool {
	c := h.core
	return len(c) != 0 && h.drawn(x, y) && (x == c[0] || y == c[1] || x == c[0]+c[2]-1 || y == c[1]+c[3]-1)
}

// hashRoll is a roll in [0, n) hashed from the map's (x, y), drawing
// nothing.
func hashRoll(x, y, n int) int {
	v := uint64(uint32(x))*0x9E3779B97F4A7C15 ^ uint64(uint32(y))*0xC2B2AE3D27D4EB4F ^ 0x165667B19E3779F9
	v ^= v >> 31
	v *= 0xD6E8FEB86659FD93
	v ^= v >> 29
	return int(v % uint64(n))
}

// outer reports whether the map's (x, y) touches space (or the map's edge)
// on any of eight sides; in a hull with a core, the core's own edge counts
// too, so the old outer hull stays undamaged.
func (h *Hull) outer(x, y int) bool {
	if h.coreEdge(x, y) {
		return true
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			nx, ny := x+dx, y+dy
			if nx < 0 || ny < 0 || ny >= len(h.grid) || nx >= len(h.grid[0]) || h.grid[ny][nx] == glyphVoid {
				return true
			}
		}
	}
	return false
}

// Build is the ship level with this hull at its centre of the bottom deck:
// hull_floor under every tile of the hull, hull_wall on its walls, some
// inner walls damaged (rubble walls), rubble in the shut doorways, the hold
// (owned by owner) and the fixtures (storage owned by owner). The pods,
// beds, drive, generator, shield and vat are placed by the game.
//
// The draws from math/rand are the colony grid's, in its order, so the
// colony hull's level is as it was: a floor variant per tile and a wall
// variant per wall in reading order, one damage roll per inner wall tile
// (doorways too), then a rubble variant per shut doorway.
func (h *Hull) Build(owner string) *world.Level {
	level := world.NewLevel(LevelWidth, LevelHeight, LevelDepth)
	for ly, row := range h.grid {
		for lx, c := range row {
			if c == glyphVoid {
				continue
			}
			x, y := h.OX+lx, h.OY+ly
			level.SetFloor(x, y, HullDeck, "hull_floor", h.variant("hull_floor", lx, ly))
			if c == glyphWall || c == glyphRubble {
				level.SetMiddle(x, y, HullDeck, "hull_wall", h.variant("hull_wall", lx, ly))
			} else if c == glyphOpen && h.coreEdge(lx, ly) {
				world.RandomTileVariant("hull_wall") // the old outer wall's draw, an open doorway now
			}
		}
	}
	h.damageWalls(level)
	for _, dw := range h.doorways {
		if !dw.Open {
			lx, ly := dw.X-h.OX, dw.Y-h.OY
			v := world.TileVariantAt("rubble_pile", dw.X, dw.Y, HullDeck) // a doorway the old outer hull did not have
			if !h.coreEdge(lx, ly) {
				v = h.variant("rubble_pile", lx, ly)
			}
			level.SetMiddle(dw.X, dw.Y, HullDeck, "rubble_pile", v)
		}
	}
	placeShipHold(level, h.hold[0], h.hold[1], h.hold[2], owner)
	for _, f := range h.fixtures {
		e, err := factory.Create(f.Blueprint, f.At[0], f.At[1], f.At[2])
		if err != nil {
			log.Printf("[ship] fixture %s: %v", f.Blueprint, err)
			continue
		}
		if e.HasComponent(components.Storage) {
			e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = owner
		}
		level.AddEntity(e)
	}
	if at, ok := h.AirlockSpot(); ok {
		SealedAirlock(level, at[0], at[1], at[2], h.airOut[0], h.airOut[1])
	}
	return level
}

// damageWalls turns 1 in wallDamageOneIn of the inner walls (never the
// outer hull, never an open doorway) into rubble walls the player must
// clear: a wall run up and down is a vertical rubble wall (facing the
// room on its open side), any other a horizontal one.
func (h *Hull) damageWalls(level *world.Level) {
	at := func(x, y int) byte {
		if x < 0 || y < 0 || y >= len(h.grid) || x >= len(h.grid[0]) {
			return glyphVoid
		}
		return h.grid[y][x]
	}
	for ly, row := range h.grid {
		for lx, c := range row {
			if !isWallish(c) || h.outer(lx, ly) {
				continue
			}
			if h.drawn(lx, ly) {
				if rand.Intn(wallDamageOneIn) != 0 || c == glyphOpen {
					continue
				}
			} else if hashRoll(lx, ly, wallDamageOneIn) != 0 || c == glyphOpen {
				continue // outside the core: a damage roll hashed from its place
			}
			x, y := h.OX+lx, h.OY+ly
			name := "rubble_wall_h"
			if isWallish(at(lx, ly-1)) && isWallish(at(lx, ly+1)) && !isWallish(at(lx-1, ly)) && !isWallish(at(lx+1, ly)) {
				if middleEmpty(level, x+1, y) {
					name = "rubble_wall_vl"
				} else {
					name = "rubble_wall_vr"
				}
			}
			level.SetMiddle(x, y, HullDeck, name, h.variant(name, lx, ly))
		}
	}
}
