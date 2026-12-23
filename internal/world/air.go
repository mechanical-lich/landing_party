package world

// Air aboard the player's ships (docs/brainstorm/ship_stations_plan.md,
// stage 2b, decisions 23 to 31). A ship's level carries an air map: which
// tiles have no air, because their compartment is open to space or is
// still refilling after its last breach was patched. The game computes it
// (internal/game/air.go); the routes, the steps, the suit rule and the harm
// read it. A level with no map (every site, station, derelict and rival
// deck) has no air rule: its space tiles are vacuum as before. Not saved:
// computed again from the tiles.

// AirMap is a level's tiles without air.
type AirMap struct {
	w, h, d int
	none    []bool
	// HarmTurns is how many of a person's turns without air take one
	// health (0: no harm).
	HarmTurns int
	// Boarded is a deck the player is aboard that is not theirs (a rival's
	// ship, a derelict).
	Boarded bool
}

// NewAirMap is a map of a w x h x d level, air everywhere.
func NewAirMap(w, h, d int) *AirMap {
	return &AirMap{w: w, h: h, d: d, none: make([]bool, w*h*d)}
}

func (a *AirMap) idx(x, y, z int) int {
	if a == nil || x < 0 || y < 0 || z < 0 || x >= a.w || y >= a.h || z >= a.d {
		return -1
	}
	return (z*a.h+y)*a.w + x
}

// SetNone marks (x, y, z) without air, or with it.
func (a *AirMap) SetNone(x, y, z int, none bool) {
	if i := a.idx(x, y, z); i >= 0 {
		a.none[i] = none
	}
}

// None reports (x, y, z) without air.
func (a *AirMap) None(x, y, z int) bool {
	i := a.idx(x, y, z)
	return i >= 0 && a.none[i]
}

// Any reports whether any tile is without air.
func (a *AirMap) Any() bool {
	if a == nil {
		return false
	}
	for _, n := range a.none {
		if n {
			return true
		}
	}
	return false
}

// Airless reports whether (x, y, z) has no air: false on a level with no
// air rule.
func (l *Level) Airless(x, y, z int) bool {
	return l != nil && l.Air != nil && l.Air.None(x, y, z)
}
