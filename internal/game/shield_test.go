package game

import (
	"strconv"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// setShield puts the ship's shield at condition c.
func setShield(t *testing.T, wm *WorldManager, c int) {
	t.Helper()
	e := soleShip(wm).shield()
	if e == nil {
		t.Fatal("no shield aboard")
	}
	hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	hc.Health = c * hc.MaxHealth / 100
	setShieldSprite(e)
}

// A human run's ship starts with a sound shield; an FTL hop wears it by its
// fuel, regular speed not at all; its look follows its band.
func TestShieldSeededAndWears(t *testing.T) {
	playedJourneys(t)
	c, wm := livesExpedition(t, 51)
	if soleShip(wm).shieldCondition() != 100 || soleShip(wm).shieldBand() != shieldSound {
		t.Fatalf("starting shield %d (%s)", soleShip(wm).shieldCondition(), soleShip(wm).shieldBand())
	}
	if err := wm.BeginJourney(c.StartID, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if soleShip(wm).shieldCondition() != 100 {
		t.Errorf("regular speed wore the shield to %d", soleShip(wm).shieldCondition())
	}
	cancelJourney(runShip(c))
	fuel := c.Plan(runShip(c), c.StartID, campaign.ModeFTL).Fuel
	if err := wm.BeginJourney(c.StartID, campaign.ModeFTL); err != nil {
		t.Fatal(err)
	}
	if want := 100 - shieldWear(fuel); soleShip(wm).shieldCondition() != want || want == 100 {
		t.Errorf("after an FTL hop of %d fuel: %d, want %d", fuel, soleShip(wm).shieldCondition(), want)
	}
	setShield(t, wm, 10)
	ac := soleShip(wm).shield().GetComponent(components.Appearance).(*components.AppearanceComponent)
	if soleShip(wm).shieldBand() != shieldFailing || ac.SpriteX != shieldSpriteX[shieldFailing] {
		t.Errorf("at 10: %s drawn at %d", soleShip(wm).shieldBand(), ac.SpriteX)
	}
}

// Exposure is as it is behind a sound shield, rises as it wears, and is at
// its worst failing; a Crafter's repair restores condition.
func TestShieldExposureAndRepair(t *testing.T) {
	_, wm := livesExpedition(t, 52)
	cfg := campaign.TravelCfg().Shield
	if soleShip(wm).shieldExposure() != 1 {
		t.Errorf("sound: %v", soleShip(wm).shieldExposure())
	}
	setShield(t, wm, (cfg.SoundAbove+cfg.FailingBelow)/2)
	if x := soleShip(wm).shieldExposure(); x <= 1 || x >= cfg.WornExposureMax {
		t.Errorf("worn: %v", x)
	}
	setShield(t, wm, 5)
	if soleShip(wm).shieldExposure() != cfg.FailingExposure {
		t.Errorf("failing: %v", soleShip(wm).shieldExposure())
	}
	onStationFed(soleShip(wm).level(), soleShip(wm).shield(), crafting.Recipe{Name: "Repair Shield"})
	if soleShip(wm).shieldCondition() != 5+cfg.RepairAmount {
		t.Errorf("repaired to %d, want %d", soleShip(wm).shieldCondition(), 5+cfg.RepairAmount)
	}
}

// A failing shield opens pods mid-hop: over many hops some open, a worn one
// opens none; an opened pod's sleeper rides the rest awake, past the
// ship's cap on the awake, and the journey stops running by itself.
func TestShieldPodsOpen(t *testing.T) {
	playedJourneys(t)
	c, wm := livesExpedition(t, 53)
	count := func(band int) int {
		setShield(t, wm, band)
		n := 0
		for seq := 0; seq < 40; seq++ {
			c.TravelSeq = seq
			tr := &campaign.Transit{From: runShip(c).LocationID, To: c.StartID, Mode: campaign.ModeFTL, Ticks: 2000, Seq: seq}
			runShip(c).Transit = tr
			wm.schedulePodOpenings(soleShip(wm), tr)
			for _, ev := range tr.Events {
				if ev.Kind == eventPodOpens {
					n++
				}
			}
		}
		cancelJourney(runShip(c))
		return n
	}
	if n := count(5); n == 0 {
		t.Error("a failing shield opened no pod in 40 hops")
	}
	if n := count(40); n != 0 {
		t.Errorf("a worn shield opened %d pods", n)
	}
	// A pod opens.
	runShip(wm.Campaign).RosterCap = len(soleShip(wm).colonists())
	pods := soleShip(wm).pods()
	idx := -1
	for i, p := range pods {
		if components.StasisPodOf(p).Sleeper != nil {
			idx = i
			break
		}
	}
	before := len(soleShip(wm).colonists())
	wm.podOpens(soleShip(wm), campaign.TransitEvent{Kind: eventPodOpens, Arg: strconv.Itoa(idx)})
	if components.StasisPodOf(pods[idx]).Sleeper != nil || len(soleShip(wm).colonists()) != before+1 {
		t.Errorf("the pod did not open: %d awake (was %d)", len(soleShip(wm).colonists()), before)
	}
}
