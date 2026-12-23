package path

import (
	"sort"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/path"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// VacuumResistSkill grants the ability to traverse space tiles. Granted by
// equipping a full enviro outfit.
const VacuumResistSkill = "vacuum_resist"

const (
	FlyingSkill      = "flying"      // 3D movement through air tiles, no stair requirement
	SpacefaringSkill = "spacefaring" // 3D movement through air or space tiles
	ClimbingSkill    = "climbing"    // 3D movement only when adjacent solid wall exists
	BurrowingSkill   = "burrowing"   // 3D movement through solid underground tiles
)

// pathOffsets mirrors the six cardinal directions used in rllayered.
var pathOffsets = [6][3]int{
	{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1},
}

var (
	pathRequestsThisFrame   = 0
	maxPathRequestsPerFrame = 10

	pathfinder = path.NewAStar(2048)
)

// Planning costs of a person on a route (world.PersonPathCost). One of the
// mover's own faction moves for them (steps aside or swaps), so a route
// goes through them rather than far round; workerai prices an idle one
// lower still.
const (
	OwnPersonCost  = 12.0
	IdlePersonCost = 2.0
)

func init() {
	world.PersonPathCost = func(e *ecs.Entity, faction string) (float64, bool) {
		if !e.HasComponent(components.Worker) {
			return 0, false
		}
		if faction != "" && factionOf(e) == faction {
			return OwnPersonCost, true
		}
		return world.StrangerPathCost(), true
	}
}

// factionOf is an entity's Description faction ("" without one).
func factionOf(e *ecs.Entity) string {
	if dc, ok := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok {
		return dc.Faction
	}
	return ""
}

func ResetFrameCounter() {
	pathRequestsThisFrame = 0
}

func GetPossiblePathForEntity(level *world.Level, entity *ecs.Entity, fromTile, toTile *world.Tile, reuse []int) []int {
	faction := factionOf(entity)
	// A walker with no protection from radiation routes round it (read now,
	// so gear put on or taken off changes the next route found;
	// radiation_avoidance_plan.md, section 1).
	shun := !skills.RadiationProtected(entity)

	if skills.Has(entity, SpacefaringSkill) {
		return getCustomPath(level, &flyingGraph{level: level, faction: faction, allowSpace: true, shunRadiation: shun}, shun, fromTile, toTile, reuse)
	}
	if skills.Has(entity, FlyingSkill) {
		return getCustomPath(level, &flyingGraph{level: level, faction: faction, allowSpace: false, shunRadiation: shun}, shun, fromTile, toTile, reuse)
	}
	if skills.Has(entity, ClimbingSkill) {
		return getCustomPath(level, &climbingGraph{level: level, faction: faction, shunRadiation: shun}, shun, fromTile, toTile, reuse)
	}
	if skills.Has(entity, BurrowingSkill) {
		return getBurrowingPath(level, &burrowingGraph{level: level, faction: faction, shunRadiation: shun}, shun, fromTile, toTile, reuse)
	}

	vacuum := skills.Has(entity, VacuumResistSkill)
	// Air aboard (ship_stations_plan.md, stage 2b): one who breathes and is
	// not protected keeps out of a room without air.
	airOK := vacuum || !components.Breathes(entity)
	return getPossiblePathAir(level, faction, vacuum, shun, airOK, AirlocksFor(level, entity), fromTile, toTile, reuse)
}

// GetPossiblePath is a route for no one in particular: no faction's doors,
// no vacuum, and radiation not shunned.
func GetPossiblePath(level *world.Level, fromTile, toTile *world.Tile, reuse []int) []int {
	return getPossiblePath(level, "", false, false, fromTile, toTile, reuse)
}

// targetOffsets are the tiles a route may end on for a target: the target,
// then its four sides (the target itself may be solid: a face to mine).
var targetOffsets = [5][3]int{{0, 0, 0}, {-1, 0, 0}, {1, 0, 0}, {0, -1, 0}, {0, 1, 0}}

// endOffsets is targetOffsets for a walker; one that shuns radiation tries
// the target's clean sides before its radiated ones, so it works a face
// from clean ground where it can. The target itself stays first.
func endOffsets(level *world.Level, shun bool, x, y, z int) [5][3]int {
	offs := targetOffsets
	if !shun {
		return offs
	}
	sides := offs[1:]
	sort.SliceStable(sides, func(i, j int) bool {
		return !radiatedAt(level, x+sides[i][0], y+sides[i][1], z) && radiatedAt(level, x+sides[j][0], y+sides[j][1], z)
	})
	return offs
}

func radiatedAt(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	return t != nil && t.Radiation > 0
}

// crossesRadiation reports whether a route steps on a radiated tile between
// its ends (where it starts and the target it goes to are not its choice).
func crossesRadiation(level *world.Level, steps []int) bool {
	for i := 1; i < len(steps)-1; i++ {
		if level.Level.GetTilePtrIndex(steps[i]).Radiation > 0 {
			return true
		}
	}
	return false
}

// getCustomPath runs A* with a caller-supplied graph (flying, spacefaring, climbing).
// Skips the stair/floating validation used by getPossiblePath.
func getCustomPath(level *world.Level, graph path.Graph, shun bool, fromTile, toTile *world.Tile, reuse []int) []int {
	if pathRequestsThisFrame >= maxPathRequestsPerFrame {
		return nil
	}
	pathRequestsThisFrame++

	toX, toY, toZ := toTile.Coords()
	fromX, fromY, _ := fromTile.Coords()

	for _, offset := range endOffsets(level, shun, toX, toY, toZ) {
		nx, ny, nz := toX+offset[0], toY+offset[1], toZ+offset[2]
		fx, fy := fromX+offset[0], fromY+offset[1]
		if fx < 0 || fx >= level.Width || fy < 0 || fy >= level.Height {
			continue
		}
		if nx < 0 || nx >= level.Width || ny < 0 || ny >= level.Height || nz < 0 || nz >= level.Depth {
			continue
		}
		targetTile := level.GetTileAt(nx, ny, nz)
		if targetTile == nil || targetTile.IsSolid() {
			continue
		}

		steps, _, found := pathfinder.Path(graph, fromTile.Idx, targetTile.(*world.Tile).Idx)
		if !found {
			continue
		}
		if shun && crossesRadiation(level, steps) {
			// The graph's squared-distance heuristic outweighs a radiated
			// step's cost over a long way, as it does a wall's: search again
			// with a heuristic that never overestimates, for the true least
			// cost route (round the radiation, or across its weakest tiles).
			if again, _, ok := pathfinder.Path(steadyOf{graph, level}, fromTile.Idx, targetTile.(*world.Tile).Idx); ok {
				steps = again
			}
		}

		var result []int
		if cap(reuse) >= len(steps) {
			result = reuse[:len(steps)]
		} else {
			result = make([]int, len(steps))
		}
		copy(result, steps)
		return result
	}
	return nil
}

// getBurrowingPath is like getCustomPath but also searches z-adjacent tiles
// for the target, allowing a burrowing entity underground to path toward a
// surface entity.
func getBurrowingPath(level *world.Level, graph path.Graph, shun bool, fromTile, toTile *world.Tile, reuse []int) []int {
	if pathRequestsThisFrame >= maxPathRequestsPerFrame {
		return nil
	}
	pathRequestsThisFrame++

	toX, toY, toZ := toTile.Coords()
	fromX, fromY, _ := fromTile.Coords()

	offsets := [][]int{{0, 0, 0}, {-1, 0, 0}, {1, 0, 0}, {0, -1, 0}, {0, 1, 0}, {0, 0, 1}, {0, 0, -1}}
	for _, offset := range offsets {
		nx, ny, nz := toX+offset[0], toY+offset[1], toZ+offset[2]
		fx, fy := fromX+offset[0], fromY+offset[1]
		if fx < 0 || fx >= level.Width || fy < 0 || fy >= level.Height {
			continue
		}
		if nx < 0 || nx >= level.Width || ny < 0 || ny >= level.Height || nz < 0 || nz >= level.Depth {
			continue
		}
		targetTile := level.GetTileAt(nx, ny, nz)
		if targetTile == nil {
			continue
		}

		steps, _, found := pathfinder.Path(graph, fromTile.Idx, targetTile.(*world.Tile).Idx)
		if !found {
			continue
		}
		if shun && crossesRadiation(level, steps) {
			// The graph's squared-distance heuristic outweighs a radiated
			// step's cost over a long way, as it does a wall's: search again
			// with a heuristic that never overestimates, for the true least
			// cost route (round the radiation, or across its weakest tiles).
			if again, _, ok := pathfinder.Path(steadyOf{graph, level}, fromTile.Idx, targetTile.(*world.Tile).Idx); ok {
				steps = again
			}
		}

		var result []int
		if cap(reuse) >= len(steps) {
			result = reuse[:len(steps)]
		} else {
			result = make([]int, len(steps))
		}
		copy(result, steps)
		return result
	}
	return nil
}

func getPossiblePath(level *world.Level, faction string, vacuumResist, shun bool, fromTile, toTile *world.Tile, reuse []int) []int {
	return getPossiblePathAir(level, faction, vacuumResist, shun, true, nil, fromTile, toTile, reuse)
}

// entersAirless reports whether a route steps from a tile with air onto
// one without (the air aboard a ship, stage 2b).
func entersAirless(level *world.Level, steps []int) bool {
	if level.Air == nil {
		return false
	}
	for i := 1; i < len(steps); i++ {
		a, b := level.Level.GetTilePtrIndex(steps[i-1]), level.Level.GetTilePtrIndex(steps[i])
		ax, ay, az := a.Coords()
		bx, by, bz := b.Coords()
		if level.Air.None(bx, by, bz) && !level.Air.None(ax, ay, az) {
			return true
		}
	}
	return false
}

// getPossiblePathAir is a walker's route. locks is the airlocks they can work
// (airlock.go), nil for none.
func getPossiblePathAir(level *world.Level, faction string, vacuumResist, shun, airOK bool, locks *world.Airlocks, fromTile, toTile *world.Tile, reuse []int) []int {
	if pathRequestsThisFrame >= maxPathRequestsPerFrame {
		return nil
	}
	pathRequestsThisFrame++

	// Use entity-aware cost function: faction-aware doors + optional space
	// traversal for vacuum-resistant entities (enviro suit equipped).
	level.PathCostFunc = world.PathCostFunctionThrough(level, faction, vacuumResist, shun, airOK, airlockPrice(locks))

	toX, toY, toZ := toTile.Coords()
	fromX, fromY, _ := fromTile.Coords()

	for _, offset := range endOffsets(level, shun, toX, toY, toZ) {
		nx, ny, nz := toX+offset[0], toY+offset[1], toZ+offset[2]
		fx, fy := fromX+offset[0], fromY+offset[1]
		if fx < 0 || fx >= level.Width || fy < 0 || fy >= level.Height {
			continue
		}
		if nx < 0 || nx >= level.Width || ny < 0 || ny >= level.Height || nz < 0 || nz >= level.Depth {
			continue
		}
		targetTile := level.GetTileAt(nx, ny, nz)
		if targetTile == nil || targetTile.IsSolid() {
			continue
		}

		steps, _, found := pathfinder.Path(level.Level, fromTile.Idx, targetTile.(*world.Tile).Idx)
		if !found {
			continue
		}
		if crossesSolid(level, steps) || crossesSolidEntity(level, faction, locks, steps) || needsSteady(level, locks, steps) {
			// The level's heuristic (squared distance) outweighs a wall's cost
			// over a long walk, so the search went through one: a worker
			// cannot follow that. Search again with a step cost and a
			// heuristic that agree (phase D: a raid party walking out of its
			// camp to a colony 300 tiles away stood at its wall).
			if again, _, ok := pathfinder.Path(steadyGraph{level}, fromTile.Idx, targetTile.(*world.Tile).Idx); ok {
				steps = again
			}
		} else if !airOK && entersAirless(level, steps) {
			// A room without air costs what a wall does: the same search
			// again, and refused if it still goes in.
			if again, _, ok := pathfinder.Path(steadyGraph{level}, fromTile.Idx, targetTile.(*world.Tile).Idx); ok {
				steps = again
			}
		} else if shun && crossesRadiation(level, steps) {
			// Likewise a radiated step's cost (radiation_avoidance_plan.md):
			// the true least cost route goes round, or crosses by the least
			// radiated tiles.
			if again, _, ok := pathfinder.Path(steadyGraph{level}, fromTile.Idx, targetTile.(*world.Tile).Idx); ok {
				steps = again
			}
		}

		// Validate: correct stair use, no floating, no solid steps
		_, _, fromZ := fromTile.Coords()
		zDiff := toZ - fromZ
		if zDiff < 0 {
			zDiff = -zDiff
		}
		zDiff *= 2 // each z transition needs an up and a down stair tile

		stairCount, floating, blocked := 0, false, false
		locked := lockedOut(locks)
		for i, stepID := range steps {
			st := level.Level.GetTilePtrIndex(stepID)
			// Stair semantics live on the Middle slot. Missing Middle = the
			// cell is air/empty and counts as a non-stair.
			var midDef world.TileDefinition
			if !st.Middle.IsEmpty() {
				midDef = world.TileDefinitions[st.Middle.Type]
			}
			if midDef.StairsUp || midDef.StairsDown {
				stairCount++
			}
			if (st.Middle.IsEmpty() || midDef.Air || midDef.Space) && !vacuumResist {
				// Layered model: a cell is "floating" if it has no Floor
				// (nothing to stand on).
				if st.Floor.IsEmpty() {
					floating = true
				}
			}
			if i != 0 && i != len(steps)-1 {
				sx, sy, sz := st.Coords()
				e := level.GetSolidEntityAt(sx, sy, sz)
				if e != nil && !world.IsDoorPassableByFaction(e, faction) && !e.HasComponent(components.Worker) && !AirlockDoorWorks(locks, e) {
					blocked = true
				}
				// For those who work airlocks a void to stand before is no
				// way; nor is a wall to walk up to, while a rival's lock keeps
				// them out: the order waits for the door.
				if locks != nil && (noFooting(st) || locked && midDef.Solid) {
					blocked = true
				}
			}
		}
		if !airOK && entersAirless(level, steps) {
			continue
		}
		if zDiff > stairCount || floating || blocked {
			continue
		}

		var result []int
		if cap(reuse) >= len(steps) {
			result = reuse[:len(steps)]
		} else {
			result = make([]int, len(steps))
		}
		copy(result, steps)
		return result
	}
	return nil
}

// CrossesSolid is crossesSolid: a path a walker cannot follow without
// digging (free time passes over a seat behind rubble, ship stations stage 1).
func CrossesSolid(level *world.Level, steps []int) bool { return crossesSolid(level, steps) }

// crossesSolid reports whether a path steps through a solid tile on the way
// (the ends may be solid: a mining target, a worker's own wall tile).
func crossesSolid(level *world.Level, steps []int) bool {
	for i := 1; i < len(steps)-1; i++ {
		st := level.Level.GetTilePtrIndex(steps[i])
		if !st.Middle.IsEmpty() && world.TileDefinitions[st.Middle.Type].Solid {
			return true
		}
	}
	return false
}

// crossesSolidEntity reports whether a path steps through a solid entity
// a walker cannot pass on the way (a bed, a pod, a machine; not a door its
// faction opens or an airlock's they work, not a worker): the search's heuristic can outweigh such a
// step's cost as it can a wall's, and the path is then refused (a Labourer
// at the start room's far side found no way round the bunks to the drive).
func crossesSolidEntity(level *world.Level, faction string, locks *world.Airlocks, steps []int) bool {
	for i := 1; i < len(steps)-1; i++ {
		sx, sy, sz := level.Level.GetTilePtrIndex(steps[i]).Coords()
		if e := level.GetSolidEntityAt(sx, sy, sz); e != nil && !world.IsDoorPassableByFaction(e, faction) && !e.HasComponent(components.Worker) && !AirlockDoorWorks(locks, e) {
			return true
		}
	}
	return false
}

// steadyGraph is a level's graph with a step cost of 1 on top of the
// level's costs and a Manhattan heuristic, which never overestimates: a
// true shortest path, found by exploring more of the map than the level's
// own greedy search. Used only when that search crossed a wall.
type steadyGraph struct{ level *world.Level }

func (g steadyGraph) PathNeighborIDs(id int, buf []int) []int {
	return g.level.Level.PathNeighborIDs(id, buf)
}
func (g steadyGraph) PathCost(from, to int) float64 { return 1 + g.level.Level.PathCost(from, to) }
func (g steadyGraph) PathEstimate(from, to int) float64 {
	x1, y1, z1 := g.level.Level.GetTilePtrIndex(from).Coords()
	x2, y2, z2 := g.level.Level.GetTilePtrIndex(to).Coords()
	return float64(absInt(x2-x1) + absInt(y2-y1) + absInt(z2-z1))
}

// steadyOf is steadyGraph for a walker's own graph (a flier's, a climber's,
// a burrower's), whose steps already cost at least 1.
type steadyOf struct {
	g     path.Graph
	level *world.Level
}

func (s steadyOf) PathNeighborIDs(id int, buf []int) []int { return s.g.PathNeighborIDs(id, buf) }
func (s steadyOf) PathCost(from, to int) float64           { return s.g.PathCost(from, to) }
func (s steadyOf) PathEstimate(from, to int) float64 {
	return steadyGraph{s.level}.PathEstimate(from, to)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
