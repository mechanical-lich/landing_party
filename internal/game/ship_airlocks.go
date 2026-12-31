package game

import (
	"fmt"
	"log"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/systems"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The airlock and the outer wall of a ship not of data/hulls.json
// (ship_stations_plan.md, decisions 34 and 36). A boarded ship's hull is
// stamped with gaps in its outer walls, plain floor open to space:
// finishBoardedHull closes them with hull wall and puts one sealed airlock
// in the hull, so the ship has its air from boarding on. A deck built before
// decision 36 may keep the breaches made of its gaps then; one built before
// 34 (no airlocks_fitted flag) has its gaps closed with airlocks once it is
// the player's (fitClaimedAirlocks), so nobody living aboard loses their air
// to a load.

// airlocksFitted is the level flag of a deck whose gaps have been seen to,
// as it was built or once claimed: once only, so a wall the player opens
// later stays open.
const airlocksFitted = "airlocks_fitted"

var fourSides = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// openVoid reports open space with nothing to stand on at (x, y, z) (a hull
// breach has a floor, so is not).
func openVoid(lvl *world.Level, x, y, z int) bool {
	t := lvl.GetTilePtr(x, y, z)
	return t == nil || t.Floor.IsEmpty() && classifyAir(lvl, x, y, z) == airSpace
}

// closedSides is on how many of its four sides a tile looks along the deck
// onto a wall or a door before open space: 3 or 4 inside a hull (fewer by a
// gap), 0 or 1 on a gantry outside it.
func closedSides(lvl *world.Level, doors map[[3]int]bool, t [3]int) int {
	n := 0
	for _, d := range fourSides {
		for x, y := t[0]+d[0], t[1]+d[1]; ; x, y = x+d[0], y+d[1] {
			if doors[[3]int{x, y, t[2]}] {
				n++
				break
			}
			if c := classifyAir(lvl, x, y, t[2]); c == airWall && lvl.GetTilePtr(x, y, t[2]) != nil {
				n++
				break
			} else if c != airFloor {
				break
			}
		}
	}
	return n
}

// doorPlaces is where lvl's doors stand.
func doorPlaces(lvl *world.Level) map[[3]int]bool {
	out := map[[3]int]bool{}
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(rlcomponents.Door) || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			if x, y, z, ok := entityXYZ(e); ok {
				out[[3]int{x, y, z}] = true
			}
		}
	}
	return out
}

// gantryLeast is the fewest tiles of a platform outside a hull (a derelict's
// gantry is five by five); fewer such tiles are floor by a torn corner.
const gantryLeast = 9

// gantryTiles is the platforms outside the hull on lvl: floor together,
// each tile closed in on one side at most, and the tiles beside it closed
// in on two (where the hull juts out by it).
func gantryTiles(lvl *world.Level, doors map[[3]int]bool, comps *compartments) map[[3]int]bool {
	bare := map[[3]int]bool{}
	var order [][3]int
	for _, c := range comps.list {
		if !c.vented {
			continue
		}
		for _, t := range c.tiles {
			if closedSides(lvl, doors, t) <= 1 {
				bare[t] = true
				order = append(order, t)
			}
		}
	}
	out := map[[3]int]bool{}
	for _, g := range tileGroups(order, bare) {
		if len(g) < gantryLeast {
			continue
		}
		for _, t := range g {
			out[t] = true
			for _, d := range fourSides {
				n := [3]int{t[0] + d[0], t[1] + d[1], t[2]}
				if !doors[n] && classifyAir(lvl, n[0], n[1], n[2]) == airFloor && closedSides(lvl, doors, n) <= 2 {
					out[n] = true
				}
			}
		}
	}
	return out
}

// tileGroups parts the tiles of set, in order, into groups joined by their
// sides on one deck. set is used up.
func tileGroups(order [][3]int, set map[[3]int]bool) [][][3]int {
	sortTiles(order)
	var out [][][3]int
	for _, t := range order {
		if !set[t] {
			continue
		}
		delete(set, t)
		g := [][3]int{t}
		for i := 0; i < len(g); i++ {
			for _, d := range fourSides {
				if n := [3]int{g[i][0] + d[0], g[i][1] + d[1], t[2]}; set[n] {
					delete(set, n)
					g = append(g, n)
				}
			}
		}
		out = append(out, g)
	}
	return out
}

