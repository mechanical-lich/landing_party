package game

import (
	"fmt"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Multiple ships, stage 4 (docs/brainstorm/multiple_ships_plan.md, "As
// built (stage 4)"; docs/developer/the_ship.md): people, sleepers and cargo
// move between two of the player's ships at the same place, by the beam
// (section 3). Nothing moves between ships that are apart: one under way
// is at no place, so it is with no other ship.

// together reports whether a and b, two ships of the player's, are at the
// same place: both at a place (not under way), the same one.
func together(a, b *playerShip) bool {
	return a != nil && b != nil && a != b && !a.rec.InTransit() && !b.rec.InTransit() &&
		a.rec.LocationID != "" && a.rec.LocationID == b.rec.LocationID
}

// shipsWith is the player's other ships at sh's place, in the list's order.
func (wm *WorldManager) shipsWith(sh *playerShip) []*playerShip {
	var out []*playerShip
	for _, o := range wm.ships {
		if together(sh, o) {
			out = append(out, o)
		}
	}
	return out
}

// transferReason is why nothing can move from ship from to ship to ("" when
// it can).
func transferReason(from, to *playerShip) string {
	switch {
	case from == nil || to == nil:
		return errNoShip.Error()
	case from == to:
		return "that is the same ship" // DRAFT
	case from.rec.InTransit() || to.rec.InTransit():
		return "a ship under way is with no other" // DRAFT
	case !together(from, to):
		return "the ships are not at the same place" // DRAFT
	}
	return ""
}

// transferable is who can be moved off sh now: its people awake (the
// colony's workers and the young), by name.
func (sh *playerShip) transferable() []*ecs.Entity {
	seen := map[*ecs.Entity]bool{}
	var out []*ecs.Entity
	for _, e := range sh.colonists() {
		seen[e] = true
		out = append(out, e)
	}
	for _, e := range sh.people() {
		if !seen[e] {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return colonistName(out[i]) < colonistName(out[j]) })
	return out
}

// TransferPerson moves e, awake aboard one of the player's ships, across
// to ship toID at the same place: off one level onto the other's start
// room, its task dropped, a worker now of the other ship's settlement. A
// worker counts against the other ship's awake limit.
func (wm *WorldManager) TransferPerson(e *ecs.Entity, toID string) error {
	from, to := wm.shipOfEntity(e), wm.shipByID(toID)
	if from == nil || e == nil || components.LifeOf(e) == nil && !components.IsColonyWorker(e, from.name()) {
		return fmt.Errorf("nobody aboard to move") // DRAFT
	}
	if r := transferReason(from, to); r != "" {
		return fmt.Errorf("%s", r)
	}
	worker := components.IsColonyWorker(e, from.name())
	if cap := to.awakeLimit(); worker && cap > 0 && len(to.colonists()) >= cap {
		return fmt.Errorf("%s holds %d awake", to.title(), cap) // DRAFT
	}
	cx, cy, cz := to.hull().Center()
	x, y, z := freeLandingTile(to.level(), cx, cy, cz)
	if err := from.protectForDeck(e, to.level(), x, y, z, to.title()); err != nil {
		return err
	}
	if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok {
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
			wc.CurrentTask.Stop()
		}
		wc.CurrentTask = nil
	}
	wm.dropPodQueue(e)
	// Off the old level before moving: RemoveEntity clears the spatial index
	// where the entity stands (as BeamDown).
	from.level().RemoveEntity(e)
	if pc, ok := entityPos(e); ok {
		pc.SetPosition(x, y, z)
	}
	if worker {
		tagColonistSettlement(e, to.name())
	} else if st, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent); ok {
		st.Name = to.name() // the young keep no worker's part
	}
	to.level().AddEntity(e)
	message.PostMessage("Ship", fmt.Sprintf("%s goes across to %s.", colonistName(e), to.title())) // DRAFT
	return nil
}

// dropPodQueue forgets e on its way into a pod.
func (wm *WorldManager) dropPodQueue(e *ecs.Entity) {
	q := wm.podQueue[:0]
	for _, p := range wm.podQueue {
		if p.e != e {
			q = append(q, p)
		}
	}
	wm.podQueue = q
}

