package game

import (
	"slices"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The bridge and the Engineer (ship_stations_plan.md, stage 2a).

// workHour sets the clock to an hour of e's shift.
func workHour(t *testing.T, wm *WorldManager, e *ecs.Entity) {
	t.Helper()
	l := components.LifeOf(e)
	for h := 0; h < 24; h++ {
		if lives.PhaseAt(colonistName(e), l, h) == lives.PhaseWork && lives.PhaseAt(colonistName(e), l, (h+3)%24) == lives.PhaseWork {
			setHour(wm, h)
			return
		}
	}
	t.Fatalf("%s has no shift", colonistName(e))
}

// awakeOne wakes one of the crew and returns them, their day begun.
func awakeOne(t *testing.T, wm *WorldManager) *ecs.Entity {
	t.Helper()
	wakeCrew(t, wm, 1)
	people := soleShip(wm).colonists()
	if len(people) == 0 {
		t.Fatal("nobody awake")
	}
	return people[len(people)-1]
}

// nearStation reports e standing beside a station of blueprint bp.
func nearStation(e *ecs.Entity, st []*ecs.Entity) bool {
	pc, _ := entityPos(e)
	for _, s := range st {
		spc := s.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if spc.GetZ() == pc.GetZ() && max(abs(spc.GetX()-pc.GetX()), abs(spc.GetY()-pc.GetY())) <= 1 {
			return true
		}
	}
	return false
}

// The ship's jobs open aboard, where their stations stand, and are nobody's
// dislike.
func TestShipJobsOpenAboard(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	var open []string
	for _, j := range workerai.OpenJobs(soleShip(wm).level()) {
		open = append(open, j.ID)
	}
	for _, id := range []string{jobPilot, jobNavigator, jobSensors, jobEngineer, jobLifeSupport} {
		if !slices.Contains(open, id) {
			t.Errorf("%s not open aboard: %v", id, open)
		}
	}
	for _, name := range []string{"Oren", "Kira", "Dax", "Soren", "Elsi", "Mara", "Tolu", "Brin"} {
		for age := 20; age < 60; age += 7 {
			if d := lives.Disliked(name, age); slices.Contains([]string{jobPilot, jobNavigator, jobSensors, jobEngineer, jobLifeSupport}, d) {
				t.Fatalf("%s %d dislikes the post %s", name, age, d)
			}
		}
	}
}

// Nobody takes the Pilot's job by their own choice while the ship waits;
// under way at regular speed with a helm in reach, one of the crew does,
// walks to it and stands there: the journey runs faster for the ticks
// they stand there, and the log says so on arrival.
func TestPilotFliesFaster(t *testing.T) {
	playedJourneys(t)
	withSites(t)
	c, wm := livesExpedition(t, 32)
	sh := soleShip(wm)
	rx, ry, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "helm", rx-3, ry+2, ship.HullDeck) // a helm in the start room (the bridge is behind rubble)
	shipTicks(wm, 300)
	if n := workerai.JobHolders(sh.level(), sh.name(), jobPilot, nil); n != 0 {
		t.Fatalf("%d Pilots with the ship waiting", n)
	}
	if err := wm.BeginJourney(c.StartID, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	shipTicks(wm, 30)
	var pilot *ecs.Entity
	for _, e := range sh.colonists() {
		if components.LifeOf(e).Job == jobPilot {
			if pilot != nil {
				t.Fatal("two Pilots")
			}
			pilot = e
		}
	}
	if pilot == nil {
		t.Fatal("under way at regular speed: nobody took the helm")
	}
	workHour(t, wm, pilot)
	shipTicks(wm, 300)
	if sh.staffOf(jobPilot) != 1 || !nearStation(pilot, shipStructures(sh.level())["helm"]) {
		t.Fatalf("not at the helm: staffed %v", sh.staffOf(jobPilot))
	}
	tr := runShip(c).Transit
	done, el := tr.Done, tr.Elapsed
	shipTicks(wm, 1500)
	if gain := float64(tr.Done-done) / float64(tr.Elapsed-el); gain < 1.3 || gain > 1.34 {
		t.Errorf("progress %.3f a tick at the helm, want 4/3", gain)
	}
	for wm.AnyInTransit() {
		wm.TickBackground(nil)
	}
	if tr.Gained <= 0 || !shipLogHas(sh, "A Pilot at the helm") {
		t.Errorf("gained %d ticks; log %v", tr.Gained, runShip(c).Reports)
	}
}

// A bridge officer whose own post is out of reach (the bridge behind
// rubble) passes it over and stands in at another's, for half: one person
// gives one station's half, not all three.
func TestBridgeCover(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	rx, ry, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "helm", rx-3, ry+2, ship.HullDeck)
	e := awakeOne(t, wm)
	workerai.SetJob(e, jobNavigator)
	workHour(t, wm, e)
	shipTicks(wm, 400)
	if sh.staffOf(jobPilot) != stationsCfg().CoverShare || sh.staffOf(jobNavigator) != 0 || sh.staffOf(jobSensors) != 0 {
		t.Fatalf("staffed %v, want the helm at half", sh.staff)
	}
	wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if len(wc.PostsOut) == 0 {
		t.Error("the navigation table behind rubble was not passed over")
	}
}

