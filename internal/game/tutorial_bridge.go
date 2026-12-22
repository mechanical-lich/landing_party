package game

import (
	"fmt"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/audio"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/objective"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/tutorial"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/message"
)

// activeTutorial is the running tutorial, nil when there is none. A package
// variable (like workerai.StorageProviderFor) so WorldManager stays out of it;
// startTutorial always assigns it, so a previous game cannot leak into a new one.
var activeTutorial *tutorialBridge

// tutorialScanEvery is how many real frames pass between entity scans of the
// level in orbit. UI flags are read every frame; only the scan is throttled, as
// evaluateQuests already does.
const tutorialScanEvery = 30

// Baseline keys saved in TutorialProgress.Baselines.
const (
	baseSiteOre       = "site.metal_ore"
	baseSiteMetal     = "site.metal"
	baseSiteMetalHeld = "site.metal_held"
	baseSiteCrystal   = "site.crystal"
	baseHoldMetal     = "hold.metal"
	baseHoldCrystal   = "hold.crystal"
	baseSiteLockers   = "site.storage_locker"
)

// The beam_metal step's supplies (ui.supplies_landed), and the step that
// starts the colonists' day.
const (
	tutorialSupplyMetal = tutorialHoldMetal
	// tutorialSupplyCloth is the cloth for the craft step's sleeping bag
	// (materials stage 2: a sleeping bag is cloth; it was 3 biomass).
	tutorialSupplyCloth = 2
	// tutorialSupplyWood is the wood for the needs and meal steps' bed and
	// table (materials stage 1: furniture is built of wood).
	tutorialSupplyWood = 4
	// tutorialSupplyStone is the stone for the smelt step's smelter
	// (materials stage 3: costs ask for metal, smelted from the mined ore).
	tutorialSupplyStone = 8
	tutorialDayStep     = "workbench"
)

// tutorialBridge is the game side of the tutorial: it reads the live state
// each frame, turns it into ui.* flags and a snapshot for the director, owns
// the prompt panel and highlights, and copies progress back onto the campaign.
type tutorialBridge struct {
	c   *campaign.Campaign
	wm  *WorldManager
	def tutorial.Definition
	dir *tutorial.Director

	panel *tutorialPanel

	frame int
	// scan is the last entity scan of the level in orbit, refreshed every
	// tutorialScanEvery frames and at every step change.
	scan     objective.EvalContext
	holdMeta int
	holdCrys int
	carrying map[string]bool
	// siteMeta and siteCrys are the site's metal and crystal in storage plus
	// what mining has dropped on the ground and not yet hauled: mined output
	// counts as soon as it exists, since hauling one unit per trip can take
	// minutes.
	siteMeta int
	siteCrys int
	// siteOre is the site's metal ore the same way (materials stage 3:
	// mined ore is smelted into the metal siteMeta counts).
	siteOre int
	// siteMetaHeld is siteMeta plus the metal in colony workers' bags: a
	// smelt's output goes to the Refiner's bag first and is stored when
	// they are next idle, so the smelt step counts it at once.
	siteMetaHeld int
	// sitePart: the drive's part is on the site (storage, the ground or a
	// bag) at the last scan (the damaged opening).
	sitePart bool
	scanned  bool
	// jobs counts the site's colony workers by job; mineOrders counts pending
	// Dig and Mine orders; craftQueued (a sleeping bag or a smelt queued) and
	// researchPct describe the craft, smelt and research steps' work
	// (researchPct is -1 when nothing is being researched). All from the
	// last scan, for the panel's status line.
	jobs        map[string]int
	mineOrders  int
	craftQueued bool
	researchPct int

	// Latches, reset at each step change.
	flags       map[string]any
	camBaseSet  bool
	camX, camY  int
	camTileW    int
	camZ        int
	zLeft       bool
	marqueeSeen bool

	// lockerCost is the storage locker's metal cost, for ui.cargo_packed.
	lockerCost int

	// ended is set once the end panel is up (finished or skipped), so the
	// director is left alone and only the panel's Close remains.
	ended bool
	// lastCtx is the context of the most recent frame, for drawing.
	lastCtx string
	// needBaselines asks the first frame to capture baselines (new start).
	needBaselines bool
	// lastSite and lastDash are the hosts of the most recent frame, used by the
	// highlights drawn in the same frame. Never used across frames: the
	// dashboard is rebuilt every time it opens.
	lastSite *MainState
	lastDash *DashboardState
}

