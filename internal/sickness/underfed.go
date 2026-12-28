package sickness

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/wounds"
)

// Underfed (wounds_sickness_plan.md, stage 3, piece 5): long hunger, added up
// over many meals. A condition and not a sickness: food cures it, and the Medic
// has nothing for it. The count is NeedsComponent.Unfed.

// Underfed is the data's block: FedTurns turns fed take off what one hungry
// turn adds, Most the days' worth the count stops at, Steps mildest first.
type Underfed struct {
	FedTurns int             `json:"fed_turns"`
	Most     float64         `json:"most"`
	Steps    []UnderfedStage `json:"steps"`
}

// UnderfedStage is how bad it is from Days' worth of hungry turns on.
type UnderfedStage struct {
	Name    string  `json:"name"`
	Days    float64 `json:"days"`
	Work    float64 `json:"work"`
	Mood    int     `json:"mood"`
	NoRest  bool    `json:"no_rest,omitempty"`
	Worsens bool    `json:"worsens,omitempty"`
}

func (u *Underfed) check() error {
	if len(u.Steps) == 0 {
		return nil // nobody is ever underfed
	}
	if u.FedTurns <= 0 {
		return fmt.Errorf("underfed.fed_turns must be above 0")
	}
	last := 0.0
	for _, s := range u.Steps {
		if s.Name == "" || s.Days <= last || s.Work <= 0 || s.Work > 1 {
			return fmt.Errorf("underfed step %q: needs a name, days above the step before, work in (0,1]", s.Name)
		}
		last = s.Days
	}
	if u.Most < last {
		return fmt.Errorf("underfed.most must reach the last step")
	}
	return nil
}

// CountUnfed is a turn of nc's count: up one hungry, down one every FedTurns
// fed.
func CountUnfed(nc *components.NeedsComponent) {
	u := &Get().Underfed
	if len(u.Steps) == 0 {
		return
	}
	if nc.IsHungry() {
		if nc.Unfed < int(u.Most*float64(wounds.Get().TurnsPerDay)) {
			nc.Unfed++
		}
		return
	}
	if nc.Unfed > 0 && nc.TickFed(u.FedTurns) {
		nc.Unfed--
	}
}

// UnderfedStep is how underfed nc's count makes them, nil for not.
func UnderfedStep(nc *components.NeedsComponent) *UnderfedStage {
	if nc == nil || nc.Unfed <= 0 {
		return nil
	}
	steps, day := Get().Underfed.Steps, float64(wounds.Get().TurnsPerDay)
	for i := len(steps) - 1; i >= 0; i-- {
		if float64(nc.Unfed) >= steps[i].Days*day {
			return &steps[i]
		}
	}
	return nil
}

// UnderfedNote is what follows someone's hunger: ", underfed", "" for anyone
// else.
func UnderfedNote(nc *components.NeedsComponent) string {
	if s := UnderfedStep(nc); s != nil {
		return ", " + s.Name
	}
	return ""
}

// HungerWords is what follows someone's hunger where its state is told:
// " (hungry)", " (hungry), underfed", and ", underfed" alone when fed.
func HungerWords(nc *components.NeedsComponent, state string) string {
	note := UnderfedNote(nc)
	if note != "" && !nc.IsHungry() {
		return note
	}
	return " (" + state + ")" + note
}
