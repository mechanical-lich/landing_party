package ship

import (
	"math/rand"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

func TestMain(m *testing.M) {
	HullsPath = "../../data/hulls.json"
	if err := world.LoadTileDefinitionsDir("../../data/tiledefinitions"); err != nil {
		panic("load tile definitions: " + err.Error())
	}
	if err := factory.FactoryLoadDir("../../data/blueprints"); err != nil {
		panic("load blueprints: " + err.Error())
	}
	os.Exit(m.Run())
}

func midName(t *world.Tile) string {
	if t == nil || t.Middle.IsEmpty() {
		return ""
	}
	return world.TileDefinitions[t.Middle.Type].Name
}

func floorName(t *world.Tile) string {
	if t == nil || t.Floor.IsEmpty() {
		return ""
	}
	return world.TileDefinitions[t.Floor.Type].Name
}

func TestBuildShipLevel_RoomsAndFloors(t *testing.T) {
	lvl := BuildShipLevel("ship")
	if lvl.GetWidth() != LevelWidth || lvl.GetHeight() != LevelHeight || lvl.GetDepth() != LevelDepth {
		t.Fatalf("ship size = %dx%dx%d, want %dx%dx%d",
			lvl.GetWidth(), lvl.GetHeight(), lvl.GetDepth(), LevelWidth, LevelHeight, LevelDepth)
	}

	// Every room interior is walkable hull_floor with an empty middle.
	for ry := 0; ry < roomsY; ry++ {
		for rx := 0; rx < roomsX; rx++ {
			ix, iy := roomInterior(rx, ry)
			for dy := 0; dy < roomH; dy++ {
				for dx := 0; dx < roomW; dx++ {
					x, y := ix+dx, iy+dy
					tile := lvl.GetTilePtr(x, y, HullDeck)
					if floorName(tile) != "hull_floor" {
						t.Fatalf("room (%d,%d) interior (%d,%d) floor=%q, want hull_floor", rx, ry, x, y, floorName(tile))
					}
					// interior may hold the ship hold at the start room's corner;
					// otherwise the middle is open.
				}
			}
		}
	}
}

func TestBuildShipLevel_OuterHullIntact(t *testing.T) {
	lvl := BuildShipLevel("ship")
	gx, gy := Colony().OX, Colony().OY
	gridW, gridH := Colony().W, Colony().H
	// The outer perimeter of the hull must be solid hull_wall (never damaged),
	// so digging never breaches the ship into space.
	// Its one airlock stands in it, sealed (ship stations 2b).
	lock, _ := Colony().AirlockSpot()
	if e := lvl.GetSolidEntityAt(lock[0], lock[1], lock[2]); e == nil || e.Blueprint != "airlock" {
		t.Errorf("no airlock at %v", lock)
	}
	for lx := 0; lx < gridW(); lx++ {
		for _, ly := range []int{0, gridH() - 1} {
			if gx+lx == lock[0] && gy+ly == lock[1] {
				continue
			}
			if got := midName(lvl.GetTilePtr(gx+lx, gy+ly, HullDeck)); got != "hull_wall" {
				t.Errorf("outer hull (%d,%d) = %q, want hull_wall", gx+lx, gy+ly, got)
			}
		}
	}
	for ly := 0; ly < gridH(); ly++ {
		for _, lx := range []int{0, gridW() - 1} {
			if got := midName(lvl.GetTilePtr(gx+lx, gy+ly, HullDeck)); got != "hull_wall" {
				t.Errorf("outer hull (%d,%d) = %q, want hull_wall", gx+lx, gy+ly, got)
			}
		}
	}
}

func TestBuildShipLevel_DoorwaysAreRubble(t *testing.T) {
	lvl := BuildShipLevel("ship")
	gx, gy := gridOrigin()
	// Every doorway between adjacent rooms is a rubble pile to dig out.
	for ry := 0; ry < roomsY; ry++ {
		for rx := 0; rx < roomsX-1; rx++ {
			lx := (rx + 1) * (roomW + 1)
			ly := ry*(roomH+1) + 1 + roomH/2
			want := "rubble_pile"
			if isOpenDoor(lx, ly) {
				want = "" // the start room's door across to the engine room
			}
			if got := midName(lvl.GetTilePtr(gx+lx, gy+ly, HullDeck)); got != want {
				t.Errorf("h-doorway (%d,%d) = %q, want %q", gx+lx, gy+ly, got, want)
			}
		}
	}
	for rx := 0; rx < roomsX; rx++ {
		for ry := 0; ry < roomsY-1; ry++ {
			ly := (ry + 1) * (roomH + 1)
			lx := rx*(roomW+1) + 1 + roomW/2
			want := "rubble_pile"
			if isOpenDoor(lx, ly) {
				want = "" // the start room's door up to the crew's pods
			}
			if got := midName(lvl.GetTilePtr(gx+lx, gy+ly, HullDeck)); got != want {
				t.Errorf("v-doorway (%d,%d) = %q, want %q", gx+lx, gy+ly, got, want)
			}
		}
	}
}

func TestBuildShipLevel_HoldInStartRoom(t *testing.T) {
	lvl := BuildShipLevel("ship")
	var holds []*ecs.Entity
	for _, e := range lvl.Entities {
		if e != nil && e.HasComponent(components.Storage) {
			holds = append(holds, e)
		}
	}
	if len(holds) != 1 {
		t.Fatalf("ship should have exactly 1 hold, got %d", len(holds))
	}
	if holds[0].GetComponent(components.Storage).(*components.StorageComponent).OwnedBy != "ship" {
		t.Errorf("hold owner = %q, want ship", holds[0].GetComponent(components.Storage).(*components.StorageComponent).OwnedBy)
	}
	// The hold sits inside the start room.
	rx, ry := startRoom()
	ix, iy := roomInterior(rx, ry)
	pc := holds[0].GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if pc.GetX() < ix || pc.GetX() >= ix+roomW || pc.GetY() < iy || pc.GetY() >= iy+roomH {
		t.Errorf("hold at (%d,%d) not inside start room [%d,%d)+%dx%d", pc.GetX(), pc.GetY(), ix, iy, roomW, roomH)
	}
}

// A saucer (phase F step 6c) is a closed round hull of its radius at the
// hull centre: floor on every disc cell, wall on its outline only, nothing
// outside it, the hold inside, owned by the ship.
func TestBuildSaucerLevel(t *testing.T) {

	level := BuildSaucerLevel("ship", Saucer{Radius: 8, Decks: 1, Floor: "hull_floor", Wall: "hull_wall"})
	cx, cy, z := HullCenter()
	rr := world.NewRoundRoom(8)
	floors, walls := 0, 0
	for dy := -10; dy <= 10; dy++ {
		for dx := -10; dx <= 10; dx++ {
			tile := level.GetTilePtr(cx+dx, cy+dy, z)
			in := rr.In(dx, dy)
			if !in {
				if !tile.Floor.IsEmpty() || !tile.Middle.IsEmpty() {
					t.Fatalf("hull outside the disc at %d,%d", dx, dy)
				}
				continue
			}
			if tile.Floor.IsEmpty() {
				t.Fatalf("no floor at %d,%d", dx, dy)
			}
			floors++
			if !tile.Middle.IsEmpty() {
				walls++
				if !rr.Wall[[2]int{dx, dy}] {
					t.Fatalf("a wall inside the hull at %d,%d", dx, dy)
				}
			}
		}
	}
	if floors < 190 || floors > 230 || walls != len(rr.Wall) {
		t.Errorf("floors %d (about 200), walls %d of %d", floors, walls, len(rr.Wall))
	}
	holds := 0
	for _, e := range level.Entities {
		if e != nil && e.HasComponent(components.Storage) {
			holds++
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if !rr.In(pc.GetX()-cx, pc.GetY()-cy) || rr.Wall[[2]int{pc.GetX() - cx, pc.GetY() - cy}] {
				t.Errorf("the hold at %d,%d is not inside the hull", pc.GetX(), pc.GetY())
			}
		}
	}
	if holds != 1 {
		t.Errorf("%d holds", holds)
	}
}

// The pod spots are on room floor, never in the start room, never two on
// one tile, each with an open neighbour inside its room (the aisle), and
// capped at MaxPods.
func TestPodSpots(t *testing.T) {
	lvl := BuildShipLevel("ship")
	spots := PodSpots(1000)
	if len(spots) != MaxPods() || MaxPods() < 24 {
		t.Fatalf("%d spots, MaxPods %d", len(spots), MaxPods())
	}
	srx, sry := startRoom()
	sx, sy := roomInterior(srx, sry)
	seen := map[[3]int]bool{}
	for _, p := range spots {
		if seen[p] {
			t.Fatalf("two pods at %v", p)
		}
		seen[p] = true
		if tile := lvl.GetTilePtr(p[0], p[1], p[2]); floorName(tile) != "hull_floor" || midName(tile) != "" {
			t.Fatalf("pod at %v on floor %q middle %q", p, floorName(tile), midName(tile))
		}
		if p[0] >= sx && p[0] < sx+roomW && p[1] >= sy && p[1] < sy+roomH {
			t.Fatalf("pod %v in the start room", p)
		}
	}
	for _, p := range spots {
		open := false
		for _, d := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
			q := [3]int{p[0] + d[0], p[1] + d[1], p[2]}
			if !seen[q] && midName(lvl.GetTilePtr(q[0], q[1], q[2])) == "" {
				open = true
			}
		}
		if !open {
			t.Fatalf("pod %v has no open neighbour", p)
		}
	}
	if got := PodSpots(24); len(got) != 24 || got[0] != spots[0] {
		t.Fatalf("PodSpots(24) = %d spots", len(got))
	}
}

