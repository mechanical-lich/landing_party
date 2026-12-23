package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/takeapart"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// The Take apart order (docs/brainstorm/dismantling_plan.md, stage 1;
// docs/developer/take_apart.md): click one of your own fixtures, or drag a
// box over several, and a Labourer takes each apart for some of what it
// cost (workerai.TakeApart). The hover says what it would give, or why it
// cannot be taken apart. A fixture with something growing or penned in it
// asks for a second click (the crop or the pen is lost); a drag box skips
// those. Every text is a DRAFT.

// takeApartTool is the Take apart cursor mode.
type takeApartTool struct {
	host *MainState
	// armed is the growing fixture a first click warned of: a second
	// click on it orders it.
	armed *ecs.Entity
}

func (t *takeApartTool) Mode() gui.CursorModeType { return gui.CursorModeTakeApart }

func (t *takeApartTool) Enter() {
	t.host.SetContext("Take apart", "Click one of your fixtures, or drag over several: a Labourer takes each apart for some of what it cost.", "") // DRAFT
}

func (t *takeApartTool) Exit() {
	t.armed = nil
	t.host.SetContext("", "", "")
}

// fixtureUnder is the fixture standing on (x, y, z): a structure, not an
// item, a body or a plant. nil for none.
func fixtureUnder(level *world.Level, x, y, z int) *ecs.Entity {
	if level == nil {
		return nil
	}
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if isFixture(e) {
			return e
		}
	}
	return nil
}

// isFixture reports whether e is a placed structure the order is about:
// what build.json places, or a still thing that is no item, body or plant.
func isFixture(e *ecs.Entity) bool {
	if e == nil || e.HasComponent(rlcomponents.Dead) || e.HasComponent(rlcomponents.Item) ||
		e.HasComponent(components.Material) || e.HasComponent(components.Worker) ||
		components.KeptOf(e) != nil || !e.HasComponent(rlcomponents.Position) {
		return false
	}
	if b, ok := construction.FindBuildable(e.Blueprint); ok && b.IsEntity {
		return true // anything build.json places (a lamp and a drive act, and are fixtures)
	}
	if _, ok := takeapart.Get().Costless[e.Blueprint]; ok {
		return true // a found fixture with a cost of its own (data/take_apart.json)
	}
	if isDefence(e) {
		return true // a sentry turret: refused, with its reason
	}
	// Else a still thing (a lamp acts only to light) that is no plant or
	// rock.
	if e.HasComponent(components.Choppable) {
		return false
	}
	return !e.HasComponent(rlcomponents.Initiative) || e.HasComponent(components.Light) && !e.HasComponent(rlcomponents.Health)
}

// Hover names the fixture under the cursor and what it would give, or why
// it cannot be taken apart.
func (t *takeApartTool) Hover(x, y, z int) {
	s := t.host
	e := fixtureUnder(s.level, x, y, z)
	if e == nil {
		t.Enter()
		return
	}
	name := entityDisplayLabel(e)
	if why := s.takeApartWhy(e); why != "" {
		s.SetContextEntity("Cannot take apart: "+name, upperFirst(why)+".", e) // DRAFT
		return
	}
	body := "A Labourer takes it apart. " + shareText(s.takeApartShareOf(e)) // DRAFT
	if f := s.takeApartFound(e); f.Found {
		body = fmt.Sprintf("Found, %s. %s", takeapart.Conditions[f.Decay], body) // DRAFT
		if least := takeapart.Get().LeastText(f.Decay); least != "" {
			body += " " + least
		}
	}
	title := fmt.Sprintf("Take apart: %s, up to %s", name, takeapart.Text(takeApartCost(e))) // DRAFT
	if warn := takeApartWarning(s.level, e); warn != "" {
		if t.armed == e {
			title = "Click again to take apart: " + name // DRAFT
			body = upperFirst(warn) + "."                // DRAFT
		} else {
			body += " Warning: " + warn + ". Click twice to take it apart." // DRAFT
		}
	}
	if why := workerai.InUseWhy(s.level, e, nil); why != "" {
		body += " It waits: " + why + "." // DRAFT
	}
	s.SetContextEntity(title, body, e)
}

// takeApartShare is the share of its cost a fixture of the player's gives
// back here: the base, raised by the techs known (data/take_apart.json).
func (s *MainState) takeApartShare() float64 {
	return takeapart.Get().ShareFor(s.hasTech)
}

