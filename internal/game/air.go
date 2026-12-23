package game

import (
	"math"

	"github.com/mechanical-lich/landing_party/internal/airlock"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Air aboard the player's ships (docs/brainstorm/ship_stations_plan.md,
// stage 2b; decisions 23 and 31). No gas: a ship's walkable floor parts
// into compartments, closed in by walls, rubble, doors (open or shut: a
// door holds its seal) and the hull map's doorways (seals people walk
// through). An airlock door alone holds none while open (package airlock). A compartment that holds a tile open to space, or touches
// nothing at all (the edge of a deck with no hull), has no air; it empties
// at once. Closed up again it refills in a time by its size, refill_ticks at
// most.
// A doorway or door has air while a compartment beside it has. The map is
// the level's (world.Level.Air), set on the player's ships and on the decks
// they board (a rival's ship, a derelict: decision 35), looked at
// every sample_ticks, and not saved: a refill under way starts again after
// a load.

// airCfg is the air's tuning (generation.json travel.stations.air).
func airCfg() campaign.AirConfig { return stationsCfg().Air }

// deckAir is what is kept of a deck's air between looks. Not saved: looked
// at again after a load.
type deckAir struct {
	// ticks counts toward the next look, refill the ticks left before a
	// patched compartment's tiles have air again, by tile index.
	ticks  int
	refill map[int]int
	// slow is how many times as long a refill takes (life support worn:
	// life_support.go); 0 is 1.
	slow float64
	// in is a tile of each compartment inside the hull without air.
	in [][3]int
	// box bounds the compartments, sig a hash of what parts them there at
	// the last finding: unchanged, they are not found again.
	box [6]int
	sig uint64
	// own is a ship of the player's; early how many ticks of the wait for
	// the next look a look between two (an airlock's door moved) took.
	own   bool
	early int
}

// step is one tick of lvl's air: every sample_ticks a look at whether
// anything that parts its compartments has changed (a tile in their bounds,
// a door), and only then, or while a room refills, are they found again and
// the air map set. Finding them every look slowed a fast-forwarded journey
// (TestJourneyFastForward).
func (a *deckAir) step(lvl *world.Level, hull *ship.Hull) {
	n := max(stationsCfg().SampleTicks, 1)
	a.ticks++
	if lvl.Air != nil && a.ticks%n != 0 {
		return
	}
	elapsed := n - a.early
	a.early = 0
	if lvl.Air != nil && len(a.refill) == 0 && airSignature(lvl, a.box) == a.sig {
		return
	}
	a.update(lvl, hull, elapsed)
}

// refillTicks is how long a room of n tiles takes to have air again.
func refillTicks(cfg campaign.AirConfig, n int) int {
	if cfg.RefillPerTile <= 0 {
		return cfg.RefillTicks
	}
	return min(n*cfg.RefillPerTile, cfg.RefillTicks)
}

// stepAir is one tick of sh's air.
func (wm *WorldManager) stepAir(sh *playerShip) {
	if sh == nil || sh.rec == nil || !sh.rec.Deck {
		return
	}
	lvl := sh.level()
	if lvl == nil {
		return
	}
	sh.fitClaimedAirlocks(lvl) // ship_airlocks.go
	if len(sh.air.refill) > 0 {
		sh.air.slow = sh.refillSlow()
	}
	sh.air.own = true
	sh.air.step(lvl, sh.mapHull(lvl))
}

// stepDeckAirs is one tick of the air on every deck the player is aboard
// that is not theirs: a boarded ship, a derelict (decision 35).
func (wm *WorldManager) stepDeckAirs() {
	for id, ms := range wm.loaded {
		if ms.level != nil && wm.Campaign.DeckShip(wm.Campaign.Locations[id]) != nil {
			ms.deckAir.step(ms.level, nil)
		}
	}
}

// airSignature is a hash of what parts compartments within box (x0, y0,
// z0, x1, y1, z1 inclusive) of lvl: each tile's middle and whether it has a
// floor, and every door's place and whether it holds its seal. 0 for no box.
func airSignature(lvl *world.Level, box [6]int) uint64 {
	if box == ([6]int{}) {
		return 0
	}
	const prime = 1099511628211
	h := uint64(14695981039346656037)
	mix := func(v uint64) { h = (h ^ v) * prime }
	for z := box[2]; z <= box[5]; z++ {
		for y := box[1]; y <= box[4]; y++ {
			for x := box[0]; x <= box[3]; x++ {
				t := lvl.GetTilePtr(x, y, z)
				if t == nil {
					mix(0)
					continue
				}
				v := uint64(t.Middle.Type) << 1
				if t.Floor.IsEmpty() {
					v |= 1
				}
				mix(v)
			}
		}
	}
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(rlcomponents.Door) || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			if x, y, z, ok := entityXYZ(e); ok {
				v := uint64(x)<<40 | uint64(y)<<20 | uint64(z)<<1
				if airlock.LetsAirThrough(e) {
					v |= 1 // the low bit: two high ones cancel out in the hash
				}
				mix(v)
			}
		}
	}
	return h
}

