package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/objective"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// A run that goes on with no ship (ship_combat_plan.md, "The build of stage
// 3", piece 1).

// noShipWorld is newRemoteWorld (two people on a, the ship over b) with its
// one ship removed.
func noShipWorld(t *testing.T) *remoteWorld {
	t.Helper()
	saveInTempDir(t)
	w := newRemoteWorld(t, 42)
	if _, err := w.wm.RemoveShip(soleShip(w.wm).rec.ID); err != nil {
		t.Fatal(err)
	}
	if !w.wm.noShipLeft() || w.wm.viewedShip() != nil {
		t.Fatal("setup: there is still a ship")
	}
	return w
}

// emptyLevels takes everyone awake off every ship and world.
func emptyLevels(wm *WorldManager) {
	for _, sh := range wm.ships {
		for _, e := range sh.colonists() {
			sh.level().RemoveEntity(e)
		}
	}
	for _, ms := range wm.loaded {
		for _, e := range slices.Clone(ms.level.Entities) {
			if components.IsColonyWorker(e, ms.colonyName()) {
				ms.level.RemoveEntity(e)
			}
		}
	}
	for _, loc := range wm.Campaign.Locations {
		loc.Colonists = 0
	}
}

func emptyPods(sh *playerShip) {
	for _, p := range sh.pods() {
		components.StasisPodOf(p).Sleeper = nil
	}
}

// A load of a run with no ship makes none, and the colony is in play at
// once, as it was before the save.
func TestNoShipSaveAndLoad(t *testing.T) {
	w := noShipWorld(t)
	loaded := reloadCampaign(t, w.wm)
	if len(loaded.ships) != 0 || len(loaded.Campaign.ShipsOf(campaign.OwnerPlayer)) != 0 {
		t.Fatalf("a load made %d ships", len(loaded.ships))
	}
	ms := loaded.loaded[w.a]
	if ms == nil {
		t.Fatal("the colony was not brought back into play")
	}
	before := ms.tick
	flyDashboard(loaded, 10, nil)
	if ms.tick == before {
		t.Error("the colony stands still after a load")
	}
	if loaded.TotalColonists() != 2 {
		t.Errorf("%d people after a load, want 2", loaded.TotalColonists())
	}
	if loaded.ResumeView() != nil {
		t.Error("a run saved from the dashboard opened on a level") // no ship, no world last on screen
	}
	// Saved from the colony, it opens there.
	if _, err := loaded.ViewLocation(w.a); err != nil {
		t.Fatal(err)
	}
	again := reloadCampaign(t, loaded)
	if got := again.ResumeView(); got == nil || got != again.loaded[w.a] {
		t.Error("a run saved from the colony did not open on it")
	}
}

// A campaign built by hand still gets its one ship; one whose ship counter
// has counted gets none.
func TestEnsureShipsMakesNoneForALostShip(t *testing.T) {
	c := &campaign.Campaign{Name: "Hand", Locations: map[string]*campaign.Location{}}
	ensureShips(c)
	if n := len(c.ShipsOf(campaign.OwnerPlayer)); n != 1 {
		t.Fatalf("a campaign built by hand has %d ships, want 1", n)
	}
	c.DropShip(c.Ships[0].ID)
	ensureShips(c)
	if n := len(c.Ships); n != 0 {
		t.Errorf("a campaign that lost its ship was given %d", n)
	}
}

// The dashboard ends the run when the last person dies, with no ship and
// with one.
func TestRunEndsFromTheDashboard(t *testing.T) {
	w := noShipWorld(t)
	wm := w.wm
	if wm.stepDashboardFrame(); wm.endPending() || w.c.Lost {
		t.Fatal("the run ended with a colony left")
	}
	emptyLevels(wm)
	d := NewDashboardState(w.c, wm)
	wm.stepDashboardFrame()
	if !w.c.Lost || !wm.endPending() {
		t.Fatal("nobody is left, and the dashboard goes on")
	}
	if got := d.Update(); got == nil {
		t.Error("the dashboard did not take the end screen")
	} else if _, ok := got.(*CampaignEndState); !ok {
		t.Errorf("the dashboard went to %T", got)
	}
	if wm.checkRunOver() {
		t.Error("the run ended twice")
	}
}

