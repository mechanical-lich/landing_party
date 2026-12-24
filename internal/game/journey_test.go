package game

import (
	"encoding/json"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/storage"
)

// shipFuel is the fuel in the ship's hold.
func shipFuel(wm *WorldManager) int {
	return storage.CountResource(storage.ShipProvider{Level: soleShip(wm).level()}, []string{soleShip(wm).name()}, "fuel")
}

// Regular speed costs half the fuel (rounded up) and four times the days;
// an FTL hop its distance in fuel and its days give or take a tenth, rolled
// from the seed and the hop: the same hop twice gives the same length.
func TestJourneyPlans(t *testing.T) {
	c, _ := livesExpedition(t, 31)
	to := c.StartID
	ftl := c.Plan(runShip(c), to, campaign.ModeFTL)
	reg := c.Plan(runShip(c), to, campaign.ModeRegular)
	fuel := c.FuelCost(runShip(c), to)
	days := campaign.JumpDays(fuel)
	if ftl.Fuel != fuel || ftl.Days != days || days == 0 {
		t.Fatalf("FTL plan %+v, fuel %d days %d", ftl, fuel, days)
	}
	if reg.Fuel != (fuel+1)/2 || reg.Days != 4*days || reg.MinTicks != reg.MaxTicks {
		t.Errorf("regular plan %+v for fuel %d", reg, fuel)
	}
	nom := days * history.TicksPerDay
	if ftl.MinTicks >= nom || ftl.MaxTicks <= nom {
		t.Errorf("FTL range %d..%d round %d", ftl.MinTicks, ftl.MaxTicks, nom)
	}
	a, b := c.JourneyTicks(runShip(c), to, campaign.ModeFTL), c.JourneyTicks(runShip(c), to, campaign.ModeFTL)
	cfg := campaign.TravelCfg()
	if a != b || a < ftl.MinTicks || float64(a) > float64(nom)*(1+cfg.FTLSpread+cfg.FTLLongMax)+1 {
		t.Errorf("FTL hop %d then %d, plan %d..%d", a, b, ftl.MinTicks, ftl.MaxTicks)
	}
	if got := c.JourneyTicks(runShip(c), to, campaign.ModeRegular); got != reg.MinTicks {
		t.Errorf("regular journey %d ticks, want %d", got, reg.MinTicks)
	}
	// Many hops: most within the spread, some long.
	long := 0
	for i := 0; i < 200; i++ {
		c.TravelSeq = i
		if c.JourneyTicks(runShip(c), to, campaign.ModeFTL) > ftl.MaxTicks {
			long++
		}
	}
	if long == 0 || long > 80 {
		t.Errorf("%d of 200 hops ran long", long)
	}
}

