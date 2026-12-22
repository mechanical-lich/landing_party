package game

import (
	"encoding/json"
	"math"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/storage"
)

// Multiple ships, stage 1 (docs/brainstorm/multiple_ships_plan.md): a run
// holds a list of one ship; where the ship is stands apart from what the
// player is looking at; the campaign saves its ships as a list.

// saveAndLoad saves wm's campaign from what the player is looking at, drops
// the live settlements as a new process would, and loads and resumes it as
// the title screen's Load does, in a working folder of the test's own.
func saveAndLoad(t *testing.T, wm *WorldManager) *WorldManager {
	t.Helper()
	t.Chdir(t.TempDir()) // the saves go in a folder of the test's own
	if err := wm.SaveCampaign(wm.Current()); err != nil {
		t.Fatalf("save: %v", err)
	}
	settlement.Settlements = make(map[string]*settlement.Settlement) // a new process
	c, err := LoadCampaign(wm.Campaign.Name)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	c.BindQuests()
	loaded := NewWorldManager(c)
	if err := loaded.EnterStartingOrbit(); err != nil {
		t.Fatalf("orbit: %v", err)
	}
	return loaded
}

// shipSnap is what one ship is, for comparing a run before and after a
// load: its saved record whole, and what its level holds.
type shipSnap struct {
	Record  string
	Awake   []string
	Asleep  int
	Dark    int
	Fuel    int
	Shield  int
	Ambient int
	Orbit   string
	InView  bool
}

func snapShips(t *testing.T, wm *WorldManager) []shipSnap {
	t.Helper()
	var out []shipSnap
	for _, sh := range wm.ships {
		raw, err := json.Marshal(sh.rec)
		if err != nil {
			t.Fatal(err)
		}
		s := shipSnap{Record: string(raw), Asleep: sh.sleepersLeft(), Shield: sh.shieldCondition(),
			Ambient: sh.level().FixedAmbient, Orbit: sh.orbitID, InView: sh == wm.viewedShip()}
		for _, e := range sh.colonists() {
			s.Awake = append(s.Awake, colonistName(e))
		}
		sort.Strings(s.Awake)
		for _, p := range sh.pods() {
			if components.StasisPodOf(p).Unpowered {
				s.Dark++
			}
		}
		s.Fuel = storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, "fuel")
		out = append(out, s)
	}
	return out
}

// checkRoundTrip saves and loads wm and fails on any ship that came back
// different. It returns the loaded run.
func checkRoundTrip(t *testing.T, wm *WorldManager) *WorldManager {
	t.Helper()
	before := snapShips(t, wm)
	loaded := saveAndLoad(t, wm)
	after := snapShips(t, loaded)
	if len(before) != 1 || len(after) != len(before) {
		t.Fatalf("ships: %d before, %d after; want one", len(before), len(after))
	}
	for i := range before {
		b, a := before[i], after[i]
		if b.Record != a.Record || strings.Join(b.Awake, ",") != strings.Join(a.Awake, ",") || b.Asleep != a.Asleep ||
			b.Dark != a.Dark || b.Fuel != a.Fuel || b.Shield != a.Shield || b.Ambient != a.Ambient || b.Orbit != a.Orbit || b.InView != a.InView {
			t.Errorf("ship %d came back different:\nbefore %+v\nafter  %+v", i, b, a)
		}
	}
	if loaded.Campaign.Version != campaign.CampaignVersion {
		t.Errorf("version %d, want %d", loaded.Campaign.Version, campaign.CampaignVersion)
	}
	assertShipAlive(t, loaded)
	return loaded
}

