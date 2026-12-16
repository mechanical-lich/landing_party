package game

import (
	"reflect"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// hiveRun starts a hive run (phase F) on seed with factions rivals and views
// its first world, as the title screen does.
func hiveRun(t *testing.T, seed int64, factions int) (*campaign.Campaign, *WorldManager, *MainState) {
	t.Helper()
	return raceRun(t, "hive", seed, factions)
}

// raceRun starts a run of race (phase F) as the title screen does and views
// its first world.
func raceRun(t *testing.T, race string, seed int64, factions int) (*campaign.Campaign, *WorldManager, *MainState) {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	t.Cleanup(func() { spreadRunActive = false; setFactionDoctrines(nil) })
	c, wm, err := newExpeditionOpts("Brood", seed, false, campaign.GenOptions{Factions: factions, Doctrine: race})
	if err != nil {
		t.Fatal(err)
	}
	ms, err := wm.ViewLocation(c.StartID)
	if err != nil {
		t.Fatal(err)
	}
	return c, wm, ms
}

// stepRun steps a viewed planet n ticks the way the game does.
func stepRun(wm *WorldManager, ms *MainState, n int) {
	for i := 0; i < n; i++ {
		fspath.ResetFrameCounter()
		ms.stepWorld()
		wm.TickBackground(ms)
		if ms.tick%30 == 0 {
			ms.purgeCompletedTasks()
		}
		ms.advanceClock()
	}
}

// A hive run has no ship crew or hold, a presence of the player's faction
// on the start system at the race's start, and opens viewing it with the
// cursor bound to that presence's settlement.
func TestHiveRunStarts(t *testing.T) {
	c, wm, ms := hiveRun(t, 7, 0)
	if !c.SpreadRun() || !spreadRun() || !shiplessRun() {
		t.Fatalf("spread run %v / %v", c.SpreadRun(), spreadRun())
	}
	if n := len(soleShip(wm).colonists()); n != 0 {
		t.Errorf("%d crew aboard a hive run's ship", n)
	}
	loc := c.Locations[c.StartID]
	p := loc.Presence(campaign.PlayerFaction)
	if p == nil || p.Doctrine != "hive" || p.Population != 7 || !p.Known || c.Player.Faction != campaign.PlayerFaction {
		t.Fatalf("player presence %+v (player %+v)", p, c.Player)
	}
	name := playerSettlementName(loc.ID)
	if ms.MainSettlement == nil || ms.MainSettlement.Name != name || ms.colonyName() != name || !ms.ordersHere() {
		t.Fatalf("bound settlement %v, want %s", ms.MainSettlement, name)
	}
	if n := len(settlementWorkers(ms.level, name)); n < 4 {
		t.Errorf("%d workers on the brood, want the start's adults", n)
	}
	if got := len(wm.PlanetColonists()); got == 0 {
		t.Error("the crew panel lists none of the brood")
	}
	var hive bool
	for _, cat := range buildMenuOf(ms.doctrineSettlement(), ms.aboardShip()) {
		for _, k := range cat.Types {
			hive = hive || k == "biomass_pool"
		}
	}
	if !hive {
		t.Error("the build menu is not the hive's")
	}
	if c.Stance(campaign.PlayerFaction) != campaign.StanceNeutral {
		t.Error("the player's faction is not neutral to itself")
	}
	for _, e := range settlementWorkers(ms.level, name) {
		if components.IsAttackTarget(e) {
			t.Fatal("the player's own drone is an attack target")
		}
	}
}

// The player's orders go into the brood's queue: a Crawler of the brood
// sent to mature into a Viner goes into a pod, the pod's feed is queued on
// the brood and fed by its workers, and a Viner of the brood comes out
// (hive_rework_plan.md, b; the unit modal's Mature section is step 8).
func TestHiveRunOrdersBindToTheViewedSite(t *testing.T) {
	_, wm, ms := hiveRun(t, 7, 0)
	name := ms.MainSettlement.Name
	var crawler *ecs.Entity
	for _, e := range settlementWorkers(ms.level, name) {
		if components.KinOf(e).Type == "crawler" {
			crawler = e
		}
	}
	if crawler == nil {
		t.Fatal("no crawler at the start")
	}
	pc, _ := entityPos(crawler)
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	if floorNameAt(ms.level, x, y, z) != resinTile {
		t.Skip("the start's crawler stands off lichen")
	}
	id := components.EnsureStableID(crawler)
	if orderMature(ms.level, crawler, "viner", x, y, z) == nil {
		t.Fatal("the brood's crawler refused to mature")
	}
	stepRun(wm, ms, 60)
	if len(hivePods(ms.level, name)) == 0 {
		t.Fatal("no pod of the brood")
	}
	queued := false
	stepRun(wm, ms, 60)
	for _, tk := range settlement.Settlements[name].Tasks.GetTasks() {
		if cr, ok := tk.Data.(task_requests.CraftRequest); ok && cr.RecipeID == "hive_pod_viner" {
			queued = true
		}
	}
	if !queued && len(hivePods(ms.level, name)) > 0 && !components.PodOf(hivePods(ms.level, name)[0]).Fed {
		t.Fatal("the pod's feed was not queued on the brood")
	}
	stepRun(wm, ms, 1500)
	out := false
	for _, e := range settlementWorkers(ms.level, name) {
		if e.HasComponent(components.StableID) && e.GetComponent(components.StableID).(*components.StableIDComponent).ID == id {
			out = components.KinOf(e).Type != "crawler"
		}
	}
	if !out {
		t.Errorf("the crawler did not come out of its pod matured in 1500 ticks: pods %d", len(hivePods(ms.level, name)))
	}
}

// A rival colony camped on the hive's world turns hostile the day a body of
// the brood comes within reach of one of its workers; its workers then are
// attack targets for the brood.
func TestRaceContactOnTheGround(t *testing.T) {
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	t.Cleanup(func() { spreadRunActive = false; setFactionDoctrines(nil); components.ResetFactionHostility() })
	c, wm, err := newExpeditionOpts("Brood", 7, false, campaign.GenOptions{Doctrine: "hive"})
	if err != nil {
		t.Fatal(err)
	}
	loc := c.Locations[c.StartID]
	loc.Factions = append(loc.Factions, campaign.FactionPresence{ID: "fpm", Faction: "mirror", Doctrine: campaign.RivalColonyDoctrine, Population: 3,
		Stockpile: map[string]int{"metal": 30}, Seed: 77, LastShotDay: campaign.NeverFired})
	ms, err := wm.ViewLocation(loc.ID)
	if err != nil {
		t.Fatal(err)
	}
	theirs := settlementWorkers(ms.level, "mirror:"+loc.ID)
	mine := settlementWorkers(ms.level, ms.colonyName())
	if len(theirs) == 0 || len(mine) == 0 {
		t.Fatalf("mirror workers %d, brood %d", len(theirs), len(mine))
	}
	wm.raceContacts()
	if c.Stance("mirror") != campaign.StanceNeutral {
		t.Fatal("hostile before the two met")
	}
	tp, _ := entityPos(theirs[0])
	mp, _ := entityPos(mine[0])
	mp.X, mp.Y, mp.Z = tp.GetX()+1, tp.GetY(), tp.GetZ()
	wm.raceContacts()
	if c.Stance("mirror") != campaign.StanceHostile || !components.IsAttackTarget(theirs[0]) {
		t.Errorf("after meeting: stance %q, attack target %v", c.Stance("mirror"), components.IsAttackTarget(theirs[0]))
	}
}

// Hidden identity inverted: the brood's own bodies carry their types'
// names, its Factions block and Legends lines name the hive, and a wild
// xeno stays a stranger (another faction).
func TestHiveRunNamesTheHive(t *testing.T) {
	c, wm, ms := hiveRun(t, 7, 0)
	for _, e := range settlementWorkers(ms.level, ms.colonyName()) {
		dc := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent)
		if dc.Name == "Xeno" || dc.Name == "Troid" || dc.Faction != campaign.PlayerFaction {
			t.Errorf("a body of the brood is %q of %q", dc.Name, dc.Faction)
		}
	}
	d := campaign.LoadFactionData().Doctrine("hive")
	loc := c.Locations[c.StartID]
	if _, name := factionKey(c, d, loc.Presence(campaign.PlayerFaction), loc); !strings.Contains(name, "Hive") {
		t.Errorf("the Factions block is %q", name)
	}
	if hudFactionLabel(campaign.PlayerFaction) == campaign.PlayerFaction {
		t.Error("the HUD names the faction key")
	}
	for i := 0; i < broodLossThreshold; i++ {
		wm.noteBroodLoss(loc.ID)
	}
	before := len(c.History.Events)
	wm.recordBroodLosses()
	if len(c.History.Events) != before+1 || c.History.Events[len(c.History.Events)-1].Type != "brood_losses" {
		t.Error("five losses in a day made no brood_losses event")
	}
}

