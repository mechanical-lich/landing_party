package game

import (
	"fmt"
	"os"
	"sort"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/mlge/ecs"
)

// A world under a ship out of sight may be frozen past the loaded-planet
// cap (multiple_ships_plan.md, stage 6, decision 23), never one with the
// player's people on it, one viewed, or the ship in view's.

// withLoadedCap sets the loaded-planet cap for the test.
func withLoadedCap(t *testing.T, n int) {
	t.Helper()
	cfg := config.Global()
	was := cfg.MaxLoadedPlanets
	cfg.MaxLoadedPlanets = n
	t.Cleanup(func() { cfg.MaxLoadedPlanets = was })
}

// ownCampaignFolder gives the test's campaign a folder of its own, removed
// after: a campaign saved under the shared name ("Remote") leaves ship files
// that the next run of that name would resume its ships from.
func ownCampaignFolder(t *testing.T, c *campaign.Campaign) {
	t.Helper()
	c.Name = "Remote " + t.Name()
	t.Cleanup(func() { _ = os.RemoveAll(campaignRoot(c.Name)) })
}

// threeOrbits is newRemoteWorld with three ships: the first (in view) over
// b, a second over empty and a third over a, the colony.
func threeOrbits(t *testing.T) (*remoteWorld, *playerShip, *playerShip, *playerShip) {
	t.Helper()
	withLoadedCap(t, 10)
	w, first, second := twoShips(t, 42, "")
	ownCampaignFolder(t, w.c)
	third, err := w.wm.AddPlayerShip("")
	if err != nil {
		t.Fatal(err)
	}
	if err := w.wm.travel(second, w.empty); err != nil {
		t.Fatal(err)
	}
	if err := w.wm.travel(third, w.a); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{w.a, w.b, w.empty} {
		if !w.wm.IsLoaded(id) {
			t.Fatalf("setup: %s not loaded", id)
		}
	}
	if w.wm.viewedShip() != first || first.orbitID != w.b || second.orbitID != w.empty || third.orbitID != w.a {
		t.Fatalf("setup: orbits %q %q %q", first.orbitID, second.orbitID, third.orbitID)
	}
	return w, first, second, third
}

func TestWorldUnderShipOutOfSightFrozenPastCap(t *testing.T) {
	w, first, second, third := threeOrbits(t)
	wm := w.wm
	withLoadedCap(t, 2)
	if err := wm.enforceLoadedCap(); err != nil {
		t.Fatal(err)
	}
	// The colony (people on it) and the ship in view's world stay; the
	// world under the second ship, out of sight, is frozen.
	if !wm.IsLoaded(w.a) || !wm.IsLoaded(w.b) || wm.IsLoaded(w.empty) {
		t.Fatalf("loaded a %v b %v empty %v", wm.IsLoaded(w.a), wm.IsLoaded(w.b), wm.IsLoaded(w.empty))
	}
	if second.orbitID != "" || second.rec.LocationID != w.empty || third.orbitID != w.a || first.orbitID != w.b {
		t.Fatalf("orbits %q %q %q, second at %q", first.orbitID, second.orbitID, third.orbitID, second.rec.LocationID)
	}
	// The second comes into view: its world is built again and it is in
	// orbit; the first, now out of sight, lets its world go.
	if err := wm.ViewShip(second.rec.ID); err != nil {
		t.Fatal(err)
	}
	if second.orbitID != w.empty || !wm.IsLoaded(w.empty) || wm.Current() != wm.loaded[w.empty] {
		t.Fatalf("second's orbit %q, empty loaded %v", second.orbitID, wm.IsLoaded(w.empty))
	}
	if wm.IsLoaded(w.b) || first.orbitID != "" || !wm.IsLoaded(w.a) {
		t.Fatalf("b loaded %v, first's orbit %q, a loaded %v", wm.IsLoaded(w.b), first.orbitID, wm.IsLoaded(w.a))
	}
	// Aboard the first again by its stop: its world comes back.
	if _, err := wm.enterShipByID(first.rec.ID); err != nil {
		t.Fatal(err)
	}
	if first.orbitID != w.b || !wm.IsLoaded(w.b) {
		t.Fatalf("first's orbit %q", first.orbitID)
	}
}