// hullGaps is the gaps in the hull on lvl: its floor beside open space, or
// beside a gantry with no door between; each gap's tiles together, first the
// one its airlock goes in (with floor straight in from it, if any has).
func hullGaps(lvl *world.Level) [][][3]int {
	doors := doorPlaces(lvl)
	comps := findCompartments(lvl, nil)
	gantry := gantryTiles(lvl, doors, comps)
	outside := func(t [3]int) bool { return gantry[t] || openVoid(lvl, t[0], t[1], t[2]) }
	gap := map[[3]int]bool{}
	var order [][3]int
	for _, c := range comps.list {
		if !c.vented {
			continue
		}
		for _, t := range c.tiles {
			if gantry[t] {
				continue
			}
			for _, d := range fourSides {
				if outside([3]int{t[0] + d[0], t[1] + d[1], t[2]}) {
					gap[t] = true
					order = append(order, t)
					break
				}
			}
		}
	}
	isGap := map[[3]int]bool{}
	for t := range gap {
		isGap[t] = true
	}
	groups := tileGroups(order, gap)
	for _, g := range groups {
		for i, t := range g {
			straight := false
			for _, d := range fourSides {
				in := [3]int{t[0] - d[0], t[1] - d[1], t[2]}
				straight = straight || outside([3]int{t[0] + d[0], t[1] + d[1], t[2]}) && !outside(in) && !isGap[in] &&
					classifyAir(lvl, in[0], in[1], in[2]) == airFloor
			}
			if straight {
				g[0], g[i] = g[i], g[0]
				break
			}
		}
	}
	return groups
}

// finishBoardedHull seals a boarded ship's hull (footprint x0, y0, w, h on
// deck z): its gaps, and the rubble in its outer wall (a gap once dug out),
// become hull wall, and its one airlock goes on: a chamber out from the
// outer wall, aft first, as a derelict's door. Its outer door is the crew's
// (Held), and outside it is the gantry the party beams onto; landing is
// false with no room for one. It draws nothing from any random source.
func finishBoardedHull(lvl *world.Level, x0, y0, w, h, z int) (landing bool) {
	for _, g := range hullGaps(lvl) {
		for _, t := range g {
			lvl.SetMiddle(t[0], t[1], t[2], derelict.HullWall, 0)
		}
	}
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if outerRubble(lvl, x, y, z) {
				lvl.SetMiddle(x, y, z, derelict.HullWall, 0)
			}
		}
	}
	x, y, dx, dy, ok := airlockCell(lvl, x0, y0, w, h, z, ship.ChamberReach+gantryLen)
	landing = ok
	if !ok {
		x, y, dx, dy, ok = airlockCell(lvl, x0, y0, w, h, z, ship.ChamberReach)
	}
	if ok {
		for k := 1; k <= ship.ChamberReach; k++ {
			for side := -ship.ChamberSide; side <= ship.ChamberSide; side++ {
				lvl.SetSurfaceZ(x+dx*k+dy*side, y+dy*k+dx*side, z)
			}
		}
		_, outer := ship.SealedAirlock(lvl, x, y, z, dx, dy)
		if ad := components.AirlockDoorOf(outer); ad != nil {
			ad.Held = landing // with no way to it from outside, the party beams in and may use it
		}
		if landing {
			layGantry(lvl, x+dx*ship.ChamberReach, y+dy*ship.ChamberReach, z, dx, dy)
		}
	}
	markAirlocks(lvl)
	return landing
}

// outerRubble reports rubble at (x, y, z) with open space beside it.
func outerRubble(lvl *world.Level, x, y, z int) bool {
	if !rubbleAt(lvl, x, y, z) {
		return false
	}
	for _, d := range fourSides {
		if openVoid(lvl, x+d[0], y+d[1], z) {
			return true
		}
	}
	return false
}

