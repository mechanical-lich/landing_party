package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/storage"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

// Multiple ships, stage 3 (docs/brainstorm/multiple_ships_plan.md): every
// ship on the Star Map and selected there, several journeys at once with
// their own outcomes, the clock over all of them, and renaming a ship.

func fuelOf(sh *playerShip) int {
	return storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, "fuel")
}

// runOut runs every journey under way to its end (from near it: the days
// themselves are journey_test's).
func runOut(t *testing.T, wm *WorldManager) {
	t.Helper()
	for _, sh := range wm.ships {
		if tr := sh.transit(); tr != nil && tr.Ticks-tr.Done > 60 {
			tr.Done = tr.Ticks - 60
		}
	}
	for n := 0; wm.AnyInTransit() && n < 500; n++ {
		wm.TickBackground(nil)
	}
	if wm.AnyInTransit() {
		t.Fatal("a journey did not end")
	}
}

// Two ships under way at once, one at regular speed and one by FTL: each
// pays its own fuel, wears its own shield, has its own journey and its own
// moments, and arrives where it was bound, named; the header line names
// the ship it is about.
func TestShipsJourneysAtOnce(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	f1, f2 := fuelOf(first), fuelOf(second)
	shield2 := second.shieldCondition()
	if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if err := wm.ViewShip(second.rec.ID); err != nil {
		t.Fatal(err)
	}
	if err := wm.BeginJourney(w.a, campaign.ModeFTL); err != nil {
		t.Fatalf("the second ship's journey with the first under way: %v", err)
	}
	t1, t2 := first.transit(), second.transit()
	if t1 == nil || t2 == nil || t1 == t2 || t1.Mode != campaign.ModeRegular || t2.Mode != campaign.ModeFTL || wm.underWay() != 2 {
		t.Fatalf("journeys %+v %+v", t1, t2)
	}
	if fuelOf(first) != f1-t1.Fuel || fuelOf(second) != f2-t2.Fuel || t2.Fuel == 0 {
		t.Errorf("fuel %d/%d, was %d/%d, paid %d/%d", fuelOf(first), fuelOf(second), f1, f2, t1.Fuel, t2.Fuel)
	}
	if second.shieldCondition() >= shield2 && second.hasShieldRun() {
		t.Error("the FTL hop did not wear the second ship's shield")
	}
	if len(t1.Events) != 0 || len(t2.Events) == 0 {
		t.Errorf("moments: regular %d, FTL %d", len(t1.Events), len(t2.Events))
	}
	if l := wm.transitLine(); !strings.HasPrefix(l, "In transit to ") || !strings.Contains(l, "(2 under way)") {
		t.Errorf("transit line %q", l)
	}
	if err := wm.ViewShip(first.rec.ID); err != nil {
		t.Fatal(err)
	}
	if l := wm.transitLine(); !strings.HasPrefix(l, "In transit to ") {
		t.Errorf("transit line %q with the first in view", l)
	}
	// Another ship's journey, with the ship in view at a place: by name.
	second.rec.Transit, second.rec.LocationID = nil, w.b
	if l := wm.transitLine(); !strings.HasPrefix(l, "In transit") {
		t.Errorf("transit line %q", l)
	}
	first.rec.Transit, first.rec.LocationID, second.rec.Transit, second.rec.LocationID = nil, w.b, t2, ""
	if l := wm.transitLine(); !strings.HasPrefix(l, second.title()+": In transit") {
		t.Errorf("transit line %q for another ship's journey", l)
	}
	first.rec.Transit, first.rec.LocationID = t1, ""
	runOut(t, wm)
	if first.rec.LocationID != w.empty || first.orbitID != w.empty || second.rec.LocationID != w.a || second.orbitID != w.a {
		t.Errorf("arrived: first at %q (orbit %q), second at %q (orbit %q)", first.rec.LocationID, first.orbitID, second.rec.LocationID, second.orbitID)
	}
	if !wm.TakeArrived() || wm.arrivedShip == "" {
		t.Error("no arrival news")
	}
}