// startTutorial installs (or clears) the running tutorial for a campaign. Called
// for new and loaded games alike.
func startTutorial(c *campaign.Campaign, wm *WorldManager) {
	activeTutorial = nil
	if c == nil || wm == nil || !c.Tutorial.Active() {
		return
	}
	def, err := tutorial.Load(tutorial.DefinitionPath)
	if err != nil {
		log.Printf("tutorial: %v", err)
		return
	}
	b := &tutorialBridge{
		c: c, wm: wm, def: def,
		dir:        tutorial.New(def, c.Tutorial.StepID),
		flags:      map[string]any{},
		lockerCost: tutorialLockerMetalCost(),
	}
	if len(c.Tutorial.Baselines) == 0 {
		// A fresh start (or a save made before the first frame took them):
		// capture them on the first frame, so a pre-placed locker is not
		// "added".
		c.Tutorial.Baselines = map[string]int{}
		b.needBaselines = true
	}
	b.panel = newTutorialPanel(b)
	activeTutorial = b
	if s := b.dir.Current(); s != nil {
		message.PostMessage("Tutorial", b.expand(s.Title))
	}
}

// tutorialLockerMetalCost reads the storage locker's metal cost from the
// build registry, falling back to 2 when the registry is empty (tests).
func tutorialLockerMetalCost() int {
	if m := construction.GetBuildable("storage_locker").Cost["metal"]; m > 0 {
		return m
	}
	return 2
}

// ---- hooks called by the states ----

// tutorialFrameSite runs the tutorial for one frame of a level: the ship or a
// planet surface.
func tutorialFrameSite(s *MainState) {
	b := activeTutorial
	if b == nil || s == nil || s.wm != b.wm {
		return
	}
	ctx := tutorial.ContextSite
	if s == b.ship().state() {
		ctx = tutorial.ContextShip
	}
	b.step(ctx, s, nil)
}

// tutorialFrameDash runs the tutorial for one frame of the dashboard.
func tutorialFrameDash(d *DashboardState) {
	b := activeTutorial
	if b == nil || d == nil || d.wm != b.wm {
		return
	}
	ctx := "dash:"
	if d.active >= 0 && d.active < len(d.tabs) {
		ctx += d.tabs[d.active].id
	}
	b.step(ctx, nil, d)
}

// tutorialDraw draws the prompt panel and highlights above the host state.
func tutorialDraw(screen *ebiten.Image) {
	if b := activeTutorial; b != nil {
		b.drawHighlight(screen)
		b.panel.Draw(screen)
	}
}

// tutorialBlocksClick reports whether a world click at (x, y) lands on the
// prompt panel, so the host state must not act on it.
func tutorialBlocksClick(x, y int) bool {
	b := activeTutorial
	return b != nil && b.panel.Contains(x, y)
}

// ---- per frame ----

// step is one frame: read the state, feed the director, apply what changed,
// then let the panel handle its buttons.
func (b *tutorialBridge) step(ctx string, s *MainState, d *DashboardState) {
	b.frame++
	b.lastCtx = ctx
	newDash := d != nil && d != b.lastDash
	b.lastSite, b.lastDash = s, d
	at := b.at()
	if newDash {
		b.pointAtTarget()
	}
	if !b.ended {
		if !b.scanned || b.frame%tutorialScanEvery == 0 {
			b.rescan()
		}
		b.placePadIfBare(at)
		if b.needBaselines {
			b.needBaselines = false
			b.captureBaselines()
		}
		b.updateLatches(ctx, s, d)
		snap := tutorial.Snapshot{Context: ctx, At: at, Eval: b.evalWithFlags(ctx, s, d, at)}
		b.dir.Observe(snap)
		// Progress (and the unlock) first, so the new step's Star Map pointing
		// sees the destination already unlocked.
		b.syncProgress()
		if b.dir.StepChanged() {
			b.onStepChanged(s)
		}
	}
	b.panel.Update(ctx, s, d)
}

// at names the location in orbit for the director: "tutorial", "next" or "".
func (b *tutorialBridge) at() string {
	switch b.ship().record().LocationID { // where the ship is
	case campaign.TutorialLocationID:
		return tutorial.AtTutorial
	case b.c.Tutorial.NextLocationID:
		return tutorial.AtNext
	}
	return ""
}

