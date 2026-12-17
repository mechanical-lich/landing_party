package workerai

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/progression"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/takeapart"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlentity"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Taking a fixture apart (docs/brainstorm/dismantling_plan.md, stage 1;
// docs/developer/take_apart.md). The order is a TakeApartAction on the
// fixture's own tile; a Labourer walks beside it and works it (half its
// build time, takeapart.Work). Nobody takes it while the fixture is in use
// (InUseWhy): the order waits, and the tile's hover says why. When the work
// is done TakeApart empties a store onto its tile, clears what still points
// at the fixture, removes it and lays what comes back (takeapart.Roll) on
// the tile for the haulers.

// TakenApart counts the fixtures taken apart, so the game can notice one
// went and drop what its panels still hold (it is read once a frame).
var TakenApart int

// OnTakenApart, when set, is told of each fixture taken apart, after it is
// off the level (the game forgets the level's pens).
var OnTakenApart func(level *world.Level, fixture *ecs.Entity)

// FixtureAt is the fixture of blueprint bp whose own tile is (x, y, z), nil
// for none.
func FixtureAt(level *world.Level, bp string, x, y, z int) *ecs.Entity {
	if level == nil {
		return nil
	}
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || e.Blueprint != bp || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			if ex, ey, ez, ok := xyzOf(e); ok && ex == x && ey == y && ez == z {
				return e
			}
		}
	}
	return nil
}

// Footprint is the tiles e stands on: its own, or for a sized fixture the
// box centred on it (as the level indexes it).
func Footprint(e *ecs.Entity) [][3]int {
	x, y, z, ok := xyzOf(e)
	if !ok {
		return nil
	}
	w, h := 1, 1
	if e.HasComponent(rlcomponents.Size) {
		sc := e.GetComponent(rlcomponents.Size).(*rlcomponents.SizeComponent)
		w, h = max(1, sc.Width), max(1, sc.Height)
	}
	out := make([][3]int, 0, w*h)
	for dx := 0; dx < w; dx++ {
		for dy := 0; dy < h; dy++ {
			out = append(out, [3]int{x - w/2 + dx, y - h/2 + dy, z})
		}
	}
	return out
}

func onFootprint(fp [][3]int, x, y, z int) bool {
	for _, t := range fp {
		if t[0] == x && t[1] == y && t[2] == z {
			return true
		}
	}
	return false
}

// InUseWhy is why fixture is in use (DRAFT), "" when it is free: someone
// asleep in its pod, someone on it (a bed's sleeper, a patient), someone
// working at it, resting in it, carried to it or hauling to or from it.
// by (the one who would take it apart) is left out.
func InUseWhy(level *world.Level, fixture, by *ecs.Entity) string {
	if sp := components.StasisPodOf(fixture); sp != nil && (sp.Sleeper != nil || len(sp.Body) > 0) {
		return "someone is asleep in it" // DRAFT
	}
	fp := Footprint(fixture)
	for _, e := range level.Entities {
		if e == nil || e == fixture || e == by || e.HasComponent(rlcomponents.Dead) {
			continue
		}
		if x, y, z, ok := xyzOf(e); ok && onFootprint(fp, x, y, z) &&
			e.HasComponent(rlcomponents.Health) && e.HasComponent(rlcomponents.Initiative) {
			return "someone is on it" // DRAFT
		}
		if !e.HasComponent(components.Worker) {
			continue
		}
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.DropOffDestEntity == fixture {
			return "someone is hauling to it" // DRAFT
		}
		if why := taskUses(wc.CurrentTask, fixture, fp); why != "" {
			return why
		}
	}
	return ""
}

// taskUses is why t, held by someone, uses fixture (on fp), "" when not.
func taskUses(t *task.Task, fixture *ecs.Entity, fp [][3]int) string {
	if t == nil || t.Completed || t.Action == task_requests.TakeApartAction {
		return ""
	}
	switch d := t.Data.(type) {
	case task_requests.RetrieveRequest:
		if d.Dest == fixture {
			return "someone is hauling to it" // DRAFT
		}
		return ""
	case task_requests.RelocateRequest:
		if d.Source == fixture || d.DestEntity == fixture {
			return "someone is hauling to or from it" // DRAFT
		}
		return ""
	case task_requests.CraftRequest:
		if onFootprint(fp, d.WorkbenchX, d.WorkbenchY, d.WorkbenchZ) {
			return "someone is working at it" // DRAFT
		}
	case *task_requests.CarryRequest:
		if d.Picked && onFootprint(fp, d.DestX, d.DestY, d.DestZ) {
			return "someone is being carried to it" // DRAFT
		}
		return ""
	case *task_requests.SleepRequest:
		if onFootprint(fp, d.X, d.Y, d.Z) {
			return "someone is resting in it" // DRAFT
		}
	case task_requests.StasisRequest:
		if onFootprint(fp, d.X, d.Y, d.Z) {
			return "someone is getting into it" // DRAFT
		}
	}
	if t.Action == task_requests.MoveAction || t.Action == task_requests.MoveHereAction {
		return ""
	}
	if onFootprint(fp, t.X, t.Y, t.Z) {
		return "someone is working at it" // DRAFT
	}
	return ""
}

