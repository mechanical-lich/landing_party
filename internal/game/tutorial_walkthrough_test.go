package game

import (
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	hull "github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/tutorial"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// containerWith finds a colony container on the site holding at least qty of bp.
func containerWith(ms *MainState, bp string, qty int) *ecs.Entity {
	for _, ents := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range ents {
			if e == nil || !e.HasComponent(components.Storage) {
				continue
			}
			sc := e.GetComponent(components.Storage).(*components.StorageComponent)
			if sc.OwnedBy == ms.colonyName() && sc.CountResource(bp) >= qty {
				return e
			}
		}
	}
	return nil
}

// The whole tutorial, driven through the real game methods and the worker AI,
// from StartNewExpedition to the handoff: the director reaches the end, both
// jumps charge fuel, the cargo goes up, survives the jump and lands. The
// jumps are made asleep, as the tutorial teaches.
func TestTutorialWalkthrough(t *testing.T) { walkTutorial(t, false) }

// The tutorial can still be finished by a player who ignores the warning:
// three woken before the first jump and taken through it awake, one of them
// coming back unable to bear the pods (FTL plan: the warning is the
// player's to heed). All to pods goes on without them, and the second
// landing wakes whoever it takes to make three.
func TestTutorialWalkthroughAwakeHop(t *testing.T) { walkTutorial(t, true) }