// The end of the run counts every ship's sleepers, not the one in view's:
// asked from a level and from the dashboard.
func TestRunEndCountsEveryShipsSleepers(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	emptyLevels(wm)
	emptyPods(first)
	if wm.viewedShip() != first || second.sleepersLeft() == 0 {
		t.Fatal("setup: the sleepers are not on the ship out of sight")
	}
	first.ms.checkTotalWipe()
	wm.stepDashboardFrame()
	if w.c.Lost || wm.endPending() {
		t.Fatalf("the run ended with %d asleep on the other ship", second.sleepersLeft())
	}
	emptyPods(second)
	first.ms.checkTotalWipe()
	if !w.c.Lost || !first.ms.done {
		t.Error("the run goes on with nobody left on either ship")
	}
	if _, ok := first.ms.next.(*CampaignEndState); !ok {
		t.Errorf("the level went to %T", first.ms.next)
	}
}

// Only a sleeper who can be woken keeps a run going: not one in a room open
// to space, but one whose room is refilling; not a child, who could not
// carry on once woken.
func TestRunEndAsksWhoCanBeWoken(t *testing.T) {
	w := newRemoteWorld(t, 42)
	wm, sh := w.wm, soleShip(w.wm)
	emptyLevels(wm)
	pod := firstSleeperPod(t, wm)
	emptyExcept := components.StasisPodOf(pod).Sleeper
	emptyPods(sh)
	components.StasisPodOf(pod).Sleeper = emptyExcept
	if wm.runOver() {
		t.Fatal("over with one asleep who can be woken")
	}
	lvl := sh.level()
	x, y, z, _ := entityXYZ(pod)
	lvl.Air = world.NewAirMap(lvl.Width, lvl.Height, lvl.Depth)
	lvl.Air.SetNone(x, y, z, true)
	if !wm.runOver() {
		t.Error("the one sleeper left has no air, and the run goes on")
	}
	sh.air.refill = map[int]int{(z*lvl.Height+y)*lvl.Width + x: 100}
	if wm.runOver() {
		t.Error("over while the sleeper's room refills")
	}
	lvl.Air = nil
	life := &components.StasisPodOf(pod).Sleeper.Life
	life.Born, life.Childhood = lives.BornAt(stasisNow()), 100
	if lives.StageOf(life, stasisNow()) == lives.StageAdult {
		t.Fatal("setup: the newborn is an adult")
	}
	if !wm.runOver() {
		t.Error("a sleeping child alone keeps the run going")
	}
}

// lockerQuest is a quest bound to loc, met by a storage locker there.
func lockerQuest(c *campaign.Campaign, id, loc string, r campaign.QuestReward) {
	c.QuestDefs = append(c.QuestDefs, campaign.Quest{ID: id, Name: id, Location: loc, Reward: r,
		Objective: objective.Rule{ID: id, Trigger: objective.TriggerStructureBuilt, Structure: "storage_locker", Threshold: 1}})
	c.BindQuests()
	c.Quests[id].Status = campaign.QuestActive
}

// onGround is how much of bp lies loose on level.
func onGround(level *world.Level, bp string) int {
	n := 0
	for _, e := range slices.Concat(level.Entities, level.StaticEntities) {
		if e.Blueprint == bp && e.HasComponent(components.Material) {
			n += e.GetComponent(components.Material).(*components.MaterialComponent).Quantity
		}
	}
	return n
}

