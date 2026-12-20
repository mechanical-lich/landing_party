package game

import (
	"fmt"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/config"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/systems"
)

// Race and observer runs: starting a hive, autonz, grey or observer run as
// the title screen does, and stepping it.

// raceRun starts a run of race (phase F) as the title screen does and views
// its first world.
func raceRun(t *testing.T, race string, seed int64, factions int) (*campaign.Campaign, *WorldManager, *MainState) {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	t.Cleanup(func() { spreadRunActive = false; setFactionDoctrines(nil) })
	ownSaves(t)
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

// hiveRun starts a hive run (phase F) on seed with factions rivals and views
// its first world, as the title screen does.
func hiveRun(t *testing.T, seed int64, factions int) (*campaign.Campaign, *WorldManager, *MainState) {
	t.Helper()
	return raceRun(t, "hive", seed, factions)
}

// greyRun starts a grey run (phase F step 6) as the title screen does: a
// ship run with the greys' crew aboard.
func greyRun(t *testing.T, seed int64, factions int) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	t.Cleanup(func() {
		setFactionDoctrines(nil)
		systems.PlayerFaction = campaign.DefaultPlayerDoctrine
		playerPocketBase = ""
	})
	ownSaves(t)
	c, wm, err := newExpeditionOpts("Saucer", seed, false, campaign.GenOptions{Factions: factions, Doctrine: "greyish"})
	if err != nil {
		t.Fatal(err)
	}
	return c, wm
}

// greyStock tops the ship's hold up for hull work.
func greyStock(wm *WorldManager, metal, alloy int) {
	soleShip(wm).addToHold("metal", metal)
	soleShip(wm).addToHold("grey_alloy", alloy)
}

// observerRunWorld is a New Expedition started in observer mode: no player
// ship, the expedition a colony-doctrine fleet adrift at the Wreck Site.
func observerRunWorld(t *testing.T, seed int64, factions int) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	t.Cleanup(func() { observerRunActive = false })
	ownSaves(t)
	c, wm, err := newExpeditionOpts(fmt.Sprintf("Observer %d", seed), seed, false,
		campaign.GenOptions{Factions: factions, Observer: true})
	if err != nil {
		t.Fatal(err)
	}
	return c, wm
}

// expeditionWorld is a normal New Expedition (a player ship) with the
// title screen's default rivals.
func expeditionWorld(t *testing.T, seed int64) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	def, _ := campaign.FactionCountRange()
	ownSaves(t)
	c, wm, err := newExpeditionOpts(fmt.Sprintf("Expedition %d", seed), seed, false, campaign.GenOptions{Factions: def})
	if err != nil {
		t.Fatal(err)
	}
	return c, wm
}

// flyDashboard steps the world as the dashboard does (TickBackground with
// no live level) for ticks, calling each after every tick.
func flyDashboard(wm *WorldManager, ticks int, each func(tick int)) {
	for tick := 1; tick <= ticks; tick++ {
		fspath.ResetFrameCounter()
		wm.TickBackground(nil)
		if each != nil {
			each(tick)
		}
	}
}

func useObserver(t *testing.T) {
	t.Helper()
	cfg := config.Global()
	prev := cfg.ObserverMode
	cfg.ObserverMode = true
	observerLock = nil
	t.Cleanup(func() { cfg.ObserverMode, observerLock = prev, nil })
}