// shareText is the hover's line on the share (DRAFT): what comes back.
func shareText(share float64) string {
	if share >= 1 {
		return "All of what it cost comes back." // DRAFT
	}
	return fmt.Sprintf("Each unit of what it cost comes back %d%% of the time.", int(share*100+0.5)) // DRAFT
}

// Click orders the fixture under the cursor taken apart, or says why not.
// One with something growing or penned in it warns first and is ordered
// on a second click.
func (t *takeApartTool) Click(x, y, z int) {
	s := t.host
	if !s.ordersHere() {
		return
	}
	e := fixtureUnder(s.level, x, y, z)
	if e == nil {
		t.armed = nil
		message.AddMessage("Click one of your fixtures to take it apart.") // DRAFT
		return
	}
	if why := s.takeApartWhy(e); why != "" {
		t.armed = nil
		message.AddMessage("Cannot take it apart: " + why + ".") // DRAFT
		return
	}
	if warn := takeApartWarning(s.level, e); warn != "" && t.armed != e && !takeApartOrdered(s.MainSettlement, e) {
		t.armed = e
		message.AddMessage("Click it again to take it apart: " + warn + ".") // DRAFT
		t.Hover(x, y, z)                                                     // the hover says so too
		return
	}
	t.armed = nil
	s.orderTakeApartOf(e)
}

// box orders every fixture of the player's in the box taken apart: walls,
// floors, stairs and rubble are tiles and never picked; a refused fixture
// and one with something growing or penned in it are skipped.
func (t *takeApartTool) box(minX, maxX, minY, maxY, z int) {
	s := t.host
	if !s.ordersHere() {
		return
	}
	if minX == maxX && minY == maxY {
		t.Click(minX, minY, z)
		return
	}
	t.armed = nil
	seen := map[*ecs.Entity]bool{}
	ordered, refused, warned := 0, 0, 0
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			e := fixtureUnder(s.level, x, y, z)
			if e == nil || seen[e] {
				continue
			}
			seen[e] = true
			switch {
			case s.takeApartWhy(e) != "":
				refused++
			case takeApartWarning(s.level, e) != "":
				warned++
			default:
				if s.orderTakeApartOf(e) {
					ordered++
				}
			}
		}
	}
	if refused > 0 || warned > 0 {
		msg := fmt.Sprintf("Take apart: %d ordered", ordered) // DRAFT
		if refused > 0 {
			msg += fmt.Sprintf(", %d that cannot be taken apart skipped", refused) // DRAFT
		}
		if warned > 0 {
			msg += fmt.Sprintf(", %d with something growing or penned in it skipped (click each to take it apart)", warned) // DRAFT
		}
		message.AddMessage(msg + ".")
	}
}

// commitTakeApart is the drag box's end (commitMarquee).
func (s *MainState) commitTakeApart(minX, maxX, minY, maxY int) {
	if tool, ok := s.cursorTools[gui.CursorModeTakeApart].(*takeApartTool); ok {
		tool.box(minX, maxX, minY, maxY, s.camera.Z)
	}
}

// takeApartCost is the cost a fixture would be taken apart from: its
// build.json entry's.
func takeApartBuildTime(e *ecs.Entity) int {
	_, bt, _ := workerai.TakeApartCost(e.Blueprint)
	return bt
}

// takeApartCost is the cost a fixture would be taken apart from (its build
// cost, else its costless entry).
func takeApartCost(e *ecs.Entity) map[string]int {
	cost, _, _ := workerai.TakeApartCost(e.Blueprint)
	return cost
}

// takeApartOrdered reports whether a take-apart of e is open.
func takeApartOrdered(st *settlement.Settlement, e *ecs.Entity) bool {
	return takeApartTask(st, e) != nil
}

// takeApartTask is the open take-apart of e, nil for none.
func takeApartTask(st *settlement.Settlement, e *ecs.Entity) *task.Task {
	x, y, z, ok := entityXYZ(e)
	if st == nil || !ok {
		return nil
	}
	for _, t := range st.Tasks.GetTasks() {
		if t.Completed || t.Action != task_requests.TakeApartAction || t.X != x || t.Y != y || t.Z != z {
			continue
		}
		if r, ok := t.Data.(task_requests.TakeApartRequest); ok && r.Blueprint == e.Blueprint {
			return t
		}
	}
	return nil
}

