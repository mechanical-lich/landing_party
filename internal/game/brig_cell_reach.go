package game

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// A cell the player's people cannot bring a prisoner to (its cot's open
// side walled off, as by the brig's own fixtures) is passed over for a
// free one they can (getting_a_ship_plan.md, "As built (stage 2)", "Known
// problems": such a cell was tried and given up every hour).

// cellReachMax bounds the flood: more tiles than any ship's decks hold.
const cellReachMax = 60000

// cellReachEntry is the tiles a prisoner can be walked to from where they
// lie, worked out at the campaign's tick for a prisoner at pos.
type cellReachEntry struct {
	tick   uint64
	pos    [3]int
	region map[[3]int]bool
}

// prisonerReach is the tiles of level the holder's people can walk a
// prisoner to from where they lie: a flood over the steps the walkers' own
// route costs allow (no wall, no furniture, no door that is not theirs).
// nil when nobody of the holder's is on the level to walk them (then no
// cell is judged). Kept for an hour or until the prisoner moves.
func (wm *WorldManager) prisonerReach(level *world.Level, prisoner *ecs.Entity) map[[3]int]bool {
	px, py, pz, ok := entityXYZ(prisoner)
	if !ok || level == nil || level.GetTilePtr(px, py, pz) == nil || prisonerAt(level, px, py, pz) != prisoner {
		return nil // not on this level (a cell on another ship): not judged
	}
	p := components.PrisonerOf(prisoner)
	if p == nil {
		return nil
	}
	faction := ""
	found := false
	for _, e := range level.Entities {
		if components.IsColonyWorker(e, p.Held) {
			if dc, ok := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok {
				faction = dc.Faction
			}
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	pos := [3]int{px, py, pz}
	if wm.cellReach == nil {
		wm.cellReach = map[*ecs.Entity]*cellReachEntry{}
	}
	now := uint64(0)
	if wm.Campaign != nil {
		now = uint64(wm.Campaign.StarTick)
	}
	if c := wm.cellReach[prisoner]; c != nil && c.pos == pos && now >= c.tick && now < c.tick+prisonerHour {
		return c.region
	}
	cost := world.PathCostFunctionForWalker(level, faction, false, false)
	region := map[[3]int]bool{pos: true}
	queue := [][3]int{pos}
	for len(queue) > 0 && len(region) < cellReachMax {
		c := queue[0]
		queue = queue[1:]
		from := level.GetTilePtr(c[0], c[1], c[2])
		for _, d := range reachSteps {
			n := [3]int{c[0] + d[0], c[1] + d[1], c[2] + d[2]}
			if region[n] {
				continue
			}
			to := level.GetTilePtr(n[0], n[1], n[2])
			if to == nil || cost(from, to) >= cellReachWall {
				continue
			}
			region[n] = true
			queue = append(queue, n)
		}
	}
	wm.cellReach[prisoner] = &cellReachEntry{tick: now, pos: pos, region: region}
	return region
}

// reachSteps are the steps a walker's route takes: the four sides, and up
// and down a stair (the level's path graph).
var reachSteps = [6][3]int{{-1, 0, 0}, {1, 0, 0}, {0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1}}

// cellReachWall is the step cost the walkers' route treats as a wall (a
// solid tile or thing, a door not theirs, a stair not there).
const cellReachWall = 5000.0

// cellApproach is the open tile beside the cot at (x, y, z) a prisoner is
// laid on it from: the first, in besideOpen's order, the prisoner can be
// walked to. ok false when there is none.
func (wm *WorldManager) cellApproach(level *world.Level, prisoner *ecs.Entity, x, y, z int) (int, int, bool) {
	region := wm.prisonerReach(level, prisoner)
	for _, d := range besideOrder {
		ax, ay := x+d[0], y+d[1]
		if !isStandable(level, ax, ay, z) {
			continue
		}
		if region == nil || region[[3]int{ax, ay, z}] {
			return ax, ay, true
		}
	}
	return 0, 0, false
}

// forgetCellReach drops what was worked out for those no longer held.
func (wm *WorldManager) forgetCellReach() {
	for e := range wm.cellReach {
		if components.PrisonerOf(e) == nil || e.HasComponent(rlcomponents.Dead) {
			delete(wm.cellReach, e)
		}
	}
}

// cellOutOfReach reports a cell on level that would hold prisoner, free and
// open on a side, but that nobody can bring them to from where they lie.
func (wm *WorldManager) cellOutOfReach(level *world.Level, prisoner *ecs.Entity) bool {
	for _, c := range wm.freeCells(level, prisoner) {
		if _, _, open := besideOpen(level, c[0], c[1], c[2]); !open {
			continue
		}
		if _, _, ok := wm.cellApproach(level, prisoner, c[0], c[1], c[2]); !ok {
			return true
		}
	}
	return false
}