// walkTutorial walks the tutorial; awake makes the first jump with three
// awake and marks one of them "Can't bear the pods" on arrival.
func walkTutorial(t *testing.T, awake bool) {
	builds, recipes := useRealCosts(t)
	noWakeOnSeed(t) // the walkthrough wakes its crew itself (wake_crew)
	openingOn(t)    // and opens damaged (expedition plan, stage 0)
	w := newTutorialWorld(t, 11)
	c, wm, b := w.c, w.wm, w.b
	startID := c.StartID
	if w.stepID() != "sleepers" {
		t.Fatalf("starts at %s", w.stepID())
	}
	fuel := holdCount(wm, "fuel")
	if fuel != campaign.GenerationConfig().StartFuel || holdCount(wm, "metal") != tutorialHoldMetal || runShip(c).PatchKits != 1 {
		t.Fatalf("hold: fuel %d metal %d, patch kits %d", fuel, holdCount(wm, "metal"), runShip(c).PatchKits)
	}
	if len(soleShip(wm).colonists()) != 0 || !c.Tutorial.ClockHeld {
		t.Fatalf("start: %d awake, clock held %v", len(soleShip(wm).colonists()), c.Tutorial.ClockHeld)
	}
	if !runShip(c).DriveDown() || runShip(c).Opening.PartAt != campaign.TutorialLocationID {
		t.Fatalf("opening: %+v", runShip(c).Opening)
	}

	// 1 sleepers (colonist lives): aboard, nobody awake; a pod is framed;
	// opening its inspector passes the step.
	ship, err := wm.EnterShip()
	if err != nil {
		t.Fatal(err)
	}
	w.b.step(tutorial.ContextShip, ship, nil)
	if hl := w.b.highlightTargets(); len(hl) == 0 {
		t.Fatal("no pod framed at the sleepers step")
	}
	ship.openInspector(firstSleeperPod(t, wm))
	for i := 0; i < tutorialScanEvery+5 && w.stepID() == "sleepers"; i++ {
		w.b.step(tutorial.ContextShip, ship, nil)
	}
	if w.stepID() != "drive" {
		t.Fatalf("after inspecting a pod: %s", w.stepID())
	}
	ship.inspector.Close()

	// drive (the damaged opening): the drive is framed; clicking it orders
	// its repair, which passes the step (the order waits for the part).
	w.b.step(tutorial.ContextShip, ship, nil)
	if _, ok := w.b.shipDriveHighlight(); !ok {
		t.Fatal("the drive is not framed")
	}
	ship.addRepairTask(soleShip(wm).drive())
	for i := 0; i < tutorialScanEvery+5 && w.stepID() == "drive"; i++ {
		w.b.step(tutorial.ContextShip, ship, nil)
	}
	if w.stepID() != "patch" {
		t.Fatalf("after ordering the repair: %s", w.stepID())
	}

	// patch (hull breach stage 1): one breach tile in the engine room,
	// framed; ordering its Patch passes the step (the order waits for
	// someone awake).
	breaches := soleShip(wm).breaches()
	if len(breaches) != 1 {
		t.Fatalf("%d breach tiles aboard, want 1", len(breaches))
	}
	camX, camY := ship.camera.X, ship.camera.Y
	ship.camera.X, ship.camera.Y = breaches[0][0]-4, breaches[0][1]-4
	w.b.step(tutorial.ContextShip, ship, nil)
	if _, ok := w.b.shipBreachHighlight(); !ok {
		t.Fatal("the breach is not framed")
	}
	ship.camera.X, ship.camera.Y = camX, camY
	if !orderPatch(ship.MainSettlement, ship.level, breaches[0][0], breaches[0][1], breaches[0][2], runShip(wm.Campaign)) {
		t.Fatal("no Patch ordered")
	}
	for i := 0; i < tutorialScanEvery+5 && w.stepID() == "patch"; i++ {
		w.b.step(tutorial.ContextShip, ship, nil)
	}
	if w.stepID() != "to_bridge" {
		t.Fatalf("after ordering the patch: %s", w.stepID())
	}
	if awake {
		// Against the tutorial's advice: three woken before the jump.
		wakeCrew(t, wm, 3)
	}

	// 3 to_bridge: the Dashboard button is framed; the Star Map passes it.
	if hl := w.b.highlightTargets(); len(hl) == 0 {
		t.Error("the Dashboard button is not framed")
	}
	w.dash("starmap", "to_bridge")

	// 1 choose_planet: the first dashboard frame points the Star Map at the
	// Training Ground: row selected, Travel enabled, marker on that planet and
	// Travel Here highlighted with it. The step waits for the jump itself, so
	// the auto-selection cannot pass it before the prompt is read.
	p := w.d.starMapPanel()
	w.dashStays("starmap", "choose_planet")
	if sel := p.selectedLocation(); sel == nil || sel.ID != campaign.TutorialLocationID {
		t.Fatalf("step 1 selected %v, want the Training Ground", sel)
	}
	if tgt := b.starTarget(); tgt == nil || tgt.ID != campaign.TutorialLocationID {
		t.Fatalf("step 1 marker on %v, want the Training Ground", tgt)
	}
	assertTravelAndRing(t, b, p)
	if !p.travelBtn.IsEnabled() || p.travelBtn.Text != "Travel Here" {
		t.Fatalf("Travel button at step 1: enabled=%v text=%q", p.travelBtn.IsEnabled(), p.travelBtn.Text)
	}
	if p.camX != w.c.Locations[campaign.TutorialLocationID].X {
		t.Errorf("canvas not centred on the Training Ground: camX %v", p.camX)
	}
	// A locked row says so on the button and the status line.
	p.selectByID(startID)
	p.selectByID("home")
	p.refreshTravelLock()
	if p.travelBtn.IsEnabled() || p.travelBtn.Text != "Travel locked" || !strings.Contains(p.status, "Training Ground") {
		t.Fatalf("locked Home: enabled=%v text=%q status=%q", p.travelBtn.IsEnabled(), p.travelBtn.Text, p.status)
	}
	w.dashStays("starmap", "choose_planet")
	cost := c.Plan(runShip(c), campaign.TutorialLocationID, campaign.ModeRegular).Fuel
	p.selectByID(campaign.TutorialLocationID)
	p.refreshTravelLock()
	if !p.travelBtn.IsEnabled() {
		t.Fatal("Travel to the Training Ground is locked")
	}
	// Travel Here offers both modes; with the drive down FTL is refused
	// and regular speed goes. Asleep, the journey runs by itself; with
	// three awake it is played (regular speed is safe awake), and they eat.
	p.travel()
	if !p.travelOpen || p.tmFTLBtn.IsEnabled() || !strings.Contains(p.tmAwake.Text, "drive is down") {
		t.Fatalf("travel modal open %v, FTL enabled %v, line %q", p.travelOpen, p.tmFTLBtn.IsEnabled(), p.tmAwake.Text)
	}
	p.travelFTL() // refused: the drive is down
	if wm.AnyInTransit() {
		t.Fatal("an FTL hop with the drive down")
	}
	p.travel()
	p.travelRegular()
	if !wm.AnyInTransit() || runShip(c).Transit.Mode != campaign.ModeRegular {
		t.Fatalf("not under way at regular speed: %s", p.status)
	}
	if !awake && !wm.AutoForward() {
		t.Fatal("the asleep first journey did not run by itself")
	}
	for i, n := 0, runShip(c).Transit.Ticks+history.TicksPerDay; wm.AnyInTransit() && i < n; i++ {
		wm.TickBackground(nil)
	}
	if awake {
		for _, e := range soleShip(wm).colonists() {
			if e.HasComponent(rlcomponents.Dead) {
				t.Fatalf("%s died on the regular-speed journey", colonistName(e))
			}
		}
		t.Logf("three awake through the first journey: %d rations, %d algae, %d fruit left", holdCount(wm, "ration_pack"), holdCount(wm, "algae"), holdCount(wm, "fruit"))
	}
	if runShip(c).LocationID != campaign.TutorialLocationID {
		t.Fatalf("travel failed: %s (%s)", runShip(c).LocationID, p.status)
	}
	if got := holdCount(wm, "fuel"); got != fuel-cost {
		t.Errorf("fuel after the first journey = %d, want %d", got, fuel-cost)
	}
	fuel -= cost
	w.dash("starmap", "choose_planet")

	// wake_crew: aboard in orbit, a pod is framed, its inspector's Wake is
	// framed, three are woken (the awake run has its three already).
	if w.stepID() != "wake_crew" && !(awake && (w.stepID() == "vat" || w.stepID() == "beam_party")) {
		t.Fatalf("after the first jump: %s", w.stepID())
	}
	if !awake {
		ship, err := wm.EnterShip()
		if err != nil {
			t.Fatal(err)
		}
		w.b.step(tutorial.ContextShip, ship, nil)
		if _, ok := w.b.shipPodHighlight(); !ok {
			t.Fatal("no pod framed aboard")
		}
		for i := 0; i < 3; i++ {
			pod := firstSleeperPod(t, wm)
			ship.openInspector(pod)
			w.b.step(tutorial.ContextShip, ship, nil)
			if _, ok := w.b.inspectWakeHighlight(); !ok {
				t.Fatal("the inspector's Wake is not framed")
			}
			ship.inspector.onWake(pod)
			ship.inspector.Close()
			if i < 2 {
				w.b.step(tutorial.ContextShip, ship, nil)
				if w.stepID() != "wake_crew" {
					t.Fatalf("wake_crew passed with %d awake", i+1)
				}
			}
		}
		for i := 0; i < tutorialScanEvery+15 && w.stepID() == "wake_crew"; i++ {
			w.b.step(tutorial.ContextShip, ship, nil)
		}
	} else if w.stepID() == "wake_crew" {
		w.dash("starmap", "wake_crew")
	}
	if w.stepID() != "vat" {
		t.Fatalf("after waking three: %s", w.stepID())
	}

	// vat: aboard, the algae vat is framed; its inspector passes the step.
	{
		ship, err := wm.EnterShip()
		if err != nil {
			t.Fatal(err)
		}
		w.b.step(tutorial.ContextShip, ship, nil)
		if _, ok := w.b.shipVatHighlight(); !ok {
			t.Fatal("no vat framed aboard")
		}
		vats := workerai.Vats(ship.level)
		if len(vats) == 0 {
			t.Fatal("no vat aboard")
		}
		ship.openInspector(vats[0])
		w.b.step(tutorial.ContextShip, ship, nil)
		ship.inspector.Close()
		w.b.step(tutorial.ContextShip, ship, nil)
	}

	// patched (ship stations 2b): the landing waits for the breach to be
	// patched (it may be already, by a crew awake through the hop). A
	// Labourer awake aboard suits up at the rack and patches it, once their
	// sleeping hours are over.
	if w.stepID() == "patched" {
		ship, err := wm.EnterShip()
		if err != nil {
			t.Fatal(err)
		}
		w.b.step(tutorial.ContextShip, ship, nil)
		if _, ok := w.b.shipBreachHighlight(); !ok && len(soleShip(wm).breaches()) > 0 {
			ship.camera.X, ship.camera.Y = soleShip(wm).breaches()[0][0]-4, soleShip(wm).breaches()[0][1]-4
			w.b.step(tutorial.ContextShip, ship, nil)
			if _, ok := w.b.shipBreachHighlight(); !ok {
				t.Fatal("the breach is not framed")
			}
		}
		labourer := false
		for _, e := range soleShip(wm).colonists() {
			if l := components.LifeOf(e); l != nil && l.Job == "labourer" {
				labourer = true
			}
		}
		if !labourer {
			workerai.SetJob(soleShip(wm).colonists()[0], "labourer")
		}
		tick := tickClock(t)
		for i := 0; i < 20000 && (len(soleShip(wm).breaches()) > 0 || workerai.SuitsWorn(soleShip(wm).level(), soleShip(wm).name()) > 0); i++ {
			tick()
			wm.TickBackground(nil)
		}
		if n := len(soleShip(wm).breaches()); n > 0 {
			t.Fatalf("the breach not patched in 20000 ticks: %s", taskWaitingOf(wm))
		}
		for i := 0; i < tutorialScanEvery+5 && w.stepID() == "patched"; i++ {
			w.b.step(tutorial.ContextShip, ship, nil)
		}
	}
	if w.stepID() != "beam_party" {
		t.Fatalf("after the vat and the patch: %s", w.stepID())
	}

	// 5 beam_party: all three land (decision 2).
	crew := soleShip(wm).colonists()
	if err := wm.BeamDown(crew[0]); err != nil {
		t.Fatal(err)
	}
	w.dashStays("starmap", "beam_party")
	if err := wm.BeamDown(crew[1]); err != nil {
		t.Fatal(err)
	}
	w.dashStays("starmap", "beam_party")
	if err := wm.BeamDown(crew[2]); err != nil {
		t.Fatal(err)
	}
	w.dash("starmap", "beam_party")

	// 3 to_site
	w.enterSite()
	site := w.site
	w.siteFrames(1)
	if w.stepID() != "camera" {
		t.Fatalf("after To Site: %s", w.stepID())
	}

	// 4 camera, 5 z_levels, 6 pause, 7 select
	site.camera.X += 4
	w.siteFrames(1)
	if w.stepID() != "z_levels" {
		t.Fatalf("after a pan: %s", w.stepID())
	}
	site.camera.Z--
	w.siteFrames(1)
	if w.stepID() != "z_levels" {
		t.Fatalf("z step passed before returning: %s", w.stepID())
	}
	site.camera.Z++
	w.siteFrames(1)
	if w.stepID() != "pause" {
		t.Fatalf("after Q then E: %s", w.stepID())
	}
	site.Paused = true
	w.siteFrames(1)
	site.Paused = false
	if w.stepID() != "select" {
		t.Fatalf("after a pause: %s", w.stepID())
	}
	workers := colonyWorkers(site)
	if len(workers) != 3 {
		t.Fatalf("%d colonists on the surface", len(workers))
	}
	// Selecting is not enough; the step waits for the panel itself.
	site.selectedEntity = workers[0]
	w.siteFrames(1)
	site.selectedEntity = nil
	if w.stepID() != "select" {
		t.Fatalf("select passed with no panel open: %s", w.stepID())
	}
	site.guiManager.ShowColonistModal(workers[0], nil)
	w.siteFrames(2)
	if w.stepID() != "close_colonist" {
		t.Fatalf("after opening the colonist panel: %s", w.stepID())
	}

	// 8 close_colonist: the food prompt and its box wait until the panel is shut.
	site.guiManager.CloseModal("colonistModal")
	w.siteFrames(1)
	if w.stepID() != "haul_food" {
		t.Fatalf("after closing the colonist panel: %s", w.stepID())
	}

	// 9 haul_food: click six rations (three must be in storage at once; a
	// crew landing hungry, awake through the first journey, eats some as
	// they come in, as a player would see and click more of the sixteen).
	queued := 0
	for _, e := range site.level.Entities {
		if e.Blueprint != "ration_pack" || queued >= 6 {
			continue
		}
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		site.MainSettlement.Tasks.AddTask(&task.Task{
			Action: task_requests.RetrieveAction, Data: task_requests.RetrieveRequest{Item: e},
			X: pc.GetX(), Y: pc.GetY(), Z: pc.GetZ(), Escalated: true,
		})
		queued++
	}
	t.Logf("haul_food took %d ticks", w.tickUntilStep("haul_food", 6000))

	// 10 beam_metal, from the ship: the Global Inventory needs research nobody
	// has yet.
	if !config.Global().UnlockAllResearch && c.HasTech(techGlobalInvCurrent) {
		t.Fatal("a new expedition already has the Global Inventory")
	}
	// The cloth for the craft step (materials stage 2), and the wood for the
	// bed and table (materials stage 1), come down with the metal.
	if err := wm.BeamResourceDown("cloth", tutorialSupplyCloth); err != nil {
		t.Fatal(err)
	}
	if err := wm.BeamResourceDown("wood", tutorialSupplyWood); err != nil {
		t.Fatal(err)
	}
	// The stone for the smelt step's smelter (materials stage 3).
	if err := wm.BeamResourceDown("stone", tutorialSupplyStone); err != nil {
		t.Fatal(err)
	}
	w.beamFromShip("beam_metal", "metal", tutorialHoldMetal)
	// The breach's Patch brought its own metal: none of the hold's is left.
	if holdCount(wm, "metal") != 0 {
		t.Fatalf("hold still has %d metal (%d breaches)", holdCount(wm, "metal"), len(soleShip(wm).breaches()))
	}
	w.enterSite()

	// 11 build_locker
	sx, sy := site.MainSettlement.CenterX, site.MainSettlement.CenterY
	w.queueBuild("storage_locker", sx, sy-2, builds)
	t.Logf("build_locker took %d ticks", w.tickUntilStep("build_locker", 6000))

	// 12 dig: a marquee cycle.
	site.CursorMode = gui.CursorModeDig
	site.marqueeActive = true
	w.siteFrames(1)
	site.marqueeActive = false
	w.siteFrames(1)
	if w.stepID() != "set_job" {
		t.Fatalf("after a dig marquee: %s", w.stepID())
	}

	// set_job (colonist lives): open a colonist's panel, the Miner button is
	// framed, choose it; the step passes on a job set by the player.
	miner := colonyWorkers(site)[0]
	site.openColonistModal(miner)
	w.siteFrames(1)
	if hl := w.b.highlightTargets(); len(hl) == 0 {
		t.Fatal("the Miner button is not framed over the open panel")
	}
	site.onUnitAction(miner, "job:miner")
	site.guiManager.CloseModal("colonistModal")
	w.siteFrames(tutorialScanEvery + 2)
	if w.stepID() != "mine_cargo" {
		t.Fatalf("after making a miner: %s", w.stepID())
	}

	// 13 mine_cargo: ore and crystal from the west face.
	// Only the two face tiles reachable from open ground: interior orders put
	// both workers into a one-tile corridor, where they can block each other for
	// thousands of ticks (existing worker behaviour, not the tutorial's).
	for _, p := range [][2]int{{sx + 5, sy}, {sx + 5, sy + 1}} {
		if !site.addMineTask(p[0], p[1]) {
			t.Fatalf("mine order refused at %v", p)
		}
	}
	t.Logf("mine_cargo took %d ticks", w.tickUntilStep("mine_cargo", 20000))
	// Let the miners pull enough ore for the smelt step and the next world's
	// locker (materials stage 3: the bench, lab and research are paid in the
	// metal beamed down), then cancel the rest of
	// the mining (the player's Cancel Task order): a deposit holds up to 100
	// units, each a hauling trip, and closest-first task picking would keep both
	// workers on the pile for the rest of the run.
	ticks := 0
	for ; ticks < 20000 && (b.siteOre < 2*b.lockerCost || b.siteCrys < 5); ticks++ {
		w.tickUntilStepOnce()
	}
	t.Logf("mined enough after %d more ticks: site ore %d crystal %d", ticks, b.siteOre, b.siteCrys)
	for _, tk := range site.MainSettlement.Tasks.GetTasks() {
		if tk.Action == task_requests.MineAction {
			tk.Complete()
			site.MainSettlement.Tasks.RemoveTask(tk)
		}
	}
	for _, e := range colonyWorkers(site) {
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.CurrentTask != nil && wc.CurrentTask.Action == task_requests.MineAction {
			wc.CurrentTask = nil
		}
	}

	// salvage (the damaged opening): the wreck is framed; a click orders it
	// cleared; the Miner frees the part and carries it.
	if w.stepID() != "salvage" {
		t.Fatalf("after mining: %s", w.stepID())
	}
	var wreck *ecs.Entity
	for _, e := range site.level.Entities {
		if e != nil && e.Blueprint == campaign.DriveWreckBlueprint {
			wreck = e
		}
	}
	if wreck == nil {
		for _, e := range site.level.StaticEntities {
			if e != nil && e.Blueprint == campaign.DriveWreckBlueprint {
				wreck = e
			}
		}
	}
	if wreck == nil {
		t.Fatal("no wreck on the Training Ground")
	}
	wpc := wreck.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !site.addMineTask(wpc.GetX(), wpc.GetY()) {
		t.Fatal("the wreck's clear order was refused")
	}
	t.Logf("salvage took %d ticks", w.tickUntilStep("salvage", 20000))

	// 14 storage: open a locker's inspector.
	locker := containerWith(site, "", 0)
	site.storageInspector.Open(locker)
	w.siteFrames(1)
	site.storageInspector.Visible = false
	w.siteFrames(1)
	if w.stepID() != "needs" {
		t.Fatalf("after opening the inspector: %s", w.stepID())
	}

	// needs, meal (a dining table), workbench (the clock released as it
	// starts).
	w.queueBuild("bed", sx-2, sy-2, builds)
	t.Logf("needs took %d ticks", w.tickUntilStep("needs", 20000))
	if !c.Tutorial.ClockHeld {
		t.Fatal("the clock was released before the workbench step")
	}
	w.queueBuild("dining_table", sx-2, sy+2, builds)
	t.Logf("meal took %d ticks", w.tickUntilStep("meal", 20000))
	if w.stepID() != "workbench" || c.Tutorial.ClockHeld {
		t.Fatalf("at %s, clock held %v", w.stepID(), c.Tutorial.ClockHeld)
	}
	w.queueBuild("basic_workbench", sx+2, sy-2, builds)
	t.Logf("workbench took %d ticks", w.tickUntilStep("workbench", 20000))

	// 17 craft: a sleeping bag from the cloth beamed down with the metal.
	var bench *ecs.Entity
	for _, ents := range [][]*ecs.Entity{site.level.Entities, site.level.StaticEntities} {
		for _, e := range ents {
			if e != nil && e.Blueprint == "basic_workbench" {
				bench = e
			}
		}
	}
	if bench == nil {
		t.Fatal("no workbench on site")
	}
	bpc := bench.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	site.MainSettlement.Tasks.AddTask(&task.Task{
		Action: task_requests.CraftAction, X: bpc.GetX(), Y: bpc.GetY(), Z: bpc.GetZ(),
		Data: task_requests.CraftRequest{RecipeID: "sleeping_bag", WorkbenchX: bpc.GetX(), WorkbenchY: bpc.GetY(), WorkbenchZ: bpc.GetZ(), Required: recipes["sleeping_bag"].BuildTime},
	})
	// Work waits for its worker: the labourers are busy hauling and the
	// miner keeps the job the player gave; the player makes the miner the
	// Crafter, as the step says.
	site.onUnitAction(miner, "job:crafter")
	t.Logf("craft took %d ticks", w.tickUntilStep("craft", 20000))

	// 18 research: lab, then Basic Metallurgy.
	if w.siteStock()["crystal"] < builds["research_lab"].Cost["crystal"] {
		if err := wm.BeamResourceDown("crystal", 5); err != nil {
			t.Fatal(err)
		}
	}
	w.queueBuild("research_lab", sx, sy+3, builds)
	ticks = 0
	for ; ticks < 20000 && countStatic(site, "research_lab") == 0; ticks++ {
		w.tickUntilStepOnce()
	}
	var lab *ecs.Entity
	for _, ents := range [][]*ecs.Entity{site.level.Entities, site.level.StaticEntities} {
		for _, e := range ents {
			if e != nil && e.Blueprint == "research_lab" {
				lab = e
			}
		}
	}
	if lab == nil {
		t.Fatalf("lab not built in %d ticks (stock %v) %s", ticks, w.siteStock(), w.crewReport())
	}
	site.onUnitAction(miner, "job:researcher") // and then the Researcher
	lpc := lab.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	site.MainSettlement.Tasks.AddTask(&task.Task{
		Action: task_requests.ResearchAction, X: lpc.GetX(), Y: lpc.GetY(), Z: lpc.GetZ(),
		Data: &task_requests.ResearchRequest{TechKey: "basic_metallurgy", Building: "research_lab", Required: 100},
	})
	t.Logf("research took %d ticks", w.tickUntilStep("research", 20000))
	if !c.HasTech("basic_metallurgy") {
		t.Error("tech not recorded on the campaign")
	}

	// smelt (materials stage 3): a smelter of the stone beamed down, the
	// miner made the Refiner, Smelt Metal queued.
	if w.stepID() != "smelt" {
		t.Fatalf("after research: %s", w.stepID())
	}
	w.queueBuild("smelter", sx+3, sy+3, builds)
	ticks = 0
	for ; ticks < 20000 && countStatic(site, "smelter") == 0; ticks++ {
		w.tickUntilStepOnce()
	}
	var smelter *ecs.Entity
	for _, ents := range [][]*ecs.Entity{site.level.Entities, site.level.StaticEntities} {
		for _, e := range ents {
			if e != nil && e.Blueprint == "smelter" {
				smelter = e
			}
		}
	}
	if smelter == nil {
		t.Fatalf("smelter not built in %d ticks (stock %v) %s", ticks, w.siteStock(), w.crewReport())
	}
	site.onUnitAction(miner, "job:refiner")
	spc := smelter.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	for i := 0; i < 2; i++ {
		site.MainSettlement.Tasks.AddTask(&task.Task{
			Action: task_requests.CraftAction, X: spc.GetX(), Y: spc.GetY(), Z: spc.GetZ(),
			Data: task_requests.CraftRequest{RecipeID: "smelt_metal", WorkbenchX: spc.GetX(), WorkbenchY: spc.GetY(), WorkbenchZ: spc.GetZ(), Required: recipes["smelt_metal"].BuildTime},
		})
	}
	t.Logf("smelt took %d ticks", w.tickUntilStep("smelt", 20000))

	// 19 pack_cargo: metal and crystal up, once the smelted metal is in a
	// container.
	ticks = 0
	for ; ticks < 20000 && (containerWith(site, "metal", b.lockerCost) == nil || containerWith(site, "crystal", 1) == nil); ticks++ {
		w.tickUntilStepOnce()
	}
	t.Logf("cargo in storage after %d more ticks", ticks)
	src := containerWith(site, "metal", b.lockerCost)
	if src == nil {
		t.Fatalf("no container with %d metal: %v %s", b.lockerCost, w.siteStock(), w.crewReport())
	}
	if err := wm.BeamResourceUpFrom(src, "metal", b.lockerCost); err != nil {
		t.Fatal(err)
	}
	w.siteFrames(tutorialScanEvery + 2)
	if w.stepID() != "pack_cargo" {
		t.Fatalf("pack_cargo passed without crystal: %s", w.stepID())
	}
	cs := containerWith(site, "crystal", 1)
	if err := wm.BeamResourceUpFrom(cs, "crystal", 1); err != nil {
		t.Fatal(err)
	}
	w.siteFrames(tutorialScanEvery + 2)
	if w.stepID() != "part_up" {
		t.Fatalf("after packing: %s (hold metal %d crystal %d)", w.stepID(), holdCount(wm, "metal"), holdCount(wm, "crystal"))
	}
	packedMetal, packedCrystal := holdCount(wm, "metal"), holdCount(wm, "crystal")

	// part_up (the damaged opening): the part, in a container by now or in
	// its finder's hands, goes up.
	ticks = 0
	for ; ticks < 6000 && containerWith(site, campaign.DrivePartItem, 1) == nil; ticks++ {
		w.tickUntilStepOnce()
	}
	if src := containerWith(site, campaign.DrivePartItem, 1); src != nil {
		if err := wm.BeamResourceUpFrom(src, campaign.DrivePartItem, 1); err != nil {
			t.Fatal(err)
		}
	} else {
		t.Logf("the part is still carried after %d ticks: it goes up with its carrier", ticks)
		for _, e := range wm.PlanetColonists() {
			if carries(e, campaign.DrivePartItem) {
				if err := wm.BeamUp(e); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	w.siteFrames(tutorialScanEvery + 2)
	if w.stepID() != "crew_up" {
		t.Fatalf("after the part went up: %s (aboard %v)", w.stepID(), soleShip(wm).partAboard())
	}

	// 20 crew_up
	for _, e := range wm.PlanetColonists() {
		if err := wm.BeamUp(e); err != nil {
			t.Fatal(err)
		}
	}
	w.dash("starmap", "crew_up")

	// repair_drive (the damaged opening): the repair ordered at the start
	// is a Labourer's work; the three hold jobs the player gave, so the
	// status line says so until one is made a Labourer, who fits the part.
	if w.stepID() != "repair_drive" {
		t.Fatalf("after crew up: %s", w.stepID())
	}
	{
		ship, err := wm.EnterShip()
		if err != nil {
			t.Fatal(err)
		}
		w.b.step(tutorial.ContextShip, ship, nil)
		if txt, warn := w.b.statusText(); warn {
			t.Logf("repair waits: %s", txt)
			labourer := false
			for _, e := range soleShip(wm).colonists() {
				if l := components.LifeOf(e); l != nil && l.Job == "labourer" {
					labourer = true
				}
			}
			if !labourer {
				workerai.SetJob(soleShip(wm).colonists()[0], "labourer")
			}
		}
		tick := tickClock(t)
		for i := 0; i < 30000 && runShip(c).DriveDown(); i++ {
			tick()
			wm.TickBackground(nil)
		}
		if runShip(c).DriveDown() {
			var why []string
			for _, e := range soleShip(wm).colonists() {
				l := components.LifeOf(e)
				task := "none"
				if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.CurrentTask != nil {
					task = string(wc.CurrentTask.Action)
				}
				if l != nil {
					why = append(why, colonistName(e)+":"+l.Job+":"+task)
				} else {
					why = append(why, colonistName(e)+":nolife:"+task)
				}
			}
			txt, _ := w.b.statusText()
			t.Fatalf("the drive was not repaired: aboard %v, part aboard %v, ordered %v, status %q", why, soleShip(wm).partAboard(), soleShip(wm).driveRepairOrdered(), txt)
		}
		for i := 0; i < tutorialScanEvery+5 && w.stepID() == "repair_drive"; i++ {
			w.b.step(tutorial.ContextShip, ship, nil)
		}
	}
	if awake {
		// What an awake FTL hop can leave, which before the damaged opening
		// the first hop could (now the first FTL hop is the second jump,
		// after the repair): one of them marked, a thing aboard, a robot
		// turned.
		lives.Mark(soleShip(wm).colonists()[0], "pod_dread")
		wm.haunt(soleShip(wm), rand.New(rand.NewSource(3)))
		hx, hy, hz := hull.HullCenter()
		x, y, z := freeLandingTile(soleShip(wm).level(), hx, hy, hz)
		robot, err := factory.Create("hauler_robot", x, y, z)
		if err != nil {
			t.Fatal(err)
		}
		tagColonistSettlement(robot, soleShip(wm).name())
		soleShip(wm).level().AddEntity(robot)
		wm.robotOutcome(robot, outcomeTurned)
		if len(soleShip(wm).foundAboard()) != 1 || len(soleShip(wm).robotsAboard()) != 1 {
			t.Fatal("the haunt or the robot did not take")
		}
	}
	// All to pods before the second hop (FTL plan, design 7).
	if w.stepID() != "all_to_pods" {
		t.Fatalf("after the repair: %s", w.stepID())
	}
	stay := 0 // who will not or cannot go (the awake run's marked one, its robot)
	for _, e := range soleShip(wm).colonists() {
		if !wm.canSleep(e) {
			stay++
		}
	}
	if awake && stay != 2 {
		t.Fatalf("%d aboard cannot go into a pod, want 2", stay)
	}
	p.allToPods()
	for i := 0; i < 3000 && len(soleShip(wm).colonists()) > stay; i++ {
		wm.TickBackground(nil)
	}
	if len(soleShip(wm).colonists()) != stay {
		t.Fatalf("%d still awake after All to pods, %d will not go", len(soleShip(wm).colonists()), stay)
	}
	w.dash("starmap", "all_to_pods")
	if w.stepID() != "next_jump" || !c.Tutorial.IsUnlocked(startID) {
		t.Fatalf("after crew up: %s unlocked=%v", w.stepID(), c.Tutorial.Unlocked)
	}
	// Step 21 points at the one unlocked destination.
	if sel := p.selectedLocation(); sel == nil || sel.ID != startID {
		t.Fatalf("step 21 selected %v, want %s", sel, startID)
	}
	if tgt := b.starTarget(); tgt == nil || tgt.ID != startID {
		t.Fatalf("step 21 marker on %v, want %s", tgt, startID)
	}
	assertTravelAndRing(t, b, p)
	if !p.travelBtn.IsEnabled() {
		t.Fatalf("Travel to %s disabled at step 21: %s", startID, p.travelLock)
	}
	if !strings.Contains(b.expand(b.dir.Current().Text), c.Locations[startID].Name) {
		t.Errorf("step 21 text does not name the destination: %q", b.expand(b.dir.Current().Text))
	}
	if c.TutorialTravelLock(runShip(c), "home") == "" {
		t.Error("Home unlocked too early")
	}

	// 21 next_jump
	cost = c.FuelCost(runShip(c), startID)
	p.selectByID(startID)
	p.refreshTravelLock()
	if !p.travelBtn.IsEnabled() {
		t.Fatalf("Travel to the start system locked: %s", p.travelLock)
	}
	p.travel()
	p.travelFTL() // everyone asleep: no warning, and the hop runs by itself
	if awake {
		p.travelFTL() // the marked one is awake: the warning, and jump anyway
	}
	if !awake && !wm.AutoForward() {
		t.Fatal("the asleep hop did not run by itself")
	}
	for i, n := 0, runShip(c).Transit.Ticks+history.TicksPerDay; wm.AnyInTransit() && i < n; i++ {
		wm.TickBackground(nil)
	}
	if runShip(c).LocationID != startID {
		t.Fatalf("second jump failed: %s", p.status)
	}
	if got := holdCount(wm, "fuel"); got != fuel-cost {
		t.Errorf("fuel after the second jump = %d, want %d", got, fuel-cost)
	}
	// Nothing lost (one awake may stow an ore they carried on the way): the
	// breach's Patch brought its own metal (Campaign.PatchKits) and took
	// none of the packed (day length plan, after the owner's review).
	if holdCount(wm, "metal") < packedMetal || holdCount(wm, "crystal") < packedCrystal {
		t.Errorf("cargo did not survive the jump: metal %d want %d, crystal %d want %d", holdCount(wm, "metal"), packedMetal, holdCount(wm, "crystal"), packedCrystal)
	}
	w.dash("starmap", "next_jump")

	// wake_again: the three come out of their pods as they were.
	if w.stepID() != "wake_again" {
		t.Fatalf("after the second jump: %s", w.stepID())
	}
	// Whoever went back in comes out as they were; anyone still awake
	// counts toward the three.
	for _, pod := range soleShip(wm).pods() {
		if sp := components.StasisPodOf(pod); sp.Sleeper != nil && len(sp.Body) > 0 && len(soleShip(wm).colonists()) < 3 {
			if _, err := wm.WakeSleeper(pod); err != nil {
				t.Fatal(err)
			}
		}
	}
	if n := len(soleShip(wm).colonists()); n < 3 {
		wakeCrew(t, wm, 3-n)
	}
	for i := 0; i < tutorialScanEvery+15 && w.stepID() == "wake_again"; i++ {
		w.b.step(tutorial.ContextShip, soleShip(wm).ms, nil)
	}
	if w.stepID() != "land_again" {
		t.Fatalf("after waking the three: %s (%d awake)", w.stepID(), len(soleShip(wm).colonists()))
	}

	// 22 land_again: all three.
	crew = soleShip(wm).colonists()
	for i := 0; i < 3; i++ {
		if err := wm.BeamDown(crew[i]); err != nil {
			t.Fatal(err)
		}
	}
	w.dash("starmap", "land_again")

	// 23 land_cargo. The generated start's own containers can sit anywhere
	// (its plaza is a random roll and can land on the map edge, with the
	// scripted locker off-map), so make the site bare: the bridge then sets its
	// pad down beside the landing zone, where the beamed metal is reachable.
	next := wm.Current()
	for _, ents := range [][]*ecs.Entity{next.level.Entities, next.level.StaticEntities} {
		for _, e := range append([]*ecs.Entity(nil), ents...) {
			if e != nil && e.HasComponent(components.Storage) &&
				e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy == next.colonyName() {
				next.level.RemoveEntity(e)
			}
		}
	}
	w.c.Tutorial.PadPlaced = false
	b.step("dash:starmap", nil, w.d)
	if !w.c.Tutorial.PadPlaced || wm.SiteHoldEntity() == nil {
		t.Fatal("bare second planet did not get a pad")
	}
	if !w.c.Tutorial.RationsLanded {
		t.Error("the second world's pad got no rations")
	}
	w.beamFromShip("land_cargo", "metal", b.lockerCost)
	if w.stepID() != "first_build" {
		t.Fatalf("after landing cargo: %s", w.stepID())
	}

	// 24 first_build
	w.enterSite()
	site = w.site
	lockersBefore := countStatic(site, "storage_locker")
	w.siteFrames(2)
	if w.stepID() != "first_build" {
		t.Fatalf("a pre-existing locker completed first_build: %s", w.stepID())
	}
	// Build next to a colonist, on ground they can certainly stand on.
	cpc := colonyWorkers(site)[0].GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	bx, by, _ := freeLandingTile(site.level, cpc.GetX(), cpc.GetY()+1, cpc.GetZ())
	w.queueBuild("storage_locker", bx, by, builds)
	t.Logf("first_build took %d ticks", w.tickUntilStep("first_build", 12000))
	if countStatic(site, "storage_locker") != lockersBefore+1 {
		t.Errorf("%d lockers, want %d", countStatic(site, "storage_locker"), lockersBefore+1)
	}
	if !c.Tutorial.Done || !b.dir.Done() || c.TutorialActive() {
		t.Fatalf("not finished: %+v", c.Tutorial)
	}
	if c.TutorialTravelLock(runShip(c), "home") != "" {
		t.Error("lock did not lift at the handoff")
	}
	if !b.panel.ending || b.panel.endTitle != "The galaxy is yours" {
		t.Errorf("end panel: ending=%v title=%q", b.panel.ending, b.panel.endTitle)
	}
	b.close()
	if activeTutorial != nil {
		t.Error("Close left the tutorial active")
	}
}

// tickUntilStepOnce is one world tick plus one bridge frame.
func (w *tutorialWorld) tickUntilStepOnce() { w.tickOnce() }

// factoryCreateLocker makes a colony-owned storage locker entity.
func factoryCreateLocker(ms *MainState, x, y, z int) (*ecs.Entity, error) {
	e, err := factory.Create("storage_locker", x, y, z)
	if err != nil {
		return nil, err
	}
	e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = ms.colonyName()
	return e, nil
}

// The second planet: with no container at all the pad appears once and
// survives a save and load; with a pre-placed locker, first_build needs a new
// one.
func TestTutorialSecondPlanetPad(t *testing.T) {
	cases := []struct {
		scenario string
		wantPad  bool
	}{{"worms", true}, {"earth_like", false}}
	for _, tc := range cases {
		t.Run(tc.scenario, func(t *testing.T) {
			loadTutorialData(t)
			isolateSettlements(t)
			c, err := campaign.GenerateCampaign("Pad", 21)
			if err != nil {
				t.Fatal(err)
			}
			start := c.Locations[c.StartID]
			start.MapID, start.ScenarioID = "earth_like", tc.scenario
			campaign.AddTutorialLocation(c)
			c.Tutorial.StepID = "land_again"
			c.Tutorial.Unlock(start.ID)
			placeShip(c, start.ID) // the ship has made both jumps
			c.BindQuests()
			wm := NewWorldManager(c)
			wm.SeedShipCrew(2)
			wm.StockShipLocker(100, tutorialHoldStock())
			if err := wm.EnterStartingOrbit(); err != nil {
				t.Fatal(err)
			}
			startTutorial(c, wm)
			t.Cleanup(func() { activeTutorial = nil })
			b := activeTutorial
			if b == nil {
				t.Fatal("no bridge")
			}
			d := NewDashboardState(c, wm)
			hadHold := wm.SiteHoldEntity() != nil
			if hadHold == tc.wantPad {
				t.Fatalf("scenario %s: site hold present=%v before the frame", tc.scenario, hadHold)
			}
			for i := 0; i < 3; i++ {
				b.step("dash:starmap", nil, d)
			}
			if wm.SiteHoldEntity() == nil || !c.Tutorial.PadPlaced {
				t.Fatalf("no hold after the frame: placed=%v", c.Tutorial.PadPlaced)
			}
			pads := countStatic(wm.Current(), "teleporter")
			if tc.wantPad && pads != 1 || !tc.wantPad && pads != 0 {
				t.Fatalf("%d pads on %s", pads, tc.scenario)
			}
			for i := 0; i < 3; i++ {
				b.step("dash:starmap", nil, d)
			}
			if countStatic(wm.Current(), "teleporter") != pads {
				t.Fatal("pad placed twice")
			}

			// Save, reload: still exactly one hold, and no second pad. Saves go to
			// a temp dir; the step data keeps loading by absolute path.
			abs, err := filepath.Abs(tutorial.DefinitionPath)
			if err != nil {
				t.Fatal(err)
			}
			prevPath := tutorial.DefinitionPath
			tutorial.DefinitionPath = abs
			t.Cleanup(func() { tutorial.DefinitionPath = prevPath })
			t.Chdir(t.TempDir())
			if err := wm.SaveCampaign(nil); err != nil {
				t.Fatal(err)
			}
			c2, err := LoadCampaign(c.Name)
			if err != nil {
				t.Fatal(err)
			}
			c2.BindQuests()
			wm2 := NewWorldManager(c2)
			if err := wm2.EnterStartingOrbit(); err != nil {
				t.Fatal(err)
			}
			if !c2.Tutorial.PadPlaced || countStatic(wm2.Current(), "teleporter") != pads {
				t.Fatalf("after reload: placed=%v pads=%d", c2.Tutorial.PadPlaced, countStatic(wm2.Current(), "teleporter"))
			}

			// first_build on the pre-stocked planet waits for a new locker.
			if !tc.wantPad {
				c.Tutorial.StepID = "first_build"
				c.Tutorial.Baselines = nil
				startTutorial(c, wm)
				b = activeTutorial
				ms, err := wm.EnterCurrent()
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(ms.teardown)
				before := countStatic(ms, "storage_locker")
				if before == 0 {
					t.Fatal("earth_like start has no locker to begin with")
				}
				for i := 0; i < 3; i++ {
					b.step(tutorial.ContextSite, ms, nil)
				}
				if b.dir.Done() {
					t.Fatal("first_build completed on the pre-placed locker")
				}
				// A new locker appears (placed directly, as a finished build would leave it).
				lx, ly, lz := wm.landingZone()
				x, y, z := freeLandingTile(ms.level, lx+2, ly, lz)
				e, _ := factoryCreateLocker(ms, x, y, z)
				ms.level.AddEntity(e)
				for i := 0; i < tutorialScanEvery+2; i++ {
					b.step(tutorial.ContextSite, ms, nil)
				}
				if !b.dir.Done() || !c.Tutorial.Done {
					t.Fatalf("first_build did not complete on the new locker (count %d -> %d)", before, countStatic(ms, "storage_locker"))
				}
			}
		})
	}
}

// taskWaitingOf is why the ship's open Patch waits (the walkthrough's
// failure line).
func taskWaitingOf(wm *WorldManager) string {
	sh := soleShip(wm)
	for _, tk := range sh.ms.MainSettlement.Tasks.GetTasks() {
		if isPatchTask(tk) && !tk.Completed {
			return taskWaiting(sh.level(), sh.name(), "", tk)
		}
	}
	return "no Patch order"
}
