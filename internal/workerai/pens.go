package workerai

import (
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/progression"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Farming stage 3 (docs/brainstorm/farming_plan.md, "Animals";
// docs/developer/farming.md, "Stage 3"): the Farmer's pen work. A catch
// walks to a wild animal, catches it alive and carries it to a pen; a fill
// brings feed from the stores to a trough; a collecting takes what the
// pen's animals gave; a slaughter kills a kept animal for its meat. The
// game says where the pens are (PenDest) and keeps their account.

var (
	// PenDest, set by the game, is the tile inside a pen with room that
	// takes animal, where its carrier lets it go; why says why there is
	// none ("" when there is one).
	PenDest func(level *world.Level, animal *ecs.Entity) (x, y, z int, why string)
	// PenTakes, set by the game, reports whether (x, y, z) is the ground of
	// a pen that takes animal and has room for it: a carrier standing there
	// lets it go.
	PenTakes func(level *world.Level, animal *ecs.Entity, x, y, z int) bool
	// OnPenFood, when set, is told of animal food a slaughter made (item,
	// units), for the food line.
	OnPenFood func(level *world.Level, item string, n int)
)

// KeepAnimal makes a wild creature a kept animal of species sp, owned by
// owner: its wild AI goes (it no longer wanders off, attacks or is
// anyone's enemy), it is no longer solid (people walk through a pen), and
// it is no longer the wild's.
func KeepAnimal(e *ecs.Entity, sp *lives.AnimalSpecies, owner string) *components.KeptComponent {
	if k := components.KeptOf(e); k != nil {
		return k
	}
	for _, c := range []ecs.ComponentType{components.FactionAI, components.ScriptedAI, rlcomponents.HostileAI,
		rlcomponents.WanderAI, rlcomponents.DefensiveAI, rlcomponents.Solid, rlcomponents.Inanimate} {
		if e.HasComponent(c) {
			e.RemoveComponent(c)
		}
	}
	if e.HasComponent(rlcomponents.Description) {
		e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction = ""
	}
	k := &components.KeptComponent{Species: sp.ID, Owner: owner}
	e.AddComponent(k)
	return k
}

// toLiveList moves a wild grazer just kept (no longer Inanimate) from the
// level's static list into its live one, where kept animals are found
// (farming stage 4).
func toLiveList(level *world.Level, e *ecs.Entity) {
	for _, o := range level.StaticEntities {
		if o == e {
			level.RemoveEntity(e)
			level.AddEntity(e)
			return
		}
	}
}

// SpeciesOf is the kept animal species e is (kept or wild), nil when it
// cannot be kept.
func SpeciesOf(e *ecs.Entity) *lives.AnimalSpecies {
	if e == nil {
		return nil
	}
	f := &lives.Get().Farm
	if k := components.KeptOf(e); k != nil {
		return f.AnimalByID(k.Species)
	}
	return f.AnimalByBlueprint(e.Blueprint)
}

// animalName is a creature's name in a message ("critter").
func animalName(e *ecs.Entity) string { return growerName(e) }

// animalGone reports an animal no longer there to work on.
func animalGone(level *world.Level, e *ecs.Entity) bool {
	if e == nil || e.HasComponent(rlcomponents.Dead) || !e.HasComponent(rlcomponents.Position) {
		return true
	}
	x, y, z, ok := xyzOf(e)
	if !ok {
		return true
	}
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, o := range buf {
		if o == e {
			return false
		}
	}
	return true
}

func xyzOf(e *ecs.Entity) (int, int, int, bool) {
	if e == nil || !e.HasComponent(rlcomponents.Position) {
		return 0, 0, 0, false
	}
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return pc.GetX(), pc.GetY(), pc.GetZ(), true
}

// workerSettlement is the name of the settlement entity works for.
func workerSettlement(entity *ecs.Entity) string {
	if entity.HasComponent(components.Settlement) {
		return entity.GetComponent(components.Settlement).(*components.SettlementComponent).Name
	}
	return ""
}

// handleCatchTask works a catch: to the animal (following it as it
// wanders), the work of catching it, then carrying it to the pen PenDest
// names and letting it go there. An animal already caught (a carry broken
// off, a save loaded) is picked up again with no more work.
func handleCatchTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	req, _ := t.Data.(*task_requests.AnimalRequest)
	done := func(msg string) {
		if req != nil && req.Animal != nil {
			if k := components.KeptOf(req.Animal); k != nil {
				k.Led = false
			}
		}
		CompleteTaskWithMessage(entity, t, msg)
		aiMemory.State = "idle"
	}
	if req == nil || animalGone(level, req.Animal) {
		done("The animal is gone") // DRAFT
		return
	}
	animal := req.Animal
	sp := SpeciesOf(animal)
	if sp == nil {
		done("It cannot be kept") // DRAFT
		return
	}
	k := components.KeptOf(animal)
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	ax, ay, az, _ := xyzOf(animal)
	carrying := k != nil && k.Led && ax == pc.GetX() && ay == pc.GetY() && az == pc.GetZ()
	if !carrying {
		// Phase one: reach it and catch it (or pick it up again).
		why := "no pen"
		if PenDest != nil {
			_, _, _, why = PenDest(level, animal)
		}
		if why != "" {
			done("Cannot catch it: " + why) // DRAFT
			return
		}
		t.X, t.Y, t.Z = ax, ay, az
		if !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), ax, ay, az, 1, 1, 0) {
			if moved, pathFound := MoveTowardsTarget(level, entity, ax, ay, az); !moved {
				releaseTaskAfterFailedMove(wc, pathFound)
				aiMemory.State = "idle"
			}
			return
		}
		if k == nil {
			if req.Required <= 0 {
				req.Required = max(1, lives.Get().Farm.Pens.CatchWork)
			}
			req.Progress += farmStep(wc, entity)
			if req.Progress < req.Required {
				return
			}
			progression.AwardXP(entity, "Con", progression.XPPerTask)
			owner := workerSettlement(entity)
			k = KeepAnimal(animal, sp, owner)
			toLiveList(level, animal)
		}
		k.Led = true
		level.PlaceEntity(pc.GetX(), pc.GetY(), pc.GetZ(), animal)
		return
	}
	// Phase two: carry it to the pen.
	if PenDest == nil {
		done("No pen to take it to") // DRAFT
		return
	}
	dx, dy, dz, why := PenDest(level, animal)
	if why != "" {
		done("No pen to take it to: " + why) // DRAFT
		return
	}
	t.X, t.Y, t.Z = pc.GetX(), pc.GetY(), pc.GetZ()
	inPen := pc.GetX() == dx && pc.GetY() == dy && pc.GetZ() == dz ||
		PenTakes != nil && PenTakes(level, animal, pc.GetX(), pc.GetY(), pc.GetZ())
	if !inPen {
		moved, pathFound := MoveTowardsTarget(level, entity, dx, dy, dz)
		level.PlaceEntity(pc.GetX(), pc.GetY(), pc.GetZ(), animal) // it goes where its carrier goes
		t.X, t.Y, t.Z = pc.GetX(), pc.GetY(), pc.GetZ()
		if !moved && !pathFound {
			k.Led = false // no way there: set down where they stand, to be picked up again
			releaseTaskAfterFailedMove(wc, pathFound)
			aiMemory.State = "idle"
		}
		return
	}
	level.PlaceEntity(pc.GetX(), pc.GetY(), pc.GetZ(), animal)
	k.Led = false
	CompleteTaskWithMessage(entity, t, "Penned the "+animalName(animal)) // DRAFT
	aiMemory.State = "idle"
}