// airBounds is the box round every compartment and seal of comps, one
// tile wider, within the level.
func airBounds(lvl *world.Level, comps *compartments) [6]int {
	b := [6]int{1 << 30, 1 << 30, 1 << 30, -1, -1, -1}
	grow := func(t [3]int) {
		for i := 0; i < 3; i++ {
			b[i] = min(b[i], t[i])
			b[i+3] = max(b[i+3], t[i])
		}
	}
	for _, c := range comps.list {
		for _, t := range c.tiles {
			grow(t)
		}
	}
	for _, t := range comps.seals {
		grow(t)
	}
	if b[3] < 0 {
		return [6]int{}
	}
	lim := [3]int{lvl.Width - 1, lvl.Height - 1, lvl.GetDepth() - 1}
	for i := 0; i < 3; i++ {
		b[i] = max(b[i]-1, 0)
		b[i+3] = min(b[i+3]+1, lim[i])
	}
	return b
}

// updateAir finds sh's compartments on lvl and sets its air map now.
func (sh *playerShip) updateAir(lvl *world.Level, elapsed int) {
	sh.air.own = true
	sh.air.update(lvl, sh.mapHull(lvl), elapsed)
}

// update finds lvl's compartments and sets its air map, elapsed ticks after
// the last look (refills count down by it).
func (a *deckAir) update(lvl *world.Level, hull *ship.Hull, elapsed int) {
	cfg := airCfg()
	prev := lvl.Air
	comps := findCompartments(lvl, hull)
	doors := doorPlaces(lvl)
	a.in = nil
	next := world.NewAirMap(lvl.Width, lvl.Height, lvl.GetDepth())
	next.HarmTurns, next.Boarded = cfg.HarmTurns, !a.own
	refill := map[int]int{}
	var bare []int // the compartments inside the hull without air
	for i := range comps.list {
		c := &comps.list[i]
		none := c.vented
		if !none {
			left := -1
			was := 0
			for _, t := range c.tiles {
				if prev.None(t[0], t[1], t[2]) {
					was++
				}
				if r, ok := a.refill[comps.key(t)]; ok && r > left {
					left = r
				}
			}
			// A room opened to a bigger one that has air shares it (an
			// airlock not yet refilled, opened into the ship).
			if 2*was > len(c.tiles) {
				if left < 0 {
					left = refillTicks(cfg, len(c.tiles))
				} else {
					left -= a.refilled(elapsed)
				}
				if left > 0 {
					none = true
					for _, t := range c.tiles {
						refill[comps.key(t)] = left
					}
				}
			}
		}
		if none {
			if c.inside(lvl, doors) {
				bare = append(bare, i)
			}
			for _, t := range c.tiles {
				next.SetNone(t[0], t[1], t[2], true)
			}
			for _, t := range c.open {
				next.SetNone(t[0], t[1], t[2], true)
			}
		}
	}
	for _, b := range comps.seals {
		any, all := false, true
		for _, ci := range comps.beside(b) {
			any = true
			if t := comps.list[ci].tiles[0]; !next.None(t[0], t[1], t[2]) {
				all = false
			}
		}
		if any && all {
			next.SetNone(b[0], b[1], b[2], true)
		}
	}
	for _, i := range bare {
		if !comps.isAirlock(lvl, i, next) {
			a.in = append(a.in, comps.list[i].tiles[len(comps.list[i].tiles)/2])
		}
	}
	a.refill = refill
	lvl.Air = next
	a.box = airBounds(lvl, comps)
	a.sig = airSignature(lvl, a.box)
	a.noteAirlocks(lvl, hull, comps)
}

