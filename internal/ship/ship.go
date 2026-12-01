// Package ship builds and manages The Ship — the campaign's always-loaded home
// base level where colonists not beamed down live. See
// docs/developer/the_ship.md.
package ship

import (
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// Ship level dimensions. The level is large (100x100x4) so the ship can grow,
// but the starting structure is a compact grid of rooms stamped at the centre of
// the bottom deck — the rest is empty void to build out into.
const (
	LevelWidth  = 100
	LevelHeight = 100
	LevelDepth  = 4
	HullDeck    = 0

	// The starting hull is a roomsX × roomsY grid of rooms, each roomW × roomH
	// interior, separated by 1-tile walls. Doorways between rooms are blocked by
	// rubble, and some interior walls are damaged (rubble walls) — the player
	// digs it all out to connect the rooms (onboarding to the dig/build loop).
	roomsX = 3
	roomsY = 2
	roomW  = 6
	roomH  = 6

	// wallDamageOneIn: 1-in-N interior wall tiles start as a damaged (rubble)
	// wall the player must clear.
	wallDamageOneIn = 4
)

// gridW/gridH are the total footprint of the room grid (rooms + separating
// walls + outer hull).
func gridW() int { return roomsX*roomW + (roomsX + 1) }
func gridH() int { return roomsY*roomH + (roomsY + 1) }

// gridOrigin is the top-left corner of the room grid, centred in the level.
func gridOrigin() (int, int) {
	return (LevelWidth - gridW()) / 2, (LevelHeight - gridH()) / 2
}

// roomInterior returns the top-left interior floor tile of room (rx, ry).
func roomInterior(rx, ry int) (int, int) {
	gx, gy := gridOrigin()
	return gx + 1 + rx*(roomW+1), gy + 1 + ry*(roomH+1)
}

// startRoom is the room the crew and ship hold begin in.
func startRoom() (int, int) { return roomsX / 2, roomsY / 2 }

// HullCenter returns the centre tile of the starting room (crew spawn + camera).
func HullCenter() (x, y, z int) {
	rx, ry := startRoom()
	ix, iy := roomInterior(rx, ry)
	return ix + roomW/2, iy + roomH/2, HullDeck
}

// BuildShipLevel constructs the ship level: a large void with a grid of rooms
// (hull_floor enclosed by hull_wall) at the centre of the bottom deck. Doorways
// between adjacent rooms are blocked with rubble, some interior walls are
// damaged, and the ship hold (owned by storageOwner) sits in the start room.
// Colonists are placed by the caller.
func BuildShipLevel(storageOwner string) *world.Level {
	level := world.NewLevel(LevelWidth, LevelHeight, LevelDepth)
	gx, gy := gridOrigin()

	// Paint the grid: floor everywhere, hull_wall on the separating grid lines.
	for ly := 0; ly < gridH(); ly++ {
		for lx := 0; lx < gridW(); lx++ {
			x, y := gx+lx, gy+ly
			level.SetFloor(x, y, HullDeck, "hull_floor", world.RandomTileVariant("hull_floor"))
			if isWallCell(lx, ly) && !isOpenDoor(lx, ly) {
				level.SetMiddle(x, y, HullDeck, "hull_wall", world.RandomTileVariant("hull_wall"))
			}
		}
	}

	damageWalls(level)   // some interior walls become oriented rubble walls
	placeDoorways(level) // rubble blocks the passage between adjacent rooms

	rx, ry := startRoom()
	ix, iy := roomInterior(rx, ry)
	placeShipHold(level, ix+1, iy+1, HullDeck, storageOwner)
	return level
}

// isOpenDoor reports whether grid-local (lx, ly) is one of the doorways
// the hull starts with open: from the start room up into the room above it,
// where the crew's own pods stand (ftl_travel_plan.md, stage 1: a person
// walks back to a pod, so the first pods must be reachable without
// digging), and from the start room across into the engine room, where the
// FTL drive stands (expedition_setup_plan.md, stage 0: the drive is
// repaired by ordinary work, so it must be reachable without digging).
func isOpenDoor(lx, ly int) bool {
	rx, ry := startRoom()
	if ry > 0 && ly == ry*(roomH+1) && lx == rx*(roomW+1)+1+roomW/2 {
		return true
	}
	ex, ey := engineRoom()
	return ey == ry && ex == rx+1 && lx == ex*(roomW+1) && ly == ry*(roomH+1)+1+roomH/2
}

// engineRoom is the room the FTL drive stands in (expedition_setup_plan.md,
// stage 0): beside the start room, to its right, where the fifth pod room
// was.
func engineRoom() (int, int) {
	rx, ry := startRoom()
	return rx + 1, ry
}

// isWallCell reports whether grid-local (lx, ly) falls on a separating wall line.
func isWallCell(lx, ly int) bool {
	return lx%(roomW+1) == 0 || ly%(roomH+1) == 0
}

// damageWalls converts a fraction of the *interior* walls (never the outer hull)
// into oriented rubble walls the player must clear.
func damageWalls(level *world.Level) {
	gx, gy := gridOrigin()
	for ly := 1; ly < gridH()-1; ly++ {
		for lx := 1; lx < gridW()-1; lx++ {
			wallCol := lx%(roomW+1) == 0
			wallRow := ly%(roomH+1) == 0
			if !wallCol && !wallRow {
				continue // room interior, not a wall
			}
			if rand.Intn(wallDamageOneIn) != 0 || isOpenDoor(lx, ly) {
				continue
			}
			x, y := gx+lx, gy+ly
			name := "rubble_wall_h" // horizontal walls and junctions
			if wallCol && !wallRow {
				// Vertical wall: "left-facing" sits on the left side of a room
				// (open floor to its right); "right-facing" on the right side.
				if middleEmpty(level, x+1, y) {
					name = "rubble_wall_vl"
				} else {
					name = "rubble_wall_vr"
				}
			}
			level.SetMiddle(x, y, HullDeck, name, world.RandomTileVariant(name))
		}
	}
}

// placeDoorways drops a rubble pile in the wall between each pair of adjacent
// rooms — the "door" the player clears to open the passage.
func placeDoorways(level *world.Level) {
	gx, gy := gridOrigin()
	rubble := func(lx, ly int) {
		level.SetMiddle(gx+lx, gy+ly, HullDeck, "rubble_pile", world.RandomTileVariant("rubble_pile"))
	}
	// Vertical shared walls (horizontally-adjacent rooms).
	for ry := 0; ry < roomsY; ry++ {
		for rx := 0; rx < roomsX-1; rx++ {
			lx := (rx + 1) * (roomW + 1)
			ly := ry*(roomH+1) + 1 + roomH/2
			if isOpenDoor(lx, ly) {
				continue
			}
			rubble(lx, ly)
		}
	}
	// Horizontal shared walls (vertically-adjacent rooms).
	for rx := 0; rx < roomsX; rx++ {
		for ry := 0; ry < roomsY-1; ry++ {
			ly := (ry + 1) * (roomH + 1)
			lx := rx*(roomW+1) + 1 + roomW/2
			if isOpenDoor(lx, ly) {
				continue
			}
			rubble(lx, ly)
		}
	}
}

// middleEmpty reports whether the tile's Middle slot is empty (an open room
// interior rather than a wall).
func middleEmpty(level *world.Level, x, y int) bool {
	t := level.GetTilePtr(x, y, HullDeck)
	return t != nil && t.Middle.IsEmpty()
}

// placeShipHold spawns the ship's starting hold — a Teleporter Storage (the beam
// staging pad, high capacity) owned by owner at (x,y,z).
func placeShipHold(level *world.Level, x, y, z int, owner string) {
	e, err := factory.Create("teleporter", x, y, z)
	if err != nil {
		return
	}
	if e.HasComponent(components.Storage) {
		e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = owner
	}
	level.AddEntity(e)
}

// Saucer is a round hull (phase F step 6c, the greys' ship): Decks decks
// from HullDeck, each a bordered disc of Radius round HullCenter, of the
// Floor and Wall tiles.
type Saucer struct {
	Radius      int
	Decks       int
	Floor, Wall string
}

// BuildSaucerLevel is BuildShipLevel for a saucer: the same level, the hull
// a round room (world.RoundRoom, as a rival's landed saucer is carved) at
// the centre, the hold (owned by storageOwner) by the hull centre. Decks
// above the first have no stairs yet (step 6d adds them with Add deck).
func BuildSaucerLevel(storageOwner string, s Saucer) *world.Level {
	level := world.NewLevel(LevelWidth, LevelHeight, LevelDepth)
	cx, cy, _ := HullCenter()
	rr := world.NewRoundRoom(s.Radius)
	for d := 0; d < max(s.Decks, 1) && rr != nil && HullDeck+d < LevelDepth; d++ {
		rr.Carve(level, cx, cy, HullDeck+d, s.Wall, s.Floor)
	}
	placeShipHold(level, cx-2, cy-2, HullDeck, storageOwner)
	return level
}

// podRooms is the order the stasis pods fill the hull's rooms: the room
// above the start room first (its doorway is open: the crew's own pods,
// reachable without digging), then the rest of the top row, then the
// bottom row's left side (the start room, bottom middle, holds the bunks
// and the hold; the bottom right is the engine room since
// expedition_setup_plan.md stage 0).
var podRooms = [][2]int{{1, 0}, {0, 0}, {2, 0}, {0, 1}}

// podsPerRoom is a room's pods: two rows of four (interior rows 1 and
// roomH-2, columns 1 to 4), so an aisle runs round every pod.
const podsPerRoom = 8

// MaxPods is how many pods the starting hull has room for.
func MaxPods() int { return len(podRooms) * podsPerRoom }

// PodSpots is the tiles of n stasis pods (colonist lives, stage 0), at most
// MaxPods, in fill order: room by room (podRooms), each room's back row then
// its front row, left to right.
func PodSpots(n int) [][3]int {
	var out [][3]int
	for _, r := range podRooms {
		ix, iy := roomInterior(r[0], r[1])
		for _, dy := range []int{1, roomH - 2} {
			for dx := 1; dx <= 4; dx++ {
				if len(out) >= n {
					return out
				}
				out = append(out, [3]int{ix + dx, iy + dy, HullDeck})
			}
		}
	}
	return out
}

// BunkSpots is where the starting hull's beds go (colonist lives: a human
// ship sleeps its crew in beds). A bed is one tile wide and two long and is
// placed by its lower tile, which a sleeper must reach from beside or below.
// In the start room: three in the back rows (0 and 1) at columns 2, 4 and
// 5, clear of the hold (column 1), the top doorway (column 3) and the tile
// behind the hold (reached down column 0), entered from row 2; four in rows
// 3 and 4 (columns 1 to 4, clear of the side doorways in row 3), entered
// from row 5. Rows 2 and 5 and the side columns stay open, and no floor
// tile is shut in.
func BunkSpots() [][3]int {
	rx, ry := startRoom()
	ix, iy := roomInterior(rx, ry)
	var out [][3]int
	for _, dx := range []int{2, 4, 5} {
		out = append(out, [3]int{ix + dx, iy + 1, HullDeck})
	}
	for dx := 1; dx <= 4; dx++ {
		out = append(out, [3]int{ix + dx, iy + 4, HullDeck})
	}
	return out
}

// ShieldSpot is where the starting hull's transit shield stands
// (ftl_travel_plan.md, stage 4): in the crew's pod room above the start
// room, at the end of the aisle between its two rows of pods (interior
// column 5, row 2), clear of every pod's open side.
func ShieldSpot() [3]int {
	r := podRooms[0]
	ix, iy := roomInterior(r[0], r[1])
	return [3]int{ix + roomW - 1, iy + 2, HullDeck}
}

// VatSpot is where the starting hull's algae vat stands (farming_plan.md,
// decision 7): in the start room's bottom right corner (interior column 5,
// row 5), clear of the bunks' sides, the hold and the doorways, where the
// crew wake and a Farmer reaches it without crossing the room (the room
// above is reached through one doorway the waking crew can stand in).
func VatSpot() [3]int {
	rx, ry := startRoom()
	ix, iy := roomInterior(rx, ry)
	return [3]int{ix + roomW - 1, iy + roomH - 1, HullDeck}
}

// Rooms (expedition_setup_plan.md, stage 0: the damaged opening rolls its
// damage by room).

// Room is one of the hull's rooms: its grid place and its interior.
type Room struct {
	RX, RY int // the room's place in the grid
	X, Y   int // its top-left interior tile
	W, H   int // its interior size
}

// In reports whether (x, y) is inside the room's interior.
func (r Room) In(x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

func roomAt(rx, ry int) Room {
	ix, iy := roomInterior(rx, ry)
	return Room{RX: rx, RY: ry, X: ix, Y: iy, W: roomW, H: roomH}
}

// PodRooms is the hull's pod rooms in fill order: the first is the crew's
// own (its doorway open).
func PodRooms() []Room {
	out := make([]Room, 0, len(podRooms))
	for _, r := range podRooms {
		out = append(out, roomAt(r[0], r[1]))
	}
	return out
}

// StartRoom is the room the crew wake in, with the hold and the bunks.
func StartRoom() Room { return roomAt(startRoom()) }

// EngineRoom is the room the FTL drive stands in.
func EngineRoom() Room { return roomAt(engineRoom()) }

// Doorway is a gap in a shared wall between two rooms.
type Doorway struct {
	X, Y int    // the doorway tile
	A, B [2]int // the grid places of the two rooms it joins
	Open bool   // it starts open (no rubble)
}

// Doorways is every doorway between adjacent rooms, in a fixed order.
func Doorways() []Doorway {
	gx, gy := gridOrigin()
	var out []Doorway
	for ry := 0; ry < roomsY; ry++ {
		for rx := 0; rx < roomsX-1; rx++ {
			lx := (rx + 1) * (roomW + 1)
			ly := ry*(roomH+1) + 1 + roomH/2
			out = append(out, Doorway{X: gx + lx, Y: gy + ly, A: [2]int{rx, ry}, B: [2]int{rx + 1, ry}, Open: isOpenDoor(lx, ly)})
		}
	}
	for rx := 0; rx < roomsX; rx++ {
		for ry := 0; ry < roomsY-1; ry++ {
			ly := (ry + 1) * (roomH + 1)
			lx := rx*(roomW+1) + 1 + roomW/2
			out = append(out, Doorway{X: gx + lx, Y: gy + ly, A: [2]int{rx, ry}, B: [2]int{rx, ry + 1}, Open: isOpenDoor(lx, ly)})
		}
	}
	return out
}

// Joins reports whether the doorway opens into room r.
func (d Doorway) Joins(r Room) bool {
	p := [2]int{r.RX, r.RY}
	return d.A == p || d.B == p
}

// DriveSpot is where the FTL drive stands: the middle of the engine room
// (interior column 2, row 2), with open floor all round it.
func DriveSpot() [3]int {
	r := EngineRoom()
	return [3]int{r.X + 2, r.Y + 2, HullDeck}
}

// AuxSpot is where the auxiliary generator stands: in the engine room
// below the drive (interior column 2, row 4), so the room's two machines
// read together and the doorway (row 3, column 0) stays clear.
func AuxSpot() [3]int {
	r := EngineRoom()
	return [3]int{r.X + 2, r.Y + 4, HullDeck}
}
