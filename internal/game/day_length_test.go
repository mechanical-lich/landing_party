package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/clock"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/mlge/ecs"
)

// The day length plan (docs/brainstorm/day_length_plan.md), stages 1 and 2.

// One constant: a star-date day and a person's day are 18,000 ticks, an
// hour of it 750, and a wound's day is the same day in a body's turns (a
// person acts every 10 ticks).
func TestDayLengthIsOneConstant(t *testing.T) {
	if clock.TicksPerDay != 18000 || history.TicksPerDay != clock.TicksPerDay || lives.TicksPerDay != clock.TicksPerDay {
		t.Fatalf("days: clock %d, history %d, lives %d; want 18000 each", clock.TicksPerDay, history.TicksPerDay, lives.TicksPerDay)
	}
	h := lives.Get().Day.StartHour
	if got := lives.TickOfHour(h+1) - lives.TickOfHour(h); got != clock.TicksPerHour || clock.TicksPerHour != 750 {
		t.Errorf("an hour is %d ticks, want 750", got)
	}
	if got := wounds.Get().TurnsPerDay * 10; got != lives.TicksPerDay {
		t.Errorf("a wound's day is %d ticks of turns, want the day's %d", got, lives.TicksPerDay)
	}
}

// crewTurns is each awake crew member's turns so far (TickLife counts one
// a turn).
func crewTurns(wm *WorldManager) map[string]int {
	out := map[string]int{}
	for _, e := range soleShip(wm).colonists() {
		out[colonistName(e)] = e.GetComponent(components.Worker).(*components.WorkerComponent).LifeTurns
	}
	return out
}

// At speed 1 a day is 18,000 frames; at speed N the clock runs N ticks a
// frame, so a day is 18,000/N frames, and each person gets the same turns
// in the day either way: speed is the clock, not people acting more often.
func TestSpeedRunsTheClock(t *testing.T) {
	_, wm := livesExpedition(t, 41)
	ship := soleShip(wm).ms // the level on screen: adrift, the player is aboard
	c := wm.Campaign
	day := func(speed int) (frames int, turns map[string]int) {
		wm.speed = speed
		c.StarTick = 0
		d0, t0 := c.StarDate, crewTurns(wm)
		for c.StarDate == d0 {
			if ran := ship.stepFrame(); ran != max(speed, 1) {
				t.Fatalf("speed %d ran %d ticks a frame", speed, ran)
			}
			frames++
		}
		if c.StarTick != 0 || c.StarDate != d0+1 {
			t.Fatalf("speed %d: day %d tick %d after a day from %d", speed, c.StarDate, c.StarTick, d0)
		}
		turns = map[string]int{}
		for n, v := range crewTurns(wm) {
			turns[n] = v - t0[n]
		}
		return frames, turns
	}
	f1, slow := day(1)
	if f1 != 18000 {
		t.Errorf("a day at speed 1 took %d frames, want 18000", f1)
	}
	f12, fast := day(speedKeyFactor(4))
	if f12 != 18000/12 {
		t.Errorf("a day at speed 12 took %d frames, want 1500", f12)
	}
	if ship.initiativeSystem.Speed != 1 {
		t.Errorf("initiative speed %d: people act more often per tick", ship.initiativeSystem.Speed)
	}
	for n, a := range slow {
		b := fast[n]
		if a < 1700 || b < 1700 || a-b > a/50 || b-a > a/50 {
			t.Errorf("%s: %d turns in a day at speed 1, %d at speed 12 (about 1800 each)", n, a, b)
		}
	}
	// The keys: 1 to 4 are 1, 2, 4 and 12 times; nothing else is a speed.
	for k, want := range map[int]int{1: 1, 2: 2, 3: 4, 4: 12, 0: 0, 5: 0} {
		if got := speedKeyFactor(k); got != want {
			t.Errorf("key %d: x%d, want x%d", k, got, want)
		}
	}
	if speedText(1) != "" || speedText(12) != "SPEED x12" {
		t.Errorf("speed marker %q at 1, %q at 12", speedText(1), speedText(12))
	}
}