// rescan refreshes the entity scan of the level in orbit and the hold counts.
func (b *tutorialBridge) rescan() {
	b.scanned = true
	b.carrying = map[string]bool{}
	b.siteMeta, b.siteCrys, b.siteOre, b.siteMetaHeld = 0, 0, 0, 0
	b.sitePart = false
	b.jobs = map[string]int{}
	b.mineOrders, b.craftQueued, b.researchPct = 0, false, -1
	if cur := b.wm.Current(); cur != nil && cur.level != nil {
		b.scan = cur.buildEvalContext()
		b.siteMeta = b.scan.ResourceCounts["metal"]
		b.siteOre = b.scan.ResourceCounts["metal_ore"]
		b.siteCrys = b.scan.ResourceCounts["crystal"]
		for _, e := range cur.level.Entities {
			if e == nil {
				continue
			}
			// Loose mined stacks on the ground.
			if e.HasComponent(components.Material) && e.HasComponent(rlcomponents.Position) {
				qty := e.GetComponent(components.Material).(*components.MaterialComponent).Quantity
				switch e.Blueprint {
				case "metal":
					b.siteMeta += qty
				case "metal_ore":
					b.siteOre += qty
				case "crystal":
					b.siteCrys += qty
				case campaign.DrivePartItem:
					b.sitePart = true
				}
			}
			if !components.IsColonyWorker(e, cur.colonyName()) {
				continue
			}
			if l := components.LifeOf(e); l != nil {
				b.jobs[l.Job]++
			}
			if !e.HasComponent(rlcomponents.Inventory) {
				continue
			}
			for _, item := range e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
				if item != nil {
					b.carrying[item.Blueprint] = true
					if item.Blueprint == "metal" && item.HasComponent(components.Material) {
						b.siteMetaHeld += item.GetComponent(components.Material).(*components.MaterialComponent).Quantity
					}
				}
			}
		}
		b.siteMetaHeld += b.siteMeta
		b.scanTasks(cur)
		if b.scan.ResourceCounts[campaign.DrivePartItem] > 0 || b.carrying[campaign.DrivePartItem] {
			b.sitePart = true
		}
	} else {
		b.scan = objective.EvalContext{}
	}
	b.holdMeta = b.holdCount("metal")
	b.holdCrys = b.holdCount("crystal")
}

// scanTasks reads the site's pending orders for the status line.
func (b *tutorialBridge) scanTasks(cur *MainState) {
	if cur.MainSettlement == nil {
		return
	}
	for _, t := range cur.MainSettlement.Tasks.GetTasks() {
		if t.Completed {
			continue
		}
		switch t.Action {
		case task_requests.DigAction, task_requests.MineAction, task_requests.ForageAction:
			b.mineOrders++
		case task_requests.CraftAction:
			if cr, ok := t.Data.(task_requests.CraftRequest); ok && (cr.RecipeID == "sleeping_bag" || cr.RecipeID == "smelt_metal") {
				b.craftQueued = true
			}
		case task_requests.ResearchAction:
			if rr, ok := t.Data.(*task_requests.ResearchRequest); ok && rr.Required > 0 {
				b.researchPct = max(b.researchPct, min(100, rr.Progress*100/rr.Required))
			}
		}
	}
}

func (b *tutorialBridge) holdCount(bp string) int {
	if b.ship().level() == nil {
		return 0
	}
	return storage.CountResource(storage.ShipProvider{Level: b.ship().level()}, []string{b.ship().name()}, bp)
}

