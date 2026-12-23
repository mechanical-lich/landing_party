package game

import (
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// Derelicts adrift on the game side (getting_a_ship_plan.md, section 4 and
// stage 3; the campaign's derelict_adrift.go). A derelict's deck is built
// the first time the player's ship goes into orbit of it (arriving at its
// place does that): its hull alone in open space, stamped by its class with
// its make, decay and corruption as a wreck on a world is (crashed_ship),
// docked rather than crashed (holes are hull breaches open to space), with
// decay's rules in play: dead lights, holes, doors in its keel, thinned
// loot, sleepers and turrets. Corruption is looks only.
//
// The party beams onto a short gantry outside its airlock, so the way in
// is the airlock: sealed (a dead door, forced with the existing repair
// order) on a hull with no breach; on a breached hull it rolls as any
// doorway of its decay. A helm stands on its bridge unless its hull is
// scrap or decayed past the rules' no_helm_decay: then it is salvage unless
// the player builds one there (the helm is buildable on a deck that is not
// the player's: ship_claim.go). Claiming is stage 1's: nobody is aboard,
// so the helm is enough.

// derelictHull is the footprint a derelict of class is stamped in.
func derelictHull(class string) (w, h int) {
	switch class {
	case "scout":
		return 15, 11
	case "freighter":
		return 27, 15
	case "colony":
		return 31, 17
	case "warship":
		return 29, 15
	case "saucer":
		return 17, 17
	}
	return 29, 17
}

// airlockSalt seeds a breached derelict's airlock roll ("Lock").
const airlockSalt = 0x4c6f636b

// gantryLen is how far the gantry outside a derelict's airlock reaches, and
// gantryHalf how far it spreads either side: a deck plate of 5 by 5, room
// for a landing party to beam onto (a beam-down's plaza is five abreast).
const (
	gantryLen  = 5
	gantryHalf = 2
)

// materialiseDerelict builds derelict loc's deck, once (materialiseBoarding
// sends it here): the hull, its decay, the airlock and gantry, the helm.
func materialiseDerelict(c *campaign.Campaign, loc *campaign.Location, level *world.Level) {
	b := loc.Boarding
	s := c.DeckShip(loc)
	b.Built = true
	if s == nil || s.Derelict == nil {
		return
	}
	buildDerelictDeck(level, s.Derelict)
}

// buildDerelictDeck lays derelict d's hull on its deck level (a level of
// open space, the boarding map's): stamped, decayed, its airlock and
// gantry, its helm.
func buildDerelictDeck(level *world.Level, d *campaign.Derelict) {
	cx, cy, cz := level.GetWidth()/2+6, level.GetHeight()/2, level.SurfaceZ
	if pts := level.Regions["boarding_ship"]; len(pts) > 0 {
		cx, cy, cz = pts[0][0], pts[0][1], pts[0][2]
	} else {
		level.TagRegion("boarding_ship", cx, cy, cz) // the hull's middle, as a claim reads it
	}
	w, h := derelictHull(d.Class)
	x0, y0 := cx-w/2, cy-h/2
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			level.SetSurfaceZ(x, y, cz)
		}
	}
	params := map[string]any{"class": d.Class, "damage": "0", "crew": "dead", "occupants": d.Occupants,
		"frame": "station", "z": cz, "place_seed": d.Seed, "decay": d.Decay, "corruption": d.Corruption}
	if d.Make != "" {
		params["make"] = d.Make
	}
	stampAt(level, "crashed_ship", cx, cy, w, h, params, d.Seed)
	// A hull stamped docked has its ports open for a station's corridors;
	// adrift, they are shut: the hull is whole but for what decay tears.
	sealHull(level, x0, y0, w, h, cz)
	// Its decay now, woken as on a site that is not quiet (a derelict is
	// guarded by what is left of its turrets), so the airlock is put in
	// the hull as decay left it.
	for _, p := range level.PendingPlaces {
		derelict.DecayShip(level, p)
		level.DecayedPlaces = append(level.DecayedPlaces, p)
	}
	level.PendingPlaces = nil
	derelict.LayPending(level)
	derelictAirlock(level, d, x0, y0, w, h, cz)
	if d.HasHelm() {
		placeBridgeHelm(level, cx, cy, cz)
	}
}

