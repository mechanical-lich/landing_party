package workerai

import (
	"slices"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The suit rule (hull_breach_plan.md, stage 1, decision 1). Work on a tile
// open to space is done suited: a person who takes it without resisting
// vacuum walks to a container holding a space suit (a suit rack), puts one
// on over their gear, does the work, and hands it back to a rack once no
// vacuum work is left, with no order from the player. Suits are finite, so
// how many people work in vacuum at once is how many suits there are. It is
// general to any task whose tile is in vacuum (a Patch, a move, stage 2's
// work across a breached section), not special to patching.
//
// Anyone who already resists vacuum takes vacuum work as they are: a worn
// suit, the enviro pieces (decision 7; the owner, 2026-12-04: enviro gear
// counts), a body made for vacuum (a hive drone, a construction robot).
// Robots and anything else that can neither wear a suit nor resist vacuum
// leave it alone.

// SuitBlueprint is the space suit item; SuitTag its material tag, the one a
// suit rack accepts.
const (
	SuitBlueprint = "space_suit"
	SuitTag       = "space_suit"
)

// InVacuum reports whether (x, y, z) is open to space.
func InVacuum(level *world.Level, x, y, z int) bool {
	if level == nil {
		return false
	}
	t := level.GetTilePtr(x, y, z)
	return t != nil && world.IsSpaceTile(t)
}

// TaskInVacuum reports whether t's tile is open to space, or aboard a
// ship without air (ship_stations_plan.md, stage 2b, decision 25: work in
// a room without air is suited work).
func TaskInVacuum(level *world.Level, t *task.Task) bool {
	return t != nil && (InVacuum(level, t.X, t.Y, t.Z) || level.Airless(t.X, t.Y, t.Z))
}

// ResistsVacuum reports whether e may stand in vacuum as it is: a worn suit,
// an enviro piece, a spacefaring body.
func ResistsVacuum(e *ecs.Entity) bool {
	return skills.Has(e, fspath.VacuumResistSkill) || skills.Has(e, fspath.SpacefaringSkill)
}

// CanWearSuit reports whether e can put on a space suit: a worker with a
// bag and no chassis cap (a person; a robot's AvailableTasks scope it).
func CanWearSuit(e *ecs.Entity) bool {
	if e == nil || !e.HasComponents(components.Worker, rlcomponents.Inventory) {
		return false
	}
	return len(e.GetComponent(components.Worker).(*components.WorkerComponent).AvailableTasks) == 0
}

// VacuumReady reports whether e may work in vacuum as it is: it resists
// vacuum, by a worn suit, its gear (the enviro pieces) or its body.
func VacuumReady(e *ecs.Entity) bool { return ResistsVacuum(e) }

// needsSuit reports whether e must suit up before working t: on a tile
// open to space, unless e resists vacuum; on a tile aboard without air,
// unless e is safe without it (does not breathe, or resists vacuum: the
// grey saucer's crew building its hull out into space need none).
func needsSuit(level *world.Level, e *ecs.Entity, t *task.Task) bool {
	if t == nil {
		return false
	}
	if InVacuum(level, t.X, t.Y, t.Z) {
		return !VacuumReady(e)
	}
	return level.Airless(t.X, t.Y, t.Z) && !AirProtected(e)
}

// IsSuitRack reports whether a container is a suit rack: it accepts suits
// and nothing else.
func IsSuitRack(sc *components.StorageComponent) bool {
	return sc != nil && len(sc.AllowedTags) > 0 && slices.Contains(sc.AllowedTags, SuitTag)
}

// eachStorage calls fn for every container of settlement on level.
func eachStorage(level *world.Level, settlement string, fn func(e *ecs.Entity, sc *components.StorageComponent)) {
	if level == nil {
		return
	}
	for _, src := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range src {
			if e == nil || !e.HasComponent(components.Storage) || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			if sc := e.GetComponent(components.Storage).(*components.StorageComponent); sc.OwnedBy == settlement {
				fn(e, sc)
			}
		}
	}
}

// SuitRacks counts the suit racks of settlement on level.
func SuitRacks(level *world.Level, settlement string) int {
	n := 0
	eachStorage(level, settlement, func(_ *ecs.Entity, sc *components.StorageComponent) {
		if IsSuitRack(sc) {
			n++
		}
	})
	return n
}