// updateLatches records the one-shot UI facts a frame can show: camera moves,
// a pause, a marquee cycle, an inspector. They are flags for the
// rest of the step and are cleared when the step changes.
func (b *tutorialBridge) updateLatches(ctx string, s *MainState, d *DashboardState) {
	// Aboard (colonist lives): a pod's inspector was opened.
	if s != nil && s == b.ship().state() && s.inspectorUp() && components.StasisPodOf(s.inspector.target) != nil {
		b.flags["ui.pod_inspected"] = true
	}
	// Aboard (farming): the vat's inspector was opened.
	if s != nil && s == b.ship().state() && s.inspectorUp() && components.VatOf(s.inspector.target) != nil {
		b.flags["ui.vat_inspected"] = true
	}
	if s == nil || s != b.wm.Current() {
		return
	}
	cam := s.camera
	if !b.camBaseSet {
		b.captureCamera(s)
	}
	if cam.X != b.camX || cam.Y != b.camY {
		b.flags["ui.camera_panned"] = true
	}
	if cam.TileW != b.camTileW {
		b.flags["ui.camera_zoomed"] = true
	}
	if cam.Z != b.camZ {
		b.zLeft = true
		b.flags["ui.z_changed"] = true
	} else if b.zLeft {
		b.flags["ui.z_returned"] = true
	}
	if s.clockStopped() {
		b.flags["ui.paused"] = true
	}
	if s.marqueeActive && (s.CursorMode == gui.CursorModeDig || s.CursorMode == gui.CursorModeMine || s.CursorMode == gui.CursorModeForage) {
		b.marqueeSeen = true
	} else if b.marqueeSeen && !s.marqueeActive {
		b.flags["ui.marquee_committed"] = true
	}
	if s.storageInspector != nil && s.storageInspector.Visible {
		b.flags["ui.inspector_opened"] = true
	}
}

// evalWithFlags builds the director's eval context: the cached scan with a
// copy of the level flags plus every ui.* flag. Level flags are never written
// to, since they are saved with the level.
func (b *tutorialBridge) evalWithFlags(ctx string, s *MainState, d *DashboardState, at string) objective.EvalContext {
	ev := b.scan
	flags := make(map[string]any, len(ev.Flags)+len(b.flags)+16)
	for k, v := range ev.Flags {
		flags[k] = v
	}
	for k, v := range b.flags {
		flags[k] = v
	}
	base := b.c.Tutorial.Baselines

	flags["ui.at_tutorial"] = at == tutorial.AtTutorial
	flags["ui.at_next"] = at == tutorial.AtNext
	flags["ui.at_site"] = ctx == tutorial.ContextSite
	flags["ui.crew_aboard"] = len(b.wm.PlanetColonists()) == 0 && len(b.ship().colonists()) > 0
	flags["ui.awake_3"] = len(b.wm.PlanetColonists())+len(b.ship().colonists()) >= 3 // the wake step (colonist lives)
	// Everyone who can go is back in the pods (All to pods before the
	// second hop). One who will not (marked "Can't bear the pods"), who has
	// no pod to reach, or a robot, does not hold the step up.
	flags["ui.all_asleep"] = b.wm.SleepersLeft() > 0 && len(b.wm.PlanetColonists()) == 0 && b.wm.couldSleep(b.ship()) == 0
	flags["ui.at_starmap"] = ctx == "dash:starmap"
	// The damaged opening (expedition plan, stage 0): the drive's repair
	// ordered, its part found and aboard, the drive running. A run that
	// opened sound passes them all.
	down := b.ship().record().DriveDown()
	aboard := !down || b.ship().partAboard()
	flags["ui.drive_restored"] = !down
	flags["ui.drive_ordered"] = !down || b.ship().driveRepairOrdered()
	flags["ui.part_aboard"] = aboard
	flags["ui.part_found"] = aboard || b.sitePart
	// A hull breach aboard (hull_breach_plan.md, stage 1): every breach
	// tile has its Patch ordered, or there is none left.
	flags["ui.patch_ordered"] = b.ship().breachesPatchOrdered()
	// ...and patched, its suit hung back (ship stations 2b: the room has no
	// air until it is; a party beamed down at once took the suit with it).
	flags["ui.breach_patched"] = len(b.ship().breaches()) == 0 && workerai.SuitsWorn(b.ship().level(), b.ship().name()) == 0
	if cur := b.wm.Current(); cur != nil && cur.level != nil {
		// Someone on the site holds a job the player set (colonist lives:
		// ui.job_set:miner).
		for _, e := range cur.level.Entities {
			if l := components.LifeOf(e); l != nil && components.IsColonyWorker(e, cur.colonyName()) && l.Job != "" && l.JobSetBy == "player" {
				flags["ui.job_set:"+l.Job] = true
			}
		}
	}
	flags["ui.supplies_landed"] = ev.ResourceCounts["metal"] >= tutorialSupplyMetal && ev.ResourceCounts["cloth"] >= tutorialSupplyCloth &&
		ev.ResourceCounts["wood"] >= tutorialSupplyWood && ev.ResourceCounts["stone"] >= tutorialSupplyStone
	flags["ui.cargo_mined"] = b.siteOre > base[baseSiteOre] && b.siteCrys >= 3
	// The smelt step (materials stage 3): a locker's worth of metal smelted
	// from the mined ore since the step began.
	flags["ui.metal_smelted"] = b.siteMetaHeld >= base[baseSiteMetalHeld]+b.lockerCost
	flags["ui.cargo_packed"] = b.holdMeta > base[baseHoldMetal] && b.holdMeta >= b.lockerCost && b.holdCrys > base[baseHoldCrystal]
	flags["ui.cargo_landed"] = b.siteMeta > base[baseSiteMetal]
	flags["ui.locker_added"] = ev.StructuresBuilt["storage_locker"] > base[baseSiteLockers]
	for bp := range b.carrying {
		flags["ui.carrying:"+bp] = true
	}
	if cur := b.wm.Current(); cur != nil && cur.guiManager != nil {
		open := cur.guiManager.ColonistModalVisible()
		flags["ui.colonist_panel_open"] = open
		flags["ui.colonist_panel_closed"] = !open
	}
	if cur := b.wm.Current(); cur != nil && cur.MainSettlement != nil {
		for _, t := range cur.MainSettlement.Tasks.GetTasks() {
			switch t.Action {
			case task_requests.DigAction:
				flags["ui.dig_queued"] = true
			case task_requests.MineAction:
				flags["ui.mine_queued"] = true
			case task_requests.ForageAction:
				flags["ui.forage_queued"] = true
			}
		}
	}
	if step := b.dir.Current(); step != nil && step.Target != "" && d != nil {
		if p := d.starMapPanel(); p != nil {
			if sel := p.selectedLocation(); sel != nil && sel.ID == b.targetID(step.Target) {
				flags["ui.dest_selected"] = true
			}
		}
	}
	ev.Flags = flags
	return ev
}