// With no ship a quest bound to the colony's world is met by the people
// there, and pays into the colony's storage; one bound to another world
// waits. With a ship elsewhere it waits for the ship, as before.
func TestNoShipQuestMetAtTheColony(t *testing.T) {
	saveInTempDir(t)
	w := newRemoteWorld(t, 42)
	ms := w.wm.loaded[w.a]
	st := ms.MainSettlement
	x, y, z := freeLandingTile(ms.level, st.CenterX+2, st.CenterY, st.CenterZ)
	standAt(t, ms.level, "storage_locker", x, y, z, ms.colonyName())
	lockerQuest(w.c, "here", w.a, campaign.QuestReward{Fuel: 5, Resources: map[string]int{"metal": 4}})
	lockerQuest(w.c, "there", w.empty, campaign.QuestReward{Fuel: 5})
	ms.evaluateQuests()
	if w.c.Quests["here"].Status == campaign.QuestCompleted {
		t.Fatal("met with the ship elsewhere: play with a ship has changed")
	}
	if _, err := w.wm.RemoveShip(soleShip(w.wm).rec.ID); err != nil {
		t.Fatal(err)
	}
	ms.evaluateQuests()
	if w.c.Quests["here"].Status != campaign.QuestCompleted {
		t.Error("the colony cannot meet a quest on its own world")
	}
	if w.c.Quests["there"].Status == campaign.QuestCompleted {
		t.Error("a quest on another world was met from the colony")
	}
	in := storage.Summarize(storage.LevelProvider{Level: ms.level}, []string{ms.colonyName()})
	if in["fuel"] != 5 || in["metal"] != 4 {
		t.Errorf("in store: %d fuel, %d metal; want 5 and 4", in["fuel"], in["metal"])
	}
}

// With no store at the colony the reward lies on the ground there, and the
// star charts are of the systems near it.
func TestNoShipRewardWithNoStore(t *testing.T) {
	w := noShipWorld(t)
	ms := w.wm.loaded[w.a]
	for _, e := range slices.Concat(ms.level.Entities, ms.level.StaticEntities) {
		if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok && sc.OwnedBy == ms.colonyName() {
			ms.level.RemoveEntity(e)
		}
	}
	known, _ := w.c.IdentifiedCount()
	fuel, metal := onGround(ms.level, "fuel"), onGround(ms.level, "metal")
	w.wm.applyQuestReward(&campaign.Quest{ID: "q", Reward: campaign.QuestReward{Fuel: 6, Resources: map[string]int{"metal": 3}, SpawnSystems: 2}}, ms)
	if f, m := onGround(ms.level, "fuel")-fuel, onGround(ms.level, "metal")-metal; f != 6 || m != 3 {
		t.Errorf("on the ground: %d fuel, %d metal; want 6 and 3", f, m)
	}
	if got, _ := w.c.IdentifiedCount(); got != known+2 {
		t.Errorf("%d systems identified after the star charts, %d before", got, known)
	}
}