// orderTakeApart posts the take-apart of e on its tile, unless one is
// open. It reports whether one is (now) open.
func orderTakeApart(st *settlement.Settlement, e *ecs.Entity) bool {
	return orderTakeApartAs(st, e, foundAs{})
}

// orderTakeApartOf is orderTakeApart with e's condition here: own, or found
// at its place's decay (takeApartFound).
func (s *MainState) orderTakeApartOf(e *ecs.Entity) bool {
	return orderTakeApartAs(s.MainSettlement, e, s.takeApartFound(e))
}

// orderTakeApartAs posts the take-apart of e, found or own.
func orderTakeApartAs(st *settlement.Settlement, e *ecs.Entity, f foundAs) bool {
	x, y, z, ok := entityXYZ(e)
	if st == nil || !ok {
		return false
	}
	if takeApartOrdered(st, e) {
		return true
	}
	st.Tasks.AddTask(&task.Task{
		Action: task_requests.TakeApartAction,
		X:      x, Y: y, Z: z,
		Data: task_requests.TakeApartRequest{
			Blueprint: e.Blueprint,
			Required:  takeapart.Work(takeApartBuildTime(e)),
			Found:     f.Found,
			Decay:     f.Decay,
			Station:   f.Station,
		},
	})
	return true
}

// takeApartWarning is what is lost with e that the player is warned of
// (DRAFT): a crop growing in a vat, plot or tray; the animals of the pen a
// trough or gate makes. "" for nothing.
func takeApartWarning(level *world.Level, e *ecs.Entity) string {
	if v := components.VatOf(e); v != nil {
		if v.Plot && v.Sown {
			return "the " + strings.ReplaceAll(v.Crop, "_", " ") + " growing in it is lost" // DRAFT
		}
		if !v.Plot && v.Grown > 0 {
			return "the algae growing in it is lost" // DRAFT
		}
	}
	door := e.HasComponent(rlcomponents.Door) // a door or gate bounds a pen
	if components.TroughOf(e) == nil && !door {
		return ""
	}
	for _, p := range levelPens(level) {
		if p.why != "" {
			continue
		}
		mine := p.trough == e
		if !mine && door {
			if x, y, z, ok := entityXYZ(e); ok && penEdge(p, x, y, z) {
				mine = true
			}
		}
		if !mine {
			continue
		}
		if n := len(penned(level, p)); n > 0 {
			return fmt.Sprintf("its pen is no longer a pen, and the %s in it get loose", animalWord(n)) // DRAFT
		}
	}
	return ""
}

// penEdge reports whether (x, y, z) is beside p's ground: a door or gate
// there bounds it.
func penEdge(p *pen, x, y, z int) bool {
	if z != p.z {
		return false
	}
	for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		if p.in[[2]int{x + d[0], y + d[1]}] {
			return true
		}
	}
	return false
}

func animalWord(n int) string {
	if n == 1 {
		return "animal"
	}
	return fmt.Sprintf("%d animals", n)
}

// Protected fixtures and their reasons (DRAFT). Aboard the player's ship:
// what it needs to fly and to keep its people alive.
var shipProtected = map[string]string{
	driveBlueprint:     "the ship flies on it",                                          // the FTL drive
	driveDownBlueprint: "the ship flies on it",                                          // the drive, down (the damaged opening)
	shieldBlueprint:    "it shields the pods in FTL: without it, sleepers wake mid-hop", // the transit shield
	"teleporter":       "it is the ship's hold, where the fuel and beamed cargo land",   // the beam hold
	"fuel_tank":        "it is the ship's fuel store",                                   // the fuel store
}

// anywhereProtected is refused anywhere (DRAFT).
var anywhereProtected = map[string]string{
	"gate_controls":         "a gate's controls are never taken apart",
	"gate_controls_dormant": "a gate's controls are never taken apart",
	"station_generator":     "it powers the station",
}