// The helm's and the drive's rate of progress.
func TestJourneyRate(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	reg := &campaign.Transit{Mode: campaign.ModeRegular}
	ftl := &campaign.Transit{Mode: campaign.ModeFTL}
	for _, c := range []struct {
		staff    float64
		wear     float64
		reg, ftl int
	}{
		{0, 0, 1000, 1000},
		{1, 0, 1333, 1000},
		{0.5, 0, 1143, 1000},
		{0, 50, 833, 833},  // at the floor: a fifth longer
		{1, 50, 1111, 833}, // a Pilot and a worn drive
		{0, 20, 1000, 1000},
	} {
		sh.staff = map[string]float64{jobPilot: c.staff}
		sh.rec.DriveWear = c.wear
		if r := sh.journeyRate(reg); r != c.reg {
			t.Errorf("pilot %v wear %v: regular %d, want %d", c.staff, c.wear, r, c.reg)
		}
		if r := sh.journeyRate(ftl); r != c.ftl {
			t.Errorf("pilot %v wear %v: FTL %d, want %d", c.staff, c.wear, r, c.ftl)
		}
	}
	// Nobody at the helm: a tick of the clock is a tick of the journey.
	sh.staff, sh.rec.DriveWear = nil, 0
	tr := &campaign.Transit{Mode: campaign.ModeRegular, Ticks: 100}
	for i := 0; i < 50; i++ {
		sh.advanceJourney(tr)
	}
	if tr.Done != 50 || tr.Carry != 0 || tr.Gained != 0 || tr.Lost != 0 {
		t.Errorf("unstaffed: %+v", tr)
	}
}

// Navigation: an FTL hop plotted as it leaves costs less; a regular
// journey gives back by the share of it staffed.
func TestNavigationSavesFuel(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	fuel := holdCount(wm, "fuel")
	tr := &campaign.Transit{Mode: campaign.ModeRegular, Fuel: 20, Elapsed: 100, Nav: 200}
	wm.arrivalLines(sh, tr)
	if got := holdCount(wm, "fuel"); got != fuel+3 {
		t.Errorf("fuel %d after a navigated journey, want %d", got, fuel+3)
	}
	tr = &campaign.Transit{Mode: campaign.ModeRegular, Fuel: 20, Elapsed: 100, Nav: 100} // covered, or half the way
	wm.arrivalLines(sh, tr)
	if got := holdCount(wm, "fuel"); got != fuel+5 {
		t.Errorf("fuel %d after a half-navigated journey, want %d", got, fuel+5)
	}
	if f, saved := sh.navigatedFuel(40, false); f != 40 || saved != 0 {
		t.Errorf("nobody at the table: %d (%d saved)", f, saved)
	}
	// A plot made before the crew went to their pods holds for a day, and
	// the hop spends it.
	sh.rec.NavPlot, sh.rec.NavPlotAt = 1, stasisNow()
	if f, saved := sh.navigatedFuel(40, true); f != 34 || saved != 6 {
		t.Errorf("plotted: %d (%d saved), want 34 (6)", f, saved)
	}
	if f, _ := sh.navigatedFuel(40, false); f != 40 {
		t.Errorf("the plot was not spent: %d", f)
	}
	sh.rec.NavPlot, sh.rec.NavPlotAt = 1, stasisNow()-2*history.TicksPerDay
	if f, _ := sh.navigatedFuel(40, false); f != 40 {
		t.Errorf("a plot two days old held: %d", f)
	}
	if navCut(1) != 0.15 || navCut(0.5) != 0.075 {
		t.Errorf("cut %v / %v", navCut(1), navCut(0.5))
	}
}

