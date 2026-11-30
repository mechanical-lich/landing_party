package lives

import "github.com/mechanical-lich/landing_party/internal/components"

// Slept moves a person's clocks on by ticks spent in stasis
// (ftl_travel_plan.md, stage 1: "a sleeper costs nothing"): their mood
// reasons keep the time they had left, a child does not grow, a couple's
// gap and a withdrawal wait, and a pair's days as close friends do not run.
// Nothing about them changes but the clocks; ties do not decay.
func Slept(l *components.LifeComponent, ticks int) {
	if l == nil || ticks <= 0 {
		return
	}
	for i := range l.Moods {
		if l.Moods[i].Until > 0 {
			l.Moods[i].Until += ticks
		}
	}
	if l.Born > 0 {
		l.Born += ticks
	}
	if l.LastChild > 0 {
		l.LastChild += ticks
	}
	if l.Withdrawn > 0 {
		l.Withdrawn += ticks
	}
	for i := range l.Ties {
		if l.Ties[i].LastTalk > 0 {
			l.Ties[i].LastTalk += ticks
		}
		if l.Ties[i].CloseSince > 0 {
			l.Ties[i].CloseSince += ticks
		}
	}
}