// An autonz run: no ship, the node start on the start system with the
// cursor bound, the autonz's HUD (metal, crystal, ferrite, conversion; Lay
// Wire and Deploy Relay; Assimilation), and the Signal Core's panel over the
// signal source.
func TestAutonzRunStarts(t *testing.T) {
	c, _, ms := raceRun(t, "autonz", 7, 0)
	if !c.SpreadRun() || len(soleShip(ms.wm).colonists()) != 0 {
		t.Fatal("not a spread run, or crew aboard")
	}
	loc := c.Locations[c.StartID]
	p := loc.Presence(campaign.PlayerFaction)
	if p == nil || p.Doctrine != "autonz" || p.Population != 6 {
		t.Fatalf("player presence %+v", p)
	}
	if ms.colonyName() != playerSettlementName(loc.ID) || !ms.ordersHere() {
		t.Fatalf("cursor bound to %q", ms.colonyName())
	}
	gm := ms.guiManager
	if got := gm.ResourceSlots(); !reflect.DeepEqual(got, []string{"crystal", "biomass", "metal", "ferrite", "conversion"}) {
		t.Errorf("slots %v", got)
	}
	ms.refreshHUD()
	if gm.ResourceValue("metal") <= 0 {
		t.Errorf("metal %d at the start", gm.ResourceValue("metal"))
	}
	if orders := gm.OrderIDs(); !contains(orders, "convert") || !contains(orders, "deploy") || gm.ResearchTitle() != "Assimilation" {
		t.Errorf("orders %v, research %q", orders, gm.ResearchTitle())
	}
	if ms.convertTile() != "blue_wires" {
		t.Errorf("convert tile %q", ms.convertTile())
	}
	units := settlementWorkers(ms.level, ms.colonyName())
	if len(units) == 0 {
		t.Fatal("no units")
	}
	ms.openColonistModal(units[0])
	if got := gm.UnitModalShown(); contains(got, gui.SectionNeeds) || contains(got, gui.SectionEquipment) || !contains(got, gui.SectionTypeTier) {
		t.Errorf("unit modal %v", got)
	}
	core, err := factory.Create("signal_core", ms.MainSettlement.CenterX+2, ms.MainSettlement.CenterY+2, ms.MainSettlement.CenterZ)
	if err != nil {
		t.Fatal(err)
	}
	ms.level.AddEntity(core)
	ms.openStructurePanel(core)
	if got := gm.StructurePanelShown(); !reflect.DeepEqual(got, []string{"readiness", "target_list", "action", "action", "world_toggle", "group_toggles"}) || gm.StructurePanelTitle() != "Signal Core" {
		t.Errorf("core panel %q %v", gm.StructurePanelTitle(), got)
	}
}