// targetID resolves a step's Target ("tutorial" or "next") to a location ID.
func (b *tutorialBridge) targetID(target string) string {
	if target == tutorial.AtNext {
		return b.c.Tutorial.NextLocationID
	}
	return campaign.TutorialLocationID
}

// captureCamera records the camera the "moved" latches compare against.
func (b *tutorialBridge) captureCamera(s *MainState) {
	b.camBaseSet = true
	b.camX, b.camY, b.camTileW, b.camZ = s.camera.X, s.camera.Y, s.camera.TileW, s.camera.Z
}

// onStepChanged resets the latches, captures fresh baselines and announces the
// new prompt. It runs once per advance, after any catch-up. s is the level of
// this frame, if any, so the camera baseline is this frame's view rather than
// the next frame's.
func (b *tutorialBridge) onStepChanged(s *MainState) {
	b.rescan()
	b.flags = map[string]any{}
	b.camBaseSet = false
	if s != nil && s == b.wm.Current() {
		b.captureCamera(s)
	}
	b.zLeft = false
	b.marqueeSeen = false
	b.captureBaselines()
	b.releaseClock()
	b.panel.onStepChanged()
	b.pointAtTarget()
	audio.PlayGlobal("notify")
	if s := b.dir.Current(); s != nil {
		message.PostMessage("Tutorial", b.expand(s.Title))
	}
}

// captureBaselines records the counts the "above baseline" flags compare
// against, into the saved progress.
func (b *tutorialBridge) captureBaselines() {
	base := b.c.Tutorial.Baselines
	base[baseSiteMetal] = b.siteMeta
	base[baseSiteOre] = b.siteOre
	base[baseSiteMetalHeld] = b.siteMetaHeld
	base[baseSiteCrystal] = b.siteCrys
	base[baseHoldMetal] = b.holdMeta
	base[baseHoldCrystal] = b.holdCrys
	base[baseSiteLockers] = b.scan.StructuresBuilt["storage_locker"]
}