// handlePenTask works a fill or a collecting at the trough on the task's
// tile: for a fill the feed is fetched from the stores first (as a sowing's
// seed is), then the work beside the trough, then the trough filled or the
// produce in the Farmer's bag.
func handlePenTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	fr, _ := t.Data.(task_requests.FarmRequest)
	trough := TroughAt(level, t.X, t.Y, t.Z)
	tr := components.TroughOf(trough)
	if tr == nil {
		dropDelivered(level, fr.Delivered, t.X, t.Y, t.Z)
		CompleteTaskWithMessage(entity, t, "No trough there") // DRAFT
		aiMemory.State = "idle"
		return
	}
	if t.Action == task_requests.FeedAction {
		delivered, paid := deliverMaterials(level, entity, wc, aiMemory, fr.Cost, fr.Delivered, t.X, t.Y, t.Z)
		fr.Delivered = delivered
		t.Data = fr
		if !paid || wc.CurrentTask == nil {
			return
		}
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), t.X, t.Y, t.Z, 1, 1, 0) {
		if moved, pathFound := MoveTowardsTarget(level, entity, t.X, t.Y, t.Z); !moved {
			releaseTaskAfterFailedMove(wc, pathFound)
			aiMemory.State = "idle"
		}
		return
	}
	fr.Progress += farmStep(wc, entity)
	t.Data = fr
	if fr.Progress < fr.Required {
		return
	}
	progression.AwardXP(entity, "Con", progression.XPPerTask)
	if t.Action == task_requests.FeedAction {
		n := 0
		for _, q := range fr.Delivered {
			n += q
		}
		tr.Feed += float64(n)
		CompleteTaskWithMessage(entity, t, "Filled the trough") // DRAFT
		aiMemory.State = "idle"
		return
	}
	var got []string
	for item, q := range tr.Produce {
		n := int(q)
		if n <= 0 {
			continue
		}
		giveFarmItem(entity, item, n, t.X, t.Y, t.Z)
		tr.Produce[item] = q - float64(n)
		got = append(got, item)
	}
	msg := "Nothing to collect" // DRAFT
	if len(got) > 0 {
		msg = "Collected " + strings.Join(got, " and ") + " from the pen" // DRAFT
	}
	CompleteTaskWithMessage(entity, t, msg)
	aiMemory.State = "idle"
}