// takeApartWhy is why the player cannot take e apart here (DRAFT), "" when
// they can. In order: protected; somebody else's; found (stage 2); never
// built (no cost to give back).
func (s *MainState) takeApartWhy(e *ecs.Entity) string {
	if s.level == nil || !isFixture(e) {
		return "it is no fixture" // DRAFT
	}
	aboard := s.takeApartAboard()
	if why := anywhereProtected[e.Blueprint]; why != "" {
		return why
	}
	if isDefence(e) {
		return "it is a live sentry turret: beat it first" // DRAFT (beaten, it leaves Fallen Plating: turretFell)
	}
	if isGrowth(e) {
		return "it will not come away" // DRAFT (decision 11: what a crew would see; never named or explained)
	}
	if derelict.IsDeadDoor(e) {
		return "the door is dead: force it open first" // DRAFT (derelicts stage 2's Force door)
	}
	if e.HasComponent(components.Repairable) {
		return "it waits to be repaired, not taken apart" // DRAFT
	}
	if e.HasComponent(components.QuestTarget) || e.HasComponent(components.Datapad) || e.HasComponent(components.FoundThing) {
		return "a mission or quest needs it" // DRAFT
	}
	if sp := components.StasisPodOf(e); sp != nil && sp.Found {
		return "a mission's sleeper is in it" // DRAFT
	}
	if aboard {
		if why := shipProtected[e.Blueprint]; why != "" {
			return why
		}
		if e.HasComponent(components.Storage) && e.GetComponent(components.Storage).(*components.StorageComponent).OwnCount("fuel") > 0 {
			return "the ship's fuel is in it" // DRAFT
		}
	}
	if s.campaign != nil && s.campaign.Tutorial.Active() && tutorialNeeds(e.Blueprint) {
		return "the tutorial needs it while it runs" // DRAFT
	}
	if owner := s.otherOwner(e); owner != "" {
		return "it belongs to " + owner // DRAFT
	}
	b, _ := construction.FindBuildable(e.Blueprint)
	if b.Patch || b.Mend || b.DeployOnly {
		return "it was never built, so there is nothing to take it apart into" // DRAFT
	}
	if _, _, ok := workerai.TakeApartCost(e.Blueprint); !ok {
		return "it was never built, so there is nothing to take it apart into" // DRAFT
	}
	return ""
}

// takeApartAboard reports whether the level in this state is one of the
// player's ships (the ship the fixture is aboard, not the ship in view):
// there every fixture is the player's.
func (s *MainState) takeApartAboard() bool {
	return s.wm != nil && s.wm.shipOfLevel(s.level) != nil
}

// foundAs is a fixture's condition for the order: own (Found false), or
// found at Decay (derelict.Clean..Derelict) on a station or not.
type foundAs struct {
	Found   bool
	Decay   int
	Station bool
}

// takeApartFound is e's condition for the order: own when aboard the
// player's ship or built by their people; else found, at the condition of
// the place it was found in (placeDecay). A place keeps the condition it
// was found in, however long the player lives there.
func (s *MainState) takeApartFound(e *ecs.Entity) foundAs {
	if s.takeApartAboard() || components.BuiltBy(e) == s.colonyName() {
		return foundAs{}
	}
	decay, station := placeDecay(s.level, e)
	return foundAs{Found: true, Decay: decay, Station: station}
}

// placeDecay is the decay of the found place e stands in, and whether it
// is a station: the last wreck laid whose rectangle holds it
// (Level.DecayedPlaces), else the station the level is (its station_decay
// flag), else the data's found_unknown (a ruin, which follows a wreck's
// factors: decision 12).
func placeDecay(level *world.Level, e *ecs.Entity) (int, bool) {
	x, y, z, ok := entityXYZ(e)
	if ok {
		for i := len(level.DecayedPlaces) - 1; i >= 0; i-- { // the last laid over a spot wins
			p := level.DecayedPlaces[i]
			if z == p.Z && x >= p.X && y >= p.Y && x < p.X+p.W && y < p.Y+p.H {
				return p.Decay, false
			}
		}
	}
	if v, ok := level.Flags["station_decay"].(float64); ok {
		return int(v), true
	}
	return takeapart.Get().UnknownDecay(), false
}

// takeApartShareOf is the share e gives back here, the same the worker
// rolls at: the own share with the techs known, times the found factor
// for a found fixture's condition (a station's or a wreck's).
func (s *MainState) takeApartShareOf(e *ecs.Entity) float64 {
	share := s.takeApartShare()
	if f := s.takeApartFound(e); f.Found {
		share = takeapart.Get().FoundShare(share, f.Decay, f.Station)
	}
	return share
}