// syncProgress copies the director's position onto the campaign and applies
// the unlock and the finish.
func (b *tutorialBridge) syncProgress() {
	t := b.c.Tutorial
	t.StepID = b.dir.StepID()
	if b.dir.NextUnlocked() {
		t.Unlock(t.NextLocationID)
	}
	if b.dir.Done() && !t.Done {
		t.Done = true
		b.ended = true
		audio.PlayGlobal("notify")
		message.PostMessage("Tutorial", "First landing complete. The galaxy is yours.")
		b.panel.showEnd(false)
	}
}

// skip is the panel's confirmed Skip: the lock lifts at once and the world is
// left exactly as it is.
func (b *tutorialBridge) skip() {
	if b.ended {
		return
	}
	b.dir.Skip()
	b.c.Tutorial.StepID = b.dir.StepID()
	b.c.Tutorial.Skipped = true
	b.ended = true
	message.PostMessage("Tutorial", "Tutorial skipped.")
	b.panel.showEnd(true)
}

// close removes the tutorial after the end panel.
func (b *tutorialBridge) close() {
	if activeTutorial == b {
		activeTutorial = nil
	}
}

// placePadIfBare gives the second planet a supply pad on first arrival when it
// has no colony container at all, so Beam Resources Down can work there.
func (b *tutorialBridge) placePadIfBare(at string) {
	t := b.c.Tutorial
	if at == tutorial.AtNext && t.PadPlaced && !t.RationsLanded {
		b.landRations()
	}
	if at != tutorial.AtNext || t.PadPlaced {
		return
	}
	cur := b.wm.Current()
	if cur == nil || cur.level == nil {
		return
	}
	if b.wm.SiteHoldEntity() != nil {
		t.PadPlaced = true // nothing to do: the site has storage of its own
		return
	}
	lx, ly, lz := b.wm.landingZone()
	x, y, z := freeLandingTile(cur.level, lx+2, ly+2, lz)
	pad, err := factory.Create("teleporter", x, y, z)
	if err != nil {
		log.Printf("tutorial: pad: %v", err)
		return
	}
	pad.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = b.wm.currentColonyName()
	components.MarkBuilt(pad, b.wm.currentColonyName()) // the player's own camp (take_apart.go)
	cur.level.AddEntity(pad)
	t.PadPlaced = true
	message.PostMessage("Tutorial", "A supply pad was set down for you: this site had no storage.")
	b.rescan()
}

// expand fills the step-text placeholders: {next} is the second destination's
// name and {tutorial} the Training Ground's.
func (b *tutorialBridge) expand(text string) string {
	next := b.c.Tutorial.NextLocationID
	if loc := b.c.Locations[next]; loc != nil && loc.Name != "" {
		next = loc.Name
	}
	tut := "Training Ground"
	if loc := b.c.Locations[campaign.TutorialLocationID]; loc != nil && loc.Name != "" {
		tut = loc.Name
	}
	return strings.NewReplacer("{next}", next, "{tutorial}", tut).Replace(text)
}

// releaseClock lets the colonists keep a day (colonist lives) once the
// tutorial reaches the workbench step, or passes it in a catch-up.
func (b *tutorialBridge) releaseClock() {
	if i := b.def.StepIndex(tutorialDayStep); i >= 0 && (b.dir.Index() >= i || b.dir.Current() == nil) {
		b.c.Tutorial.ClockHeld = false
	}
}

// placesOne reports whether the current step asks for one structure of kind
// (its highlight names hud:build_<kind>), so the build cursor should close
// after one is placed rather than stay open for more. Nil-safe.
func (b *tutorialBridge) placesOne(kind string) bool {
	if b == nil || b.ended || kind == "" {
		return false
	}
	step := b.dir.Current()
	if step == nil {
		return false
	}
	for _, h := range step.Highlight {
		if h == "hud:build_"+kind {
			return true
		}
	}
	return false
}

