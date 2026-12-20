package game

import (
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/storage"
)

// A ship's route (multiple_ships_plan.md, stage 6, decision 18): stops
// flown leg after leg with nobody looking, stopped short with a report
// when a leg cannot begin or something about the ship waits for the
// player; saved with the ship.

// legDone runs sh's journey under way to its end, from near it: the ship
// arrives, and goes on if its route says so.
func legDone(t *testing.T, wm *WorldManager, sh *playerShip) {
	t.Helper()
	tr := sh.transit()
	if tr == nil {
		t.Fatal("not under way")
	}
	if tr.Ticks-tr.Done > 60 {
		tr.Done = tr.Ticks - 60
	}
	for n := 0; sh.transit() == tr && n < 500; n++ {
		wm.TickBackground(nil)
	}
	if sh.transit() == tr {
		t.Fatal("the leg did not end")
	}
}

// lastReport is the newest line of sh's log, "" with none.
func lastReport(sh *playerShip) string {
	if n := len(sh.rec.Reports); n > 0 {
		return sh.rec.Reports[n-1].Text
	}
	return ""
}

// shipLogHas reports a line of sh's log containing part.
func shipLogHas(sh *playerShip, part string) bool {
	for _, r := range sh.rec.Reports {
		if strings.Contains(r.Text, part) {
			return true
		}
	}
	return false
}

