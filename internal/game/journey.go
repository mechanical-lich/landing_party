package game

import (
	"fmt"
	"time"

	"github.com/mechanical-lich/landing_party/internal/audio"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Played journeys (docs/brainstorm/ftl_travel_plan.md, stage 2;
// docs/developer/campaign.md, "Journeys"). A journey from the Star Map that
// takes days puts the ship in transit (campaign.Transit): it has left its
// orbit and steps on with the campaign clock (stepTransit, from
// TickBackground) until it arrives. The ship's level keeps running, so the
// people awake aboard work, eat from the hold and sleep through it; staffed
// colonies live every day of it. Nothing reaches the ship meanwhile: no
// beaming, no landing.
//
// With nobody to play with (nobody awake aboard and no staffed colony) the
// days run by themselves as fast as a frame allows; otherwise the player
// may fast forward (WorldManager.SetFastForward) or play on. Fast forward
// runs the days, it never jumps the date. An incident stops it.

// instantJourneys makes the Star Map's Travel the old instant jump (no
// modes, no transit). The vmtest guest sets it so the scripts written
// before journeys keep their timing; `debug journeys played` clears it.
var instantJourneys bool

// Journey moment kinds (campaign.TransitEvent.Kind).
const (
	// eventAwakeMood: the people awake aboard at this moment of an FTL hop
	// take the awake-hop mood (stage 2's only consequence).
	eventAwakeMood = "awake_mood"
)

// AnyInTransit reports a ship of the player's between locations: the days of
// a journey are running for everyone.
func (wm *WorldManager) AnyInTransit() bool {
	return wm != nil && wm.Campaign.InTransitOf(campaign.OwnerPlayer)
}

// journeyReason is why sh's journey to toID cannot begin now ("" when it
// can).
func (wm *WorldManager) journeyReason(sh *playerShip, toID string) string {
	c := wm.Campaign
	dest := c.Locations[toID]
	switch {
	case sh == nil:
		return errNoShip.Error()
	case sh.rec.InTransit():
		return "the ship is already in transit" // DRAFT
	case dest == nil:
		return "unknown destination"
	case toID == sh.rec.LocationID:
		return "the ship is already here" // DRAFT
	}
	return wm.stayReason(sh) // a fight, or no hull left (ship_fight.go)
}

// BeginJourney sets the ship in view off for toID in mode (campaign.ModeFTL
// or ModeRegular), paying its fuel: the Star Map's travel. A journey with no
// days (a gate jump, a jump of no distance) is made at once, as Travel.
// Otherwise the ship leaves its orbit and is in transit.
func (wm *WorldManager) BeginJourney(toID, mode string) error {
	if err := wm.beginJourney(wm.viewedShip(), toID, mode); err != nil {
		return err
	}
	wm.autoHeld = false // the player's order: a journey with nobody to play runs by itself again
	return nil
}

// beginJourney is BeginJourney for sh.
func (wm *WorldManager) beginJourney(sh *playerShip, toID, mode string) error {
	c := wm.Campaign
	if r := wm.journeyReason(sh, toID); r != "" {
		return fmt.Errorf("%s", r)
	}
	plan := c.Plan(sh.rec, toID, mode)
	if plan.Mode != campaign.ModeGate {
		if r := ftlRefuses(sh, plan.Mode); r != "" {
			return fmt.Errorf("%s", r)
		}
	}
	if plan.Mode == campaign.ModeGate || plan.MaxTicks == 0 {
		return wm.travelPaying(sh, toID)
	}
	hold := storage.ShipProvider{Level: sh.level()}
	owners := []string{sh.name()}
	fuel, navSaved := plan.Fuel, 0
	if plan.Mode == campaign.ModeFTL {
		fuel, navSaved = sh.navigatedFuel(plan.Fuel, true) // plotted at the navigation table before the crew sleep (ship_posts.go)
	}
	if have := storage.CountResource(hold, owners, "fuel"); have < fuel {
		return fmt.Errorf("not enough fuel: have %d, need %d", have, fuel)
	}
	ticks := c.JourneyTicks(sh.rec, toID, plan.Mode)
	days := (ticks + history.TicksPerDay - 1) / history.TicksPerDay
	from := sh.rec.LocationID
	met, _, err := wm.leave(sh, toID, days)
	if err != nil {
		return err
	}
	if fuel > 0 {
		storage.Deduct(hold, owners, map[string]int{"fuel": fuel})
	}
	t := &campaign.Transit{From: from, To: toID, Mode: plan.Mode, Ticks: ticks, Fuel: fuel, Seq: c.TravelSeq, Met: met}
	if plan.Mode == campaign.ModeFTL {
		// The hop's middle: whoever is awake aboard then feels it.
		t.Events = append(t.Events, campaign.TransitEvent{At: max(1, ticks/2), Kind: eventAwakeMood})
		sh.rec.Transit = t
		sh.wearShield(plan.Fuel)      // stage 4: the hop wears the shield
		scheduleExposure(t)           // stage 3
		wm.schedulePodOpenings(sh, t) // stage 4
	}
	sh.rec.Transit = t
	sh.rec.LocationID = "" // under way: at neither end until it arrives (owner, 2026-12-13)
	wm.fastForward = false
	wm.report(sh, "Star Map", fmt.Sprintf("Under way to %s: %s, about %s.", c.KnownName(c.Locations[toID]), modeName(plan.Mode), daysText(t.DaysLeft())), false) // DRAFT
	if navSaved > 0 {
		wm.report(sh, wm.shipWord(sh), fmt.Sprintf("Plotted at the navigation table: %d fuel saved.", navSaved), false) // DRAFT
	}
	return nil
}

// modeName is a travel mode as the player reads it.
func modeName(mode string) string {
	switch mode {
	case campaign.ModeRegular:
		return "regular speed" // DRAFT
	case campaign.ModeGate:
		return "gate jump" // DRAFT
	}
	return "FTL" // DRAFT
}

// daysText is a span of days for a line: "3.4 days", "under a day".
func daysText(d float64) string {
	if d < 1 {
		return "under a day" // DRAFT
	}
	return fmt.Sprintf("%.1f days", d) // DRAFT
}

// stepTransit moves sh's journey on by one tick: its moments as they fall
// due, and arrival at the end.
func (wm *WorldManager) stepTransit(sh *playerShip) {
	t := sh.rec.Transit
	if t == nil {
		return
	}
	sh.advanceJourney(t) // a tick, or more with a Pilot at the helm, less with a worn drive (ship_posts.go)
	for i := range t.Events {
		ev := &t.Events[i]
		if !ev.Done && ev.At <= t.Done {
			ev.Done = true
			wm.journeyMoment(sh, *ev)
		}
	}
	if t.Done >= t.Ticks {
		wm.finishJourney(sh)
	}
}

// journeyMoment plays one moment of sh's journey.
func (wm *WorldManager) journeyMoment(sh *playerShip, ev campaign.TransitEvent) {
	switch ev.Kind {
	case eventAwakeMood:
		n := 0
		now := stasisNow()
		for _, e := range sh.people() {
			if l := components.LifeOf(e); l != nil {
				lives.AddMood(l, lives.MoodFTLAwake, now)
				n++
			}
		}
		if n > 0 {
			wm.report(sh, wm.shipWord(sh), fmt.Sprintf("The hop drags on. %d awake aboard feel it.", n), false) // DRAFT
		}
	default:
		wm.exposureMoment(sh, ev) // stages 3 to 5
	}
}

// exposureMoment plays a moment of the exposure stages (exposure.go).
func (wm *WorldManager) exposureMoment(sh *playerShip, ev campaign.TransitEvent) {
	switch ev.Kind {
	case eventExposure:
		wm.exposure(sh, ev)
	default:
		wm.rareMoment(sh, ev) // stages 4 and 5
	}
}

// rareMoment is a moment of stages 4 and 5.
func (wm *WorldManager) rareMoment(sh *playerShip, ev campaign.TransitEvent) {
	switch ev.Kind {
	case eventPodOpens:
		wm.podOpens(sh, ev)
	default:
		wm.strangeMoment(sh, ev) // stage 5
	}
}

// strangeMoment is a moment of stage 5; none yet.
func (wm *WorldManager) strangeMoment(*playerShip, campaign.TransitEvent) {}

// people is everyone living aboard the ship's level who has a life (the
// awake people; sleepers are in pods, on no level).
func (sh *playerShip) people() []*ecs.Entity {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	var out []*ecs.Entity
	for _, e := range lvl.Entities {
		if components.LifeOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			out = append(out, e)
		}
	}
	return out
}

// finishJourney ends sh's journey: the ship arrives.
func (wm *WorldManager) finishJourney(sh *playerShip) {
	c := wm.Campaign
	t := sh.rec.Transit
	if t == nil {
		return
	}
	sh.rec.Transit = nil
	ff := wm.fastForward
	wm.fastForward = false
	if err := wm.arrive(sh, t.To, t.Met); err != nil {
		message.PostMessage("Star Map", "Arrival failed: "+err.Error())
		return
	}
	audio.PlayGlobal("notify")
	wm.arrivalLines(sh, t) // navigation's fuel, the helm's days (ship_posts.go)
	who := "Arrived"       // DRAFT
	if wm.manyShips() {
		who = sh.title() + " arrived" // which ship (stage 2) DRAFT
	}
	wm.report(sh, "Star Map", fmt.Sprintf("%s at %s.", who, c.KnownName(c.Locations[t.To])), false) // DRAFT
	wm.arrived = true
	wm.arrivedShip = sh.rec.ID // which ship (stage 3: several journeys at once)
	// A route goes on (stage 6, decision 18): a stop on the way keeps the
	// fast forward; the last stop, or a route stopped short, ends it.
	if wm.nextLeg(sh) {
		wm.fastForward = ff && !wm.autoHeld
	}
	if !wm.AnyInTransit() {
		wm.autoHeld = false
	}
}

// TakeArrived reports (once) that a journey ended since it was last asked:
// the Star Map refreshes its lists.
func (wm *WorldManager) TakeArrived() bool {
	a := wm.arrived
	wm.arrived = false
	return a
}

// nobodyToPlay reports a journey with nothing for the player to do: nobody
// awake aboard any ship and no colony staffed.
func (wm *WorldManager) nobodyToPlay() bool {
	for _, sh := range wm.ships {
		if len(sh.colonists()) > 0 {
			return false
		}
	}
	for _, ms := range wm.loaded {
		if isStaffed(ms) {
			return false
		}
	}
	return true
}

// AutoForward reports a journey under way that runs by itself (nobody to
// play with).
// A report that stops a fast forward holds this one too (autoHeld) until
// the player sets the fast forward again (ship_reports.go).
func (wm *WorldManager) AutoForward() bool {
	return wm.AnyInTransit() && wm.nobodyToPlay() && !wm.autoHeld && !wm.Campaign.Fight.On()
}

// FastForwarding reports a journey whose days are being run quickly: by
// itself, or by the player's choice.
func (wm *WorldManager) FastForwarding() bool {
	return wm.AnyInTransit() && !wm.Campaign.Fight.On() && (wm.fastForward || wm.nobodyToPlay() && !wm.autoHeld)
}

// SetFastForward is the player's choice to run the journey's days quickly
// (true) or play on (false).
func (wm *WorldManager) SetFastForward(on bool) {
	wm.fastForward = on && wm.AnyInTransit()
	if on {
		wm.autoHeld = false
	}
}

// fastForwardWallBudget stops a frame's fast forward once the tuning's
// frame_budget_ms of wall-clock time has passed, so the game keeps its frame
// rate on a slow machine. The VM test guest turns it off (vmhook.go): there
// a frame runs the tuning's whole ticks a frame, as on a machine fast enough
// never to reach the budget, so a script replays the same way however busy
// the host is.
var fastForwardWallBudget = true

// fastForwardFrame runs the extra ticks of a fast-forwarded journey this
// frame (the frame's own ticks already ran: ran of them, the speed keys'
// factor): up to the tuning's ticks a frame, within its time budget, stopping at arrival, a stopped clock or
// anything that needs the player (an incident ends the player's fast
// forward). live is the level on screen, nil on the dashboard.
func (wm *WorldManager) fastForwardFrame(live *MainState, ran int) {
	if wm.PopupUp() {
		wm.fastForward = false
	}
	if !wm.FastForwarding() || wm.ClockStopped() || (live != nil && (live.clockStopped() || live.rogueEntity != nil)) {
		return
	}
	cfg := campaign.TravelCfg()
	n := max(cfg.FFTicksPerFrame, 1)
	if wm.nobodyToPlay() && !wm.autoHeld {
		n = max(cfg.AutoTicksPerFrame, n)
	}
	deadline := time.Now().Add(time.Duration(max(cfg.FrameBudgetMS, 1)) * time.Millisecond)
	for i := max(ran, 1); i < n; i++ {
		if !wm.AnyInTransit() || wm.ClockStopped() || (live != nil && live.clockStopped()) {
			return
		}
		if live != nil {
			fspath.ResetFrameCounter()
			live.stepWorld()
			live.advanceClock()
		}
		wm.TickBackground(live)
		if wm.PopupUp() {
			wm.fastForward = false
			return
		}
		if fastForwardWallBudget && i%4 == 0 && time.Now().After(deadline) {
			return
		}
	}
}

// awakeAboard is who is awake aboard the ship: everyone a hop would
// expose (people and robots), by name.
func (sh *playerShip) awakeAboard() []string {
	var out []string
	for _, e := range sh.colonists() {
		out = append(out, colonistName(e))
	}
	if lvl := sh.level(); lvl != nil {
		for _, e := range lvl.Entities {
			if components.LifeOf(e) != nil && !e.HasComponent(components.Worker) && !e.HasComponent(rlcomponents.Dead) {
				out = append(out, colonistName(e)) // the young
			}
		}
	}
	return out
}

// transitLine is the journey of the ship in view for a header: "In transit
// to X: FTL, 2.4 days to go".
func (wm *WorldManager) transitLine() string {
	if wm == nil || wm.Campaign == nil {
		return ""
	}
	sh := wm.viewedShip()
	t := sh.transit()
	if t == nil && wm.manyShips() {
		// Another ship under way (stage 3): the first, by name.
		for _, o := range wm.ships {
			if o.transit() != nil {
				sh, t = o, o.transit()
				break
			}
		}
	}
	if t == nil {
		return ""
	}
	line := fmt.Sprintf("In transit to %s: %s, %s to go", wm.Campaign.KnownName(wm.Campaign.Locations[t.To]), modeName(t.Mode), daysText(t.DaysLeft())) // DRAFT
	if wm.manyShips() {
		if sh != wm.viewedShip() {
			line = sh.title() + ": " + line // another ship's journey, by name (stage 3) DRAFT
		}
		if n := wm.underWay(); n > 1 {
			line += fmt.Sprintf(" (%d under way)", n) // DRAFT
		}
	}
	switch {
	case wm.AutoForward():
		line += " (fast forward: nobody awake)" // DRAFT
	case wm.fastForward:
		line += " (fast forward)" // DRAFT
	}
	return line
}

// ffShown reports the level's fast-forward button: a journey under way
// that the player may run quickly (not one running by itself).
func (s *MainState) ffShown() bool {
	return s.wm != nil && s.wm.AnyInTransit() && !s.wm.AutoForward() && s.ffBtn != nil
}

// syncFFBtn names what a click on the fast-forward button does.
func (s *MainState) syncFFBtn() {
	if s.wm.fastForward {
		s.ffBtn.Text = "Normal speed" // DRAFT
	} else {
		s.ffBtn.Text = "Fast forward" // DRAFT
	}
}

// shortTransitLine is the ship in view's journey in brief, for the
// dashboard's header: "to X, 20.0 days" (else another ship's, by name).
func (wm *WorldManager) shortTransitLine() string {
	sh := wm.viewedShip()
	t := sh.transit()
	if t == nil {
		return wm.transitLine()
	}
	return fmt.Sprintf("to %s, %s", wm.Campaign.KnownName(wm.Campaign.Locations[t.To]), daysText(t.DaysLeft())) // DRAFT
}
