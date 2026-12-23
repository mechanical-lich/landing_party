package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlentity"
	"github.com/mechanical-lich/mlge/ecs"
)

// Prisoners (getting_a_ship_plan.md, stage 2; docs/developer/prisoners.md):
// a prisoner's turn (their wounds, hunger and the holder's food), the
// player's people sparing the downed, and taking a prisoner to a cell of
// the brig as work. Who is a prisoner, what a cell is and where the rule
// about the downed applies are the game's, through the hooks below.

// Spared, when set, reports that attacker leaves target be: a prisoner, or
// an enemy down aboard a ship the player has boarded or claimed, that no
// explicit Attack order names (decision 28). An attack on them ends.
var Spared func(level *world.Level, attacker, target *ecs.Entity) bool

// PrisonLevel, when set, reports a level that may hold prisoners needing a
// cell (a quick gate before any search).
var PrisonLevel func(level *world.Level) bool

// CellFor, when set, is a free cell on level for prisoner, who is not in
// one: the tile of its cot, and an open tile beside it. ok false for none
// (or not a level of a brig).
var CellFor func(level *world.Level, prisoner *ecs.Entity) (x, y, z, ax, ay int, ok bool)

// InCell, when set, reports a prisoner held in a cell of a real brig.
var InCell func(level *world.Level, prisoner *ecs.Entity) bool

// escortGiveUp is how many turns an escort may take before it is given up.
const escortGiveUp = 600

// TickPrisoner is a prisoner's turn: their wounds heal or worsen (no camp
// care: a Medic treats them, as anyone hurt), they grow hungry and eat what
// they carry, else a ration from their holder's stores, brought to them;
// with none, they starve as anyone does.
func TickPrisoner(level *world.Level, e *ecs.Entity) {
	if e.HasComponent(rlcomponents.Dead) {
		return
	}
	p := components.PrisonerOf(e)
	if p == nil {
		return
	}
	if TickWounds(level, e) {
		return // died of a wound
	}
	if CaughtWithoutAir(level, e) && !IsDown(e) {
		// Held, but not without air (ship stations stage 2b, decision 26):
		// they walk out to air and are held where they stand.
		x, y, z, _ := posOf(e)
		if tx, ty, tz, ok := nearestAir(level, e, x, y, z); ok {
			MoveTowardsTarget(level, e, tx, ty, tz)
		}
	}
	nc, ok := e.GetComponent(components.Needs).(*components.NeedsComponent)
	if !ok {
		return
	}
	if nc.TickHunger() && nc.Hunger < nc.MaxHunger {
		nc.Hunger++
	}
	if nc.IsHungry() {
		eatFromBag(e, nc)
	}
	if nc.IsHungry() {
		feedFromStores(level, e, nc, p.Held)
	}
	if nc.IsStarving() && e.HasComponent(rlcomponents.Health) {
		e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health--
		rlentity.HandleDeath(e)
	}
}

// feedFromStores gives a hungry prisoner a food item from a container of
// held on the level (the nearest), while the stores hold more food than
// held has people on the level: the crew eat first when food is short (the
// owner, 2026-12-19).
func feedFromStores(level *world.Level, e *ecs.Entity, nc *components.NeedsComponent, held string) {
	x, y, z, ok := posOf(e)
	if !ok || held == "" {
		return
	}
	food, people := 0, 0
	for _, o := range level.Entities {
		if components.IsColonyWorker(o, held) {
			people++
		}
		if sc, ok := o.GetComponent(components.Storage).(*components.StorageComponent); ok && sc.OwnedBy == held {
			for _, it := range sc.Items {
				if it != nil && it.HasComponent(rlcomponents.Food) {
					food++
				}
			}
		}
	}
	if food <= people {
		return // short: the crew's
	}
	store := FindClosestStorageWithComponent(level, held, rlcomponents.Food, x, y, z)
	if store == nil {
		return
	}
	sc := store.GetComponent(components.Storage).(*components.StorageComponent)
	if it := sc.TakeOneWithComponent(rlcomponents.Food); it != nil {
		nc.Eat(it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount)
		emotes.Set(e, emotes.Heart, 4, 1)
	}
}

// spared reports an attack that ends because the target is spared.
func spared(level *world.Level, attacker, target *ecs.Entity) bool {
	return Spared != nil && Spared(level, attacker, target)
}

// escorting is who on the level is taking target to a cell, or nil.
func escorting(level *world.Level, target *ecs.Entity) *ecs.Entity {
	for _, e := range level.Entities {
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || wc.CurrentTask == nil || wc.CurrentTask.Completed {
			continue
		}
		if r, ok := wc.CurrentTask.Data.(*task_requests.EscortRequest); ok && r.Target == target {
			return e
		}
	}
	return nil
}