// statusText is the panel's button-row line for the current step: what the
// step is waiting on (warn true) or a live count toward its goal, or "".
func (b *tutorialBridge) statusText() (text string, warn bool) {
	step := b.dir.Current()
	if step == nil {
		return "", false
	}
	base := b.c.Tutorial.Baselines
	switch step.ID {
	case "haul_food":
		return fmt.Sprintf("Food in storage %d/3", min(b.scan.ResourceCounts["food"], 3)), false
	case "beam_metal":
		return fmt.Sprintf("Metal %d/%d    Cloth %d/%d    Wood %d/%d    Stone %d/%d", // DRAFT
			min(b.scan.ResourceCounts["metal"], tutorialSupplyMetal), tutorialSupplyMetal,
			min(b.scan.ResourceCounts["cloth"], tutorialSupplyCloth), tutorialSupplyCloth,
			min(b.scan.ResourceCounts["wood"], tutorialSupplyWood), tutorialSupplyWood,
			min(b.scan.ResourceCounts["stone"], tutorialSupplyStone), tutorialSupplyStone), false
	case "mine_cargo":
		metal := max(b.siteOre-base[baseSiteOre], 0)
		if metal < 1 || b.siteCrys < 3 {
			if b.jobs["miner"] == 0 {
				return "Waiting: " + nobodyIs("", "miner"), true
			}
			if b.mineOrders == 0 {
				return "Waiting: no Mine orders", true
			}
		}
		return fmt.Sprintf("New metal ore %d/1    Crystal %d/3", min(metal, 1), min(b.siteCrys, 3)), false
	case "craft":
		if !b.craftQueued {
			return "", false
		}
		if b.jobs["crafter"] == 0 {
			return "Waiting: " + nobodyIs("", "crafter"), true
		}
		return "", false
	case "research":
		if b.researchPct < 0 {
			return "", false
		}
		if b.jobs["researcher"] == 0 {
			return "Waiting: " + nobodyIs("", "researcher"), true
		}
		return fmt.Sprintf("Basic Metallurgy %d%%", b.researchPct), false
	case "smelt":
		made := max(b.siteMetaHeld-base[baseSiteMetalHeld], 0)
		if made < b.lockerCost && b.craftQueued && b.jobs["refiner"] == 0 {
			return "Waiting: " + nobodyIs("", "refiner"), true
		}
		return fmt.Sprintf("Metal smelted %d/%d", min(made, b.lockerCost), b.lockerCost), false // DRAFT
	case "salvage":
		if !b.ship().record().DriveDown() || b.sitePart {
			return "", false
		}
		if b.jobs["miner"] == 0 {
			return "Waiting: " + nobodyIs("", "miner"), true
		}
		return "", false
	case "repair_drive":
		return b.repairStatus()
	case "pack_cargo":
		metalNeed := max(b.lockerCost, base[baseHoldMetal]+1)
		crys := max(b.holdCrys-base[baseHoldCrystal], 0)
		if b.holdMeta < metalNeed && b.siteMeta < metalNeed-b.holdMeta {
			if b.jobs["refiner"] == 0 {
				return "Short of metal: make someone the Refiner", true // DRAFT
			}
			if b.siteOre == 0 && b.jobs["miner"] == 0 {
				return "Short of metal: make a Miner", true
			}
		}
		return fmt.Sprintf("Metal aboard %d/%d    Crystal %d/1", min(b.holdMeta, metalNeed), metalNeed, min(crys, 1)), false
	}
	return "", false
}

// nudgeText says where to go when the current step is live somewhere else.
func (b *tutorialBridge) nudgeText(ctx, at string) string {
	step := b.dir.Current()
	if step == nil {
		return ""
	}
	if step.At != "" && step.At != at {
		if step.At == tutorial.AtNext {
			if loc := b.c.Locations[b.c.Tutorial.NextLocationID]; loc != nil {
				return "Travel to " + loc.Name + " to continue."
			}
			return "Travel to the next destination to continue."
		}
		return "Return to the Training Ground to continue."
	}
	switch {
	case step.Context == tutorial.ContextSite:
		if ctx == tutorial.ContextShip {
			return "Open the Star Map (O), then press To Site to continue."
		}
		return "Press To Site to continue."
	case step.Context == tutorial.ContextShip:
		if ctx == tutorial.ContextSite {
			return "Open the Star Map (O), then press To Ship to continue."
		}
		return "Press To Ship (top right) to board the ship and continue."
	case strings.HasPrefix(step.Context, "dash:"):
		tab := strings.TrimPrefix(step.Context, "dash:")
		if ctx == tutorial.ContextSite || ctx == tutorial.ContextShip {
			if tab == "starmap" {
				return "Open the Star Map (O) to continue."
			}
			return "Open the Star Map (O), then the " + dashTabLabel(tab) + " tab."
		}
		return "Open the " + dashTabLabel(tab) + " tab to continue."
	}
	return ""
}