// Deploy Relay: a click on wired ground sends the nearest idle relay drone
// of the player's to fold into a relay pylon there; with none idle, nothing.
func TestAutonzDeployOrder(t *testing.T) {
	_, _, ms := raceRun(t, "autonz", 7, 0)
	st := ms.MainSettlement
	x, y, z := st.CenterX+1, st.CenterY+1, st.CenterZ
	if ms.deployAt(x, y, z) {
		t.Fatal("deployed with no relay drone")
	}
	e, err := spawnFactionWorker(ms.level, "relay_drone_crew", st.Name, campaign.PlayerFaction, st.CenterX, st.CenterY, z)
	if err != nil {
		t.Fatal(err)
	}
	if k := components.KinOf(e); k != nil {
		k.Type = "relay_drone"
	} else {
		e.AddComponent(&components.KinComponent{Type: "relay_drone", Settlement: st.Name})
	}
	if !ms.deployAt(x, y, z) {
		t.Fatal("the relay drone was not sent to deploy on wire")
	}
	wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if wc.CurrentTask == nil {
		t.Error("the drone holds no deploy task")
	}
}

// Leaving a world hands it back to its director: every group taken over
// there is released, and the aim stays.
func TestHandBackOnLeaving(t *testing.T) {
	_, wm, ms := hiveRun(t, 7, 0)
	pr := ms.playerPresenceHere()
	ms.panelToggle(worldToggle, true)
	pr.LaunchTarget = "somewhere"
	if len(pr.TakenOver) == 0 {
		t.Fatal("nothing taken over")
	}
	wm.EndView()
	if len(pr.TakenOver) != 0 || pr.LaunchTarget != "somewhere" {
		t.Errorf("after leaving: taken over %v, aim %q", pr.TakenOver, pr.LaunchTarget)
	}
}