// SuitsStored counts the suits in settlement's containers on level (on its
// racks, or anywhere else one was put).
func SuitsStored(level *world.Level, settlement string) int {
	n := 0
	eachStorage(level, settlement, func(_ *ecs.Entity, sc *components.StorageComponent) {
		n += sc.OwnCount(SuitBlueprint)
	})
	return n
}

// SuitsWorn counts settlement's people on level wearing a suit.
func SuitsWorn(level *world.Level, settlement string) int {
	n := 0
	for _, e := range settlementWorkers(level, settlement) {
		if components.WornSuit(e) != nil {
			n++
		}
	}
	return n
}

// settlementWorkers is settlement's living workers on level.
func settlementWorkers(level *world.Level, settlement string) []*ecs.Entity {
	if level == nil {
		return nil
	}
	var out []*ecs.Entity
	for _, e := range level.Entities {
		if e == nil || e.HasComponent(rlcomponents.Dead) || !e.HasComponents(components.Worker, components.Settlement) {
			continue
		}
		if e.GetComponent(components.Settlement).(*components.SettlementComponent).Name == settlement {
			out = append(out, e)
		}
	}
	return out
}

// suitsClaimed counts settlement's workers on level other than except who
// hold vacuum work and are on their way to a rack for it (not suited yet).
func suitsClaimed(level *world.Level, settlement string, except *ecs.Entity) int {
	n := 0
	for _, e := range settlementWorkers(level, settlement) {
		if e == except {
			continue
		}
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed && needsSuit(level, e, wc.CurrentTask) {
			n++
		}
	}
	return n
}

// SuitsFree is how many stored suits no one is on their way to take.
func SuitsFree(level *world.Level, settlement string) int {
	return SuitsStored(level, settlement) - suitsClaimed(level, settlement, nil)
}

// canTakeVacuum reports whether e may take t by the suit rule: t is not in
// vacuum, or e resists vacuum, or e can wear a suit and one is free for it.
func canTakeVacuum(level *world.Level, e *ecs.Entity, t *task.Task, settlement string) bool {
	if !needsSuit(level, e, t) {
		return true
	}
	if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.NoSuitTurns > 0 {
		return false
	}
	return CanWearSuit(e) && SuitsStored(level, settlement)-suitsClaimed(level, settlement, e) > 0
}

// noSuitTurns is how many turns one who found no way to a suit leaves
// vacuum work to others before trying again.
const noSuitTurns = 60

// closestSuitStore is the nearest container of settlement holding a suit.
func closestSuitStore(level *world.Level, settlement string, x, y, z int) *ecs.Entity {
	var best *ecs.Entity
	bestD := 0
	eachStorage(level, settlement, func(e *ecs.Entity, sc *components.StorageComponent) {
		if sc.OwnCount(SuitBlueprint) == 0 {
			return
		}
		if d := storageDist(e, sc, x, y, z); best == nil || d < bestD {
			best, bestD = e, d
		}
	})
	return best
}

// closestSuitReturn is where a suit goes back: the nearest suit rack with
// room, else the nearest container that takes it with room.
func closestSuitReturn(level *world.Level, settlement string, suit *ecs.Entity, x, y, z int) *ecs.Entity {
	var best, bestRack *ecs.Entity
	bestD, bestRackD := 0, 0
	eachStorage(level, settlement, func(e *ecs.Entity, sc *components.StorageComponent) {
		if !sc.Accepts(suit) || !sc.HasRoom() {
			return
		}
		d := storageDist(e, sc, x, y, z)
		if IsSuitRack(sc) {
			if bestRack == nil || d < bestRackD {
				bestRack, bestRackD = e, d
			}
		} else if best == nil || d < bestD {
			best, bestD = e, d
		}
	})
	if bestRack != nil {
		return bestRack
	}
	return best
}

// PutOnSuit has e wear the suit item (taken out of wherever it was). It
// reports false, wearing nothing new, when e already wears one or item is
// no suit.
func PutOnSuit(e, item *ecs.Entity) bool {
	is := components.SuitOf(item)
	if e == nil || is == nil || components.WornSuit(e) != nil {
		return false
	}
	worn := *is
	worn.Blueprint = item.Blueprint
	worn.Skills = nil
	if item.HasComponent(components.Skills) {
		worn.Skills = append([]string(nil), item.GetComponent(components.Skills).(*components.SkillsComponent).Skills...)
	}
	e.RemoveComponent(components.Suit)
	e.AddComponent(&worn)
	return true
}

