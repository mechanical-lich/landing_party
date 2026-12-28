package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/mlge/ecs"
)

// Underfed (wounds_sickness_plan.md, stage 3, piece 5; docs/developer/wounds.md,
// "Underfed"): what long hunger does to a person. sickness/underfed.go has its
// rules.

// MoodUnderfed is the underfed mood's reason id (data/lives.json).
const MoodUnderfed = "underfed"

// TickUnderfed is a turn of e's count of hungry turns: the player's people
// alone (someone with a life who can fall sick: not a baby or a child, a
// prisoner, a rival's or an observer run's).
func TickUnderfed(e *ecs.Entity, nc *components.NeedsComponent) {
	l := lifeOf(e)
	if l == nil || !sickness.Catches(e) {
		return
	}
	was := nc.Unfed
	sickness.CountUnfed(nc)
	if was == 0 && nc.Unfed == 0 {
		return
	}
	mood := 0
	if s := sickness.UnderfedStep(nc); s != nil {
		mood = s.Mood
	}
	holdMood(l, MoodUnderfed, mood)
}

// underfed is how underfed e is, nil for not.
func underfed(e *ecs.Entity) *sickness.UnderfedStage {
	nc, _ := e.GetComponent(components.Needs).(*components.NeedsComponent)
	return sickness.UnderfedStep(nc)
}

// underfedWorkMult is an underfed person's work speed, 1 for anyone else.
func underfedWorkMult(e *ecs.Entity) float64 {
	if s := underfed(e); s != nil {
		return s.Work
	}
	return 1
}

// underfedNoRest reports someone whose sleep gives back no health for it, and
// underfedWorsens one whose wounds and sicknesses worsen as if hungry.
func underfedNoRest(e *ecs.Entity) bool  { s := underfed(e); return s != nil && s.NoRest }
func underfedWorsens(e *ecs.Entity) bool { s := underfed(e); return s != nil && s.Worsens }

// UnderfedWorkMult, SleepHeals and TurnOdds are what being underfed and the
// rest come to, for the game's tests.
func UnderfedWorkMult(e *ecs.Entity) float64 { return underfedWorkMult(e) }
func SleepHeals(e *ecs.Entity) bool          { return sleepHeals(e) }
func TurnOdds(e *ecs.Entity) float64         { return turnMult(e, lifeOf(e)) }
