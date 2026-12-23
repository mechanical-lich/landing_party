package world

import (
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rllayered"
	"github.com/mechanical-lich/mlge/ecs"
)

// Tile is a layered cell with Floor/Middle slots. A cell's ceiling is the
// Floor of the cell above it (see rllayered.Tile).
type Tile = rllayered.Tile

// getPathCostFunction returns the game-specific A* cost function for the level.
func getPathCostFunction(level *Level) func(from, to *Tile) float64 {
	return PathCostFunctionForFaction(level, "")
}

// PathCostFunctionForFaction returns an A* cost function that treats doors
// owned by faction as low-cost passable rather than high-cost blockers.
func PathCostFunctionForFaction(level *Level, faction string) func(from, to *Tile) float64 {
	return PathCostFunctionForEntity(level, faction, false)
}

// PathCostFunctionForEntity returns a cost function that allows space tiles
// when vacuumResist is true. Layer-aware: rejects cells with no Floor (you
// can't stand there) and blocks based on the Middle slot.
func PathCostFunctionForEntity(level *Level, faction string, vacuumResist bool) func(from, to *Tile) float64 {
	return PathCostFunctionForWalker(level, faction, vacuumResist, false)
}

// PathCostFunctionForWalker is PathCostFunctionForEntity for a walker that
// shuns radiation or not: one with no protection from it (shunRadiation)
// pays RadiationStepCost more for a step onto a radiated tile, so its route
// goes round radiated ground and, where it must cross, crosses by the least
// radiated tiles (radiation_avoidance_plan.md, section 1).
func PathCostFunctionForWalker(level *Level, faction string, vacuumResist, shunRadiation bool) func(from, to *Tile) float64 {
	return PathCostFunctionForBreather(level, faction, vacuumResist, shunRadiation, vacuumResist)
}

// PathCostFunctionForBreather is PathCostFunctionForWalker with the air
// aboard a ship (air.go): a walker that needs air and is not protected
// (airOK false) never steps from a tile with air onto one without; one
// already without air may walk on, to get out.
func PathCostFunctionForBreather(level *Level, faction string, vacuumResist, shunRadiation, airOK bool) func(from, to *Tile) float64 {
	return PathCostFunctionThrough(level, faction, vacuumResist, shunRadiation, airOK, nil)
}

// PathCostFunctionThrough is PathCostFunctionForBreather for a walker who
// works some solid things out of their way (a shut airlock door): through is
// what one costs them, false for any other. nil: none.
func PathCostFunctionThrough(level *Level, faction string, vacuumResist, shunRadiation, airOK bool, through func(e *ecs.Entity) (float64, bool)) func(from, to *Tile) float64 {
	return func(from, to *Tile) float64 {
		if !airOK && level.Air != nil {
			tx, ty, tz := to.Coords()
			if level.Air.None(tx, ty, tz) {
				if fx, fy, fz := from.Coords(); !level.Air.None(fx, fy, fz) {
					return 5000.0
				}
			}
		}
		// Middle slot decides blocking. Empty Middle = walkable through.
		isStairTile := false
		if !to.Middle.IsEmpty() {
			midDef := TileDefinitions[to.Middle.Type]
			if midDef.Solid || midDef.Water {
				return 5000.0
			}
			if midDef.Space && !vacuumResist {
				return 5000.0
			}
			isStairTile = midDef.StairsUp || midDef.StairsDown
		}

		// Need ground to stand on — but stairs are self-supporting so skip
		// the floor check for stair tiles painted into previously-solid ground.
		if to.Floor.IsEmpty() && !isStairTile {
			return 5000.0
		}

		cost := 0.0
		_, _, fromZ := from.Coords()
		toX, toY, toZ := to.Coords()

		// Stair traversal still reads the Middle slot of `from`. A z step
		// without the right stair under foot is never valid (the path checks
		// reject it), so it costs far more than any penalty a valid route can
		// carry: else a worker standing on a stair landing (+1000) makes the
		// invalid drop beside the shaft look as cheap, the search returns it,
		// and the shaft is unreachable (the director's digging found this).
		if fromZ != toZ {
			if from.Middle.IsEmpty() {
				return invalidZStep
			}
			fromDef := TileDefinitions[from.Middle.Type]
			if fromZ < toZ && !fromDef.StairsUp {
				return invalidZStep
			}
			if fromZ > toZ && !fromDef.StairsDown {
				return invalidZStep
			}
		}

		e := level.GetSolidEntityAt(toX, toY, toZ)
		if e != nil {
			if faction != "" && IsDoorPassableByFaction(e, faction) {
				cost += 10
			} else if c, person := personCost(e, faction); person {
				cost += c
			} else if c, ok := throughCost(through, e); ok {
				cost += c
			} else {
				// Furniture, a closed door, a creature: a route through it
				// is refused after the search (path.getPossiblePath), so it
				// costs what a wall does. Priced as a person once (1000), a
				// bed was as cheap to plan through as the people beside it,
				// and a room of people and beds gave no path (the start
				// room's idle crowd, day length plan).
				cost += solidEntityCost
			}
		}
		if shunRadiation {
			cost += RadiationStepCost(to.Radiation)
		}

		return cost
	}
}

// The planning cost of a step onto a radiated tile for a walker with no
// protection from it: RadiationStepBase plus RadiationStepPerLevel for each
// level of the tile's radiation (1 to 255), in steps of clean ground, so a
// route walks up to that many steps further to keep off one such tile. A
// cost, never a wall: with no other way the walker crosses. DRAFT numbers
// (radiation_avoidance_plan.md): radiation 40 costs 26, 255 costs 79.
const (
	RadiationStepBase     = 16.0
	RadiationStepPerLevel = 0.25
)

// RadiationStepCost is what a step onto a tile of radiation r adds to an
// unprotected walker's route (0 on clean ground).
func RadiationStepCost(r uint8) float64 {
	if r == 0 {
		return 0
	}
	return RadiationStepBase + RadiationStepPerLevel*float64(r)
}

// solidEntityCost is a solid thing in the way that is not a person: a wall's
// cost.
const solidEntityCost = 5000.0

// strangerCost is a person of another faction in the way (a mover cannot
// ask them to stand aside).
const strangerCost = 1000.0

// PersonPathCost prices a person standing on a route for a mover of the
// faction; person is false when e is no person (then it is a solid thing).
// The path package sets it (anyone with a Worker component is a person) and
// workerai refines it: an idle person of the mover's own will step aside,
// so costs little.
var PersonPathCost func(e *ecs.Entity, faction string) (cost float64, person bool)

func personCost(e *ecs.Entity, faction string) (float64, bool) {
	if PersonPathCost == nil {
		return strangerCost, true // as before the hook: anything solid
	}
	return PersonPathCost(e, faction)
}

// StrangerPathCost is what a person of another faction costs on a route.
func StrangerPathCost() float64 { return strangerCost }

func throughCost(through func(e *ecs.Entity) (float64, bool), e *ecs.Entity) (float64, bool) {
	if through == nil {
		return 0, false
	}
	return through(e)
}

// invalidZStep is the cost of a z step with no stair for it.
const invalidZStep = 1e7

// IsDoorPassableByFaction returns true if the entity is a door that allows the given faction.
func IsDoorPassableByFaction(e *ecs.Entity, faction string) bool {
	if !e.HasComponent(rlcomponents.Door) {
		return false
	}
	door := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
	if door.Locked {
		return false
	}
	return door.OwnedBy != "" && door.OwnedBy == faction
}
