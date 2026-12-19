package world

// Shipyards (getting_a_ship_plan.md, section 5 and stage 4): a yard is a
// fixed rectangle of yard floor on one deck of a site's level, the size of
// the hulls it can launch. The player lays it out with a size; its tiles
// are built as any floor is; a hull is built on them; a launch moves what
// is built there into a ship's deck and leaves the tiles bare. The level
// keeps its yards (saved with it, SaveData.Yards): the rectangle is what
// the launch moves, whatever stands on it.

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

// Yard is one shipyard's rectangle: (X, Y) its top-left tile on deck Z, W
// by H tiles. ID is unique on its level; Size is its size's id
// (data/build.json, the shipyard entries).
type Yard struct {
	ID   int    `json:"id"`
	Size string `json:"size"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Z    int    `json:"z"`
	W    int    `json:"w"`
	H    int    `json:"h"`
}

// In reports whether (x, y, z) is one of the yard's tiles.
func (yd Yard) In(x, y, z int) bool {
	return z == yd.Z && x >= yd.X && x < yd.X+yd.W && y >= yd.Y && y < yd.Y+yd.H
}

// Near reports whether (x, y, z) is within r tiles of the yard's rectangle
// (on it, or beside it), on its deck.
func (yd Yard) Near(x, y, z, r int) bool {
	return z == yd.Z && x >= yd.X-r && x < yd.X+yd.W+r && y >= yd.Y-r && y < yd.Y+yd.H+r
}

// Overlaps reports whether the two yards share a tile.
func (yd Yard) Overlaps(o Yard) bool {
	return yd.Z == o.Z && yd.X < o.X+o.W && o.X < yd.X+yd.W && yd.Y < o.Y+o.H && o.Y < yd.Y+yd.H
}

// FloorVariant is the yard floor's variant at (x, y): picked by where the
// tile sits in the rectangle, not by an autotile mask (the outline is
// fixed). The corners have the band on two sides, the outer rows on the
// side facing out; inside, the middle row carries the keel mark and the
// rest are the two plain plates, alternating.
func (yd Yard) FloorVariant(x, y int) int {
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