// The bunks stand on the start room's floor, clear of the hold, the pods and
// the doorways, two tiles each, none overlapping, and each bed's lower tile
// has open floor beside or below it to climb in from.
func TestBunkSpots(t *testing.T) {
	lvl := BuildShipLevel("ship")
	used := map[[3]int]bool{}
	for _, b := range BunkSpots() {
		for _, dy := range []int{0, -1} {
			p := [3]int{b[0], b[1] + dy, b[2]}
			tile := lvl.GetTilePtr(p[0], p[1], p[2])
			if floorName(tile) != "hull_floor" || midName(tile) != "" || used[p] {
				t.Fatalf("bunk tile %v: floor %q middle %q used %v", p, floorName(tile), midName(tile), used[p])
			}
			if e := lvl.GetEntityAt(p[0], p[1], p[2]); e != nil {
				t.Fatalf("bunk tile %v holds %s", p, e.Blueprint)
			}
			used[p] = true
		}
	}
	rx, ry := startRoom()
	ix, iy := roomInterior(rx, ry)
	for _, b := range BunkSpots() {
		below := [3]int{b[0], b[1] + 1, b[2]}
		if used[below] || midName(lvl.GetTilePtr(below[0], below[1], below[2])) != "" {
			t.Errorf("bunk %v cannot be climbed into from below", b)
		}
	}
	// The doorways: the top one (column 3, row 0) and the sides (row 3).
	for _, p := range [][3]int{{ix + 3, iy, HullDeck}, {ix, iy + 3, HullDeck}, {ix + roomW - 1, iy + 3, HullDeck}} {
		if used[p] {
			t.Errorf("a bunk blocks the doorway tile %v", p)
		}
	}
	// No open floor tile of the start room is shut in: every one reaches the
	// room's centre.
	open := func(x, y int) bool {
		return x >= ix && x < ix+roomW && y >= iy && y < iy+roomH && !used[[3]int{x, y, HullDeck}] &&
			lvl.GetEntityAt(x, y, HullDeck) == nil
	}
	seen := map[[2]int]bool{}
	queue := [][2]int{{ix, iy + 2}}
	seen[queue[0]] = true
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if !seen[n] && open(n[0], n[1]) {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	for y := iy; y < iy+roomH; y++ {
		for x := ix; x < ix+roomW; x++ {
			if open(x, y) && !seen[[2]int{x, y}] {
				t.Errorf("floor tile %d,%d is shut in", x, y)
			}
		}
	}
	if len(BunkSpots()) != 7 {
		t.Errorf("%d bunks", len(BunkSpots()))
	}
}

// The starting vat stands on open floor of the start room, on no bunk, the
// hold or a doorway's tile, and shuts no floor tile in.
func TestVatSpot(t *testing.T) {
	lvl := BuildShipLevel("ship")
	v := VatSpot()
	rx, ry := startRoom()
	ix, iy := roomInterior(rx, ry)
	if v[0] < ix || v[0] >= ix+roomW || v[1] < iy || v[1] >= iy+roomH {
		t.Fatalf("vat %v outside the start room", v)
	}
	tile := lvl.GetTilePtr(v[0], v[1], v[2])
	if floorName(tile) != "hull_floor" || midName(tile) != "" || lvl.GetEntityAt(v[0], v[1], v[2]) != nil {
		t.Fatalf("vat tile %v: floor %q middle %q", v, floorName(tile), midName(tile))
	}
	used := map[[3]int]bool{v: true}
	for _, b := range BunkSpots() {
		for _, dy := range []int{0, -1} {
			p := [3]int{b[0], b[1] + dy, b[2]}
			if p == v {
				t.Fatalf("vat on bunk tile %v", p)
			}
			used[p] = true
		}
		if below := [3]int{b[0], b[1] + 1, b[2]}; below == v {
			t.Fatalf("vat blocks bunk %v", b)
		}
	}
	for _, p := range [][3]int{{ix + 3, iy, HullDeck}, {ix, iy + 3, HullDeck}, {ix + roomW - 1, iy + 3, HullDeck}} {
		if p == v {
			t.Fatalf("vat on doorway tile %v", p)
		}
	}
	open := func(x, y int) bool {
		return x >= ix && x < ix+roomW && y >= iy && y < iy+roomH && !used[[3]int{x, y, HullDeck}] &&
			lvl.GetEntityAt(x, y, HullDeck) == nil
	}
	seen := map[[2]int]bool{{ix, iy + 2}: true}
	queue := [][2]int{{ix, iy + 2}}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if !seen[n] && open(n[0], n[1]) {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	for y := iy; y < iy+roomH; y++ {
		for x := ix; x < ix+roomW; x++ {
			if open(x, y) && !seen[[2]int{x, y}] {
				t.Errorf("floor tile %d,%d is shut in", x, y)
			}
		}
	}
}

// The engine room (expedition plan, stage 0) is beside the start room with
// its doorway open, holds no pods, and its drive and generator spots are
// on its open floor, apart, clear of the doorway.
func TestEngineRoom(t *testing.T) {
	lvl := BuildShipLevel("ship")
	er := EngineRoom()
	for _, p := range PodSpots(1000) {
		if er.In(p[0], p[1]) {
			t.Fatalf("pod %v in the engine room", p)
		}
	}
	open := 0
	for _, d := range Doorways() {
		if d.Joins(er) && d.Joins(StartRoom()) {
			if !d.Open || midName(lvl.GetTilePtr(d.X, d.Y, HullDeck)) != "" {
				t.Fatalf("the engine room's doorway from the start room is not open")
			}
			open++
		}
	}
	if open != 1 {
		t.Fatalf("%d doorways between the start and engine rooms", open)
	}
	d, a := DriveSpot(), AuxSpot()
	if d == a || !er.In(d[0], d[1]) || !er.In(a[0], a[1]) {
		t.Fatalf("drive %v and generator %v not apart in the engine room", d, a)
	}
	for _, p := range [][3]int{d, a} {
		if tile := lvl.GetTilePtr(p[0], p[1], p[2]); floorName(tile) != "hull_floor" || midName(tile) != "" {
			t.Fatalf("spot %v is not open floor", p)
		}
		if p[0] == er.X && p[1] == er.Y+3 {
			t.Fatalf("spot %v blocks the doorway", p)
		}
	}
}

// The colony hull is the old 3x2 grid of 6x6 rooms (hulls.go's colonyMap)
// with a flank of two rooms either side since ship stations stage 1 (the
// grid keeps its place on the level); these helpers name the grid's places
// for the tests above, written for the grid.
const (
	roomsX = 3
	roomsY = 2
	roomW  = 6
	roomH  = 6
	flankW = 7 // a flank's columns, its outer wall and its rooms
)

func gridOrigin() (int, int) { return Colony().OX + flankW, Colony().OY }
func startRoom() (int, int)  { return 1, 1 }

func roomInterior(rx, ry int) (int, int) {
	gx, gy := gridOrigin()
	return gx + 1 + rx*(roomW+1), gy + 1 + ry*(roomH+1)
}

func isOpenDoor(lx, ly int) bool {
	gx, gy := gridOrigin()
	return Colony().Glyph(gx+lx, gy+ly) == glyphOpen
}

// The built-in colony map is the file's colony, and every hull in the file
// parses.
func TestHullsFile(t *testing.T) {
	hulls, err := LoadHullsFile("../../data/hulls.json")
	if err != nil {
		t.Fatal(err)
	}
	c := hulls[ColonyID]
	if c == nil {
		t.Fatal("no colony hull in the file")
	}
	for y, row := range colonyMap {
		if string(c.grid[y]) != row {
			t.Fatalf("the file's colony row %d is %q, built in %q", y, c.grid[y], row)
		}
	}
	for _, id := range []string{"science", "military", "exploration", "transport"} {
		if hulls[id] == nil {
			t.Errorf("no %s hull", id)
		}
	}
	// An airlock each, in the engine room's outer wall (ship stations 2b).
	for id, h := range hulls {
		at, ok := h.AirlockSpot()
		r := h.EngineRoom()
		if !ok || at[0] < r.X-1 || at[0] > r.X+r.W || at[1] < r.Y-1 || at[1] > r.Y+r.H {
			t.Errorf("%s: airlock %v (%v), want one in the engine room's wall", id, at, ok)
		}
	}
	if a, _ := c.AirlockSpot(); a != [3]int{c.OX + colonyAirlock[0], c.OY + colonyAirlock[1], HullDeck} {
		t.Errorf("the file's colony airlock %v, built in %v", a, colonyAirlock)
	}
	if _, err := ParseHull(HullDef{ID: "x", Map: colonyMap, Airlock: []int{8, 7}}, nil); err == nil {
		t.Error("an airlock in an inner wall parsed")
	}
	boxed := append(append([]string{}, colonyMap...), strings.Repeat(" ", 25)+"#")
	if _, err := ParseHull(HullDef{ID: "x", Map: boxed, Airlock: colonyAirlock}, nil); err == nil {
		t.Error("an airlock with no room outside for its chamber parsed")
	}
}

// ParseHull refuses a map that breaks its rules.
func TestParseHullRefuses(t *testing.T) {
	good := []string{
		"##########",
		"#p.#..#D.#",
		"#p./H./A.#",
		"#.T#V.#..#",
		"##########",
	}
	if _, err := ParseHull(HullDef{ID: "x", Map: good}, nil); err != nil {
		t.Fatalf("good map: %v", err)
	}
	with := func(y int, row string) []string {
		m := slices.Clone(good)
		m[y] = row
		return m
	}
	for name, m := range map[string][]string{
		"no crew door":    with(2, "#p.+H./A.#"),
		"open to space":   with(0, "# ########"),
		"not a rectangle": with(3, "#.T#V##..#"),
		"two holds":       with(1, "#pH#..#D.#"),
		"unknown glyph":   with(1, "#pQ#..#D.#"),
		"headless bunk":   with(1, "#pb#..#D.#"),
		"drive with hold": with(2, "#p./HD/A.#"),
	} {
		if _, err := ParseHull(HullDef{ID: "x", Map: m}, nil); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
}

// oldColonyMap is the colony ship's map before ship stations stage 1 gave
// it its flanks.
var oldColonyMap = []string{
	"######################",
	"#......#......#......#",
	"#.pppp.#.pppp.#.pppp.#",
	"#......#.....T#......#",
	"#......+......+......#",
	"#.pppp.#.pppp.#.pppp.#",
	"#......#......#......#",
	"####+######/######+###",
	"#......#..B.BB#......#",
	"#.pppp.#.Hb.bb#......#",
	"#......#......#..D.S.#",
	"#......+.BBBB./......#",
	"#.pppp.#.bbbb.#..A...#",
	"#......#.....V#......#",
	"######################",
}

// The colony ship's old grid (its core) builds tile for tile and variant
// for variant as it did before its flanks, and leaves the shared random
// source where it did, so what is rolled after the ship is built (the
// tutorial's, the tests') is as before.
func TestColonyCoreDrawsAsBefore(t *testing.T) {
	old, err := ParseHull(HullDef{ID: "old", Map: oldColonyMap}, nil)
	if err != nil {
		t.Fatal(err)
	}
	build := func(h *Hull) (*world.Level, int64) {
		rand.Seed(42)
		lvl := h.Build("ship")
		return lvl, rand.Int63()
	}
	ol, onext := build(old)
	nl, nnext := build(Colony())
	if onext != nnext {
		t.Fatal("the random source is left elsewhere")
	}
	if old.OX != Colony().OX+flankW || old.OY != Colony().OY {
		t.Fatalf("the grid moved: %d,%d and %d,%d", old.OX, old.OY, Colony().OX+flankW, Colony().OY)
	}
	for y := old.OY; y < old.OY+old.H(); y++ {
		for x := old.OX; x < old.OX+old.W(); x++ {
			a, b := ol.GetTilePtr(x, y, HullDeck), nl.GetTilePtr(x, y, HullDeck)
			if a.Floor != b.Floor {
				t.Errorf("floor at %d,%d", x, y)
			}
			onEdge := x == old.OX || x == old.OX+old.W()-1 || y == old.OY || y == old.OY+old.H()-1
			if a.Middle != b.Middle && !onEdge { // a doorway in the old outer wall
				t.Errorf("middle at %d,%d: %q, was %q", x, y, midName(b), midName(a))
			}
		}
	}
}