// noteAirlocks notes lvl's airlocks for the people who walk through them
// (world.Airlocks); nil with no airlock door. comps is the rooms as the air
// has them.
func (a *deckAir) noteAirlocks(lvl *world.Level, hull *ship.Hull, comps *compartments) {
	lvl.Airlocks = nil
	doors := airlock.Doors(lvl)
	if len(doors) == 0 {
		return
	}
	cfg := airCfg()
	locks := &world.Airlocks{Own: a.own, Steps: cfg.AirlockSteps, GiveUp: cfg.AirlockGiveUp}
	locks.Look = func() {
		n := max(stationsCfg().SampleTicks, 1)
		since := a.ticks%n - a.early
		a.early += since
		a.update(lvl, hull, since)
	}
	// An open door is part of the rooms to the air, and still a door here.
	for _, e := range doors {
		if airlock.IsOpen(e) {
			comps = compartmentsBetween(lvl, hull, true)
			break
		}
	}
	at := make([][3]int, len(doors))
	sides := make([][]int, len(doors))
	of := map[int][]int{} // the doors on each room
	for i, e := range doors {
		x, y, z, _ := entityXYZ(e)
		at[i] = [3]int{x, y, z}
		sides[i] = comps.beside(at[i])
		for _, c := range sides[i] {
			of[c] = append(of[c], i)
		}
	}
	for c := range comps.list {
		room := &comps.list[c]
		if len(of[c]) < 2 || room.vented {
			continue
		}
		least := true
		for _, i := range of[c] {
			for _, o := range sides[i] {
				least = least && (o == c || comps.list[o].vented || len(comps.list[o].tiles) > len(room.tiles))
			}
		}
		if !least {
			continue // the ship's side of two airlocks
		}
		r := &world.AirlockRoom{Tiles: room.tiles}
		var where [][3]int
		for _, i := range of[c] {
			r.Doors, where = append(r.Doors, doors[i]), append(where, at[i])
		}
		locks.Add(r, where)
	}
	lvl.Airlocks = locks
}

// refilled is how far a refill gets in elapsed ticks.
func (a *deckAir) refilled(elapsed int) int {
	if a.slow <= 1 || elapsed <= 0 {
		return elapsed
	}
	return max(int(math.Round(float64(elapsed)/a.slow)), 1)
}

// compartment is one closed-in space: its tiles, and whether it is open
// to space.
type compartment struct {
	tiles  [][3]int
	vented bool
	// open is the tiles open to space beside it (its breaches), without
	// air as it is.
	open [][3]int
}

// inside reports a compartment within a hull: most of its tiles closed in
// on three sides or more. A gantry outside an airlock is not.
func (c *compartment) inside(lvl *world.Level, doors map[[3]int]bool) bool {
	n := 0
	for _, t := range c.tiles {
		if closedSides(lvl, doors, t) >= 3 {
			n++
		}
	}
	return 2*n > len(c.tiles)
}

// isAirlock reports compartment i at work as an airlock, whoever built it:
// whole, with two airlock doors or more, one of them shut on a bigger room
// that has its air. It being without air is no news.
func (c *compartments) isAirlock(lvl *world.Level, i int, air *world.AirMap) bool {
	for _, t := range c.list[i].open {
		if workerai.IsBreach(lvl, t[0], t[1], t[2]) {
			return false
		}
	}
	n, holds := 0, false
	for _, e := range airlock.Doors(lvl) {
		x, y, z, ok := entityXYZ(e)
		if !ok {
			continue
		}
		if c.at(x, y, z) == i {
			n++ // open
			continue
		}
		sides := c.beside([3]int{x, y, z})
		if !containsInt(sides, i) {
			continue
		}
		n++
		for _, o := range sides {
			t := c.list[o].tiles[0]
			holds = holds || len(c.list[o].tiles) > len(c.list[i].tiles) && !air.None(t[0], t[1], t[2])
		}
	}
	return n >= 2 && holds
}

// mapHull is sh's hull when it is one of data/hulls.json's, whose rooms and
// doorways are known; nil for a claimed or launched ship and the greys'
// saucer, whose rooms are what their walls and doors close in.
func (sh *playerShip) mapHull(lvl *world.Level) *ship.Hull {
	if claimedShip(sh.rec) || sh.ms != nil && sh.ms.saucerSpec() != nil {
		return nil
	}
	return sh.hullOn(lvl)
}

// compartments is a level's compartments, which one each tile is in, and
// the seals between them.
type compartments struct {
	w, h, d int
	of      []int // compartment index by tile, -1 for none
	list    []compartment
	seals   [][3]int // doorways and doors with floor
}

func (c *compartments) key(t [3]int) int { return (t[2]*c.h+t[1])*c.w + t[0] }

func (c *compartments) at(x, y, z int) int {
	if x < 0 || y < 0 || z < 0 || x >= c.w || y >= c.h || z >= c.d {
		return -1
	}
	return c.of[(z*c.h+y)*c.w+x]
}

