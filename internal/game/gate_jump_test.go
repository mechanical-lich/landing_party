package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/storage"
)

// The gate jump in play: three colonists stay on a world, the ship goes to
// a lit gate, and from there jumps to another lit gate for jump_fuel and no
// days; the staffed world stays loaded, the Star Map offered the jump as a
// Gate Jump, and from a dark gate it is ordinary travel.
func TestGateJumpInPlay(t *testing.T) {
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("GateJump", 9, false)
	if err != nil {
		t.Fatal(err)
	}
	home := c.StartID
	if err := wm.TravelPaying(home); err != nil {
		t.Fatal(err)
	}
	for _, e := range soleShip(wm).colonists()[:3] {
		if err := wm.BeamDown(e); err != nil {
			t.Fatal(err)
		}
	}
	gs := c.Gates()
	a, b := c.GateLocationOf(gs[0]), c.GateLocationOf(gs[1])
	if err := wm.Travel(a.ID); err != nil { // debug travel: no fuel spent
		t.Fatal(err)
	}
	fuel := func() int {
		return storage.CountResource(storage.ShipProvider{Level: soleShip(wm).level()}, []string{soleShip(wm).name()}, "fuel")
	}
	soleShip(wm).addToHold("fuel", 500)
	d := NewDashboardState(c, wm)
	p := d.starMapPanel()
	p.refreshLocations()
	p.selectByID(b.ID)
	p.refreshTravelLock()
	if p.travelBtn.Text == "Gate Jump" {
		t.Error("the Star Map offers a gate jump between dark gates")
	}
	c.SwitchGateOn(gs[0], campaign.GateByPlayer)
	c.SwitchGateOn(gs[1], campaign.GateByPlayer)
	p.refreshLocations()
	p.selectByID(b.ID)
	p.refreshTravelLock()
	if p.travelBtn.Text != "Gate Jump" {
		t.Errorf("at a lit gate with another selected the button reads %q", p.travelBtn.Text)
	}
	before, day := fuel(), c.StarDate
	p.travel()
	cfg := campaign.GateCfg()
	if runShip(c).LocationID != b.ID || before-fuel() != cfg.JumpFuel || int(c.StarDate-day) != cfg.JumpDays {
		t.Errorf("after the jump: at %s (want %s), fuel %d -> %d, days %d", runShip(c).LocationID, b.ID, before, fuel(), c.StarDate-day)
	}
	if !wm.IsLoaded(home) {
		t.Error("the staffed world was unloaded by the jump")
	}
	t.Logf("status %q", p.status)
	// From the far gate to its own controls world: ordinary travel.
	ctl := c.ControlsOf(gs[1])
	want := c.FuelCost(runShip(c), ctl.ID)
	before, day = fuel(), c.StarDate
	if err := wm.TravelPaying(ctl.ID); err != nil {
		t.Fatal(err)
	}
	if before-fuel() != want || int(c.StarDate-day) != campaign.JumpDays(want) {
		t.Errorf("gate to its world: fuel %d (want %d), days %d", before-fuel(), want, c.StarDate-day)
	}
}
