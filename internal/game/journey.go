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

// InTransit reports a ship between locations.
func (wm *WorldManager) InTransit() bool { return wm != nil && wm.Campaign.InTransit() }

// journeyReason is why a journey to toID cannot begin now ("" when it can).
func (wm *WorldManager) journeyReason(toID string) string {
	c := wm.Campaign
	dest := c.Locations[toID]
	switch {
	case c.InTransit():
		return "the ship is already in transit" // DRAFT
	case dest == nil:
		return "unknown destination"
	case toID == c.CurrentLocationID:
		return "the ship is already here" // DRAFT
	}
	return ""
}

// BeginJourney sets the ship off for toID in mode (campaign.ModeFTL or
// ModeRegular), paying its fuel. A journey with no days (a gate jump, a
// jump of no distance) is made at once, as Travel. Otherwise the ship
// leaves its orbit and is in transit.
func (wm *WorldManager) BeginJourney(toID, mode string) error {
	c := wm.Campaign
	if r := wm.journeyReason(toID); r != "" {
		return fmt.Errorf("%s", r)
	}
	plan := c.Plan(toID, mode)
	if plan.Mode != campaign.ModeGate {
		if r := wm.openingRefuses(plan.Mode); r != "" {
			return fmt.Errorf("%s", r)
		}
	}
	if plan.Mode == campaign.ModeGate || plan.MaxTicks == 0 {
		return wm.TravelPaying(toID)
	}
	hold := storage.ShipProvider{Level: wm.ShipLevel()}
	owners := []string{wm.shipSettlementName()}
	if have := storage.CountResource(hold, owners, "fuel"); have < plan.Fuel {
		return fmt.Errorf("not enough fuel: have %d, need %d", have, plan.Fuel)
	}
	ticks := c.JourneyTicks(toID, plan.Mode)
	days := (ticks + history.TicksPerDay - 1) / history.TicksPerDay
	from := c.CurrentLocationID
	met, _, err := wm.leave(toID, days)
	if err != nil {
		return err
	}
	if plan.Fuel > 0 {
		storage.Deduct(hold, owners, map[string]int{"fuel": plan.Fuel})
	}
	t := &campaign.Transit{From: from, To: toID, Mode: plan.Mode, Ticks: ticks, Fuel: plan.Fuel, Seq: c.TravelSeq, Met: met}
	if plan.Mode == campaign.ModeFTL {
		// The hop's middle: whoever is awake aboard then feels it.
		t.Events = append(t.Events, campaign.TransitEvent{At: max(1, ticks/2), Kind: eventAwakeMood})
		c.Transit = t
		wm.wearShield(plan.Fuel)  // stage 4: the hop wears the shield
		scheduleExposure(t)       // stage 3
		wm.schedulePodOpenings(t) // stage 4
	}
	c.Transit = t
	wm.fastForward = false
	message.PostMessage("Star Map", fmt.Sprintf("Under way to %s: %s, about %s.", c.KnownName(c.Locations[toID]), modeName(plan.Mode), daysText(t.DaysLeft()))) // DRAFT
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

// stepTransit moves a journey on by one tick: its moments as they fall
// due, and arrival at the end.
func (wm *WorldManager) stepTransit() {
	t := wm.Campaign.Transit
	if t == nil {
		return
	}
	t.Done++
	for i := range t.Events {
		ev := &t.Events[i]
		if !ev.Done && ev.At <= t.Done {
			ev.Done = true
			wm.journeyMoment(*ev)
		}
	}
	if t.Done >= t.Ticks {
		wm.finishJourney()
	}
}

// journeyMoment plays one moment of the journey under way.
func (wm *WorldManager) journeyMoment(ev campaign.TransitEvent) {
	switch ev.Kind {
	case eventAwakeMood:
		n := 0
		now := stasisNow()
		for _, e := range wm.shipPeople() {
			if l := components.LifeOf(e); l != nil {
				lives.AddMood(l, lives.MoodFTLAwake, now)
				n++
			}
		}
		if n > 0 {
			message.PostMessage("Ship", fmt.Sprintf("The hop drags on. %d awake aboard feel it.", n)) // DRAFT
		}
	default:
		wm.exposureMoment(ev) // stages 3 to 5
	}
}

// exposureMoment plays a moment of the exposure stages (exposure.go).
func (wm *WorldManager) exposureMoment(ev campaign.TransitEvent) {
	switch ev.Kind {
	case eventExposure:
		wm.exposure(ev)
	default:
		wm.rareMoment(ev) // stages 4 and 5
	}
}

// rareMoment is a moment of stages 4 and 5.
func (wm *WorldManager) rareMoment(ev campaign.TransitEvent) {
	switch ev.Kind {
	case eventPodOpens:
		wm.podOpens(ev)
	default:
		wm.strangeMoment(ev) // stage 5
	}
}

// strangeMoment is a moment of stage 5; none yet.
func (wm *WorldManager) strangeMoment(campaign.TransitEvent) {}

// shipPeople is everyone living aboard the ship's level who has a life
// (the awake people; sleepers are in pods, on no level).
func (wm *WorldManager) shipPeople() []*ecs.Entity {
	if wm.shipLevel == nil || wm.shipLevel.level == nil {
		return nil
	}
	var out []*ecs.Entity
	for _, e := range wm.shipLevel.level.Entities {
		if components.LifeOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			out = append(out, e)
		}
	}
	return out
}

