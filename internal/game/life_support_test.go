package game

import (
	"math"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/mlge/ecs"
)

// Life support (ship_stations_plan.md, stage 2b, decisions 27 and 29).

// airDays is d days of life support aboard sh, an hour at a time.
func airDays(wm *WorldManager, sh *playerShip, d int) {
	for i := 0; i < d*24; i++ {
		wm.upkeepAir(sh, history.TicksPerDay/24)
	}
}

// takeUnitAway leaves sh with no life support unit.
func takeUnitAway(sh *playerShip) {
	for _, e := range shipStructures(sh.level())[lifeSupportUnit] {
		sh.level().RemoveEntity(e)
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// The people awake wear life support, docked and on auxiliary power, a
// point a day for every four, down to the floor and no further; one of the
// job at the unit restores four a day, cover half.
func TestLifeSupportWear(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	sh.staff = map[string]float64{}
	n := sh.breathersAwake()
	if n != len(sh.colonists()) || n == 0 {
		t.Fatalf("%d breathing, %d awake", n, len(sh.colonists()))
	}
	sh.rec.Opening = &campaign.Opening{DriveDown: true} // auxiliary power
	airDays(wm, sh, 4)
	if c := sh.airCondition(); !near(c, 100-float64(n)) {
		t.Errorf("%d awake for 4 days: %.2f, want %d", n, c, 100-n)
	}
	sh.rec.Opening = nil
	airDays(wm, sh, 60)
	if c := sh.airCondition(); c != lifeSupportCfg().Floor {
		t.Errorf("unstaffed: %.2f, want the floor", c)
	}
	for _, c := range []struct{ staff, net float64 }{{1, 4 - 0.25*float64(n)}, {0.5, 2 - 0.25*float64(n)}} {
		sh.rec.AirWear = 40
		sh.staff[jobLifeSupport] = c.staff
		airDays(wm, sh, 2)
		if got := sh.airCondition(); !near(got, 60+2*c.net) {
			t.Errorf("staffed %v for 2 days: %.2f, want %.2f", c.staff, got, 60+2*c.net)
		}
	}
}

// The opening and the tutorial never draw a Life support person: twelve
// days with three awake wear nine points, far above the mark.
func TestLifeSupportNotWantedEarly(t *testing.T) {
	noWakeOnSeed(t)
	useContentTables(t)
	isolateSettlements(t)
	ownSaves(t)
	_, wm, err := newExpedition("Early", 5, false)
	if err != nil {
		t.Fatal(err)
	}
	sh := soleShip(wm)
	wakeCrew(t, wm, 3)
	airDays(wm, sh, 12)
	if c := sh.airCondition(); !near(c, 91) {
		t.Errorf("12 days at 3 awake: %.2f, want 91", c)
	}
	if wm.postWanted(sh.level(), jobLifeSupport, false) || sh.airStale() {
		t.Error("someone wanted, or the air stale")
	}
	if !wm.postWanted(sh.level(), jobLifeSupport, true) {
		t.Error("one who has the job would give it up with the air below full")
	}
}

// Below the mark the air is stale: a mood on everyone awake aboard, gone
// within the hour of it clearing, and a patched room refills at half the
// speed.
func TestStaleAir(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	stale := func() (n int) {
		for _, e := range sh.people() {
			if lives.HasMood(components.LifeOf(e), lives.MoodStaleAir) {
				n++
			}
		}
		return n
	}
	sh.rec.AirWear = 29
	shipTicks(wm, 20)
	if stale() != 0 {
		t.Error("stale above the mark")
	}
	sh.rec.AirWear = 35
	shipTicks(wm, 20)
	if got := stale(); got != len(sh.people()) {
		t.Errorf("%d of %d feel the stale air", got, len(sh.people()))
	}
	sh.rec.AirWear = 0
	shipTicks(wm, 900)
	if stale() != 0 {
		t.Error("the stale air's mood outlasts it by more than an hour")
	}

	eng := sh.hull().EngineRoom()
	x, y := eng.X, eng.Y
	refill := func(wear float64) int {
		t.Helper()
		sh.level().SetMiddle(x, y, ship.HullDeck, breachTile, 0)
		shipTicks(wm, 20)
		if sh.airState(x+1, y, ship.HullDeck) != "no air" {
			t.Fatal("no breach")
		}
		sh.level().ClearMiddle(x, y, ship.HullDeck)
		for i := 0; i < 3000; i += 10 {
			sh.rec.AirWear = wear
			shipTicks(wm, 10)
			if sh.airState(x+1, y, ship.HullDeck) == "" {
				return i
			}
		}
		t.Fatal("never refilled")
		return 0
	}
	want := airCfg().RefillTicks
	if got := refill(5); absI(got-want) > 30 {
		t.Errorf("refilled in %d ticks, want about %d", got, want)
	}
	if got := refill(35); absI(got-2*want) > 30 {
		t.Errorf("refilled in %d ticks on stale air, want about %d", got, 2*want)
	}
}

// A ship with no life support unit has no condition: its air is as it was
// before, whatever it had worn to.
func TestNoLifeSupportUnit(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	sh.rec.AirWear = 45
	takeUnitAway(sh)
	airDays(wm, sh, 5)
	if sh.rec.AirWear != 45 || sh.airCondition() != 100 || sh.airStale() || sh.airHeader() != "" || sh.refillSlow() != 1 {
		t.Errorf("wear %v, condition %v, header %q", sh.rec.AirWear, sh.airCondition(), sh.airHeader())
	}
	if wm.postWanted(sh.level(), jobLifeSupport, false) || wm.postWanted(sh.level(), jobLifeSupport, true) {
		t.Error("someone wanted at a unit that is not there")
	}
}

// Stale air draws someone to the job by their own choice; they stand at
// the unit and hold it up, and keep the job while it is below full.
func TestLifeSupportTakenUp(t *testing.T) {
	_, wm := livesExpedition(t, 32)
	sh := soleShip(wm)
	setShield(t, wm, 100)
	shipTicks(wm, 60)
	if n := workerai.JobHolders(sh.level(), sh.name(), jobLifeSupport, nil); n != 0 {
		t.Fatalf("%d in the job with the air fresh", n)
	}
	sh.rec.AirWear = 31
	shipTicks(wm, 60)
	var who *ecs.Entity
	for _, e := range sh.colonists() {
		if components.LifeOf(e).Job == jobLifeSupport {
			if who != nil {
				t.Fatal("two took the job")
			}
			who = e
		}
	}
	if who == nil {
		t.Fatal("stale air: nobody took the job")
	}
	workHour(t, wm, who)
	shipTicks(wm, 400)
	if sh.staffOf(jobLifeSupport) != 1 || !nearStation(who, shipStructures(sh.level())[lifeSupportUnit]) {
		t.Fatalf("not at the unit: staffed %v", sh.staff)
	}
	wear := sh.rec.AirWear
	shipTicks(wm, 300)
	if sh.rec.AirWear >= wear {
		t.Errorf("wear %.3f then %.3f with someone at the unit", wear, sh.rec.AirWear)
	}
}

// Life support works a day and a night shift, as the bridge does: of two
// officers on opposite shifts, one is at the unit by day and the other by
// night.
func TestLifeSupportNightShift(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	setShield(t, wm, 100)
	var day, night *ecs.Entity
	for _, e := range sh.colonists() {
		if lives.NightGuard(colonistName(e), components.LifeOf(e).Age) {
			night = e
		} else {
			day = e
		}
	}
	if day == nil || night == nil {
		t.Fatal("the seed's crew are all of one shift")
	}
	workerai.SetJob(day, jobLifeSupport)
	workerai.SetJob(night, jobLifeSupport)
	unit := shipStructures(sh.level())[lifeSupportUnit]
	for _, c := range []struct {
		name string
		who  *ecs.Entity
		hour int
	}{{"day", day, 12}, {"night", night, 0}} {
		setHour(wm, c.hour)
		sh.rec.AirWear = 20
		shipTicks(wm, 500)
		if sh.staffOf(jobLifeSupport) != 1 || !nearStation(c.who, unit) {
			t.Errorf("%s: staffed %v, the %s officer not at the unit", c.name, sh.staff, c.name)
		}
	}
}

// The empty shift is filled first: with one officer on days, nobody else of
// the day shift takes the job by choice, someone of the night shift does; and
// of two on one shift, one gives it up. A bridge job works the same.
func TestPostsFillTheEmptyShift(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	var day, night []*ecs.Entity
	for _, e := range sh.colonists() {
		l := components.LifeOf(e)
		l.Job, l.JobSetBy = "labourer", ""
		l.Traits = []string{"diligent", "tireless", "quick_hands"} // drawn to both jobs
		if lives.NightGuard(colonistName(e), l.Age) {
			night = append(night, e)
		} else {
			day = append(day, e)
		}
	}
	if len(day) < 2 || len(night) < 1 {
		t.Fatalf("%d of the day shift, %d of the night", len(day), len(night))
	}
	sh.rec.AirWear = 35
	choose := func(e *ecs.Entity) string {
		workerai.ChooseJob(sh.level(), e, components.LifeOf(e), sh.name(), 1)
		return components.LifeOf(e).Job
	}
	a, b, c := day[0], day[1], night[0]
	if j := choose(b); j != jobLifeSupport {
		t.Fatalf("nobody in the job: chose %s", j)
	}
	components.LifeOf(a).Job = jobLifeSupport
	if j := choose(b); j == jobLifeSupport {
		t.Error("a second on the day shift with the night empty")
	}
	if j := choose(c); j != jobLifeSupport {
		t.Errorf("the night shift empty: one of its people chose %s", j)
	}
	// Two on one shift: the first to think again goes, the other stays.
	components.LifeOf(c).Job = "labourer"
	components.LifeOf(b).Job = jobLifeSupport
	if j := choose(a); j == jobLifeSupport {
		t.Error("two on the day shift: neither gave it up")
	}
	if j := choose(b); j != jobLifeSupport {
		t.Errorf("the one left chose %s", j)
	}
}

// coverRun is a ship with one person awake, of the given job, on shift.
func coverRun(t *testing.T, job string) (*WorldManager, *playerShip, *ecs.Entity) {
	t.Helper()
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	setShield(t, wm, 100)
	e := awakeOne(t, wm)
	workerai.SetJob(e, job)
	workHour(t, wm, e)
	return wm, sh, e
}

// Decision 29: an idle Engineer tends the life support unit at half with no
// second Engineer; the drive or the shield worn calls them back, and a Life
// support officer at the unit relieves them.
func TestIdleEngineerTendsLifeSupport(t *testing.T) {
	wm, sh, e := coverRun(t, jobEngineer)
	half := stationsCfg().CoverShare
	sh.rec.AirWear = 10
	shipTicks(wm, 400)
	if sh.staffOf(jobLifeSupport) != half || sh.staffOf(jobEngineer) != 0 {
		t.Fatalf("staffed %v, want life support at half", sh.staff)
	}
	if !wm.postWanted(sh.level(), jobEngineer, true) {
		t.Error("an Engineer with the air below full does not keep the job")
	}
	// Under a point of wear on the drive does not call them back.
	sh.rec.DriveWear = 0.5
	shipTicks(wm, 100)
	if sh.staffOf(jobLifeSupport) != half {
		t.Errorf("left the unit for half a point: %v", sh.staff)
	}
	sh.rec.DriveWear = 20
	shipTicks(wm, 400)
	if sh.staffOf(jobEngineer) != 1 || sh.staffOf(jobLifeSupport) != 0 {
		t.Fatalf("a worn drive: staffed %v, want the engine room", sh.staff)
	}
	// The drive full again, back to the unit, until its own officer comes.
	sh.rec.DriveWear = 0
	shipTicks(wm, 400)
	if sh.staffOf(jobLifeSupport) != half {
		t.Fatalf("the drive full: staffed %v", sh.staff)
	}
	for _, o := range sh.colonists() {
		if o == e {
			continue
		}
		was := components.LifeOf(o).Job
		workerai.SetJob(o, jobLifeSupport)
		if lives.PhaseAt(colonistName(o), components.LifeOf(o), lives.HourNow()) == lives.PhaseWork {
			break
		}
		workerai.SetJob(o, was) // the other shift
	}
	shipTicks(wm, 600)
	if sh.staffOf(jobLifeSupport) != 1 {
		t.Errorf("a Life support officer aboard: staffed %v, want the unit whole", sh.staff)
	}
	if wc := e.GetComponent(components.Worker).(*components.WorkerComponent); wc.Post == lifeSupportUnit {
		t.Error("the Engineer still stands in at the unit")
	}
}

// The mirror (the design's reading): Life support with the air at full
// tends the engine room at half.
func TestIdleLifeSupportTendsTheEngineRoom(t *testing.T) {
	wm, sh, _ := coverRun(t, jobLifeSupport)
	sh.rec.DriveWear = 20
	shipTicks(wm, 400)
	if sh.staffOf(jobEngineer) != stationsCfg().CoverShare || sh.staffOf(jobLifeSupport) != 0 {
		t.Fatalf("staffed %v, want the engine room at half", sh.staff)
	}
	if !wm.postWanted(sh.level(), jobLifeSupport, true) {
		t.Error("Life support with the drive below full does not keep the job")
	}
	wear := sh.rec.DriveWear
	wm.upkeep(sh, history.TicksPerDay)
	if got := wear - sh.rec.DriveWear; !near(got, stationsCfg().EngineerPerDay/2) {
		t.Errorf("restored %.2f a day, want half an Engineer's", got)
	}
	sh.rec.AirWear = 10
	shipTicks(wm, 400)
	if sh.staffOf(jobLifeSupport) != 1 || sh.staffOf(jobEngineer) != 0 {
		t.Errorf("the air worn: staffed %v, want the unit", sh.staff)
	}
}

// The dashboard's header shows life support while worn, beside the drive;
// the Ships tab's row does not.
func TestAirHeader(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	d := &DashboardState{wm: wm, campaign: wm.Campaign}
	if h := d.headerText(false); strings.Contains(h, "Air:") {
		t.Errorf("unworn: %q", h)
	}
	sh.rec.AirWear, sh.rec.DriveWear = 38, 41
	if h := d.headerText(false); !strings.Contains(h, "Drive: 59      Air: 62      Shield: ") {
		t.Errorf("worn: %q", h)
	}
	if l := wm.shipLine(sh); strings.Contains(strings.ToLower(l), "air") {
		t.Errorf("the Ships tab's row: %q", l)
	}
}