// sealHull closes every opening in the hull on deck z within the footprint
// (x0, y0, w, h) where walkable deck meets open space: the space inside the
// footprint walled, a deck tile on its edge walled. A door stays.
func sealHull(level *world.Level, x0, y0, w, h, z int) {
	in := func(x, y int) bool { return x >= x0 && y >= y0 && x < x0+w && y < y0+h }
	open := func(x, y int) bool { // vacuum with nothing to stand on (a breach has a floor)
		t := level.GetTilePtr(x, y, z)
		return t != nil && t.Floor.IsEmpty() && (t.Middle.IsEmpty() || world.IsSpaceTile(t))
	}
	deck := func(x, y int) bool {
		t := level.GetTilePtr(x, y, z)
		return t != nil && !t.Floor.IsEmpty() && world.TileBase(world.TileDefinitions[t.Floor.Type].Name) == derelict.HullFloor &&
			(t.Middle.IsEmpty() || !t.IsSolid() && !world.IsSpaceTile(t))
	}
	door := func(x, y int) bool {
		for _, e := range derelict.EntitiesIn(level, x, y, z, 1, 1) {
			if e.HasComponent(rlcomponents.Door) {
				return true
			}
		}
		return false
	}
	wallLike := func(x, y int) (world.Tile, bool) {
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}} {
			t := level.GetTilePtr(x+d[0], y+d[1], z)
			if t != nil && !t.Middle.IsEmpty() && world.TileBase(world.TileDefinitions[t.Middle.Type].Name) == derelict.HullWall {
				return *t, true
			}
		}
		return world.Tile{}, false
	}
	wallUp := func(x, y int) {
		name, variant := derelict.HullWall, 0
		if t, ok := wallLike(x, y); ok {
			name, variant = world.TileDefinitions[t.Middle.Type].Name, t.Middle.Variant
		}
		if t := level.GetTilePtr(x, y, z); t != nil && t.Floor.IsEmpty() {
			level.SetFloor(x, y, z, derelict.HullFloor, world.TileVariantAt(derelict.HullFloor, x, y, z))
		}
		level.SetMiddle(x, y, z, name, variant)
	}
	type cell struct{ x, y int }
	var walls []cell
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if !deck(x, y) || door(x, y) {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if !open(nx, ny) {
					continue
				}
				if in(nx, ny) {
					walls = append(walls, cell{nx, ny})
				} else {
					walls = append(walls, cell{x, y})
				}
			}
		}
	}
	for _, c := range walls {
		wallUp(c.x, c.y)
	}
}

// derelictAirlock puts the airlock in the derelict's hull (footprint x0, y0,
// w, h on deck z) and the gantry outside it the party beams onto. The
// airlock is the outer wall cell facing open space, with walkable deck
// inside and room for the gantry outside, aft (west) first and nearest the
// hull's middle. With none (a hull of another shape), the party beams in
// at the hull's west end, as onto a boarded ship.
func derelictAirlock(level *world.Level, d *campaign.Derelict, x0, y0, w, h, z int) {
	bx, by, dx, dy, ok := airlockCell(level, x0, y0, w, h, z, gantryLen)
	if !ok {
		for _, ox := range []int{2, 3, 4} {
			if x, y, zz := freeLandingTile(level, x0+ox, y0+h/2, z); x >= 0 {
				level.TagRegion("starting_floor", x, y, zz)
			}
		}
		return
	}
	breached := 0
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if workerAtBreach(level, x, y, z) {
				breached++
			}
		}
	}
	outcome := derelict.DoorDead // sealed: forced with the repair order
	if breached > 0 {
		outcome = derelict.Rules().RollDoorway(rand.New(rand.NewSource(d.Seed^airlockSalt)), d.Decay)
	}
	derelict.HullAirlock(level, d.Look(), bx, by, z, outcome)
	layGantry(level, bx, by, z, dx, dy)
}