// isGrowth reports one of the violet growths (derelicts.json growths):
// refused, not to be removed this way (decision 11).
func isGrowth(e *ecs.Entity) bool {
	return slices.Contains(derelict.Get().Growths(), e.Blueprint)
}

// turretFell leaves Fallen Plating (ship_debris, the damaged opening's
// debris) where a derelict's sentry turret died (decision 13): it can be
// taken apart (its costless entry) or mined, as aboard. The turret's own
// blueprint only: a turret the player or a rival built is not this one.
// No random draw: what the plating gives is rolled when it is taken apart,
// keyed by its tile.
func turretFell(level *world.Level, e *ecs.Entity) {
	bp := derelict.Rules().DefenceBP
	if level == nil || e == nil || bp == "" || e.Blueprint != bp || e.HasComponent(components.Settlement) {
		return
	}
	x, y, z, ok := entityXYZ(e)
	if !ok {
		return
	}
	if d, err := factory.Create(turretDebris, x, y, z); err == nil {
		level.AddEntity(d)
	}
}

// turretDebris is what a beaten turret leaves.
const turretDebris = "ship_debris"

// isDefence reports a derelict's sentry turret (alive: a dead one is gone).
func isDefence(e *ecs.Entity) bool {
	bp := derelict.Rules().DefenceBP
	return bp != "" && e.Blueprint == bp && !e.HasComponent(rlcomponents.Dead)
}

// otherOwner names who else e belongs to (a living settlement on this
// level: its builder, a faction's ground, a hive's kin), "" for nobody
// else. A settlement with nobody left on the level (a ruin's) owns
// nothing.
func (s *MainState) otherOwner(e *ecs.Entity) string {
	mine := s.colonyName()
	living := func(name string) bool {
		return name != "" && name != mine && settlement.Settlements[name] != nil && len(colonyWorkersOn(s.level, name)) > 0
	}
	if living(components.BuiltBy(e)) {
		return "another settlement" // DRAFT
	}
	if s.foreignStation(e) {
		return "another settlement" // DRAFT
	}
	if e.HasComponent(components.Storage) && !s.takeApartAboard() && living(e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy) {
		return "another settlement" // DRAFT
	}
	return ""
}

// tutorialNeeds reports whether the tutorial's steps build or point at bp,
// or it is the supply pad (a teleporter) the tutorial sets down.
func tutorialNeeds(bp string) bool {
	if bp == "teleporter" {
		return true
	}
	if activeTutorial == nil {
		return false
	}
	for _, st := range activeTutorial.def.Steps {
		if st.Done.Structure == bp {
			return true
		}
	}
	return false
}

func init() {
	// A trough or gate taken apart mid-tick: the level's pens are found
	// again at once.
	workerai.OnTakenApart = func(level *world.Level, _ *ecs.Entity) { forgetPens(level) }
}

// noticeTakenApart drops what the panels still hold of a fixture taken
// apart since the last frame: the entity inspector, the storage inspector,
// the structure panel, the crafting and research modals, the selection.
// It runs only when a fixture went.
func (s *MainState) noticeTakenApart() {
	if s.takenApartSeen == workerai.TakenApart || s.level == nil {
		return
	}
	s.takenApartSeen = workerai.TakenApart
	gone := func(e *ecs.Entity) bool {
		if e == nil {
			return false
		}
		for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
			for _, o := range list {
				if o == e {
					return false
				}
			}
		}
		return isFixture(e) // a body or item elsewhere is not ours to drop
	}
	if s.inspector != nil && s.inspector.Visible && gone(s.inspector.target) {
		s.inspector.Close()
	}
	if s.storageInspector != nil && s.storageInspector.Visible && gone(s.storageInspector.source) {
		s.storageInspector.Visible = false
		s.storageInspector.source = nil
	}
	if gone(s.panelStructure) {
		s.guiManager.CloseModal("structurePanel")
		s.panelStructure = nil
	}
	if gone(s.selectedEntity) {
		s.selectedEntity = nil
	}
	if s.relocateTool != nil && s.relocateTool.pending != nil && gone(s.relocateTool.pending.source) {
		s.relocateTool.pending = nil
	}
	s.guiManager.ForgetStations(gone)
}
