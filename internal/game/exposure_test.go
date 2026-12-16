package game

import (
	"math/rand"
	"reflect"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
)

// An FTL hop schedules its exposure moments every exposure_every ticks;
// regular speed schedules none.
func TestExposureScheduled(t *testing.T) {
	playedJourneys(t)
	c, wm := livesExpedition(t, 41)
	if err := wm.BeginJourney(c.StartID, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	for _, ev := range runShip(c).Transit.Events {
		if ev.Kind == eventExposure {
			t.Fatal("regular speed exposes")
		}
	}
	cancelJourney(runShip(c))
	if err := wm.BeginJourney(c.StartID, campaign.ModeFTL); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, ev := range runShip(c).Transit.Events {
		if ev.Kind == eventExposure {
			n++
		}
	}
	if want := (runShip(c).Transit.Ticks - 1) / campaign.TravelCfg().ExposureEvery; n != want || n == 0 {
		t.Errorf("%d exposure moments in %d ticks, want %d", n, runShip(c).Transit.Ticks, want)
	}
}

// Marked: a lasting trait with its effect now; shaken: the mood. A person
// who dreads the pods will not go into one, and All to pods names them.
func TestExposureOutcomes(t *testing.T) {
	_, wm := livesExpedition(t, 42)
	people := soleShip(wm).colonists()
	rng := rand.New(rand.NewSource(1))
	a := people[0]
	wm.exposeOutcome(soleShip(wm), a, outcomeShaken, rng)
	if !lives.HasMood(components.LifeOf(a), lives.MoodFTLShaken) {
		t.Fatal("shaken left no mood")
	}
	b := people[1]
	nc := b.GetComponent(components.Needs).(*components.NeedsComponent)
	maxEx := nc.MaxExhaustion
	if !lives.Mark(b, "fears_the_dark") || nc.MaxExhaustion >= maxEx {
		t.Fatalf("the dark mark changed nothing: %d -> %d", maxEx, nc.MaxExhaustion)
	}
	if lives.Mark(b, "fears_the_dark") {
		t.Error("marked twice with one mark")
	}
	c := people[2]
	lives.Mark(c, "pod_dread")
	if r := wm.stasisReason(c); r != "they will not go into a pod" {
		t.Errorf("pod dread: reason %q", r)
	}
	_, left := wm.AllToPods()
	found := false
	for _, n := range left {
		found = found || n == colonistName(c)
	}
	if !found {
		t.Errorf("All to pods sent the one who dreads the pods (left %v)", left)
	}
	// A marked outcome on someone with every mark is shaken instead.
	d := people[3]
	for _, m := range lives.Get().Marks() {
		lives.Mark(d, m.ID)
	}
	wm.exposeOutcome(soleShip(wm), d, outcomeMarked, rng)
	if !lives.HasMood(components.LifeOf(d), lives.MoodFTLShaken) {
		t.Error("a full set of marks gave nothing")
	}
}

// The same hop twice gives the same outcomes to the same people; a long
// awake hop exposes someone.
func TestExposureDeterministic(t *testing.T) {
	playedJourneys(t)
	run := func() map[string][]string {
		c, wm := livesExpedition(t, 43)
		if err := wm.BeginJourney(c.StartID, campaign.ModeFTL); err != nil {
			t.Fatal(err)
		}
		runShip(c).Transit.Ticks *= 6 // a long hop, its moments rescheduled
		runShip(c).Transit.Events = nil
		scheduleExposure(runShip(c).Transit)
		for wm.AnyInTransit() && runShip(c).Transit.Done < runShip(c).Transit.Ticks-1 {
			wm.stepTransit(soleShip(wm))
		}
		got := map[string][]string{}
		for _, e := range soleShip(wm).people() {
			l := components.LifeOf(e)
			var s []string
			for _, m := range l.Moods {
				if m.ID == lives.MoodFTLShaken {
					s = append(s, m.ID)
				}
			}
			for _, tr := range l.Traits {
				if tt := lives.Get().Trait(tr); tt != nil && tt.Group == lives.GroupMarked {
					s = append(s, tr)
				}
			}
			got[colonistName(e)] = s
		}
		return got
	}
	a, b := run(), run()
	if !reflect.DeepEqual(a, b) {
		t.Errorf("one hop, two outcomes:\n%v\n%v", a, b)
	}
	hit := 0
	for _, s := range a {
		hit += len(s)
	}
	if hit == 0 {
		t.Error("a long awake hop exposed nobody")
	}
}