// TakeOffSuit takes e's worn suit off and returns it as an item (not placed
// anywhere), or nil when e wears none.
func TakeOffSuit(e *ecs.Entity) *ecs.Entity {
	ws := components.WornSuit(e)
	if ws == nil {
		return nil
	}
	e.RemoveComponent(components.Suit)
	item, err := factory.Create(ws.Blueprint, 0, 0, 0)
	if err != nil {
		return nil
	}
	return item
}

// SuitFromStores has e put on a space suit from settlement's containers on
// level (the racks, or wherever one was put), at once. false with none that
// nobody is on their way to, or for one who cannot wear it.
func SuitFromStores(level *world.Level, settlement string, e *ecs.Entity) bool {
	if !CanWearSuit(e) || components.WornSuit(e) != nil || SuitsFree(level, settlement) <= 0 {
		return false
	}
	x, y, z, _ := posOf(e)
	store := closestSuitStore(level, settlement, x, y, z)
	if store == nil {
		return false
	}
	sc := store.GetComponent(components.Storage).(*components.StorageComponent)
	item := sc.TakeOne(SuitBlueprint)
	if item == nil || !PutOnSuit(e, item) {
		if item != nil {
			sc.AddItem(item)
		}
		return false
	}
	return true
}

// handleSuitUp walks a worker holding vacuum work to the nearest suit and
// puts it on; the task carries on from the next turn. With no suit left
// (another took the last), or none reachable, the task goes back to the
// queue for someone who can.
func handleSuitUp(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	settlement := entity.GetComponent(components.Settlement).(*components.SettlementComponent).Name
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	var store *ecs.Entity
	if CanWearSuit(entity) {
		store = closestSuitStore(level, settlement, pc.GetX(), pc.GetY(), pc.GetZ())
	}
	if store == nil {
		wc.CurrentTask.ReQueue()
		wc.CurrentTask = nil
		aiMemory.State = "idle"
		return
	}
	spc := store.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), spc.GetX(), spc.GetY(), spc.GetZ(), 1, 1, 0) {
		wc.ApproachFailTicks = 0
		sc := store.GetComponent(components.Storage).(*components.StorageComponent)
		if item := sc.TakeOne(SuitBlueprint); item != nil && !PutOnSuit(entity, item) {
			sc.AddItem(item) // not a suit after all: put it back
		}
		return
	}
	moved, found := MoveTowardsTarget(level, entity, spc.GetX(), spc.GetY(), spc.GetZ())
	if moved {
		wc.ApproachFailTicks = 0
		return
	}
	if !found {
		// No way to a suit from here says nothing of the work: it goes back
		// for someone who can, and is not put off for everyone, as it was
		// each time one cut off from the suits took it in turn.
		wc.ApproachFailTicks = 0
		wc.NoSuitTurns = noSuitTurns
		releaseTaskAfterFailedMove(wc, true)
		aiMemory.State = "idle"
		return
	}
	wc.ApproachFailTicks++
	if wc.ApproachFailTicks >= maxApproachFailTicks {
		wc.ApproachFailTicks = 0
		releaseTaskAfterFailedMove(wc, true)
		aiMemory.State = "idle"
	}
}

// vacuumWorkOpen reports whether settlement's queue holds vacuum work no
// one has taken yet.
func vacuumWorkOpen(level *world.Level, tasks *task.TaskScheduler) bool {
	for _, t := range tasks.GetTasks() {
		if !t.Completed && !t.InProgress && TaskInVacuum(level, t) {
			return true
		}
	}
	return false
}