// EscortClaims is the cells someone is taking a prisoner to on the level.
func EscortClaims(level *world.Level) map[[3]int]bool {
	out := map[[3]int]bool{}
	for _, e := range level.Entities {
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || wc.CurrentTask == nil || wc.CurrentTask.Completed {
			continue
		}
		if r, ok := wc.CurrentTask.Data.(*task_requests.EscortRequest); ok {
			out[[3]int{r.DestX, r.DestY, r.DestZ}] = true
		}
	}
	return out
}

// escortPrisoner gives e, idle and of settlement sname, the walk of the
// nearest prisoner sname holds on the level who is not in a cell, and has
// a free cell there they can be brought to, to that cell. true when it did.
func escortPrisoner(level *world.Level, e *ecs.Entity, sname string) bool {
	if PrisonLevel == nil || CellFor == nil || !PrisonLevel(level) || IsDown(e) {
		return false
	}
	x, y, z, ok := posOf(e)
	if !ok {
		return false
	}
	var best *ecs.Entity
	bestD := -1
	for _, o := range level.Entities {
		p := components.PrisonerOf(o)
		if p == nil || p.Held != sname || o.HasComponent(rlcomponents.Dead) {
			continue
		}
		if InCell != nil && InCell(level, o) {
			continue
		}
		if level.Tick < p.NoEscortUntil {
			continue // a failed walk to a cell: not again yet
		}
		if escorting(level, o) != nil {
			continue
		}
		ox, oy, oz, _ := posOf(o)
		if d := dist(x, y, z, ox, oy, oz); bestD < 0 || d < bestD {
			if _, _, _, _, _, ok := CellFor(level, o); !ok {
				continue // no free cell they can be brought to
			}
			best, bestD = o, d
		}
	}
	if best == nil {
		return false
	}
	cx, cy, cz, ax, ay, found := CellFor(level, best)
	if !found {
		return false
	}
	bx, by, bz, _ := posOf(best)
	assign(e, task_requests.EscortAction, bx, by, bz, &task_requests.EscortRequest{Target: best, DestX: cx, DestY: cy, DestZ: cz, AX: ax, AY: ay})
	return true
}

// handleEscortTask: walk to the prisoner, take them, bring them (walked, or
// dragged if down) beside the cell's cot and lay them on it. Given up when
// they are no longer a prisoner, die, or cannot be reached.
func handleEscortTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	r, ok := t.Data.(*task_requests.EscortRequest)
	done := func(msg string) {
		CompleteTaskWithMessage(entity, t, msg)
		aiMemory.State = "idle"
		wc.ApproachFailTicks = 0
	}
	if !ok || r.Target == nil || r.Target.HasComponent(rlcomponents.Dead) || components.PrisonerOf(r.Target) == nil {
		done("No one to take to the brig") // DRAFT
		return
	}
	giveUp := func(msg string) {
		components.PrisonerOf(r.Target).NoEscortUntil = level.Tick + carryRetry
		done(msg)
	}
	if r.Turns++; r.Turns > escortGiveUp {
		giveUp("Could not take them to the brig") // DRAFT
		return
	}
	cx, cy, cz, _ := posOf(entity)
	tx, ty, tz, _ := posOf(r.Target)
	if !r.Picked {
		if !rlai.WithinRange(cx, cy, cz, tx, ty, tz, 1, 1, 0) {
			if walkTo(level, entity, wc, tx, ty, tz) {
				giveUp("Could not reach the prisoner") // DRAFT
			}
			return
		}
		r.Picked = true
		wc.ApproachFailTicks = 0
		emotes.Set(entity, emotes.Exclamation, 5, 2)
	}
	if w := components.WoundsOf(r.Target); w != nil {
		w.CarriedAt = level.Tick
	}
	if rlai.WithinRange(cx, cy, cz, r.DestX, r.DestY, r.DestZ, 1, 1, 0) {
		level.PlaceEntity(r.DestX, r.DestY, r.DestZ, r.Target)
		done("Took them to the brig") // DRAFT
		return
	}
	if !rlai.WithinRange(cx, cy, cz, tx, ty, tz, 1, 1, 0) {
		if walkTo(level, entity, wc, tx, ty, tz) {
			giveUp("Lost hold of the prisoner") // DRAFT
		}
		return
	}
	if walkTo(level, entity, wc, r.AX, r.AY, r.DestZ) {
		giveUp("Could not take them to the brig") // DRAFT
		return
	}
	if nx, ny, nz, _ := posOf(entity); nx != cx || ny != cy || nz != cz {
		drag(level, entity, r.Target, cx, cy, cz)
	}
}
