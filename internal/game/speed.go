package game

import "fmt"

// The speed keys (day_length_plan.md, decision 2): at speed N the world runs
// N ticks a frame, the campaign clock, background worlds and journeys with
// it, so what people get done in a day is the same at every speed. Keys 1 to
// 4 pick a factor; a day (clock.TicksPerDay, 18,000 ticks) takes 5 minutes,
// 2.5 minutes, 75 seconds or 25 seconds.
var speedFactors = [...]int{1, 2, 4, 12}

// speedKeyFactor is the factor of speed key n (1 to 4), 0 for any other.
func speedKeyFactor(n int) int {
	if n < 1 || n > len(speedFactors) {
		return 0
	}
	return speedFactors[n-1]
}

// speedFactor is the world's ticks a frame now: the campaign's (one clock
// for the site, the Star Map and every world), else this level's own (the
// sandbox).
func (s *MainState) speedFactor() int {
	if s.wm != nil {
		return max(s.wm.speed, 1)
	}
	return max(s.speed, 1)
}

// setSpeed sets the world's ticks a frame (one of speedFactors).
func (s *MainState) setSpeed(f int) {
	if s.wm != nil {
		s.wm.speed = f
		return
	}
	s.speed = f
}

// speedText is the HUD marker for a running clock above speed 1 ("" at 1).
func speedText(f int) string {
	if f <= 1 {
		return ""
	}
	return fmt.Sprintf("SPEED x%d", f) // DRAFT
}

// stepDashboardFrame is a frame of the world with no level on screen (the
// Star Map): at speed N, N ticks of the background (speed.go), then a
// fast-forwarded journey's extra ticks. It returns the ticks of the speed it
// ran.
func (wm *WorldManager) stepDashboardFrame() int {
	ran := 0
	for n := max(wm.speed, 1); ran < n && !wm.ClockStopped() && !wm.endPending(); ran++ {
		wm.TickBackground(nil)
	}
	if ran > 0 {
		wm.fastForwardFrame(nil, ran)
		if !shiplessRun() {
			wm.checkRunOver() // as a level on screen asks (evaluateQuests)
		}
	}
	return ran
}

// endPending reports a run's end waiting for the screen to take it (the
// frame's remaining ticks stop). False with no campaign (nil).
func (wm *WorldManager) endPending() bool { return wm != nil && wm.end != nil }