func dashTabLabel(id string) string {
	switch id {
	case "starmap":
		return "Star Map"
	case "inventory":
		return "Global Inventory"
	case "crew":
		return "Crew"
	case "quests":
		return "Quests"
	case "encyclopedia":
		return "Encyclopedia"
	}
	return id
}

// pointAtTarget makes the Star Map show the step's destination: the row is
// selected (so its details and the enabled Travel button are up) and the canvas
// is centred on the planet. Runs when a step with a target starts and whenever
// a fresh dashboard opens, since each one starts with the current location
// selected and the view fitted to the cluster.
func (b *tutorialBridge) pointAtTarget() {
	loc := b.starTarget()
	d := b.lastDash
	if loc == nil || d == nil {
		return
	}
	p := d.starMapPanel()
	if p == nil {
		return
	}
	p.selectByID(loc.ID)
	p.refreshTravelLock()
	p.centerOn(loc)
}

// openManual shows the Field Manual article for topic in the Encyclopedia: on
// the dashboard it switches tab; from a level it opens the dashboard first.
// openDashboard parks the level and Esc returns, so no new navigation is needed.
func (b *tutorialBridge) openManual(topic string) {
	if topic == "" {
		return
	}
	show := func(d *DashboardState) {
		if d == nil {
			return
		}
		d.selectTabByID("encyclopedia")
		if e := d.encyclopedia(); e != nil {
			e.selectTopic(topic)
		}
	}
	if d := b.lastDash; d != nil && strings.HasPrefix(b.lastCtx, "dash:") {
		show(d)
		return
	}
	if s := b.lastSite; s != nil && s.wm != nil {
		s.openDashboard()
		if d, ok := s.next.(*DashboardState); ok {
			show(d)
		}
	}
}

// encyclopedia returns the dashboard's Encyclopedia tab, or nil.
func (d *DashboardState) encyclopedia() *encyclopediaPanel {
	for _, t := range d.tabs {
		if p, ok := t.panel.(*encyclopediaPanel); ok {
			return p
		}
	}
	return nil
}

// starMapPanel returns the dashboard's Star Map tab, or nil.
func (d *DashboardState) starMapPanel() *starMapPanel {
	for _, t := range d.tabs {
		if p, ok := t.panel.(*starMapPanel); ok {
			return p
		}
	}
	return nil
}

// tutorialNextRations is the food the tutorial sets on the second world's
// pad (colonist lives: that world runs under the real day, and an
// unprepared site may have no food; three people, three meals each).
const tutorialNextRations = 9

// landRations puts tutorialNextRations ration packs in the second world's
// supply pad, once (saved): the last step is about building, not starving.
func (b *tutorialBridge) landRations() {
	t := b.c.Tutorial
	pad := b.wm.SiteHoldEntity()
	if pad == nil {
		return
	}
	sc := pad.GetComponent(components.Storage).(*components.StorageComponent)
	for i := 0; i < tutorialNextRations; i++ {
		if e, err := factory.Create("ration_pack", 0, 0, 0); err == nil {
			sc.AddItem(e)
		}
	}
	t.RationsLanded = true
	message.PostMessage("Tutorial", "The supply pad holds a few rations for the landing party.") // DRAFT
	b.rescan()
}

// repairStatus is the repair_drive step's line: what the repair waits on.
func (b *tutorialBridge) repairStatus() (string, bool) {
	sh := b.ship()
	switch {
	case !sh.record().DriveDown():
		return "", false
	case !sh.driveRepairOrdered():
		return "Waiting: no repair order: click the drive", true // DRAFT
	case !sh.partAboard():
		return "Waiting: the part is not aboard", true // DRAFT
	case sh.partOnDeck():
		return "Waiting: the part lies on the deck: click it to have it stored", true // DRAFT
	case sh.level() != nil && workerai.JobHolders(sh.level(), sh.name(), "labourer", nil) == 0:
		return "Waiting: " + nobodyIs("aboard", "labourer"), true
	}
	return "Fitting the part", false // DRAFT
}

// ship is the tutorial's ship: the ship in view. The guided first landing
// is for one ship (multiple_ships_plan.md, section 7).
func (b *tutorialBridge) ship() *playerShip { return b.wm.viewedShip() }