// What the dashboard, the Star Map and the lists say and offer with no ship.
func TestNoShipScreens(t *testing.T) {
	w := noShipWorld(t)
	wm, c := w.wm, w.c
	d := NewDashboardState(c, wm)
	if id := d.tabs[d.active].id; id != "colonies" || d.tabBar.ActiveID != "colonies" {
		t.Errorf("the dashboard opened on %q (bar %q)", id, d.tabBar.ActiveID)
	}
	for _, tab := range d.tabs {
		if tab.id == "ships" {
			t.Error("a Ships tab with no ship")
		}
	}
	if h := d.headerLine(); !strings.HasPrefix(h, "No ship") || strings.Contains(h, "transit") || strings.Contains(h, "Fuel") {
		t.Errorf("header %q", h)
	}
	if r := wm.shipAwayReason(); r != noShipLine {
		t.Errorf("away reason %q", r)
	}
	if r := wm.NoSiteReason(); strings.Contains(r, "ravel") {
		t.Errorf("no-site reason %q", r)
	}

	// The Star Map: the colony first, no fuel, no ship's controls.
	p := d.starMapPanel()
	p.Enter()
	p.Update()
	if p.locIDs[0] != w.a || strings.Contains(strings.Join(p.locList.Items, "|"), "fuel") {
		t.Errorf("first row %q (%s)", p.locList.Items[0], p.locIDs[0])
	}
	p.selectByID(w.a)
	p.view()
	if p.pending != wm.loaded[w.a] {
		t.Errorf("View did not open the colony: %q", p.status)
	}
	p.pending = nil

	// The view's label, and Tab with one colony.
	ms := wm.loaded[w.a]
	if l := wm.viewLabel(ms); strings.Contains(l, "TRANSIT") || !strings.Contains(l, "NO SHIP") {
		t.Errorf("view label %q", l)
	}
	if id, ok := wm.nextColony(ms); ok {
		t.Errorf("Tab from the only colony goes to %q", id)
	}
	wm.EndView()

	// To Site and Escape: the colony last on screen.
	d.returnToSite()
	if d.next != ms {
		t.Errorf("To Site went to %v (%q)", d.next, d.status)
	}
	wm.EndView()

	// The crew are the colony's.
	crew := newCrewPanel(c, wm)
	name := c.Locations[w.a].Name
	if len(crew.crew) != 2 || crew.crew[0].site != name || !strings.Contains(crew.list.Items[0], name) {
		t.Errorf("crew rows %q", crew.list.Items)
	}

	// No hold to list.
	for _, s := range newGlobalInventoryData(wm).collectSites() {
		if s.key == "ship" {
			t.Error("a Ship Hold row with no ship")
		}
	}

	// The incident popup offers no Travel.
	wm.incidents = []Incident{{LocationID: w.a, Where: name, Victim: "Someone"}}
	pop := newIncidentPopup(wm)
	pop.update()
	if pop.travel.IsVisible() {
		t.Error("Travel is offered with no ship")
	}
	if got, err := wm.ViewIncident(); err != nil || got != ms {
		t.Errorf("View on an incident: %v", err)
	}
}