// finishJourney ends the journey under way: the ship arrives.
func (wm *WorldManager) finishJourney() {
	c := wm.Campaign
	t := c.Transit
	if t == nil {
		return
	}
	c.Transit = nil
	wm.fastForward = false
	if err := wm.arrive(t.To, t.Met); err != nil {
		message.PostMessage("Star Map", "Arrival failed: "+err.Error())
		return
	}
	audio.PlayGlobal("notify")
	message.PostMessage("Star Map", fmt.Sprintf("Arrived at %s.", c.KnownName(c.Locations[t.To]))) // DRAFT
	wm.arrived = true
}

// TakeArrived reports (once) that a journey ended since it was last asked:
// the Star Map refreshes its lists.
func (wm *WorldManager) TakeArrived() bool {
	a := wm.arrived
	wm.arrived = false
	return a
}

// nobodyToPlay reports a journey with nothing for the player to do: nobody
// awake aboard and no colony staffed.
func (wm *WorldManager) nobodyToPlay() bool {
	if len(wm.ShipColonists()) > 0 {
		return false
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
func (wm *WorldManager) AutoForward() bool { return wm.InTransit() && wm.nobodyToPlay() }

// FastForwarding reports a journey whose days are being run quickly: by
// itself, or by the player's choice.
func (wm *WorldManager) FastForwarding() bool {
	return wm.InTransit() && (wm.fastForward || wm.nobodyToPlay())
}

// SetFastForward is the player's choice to run the journey's days quickly
// (true) or play on (false).
func (wm *WorldManager) SetFastForward(on bool) { wm.fastForward = on && wm.InTransit() }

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
	if wm.nobodyToPlay() {
		n = max(cfg.AutoTicksPerFrame, n)
	}
	deadline := time.Now().Add(time.Duration(max(cfg.FrameBudgetMS, 1)) * time.Millisecond)
	for i := max(ran, 1); i < n; i++ {
		if !wm.InTransit() || wm.ClockStopped() || (live != nil && live.clockStopped()) {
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
		if i%4 == 0 && time.Now().After(deadline) {
			return
		}
	}
}

// awakeAboard is who is awake aboard the ship: everyone a hop would
// expose (people and robots), by name.
func (wm *WorldManager) awakeAboard() []string {
	var out []string
	for _, e := range wm.ShipColonists() {
		out = append(out, colonistName(e))
	}
	if wm.shipLevel != nil && wm.shipLevel.level != nil {
		for _, e := range wm.shipLevel.level.Entities {
			if components.LifeOf(e) != nil && !e.HasComponent(components.Worker) && !e.HasComponent(rlcomponents.Dead) {
				out = append(out, colonistName(e)) // the young
			}
		}
	}
	return out
}

// transitLine is the journey under way for a header: "In transit to X:
// FTL, 2.4 days to go".
func (wm *WorldManager) transitLine() string {
	if wm == nil || wm.Campaign == nil {
		return ""
	}
	t := wm.Campaign.Transit
	if t == nil {
		return ""
	}
	line := fmt.Sprintf("In transit to %s: %s, %s to go", wm.Campaign.KnownName(wm.Campaign.Locations[t.To]), modeName(t.Mode), daysText(t.DaysLeft())) // DRAFT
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
	return s.wm != nil && s.wm.InTransit() && !s.wm.AutoForward() && s.ffBtn != nil
}

// syncFFBtn names what a click on the fast-forward button does.
func (s *MainState) syncFFBtn() {
	if s.wm.fastForward {
		s.ffBtn.Text = "Normal speed" // DRAFT
	} else {
		s.ffBtn.Text = "Fast forward" // DRAFT
	}
}
