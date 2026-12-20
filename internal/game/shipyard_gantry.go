package game

import (
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// A station's gantry (getting_a_ship_plan.md, decision 24, the owner: "let
// station yards stand over open space beside its hull like a gantry"). At
// a station a yard may be laid over open space against the station's hull,
// in any size: its plates are laid outward from the hull, in vacuum, so its
// builders work it suited (the suit rule, workerai/suit.go), and so is the
// hull built on it. Where the gantry meets only the station's wall, a hatch
// is cut through it (an airlock, gantry_hatch) for the builders' way out;
// where it meets a floor one can step off (the docking arm's mouth), none.
// On a world a yard still needs clear, level ground.

// gantryHatch is the build.json entry of a gantry's hatch.
const gantryHatch = "gantry_hatch"

// stationLevel reports whether level is a station's (its modules).
func stationLevel(level *world.Level) bool {
	return level != nil && len(level.Modules) > 0
}

// openSpace reports whether (x, y, z) is open space: vacuum with no floor
// and nothing standing in it.
func openSpace(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil || !world.IsSpaceTile(t) || !t.Floor.IsEmpty() {
		return false
	}
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	return len(buf) == 0
}

// stationTile reports whether (x, y, z) is part of the station: not open
// space, with a floor or something in its middle.
func stationTile(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	return t != nil && !world.IsSpaceTile(t) && (!t.Floor.IsEmpty() || !t.Middle.IsEmpty())
}

// standable reports whether a person can stand at (x, y, z) of the station,
// out of vacuum.
func standable(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	return t != nil && !world.IsSpaceTile(t) && level.IsWalkable(x, y, z)
}

// gantrySpot reads yd as a station's gantry: every tile open space, its
// edge against the station's hull, and a way out to it for the builders
// (a floor of the station beside it, or a wall with a deck behind it where
// a hatch is cut, the one nearest the middle of the edge they share).
func gantrySpot(level *world.Level, yd world.Yard) yardSpot {
	z := yd.Z
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			if !openSpace(level, x, y, z) {
				return yardSpot{why: "a gantry needs open space, clear of the station"} // DRAFT
			}
		}
	}
	// The tiles beside the yard's edge, each with the step outward from it.
	type side struct{ x, y, dx, dy int }
	var sides []side
	for x := yd.X; x < yd.X+yd.W; x++ {
		sides = append(sides, side{x, yd.Y - 1, 0, -1}, side{x, yd.Y + yd.H, 0, 1})
	}
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		sides = append(sides, side{yd.X - 1, y, -1, 0}, side{yd.X + yd.W, y, 1, 0})
	}
	touches := false
	var hatch *[3]int
	cx2, cy2 := 2*yd.X+yd.W-1, 2*yd.Y+yd.H-1 // the yard's middle, doubled
	best := -1
	for _, sd := range sides {
		if !stationTile(level, sd.x, sd.y, z) {
			continue
		}
		touches = true
		if standable(level, sd.x, sd.y, z) {
			return yardSpot{gantry: true} // the builders step off the station onto it
		}
		t := level.GetTilePtr(sd.x, sd.y, z)
		if t.Middle.IsEmpty() || !world.TileDefinitions[t.Middle.Type].Solid || !standable(level, sd.x+sd.dx, sd.y+sd.dy, z) {
			continue // no wall to cut, or no deck behind it
		}
		if d := absI(2*sd.x-cx2) + absI(2*sd.y-cy2); best < 0 || d < best {
			best, hatch = d, &[3]int{sd.x, sd.y, z}
		}
	}
	switch {
	case !touches:
		return yardSpot{why: "a gantry stands against the station's hull"} // DRAFT
	case hatch == nil:
		return yardSpot{why: "a gantry needs a way out to it: a deck behind the hull it meets"} // DRAFT
	}
	return yardSpot{gantry: true, hatch: hatch}
}
