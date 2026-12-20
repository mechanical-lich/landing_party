package world

// Shipyards (getting_a_ship_plan.md, section 5 and stage 4): a yard is a
// fixed rectangle of yard floor on one deck of a site's level, the size of
// the hulls it can launch. The player lays it out with a size; its tiles
// are built as any floor is; a hull is built on them; a launch moves what
// is built there into a ship's deck and leaves the tiles bare. The level
// keeps its yards (saved with it, SaveData.Yards): the rectangle is what
// the launch moves, whatever stands on it.

import "github.com/mechanical-lich/ml-rogue-lib/pkg/rllayered"

// YardFloor is the yard's own floor tile.
const YardFloor = "shipyard_floor"

// The yard floor's variants (data/tiledefinitions, tiles_shipyard row 0):
// plain plates, the keel mark, a hazard band on one side (the yard's outer
// row, the band facing out), and two sides (its corners).
const (
	yardPlainA = iota
	yardPlainB
	yardKeel
	yardBandN
	yardBandE
	yardBandS
	yardBandW
	yardBandNW
	yardBandNE
	yardBandSE
	yardBandSW
)

// YardDecks is how many decks a yard's column holds (decision 23, the
// owner: "Let's support multideck builds"): the standard ship level's depth
// (ship.LevelDepth; the game's tests hold the two equal). A hull may be
// built on the yard's deck and the decks above it, up to this many.
const YardDecks = 4

// Yard is one shipyard's rectangle: (X, Y) its top-left tile on deck Z, W
// by H tiles. ID is unique on its level; Size is its size's id
// (data/build.json, the shipyard entries). Its column is the rectangle on
// deck Z and the decks above, YardDecks in all (as many as the level has).
// Gantry marks a station's yard laid over open space beside its hull
// (decision 24): its plates stand in vacuum.
type Yard struct {
	ID     int    `json:"id"`
	Size   string `json:"size"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Z      int    `json:"z"`
	W      int    `json:"w"`
	H      int    `json:"h"`
	Gantry bool   `json:"gantry,omitempty"`
}

// In reports whether (x, y, z) is one of the yard's tiles.
func (yd Yard) In(x, y, z int) bool {
	return z == yd.Z && x >= yd.X && x < yd.X+yd.W && y >= yd.Y && y < yd.Y+yd.H
}

// InColumn reports whether (x, y, z) lies in the yard's column: over one
// of its tiles, on its deck or one of the YardDecks-1 decks above.
func (yd Yard) InColumn(x, y, z int) bool {
	return z >= yd.Z && z < yd.Z+YardDecks && x >= yd.X && x < yd.X+yd.W && y >= yd.Y && y < yd.Y+yd.H
}

// Top is the highest deck of the yard's column on a level depth decks deep.
func (yd Yard) Top(depth int) int {
	return min(yd.Z+YardDecks, depth) - 1
}

// Near reports whether (x, y, z) is within r tiles of the yard's rectangle
// (on it, or beside it), on its deck.
func (yd Yard) Near(x, y, z, r int) bool {
	return z == yd.Z && x >= yd.X-r && x < yd.X+yd.W+r && y >= yd.Y-r && y < yd.Y+yd.H+r
}

// Overlaps reports whether the two yards' columns share a tile.
func (yd Yard) Overlaps(o Yard) bool {
	return yd.Z < o.Z+YardDecks && o.Z < yd.Z+YardDecks && yd.X < o.X+o.W && o.X < yd.X+yd.W && yd.Y < o.Y+o.H && o.Y < yd.Y+yd.H
}

// FloorVariant is the yard floor's variant at (x, y): picked by where the
// tile sits in the rectangle, not by an autotile mask (the outline is
// fixed). The corners have the band on two sides, the outer rows on the
// side facing out; inside, the middle row carries the keel mark and the
// rest are the two plain plates, alternating.
func (yd Yard) FloorVariant(x, y int) int {
	v := yd.plateVariant(x, y)
	if yd.Gantry {
		return v + yardGantryVariants // the open truss, the same eleven a row down
	}
	return v
}

// yardGantryVariants is how far a gantry's plate variants sit past the
// ground yard's: shipyard_floor's variants 11 to 21 are the same eleven
// pieces drawn as an open truss over space.
const yardGantryVariants = 11

// floorShowsSpace reports a floor slot drawn as an open truss (a gantry's
// plate, variants 11 to 21): space shows between its girders.
func floorShowsSpace(slot rllayered.Slot) bool {
	if slot.IsEmpty() || slot.Variant < yardGantryVariants {
		return false
	}
	return TileDefinitions[slot.Type].Name == YardFloor
}

// plateVariant is the plate's piece by its place in the rectangle, 0 to 10.
func (yd Yard) plateVariant(x, y int) int {
	lx, ly := x-yd.X, y-yd.Y
	n, s := ly == 0, ly == yd.H-1
	w, e := lx == 0, lx == yd.W-1
	switch {
	case n && w:
		return yardBandNW
	case n && e:
		return yardBandNE
	case s && e:
		return yardBandSE
	case s && w:
		return yardBandSW
	case n:
		return yardBandN
	case s:
		return yardBandS
	case w:
		return yardBandW
	case e:
		return yardBandE
	case ly == yd.H/2:
		return yardKeel
	}
	return yardPlainA + (lx+ly)%2
}

// YardAt is the yard holding (x, y, z), nil when none does.
func (l *Level) YardAt(x, y, z int) *Yard {
	for i := range l.Yards {
		if l.Yards[i].In(x, y, z) {
			return &l.Yards[i]
		}
	}
	return nil
}

// YardColumnAt is the yard whose column holds (x, y, z), nil when none
// does.
func (l *Level) YardColumnAt(x, y, z int) *Yard {
	for i := range l.Yards {
		if l.Yards[i].InColumn(x, y, z) {
			return &l.Yards[i]
		}
	}
	return nil
}

// YardByID is the level's yard id, nil when it has none.
func (l *Level) YardByID(id int) *Yard {
	for i := range l.Yards {
		if l.Yards[i].ID == id {
			return &l.Yards[i]
		}
	}
	return nil
}

// AddYard records a yard of size at (x, y, z), w by h, with the next id.
func (l *Level) AddYard(size string, x, y, z, w, h int) Yard {
	id := 1
	for _, yd := range l.Yards {
		id = max(id, yd.ID+1)
	}
	yd := Yard{ID: id, Size: size, X: x, Y: y, Z: z, W: w, H: h}
	l.Yards = append(l.Yards, yd)
	return yd
}

// IsYardFloor reports whether t's floor is the yard's.
func IsYardFloor(t *Tile) bool {
	if t == nil || t.Floor.IsEmpty() {
		return false
	}
	return TileDefinitions[t.Floor.Type].Name == YardFloor
}