// A journey with days puts the ship in transit: it leaves orbit, pays its
// fuel, nothing reaches it, the days pass tick by tick with the ship's
// people living through them, and at the end it arrives in orbit.
func TestJourneyInTransitThenArrives(t *testing.T) {
	playedJourneys(t)
	withSites(t)
	c, wm := livesExpedition(t, 32)
	to := c.StartID
	plan := c.Plan(runShip(c), to, campaign.ModeRegular)
	fuel := shipFuel(wm)
	day := c.StarDate
	if err := wm.BeginJourney(to, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if !wm.AnyInTransit() || wm.Current() != nil || shipFuel(wm) != fuel-plan.Fuel {
		t.Fatalf("in transit %v, current %v, fuel %d (was %d, plan %d)", wm.AnyInTransit(), wm.Current() != nil, shipFuel(wm), fuel, plan.Fuel)
	}
	if err := wm.BeginJourney(to, campaign.ModeFTL); err == nil {
		t.Error("began a second journey in transit")
	}
	if _, err := wm.EnterCurrent(); err == nil {
		t.Error("landed in transit")
	}
	if wm.AutoForward() {
		t.Error("six awake: the journey ran by itself")
	}
	ticks := runShip(c).Transit.Ticks
	n := 0
	for wm.AnyInTransit() && n < ticks+10 {
		wm.TickBackground(nil)
		n++
	}
	if wm.AnyInTransit() || n != ticks {
		t.Fatalf("arrived after %d ticks (in transit %v), journey %d", n, wm.AnyInTransit(), ticks)
	}
	if runShip(c).LocationID != to || wm.Current() == nil {
		t.Fatalf("at %s, in orbit %v", runShip(c).LocationID, wm.Current() != nil)
	}
	if got := int(c.StarDate - day); got < plan.Days-1 || got > plan.Days {
		t.Errorf("%d days passed, journey %d", got, plan.Days)
	}
	// Nobody had the awake-hop mood: regular speed is safe awake.
	for _, e := range soleShip(wm).people() {
		if lives.HasMood(components.LifeOf(e), lives.MoodFTLAwake) {
			t.Errorf("%s shaken by a regular-speed journey", colonistName(e))
		}
	}
}

// An FTL hop with people awake gives each a mood at its middle.
func TestJourneyAwakeHopMood(t *testing.T) {
	playedJourneys(t)
	c, wm := livesExpedition(t, 33)
	if err := wm.BeginJourney(c.StartID, campaign.ModeFTL); err != nil {
		t.Fatal(err)
	}
	mid := runShip(c).Transit.Events[0].At
	for i := 0; i < mid; i++ {
		wm.TickBackground(nil)
	}
	for _, e := range soleShip(wm).people() {
		if !lives.HasMood(components.LifeOf(e), lives.MoodFTLAwake) {
			t.Errorf("%s awake through the hop and unmoved", colonistName(e))
		}
	}
}

// wholeFastForward has a fast-forwarded frame run the tuning's whole ticks
// (as the VM guest does), not what fits in its wall-clock budget: how many
// it runs is then the same on a busy machine.
func wholeFastForward(t *testing.T) {
	old := fastForwardWallBudget
	fastForwardWallBudget = false
	t.Cleanup(func() { fastForwardWallBudget = old })
}

// Nobody awake and no colony staffed: the journey runs by itself, a frame
// running many ticks; with someone awake the player chooses.
func TestJourneyFastForward(t *testing.T) {
	wholeFastForward(t)
	playedJourneys(t)
	withSites(t)
	c, wm := livesExpedition(t, 34)
	wm.AllToPods()
	for _, e := range soleShip(wm).colonists() {
		pod := wm.podFor(e)
		if pod == nil {
			t.Fatal("no pod")
		}
		wm.podQueue = nil
		if err := wm.PutInPod(e, pod); err != nil {
			t.Fatal(err)
		}
	}
	if len(soleShip(wm).colonists()) != 0 {
		t.Fatal("someone still awake")
	}
	if err := wm.BeginJourney(c.StartID, campaign.ModeFTL); err != nil {
		t.Fatal(err)
	}
	if !wm.AutoForward() || !wm.FastForwarding() {
		t.Fatal("an empty ship's journey did not run by itself")
	}
	// A frame runs the tuning's whole ticks (its own and the extra ones), or
	// the rest of the journey when that is less: many, not one.
	left := runShip(c).Transit.Ticks - runShip(c).Transit.Done
	perFrame := campaign.TravelCfg().AutoTicksPerFrame
	if left < 1000 || perFrame < 1000 {
		t.Fatalf("a journey of %d ticks at %d a frame: too few to tell", left, perFrame)
	}
	for frames := (left + perFrame - 1) / perFrame; frames > 0; frames-- {
		if !wm.AnyInTransit() {
			t.Fatalf("arrived %d frames early", frames)
		}
		wm.TickBackground(nil)
		wm.fastForwardFrame(nil, 1)
	}
	if wm.AnyInTransit() {
		t.Fatalf("%d of the journey's %d ticks left after the frames they take", runShip(c).Transit.Ticks-runShip(c).Transit.Done, left)
	}
	if runShip(c).LocationID != c.StartID {
		t.Fatalf("arrived at %s, not %s", runShip(c).LocationID, c.StartID)
	}

	// Awake: the player's choice.
	_, wm2 := livesExpedition(t, 35)
	c2 := wm2.Campaign
	if err := wm2.BeginJourney(c2.StartID, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	if wm2.FastForwarding() {
		t.Fatal("fast forward without being asked")
	}
	wm2.SetFastForward(true)
	if !wm2.FastForwarding() {
		t.Fatal("fast forward refused")
	}
	before := runShip(c2).Transit.Done
	wm2.TickBackground(nil)
	wm2.fastForwardFrame(nil, 1)
	if got, want := runShip(c2).Transit.Done-before, campaign.TravelCfg().FFTicksPerFrame; got != want {
		t.Errorf("player's fast forward ran %d ticks in a frame, want %d", got, want)
	}

	// Within the wall-clock budget, as it is played: the budget is first
	// looked at after four extra ticks, so however slow the machine a frame
	// runs more than its own, and never more than the tuning's.
	fastForwardWallBudget = true
	before = runShip(c2).Transit.Done
	wm2.TickBackground(nil)
	wm2.fastForwardFrame(nil, 1)
	if got := runShip(c2).Transit.Done - before; got < 5 || got > campaign.TravelCfg().FFTicksPerFrame {
		t.Errorf("within its budget the fast forward ran %d ticks in a frame", got)
	}
}

// A save holds the ship in transit: where from and to, the mode, the ticks
// done and the moments not yet spent; a resumed session parks no orbit.
func TestJourneySaveHoldsTransit(t *testing.T) {
	playedJourneys(t)
	c, wm := livesExpedition(t, 36)
	if err := wm.BeginJourney(c.StartID, campaign.ModeFTL); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		wm.TickBackground(nil)
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back campaign.Campaign
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if runShip(&back).Transit == nil || runShip(&back).Transit.To != runShip(c).Transit.To || runShip(&back).Transit.Done != runShip(c).Transit.Done ||
		runShip(&back).Transit.Mode != campaign.ModeFTL || len(runShip(&back).Transit.Events) != len(runShip(c).Transit.Events) {
		t.Fatalf("saved transit %+v, live %+v", runShip(&back).Transit, runShip(c).Transit)
	}
	if err := wm.EnterStartingOrbit(); err != nil || wm.Current() != nil {
		t.Errorf("resumed into orbit while in transit (err %v)", err)
	}
}
