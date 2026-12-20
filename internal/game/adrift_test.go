package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/lives"
)

// A new expedition starts adrift: no level in orbit, crew aboard, the ship
// ticking. Beam Down and To Site are refused with a reason; Travel to the
// nearest system works and lands normally; the total-wipe check does not fire.
func TestAdriftStart(t *testing.T) {
	instantTravel(t) // the jump itself, not the journey (FTL plan, stage 2)
	loadTutorialData(t)
	isolateSettlements(t)
	noWakeOnSeed(t)
	ownSaves(t)
	c, wm, err := newExpedition("Adrift", 17, false)
	if err != nil {
		t.Fatal(err)
	}
	if !c.ShipAdrift(runShip(c)) || wm.Current() != nil || len(wm.loaded) != 0 {
		t.Fatalf("start: adrift=%v current=%v loaded=%d", c.ShipAdrift(runShip(c)), wm.Current(), len(wm.loaded))
	}
	// Nobody starts awake (colonist lives, after play); the run is not lost
	// for it while the pods hold people.
	if len(soleShip(wm).colonists()) != 0 || wm.SleepersLeft() != lives.Get().Sleepers {
		t.Fatalf("start: %d awake, %d asleep", len(soleShip(wm).colonists()), wm.SleepersLeft())
	}
	soleShip(wm).ms.checkTotalWipe()
	if c.Lost {
		t.Fatal("a run with everyone asleep was lost")
	}
	crew := campaign.GenerationConfig().StartColonists
	wakeCrew(t, wm, crew)
	if len(soleShip(wm).colonists()) != crew || wm.TotalColonists() != crew {
		t.Fatalf("crew: aboard %d total %d, want %d", len(soleShip(wm).colonists()), wm.TotalColonists(), crew)
	}

	// The ship still ticks while adrift; nothing else is loaded to tick.
	before := soleShip(wm).ms.tick
	for i := 0; i < 10; i++ {
		wm.TickBackground(nil)
	}
	if soleShip(wm).ms.tick != before+10 {
		t.Errorf("ship ticked %d times, want 10", soleShip(wm).ms.tick-before)
	}

	d := NewDashboardState(c, wm)
	p := d.starMapPanel()
	p.beamDown()
	if !strings.Contains(p.status, "Adrift") {
		t.Errorf("Beam Down while adrift: %q", p.status)
	}
	if err := wm.BeamDown(soleShip(wm).colonists()[0]); err == nil {
		t.Error("BeamDown succeeded with no level")
	}
	d.returnToSite()
	if !strings.Contains(d.status, "Adrift") || d.done {
		t.Errorf("To Site while adrift: status=%q done=%v", d.status, d.done)
	}
	if _, err := wm.EnterCurrent(); err == nil || !strings.Contains(err.Error(), "adrift") {
		t.Errorf("EnterCurrent while adrift: %v", err)
	}
	if err := wm.BeamResourceDown("metal_ore", 1); err == nil {
		t.Error("Beam Resources Down succeeded with no level")
	}
	d.returnSiteBtn.SetEnabled(wm.Current() != nil)
	if d.returnSiteBtn.IsEnabled() {
		t.Error("To Site enabled while adrift")
	}
	// The wreck itself is a listed row that cannot be travelled to.
	p.selectByID(campaign.AdriftLocationID)
	p.refreshTravelLock()
	if p.travelLock != "" {
		t.Errorf("the current wreck row reports %q", p.travelLock)
	}

	// Saving while adrift writes a campaign with no site level.
	t.Chdir(t.TempDir())
	if err := wm.SaveCampaign(wm.Current()); err != nil {
		t.Fatalf("save while adrift: %v", err)
	}

	// Travel to the start system: fuel is charged, a level is generated and
	// landed on normally.
	fuel := holdCount(wm, "fuel")
	cost := c.FuelCost(runShip(c), c.StartID)
	if cost <= 0 {
		t.Fatalf("start costs %d", cost)
	}
	p.selectByID(c.StartID)
	p.refreshTravelLock()
	if !p.travelBtn.IsEnabled() {
		t.Fatalf("Travel to the start locked: %s", p.travelLock)
	}
	p.travel()
	if runShip(c).LocationID != c.StartID || wm.Current() == nil || c.ShipAdrift(runShip(c)) {
		t.Fatalf("travel: current=%s level=%v status=%q", runShip(c).LocationID, wm.Current(), p.status)
	}
	if got := holdCount(wm, "fuel"); got != fuel-cost {
		t.Errorf("fuel %d after the jump, want %d", got, fuel-cost)
	}
	if err := wm.BeamDown(soleShip(wm).colonists()[0]); err != nil {
		t.Fatalf("beam down after arriving: %v", err)
	}
	ms, err := wm.EnterCurrent()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ms.teardown)
	ms.checkTotalWipe()
	if c.Lost {
		t.Error("total wipe fired with the crew alive")
	}

	// Jumping back to the wreck is refused on the Star Map.
	p.selectByID(campaign.AdriftLocationID)
	p.refreshTravelLock()
	if p.travelLock == "" || p.travelBtn.IsEnabled() {
		t.Errorf("Travel back to the wreck allowed: lock=%q", p.travelLock)
	}
	p.travel()
	if runShip(c).LocationID != c.StartID {
		t.Errorf("travel() moved the ship to %s", runShip(c).LocationID)
	}
}
