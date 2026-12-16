package game

import (
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// remoteWorld is a human campaign with a colony founded on a and the ship
// moved on to b; empty is a third site nobody is on.
type remoteWorld struct {
	c            *campaign.Campaign
	wm           *WorldManager
	a, b, empty  string
	colony       []*ecs.Entity
	visitedSince map[string]bool
}

func newRemoteWorld(t *testing.T, seed int64) *remoteWorld {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	c, wm, err := newExpedition("Remote", seed, false)
	if err != nil {
		t.Fatal(err)
	}
	// The nearest three sites, charted (a fresh galaxy has identified few).
	var sites []string
	for id, loc := range c.Locations {
		if loc.HasSite() && loc.Kind != campaign.EncounterKind && id != runShip(c).LocationID {
			sites = append(sites, id)
		}
	}
	sort.Slice(sites, func(i, j int) bool {
		fi, fj := c.FuelCost(runShip(c), sites[i]), c.FuelCost(runShip(c), sites[j])
		if fi != fj {
			return fi < fj
		}
		return sites[i] < sites[j]
	})
	if len(sites) < 3 {
		t.Skip("fewer than three sites")
	}
	sites = sites[:3]
	sort.Strings(sites)
	for _, id := range sites {
		c.Locations[id].Identified = true
	}
	w := &remoteWorld{c: c, wm: wm, a: sites[0], b: sites[1], empty: sites[2]}
	if err := wm.Travel(w.a); err != nil {
		t.Fatal(err)
	}
	w.colony = append(w.colony, soleShip(wm).colonists()[:2]...)
	for _, e := range w.colony {
		if err := wm.BeamDown(e); err != nil {
			t.Fatal(err)
		}
	}
	if err := wm.Travel(w.b); err != nil {
		t.Fatal(err)
	}
	if !wm.IsLoaded(w.a) || soleShip(wm).orbitID != w.b {
		t.Fatalf("setup: a loaded %v, current %q", wm.IsLoaded(w.a), soleShip(wm).orbitID)
	}
	w.visitedSince = map[string]bool{}
	for id, loc := range c.Locations {
		w.visitedSince[id] = loc.Visited
	}
	return w
}

// checkVisited fails if a location is Visited now that was not at setup.
func (w *remoteWorld) checkVisited(t *testing.T) {
	t.Helper()
	for id, loc := range w.c.Locations {
		if loc.Visited && !w.visitedSince[id] {
			t.Errorf("%s (%s) was marked visited by viewing", loc.Name, id)
		}
	}
}

func (w *remoteWorld) fuel() int {
	return storage.CountResource(storage.ShipProvider{Level: soleShip(w.wm).level()}, []string{soleShip(w.wm).name()}, "fuel")
}

// The whole remote-command loop: a colony left staffed is opened from the
// Star Map wherever the ship is, takes a build order and carries it out,
// cannot beam (with the reason), and stays loaded when the viewer goes back
// to the ship. Nothing new is marked visited and no fuel is spent.
func TestRemoteCommandViewsAStaffedColony(t *testing.T) {
	w := newRemoteWorld(t, 9)
	c, wm := w.c, w.wm
	fuel := w.fuel()

	d := NewDashboardState(c, wm)
	p := d.starMapPanel()
	if !wm.viewOffered() {
		t.Fatal("View is not offered in a human campaign")
	}
	// An empty world, and the empty world in orbit, cannot be opened.
	for _, id := range []string{w.empty, w.b} {
		p.selectByID(id)
		p.view()
		if p.pending != nil {
			t.Fatalf("a human player viewed %s, which has nobody on it", id)
		}
		if wm.canView(c.Locations[id]) {
			t.Errorf("canView(%s) with nobody there", id)
		}
	}
	if !strings.Contains(p.status, "None of your people") {
		t.Errorf("refusal status %q", p.status)
	}
	p.selectByID(w.a)
	p.Update() // the button's enabled state
	if !p.viewBtn.IsEnabled() {
		t.Error("View is greyed on the staffed colony")
	}
	p.view()
	ms, ok := p.pending.(*MainState)
	if !ok || ms != wm.loaded[w.a] {
		t.Fatalf("View did not open the colony: %q", p.status)
	}
	p.pending = nil
	if !wm.ViewedElsewhere() || soleShip(wm).orbitID != w.b {
		t.Fatalf("viewed %q elsewhere %v, ship at %q", wm.Viewing(), wm.ViewedElsewhere(), soleShip(wm).orbitID)
	}
	if got := wm.viewLabel(ms); !strings.Contains(got, "SHIP AT "+c.Locations[w.b].Name) {
		t.Errorf("HUD view line %q", got)
	}

	// Beaming stays with the ship, with the reason.
	reason := wm.shipAwayReason()
	if reason != "The ship is at "+c.Locations[w.b].Name+"." {
		t.Errorf("reason %q", reason)
	}
	if err := wm.BeamUp(w.colony[0]); err == nil || err.Error() != reason {
		t.Errorf("BeamUp from a viewed colony: %v", err)
	}
	if !onLevel(ms, w.colony[0]) {
		t.Fatal("the refused beam-up moved the colonist")
	}
	ms.selectedEntity = w.colony[0]
	ms.beamUpSelected()
	if !onLevel(ms, w.colony[0]) {
		t.Fatal("B beamed up from a viewed colony")
	}
	locker, err := factory.Create("storage_locker", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	cx, cy, cz := colonistPos(w.colony[0])
	lx, ly, lz := freeLandingTile(ms.level, cx+2, cy, cz)
	locker.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent).SetPosition(lx, ly, lz)
	locker.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = ms.colonyName()
	ms.level.AddEntity(locker)
	if _, err := addToSite(ms.level, ms.colonyName(), "metal", 6); err != nil {
		t.Fatal(err)
	}
	if err := wm.BeamResourceUpFrom(locker, "metal", 1); err == nil {
		t.Error("beamed cargo up from a viewed colony")
	}
	if err := wm.BeamResourceDown("fuel", 1); err == nil {
		t.Error("beamed cargo down while viewing a colony the ship is not over")
	}
	si := newStorageInspectorModal(wm)
	si.Open(locker)
	si.selectedBP = "metal"
	si.updateActionPanel()
	if si.actionBtn.IsEnabled() || !strings.Contains(si.selectedLbl.Text, reason) {
		t.Errorf("inspector beam button enabled %v, line %q", si.actionBtn.IsEnabled(), si.selectedLbl.Text)
	}

	// A build order on the viewed colony is carried out.
	bx, by, bz := freeLandingTile(ms.level, cx-2, cy, cz)
	if !ms.queueBuild("storage_locker", bx, by, bz) {
		t.Fatal("the build order was refused on a viewed colony")
	}
	built, ticks := false, 0
	for ; ticks < 4000 && !built; ticks++ {
		fspath.ResetFrameCounter()
		ms.stepWorld()
		wm.TickBackground(ms)
		built = ms.settlementStats().Built["storage_locker"] > 0
	}
	if !built {
		t.Fatal("the build ordered on a viewed colony was not carried out")
	}
	t.Logf("built in %d ticks", ticks)

	// Back to the ship: the colony stays loaded, staffed and unfrozen.
	ms.openDashboard()
	if wm.Viewing() != "" || !wm.IsLoaded(w.a) {
		t.Fatalf("after leaving: viewing %q, colony loaded %v", wm.Viewing(), wm.IsLoaded(w.a))
	}
	ship, err := wm.EnterShip()
	if err != nil || ship != soleShip(wm).ms {
		t.Fatalf("to the ship: %v", err)
	}
	if !wm.IsLoaded(w.a) || c.Locations[w.a].SaveFile != "" && !wm.IsLoaded(w.a) {
		t.Error("the staffed colony was frozen when the viewer went to the ship")
	}
	if soleShip(wm).orbitID != w.b || runShip(c).LocationID != w.b {
		t.Errorf("the ship moved: %q", soleShip(wm).orbitID)
	}
	if f := w.fuel(); f != fuel {
		t.Errorf("fuel %d, was %d: viewing spent fuel", f, fuel)
	}
	w.checkVisited(t)
}

func colonistPos(e *ecs.Entity) (int, int, int) {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return pc.GetX(), pc.GetY(), pc.GetZ()
}

// The colonies list, the cycle key's order, a frozen colony's mark and its
// thaw on view, and the incident popup's View (no jump, no fuel).
func TestRemoteCommandColoniesCycleAndIncidentView(t *testing.T) {
	w := newRemoteWorld(t, 9)
	c, wm := w.c, w.wm
	fuel := w.fuel()

	rows := wm.colonies()
	if len(rows) != 1 || rows[0].ID != w.a || rows[0].Headcount != 2 || rows[0].ShipHere || rows[0].Frozen {
		t.Fatalf("colonies %+v", rows)
	}
	// Found a second colony where the ship is.
	if err := wm.BeamDown(soleShip(wm).colonists()[0]); err != nil {
		t.Fatal(err)
	}
	rows = wm.colonies()
	if len(rows) != 2 {
		t.Fatalf("colonies %+v", rows)
	}
	for _, r := range rows {
		if r.ShipHere != (r.ID == w.b) {
			t.Errorf("ship-here mark on %+v", r)
		}
	}
	// The cycle: ship, then the colonies in list order, then the ship.
	ship, err := wm.EnterShip()
	if err != nil {
		t.Fatal(err)
	}
	cur := ship
	for i, want := range []string{rows[0].ID, rows[1].ID, ""} {
		id, ok := wm.nextColony(cur)
		if !ok || id != want {
			t.Fatalf("stop %d: %q, want %q", i, id, want)
		}
		cur.leaveLevel()
		if cur, err = wm.openColony(id); err != nil {
			t.Fatal(err)
		}
	}
	if cur != soleShip(wm).ms {
		t.Fatal("the cycle did not come back to the ship")
	}

	// A frozen colony is marked and thaws on view.
	cur.leaveLevel()
	if err := wm.Freeze(c.Locations[w.a], wm.loaded[w.a]); err != nil {
		t.Fatal(err)
	}
	var row colonyRow
	for _, r := range wm.colonies() {
		if r.ID == w.a {
			row = r
		}
	}
	if !row.Frozen || row.Headcount != 2 || !strings.Contains(colonyLabel(row), "[frozen]") {
		t.Fatalf("frozen row %+v", row)
	}
	if !wm.canView(c.Locations[w.a]) {
		t.Fatal("a frozen staffed colony cannot be viewed")
	}
	d := NewDashboardState(c, wm)
	d.selectTabByID("colonies")
	if d.tabs[d.active].id != "colonies" {
		t.Fatal("no Colonies tab")
	}
	cp := d.tabs[d.active].panel.(*coloniesPanel)
	for i, r := range cp.rows {
		if r.ID == w.a {
			cp.open(i)
		}
	}
	ms, ok := cp.Transition().(*MainState)
	if !ok || ms != wm.loaded[w.a] || countLevelColonists(ms.level, ms.colonyName()) != 2 {
		t.Fatalf("the Colonies row did not thaw the colony: %q", cp.status)
	}
	ms.leaveLevel()

	// An incident on the colony: View opens it, the ship stays.
	wm.incidents = append(wm.incidents, Incident{LocationID: w.a, Where: c.Locations[w.a].Name, Victim: "x"})
	got, err := wm.ViewIncident()
	if err != nil || got != wm.loaded[w.a] {
		t.Fatalf("incident View: %v", err)
	}
	if wm.ActiveIncident() != nil {
		t.Error("the incident is still up after View")
	}
	if soleShip(wm).orbitID != w.b || !wm.ViewedElsewhere() {
		t.Errorf("the ship moved: %q", soleShip(wm).orbitID)
	}
	if f := w.fuel(); f != fuel {
		t.Errorf("fuel %d, was %d", f, fuel)
	}
	got.leaveLevel()
	w.checkVisited(t)
}

// Leaving a view of a staffed world (to the dashboard, as the cycle does)
// keeps it loaded; leaving one whose crew are gone freezes it and puts its
// Visited back as it was.
func TestRemoteCommandLeavingAStaffedViewDoesNotFreeze(t *testing.T) {
	w := newRemoteWorld(t, 9)
	wm := w.wm
	ms, err := wm.ViewLocation(w.a)
	if err != nil {
		t.Fatal(err)
	}
	ms.openDashboard()
	if !wm.IsLoaded(w.a) {
		t.Fatal("a staffed colony was frozen when the viewer left it")
	}
	w.checkVisited(t)
}

// The tutorial keeps the ship's way: no View, no Colonies tab, no cycle,
// and the incident popup's View refuses.
func TestRemoteCommandHiddenInTutorial(t *testing.T) {
	useContentTables(t)
	loadTutorialData(t)
	isolateSettlements(t)
	c, wm, err := newExpedition("RemoteTut", 3, true)
	if err != nil {
		t.Fatal(err)
	}
	if !c.TutorialActive() {
		t.Skip("no tutorial")
	}
	if config.Global().ObserverMode {
		t.Skip("observer mode is on in the config")
	}
	if wm.viewOffered() || wm.remoteCommand() {
		t.Error("View is offered during the tutorial")
	}
	d := NewDashboardState(c, wm)
	for _, tab := range d.tabs {
		if tab.id == "colonies" {
			t.Error("Colonies tab during the tutorial")
		}
	}
	wm.incidents = append(wm.incidents, Incident{LocationID: "", Where: "The Ship", Victim: "x"})
	if _, err := wm.ViewIncident(); err == nil {
		t.Error("incident View during the tutorial")
	}
}
