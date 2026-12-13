package game

import (
	"fmt"
	"log"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Hull breaches, patched (docs/brainstorm/hull_breach_plan.md, stage 1). A
// Patch order on a breach tile is a build of hull_patch (build.json: its
// cost, its time), taken by a Labourer as every build. The tile is open to
// space, so the suit rule (workerai/suit.go) has them suit up at a rack
// first and hand the suit back after. The finished build closes the breach
// (workerai.PatchBreach).

// patchBuild is the build.json entry a Patch order builds.
const patchBuild = "hull_patch"

// orderPatch posts a Patch on (x, y, z) when it is a hull breach with no
// Patch already ordered. It reports whether one is (now) open there. With a
// patch kit left in c (the tutorial's breach) the order takes one and starts
// with its cost delivered: its own metal, never the hold's.
func orderPatch(st *settlement.Settlement, level *world.Level, x, y, z int, c *campaign.Campaign) bool {
	if st == nil || !workerai.IsBreach(level, x, y, z) {
		return false
	}
	for _, t := range st.Tasks.GetTasks() {
		if t.X == x && t.Y == y && t.Z == z && t.Action == task_requests.BuildAction && !t.Completed {
			return true
		}
	}
	b := construction.GetBuildable(patchBuild)
	req := task_requests.BuildRequest{X: x, Y: y, Z: z, Type: patchBuild, Required: b.BuildTime}
	if c != nil && c.PatchKits > 0 {
		c.PatchKits--
		req.Delivered = make(map[string]int, len(b.Cost))
		for k, n := range b.Cost {
			req.Delivered[k] = n
		}
	}
	st.Tasks.AddTask(&task.Task{
		Action: task_requests.BuildAction,
		Data:   req,
		X:      x, Y: y, Z: z,
	})
	return true
}

// addPatchTask is the Patch cursor's order at (x, y) on the camera's deck.
func (s *MainState) addPatchTask(x, y int) bool {
	var c *campaign.Campaign
	if s.wm != nil {
		c = s.wm.Campaign
	}
	return orderPatch(s.MainSettlement, s.level, x, y, s.camera.Z, c)
}

// clickPatches reports whether a default-mode click at (x, y) on the
// camera's deck orders a Patch: the tile is a hull breach and no colonist
// of ours stands on it (a click on one selects them). ent is what the
// click found there; the cases before it (attack, forage, ...) come first.
func (s *MainState) clickPatches(ent *ecs.Entity, x, y int) bool {
	if s.MainSettlement == nil || !workerai.IsBreach(s.level, x, y, s.camera.Z) {
		return false
	}
	return ent == nil || !components.IsColonyWorker(ent, s.colonyName())
}

// isPatchTask reports whether t is a Patch order.
func isPatchTask(t *task.Task) bool {
	if t == nil || t.Action != task_requests.BuildAction {
		return false
	}
	br, ok := t.Data.(task_requests.BuildRequest)
	return ok && br.Type == patchBuild
}

// patchContext is the Patch cursor's hover line.
func (s *MainState) patchContext(x, y, z int) {
	if !workerai.IsBreach(s.level, x, y, z) {
		s.SetContext("Patch", "Click or drag over hull breaches to patch them.", "") // DRAFT
		return
	}
	body := fmt.Sprintf("Patch this breach: %s. A Labourer does it, in enviro gear or suited from a rack.", repairCostText(construction.GetBuildable(patchBuild).Cost)) // DRAFT
	if why := vacuumWaiting(s.level, s.colonyName()); why != "" {
		body += " Waiting: " + why + "."
	}
	s.SetContext("Patch: Hull breach", body, "") // DRAFT
}

// taskWaitingAt is why the order at (x, y, z) waits, for the tile hover
// panel (taskWaiting, task_waiting.go); "" when nothing it can name holds
// any order there.
func (s *MainState) taskWaitingAt(x, y, z int) string {
	if s.MainSettlement == nil {
		return ""
	}
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.Completed || t.X != x || t.Y != y || t.Z != z {
			continue
		}
		if why := taskWaiting(s.level, s.colonyName(), s.waitWhere(), t); why != "" {
			return why
		}
	}
	return ""
}

// vacuumWaiting is why vacuum work on level waits for want of a suit
// (DRAFT): no rack and no suit, every suit in use, or "" when a suit is
// free.
func vacuumWaiting(level *world.Level, owner string) string {
	if workerai.SuitsFree(level, owner) > 0 {
		return ""
	}
	if workerai.SuitsStored(level, owner) == 0 && workerai.SuitsWorn(level, owner) == 0 {
		if workerai.SuitRacks(level, owner) == 0 {
			return "no suit rack here, and no suit" // DRAFT
		}
		return "no suit on the racks" // DRAFT
	}
	return "every suit is in use" // DRAFT
}

// vacuumTaskWaiting is why nobody has taken vacuum task t (DRAFT): nobody
// here whose work it is, nobody able to suit up, no suit free; "" when
// someone could (its materials, shown apart, may still hold it).
func vacuumTaskWaiting(level *world.Level, owner string, t *task.Task) string {
	takers, suited, canSuit := 0, 0, 0
	for _, e := range level.Entities {
		if e == nil || e.HasComponent(rlcomponents.Dead) || !e.HasComponents(components.Worker, components.Settlement) {
			continue
		}
		if e.GetComponent(components.Settlement).(*components.SettlementComponent).Name != owner || !workerai.WouldTake(level, e, t) {
			continue
		}
		takers++
		switch {
		case workerai.VacuumReady(e):
			suited++
		case workerai.CanWearSuit(e):
			canSuit++
		}
	}
	if takers == 0 {
		if jobs := workerai.JobsTaking(t); len(jobs) > 0 {
			return nobodyIs("here", jobs[0])
		}
		return "nobody here to do it" // DRAFT
	}
	if suited > 0 {
		return ""
	}
	if canSuit == 0 {
		return "nobody here can wear a suit" // DRAFT
	}
	return vacuumWaiting(level, owner)
}