// A frozen colony is a row of the crew list, and Tab cycles the colonies
// alone.
func TestNoShipSeveralColonies(t *testing.T) {
	saveInTempDir(t)
	w := newRemoteWorld(t, 42)
	wm := w.wm
	if err := wm.BeamDown(soleShip(wm).colonists()[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := wm.RemoveShip(soleShip(wm).rec.ID); err != nil {
		t.Fatal(err)
	}
	next, ok := wm.nextColony(wm.loaded[w.a])
	if !ok || next != w.b {
		t.Errorf("Tab from a goes to %q", next)
	}
	if next, _ = wm.nextColony(wm.loaded[w.b]); next != w.a {
		t.Errorf("Tab from b goes to %q", next)
	}
	if err := wm.Freeze(w.c.Locations[w.b], wm.loaded[w.b]); err != nil {
		t.Fatal(err)
	}
	crew := newCrewPanel(w.c, wm)
	frozen := 0
	for _, m := range crew.crew {
		if m.ent == nil && m.site == w.c.Locations[w.b].Name {
			frozen++
		}
	}
	if len(crew.crew) != 3 || frozen != 1 {
		t.Errorf("rows %q", crew.list.Items)
	}
	if wm.runOver() {
		t.Error("over with colonies left")
	}
}

// Someone found asleep on the colony's world can be woken with no ship.
func TestNoShipWakesAFoundSleeper(t *testing.T) {
	w := noShipWorld(t)
	ms := w.wm.loaded[w.a]
	st := ms.MainSettlement
	x, y, z := freeLandingTile(ms.level, st.CenterX+2, st.CenterY, st.CenterZ)
	pod := standAt(t, ms.level, survivorPod, x, y, z, "")
	p := lives.Roll(livesRNG(w.c), "")
	sp := components.StasisPodOf(pod)
	sp.Sleeper, sp.Found = &p, true
	if _, err := w.wm.ViewLocation(w.a); err != nil {
		t.Fatal(err)
	}
	if r := w.wm.wakeReason(pod); r != "" {
		t.Fatalf("cannot be woken: %s", r)
	}
	e, err := w.wm.WakeSleeper(pod)
	if err != nil || !components.IsColonyWorker(e, ms.colonyName()) || e.HasComponent(rlcomponents.Dead) {
		t.Errorf("woken: %v", err)
	}
}

// A colony left with no ship launches one: it is the ship in view, its name
// is its own and not the lost one's, and the dashboard is a ship's again.
func TestNoShipLaunchesANewOne(t *testing.T) {
	w, ms, yd, _ := yardScene(t)
	wm, lv, z := w.wm, ms.level, yd.Z
	lost := soleShip(wm).title()
	if _, err := wm.RemoveShip(soleShip(wm).rec.ID); err != nil {
		t.Fatal(err)
	}
	wm = reloadCampaign(t, wm)
	ms = wm.loaded[w.a]
	lv = ms.level
	yd = lv.Yards[0]
	stampBox(lv, yd.X+2, yd.Y+1, yd.X+10, yd.Y+7, z)
	standAt(t, lv, helmBlueprint, yd.X+6, yd.Y+4, z, ms.colonyName())
	var who *ecs.Entity
	for _, e := range lv.Entities {
		if components.IsColonyWorker(e, ms.colonyName()) {
			who = e
			break
		}
	}
	moveTo(lv, who, yd.X+4, yd.Y+3, z)
	d := NewDashboardState(wm.Campaign, wm)
	sh, why := wm.launchYard(ms, yd.ID)
	if why != "" {
		t.Fatalf("launch: %s", why)
	}
	if wm.noShipLeft() || wm.viewedShip() != sh || wm.Current() != ms {
		t.Error("the launched ship is not in view over its colony")
	}
	if sh.title() == lost {
		t.Errorf("the new ship has the lost one's name, %q", lost)
	}
	if _, ok := d.Update().(*DashboardState); !ok {
		t.Error("a dashboard made with no ship was not made again for the first one")
	}
}

// Hive, autonz and observer runs, which never have a ship, are none of
// this: they are not runs with no ship left, load as before, and are not
// ended by the dashboard.
func TestShiplessRunsAreAsBefore(t *testing.T) {
	check := func(t *testing.T, c *campaign.Campaign, wm *WorldManager, header string) {
		t.Helper()
		if !shiplessRun() || wm.noShipLeft() {
			t.Fatal("taken for a run that lost its ship")
		}
		d := NewDashboardState(c, wm)
		if d.active != 0 || !strings.Contains(d.headerLine(), header) || strings.Contains(d.headerLine(), "No ship") {
			t.Errorf("dashboard: tab %d, header %q", d.active, d.headerLine())
		}
		if s := newGlobalInventoryData(wm).collectSites(); len(s) == 0 || s[0].key != "ship" {
			t.Error("the inventory's first row moved")
		}
		if r := wm.NoSiteReason(); !strings.Contains(r, "Not in orbit") {
			t.Errorf("no-site reason %q", r)
		}
		wm.stepDashboardFrame()
		if c.Lost || wm.endPending() {
			t.Error("the dashboard ended the run")
		}
		ensureShips(c)
		if len(c.ShipsOf(campaign.OwnerPlayer)) != 0 {
			t.Error("it was given a ship")
		}
		for id := range wm.loaded {
			c.Locations[id].Loaded = true
			delete(wm.loaded, id)
		}
		if err := wm.enterStartingOrbit(); err != nil || len(wm.loaded) != 0 {
			t.Errorf("a load builds %d worlds (%v), none before", len(wm.loaded), err)
		}
	}
	for _, race := range []string{"hive", "autonz"} {
		t.Run(race, func(t *testing.T) {
			c, wm, _ := raceRun(t, race, 5, 1)
			check(t, c, wm, "Your worlds")
		})
	}
	t.Run("observer", func(t *testing.T) {
		c, wm := observerRunWorld(t, 5, 1)
		check(t, c, wm, "OBSERVER")
	})
}