// The player's people are named by the race's data (interface units_label),
// never by the hive's word in another race's run: a day of losses in a hive
// run reads "the plants", in an autonz run "the units" (the contact alert
// takes the same word).
func TestRaceRunPeopleWord(t *testing.T) {
	lib, err := history.DefaultLibrary()
	if err != nil {
		t.Fatal(err)
	}
	for race, want := range map[string]string{"hive": "plants", "autonz": "units"} {
		c, wm, _ := raceRun(t, race, 7, 0)
		if got := playerPeopleWord(c); got != want {
			t.Errorf("%s: people word %q, want %q", race, got, want)
		}
		loc := c.Locations[c.StartID]
		for i := 0; i < broodLossThreshold; i++ {
			wm.noteBroodLoss(loc.ID)
		}
		wm.recordBroodLosses()
		ev := &c.History.Events[len(c.History.Events)-1]
		text := c.History.Render(lib, ev, "")
		if ev.Type != "brood_losses" || !strings.Contains(text, "the "+want+" on") || strings.Contains(text, "{") {
			t.Errorf("%s: losses read %q", race, text)
		}
		if race != "hive" && strings.Contains(strings.ToLower(text), "brood") {
			t.Errorf("%s: losses use the hive's word: %q", race, text)
		}
	}
}

// The take-over switches are on every world the player holds, whatever
// stands there: the take_over order opens the world's panel (the doctrine's
// interface.world_panel) on an autonz node with no Signal Core and on a hive
// world whose Brood Heart is gone, and its switches take groups over.
func TestTakeOverOnAnyWorld(t *testing.T) {
	for race, group := range map[string]string{"autonz": "printing", "hive": "breeding"} {
		_, _, ms := raceRun(t, race, 7, 0)
		gm := ms.guiManager
		if !contains(gm.OrderIDs(), "take_over") {
			t.Errorf("%s: no take_over order in %v", race, gm.OrderIDs())
		}
		for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
			for _, e := range list {
				if e != nil && (e.Blueprint == "hive_node" || e.Blueprint == "signal_core") {
					ms.level.RemoveEntity(e) // no structure carrying the switches
				}
			}
		}
		if err := ms.HandleEvent(gui.CursorModeChangedEvent{Mode: gui.CursorModeTakeOver}); err != nil {
			t.Fatal(err)
		}
		if ms.CursorMode == gui.CursorModeTakeOver {
			t.Errorf("%s: take_over became a cursor mode", race)
		}
		if got := gm.StructurePanelShown(); !gm.StructurePanelVisible() || !reflect.DeepEqual(got, []string{"world_toggle", "text", "group_toggles"}) {
			t.Fatalf("%s: world panel %q %v", race, gm.StructurePanelTitle(), got)
		}
		ms.panelToggle(group, true)
		if pr := ms.playerPresenceHere(); pr == nil || !pr.Manual(group) {
			t.Errorf("%s: %s not taken over", race, group)
		}
		if !gm.StructurePanelVisible() || gm.StructurePanelTitle() != "This World" {
			t.Errorf("%s: the toggle did not redraw the world panel (%q)", race, gm.StructurePanelTitle())
		}
		ms.panelToggle(worldToggle, true)
		for _, g := range ms.doctrineSettlement().UI().Groups {
			if !ms.playerPresenceHere().Manual(g.ID) {
				t.Errorf("%s: I run this world left %s", race, g.ID)
			}
		}
	}
}