// Arrival is news: an arrival ends the player's fast forward while another
// ship is still under way; it can be set again.
func TestShipsArrivalStopsFastForward(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	_ = wm.ViewShip(second.rec.ID)
	if err := wm.BeginJourney(w.a, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	second.transit().Done = 0
	first.transit().Done = first.transit().Ticks - 5
	wm.SetFastForward(true)
	for i := 0; i < 10; i++ {
		wm.TickBackground(nil)
	}
	if first.rec.InTransit() || !second.rec.InTransit() {
		t.Fatal("setup: the first did not arrive alone")
	}
	if wm.fastForward {
		t.Error("an arrival did not end the fast forward")
	}
	wm.SetFastForward(true)
	if !wm.FastForwarding() {
		t.Error("cannot fast forward the journey still under way")
	}
}

// An encounter met while another awaits its answer waits its turn.
func TestShipsEncountersInTurn(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	wm, c := w.wm, w.c
	var doctrine string
	for key := range campaign.LoadFactionData().Doctrines {
		doctrine = key
		break
	}
	a := &campaign.Encounter{FleetID: "f1", Doctrine: doctrine, LocationID: w.b, ShipID: first.rec.ID}
	b := &campaign.Encounter{FleetID: "f2", Doctrine: doctrine, LocationID: w.b, ShipID: second.rec.ID}
	wm.noteInterception(a)
	wm.noteInterception(b)
	if c.Encounter != a || len(wm.encQueue) != 1 {
		t.Fatalf("encounter %v, queue %d", c.Encounter, len(wm.encQueue))
	}
	a.Answer, a.Outcome = campaign.AnswerEvade, "evaded"
	wm.nextQueuedEncounter()
	if c.Encounter != b || len(wm.encQueue) != 0 || wm.encounterShip(c.Encounter) != second {
		t.Errorf("the second encounter did not come up: %v", c.Encounter)
	}
}

// The Star Map selects a ship: Next ship and a click on its marker bring it
// into view, and the map plans for it.
func TestStarMapSelectsShip(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	_ = wm.setViewShip(second.rec.ID)
	if err := wm.Travel(w.empty); err != nil { // the second ship elsewhere
		t.Fatal(err)
	}
	_ = wm.setViewShip(first.rec.ID)
	d := NewDashboardState(w.c, wm)
	p := d.starMapPanel()
	p.nextShip()
	if wm.viewedShip() != second || p.ship() != second || p.shipPlace() != w.empty || p.selectedLocation() == nil || p.selectedLocation().ID != w.empty {
		t.Fatalf("Next ship: in view %s, place %q", wm.viewedShip().title(), p.shipPlace())
	}
	x, y, ok := p.shipPoint(first)
	if !ok || !p.hitShip(int(x), int(y)) || wm.viewedShip() != first {
		t.Error("a click on the first ship's marker did not select it")
	}
}

// One ship: no Next ship, no markers to click, the journey drawn as before.
func TestStarMapOneShip(t *testing.T) {
	w := newRemoteWorld(t, 42)
	p := NewDashboardState(w.c, w.wm).starMapPanel()
	x, y, _ := p.shipPoint(soleShip(w.wm))
	if p.hitShip(int(x), int(y)) || w.wm.underWay() != 0 {
		t.Error("a ship marker hit with one ship")
	}
}

// Renaming: the ship's own name changes, its settlement's does not; empty,
// too long and taken names are refused; it is saved.
func TestRenameShip(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	settled := second.name()
	if err := wm.RenameShip(second.rec.ID, "  Second   Wind "); err != nil {
		t.Fatal(err)
	}
	if second.title() != "Second Wind" || second.name() != settled {
		t.Errorf("renamed %q (settlement %q)", second.title(), second.name())
	}
	for _, bad := range []string{"", "   ", strings.Repeat("x", shipNameMax+1), strings.ToLower(first.title())} {
		if err := wm.RenameShip(second.rec.ID, bad); err == nil {
			t.Errorf("renamed to %q", bad)
		}
	}
	// The Ships tab renames the ship in view.
	_ = wm.setViewShip(first.rec.ID)
	sp := newShipsPanel(w.c, wm)
	if sp.nameInput.Text != first.title() {
		t.Errorf("name field %q", sp.nameInput.Text)
	}
	sp.nameInput.SetText("Old Faithful")
	sp.rename()
	if first.title() != "Old Faithful" {
		t.Errorf("the Ships tab's rename gave %q (%s)", first.title(), sp.status)
	}
	loaded := saveAndLoad(t, wm)
	if loaded.ships[0].title() != "Old Faithful" || loaded.ships[1].title() != "Second Wind" {
		t.Errorf("names after loading %q, %q", loaded.ships[0].title(), loaded.ships[1].title())
	}
}

// The dashboard's header fits left of To Site at its longest: a name at
// the rename limit, a long destination, three ships under way.
func TestDashboardHeaderFits(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	third, err := wm.AddPlayerShip("")
	if err != nil {
		t.Fatal(err)
	}
	dest := w.c.Locations[w.empty]
	dest.Name = strings.Repeat("Longwater ", 5)[:48]
	for _, sh := range []*playerShip{third, second, first} {
		_ = wm.setViewShip(sh.rec.ID)
		if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
			t.Fatal(err)
		}
	}
	if err := wm.RenameShip(first.rec.ID, strings.Repeat("W", shipNameMax)); err != nil {
		t.Fatal(err)
	}
	d := NewDashboardState(w.c, wm)
	line := d.headerLine()
	if wd, _ := mlge_text.Measure(line, 14); int(wd) > d.headerRoom() || line == "" {
		t.Errorf("header %q is %.0f wide, room %d", line, wd, d.headerRoom())
	}
	if !strings.HasPrefix(line, first.title()) {
		t.Errorf("the header lost the ship's name: %q", line)
	}
	if full := wm.transitLine(); !strings.Contains(full, dest.Name) || !strings.Contains(full, "(3 under way)") {
		t.Errorf("the full journey line %q", full)
	}
}