// returnSuit sends an idle worker wearing a suit to hand it back once no
// vacuum work is open: to the nearest rack with room (else any container
// that takes it), taking it off there. With nowhere to put it, or no way
// there, it comes off into their bag, a material the ordinary return then
// stores. It reports whether the worker is busy with it this turn.
func returnSuit(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, tasks *task.TaskScheduler, settlement string) bool {
	if components.WornSuit(entity) == nil || vacuumWorkOpen(level, tasks) {
		return false
	}
	// Aboard another's ship with no rack it stays on, air or none: they can go
	// back out by the airlock, and live if the ship loses its air.
	if level.Air != nil && level.Air.Boarded && SuitRacks(level, settlement) == 0 {
		return false
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	probe, err := factory.Create(components.WornSuit(entity).Blueprint, 0, 0, 0)
	if err != nil {
		entity.RemoveComponent(components.Suit)
		return false
	}
	dest := closestSuitReturn(level, settlement, probe, pc.GetX(), pc.GetY(), pc.GetZ())
	// Never off where there is no air (a boarded ship, which may have no
	// rack): they keep it on.
	if level.Airless(pc.GetX(), pc.GetY(), pc.GetZ()) && dest == nil {
		return false
	}
	toBag := func() bool {
		if level.Airless(pc.GetX(), pc.GetY(), pc.GetZ()) {
			return false
		}
		if item := TakeOffSuit(entity); item != nil {
			entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).AddItem(item)
		}
		return false
	}
	if dest == nil {
		return toBag()
	}
	spc := dest.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), spc.GetX(), spc.GetY(), spc.GetZ(), 1, 1, 0) {
		wc.ApproachFailTicks = 0
		if level.Airless(pc.GetX(), pc.GetY(), pc.GetZ()) {
			return false
		}
		if item := TakeOffSuit(entity); item != nil {
			if !dest.GetComponent(components.Storage).(*components.StorageComponent).AddItem(item) {
				entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).AddItem(item)
			}
		}
		return true
	}
	moved, found := MoveTowardsTarget(level, entity, spc.GetX(), spc.GetY(), spc.GetZ())
	if moved {
		wc.ApproachFailTicks = 0
		return true
	}
	wc.ApproachFailTicks++
	if !found || wc.ApproachFailTicks >= maxApproachFailTicks {
		wc.ApproachFailTicks = 0
		return toBag()
	}
	return true
}

// BreachTile is the tile a hull breach leaves: open to space, patchable.
const BreachTile = "hull_breach"

// IsBreach reports whether (x, y, z) is a hull breach.
func IsBreach(level *world.Level, x, y, z int) bool {
	if level == nil {
		return false
	}
	t := level.GetTilePtr(x, y, z)
	return t != nil && !t.Middle.IsEmpty() && world.TileDefinitions[t.Middle.Type].Name == BreachTile
}

// OutsideHull is the game's say whether floor at (x, y, z) lies outside a
// ship's hull (a gantry by its airlock), so a breach beside it was wall
// (nil: never).
var OutsideHull func(level *world.Level, x, y, z int) bool

// patchWall is what a patch at the hull's edge becomes.
const patchWall = "hull_wall"

// PatchBreach closes a hull breach (hull_breach_plan.md, stage 1): the tile
// is hull again, floor where it was floor and a wall where the breach was
// the hull's edge (beside it, open space or nothing to stand on that is not
// itself a breach). Nothing when the tile is no breach.
func PatchBreach(level *world.Level, x, y, z int) {
	if !IsBreach(level, x, y, z) {
		return
	}
	level.ClearMiddle(x, y, z)
	edge := false
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		t := level.GetTilePtr(nx, ny, z)
		if t == nil {
			edge = true
			break
		}
		if IsBreach(level, nx, ny, z) {
			continue
		}
		if t.Floor.IsEmpty() && t.Middle.IsEmpty() || world.IsSpaceTile(t) ||
			OutsideHull != nil && OutsideHull(level, nx, ny, z) {
			edge = true
			break
		}
	}
	if edge {
		level.PaintTile(x, y, z, patchWall, 0)
	}
	level.InvalidateSunColumn(x, y)
}

// WouldTake reports whether e would take t by its work alone (its chassis,
// the player's filter, a person's job), leaving out the cost and the suit:
// whether anyone here is someone whose work t is.
func WouldTake(level *world.Level, e *ecs.Entity, t *task.Task) bool {
	wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !wc.IsTaskAvailable(t.Action) || wc.AllowedTasks != nil && !slices.Contains(wc.AllowedTasks, t.Action) {
		return false
	}
	if f := lifeTaskFilter(level, e); f != nil {
		return f(t)
	}
	return !task_requests.IsFarmAction(t.Action) || components.IsPerson(e) // a crew with no lives farms (farming stage 4)
}