// A conversion-rate entry acts live as in the abstract step: a convert
// order posted by a settlement carries its doctrine's ConversionRate over
// the settlement's known techs (Lichen Flow and Lichen Surge for the hive,
// Lattice Weave I and II for the autonz), the multiplier convertWork reads.
func TestLiveConvertReadsRateTechs(t *testing.T) {
	for race, techs := range map[string][]string{
		"hive":   {"hive_lichen_flow_1", "hive_lichen_flow_2"},
		"autonz": {"conversion_rate_1", "conversion_rate_2"},
	} {
		_, _, ms := raceRun(t, race, 7, 0)
		st := ms.MainSettlement
		d := campaign.LoadFactionData().Doctrine(race)
		if got := convertRate(st); got != 1 {
			t.Errorf("%s: rate %v before the entries", race, got)
		}
		st.KnownTechs = append(st.KnownTechs, techs...)
		want := d.ConversionRate(st.KnownTechs)
		if want <= 1 {
			t.Fatalf("%s: the abstract rate with %v is %v", race, techs, want)
		}
		x, y, z := st.CenterX+3, st.CenterY+3, st.CenterZ
		for dx := 0; dx < 6 && !ms.queueConvert(x+dx, y, z, ms.convertTile()); dx++ {
		}
		var got float64
		for _, tk := range st.Tasks.GetTasks() {
			if r, ok := tk.Data.(task_requests.ConvertRequest); ok {
				got = r.Rate
			}
		}
		if got != want {
			t.Errorf("%s: live convert rate %v, abstract %v", race, got, want)
		}
	}
}

// Only the stage's relay pylons add signal range (autonz_plan.md, Signals:
// one at the hub), so the player's Deploy stops there as the director's
// deploy rung does: a second drone sent while the first is on its way, or
// once the pylon stands, is refused.
func TestAutonzDeployCappedAtTheStageCount(t *testing.T) {
	_, _, ms := raceRun(t, "autonz", 7, 0)
	d := campaign.LoadFactionData().Doctrine("autonz")
	n, capped := deployCap(d, campaign.PylonKey)
	hub := 0
	for _, st := range d.Stages {
		hub = max(hub, st.Structures[campaign.PylonKey])
	}
	if !capped || n != hub || n < 1 {
		t.Fatalf("pylon cap %d (%v), the stages count %d", n, capped, hub)
	}
	if d.SignalRange(len(d.Stages)-1, nil, n+1) != d.SignalRange(len(d.Stages)-1, nil, n) {
		t.Fatal("fixture: a pylon past the cap adds range; the cap is wrong")
	}
	st := ms.MainSettlement
	z := st.CenterZ
	var drones []*ecs.Entity
	for i := 0; i < n+1; i++ {
		e, err := spawnFactionWorker(ms.level, "relay_drone_crew", st.Name, campaign.PlayerFaction, st.CenterX, st.CenterY, z)
		if err != nil {
			t.Fatal(err)
		}
		if k := components.KinOf(e); k != nil {
			k.Type = "relay_drone"
		} else {
			e.AddComponent(&components.KinComponent{Type: "relay_drone", Settlement: st.Name})
		}
		drones = append(drones, e)
	}
	for i := 0; i < n; i++ {
		if !ms.deployAt(st.CenterX+1+i, st.CenterY+1, z) {
			t.Fatalf("deploy %d refused under the cap", i+1)
		}
	}
	if ms.deployAt(st.CenterX+1+n, st.CenterY+1, z) {
		t.Errorf("deploy %d sent past the stage count %d", n+1, n)
	}
}