// TakeApartWaiting is why take-apart order t on level waits (DRAFT): its
// fixture is in use. "" for any other task, or a free fixture.
func TakeApartWaiting(level *world.Level, t *task.Task) string {
	if t == nil || t.Action != task_requests.TakeApartAction || level == nil {
		return ""
	}
	req, ok := t.Data.(task_requests.TakeApartRequest)
	if !ok {
		return ""
	}
	f := FixtureAt(level, req.Blueprint, t.X, t.Y, t.Z)
	if f == nil {
		return ""
	}
	return InUseWhy(level, f, nil)
}

// takeApartWaits reports a take-apart nobody should take now (its fixture
// in use). Every other task passes at the first test.
func takeApartWaits(level *world.Level, t *task.Task) bool {
	return t.Action == task_requests.TakeApartAction && TakeApartWaiting(level, t) != ""
}

// OwnShare is the share of an own fixture's cost that comes back to
// settlement owner: the base share, raised by the techs it knows
// (careful_dismantling, full_recovery; data/take_apart.json).
func OwnShare(owner string) float64 {
	return takeapart.Get().ShareFor(func(tech string) bool { return SettlementKnowsTech(owner, tech) })
}

// TakeApartCost is what a fixture of bp is taken apart from, and the build
// time its work is half of: its build cost, else its costless entry
// (data/take_apart.json). ok false: nothing to take it apart into.
func TakeApartCost(bp string) (map[string]int, int, bool) {
	var b construction.Buildable
	if _, ok := construction.FindBuildable(bp); ok { // none for much that is found: no mistake, so not logged
		b = getBuildable(bp)
	}
	return takeapart.Get().CostOf(bp, b.Cost, b.BuildTime)
}

// TakeApartGives is what taking fixture apart gives at share: its cost
// rolled unit by unit (takeapart.Roll), keyed by its blueprint and tile, so
// the same fixture gives the same after a save and a load, and a script
// plays the same every run. least: a roll of nothing gives the data's
// least (a derelict fixture's metal ore).
func TakeApartGives(fixture *ecs.Entity, share float64, least bool) map[string]int {
	cost, _, _ := TakeApartCost(fixture.Blueprint)
	x, y, z, _ := xyzOf(fixture)
	return takeapart.Get().Gives(fmt.Sprintf("%s@%d,%d,%d", fixture.Blueprint, x, y, z), cost, share, least)
}

// TakeApart takes one of owner's own fixtures apart at share (TakeApartAt).
func TakeApart(level *world.Level, fixture *ecs.Entity, owner string, share float64) map[string]int {
	return TakeApartAt(level, fixture, owner, share, false)
}

// TakeApartAt takes fixture apart for settlement owner at share (its
// condition already in it; least: a roll of nothing gives the least): what a store holds
// is set down on its tile first, the orders and hauls that still point at
// it are ended (what was delivered to them set down too), it goes from the
// level, and what comes back lands on its tile. It returns what came back.
func TakeApartAt(level *world.Level, fixture *ecs.Entity, owner string, share float64, least bool) map[string]int {
	x, y, z, ok := xyzOf(fixture)
	if !ok {
		return nil
	}
	gives := TakeApartGives(fixture, share, least)
	spillStore(level, fixture, x, y, z)
	endOrdersAt(level, fixture, owner)
	level.RemoveEntity(fixture)
	dropDelivered(level, gives, x, y, z)
	TakenApart++
	if OnTakenApart != nil {
		OnTakenApart(level, fixture)
	}
	return gives
}

// spillStore sets what a store holds down on its tile as loose things, its
// own items only (a storage pocket's other doors keep theirs). A tile holds
// any number of loose stacks, so nothing is lost.
func spillStore(level *world.Level, fixture *ecs.Entity, x, y, z int) {
	if !fixture.HasComponent(components.Storage) {
		return
	}
	sc := fixture.GetComponent(components.Storage).(*components.StorageComponent)
	items := sc.Items
	sc.Items = nil
	if sc.Pocket != nil {
		doors := sc.Pocket.Doors[:0]
		for _, d := range sc.Pocket.Doors {
			if d != sc {
				doors = append(doors, d)
			}
		}
		sc.Pocket.Doors = doors
		sc.Pocket = nil
	}
	for _, it := range items {
		if it == nil {
			continue
		}
		if it.HasComponent(rlcomponents.Position) {
			it.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent).SetPosition(x, y, z)
		} else {
			it.AddComponent(&rlcomponents.PositionComponent{X: x, Y: y, Z: z})
		}
		level.AddEntity(it)
	}
}