// Aboard with people awake, in orbit of a world: the ship, its awake and its
// orbit come back as they were.
func TestShipsSaveAwakeInOrbit(t *testing.T) {
	w := newRemoteWorld(t, 41) // people awake aboard, the ship over b
	if len(soleShip(w.wm).colonists()) == 0 || soleShip(w.wm).orbitID != w.b {
		t.Fatalf("setup: %d awake, orbit %q", len(soleShip(w.wm).colonists()), soleShip(w.wm).orbitID)
	}
	soleShip(w.wm).rec.AirWear = 12.5 // life support's condition is saved
	loaded := checkRoundTrip(t, w.wm)
	if loaded.Current() == nil || loaded.Current().locationID != w.b {
		t.Error("the ship in view is not back in orbit of b")
	}
	if got := soleShip(loaded).rec.AirWear; got != 12.5 {
		t.Errorf("life support worn %v after a load, want 12.5", got)
	}
}

// Everyone asleep, adrift at the Wreck Site: no one awake, every sleeper
// still in their pod.
func TestShipsSaveAllAsleep(t *testing.T) {
	noWakeOnSeed(t)
	useContentTables(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("Asleep", 43, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(soleShip(wm).colonists()) != 0 || soleShip(wm).sleepersLeft() == 0 || !c.ShipAdrift(runShip(c)) {
		t.Fatal("setup: want everyone asleep, adrift")
	}
	loaded := checkRoundTrip(t, wm)
	if loaded.Current() != nil {
		t.Error("in orbit after loading a ship adrift")
	}
}

// In transit, in each mode: the journey comes back whole and runs on to
// arrive at the same tick.
func TestShipsSaveInTransit(t *testing.T) {
	for _, mode := range []string{campaign.ModeFTL, campaign.ModeRegular} {
		t.Run(mode, func(t *testing.T) {
			playedJourneys(t)
			loadTutorialData(t) // the maps and scenarios, for the level arrived at
			c, wm := livesExpedition(t, 36)
			if err := wm.BeginJourney(c.StartID, mode); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 10; i++ {
				wm.TickBackground(nil)
			}
			tr := runShip(c).Transit
			if tr == nil || tr.Mode != mode {
				t.Fatalf("setup: transit %+v", tr)
			}
			left := tr.Left()
			loaded := checkRoundTrip(t, wm)
			sh := soleShip(loaded)
			if !sh.rec.InTransit() || loaded.Current() != nil {
				t.Fatal("not in transit after loading")
			}
			n := 0
			for sh.rec.InTransit() && n <= left {
				loaded.TickBackground(nil)
				n++
			}
			if n != left || sh.rec.LocationID != c.StartID || sh.orbitID != c.StartID {
				t.Errorf("arrived after %d ticks at %q (orbit %q), want %d at %q", n, sh.rec.LocationID, sh.orbitID, left, c.StartID)
			}
		})
	}
}

// The opening's damage unrepaired: the drive down, its part's world, the
// dead, the dark pods and the auxiliary light come back.
func TestShipsSaveOpeningUnrepaired(t *testing.T) {
	c, wm := newOpeningRun(t, 3)
	if !runShip(c).DriveDown() {
		t.Fatal("setup: the drive is not down")
	}
	sealed := shipCount(wm, sealedDoorBlueprint)
	loaded := checkRoundTrip(t, wm)
	s := runShip(loaded.Campaign)
	if !s.DriveDown() || s.Opening.PartAt != c.StartID || len(s.Opening.Dead) != len(runShip(c).Opening.Dead) {
		t.Errorf("opening came back %+v", s.Opening)
	}
	if got := shipCount(loaded, sealedDoorBlueprint); got != sealed || sealed == 0 {
		t.Errorf("sealed doors %d, want %d", got, sealed)
	}
	if openingRefuses(s, campaign.ModeFTL) == "" {
		t.Error("FTL offered with the drive down after a load")
	}
}

// People on a world by remote command, the ship elsewhere: the colony comes
// back loaded and staffed, the ship where it was. The view is saved (stage
// 2, decision 11): until the title's ResumeView opens it the run is on its
// ship with no world in view; ResumeView opens the world viewed, and it can
// be viewed again.
func TestShipsSaveRemoteCommand(t *testing.T) {
	w := newRemoteWorld(t, 42)
	if _, err := w.wm.ViewLocation(w.a); err != nil {
		t.Fatal(err)
	}
	if !w.wm.ViewedElsewhere() {
		t.Fatal("setup: not viewing a world the ship is not over")
	}
	loaded := checkRoundTrip(t, w.wm)
	if !loaded.IsLoaded(w.a) || !loaded.staffedWorld(w.a) {
		t.Fatal("the colony on a did not come back staffed")
	}
	if loaded.Viewing() != "" || loaded.viewedShip() != soleShip(loaded) {
		t.Errorf("view after load: world %q, ship %v", loaded.Viewing(), loaded.viewedShip())
	}
	if loaded.Campaign.ViewWorld != w.a {
		t.Errorf("saved world viewed %q, want a", loaded.Campaign.ViewWorld)
	}
	if ms := loaded.ResumeView(); ms == nil || ms != loaded.loaded[w.a] || loaded.Viewing() != w.a {
		t.Errorf("the run did not open on a: viewing %q", loaded.Viewing())
	}
	if _, err := loaded.ViewLocation(w.a); err != nil || !loaded.ViewedElsewhere() {
		t.Errorf("view a again: %v, elsewhere %v", err, loaded.ViewedElsewhere())
	}
	if r := loaded.shipAwayReason(); !strings.Contains(r, loaded.Campaign.Locations[w.b].Name) {
		t.Errorf("away reason %q does not name where the ship is", r)
	}
}

// Where the ship is and what the player looks at differ under remote
// command: each reader follows the one it means.
func TestShipPlaceApartFromView(t *testing.T) {
	w := newRemoteWorld(t, 42)
	c, wm := w.c, w.wm
	sh := soleShip(wm)
	if _, err := wm.ViewLocation(w.a); err != nil {
		t.Fatal(err)
	}
	// The view: the world a.
	if wm.Viewing() != w.a || !wm.ViewedElsewhere() {
		t.Errorf("viewing %q, elsewhere %v; want a", wm.Viewing(), wm.ViewedElsewhere())
	}
	if l := wm.viewLabel(wm.loaded[w.a]); !strings.Contains(l, "SHIP AT "+c.Locations[w.b].Name) {
		t.Errorf("view label %q", l)
	}
	// The ship's place: b, its orbit, where the ship's actions reach.
	if sh.rec.LocationID != w.b || sh.orbitID != w.b || wm.Current() != wm.loaded[w.b] {
		t.Errorf("ship at %q, orbit %q", sh.rec.LocationID, sh.orbitID)
	}
	if !c.ShipAt(campaign.OwnerPlayer, w.b) || c.ShipAt(campaign.OwnerPlayer, w.a) {
		t.Error("ShipAt follows the view")
	}
	if wm.currentColonyName() != locationColonyName(c, c.Locations[w.b]) {
		t.Errorf("the beam's colony is %q, not b's", wm.currentColonyName())
	}
	rows := map[string]bool{}
	for _, r := range wm.colonies() {
		rows[r.ID] = r.ShipHere
	}
	if rows[w.a] {
		t.Error("the colonies list puts the ship over a")
	}
	if wm.shipAwayReason() == "" {
		t.Error("the ship's actions offered on a world it is not over")
	}
	if err := wm.BeamUp(w.colony[0]); err == nil {
		t.Error("beamed up from a world the ship is not over")
	}
	// Ending the view freezes nothing the ship orbits, and keeps a staffed
	// world.
	wm.EndView()
	if wm.Viewing() != "" || !wm.IsLoaded(w.a) || !wm.IsLoaded(w.b) || sh.orbitID != w.b {
		t.Errorf("after the view: viewing %q, a loaded %v, b loaded %v, orbit %q", wm.Viewing(), wm.IsLoaded(w.a), wm.IsLoaded(w.b), sh.orbitID)
	}
	// Aboard: the view is the ship, nothing on a world; the ship still
	// orbits b.
	if _, err := wm.EnterShip(); err != nil {
		t.Fatal(err)
	}
	if wm.Viewing() != "" || wm.ViewedElsewhere() || sh.orbitID != w.b || wm.Current() == nil {
		t.Errorf("aboard: viewing %q, orbit %q", wm.Viewing(), sh.orbitID)
	}
	// To Site: the view is the world the ship is over.
	if _, err := wm.EnterCurrent(); err != nil {
		t.Fatal(err)
	}
	if wm.Viewing() != w.b || wm.ViewedElsewhere() || wm.shipAwayReason() != "" {
		t.Errorf("on site: viewing %q, elsewhere %v", wm.Viewing(), wm.ViewedElsewhere())
	}
}

// In transit, viewing a colony: no orbit, the ship is at neither end (owner,
// 2026-12-13) but somewhere along the way, the view is the colony.
func TestShipInTransitApartFromView(t *testing.T) {
	playedJourneys(t)
	w := newRemoteWorld(t, 42)
	c, wm := w.c, w.wm
	sh := soleShip(wm)
	if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if !sh.rec.InTransit() || sh.orbitID != "" || wm.Current() != nil {
		t.Fatalf("setup: transit %v orbit %q", sh.rec.InTransit(), sh.orbitID)
	}
	if _, err := wm.ViewLocation(w.a); err != nil {
		t.Fatal(err)
	}
	if wm.Viewing() != w.a || !wm.ViewedElsewhere() {
		t.Errorf("viewing %q", wm.Viewing())
	}
	if sh.rec.LocationID != "" || sh.rec.Transit.From != w.b || c.ShipAt(campaign.OwnerPlayer, w.b) || c.ShipAt(campaign.OwnerPlayer, w.empty) {
		t.Errorf("ship's place %q (left %q) while under way, want neither end", sh.rec.LocationID, sh.rec.Transit.From)
	}
	if r := wm.shipAwayReason(); r != "The ship is in transit." {
		t.Errorf("away reason %q while under way", r)
	}
	if l := wm.viewLabel(wm.loaded[w.a]); !strings.HasSuffix(l, "IN TRANSIT") {
		t.Errorf("view label %q while under way", l)
	}
	from, to := c.Locations[w.b], c.Locations[w.empty]
	for i := 0; i < sh.rec.Transit.Ticks/2-sh.rec.Transit.Done; i++ {
		wm.TickBackground(nil)
	}
	tr := sh.rec.Transit
	k := float64(tr.Done) / float64(tr.Ticks)
	x, y, ok := c.ShipXY(sh.rec)
	mx, my := from.X+(to.X-from.X)*k, from.Y+(to.Y-from.Y)*k
	if !ok || tr.Done == 0 || k >= 1 || math.Abs(x-mx) > 0.01 || math.Abs(y-my) > 0.01 {
		t.Errorf("%.0f%% along the ship is at (%.1f, %.1f), want (%.1f, %.1f)", k*100, x, y, mx, my)
	}
	if rows := wm.colonies(); len(rows) > 0 {
		for _, r := range rows {
			if r.ShipHere {
				t.Errorf("the colonies list puts the travelling ship over %s", r.ID)
			}
		}
	}
	if !wm.AnyInTransit() || wm.AutoForward() {
		t.Error("the clock does not see the journey, or runs it by itself with people awake")
	}
}

// A run whose race has no ship of its own (the hive, the autonz) and an
// observer run have no ship: an empty list, no ship level, nothing in view.
// The ship's orders answer that there is none. The greys' ship is a saucer
// of theirs, the run's one ship. The list is saved and loads.
func TestShiplessRunsHaveNoShip(t *testing.T) {
	t.Run("hive", func(t *testing.T) { checkNoShipRun(t, "hive") })
	t.Run("autonz", func(t *testing.T) { checkNoShipRun(t, "autonz") })
	t.Run("observer", func(t *testing.T) {
		c, wm := observerRunWorld(t, 7, 0)
		checkNoShip(t, c, wm)
		saveAndLoadShips(t, wm)
	})
	t.Run("greyish", func(t *testing.T) {
		c, wm := greyRun(t, 7, 0)
		if len(c.ShipsOf(campaign.OwnerPlayer)) != 1 || len(wm.ships) != 1 || wm.viewedShip() != wm.ships[0] {
			t.Fatalf("ships: campaign %d, game %d", len(c.ShipsOf(campaign.OwnerPlayer)), len(wm.ships))
		}
		if s := c.ShipsOf(campaign.OwnerPlayer)[0]; s.Owner != campaign.OwnerPlayer || !s.Deck || s.LocationID != campaign.AdriftLocationID || soleShip(wm).level() == nil {
			t.Errorf("ship %+v", s)
		}
		if len(soleShip(wm).colonists()) == 0 {
			t.Error("the grey crew is not aboard their ship")
		}
		saveAndLoadShips(t, wm)
	})
}

func checkNoShipRun(t *testing.T, race string) {
	t.Helper()
	c, wm, ms := raceRun(t, race, 7, 0)
	checkNoShip(t, c, wm)
	stepRun(wm, ms, 300) // the run plays on with no ship
	saveAndLoadShips(t, wm)
}

func checkNoShip(t *testing.T, c *campaign.Campaign, wm *WorldManager) {
	t.Helper()
	if len(c.ShipsOf(campaign.OwnerPlayer)) != 0 || len(wm.ships) != 0 || wm.viewedShip() != nil {
		t.Fatalf("ships: campaign %d, game %d", len(c.ShipsOf(campaign.OwnerPlayer)), len(wm.ships))
	}
	if err := wm.Travel(c.StartID); err != errNoShip {
		t.Errorf("travel with no ship: %v", err)
	}
	if err := wm.BeginJourney(c.StartID, campaign.ModeRegular); err == nil {
		t.Error("a journey began with no ship")
	}
	if _, err := wm.EnterShip(); err == nil {
		t.Error("entered a ship that is not there")
	}
	_ = wm.NoSiteReason()
	_ = wm.currentColonyName()
	_ = wm.SleepersLeft() + wm.FreePods() + wm.TotalColonists()
	if wm.ShipHoldEntity() != nil || len(wm.ViewedShipColonists()) != 0 {
		t.Error("a hold or crew with no ship")
	}
}

func saveAndLoadShips(t *testing.T, wm *WorldManager) {
	t.Helper()
	before, _ := json.Marshal(wm.Campaign.Ships)
	n := len(wm.ships)
	loaded := saveAndLoad(t, wm)
	after, _ := json.Marshal(loaded.Campaign.Ships)
	if string(before) != string(after) || len(loaded.ships) != n || (n > 0 && soleShip(loaded).level() == nil) {
		t.Errorf("ships came back %s (%d held), want %s (%d)", after, len(loaded.ships), before, n)
	}
}

// The save holds the ships as a list, each with its place and journey,
// and none of the single ship's old fields.
func TestSaveShapeShipsList(t *testing.T) {
	c, wm := livesExpedition(t, 36)
	_ = wm
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var shape map[string]json.RawMessage
	if err := json.Unmarshal(raw, &shape); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"current_location_id", "ship", "transit", "opening", "patch_kits"} {
		if _, ok := shape[gone]; ok {
			t.Errorf("the save still has %q", gone)
		}
	}
	var all, ships []map[string]any
	if err := json.Unmarshal(shape["ships"], &all); err != nil {
		t.Fatalf("ships %s: %v", shape["ships"], err)
	}
	for _, s := range all {
		if s["owner"] == campaign.OwnerPlayer {
			ships = append(ships, s)
		} else if s["derelict"] == nil {
			t.Errorf("a ship in the list neither the player's nor a derelict adrift: %v", s)
		}
	}
	if len(ships) != 1 {
		t.Fatalf("the player's ships %v", ships)
	}
	if ships[0]["id"] != "ship1" || ships[0]["owner"] != campaign.OwnerPlayer || ships[0]["deck"] != true || ships[0]["location_id"] != campaign.AdriftLocationID || ships[0]["name"] == "" {
		t.Errorf("ship saved as %v", ships[0])
	}
}

// A grey player's saucer is the run's one ship, as the human ship is: it
// goes through the same saves (aboard and awake in orbit, in transit in
// each mode, people on a world by remote command). Its crew have no pods
// and its run opens sound, so the asleep and opening states have no grey
// counterpart.
func TestGreyShipSaves(t *testing.T) {
	t.Run("aboard_in_orbit", func(t *testing.T) {
		c, wm := greyRun(t, 7, 0)
		if err := wm.Travel(c.StartID); err != nil {
			t.Fatal(err)
		}
		if len(soleShip(wm).colonists()) == 0 {
			t.Fatal("setup: no grey awake aboard")
		}
		checkRoundTrip(t, wm)
	})
	for _, mode := range []string{campaign.ModeFTL, campaign.ModeRegular} {
		t.Run("transit_"+mode, func(t *testing.T) {
			playedJourneys(t)
			c, wm := greyRun(t, 7, 0)
			if err := wm.BeginJourney(c.StartID, mode); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 10; i++ {
				wm.TickBackground(nil)
			}
			left := runShip(c).Transit.Left()
			loaded := checkRoundTrip(t, wm)
			sh := soleShip(loaded)
			n := 0
			for sh.rec.InTransit() && n <= left {
				loaded.TickBackground(nil)
				n++
			}
			if n != left || sh.rec.LocationID != c.StartID {
				t.Errorf("arrived after %d ticks at %q, want %d at %q", n, sh.rec.LocationID, left, c.StartID)
			}
		})
	}
	t.Run("remote_command", func(t *testing.T) {
		c, wm := greyRun(t, 7, 0)
		var sites []string
		for id, loc := range c.Locations {
			if loc.HasSite() && loc.Kind != campaign.EncounterKind && id != c.StartID {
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
		other := sites[0]
		c.Locations[other].Identified = true
		if err := wm.Travel(c.StartID); err != nil {
			t.Fatal(err)
		}
		grey := soleShip(wm).colonists()[0]
		if err := wm.BeamDown(grey); err != nil {
			t.Fatal(err)
		}
		if err := wm.Travel(other); err != nil {
			t.Fatal(err)
		}
		if _, err := wm.ViewLocation(c.StartID); err != nil || !wm.ViewedElsewhere() {
			t.Fatalf("setup: view the colony: %v", err)
		}
		loaded := checkRoundTrip(t, wm)
		if !loaded.IsLoaded(c.StartID) || !loaded.staffedWorld(c.StartID) || runShip(loaded.Campaign).LocationID != other {
			t.Error("the grey colony or the saucer's place did not come back")
		}
	})
}

// A saucer with a hull job in progress: the job and the deck's radius come
// back from the level's flags, and the job runs on to done after the load.
func TestGreyHullJobSaves(t *testing.T) {
	_, wm := greyRun(t, 7, 0)
	greyStock(wm, 300, 120)
	ms := soleShip(wm).ms
	if err := ms.expandHull(0); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 600; i++ {
		stepRun(wm, ms, 1)
	}
	job, ok := readHullJob(ms.level)
	if !ok {
		t.Fatal("setup: no hull job in progress")
	}
	sp := ms.saucerSpec()
	r := hullRadius(ms.level, sp, 0)
	loaded := checkRoundTrip(t, wm)
	lms := soleShip(loaded).ms
	if got, ok := readHullJob(lms.level); !ok || got != job {
		t.Fatalf("hull job came back %+v (%v), want %+v", got, ok, job)
	}
	if got := hullRadius(lms.level, lms.saucerSpec(), 0); got != r {
		t.Errorf("deck radius %d, want %d", got, r)
	}
	if _, err := loaded.EnterShip(); err != nil {
		t.Fatal(err)
	}
	for tick := 0; tick < 80000; tick++ {
		stepRun(loaded, lms, 1)
		if _, ok := readHullJob(lms.level); !ok {
			if got := hullRadius(lms.level, lms.saucerSpec(), 0); got != job.To {
				t.Errorf("finished at radius %d, want %d", got, job.To)
			}
			return
		}
	}
	t.Error("the hull job never finished after the load")
}