// layGantry lays the gantry outside the airlock door at (bx, by, z), out
// from it by (dx, dy): gantryLen tiles out, gantryHalf either side. The
// party beams onto its middle.
func layGantry(level *world.Level, bx, by, z, dx, dy int) {
	for k := gantryLen; k >= 1; k-- {
		for side := -gantryHalf; side <= gantryHalf; side++ {
			x, y := bx+dx*k+dy*side, by+dy*k+dx*side
			level.ClearMiddle(x, y, z) // out of the vacuum: a deck plate to stand on
			level.SetFloor(x, y, z, derelict.HullFloor, world.TileVariantAt(derelict.HullFloor, x, y, z))
			level.SetSurfaceZ(x, y, z)
		}
	}
	mid := gantryLen/2 + 1
	for _, side := range []int{0, -1, 1} {
		level.TagRegion("starting_floor", bx+dx*mid+dy*side, by+dy*mid+dx*side, z)
	}
}

// workerAtBreach reports a hull breach at (x, y, z): open to space.
func workerAtBreach(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	return t != nil && !t.Middle.IsEmpty() && world.TileDefinitions[t.Middle.Type].Name == derelict.BreachTile
}

// airlockCell is the wall cell (x, y) of the airlock and the way out of it
// (dx, dy), with open space for deep tiles out from it; ok false with none.
func airlockCell(level *world.Level, x0, y0, w, h, z, deep int) (x, y, dx, dy int, ok bool) {
	wall := func(x, y int) bool {
		t := level.GetTilePtr(x, y, z)
		return t != nil && !t.Middle.IsEmpty() && world.TileBase(world.TileDefinitions[t.Middle.Type].Name) == derelict.HullWall
	}
	space := func(x, y int) bool { // open space: nothing there but vacuum
		t := level.GetTilePtr(x, y, z)
		return t != nil && t.Floor.IsEmpty() && (t.Middle.IsEmpty() || world.IsSpaceTile(t)) && level.GetEntityAt(x, y, z) == nil
	}
	inside := func(x, y int) bool {
		t := level.GetTilePtr(x, y, z)
		return t != nil && !t.Floor.IsEmpty() && world.TileBase(world.TileDefinitions[t.Floor.Type].Name) == derelict.HullFloor &&
			derelict.Walkable(level, x, y, z) && level.GetSolidEntityAt(x, y, z) == nil
	}
	mx, my := x0+w/2, y0+h/2
	best := -1
	// Aft (out to the west) first, then the sides, then the nose.
	for rank, dir := range [][2]int{{-1, 0}, {0, -1}, {0, 1}, {1, 0}} {
		for cy := y0 - 1; cy <= y0+h; cy++ {
			for cx := x0 - 1; cx <= x0+w; cx++ {
				if !wall(cx, cy) || !inside(cx-dir[0], cy-dir[1]) {
					continue
				}
				clear := true
				for k := 1; k <= deep && clear; k++ {
					for side := -gantryHalf; side <= gantryHalf; side++ {
						if !space(cx+dir[0]*k+dir[1]*side, cy+dir[1]*k+dir[0]*side) {
							clear = false
							break
						}
					}
				}
				if !clear {
					continue
				}
				score := rank*1000 + absI(cx-mx) + absI(cy-my)
				if dir[0] != 0 {
					score = rank*1000 + absI(cy-my) + absI(cx-mx)/4
				}
				if best < 0 || score < best {
					x, y, dx, dy, best = cx, cy, dir[0], dir[1], score
				}
			}
		}
		if best >= 0 {
			return x, y, dx, dy, true
		}
	}
	return 0, 0, 0, 0, false
}