// Sensors: a scan costs less staffed; a ship met tells its crew, and with
// a Sensors officer its hold.
func TestSensors(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	for _, x := range []struct {
		staff float64
		want  int
	}{{0, 40}, {1, 30}, {0.5, 35}} {
		sh.staff = map[string]float64{jobSensors: x.staff}
		if got := sh.scanFuel(40); got != x.want {
			t.Errorf("sensors %v: scan %d, want %d", x.staff, got, x.want)
		}
	}
	rival := c.AddShip("rival", "")
	rival.Fleet = &campaign.Fleet{ID: rival.ID, Kind: "ship", Presence: campaign.FactionPresence{Population: 5, Stockpile: map[string]int{"metal": 3, "fuel": 7}}}
	e := &campaign.Encounter{FleetID: rival.ID}
	if sensedLine(c, e) != "" {
		t.Error("told of a ship nobody watched")
	}
	e.Sensed = 1
	if got := sensedLine(c, e); got != "Sensors: a crew of 5." {
		t.Errorf("covered: %q", got)
	}
	e.Sensed = 2
	if got := sensedLine(c, e); got != "Sensors: a crew of 5. In the hold: 7 fuel, 3 metal." {
		t.Errorf("watched: %q", got)
	}
}

// Upkeep: the drive drifts down under way to its floor and no further (a
// fifth slower, never stranded); an Engineer at the engine room holds it
// up, and mends the shield. Someone takes the job up only once the drive
// slows journeys; an Engineer keeps it while anything is below full.
func TestEngineUpkeep(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	sh.rec.Transit = &campaign.Transit{Mode: campaign.ModeRegular, Ticks: 1}
	t.Cleanup(func() { sh.rec.Transit = nil })
	sh.staff = map[string]float64{}
	for d := 0; d < 30; d++ {
		wm.upkeep(sh, history.TicksPerDay)
	}
	if c := sh.driveCondition(); c < 69.9 || c > 70.1 {
		t.Errorf("after 30 days under way: %.1f", c)
	}
	if wm.postWanted(sh.level(), jobEngineer, false) || !wm.postWanted(sh.level(), jobEngineer, true) {
		t.Error("an Engineer taken up above the mark, or not kept")
	}
	for d := 0; d < 60; d++ {
		wm.upkeep(sh, history.TicksPerDay)
	}
	if c := sh.driveCondition(); c != stationsCfg().DriveFloor {
		t.Errorf("after 90 days: %.1f, want the floor", c)
	}
	if !wm.postWanted(sh.level(), jobEngineer, false) {
		t.Error("nobody wanted for a worn drive")
	}
	if s := sh.driveSlow(); s < 1.199 || s > 1.201 {
		t.Errorf("slow %.3f at the floor", s)
	}
	sh.staff = map[string]float64{jobEngineer: 1}
	shield := sh.shield()
	hc := shield.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	hc.Health = hc.MaxHealth / 2
	before := sh.shieldCondition()
	for d := 0; d < 10; d++ {
		wm.upkeep(sh, history.TicksPerDay)
	}
	if c := sh.driveCondition(); c < 69.9 || c > 70.1 {
		t.Errorf("an Engineer 10 days under way: %.1f, want 70", c)
	}
	if got := sh.shieldCondition(); got != before+50 {
		t.Errorf("shield %d after 10 days mended, want %d", got, before+50)
	}
	// A ship whose drive is down (the opening) keeps no condition.
	sh.rec.Transit = nil
	sh.rec.Opening = &campaign.Opening{DriveDown: true}
	if sh.driveKept() || wm.postWanted(sh.level(), jobEngineer, true) {
		t.Error("an Engineer wanted with the drive down")
	}
	sh.rec.Opening = nil
}

// The shield's wear stops at the floor.
func TestShieldWearFloor(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	hc := sh.shield().GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	floor := stationsCfg().ShieldFloor
	for _, c := range []struct{ from, fuel, want int }{{80, 20, 70}, {30, 40, floor}, {floor - 5, 40, floor - 5}} {
		hc.Health = c.from * hc.MaxHealth / 100
		sh.wearShield(c.fuel)
		if got := sh.shieldCondition(); got != c.want {
			t.Errorf("%d worn by %d fuel: %d, want %d", c.from, c.fuel, got, c.want)
		}
		if got := shieldAfterWear(c.from, c.fuel); got != c.want {
			t.Errorf("the travel window's %d by %d: %d, want %d", c.from, c.fuel, got, c.want)
		}
	}
}

// The awake limit is the beds aboard, never fewer than twelve.
func TestAwakeLimitByBeds(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	if n := sleepingBeds(sh.level()); n >= 12 {
		t.Fatalf("%d beds on a new ship", n)
	}
	if got := sh.awakeLimit(); got != 12 {
		t.Fatalf("limit %d, want 12", got)
	}
	rx, ry, _ := ship.HullCenter()
	for sleepingBeds(sh.level()) < 14 {
		placeEntity(t, sh.ms, "bunk", rx, ry, ship.HullDeck)
	}
	if got := sh.awakeLimit(); got != 14 {
		t.Errorf("limit %d with 14 beds", got)
	}
}