// handleSlaughterTask works a slaughter: to the kept animal, the work, then
// what it gives in the Farmer's bag (a young one half, rounded up), the
// animal gone, and a soft-hearted person who saw it upset.
func handleSlaughterTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	req, _ := t.Data.(*task_requests.AnimalRequest)
	if req == nil || animalGone(level, req.Animal) || components.KeptOf(req.Animal) == nil {
		CompleteTaskWithMessage(entity, t, "The animal is gone") // DRAFT
		aiMemory.State = "idle"
		return
	}
	animal := req.Animal
	k := components.KeptOf(animal)
	sp := SpeciesOf(animal)
	ax, ay, az, _ := xyzOf(animal)
	t.X, t.Y, t.Z = ax, ay, az
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), ax, ay, az, 1, 1, 0) {
		if moved, pathFound := MoveTowardsTarget(level, entity, ax, ay, az); !moved {
			releaseTaskAfterFailedMove(wc, pathFound)
			aiMemory.State = "idle"
		}
		return
	}
	if req.Required <= 0 {
		req.Required = max(1, lives.Get().Farm.Pens.SlaughterWork)
	}
	req.Progress += farmStep(wc, entity)
	if req.Progress < req.Required {
		return
	}
	progression.AwardXP(entity, "Con", progression.XPPerTask)
	name := animalName(animal)
	if sp != nil {
		for item, n := range sp.Slaughter {
			if k.Young {
				n = (n + 1) / 2
			}
			if n <= 0 {
				continue
			}
			giveFarmItem(entity, item, n, ax, ay, az)
			if OnPenFood != nil {
				OnPenFood(level, item, n)
			}
		}
	}
	level.RemoveEntity(animal)
	SawSlaughter(level, ax, ay, az)
	CompleteTaskWithMessage(entity, t, "Slaughtered the "+name) // DRAFT
	aiMemory.State = "idle"
}

// SawSlaughter gives the slaughter mood to every soft-hearted person (by
// the pens' soft_hearted traits) within the witness range of (x, y, z).
func SawSlaughter(level *world.Level, x, y, z int) {
	p := lives.Get().Farm.Pens
	if p.SlaughterMood == "" || len(p.SoftHearted) == 0 || lives.Now == nil {
		return
	}
	now := lives.Now()
	r := p.WitnessRange
	for _, e := range level.Entities {
		l := components.LifeOf(e)
		if l == nil || e.HasComponent(rlcomponents.Dead) {
			continue
		}
		ex, ey, ez, ok := xyzOf(e)
		if !ok || ez != z || ex < x-r || ex > x+r || ey < y-r || ey > y+r {
			continue
		}
		for _, tr := range p.SoftHearted {
			if lives.HasTrait(l, tr) {
				lives.AddMood(l, p.SlaughterMood, now)
				break
			}
		}
	}
}

// TroughAt is the trough on (x, y, z), nil for none.
func TroughAt(level *world.Level, x, y, z int) *ecs.Entity {
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if components.TroughOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			return e
		}
	}
	return nil
}

// Troughs is the level's troughs.
func Troughs(level *world.Level) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if components.TroughOf(e) != nil && !e.HasComponent(rlcomponents.Dead) && e.HasComponent(rlcomponents.Position) {
				out = append(out, e)
			}
		}
	}
	return out
}
