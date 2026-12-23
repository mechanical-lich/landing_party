package path

import (
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The way through an airlock (docs/brainstorm/ship_stations_plan.md, "People
// work the airlock themselves"). One of the player's people may plan a route
// through a shut airlock door, at a price; workerai/airlock_use.go works the
// doors as they come to them. Everyone else, and every level with no airlock
// door aboard a ship, plans as before: the rule is asked only of those
// AirlocksFor names one for, not of world.IsDoorPassableByFaction, which all
// factions share.

// AirlocksFor is level's airlocks for one who works them: any of the
// player's people or robots. nil for anyone else (a rival's crew, a
// prisoner), and on a level with none.
func AirlocksFor(level *world.Level, e *ecs.Entity) *world.Airlocks {
	if level == nil || level.Airlocks == nil || !e.HasComponents(components.Worker, components.Settlement) {
		return nil
	}
	// "<faction>:<place>" is a faction's settlement.
	if strings.Contains(e.GetComponent(components.Settlement).(*components.SettlementComponent).Name, ":") ||
		components.PrisonerOf(e) != nil || components.IsHostileWorker(e) {
		return nil
	}
	return level.Airlocks
}

// AirlockDoorWorks reports an airlock door one with locks can work: on an
// airlock, and not locked by another's hand (a rival's, not yet forced).
func AirlockDoorWorks(locks *world.Airlocks, e *ecs.Entity) bool {
	ad := components.AirlockDoorOf(e)
	if locks == nil || ad == nil || ad.Held && !locks.Own {
		return false
	}
	pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return ok && locks.RoomOf([3]int{pc.GetX(), pc.GetY(), pc.GetZ()}) != nil
}

// lockedOut reports a door of an airlock of locks still locked by another's
// hand.
func lockedOut(locks *world.Airlocks) bool {
	return locks != nil && !locks.Own && locks.AnyDoor(func(e *ecs.Entity) bool {
		ad := components.AirlockDoorOf(e)
		return ad != nil && ad.Held
	})
}

// airlockPrice is what a shut airlock door costs a route: half of the
// airlock's steps.
func airlockPrice(locks *world.Airlocks) func(e *ecs.Entity) (float64, bool) {
	if locks == nil {
		return nil
	}
	return func(e *ecs.Entity) (float64, bool) {
		return float64(locks.Steps) / 2, AirlockDoorWorks(locks, e)
	}
}

// needsSteady reports a route of one who works airlocks to be searched again
// exactly: through an airlock's shut door, which the quick search may only
// have blundered into, or over no floor.
func needsSteady(level *world.Level, locks *world.Airlocks, steps []int) bool {
	if locks == nil {
		return false
	}
	for i := 1; i < len(steps); i++ {
		t := level.Level.GetTilePtrIndex(steps[i])
		x, y, z := t.Coords()
		if e := level.GetSolidEntityAt(x, y, z); e != nil && AirlockDoorWorks(locks, e) || i < len(steps)-1 && noFooting(t) {
			return true
		}
	}
	return false
}

// noFooting reports a tile with nothing to stand on.
func noFooting(t *world.Tile) bool {
	if !t.Floor.IsEmpty() {
		return false
	}
	if t.Middle.IsEmpty() {
		return true
	}
	def := world.TileDefinitions[t.Middle.Type]
	return !def.StairsUp && !def.StairsDown
}