// placedShipLabels is drawShips' labels, in its order.
func placedShipLabels(p *starMapPanel) ([]labelRect, []labelRect) {
	world := p.worldLabelRects()
	taken := append([]labelRect(nil), world...)
	var ships []labelRect
	for _, sh := range p.wm.ships {
		if sx, sy, ok := p.shipPoint(sh); ok {
			x, y, w := p.labelSpot(sh.title(), sx, sy, &taken)
			ships = append(ships, labelRect{x, y, w, 12})
		}
	}
	return world, ships
}

// Ship names on the map do not cover each other or a world's name: three
// ships at one world, and one of them just leaving.
func TestStarMapShipLabelsApart(t *testing.T) {
	playedJourneys(t)
	w, first, _ := twoShips(t, 42, "")
	wm := w.wm
	if _, err := wm.AddPlayerShip("military"); err != nil {
		t.Fatal(err)
	}
	p := NewDashboardState(w.c, wm).starMapPanel()
	check := func(when string) {
		t.Helper()
		world, ships := placedShipLabels(p)
		for i, a := range ships {
			for j, b := range ships {
				if i < j && a.overlaps(b) {
					t.Errorf("%s: ship labels %d and %d overlap: %v %v", when, i, j, a, b)
				}
			}
			for _, wl := range world {
				if a.overlaps(wl) {
					t.Errorf("%s: ship label %d covers a world's name", when, i)
				}
			}
		}
		pts := map[[2]int]bool{}
		for _, sh := range wm.ships {
			x, y, _ := p.shipPoint(sh)
			k := [2]int{int(x), int(y)}
			if pts[k] {
				t.Errorf("%s: two ships' markers at one point", when)
			}
			pts[k] = true
		}
	}
	check("three at one world")
	_ = wm.setViewShip(first.rec.ID)
	if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	wm.TickBackground(nil)
	check("one leaving")
}