// endOrdersAt ends the owner's queued orders worked at fixture (a craft at
// its bench, research at its lab, a vat's tending, a sleep in its bed, a
// build on its tile) and the hauls to or from it. What was delivered to an
// order is set down on the tile. Workers holding such an order let it go
// (InUseWhy kept the take-apart off it while one was worked).
func endOrdersAt(level *world.Level, fixture *ecs.Entity, owner string) {
	fp := Footprint(fixture)
	end := func(t *task.Task) {
		if d := deliveredOf(t); len(d) > 0 {
			dropDelivered(level, d, t.X, t.Y, t.Z)
		}
		t.Complete()
	}
	if st := settlement.Settlements[owner]; st != nil {
		for _, t := range append([]*task.Task(nil), st.Tasks.GetTasks()...) {
			if t.Completed {
				continue
			}
			if t.Action == task_requests.TakeApartAction {
				// Its own order (the worker's is completed after) and any
				// other of the same fixture end with it.
				if r, ok := t.Data.(task_requests.TakeApartRequest); ok && r.Blueprint == fixture.Blueprint && onFootprint(fp, t.X, t.Y, t.Z) && !t.InProgress {
					t.Complete()
					st.Tasks.RemoveTask(t)
				}
				continue
			}
			if taskUses(t, fixture, fp) != "" {
				end(t)
				st.Tasks.RemoveTask(t)
			}
		}
	}
	for _, e := range level.Entities {
		if e == nil || !e.HasComponent(components.Worker) {
			continue
		}
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.DropOffDestEntity == fixture {
			wc.DropOffDestEntity = nil
		}
		if wc.GatherTarget == fixture {
			wc.GatherTarget = nil
		}
		if taskUses(wc.CurrentTask, fixture, fp) != "" {
			end(wc.CurrentTask)
			wc.CurrentTask = nil
			if e.HasComponent(rlcomponents.AIMemory) {
				e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).State = "idle"
			}
		}
	}
}

// deliveredOf is what was already carried to an order's site.
func deliveredOf(t *task.Task) map[string]int {
	switch d := t.Data.(type) {
	case task_requests.BuildRequest:
		return d.Delivered
	case task_requests.CraftRequest:
		return d.Delivered
	case *task_requests.ResearchRequest:
		return d.Delivered
	case task_requests.FarmRequest:
		return d.Delivered
	case *task_requests.FarmRequest:
		return d.Delivered
	}
	return nil
}

// besideFootprint reports whether (x, y, z) is on or next to a tile of fp.
func besideFootprint(fp [][3]int, x, y, z int) bool {
	for _, t := range fp {
		if t[2] == z && abs(t[0]-x) <= 1 && abs(t[1]-y) <= 1 {
			return true
		}
	}
	return false
}

// handleTakeApartTask works a take-apart: walk beside the fixture, work it,
// take it apart. A fixture gone ends the order; one in use sends it back to
// the queue to wait.
func handleTakeApartTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	req, ok := t.Data.(task_requests.TakeApartRequest)
	if !ok {
		StopTask(t)
		wc.CurrentTask = nil
		aiMemory.State = "idle"
		return
	}
	fixture := FixtureAt(level, req.Blueprint, t.X, t.Y, t.Z)
	if fixture == nil || fixture.HasComponent(components.Repairable) {
		// Gone, or now waiting for a repair (a dead door's Force order):
		// the order ends, and never sits beside the repair's.
		CompleteTaskWithMessage(entity, t, "Nothing left to take apart") // DRAFT
		aiMemory.State = "idle"
		return
	}
	if InUseWhy(level, fixture, entity) != "" {
		t.ReQueue() // it waits until the fixture is free (takeApartWaits)
		wc.CurrentTask = nil
		aiMemory.State = "idle"
		return
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	fp := Footprint(fixture)
	if !besideFootprint(fp, pc.GetX(), pc.GetY(), pc.GetZ()) {
		if moved, pathFound := MoveTowardsTarget(level, entity, t.X, t.Y, t.Z); !moved {
			releaseTaskAfterFailedMove(wc, pathFound)
			aiMemory.State = "idle"
		}
		return
	}
	req.Progress += workStep(wc, entity, "Str")
	t.Data = req
	if req.Progress < req.Required {
		return
	}
	owner := workerSettlement(entity)
	share := OwnShare(owner)
	least := false
	if req.Found {
		d := takeapart.Get()
		share = d.FoundShare(share, req.Decay, req.Station)
		least = d.LeastAt(req.Decay)
	}
	TakeApartAt(level, fixture, owner, share, least)
	progression.AwardXP(entity, "Str", progression.XPPerTask)
	CompleteTaskWithMessage(entity, t, "Took apart "+rlentity.GetName(fixture)) // DRAFT
	aiMemory.State = "idle"
}