func markAirlocks(lvl *world.Level) {
	if lvl.Flags == nil {
		lvl.Flags = map[string]any{}
	}
	lvl.Flags[airlocksFitted] = "1"
}

// fitAirlocks closes every gap in the hull on lvl for the player: an airlock
// in its first tile, hull wall in the rest. Anyone or anything in the way
// is moved inside. It returns how many airlocks it fitted.
func fitAirlocks(lvl *world.Level) int {
	gaps := hullGaps(lvl)
	for _, g := range gaps {
		for i, t := range g {
			if i == 0 {
				e, err := factory.Create("airlock", t[0], t[1], t[2])
				if err != nil {
					log.Printf("[ship] airlock: %v", err)
					continue
				}
				e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).OwnedBy = systems.PlayerFaction
				moveOff(lvl, t)
				lvl.AddEntity(e)
				continue
			}
			lvl.SetMiddle(t[0], t[1], t[2], derelict.HullWall, 0)
			moveOff(lvl, t)
			lvl.InvalidateSunColumn(t[0], t[1])
		}
	}
	return len(gaps)
}

// moveOff moves whatever is on t to the nearest free floor.
func moveOff(lvl *world.Level, t [3]int) {
	var buf []*ecs.Entity
	lvl.GetEntitiesAt(t[0], t[1], t[2], &buf)
	for _, e := range append([]*ecs.Entity(nil), buf...) {
		if x, y, z := freeLandingTile(lvl, t[0], t[1], t[2]); x != t[0] || y != t[1] {
			lvl.PlaceEntity(x, y, z, e)
		}
	}
}

// fitClaimedAirlocks closes the gaps of a claimed ship whose deck was built
// before boarded hulls were finished (decision 34), once. A ship launched from a yard is closed
// already.
func (sh *playerShip) fitClaimedAirlocks(lvl *world.Level) {
	if !claimedShip(sh.rec) || sh.rec.Make == yardBuiltMake || lvl.Flags[airlocksFitted] != nil {
		return
	}
	fitAirlocks(lvl)
	markAirlocks(lvl)
}

// claimedAirLine tells what a ship just claimed is like to breathe in: ""
// when it holds its air (a rival's ship, sealed), else (a derelict, a deck
// built before decision 36) how many holes it has and who of the player's
// aboard has nothing against it.
//
// A ship that was theirs before (back) has rooms that close off from one
// another, and those with no hole of their own fill by themselves.
func (sh *playerShip) claimedAirLine(back bool) string {
	lvl := sh.level()
	if lvl == nil {
		return ""
	}
	sh.fitClaimedAirlocks(lvl)
	sh.updateAir(lvl, 0)
	if len(sh.air.in) == 0 {
		return ""
	}
	line := fmt.Sprintf("Her hull is open to space in %d places: she has no air until they are patched.", len(sh.breaches())) // DRAFT
	if len(sh.breaches()) == 0 {
		line = "She has no air: something stands open to space. Look to her airlock." // DRAFT
	}
	if back && len(sh.breaches()) > 0 {
		line = fmt.Sprintf("Her hull is open to space in %d places. A room has air again once its own holes are patched, and her people can be woken when their pods' room and the room they step out into have it.", len(sh.breaches())) // DRAFT
	}
	var bare []string
	for _, e := range sh.colonists() {
		if workerai.CaughtWithoutAir(lvl, e) {
			bare = append(bare, colonistName(e))
		}
	}
	if len(bare) > 0 {
		line += fmt.Sprintf(" No full outfit or space suit: %s. Move them to another ship at once.", strings.Join(bare, ", ")) // DRAFT
	}
	return line
}

// onGantryDeck is workerai.OutsideHull: floor of a gantry outside one of the
// player's ships (a level with an air map).
func onGantryDeck(lvl *world.Level, x, y, z int) bool {
	if lvl == nil || lvl.Air == nil || classifyAir(lvl, x, y, z) != airFloor {
		return false
	}
	return gantryTiles(lvl, doorPlaces(lvl), findCompartments(lvl, nil))[[3]int{x, y, z}]
}