// TransferSleeper moves the sleeper in pod, aboard one of the player's
// ships, into a free powered pod of ship toID at the same place, asleep
// (their body and their time asleep go with them).
func (wm *WorldManager) TransferSleeper(pod *ecs.Entity, toID string) error {
	sp := components.StasisPodOf(pod)
	from, to := wm.shipOfPod(pod), wm.shipByID(toID)
	if sp == nil || sp.Sleeper == nil || from == nil {
		return fmt.Errorf("no sleeper aboard in that pod") // DRAFT
	}
	if r := transferReason(from, to); r != "" {
		return fmt.Errorf("%s", r)
	}
	var dest *ecs.Entity
	for _, p := range to.pods() {
		if q := components.StasisPodOf(p); q.Sleeper == nil && !q.Unpowered && !to.podClaimed(p, nil) {
			dest = p
			break
		}
	}
	if dest == nil {
		return fmt.Errorf("%s has no free pod", to.title()) // DRAFT
	}
	dp := components.StasisPodOf(dest)
	name := sp.Sleeper.Name
	dp.Sleeper, dp.Body, dp.Since = sp.Sleeper, sp.Body, sp.Since
	sp.Sleeper, sp.Body, sp.Since = nil, nil, 0
	setPodSprite(pod)
	setPodSprite(dest)
	message.PostMessage("Ship", fmt.Sprintf("%s goes across to %s, asleep.", name, to.title())) // DRAFT
	return nil
}

// TransferCargo moves qty of blueprint from ship fromID's hold to ship
// toID's at the same place: what the other hold takes, and no more leaves.
// It returns how many went.
func (wm *WorldManager) TransferCargo(fromID, toID, blueprint string, qty int) (int, error) {
	from, to := wm.shipByID(fromID), wm.shipByID(toID)
	if r := transferReason(from, to); r != "" {
		return 0, fmt.Errorf("%s", r)
	}
	if qty <= 0 {
		return 0, fmt.Errorf("enter a positive whole number") // DRAFT
	}
	for _, lvl := range []*world.Level{from.level(), to.level()} {
		if playerPocketBase != "" {
			linkPockets(lvl) // a grey ship's pocket, as on a beam
		}
	}
	p := storage.ShipProvider{Level: from.level()}
	owners := []string{from.name()}
	have := storage.CountResource(p, owners, blueprint)
	if have <= 0 {
		return 0, fmt.Errorf("no %s in %s's hold", displayMaterialName(blueprint), from.title()) // DRAFT
	}
	landed := to.addToHold(blueprint, min(qty, have))
	if landed <= 0 {
		return 0, fmt.Errorf("%s's hold is full or refused it", to.title()) // DRAFT
	}
	storage.Deduct(p, owners, map[string]int{blueprint: landed})
	return landed, nil
}

// sleepersAboard is sh's occupied pods, in level order.
func (sh *playerShip) sleepersAboard() []*ecs.Entity {
	var out []*ecs.Entity
	for _, p := range sh.pods() {
		if sp := components.StasisPodOf(p); sp.Sleeper != nil {
			out = append(out, p)
		}
	}
	return out
}

// shipWordOfLevel is the word a line from level names its ship by: "Ship",
// or with more than one ship the ship's name (a shield repaired, the
// greys' saucer's hull). Set by NewWorldManager.
var shipWordOfLevel = func(*world.Level) string { return "Ship" }

// installShipWordHook points shipWordOfLevel at wm's ships.
func (wm *WorldManager) installShipWordHook() {
	shipWordOfLevel = func(level *world.Level) string { return wm.shipWord(wm.shipOfLevel(level)) }
}

// hullWho prefixes a saucer's hull line with its ship's name, with more
// than one ship ("" otherwise).
func (s *MainState) hullWho() string {
	if s.wm == nil || !s.wm.manyShips() {
		return ""
	}
	if sh := s.wm.shipOfState(s); sh != nil {
		return sh.title() + ": " // DRAFT
	}
	return ""
}
