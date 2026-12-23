package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The bridge and the Engineer (docs/brainstorm/ship_stations_plan.md,
// stage 2a; docs/developer/the_ship.md, "The bridge and the Engineer").
// Four of the ship's jobs stand at posts (workerai/posts.go): the Pilot at
// the helm, the Navigator at the navigation table, the Sensors officer at
// the sensor console, the Engineer in the engine room. What a post gives is
// counted by whether someone stands at it, looked at every sample_ticks
// (generation.json travel.stations): a Pilot at the helm speeds a
// regular-speed journey for the ticks they are there, a Navigator saves
// fuel (an FTL hop's as it leaves, a regular journey's by the share of it
// staffed), the sensor console makes a scan cheaper and tells more of a
// ship met, an Engineer holds the drive's and the shield's condition up
// unasked. Nobody at a post: the ship works as it did before, and
// the drive and shield settle at their floors. Each ship for itself; a
// ship out of sight steps its people as any ship does. Rival and grey
// ships have no posts.

// The ship's jobs with posts (data/lives.json).
const (
	jobPilot     = "pilot"
	jobNavigator = "navigator"
	jobSensors   = "sensors"
	jobEngineer  = "engineer"
)

// stationsCfg is the stations' tuning.
func stationsCfg() campaign.StationsConfig { return campaign.TravelCfg().Stations }

// installPostHooks gives the workers the game's say on the posts.
func (wm *WorldManager) installPostHooks() {
	workerai.PostWanted = wm.postWanted
	workerai.PostHasWork = func(level *world.Level, job string, at bool) bool {
		sh := wm.shipOfLevel(level)
		return sh != nil && sh.rec != nil && sh.postHasWork(job, at)
	}
	workerai.HullMended = wm.hullMended // hull_repair.go
	workerai.OutsideHull = onGantryDeck // a patch beside a gantry is hull wall (ship_airlocks.go)
}

// postWanted is workerai.PostWanted: whether job's post aboard the ship
// whose level this is wants someone now. The bridge wants its people while
// the ship is under way or has a route (the helm only at regular speed:
// FTL is flown asleep); the engine room (engineerWanted) while the drive
// runs and has worn.
func (wm *WorldManager) postWanted(level *world.Level, job string, holding bool) bool {
	sh := wm.shipOfLevel(level)
	if sh == nil || sh.rec == nil || !sh.rec.Deck {
		return false
	}
	t := sh.rec.Transit
	switch job {
	case jobPilot:
		return t != nil && t.Mode == campaign.ModeRegular
	case jobNavigator, jobSensors:
		return t != nil || len(sh.rec.Route) > 0
	case jobEngineer:
		return sh.engineerWanted(holding)
	case jobLifeSupport:
		return sh.lifeSupportWanted(holding)
	case jobGunner:
		return false // the player's to give; the order to fire calls someone (ship_guns.go)
	}
	return false
}

// engineerWanted reports an engine room with work, on a ship whose drive
// runs. Someone takes the Engineer's job up when the drive has worn below
// the mark where journeys slow, or the shield is failing; an Engineer
// keeps it while the drive or the shield is below full, or life support is
// (they tend it when their own are full: life_support.go).
func (sh *playerShip) engineerWanted(holding bool) bool {
	if holding {
		return sh.damaged() || sh.engineWorn() || sh.airKept() && sh.rec.AirWear > 0
	}
	if !sh.driveKept() {
		return false
	}
	return sh.driveCondition() < stationsCfg().DriveMark ||
		sh.shield() != nil && sh.shieldCondition() < campaign.TravelCfg().Shield.FailingBelow
}

// engineWorn reports the drive (one that runs) or the shield below full.
func (sh *playerShip) engineWorn() bool {
	return sh.driveKept() && (sh.rec.DriveWear > 0 || sh.shield() != nil && sh.shieldCondition() < 100)
}

// staffOf is how well job's posts aboard sh were staffed at the last look
// (0 to 1).
func (sh *playerShip) staffOf(job string) float64 {
	if sh == nil {
		return 0
	}
	return sh.staff[job]
}

// staffNow looks at the posts aboard sh now, and keeps what it saw.
func (sh *playerShip) staffNow() map[string]float64 {
	if sh == nil || sh.level() == nil {
		return map[string]float64{}
	}
	sh.staff = workerai.PostStaff(sh.level(), sh.name(), stationsCfg().CoverShare)
	return sh.staff
}

// stepStations is one tick of sh's posts: every sample_ticks a look at who
// stands where, and the upkeep that look gives (the drive, the shield's
// repair order).
func (wm *WorldManager) stepStations(sh *playerShip) {
	if sh == nil || sh.rec == nil || !sh.rec.Deck || sh.level() == nil {
		return
	}
	cfg := stationsCfg()
	n := max(cfg.SampleTicks, 1)
	sh.stationTicks++
	if sh.stationTicks%n != 0 {
		return
	}
	staff := sh.staffNow()
	if b := staff[jobNavigator]; b > 0 { // a plot at the navigation table, for an FTL hop soon
		if !sh.plotHolds() {
			sh.rec.NavPlot = 0
		}
		sh.rec.NavPlot, sh.rec.NavPlotAt = max(sh.rec.NavPlot, b), stasisNow()
	}
	wm.mendDamage(sh, n) // a fight's (station_damage.go)
	wm.upkeep(sh, n)
	wm.upkeepAir(sh, n) // life_support.go
}

// plotHolds reports a plot at the navigation table recent enough for an
// FTL hop leaving now.
func (sh *playerShip) plotHolds() bool {
	if sh.rec.NavPlot <= 0 {
		return false
	}
	return float64(stasisNow()-sh.rec.NavPlotAt) <= stationsCfg().NavPlotDays*float64(history.TicksPerDay)
}

// navShare is how well an FTL hop leaving now is plotted: the table's
// staffing in staff, or the plot that still holds.
func (sh *playerShip) navShare(staff map[string]float64) float64 {
	b := staff[jobNavigator]
	if sh.plotHolds() {
		b = max(b, sh.rec.NavPlot)
	}
	return b
}

// driveKept reports a ship whose drive has a condition to keep: a human
// run's ship (it has pods), its drive running (not the damaged opening's)
// and aboard.
func (sh *playerShip) driveKept() bool {
	if sh == nil || sh.rec == nil || sh.rec.DriveDown() || noDriveAboard(sh) {
		return false
	}
	return sh.hasShieldRun()
}

// driveCondition is the drive's condition, 0 to 100.
func (sh *playerShip) driveCondition() float64 {
	if sh == nil || sh.rec == nil {
		return 100
	}
	return max(100-sh.rec.DriveWear-sh.rec.DriveHurt, 0)
}

// driveSlow is how much longer a journey runs for a worn drive: 1 at the
// mark and above, rising to 1 + drive_slow_at_floor at the floor.
func (sh *playerShip) driveSlow() float64 {
	if !sh.driveKept() {
		return 1
	}
	cfg := stationsCfg()
	c := sh.driveCondition()
	if c >= cfg.DriveMark || cfg.DriveMark <= cfg.DriveFloor {
		return 1
	}
	f := (cfg.DriveMark - c) / (cfg.DriveMark - cfg.DriveFloor)
	return 1 + cfg.DriveSlowAtFloor*min(f, 1)
}

// upkeep is n ticks of the engine room aboard sh: the drive drifts down
// under way and an Engineer at their post holds it up, never below the
// floor; the Engineer mends the shield too, up to full.
func (wm *WorldManager) upkeep(sh *playerShip, n int) {
	if !sh.driveKept() {
		return
	}
	cfg := stationsCfg()
	per := float64(n) / float64(history.TicksPerDay)
	w := sh.rec.DriveWear
	if t := sh.rec.Transit; t != nil && t.Mode != campaign.ModeGate {
		w += cfg.DriveDriftPerDay * per
	}
	w -= cfg.EngineerPerDay * sh.staffOf(jobEngineer) * per
	w = max(0, min(w, 100-cfg.DriveFloor))
	sh.rec.DriveWear = w
	if b := sh.staffOf(jobEngineer); b > 0 {
		sh.mendShield(cfg.ShieldPerDay * b * per)
	}
}

// mendShield adds pts of condition to sh's shield, a whole point at a
// time (the part kept on the ship), never past full.
func (sh *playerShip) mendShield(pts float64) {
	e := sh.shield()
	if e == nil {
		return
	}
	hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	if hc.Health >= hc.MaxHealth {
		sh.rec.ShieldMend = 0
		return
	}
	sh.rec.ShieldMend += pts
	whole := int(sh.rec.ShieldMend)
	if whole < 1 {
		return
	}
	sh.rec.ShieldMend -= float64(whole)
	hc.Health = min(hc.MaxHealth, hc.Health+whole*max(hc.MaxHealth, 1)/100)
	setShieldSprite(e)
}

// journeyRate is how many thousandths of a tick of progress sh's journey t
// makes in a tick: 1000 as before, more with a Pilot at the helm at regular
// speed (regular_days_mult over the days the helm's staffing gives), less
// with a worn drive.
func (sh *playerShip) journeyRate(t *campaign.Transit) int {
	rate := 1000.0
	if t.Mode == campaign.ModeRegular {
		if b := sh.staffOf(jobPilot); b > 0 {
			mult := float64(max(campaign.TravelCfg().RegularDaysMult, 1))
			days := mult - b*(mult-stationsCfg().PilotDaysMult)
			if days > 0 {
				rate = rate * mult / days
			}
		}
	}
	if s := sh.driveSlow(); s > 1 {
		rate /= s
	}
	return int(math.Round(rate))
}

// advanceJourney moves t, sh's journey, on by a tick of the clock: its
// progress by the rate, the navigation table's staffing counted.
func (sh *playerShip) advanceJourney(t *campaign.Transit) {
	t.Elapsed++
	if t.Mode == campaign.ModeRegular {
		t.Nav += int(math.Round(2 * sh.staffOf(jobNavigator)))
	}
	rate := sh.journeyRate(t)
	if rate == 1000 && t.Carry == 0 {
		t.Done++ // nobody at the helm, a sound drive: as before
		return
	}
	t.Carry += rate
	step := t.Carry / 1000
	t.Carry -= step * 1000
	t.Done += step
	switch {
	case step > 1:
		t.Gained += step - 1
	case step < 1:
		t.Lost += 1 - step
	}
}

// navCut is the share of fuel the navigation table saves at staffing b.
func navCut(b float64) float64 { return stationsCfg().NavFuelCut * b }

// navigatedFuel is an FTL hop's fuel with the navigation table aboard sh
// staffed as it leaves, or plotted within nav_plot_days, and what that
// saved. The hop spends the plot (spend).
func (sh *playerShip) navigatedFuel(fuel int, spend bool) (int, int) {
	saved := int(math.Round(float64(fuel) * navCut(sh.navShare(sh.staffNow()))))
	if spend {
		sh.rec.NavPlot, sh.rec.NavPlotAt = 0, 0
	}
	return fuel - saved, saved
}

// arrivalLines are sh's lines on finishing t: fuel the navigation table
// saved over a regular-speed journey (given back to the hold), the time
// the helm gained and the worn drive lost.
func (wm *WorldManager) arrivalLines(sh *playerShip, t *campaign.Transit) {
	if t.Mode == campaign.ModeRegular && t.Nav > 0 && t.Elapsed > 0 && t.Fuel > 0 {
		share := float64(t.Nav) / float64(2*t.Elapsed)
		if back := int(math.Round(float64(t.Fuel) * navCut(min(share, 1)))); back > 0 {
			sh.addToHold("fuel", back)
			wm.report(sh, wm.shipWord(sh), fmt.Sprintf("Navigation saved %d fuel on the way.", back), false) // DRAFT
		}
	}
	tenth := history.TicksPerDay / 10
	if t.Gained >= tenth {
		wm.report(sh, wm.shipWord(sh), fmt.Sprintf("A Pilot at the helm: %s sooner.", daysText(float64(t.Gained)/float64(history.TicksPerDay))), false) // DRAFT
	}
	if t.Lost >= tenth {
		wm.report(sh, wm.shipWord(sh), fmt.Sprintf("The worn drive: %s later.", daysText(float64(t.Lost)/float64(history.TicksPerDay))), false) // DRAFT
	}
}

// scanFuel is a scan's fuel from sh with its sensor console's staffing at
// the last look.
func (sh *playerShip) scanFuel(cost int) int {
	return cost - int(math.Round(float64(cost)*stationsCfg().SensorsScanCut*sh.staffOf(jobSensors)))
}

// sense marks the encounter sh met with its sensor console's staffing
// now: 2 a Sensors officer, 1 another bridge officer standing in.
func (sh *playerShip) sense(e *campaign.Encounter) {
	if e == nil || sh == nil || e.Sensed != 0 {
		return
	}
	switch b := sh.staffNow()[jobSensors]; {
	case b >= 1:
		e.Sensed = 2
	case b > 0:
		e.Sensed = 1
	}
}

// sensedLine is what the sensors tell of the ship an encounter met: its
// crew, and with a Sensors officer what it carries ("" when nobody was at
// the console, or nothing is known of it).
func sensedLine(c *campaign.Campaign, e *campaign.Encounter) string {
	if e == nil || e.Sensed == 0 {
		return ""
	}
	f := c.FleetByID(e.FleetID)
	if f == nil {
		return ""
	}
	line := fmt.Sprintf("Sensors: a crew of %d.", f.Presence.Population) // DRAFT
	if e.Sensed < 2 {
		return line
	}
	if len(f.Presence.Stockpile) == 0 {
		return line + " The hold is empty." // DRAFT
	}
	keys := make([]string, 0, len(f.Presence.Stockpile))
	for k, n := range f.Presence.Stockpile {
		if n > 0 {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%d %s", f.Presence.Stockpile[k], itemWord(k)))
	}
	return line + " In the hold: " + strings.Join(parts, ", ") + "." // DRAFT
}

// itemWord is a blueprint's name for a line, lower case ("metal").
func itemWord(bp string) string {
	return strings.ToLower(strings.ReplaceAll(bp, "_", " "))
}

// awakeLimit is how many may be awake aboard sh (decision 15): the beds
// aboard, never fewer than the ship's floor (RosterCap, twelve). 0 is no
// limit (a campaign built by hand).
func (sh *playerShip) awakeLimit() int {
	if sh == nil || sh.rec == nil || sh.rec.RosterCap <= 0 {
		return 0
	}
	n := sh.rec.RosterCap
	if lvl := sh.level(); lvl != nil {
		n = max(n, sleepingBeds(lvl))
	}
	return n
}

// sleepingBeds is the beds on level people sleep in (not treatment beds).
func sleepingBeds(level *world.Level) int {
	n := 0
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e != nil && e.HasComponent(components.Bed) && !components.IsTreatmentBed(e) && !e.HasComponent(rlcomponents.Dead) {
				n++
			}
		}
	}
	return n
}

// awakeFloor is the fewest a ship claimed, launched or made may have
// awake, whatever its beds; people already aboard raise it.
func awakeFloor(people int) int {
	return max(stationsCfg().MinAwake, people, 1)
}

// shieldAfterWear is a shield's condition after an FTL hop of fuel's wear:
// the wear stops at the floor (a shield already below it wears no more).
func shieldAfterWear(cond, fuel int) int {
	floor := stationsCfg().ShieldFloor
	return max(min(cond, floor), cond-shieldWear(fuel), 0)
}

// driveHeader is the drive for the dashboard's header: down on auxiliary
// power (the damaged opening), its condition while worn, else "".
func (sh *playerShip) driveHeader() string {
	if dl := driveLine(sh.record()); dl != "" {
		return dl
	}
	if sh.driveKept() && sh.driveCondition() <= 99 {
		return fmt.Sprintf("Drive: %d", int(sh.driveCondition())) // DRAFT
	}
	return ""
}