func TestWorldUnderShipNeverFrozenWhenViewedOrPeopled(t *testing.T) {
	w, _, second, _ := threeOrbits(t)
	wm := w.wm
	// Viewed by remote command: kept.
	if _, err := wm.ViewLocation(w.empty); err != nil {
		t.Fatal(err)
	}
	withLoadedCap(t, 2)
	if err := wm.enforceLoadedCap(); err != nil {
		t.Fatal(err)
	}
	if !wm.IsLoaded(w.empty) || second.orbitID != w.empty {
		t.Fatalf("a viewed world was frozen")
	}
	wm.EndView()
	// Someone of the player's on it: kept (the viewer leaving freezes a
	// world nobody is on and no ship is over; this one has a ship over it).
	if !wm.IsLoaded(w.empty) {
		t.Fatal("left by the viewer, the world under a ship went")
	}
	ms := wm.loaded[w.empty]
	e := multiWorker(t, ms, 5, 5)
	if err := wm.enforceLoadedCap(); err != nil {
		t.Fatal(err)
	}
	if !wm.IsLoaded(w.empty) {
		t.Fatal("a world with one of the player's people on it was frozen")
	}
	ms.level.RemoveEntity(e)
	if err := wm.enforceLoadedCap(); err != nil {
		t.Fatal(err)
	}
	if wm.IsLoaded(w.empty) {
		t.Fatal("emptied, the world under a ship out of sight stayed past the cap")
	}
}

// worldPrint is what a world holds, to compare across a freeze: every
// entity's blueprint and tile, and the colony's stores.
func worldPrint(ms *MainState) []string {
	var out []string
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if e == nil {
				continue
			}
			x, y, z, _ := posOf(e)
			out = append(out, fmt.Sprintf("%s@%d,%d,%d", e.Blueprint, x, y, z))
		}
	}
	sort.Strings(out)
	sum := storage.Summarize(storage.LevelProvider{Level: ms.level}, []string{ms.colonyName()})
	out = append(out, fmt.Sprint(sum))
	return out
}

func TestWorldUnderShipFreezeRoundTrip(t *testing.T) {
	w, first, second, third := threeOrbits(t)
	wm := w.wm
	// The colony on a goes up to the third ship: a was staffed, and is
	// emptied.
	if err := wm.ViewShip(third.rec.ID); err != nil {
		t.Fatal(err)
	}
	ms := wm.loaded[w.a]
	workers := colonyWorkers(ms)
	if len(workers) == 0 {
		t.Fatal("setup: nobody on the colony")
	}
	for _, e := range workers {
		if err := wm.BeamUp(e); err != nil {
			t.Fatal(err)
		}
	}
	if isStaffed(ms) || len(ms.people()) > 0 {
		t.Fatal("setup: a still peopled")
	}
	before := worldPrint(ms)
	// Out of sight, past the cap: a and empty go, b (the ship in view's) stays.
	if err := wm.ViewShip(first.rec.ID); err != nil {
		t.Fatal(err)
	}
	withLoadedCap(t, 1)
	if err := wm.enforceLoadedCap(); err != nil {
		t.Fatal(err)
	}
	if wm.IsLoaded(w.a) || wm.IsLoaded(w.empty) || !wm.IsLoaded(w.b) || third.orbitID != "" || second.orbitID != "" {
		t.Fatalf("loaded a %v empty %v b %v", wm.IsLoaded(w.a), wm.IsLoaded(w.empty), wm.IsLoaded(w.b))
	}
	// In view again: a is built from its file as it was.
	if err := wm.ViewShip(third.rec.ID); err != nil {
		t.Fatal(err)
	}
	if third.orbitID != w.a || !wm.IsLoaded(w.a) {
		t.Fatalf("third's orbit %q", third.orbitID)
	}
	after := worldPrint(wm.loaded[w.a])
	if fmt.Sprint(before) != fmt.Sprint(after) {
		t.Fatalf("a changed across the freeze:\nbefore %v\nafter  %v", before, after)
	}
}

func TestWorldUnderShipFrozenAcrossSave(t *testing.T) {
	w, _, second, _ := threeOrbits(t)
	withLoadedCap(t, 2)
	if err := w.wm.enforceLoadedCap(); err != nil {
		t.Fatal(err)
	}
	if second.orbitID != "" || w.wm.IsLoaded(w.empty) {
		t.Fatal("setup: empty not frozen")
	}
	wm := reloadCampaign(t, w.wm)
	sh := wm.shipByID(second.rec.ID)
	if sh == nil || sh.rec.LocationID != w.empty || sh.orbitID != "" || wm.IsLoaded(w.empty) {
		t.Fatalf("after a load: second at %q orbit %q, empty loaded %v", sh.rec.LocationID, sh.orbitID, wm.IsLoaded(w.empty))
	}
	if !wm.IsLoaded(w.a) || !wm.IsLoaded(w.b) {
		t.Fatal("after a load: the others' worlds not loaded")
	}
	if err := wm.ViewShip(sh.rec.ID); err != nil {
		t.Fatal(err)
	}
	if sh.orbitID != w.empty || !wm.IsLoaded(w.empty) {
		t.Fatalf("in view after a load: orbit %q", sh.orbitID)
	}
}