// The second ship is given a route of two stops and Return, and is left:
// out of sight it flies each leg, and ends where it began, its route done.
func TestRouteFliesItsStopsOutOfSight(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm := w.wm
	start := second.rec.LocationID
	if _, err := wm.TransferCargo(first.rec.ID, second.rec.ID, "fuel", 100); err != nil {
		t.Fatal(err)
	}
	if err := wm.ViewShip(second.rec.ID); err != nil {
		t.Fatal(err)
	}
	if err := wm.AddStop(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if !second.rec.InTransit() || second.transit().To != w.empty || second.rec.RouteFrom != start {
		t.Fatalf("the first stop: transit %+v, from %q", second.transit(), second.rec.RouteFrom)
	}
	if err := wm.AddStop(w.a, campaign.ModeFTL); err != nil {
		t.Fatal(err)
	}
	if err := wm.AddStop(w.a, campaign.ModeFTL); err == nil {
		t.Error("the same stop twice in a row")
	}
	if err := wm.ReturnStop(campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	want := []campaign.RouteStop{{To: w.a, Mode: campaign.ModeFTL}, {To: start, Mode: campaign.ModeRegular}}
	if len(second.rec.Route) != 2 || second.rec.Route[0] != want[0] || second.rec.Route[1] != want[1] {
		t.Fatalf("route %+v, want %+v", second.rec.Route, want)
	}
	if got := wm.routeLine(second); !strings.HasPrefix(got, "then ") || strings.Count(got, ",") != 1 {
		t.Errorf("route line %q", got)
	}
	// Out of sight: the first ship in view.
	if err := wm.ViewShip(first.rec.ID); err != nil {
		t.Fatal(err)
	}
	legDone(t, wm, second)
	if tr := second.transit(); tr == nil || tr.From != w.empty || tr.To != w.a || tr.Mode != campaign.ModeFTL || len(second.rec.Route) != 1 {
		t.Fatalf("after the first stop: transit %+v, route %+v", tr, second.rec.Route)
	}
	legDone(t, wm, second)
	if tr := second.transit(); tr == nil || tr.To != start || tr.Mode != campaign.ModeRegular || len(second.rec.Route) != 0 {
		t.Fatalf("after the second stop: transit %+v, route %+v, at %q, last %q", tr, second.rec.Route, second.rec.LocationID, lastReport(second))
	}
	legDone(t, wm, second)
	if second.rec.InTransit() || second.rec.LocationID != start || len(second.rec.Route) != 0 || second.rec.RouteFrom != "" {
		t.Fatalf("at the end: at %q, route %+v from %q", second.rec.LocationID, second.rec.Route, second.rec.RouteFrom)
	}
	if first.rec.InTransit() || first.rec.LocationID != w.b {
		t.Errorf("the first ship moved: %q", first.rec.LocationID)
	}
	// The log names each arrival and departure.
	for _, part := range []string{"Under way to", "arrived at"} {
		if !shipLogHas(second, part) {
			t.Errorf("the log has no %q: %+v", part, second.rec.Reports)
		}
	}
}

// A stop on the way keeps the player's fast forward; the last ends it.
func TestRouteKeepsFastForwardOnTheWay(t *testing.T) {
	playedJourneys(t)
	w, _, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm := w.wm
	_ = wm.ViewShip(second.rec.ID)
	if err := wm.AddStop(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if err := wm.AddStop(w.a, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	wm.SetFastForward(true)
	legDone(t, wm, second)
	if !wm.fastForward {
		t.Error("a stop on the way ended the fast forward")
	}
	legDone(t, wm, second)
	if wm.fastForward || second.rec.LocationID != w.a {
		t.Errorf("the last stop: fast forward %v, at %q", wm.fastForward, second.rec.LocationID)
	}
}

// A leg that cannot be paid for stops the route short where the ship is,
// with a report that ends the fast forward.
func TestRouteStopsShortWithoutFuel(t *testing.T) {
	playedJourneys(t)
	w, _, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm := w.wm
	_ = wm.ViewShip(second.rec.ID)
	if err := wm.AddStop(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if err := wm.AddStop(w.a, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	// The hold emptied of fuel while under way.
	hold := storage.ShipProvider{Level: second.level()}
	storage.Deduct(hold, []string{second.name()}, map[string]int{"fuel": fuelOf(second)})
	wm.SetFastForward(true)
	legDone(t, wm, second)
	if second.rec.InTransit() || second.rec.LocationID != w.empty || len(second.rec.Route) != 0 {
		t.Fatalf("at %q, under way %v, route %+v", second.rec.LocationID, second.rec.InTransit(), second.rec.Route)
	}
	if !strings.Contains(lastReport(second), "route stopped") || !strings.Contains(lastReport(second), "fuel") {
		t.Errorf("report %q", lastReport(second))
	}
	if wm.fastForward {
		t.Error("the fast forward ran on")
	}
}

// An encounter the ship met waits for the player: the route stops there.
func TestRouteStopsForAnEncounter(t *testing.T) {
	playedJourneys(t)
	w, _, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm, c := w.wm, w.c
	_ = wm.ViewShip(second.rec.ID)
	if err := wm.AddStop(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if err := wm.AddStop(w.a, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	var doctrine string
	for _, key := range sortedDoctrines() {
		doctrine = key
		break
	}
	second.transit().Met = &campaign.Encounter{FleetID: "f9", Doctrine: doctrine, LocationID: w.empty, ShipID: second.rec.ID}
	legDone(t, wm, second)
	if !c.Encounter.Pending() || second.rec.InTransit() || len(second.rec.Route) != 0 {
		t.Fatalf("encounter %+v, under way %v, route %+v", c.Encounter, second.rec.InTransit(), second.rec.Route)
	}
	if !strings.Contains(lastReport(second), "a ship met on the way") {
		t.Errorf("report %q", lastReport(second))
	}
}

// A route, a log with unread lines and an encounter waiting its turn are
// saved and loaded.
func TestRouteLogAndQueueSaved(t *testing.T) {
	playedJourneys(t)
	w, _, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	wm := w.wm
	_ = wm.ViewShip(second.rec.ID)
	if err := wm.AddStop(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if err := wm.AddStop(w.a, campaign.ModeFTL); err != nil {
		t.Fatal(err)
	}
	wm.logShip(second, "A line not yet read.", false)
	second.rec.Reports[0].Read = true
	unread := second.rec.UnreadReports()
	reports := len(second.rec.Reports)
	q := &campaign.Encounter{FleetID: "f9", Doctrine: "mirror", LocationID: w.a, ShipID: second.rec.ID}
	w.c.EncounterQueue = []*campaign.Encounter{q}
	loaded := reloadCampaign(t, wm)
	sh := loaded.shipByID(second.rec.ID)
	if sh == nil || !sh.rec.InTransit() || len(sh.rec.Route) != 1 || sh.rec.Route[0].To != w.a || sh.rec.RouteFrom != w.b {
		t.Fatalf("route after a load: %+v from %q", sh.rec.Route, sh.rec.RouteFrom)
	}
	if len(sh.rec.Reports) != reports || sh.rec.UnreadReports() != unread || unread == 0 {
		t.Errorf("log after a load: %d lines, %d unread; was %d, %d", len(sh.rec.Reports), sh.rec.UnreadReports(), reports, unread)
	}
	if len(loaded.Campaign.EncounterQueue) != 1 || loaded.Campaign.EncounterQueue[0].FleetID != "f9" {
		t.Errorf("queue after a load: %+v", loaded.Campaign.EncounterQueue)
	}
}

// sortedDoctrines is the factions' doctrine keys in order.
func sortedDoctrines() []string {
	var out []string
	for key := range campaign.LoadFactionData().Doctrines {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}