// A person's day at the fastest speed, two days aboard: everyone rests in
// each of their sleeping hours and never outside them (no naps on top of the
// night's sleep), even after a shift's worth of tiredness (12 hours of
// continuous work at a point every 7 turns, systems.dayTireTurns, set as their free
// time begins); the night clears it, and they are up and working when the
// next shift begins.
func TestPersonWorksTheShiftAndSleepsOnce(t *testing.T) {
	_, wm := livesExpedition(t, 42)
	ship := soleShip(wm).ms
	wm.speed = speedKeyFactor(4)
	setHour(wm, 9)
	type day struct {
		phase   lives.Phase
		resting bool
		tired   bool // given the shift's tiredness this free time
		nights  int  // sleeping hours with a rest begun in them
		rested  bool // a rest begun in these sleeping hours
	}
	seen := map[*ecs.Entity]*day{}
	shiftTired := 12 * clock.TicksPerHour / 10 / 7 // 12 hours of turns, a point every dayTireTurns (7)
	for f := 0; f < 2*lives.TicksPerDay/wm.speed; f++ {
		ship.stepFrame()
		for _, e := range soleShip(wm).colonists() {
			d := seen[e]
			if d == nil {
				d = &day{phase: workerai.PhaseOf(e)}
				seen[e] = d
			}
			wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
			nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
			t0 := wc.CurrentTask
			resting := t0 != nil && !t0.Completed && (t0.Action == task_requests.SleepAction || t0.Action == task_requests.PassoutAction)
			p := workerai.PhaseOf(e)
			name := colonistName(e)
			if p != d.phase {
				switch p {
				case lives.PhaseFree:
					if !d.tired {
						nc.Exhaustion = max(nc.Exhaustion, shiftTired)
						d.tired = true
					}
				case lives.PhaseSleep:
					d.rested = false
				case lives.PhaseWork:
					if d.phase == lives.PhaseSleep {
						if d.rested {
							d.nights++
						}
						d.tired = false
						if nc.Exhaustion > 0 {
							t.Errorf("%s starts the shift with exhaustion %d after a night", name, nc.Exhaustion)
						}
					}
				}
				d.phase = p
			}
			if resting && !d.resting {
				if p != lives.PhaseSleep && !nc.IsHungry() {
					t.Errorf("%s lay down in their %s (exhaustion %d of %d)", name, p, nc.Exhaustion, nc.MaxExhaustion)
				}
				if p == lives.PhaseSleep {
					d.rested = true
				}
			}
			if p == lives.PhaseWork && resting && wc.CurrentTask.Action == task_requests.PassoutAction && nc.Exhaustion >= nc.MaxExhaustion {
				t.Errorf("%s passed out on shift", name)
			}
			d.resting = resting
		}
	}
	if len(seen) == 0 {
		t.Fatal("nobody aboard")
	}
	for e, d := range seen {
		if d.nights < 1 {
			t.Errorf("%s slept no night in two days", colonistName(e))
		}
	}
}

// Hunger stays in ticks (day_length_plan.md, decision 4): over a real day a
// person grows about 90 to 120 points hungrier (a point every 20 turns,
// faster for the quick), two to three meals of 40 a day, where the 750-tick
// day held under a tenth of one. Logged for stage 4 (food), which owns the
// balance; the band only catches a change of rate.
func TestHungerOverARealDay(t *testing.T) {
	_, wm := livesExpedition(t, 43)
	ship := soleShip(wm).ms
	wm.speed = speedKeyFactor(4)
	last := map[*ecs.Entity]int{}
	gained := map[*ecs.Entity]int{}
	for f := 0; f < lives.TicksPerDay/wm.speed; f++ {
		ship.stepFrame()
		for _, e := range soleShip(wm).colonists() {
			h := e.GetComponent(components.Needs).(*components.NeedsComponent).Hunger
			if p, ok := last[e]; ok && h > p {
				gained[e] += h - p
			}
			last[e] = h
		}
	}
	total := 0
	for e, g := range gained {
		total += g
		t.Logf("%s: %d hunger in a day, %.1f meals", colonistName(e), g, float64(g)/40)
	}
	if len(gained) == 0 {
		t.Fatal("nobody aboard")
	}
	avg := float64(total) / float64(len(gained)) / 40
	t.Logf("%.2f meals a person a day", avg)
	if avg < 1.5 || avg > 4 {
		t.Errorf("%.2f meals a person a day, want 1.5 to 4", avg)
	}
}
