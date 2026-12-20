package game

import (
	"sort"
	"testing"
	"time"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The player's ship in a test: the run's one ship, running it, placing it,
// journeys, the opening, the setup screen's run, and remote command.

// soleShip is the run's one ship in a test (stage 1 of
// multiple_ships_plan.md: a run has exactly one); it panics on more.
func soleShip(wm *WorldManager) *playerShip {
	if wm == nil || len(wm.ships) == 0 {
		return nil
	}
	if len(wm.ships) > 1 {
		panic("soleShip: the run has more than one ship")
	}
	return wm.ships[0]
}

// runShip is the player's one ship in the campaign in a test; nil for a campaign built by
// hand with none.
func runShip(c *campaign.Campaign) *campaign.Ship {
	mine := c.ShipsOf(campaign.OwnerPlayer)
	if len(mine) == 0 {
		return nil
	}
	if len(mine) > 1 {
		panic("runShip: the player has more than one ship")
	}
	return mine[0]
}

// placeShip puts the player's one ship at locID, adding it to a campaign
// built by hand that has none.
func placeShip(c *campaign.Campaign, locID string) *campaign.Ship {
	s := runShip(c)
	if s == nil {
		s = c.AddShip(campaign.OwnerPlayer, locID)
		s.Deck = true
	}
	s.LocationID = locID
	return s
}

// cancelJourney drops s's journey as if it had never left: back at the
// place it left (a ship under way is at neither end).
func cancelJourney(s *campaign.Ship) {
	if s.Transit != nil {
		s.LocationID, s.Transit = s.Transit.From, nil
	}
}

// shipTestWorld builds a campaign with one location that has a frozen save on
// disk, so EnterStartingOrbit thaws it through LoadSaveData.
func shipTestWorld(t *testing.T) *WorldManager {
	t.Helper()
	t.Chdir(t.TempDir()) // campaign saves are written relative to the cwd

	prev := settlement.Settlements
	settlement.Settlements = make(map[string]*settlement.Settlement)
	t.Cleanup(func() { settlement.Settlements = prev })

	c := &campaign.Campaign{
		Version:   campaign.CampaignVersion,
		Name:      "Test",
		Locations: map[string]*campaign.Location{"planet": {ID: "planet", Name: "Planet"}},
	}
	placeShip(c, "planet")
	wm := NewWorldManager(c)
	if soleShip(wm).ms == nil {
		t.Fatal("ship was not built")
	}

	colony := wm.currentColonyName()
	s := settlement.NewSettlement(1, 1, 0)
	delete(settlement.Settlements, s.Name)
	s.Name = colony
	settlement.Settlements[colony] = s

	lvl := world.NewLevel(8, 8, 2)
	lvl.AllocTerrain()
	ms, err := newMainStateFromLevel(lvl, SettlementConfig{Name: colony, ColonyName: colony, CampaignMode: true})
	if err != nil {
		t.Fatalf("planet state: %v", err)
	}
	ms.teardown()
	if err := wm.Freeze(c.Locations["planet"], ms); err != nil {
		t.Fatalf("freeze planet: %v", err)
	}
	return wm
}

// reloadCampaign saves, drops all process state and loads the campaign back.
func reloadCampaign(t *testing.T, wm *WorldManager) *WorldManager {
	t.Helper()
	if err := wm.SaveCampaign(wm.Current()); err != nil {
		t.Fatalf("save campaign: %v", err)
	}
	settlement.Settlements = make(map[string]*settlement.Settlement) // a new process
	c, err := LoadCampaign(wm.Campaign.Name)
	if err != nil {
		t.Fatalf("load campaign: %v", err)
	}
	loaded := NewWorldManager(c)
	if err := loaded.EnterStartingOrbit(); err != nil {
		t.Fatalf("enter orbit: %v", err)
	}
	return loaded
}

func queueShipBuildOrder(s *settlement.Settlement) *task.Task {
	order := &task.Task{X: 3, Y: 3, Z: 0, Action: task_requests.BuildAction}
	s.Tasks.AddTask(order)
	return order
}

func hasTask(s *settlement.Settlement, want *task.Task) bool {
	for _, tk := range s.Tasks.GetTasks() {
		if tk == want {
			return true
		}
	}
	return false
}

func newRemoteWorld(t *testing.T, seed int64) *remoteWorld {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	ownSaves(t)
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

// remoteWorld is a human campaign with a colony founded on a and the ship
// moved on to b; empty is a third site nobody is on.
type remoteWorld struct {
	c            *campaign.Campaign
	wm           *WorldManager
	a, b, empty  string
	colony       []*ecs.Entity
	visitedSince map[string]bool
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

// playedJourneys makes this test's Star Map journeys played (the default
// outside the vmtest guest), restored after.
func playedJourneys(t *testing.T) {
	prev := instantJourneys
	instantJourneys = false
	t.Cleanup(func() { instantJourneys = prev })
}

// instantTravel makes this test's Star Map Travel the old instant jump
// (tests of what a jump does, written before journeys), restored after.
func instantTravel(t *testing.T) {
	prev := instantJourneys
	instantJourneys = true
	t.Cleanup(func() { instantJourneys = prev })
}

// withSites loads the maps and scenarios a level is built from (an arrival
// builds the destination's), restored to none after.
func withSites(t *testing.T) {
	t.Helper()
	if err := mapdef.Load("data/maps"); err != nil {
		t.Fatalf("load maps: %v", err)
	}
	if err := scenario.Load("data/scenarios"); err != nil {
		t.Fatalf("load scenarios: %v", err)
	}
	empty := t.TempDir()
	t.Cleanup(func() {
		_ = mapdef.Load(empty)
		_ = scenario.Load(empty)
	})
}

// newSetupRun is a new human run with the picks, nobody awake.
func newSetupRun(t *testing.T, seed int64, p expedition.Picks) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	rollRows(t)
	noWakeOnSeed(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpeditionOpts("Setup", seed, false, campaign.GenOptions{Expedition: p})
	if err != nil {
		t.Fatal(err)
	}
	return c, wm
}

// openingOn: a new human run in this test opens damaged, as the game's do
// (the package's TestMain gives the older tests a sound ship).
func openingOn(t *testing.T) {
	t.Helper()
	prev := soundOpening
	soundOpening = false
	t.Cleanup(func() { soundOpening = prev })
}

// newOpeningRun is a new human run with the damaged opening and nobody
// awake.
func newOpeningRun(t *testing.T, seed int64) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	openingOn(t)
	noWakeOnSeed(t)
	loadTutorialData(t) // the maps and scenarios, for a level built
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("Opening", seed, false)
	if err != nil {
		t.Fatal(err)
	}
	return c, wm
}

// tickClock gives the task clock game time, as the game does (Game sets
// task.SetClock), so a stopped order waits its delay in ticks rather than
// in wall seconds a headless loop never spends. The returned func advances
// it a tick.
func tickClock(t *testing.T) func() {
	t.Helper()
	base, ticks := time.Now(), 0
	task.SetClock(func() time.Time { return base.Add(time.Duration(ticks) * time.Second / 60) })
	t.Cleanup(func() { task.SetClock(nil) })
	return func() { ticks++ }
}

// holdCount reads one resource from the ship hold the way the Star Map does.
func holdCount(wm *WorldManager, bp string) int {
	return storage.CountResource(storage.ShipProvider{Level: soleShip(wm).level()}, []string{soleShip(wm).name()}, bp)
}