// suitRackBlueprint is the suit rack (a storage fixture that takes suits
// only).
const suitRackBlueprint = "suit_rack"

// seedSuitRack places a human run's starting suit rack at its hull's spot
// (decision 4: every ship starts with one), owned as the hold is; the
// vessel's stowage (expedition.json stowed) hangs its suits on it. Another
// race's ship has none.
func seedSuitRack(lvl *world.Level, h *ship.Hull) {
	at, ok := h.SuitRackSpot()
	if !ok {
		return
	}
	owner := ""
	hold := h.HoldSpot()
	for _, e := range lvl.Entities {
		if pc, ok := entityPos(e); ok && e.HasComponent(components.Storage) && pc.GetX() == hold[0] && pc.GetY() == hold[1] && pc.GetZ() == hold[2] {
			owner = e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy
			break
		}
	}
	e, err := factory.Create(suitRackBlueprint, at[0], at[1], at[2])
	if err != nil {
		log.Printf("[breach] suit rack: %v", err)
		return
	}
	e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = owner
	lvl.AddEntity(e)
}

// shipBreaches is every hull breach on the ship's deck, in reading order.
func (wm *WorldManager) shipBreaches() [][3]int {
	if wm.shipLevel == nil || wm.shipLevel.level == nil {
		return nil
	}
	lvl := wm.shipLevel.level
	var out [][3]int
	for y := 0; y < lvl.Height; y++ {
		for x := 0; x < lvl.Width; x++ {
			if workerai.IsBreach(lvl, x, y, ship.HullDeck) {
				out = append(out, [3]int{x, y, ship.HullDeck})
			}
		}
	}
	return out
}

// patchOrderedAt reports whether st has a Patch order open on (x, y, z).
func patchOrderedAt(st *settlement.Settlement, x, y, z int) bool {
	if st == nil {
		return false
	}
	for _, t := range st.Tasks.GetTasks() {
		if !t.Completed && t.X == x && t.Y == y && t.Z == z && isPatchTask(t) {
			return true
		}
	}
	return false
}

// breachesPatchOrdered reports whether every hull breach aboard has its
// Patch ordered (true with none left).
func (wm *WorldManager) breachesPatchOrdered() bool {
	for _, at := range wm.shipBreaches() {
		if !patchOrderedAt(wm.shipLevel.MainSettlement, at[0], at[1], at[2]) {
			return false
		}
	}
	return true
}

// vmBreachState is the vmtest sidecar's "breach" (hull breach stage 1):
// the breach tiles aboard, the Patch orders open, the suits on the racks
// and worn, and where each worn suit's wearer stands.
func vmBreachState(wm *WorldManager) map[string]any {
	if wm == nil || wm.shipLevel == nil || wm.shipLevel.level == nil {
		return nil
	}
	lvl, owner := wm.shipLevel.level, wm.shipSettlementName()
	patches := 0
	if st := wm.shipLevel.MainSettlement; st != nil {
		for _, t := range st.Tasks.GetTasks() {
			if !t.Completed && isPatchTask(t) {
				patches++
			}
		}
	}
	return map[string]any{
		"tiles":        wm.shipBreaches(),
		"count":        len(wm.shipBreaches()),
		"patch_tasks":  patches,
		"racks":        workerai.SuitRacks(lvl, owner),
		"suits_racked": workerai.SuitsStored(lvl, owner),
		"suits_worn":   workerai.SuitsWorn(lvl, owner),
	}
}

// vmBreachDebug is `debug breach <n>`: n corners of the ship's engine room
// open to space now, in the tutorial's order (top left first), on the
// ship in the background or on screen; `debug breach strip <name|all>`
// takes the vacuum gear (the enviro pieces) off that person aboard, or off
// everyone awake aboard, so they must suit up for vacuum work.
func vmBreachDebug(wm *WorldManager, rest string) (string, error) {
	if name, ok := strings.CutPrefix(strings.TrimSpace(rest), "strip "); ok && wm != nil {
		n, who := 0, 0
		for _, e := range wm.ShipColonists() {
			if strings.EqualFold(strings.TrimSpace(name), "all") || strings.EqualFold(colonistName(e), strings.TrimSpace(name)) {
				n += stripVacuumGear(e)
				who++
			}
		}
		if who > 0 {
			return fmt.Sprintf("stripped %d pieces from %d people", n, who), nil
		}
		return "", fmt.Errorf("nobody aboard named %q", name)
	}
	var n int
	if _, err := fmt.Sscanf(rest, "%d", &n); err != nil || n < 1 || n > 4 || wm == nil || wm.shipLevel == nil || wm.shipLevel.level == nil {
		return "", fmt.Errorf("usage: breach <1-4> (a run with a ship)")
	}
	breach(wm.shipLevel.level, nil, wm.hull().EngineRoom(), n)
	return fmt.Sprintf("breach tiles %v", wm.shipBreaches()), nil
}

// stripVacuumGear takes off and discards every worn item of e's that gives
// vacuum_resist (the enviro pieces), returning how many: a test's and a
// vmtest's way to a person who must suit up.
func stripVacuumGear(e *ecs.Entity) int {
	if e == nil || !e.HasComponent(rlcomponents.Inventory) {
		return 0
	}
	inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	n := 0
	for _, it := range wornGear(inv) {
		if it.HasComponent(components.Skills) && it.GetComponent(components.Skills).(*components.SkillsComponent).Has("vacuum_resist") {
			unslot(inv, it)
			n++
		}
	}
	return n
}