// beside is the compartments next to tile t (its four sides).
func (c *compartments) beside(t [3]int) []int {
	var out []int
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if ci := c.at(t[0]+d[0], t[1]+d[1], t[2]); ci >= 0 && !containsInt(out, ci) {
			out = append(out, ci)
		}
	}
	return out
}

func containsInt(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// airTile is what a tile is to the air: a part of a compartment (floor to
// stand on, or stairs, not solid), open space, or a wall (anything else).
type airTile int

const (
	airWall airTile = iota
	airFloor
	airSpace // open to space: a breach, or nothing to stand on and nothing in the way
)

func classifyAir(lvl *world.Level, x, y, z int) airTile {
	t := lvl.GetTilePtr(x, y, z)
	if t == nil {
		return airWall
	}
	if !t.Middle.IsEmpty() {
		def := world.TileDefinitions[t.Middle.Type]
		switch {
		case def.Space:
			return airSpace
		case def.StairsUp || def.StairsDown:
			return airFloor
		case def.Solid || def.Water:
			return airWall
		}
	}
	if t.Floor.IsEmpty() {
		return airSpace
	}
	return airFloor
}

// findCompartments parts lvl's floor into compartments. hull's doorways
// (none on a claimed or launched ship) and every door seal them.
func findCompartments(lvl *world.Level, hull *ship.Hull) *compartments {
	return compartmentsBetween(lvl, hull, false)
}

// compartmentsBetween is findCompartments, with allDoors an open airlock door
// parting its rooms as a shut one does.
func compartmentsBetween(lvl *world.Level, hull *ship.Hull, allDoors bool) *compartments {
	w, h, d := lvl.Width, lvl.Height, lvl.GetDepth()
	c := &compartments{w: w, h: h, d: d, of: make([]int, w*h*d)}
	for i := range c.of {
		c.of[i] = -1
	}
	seal := map[[3]int]bool{}
	if hull != nil {
		for _, dw := range hull.Doorways() {
			seal[[3]int{dw.X, dw.Y, ship.HullDeck}] = true
		}
	}
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(rlcomponents.Door) || e.HasComponent(rlcomponents.Dead) || !allDoors && airlock.LetsAirThrough(e) {
				continue
			}
			if x, y, z, ok := entityXYZ(e); ok {
				seal[[3]int{x, y, z}] = true
			}
		}
	}
	for t := range seal {
		if classifyAir(lvl, t[0], t[1], t[2]) == airFloor {
			c.seals = append(c.seals, t)
		}
	}
	sortTiles(c.seals)
	var stack [][3]int
	for z := 0; z < d; z++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				start := [3]int{x, y, z}
				if c.at(x, y, z) >= 0 || seal[start] || classifyAir(lvl, x, y, z) != airFloor {
					continue
				}
				ci := len(c.list)
				c.list = append(c.list, compartment{})
				comp := &c.list[ci]
				c.of[c.key(start)] = ci
				stack = append(stack[:0], start)
				for len(stack) > 0 {
					p := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					comp.tiles = append(comp.tiles, p)
					next := [][3]int{{p[0] + 1, p[1], p[2]}, {p[0] - 1, p[1], p[2]}, {p[0], p[1] + 1, p[2]}, {p[0], p[1] - 1, p[2]}}
					switch stairsAt(lvl, p[0], p[1], p[2]) {
					case 1:
						next = append(next, [3]int{p[0], p[1], p[2] + 1})
					case -1:
						next = append(next, [3]int{p[0], p[1], p[2] - 1})
					}
					for _, q := range next {
						if q[0] < 0 || q[1] < 0 || q[2] < 0 || q[0] >= w || q[1] >= h || q[2] >= d {
							comp.vented = true // the level's edge
							continue
						}
						if seal[q] || c.at(q[0], q[1], q[2]) >= 0 {
							continue
						}
						switch classifyAir(lvl, q[0], q[1], q[2]) {
						case airSpace:
							comp.vented = true
							comp.open = append(comp.open, q)
						case airFloor:
							c.of[c.key(q)] = ci
							stack = append(stack, q)
						}
					}
				}
			}
		}
	}
	return c
}

// sortTiles puts tiles in reading order, deck by deck.
func sortTiles(ts [][3]int) {
	for i := 1; i < len(ts); i++ {
		for j := i; j > 0 && tileLess(ts[j], ts[j-1]); j-- {
			ts[j], ts[j-1] = ts[j-1], ts[j]
		}
	}
}

func tileLess(a, b [3]int) bool {
	if a[2] != b[2] {
		return a[2] < b[2]
	}
	if a[1] != b[1] {
		return a[1] < b[1]
	}
	return a[0] < b[0]
}
