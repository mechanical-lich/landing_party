package components

import "github.com/mechanical-lich/mlge/ecs"

// Wounds is the component type of a body's named wounds
// (docs/brainstorm/wounds_sickness_plan.md, stage 1; docs/developer/wounds.md).
const Wounds ecs.ComponentType = "Wounds"

// Wound is one named wound: a kind ("cut", "break", "burn"), a severity
// ("minor", "serious", "grave"), what caused it and when. Its clocks count
// the wearer's own turns, so a body nobody steps (a sleeper in a pod, a
// frozen world) neither heals nor worsens.
type Wound struct {
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	// Cause is who or what made it ("a xeno", "Asha"); Day the star date
	// it was made (0 with no campaign clock).
	Cause string `json:"cause,omitempty"`
	Day   int    `json:"day,omitempty"`
	// Age is the wearer's turns since it was made (or last changed
	// severity); Heal the days of healing done toward its next step down.
	Age  int     `json:"age"`
	Heal float64 `json:"heal,omitempty"`
	// TreatedUntil is the Age it counts as treated until (a treatment lasts
	// a day); Treatment how ("medkit", "plain", "self", "camp").
	TreatedUntil int    `json:"treated_until,omitempty"`
	Treatment    string `json:"treatment,omitempty"`
	// Worsened: it was made worse by an untreated day (shown on the person).
	Worsened bool `json:"worsened,omitempty"`

	// Stage 2 (infection and marks). Infected: an untreated day turned it;
	// it does not heal while infected, takes health each untreated day, and
	// Cure is the days of curing done toward clearing it. WasInfected: it
	// was infected at some time. Peak is the worst severity it reached and
	// Care the best treatment it had ("" never treated), which weigh a
	// lasting mark when it heals.
	Infected    bool    `json:"infected,omitempty"`
	Cure        float64 `json:"cure,omitempty"`
	WasInfected bool    `json:"was_infected,omitempty"`
	Peak        string  `json:"peak,omitempty"`
	Care        string  `json:"care,omitempty"`
}

// Treated reports whether the wound counts as treated now.
func (w *Wound) Treated() bool { return w.TreatedUntil > w.Age }

// WoundsComponent is the wounds a body holds. Health stays the measure of
// how close to death it is; a wound is what slows it.
type WoundsComponent struct {
	List []Wound `json:"list,omitempty"`
	// WalkDebt banks a slowed walker's skipped steps (a break).
	WalkDebt float64 `json:"walk_debt,omitempty"`
	// Down: a grave wound has put them down (they cannot work or walk).
	Down bool `json:"down,omitempty"`
	// Worry is the worst it has been while they are hurt (stage 2: 1 down,
	// 2 infected, 0 neither), back to 0 once every wound has healed.
	// Worried is who has felt the worry, and at which step: a friend or kin
	// feels it once a step, when they share a level with them (at the time,
	// or when they meet again while a wound is still held).
	Worry   int         `json:"worry,omitempty"`
	Worried []WorryNote `json:"worried,omitempty"`
	// DiedOf names the wound that killed them ("an infected cut"), set as
	// an infection takes the last of their health (live only: the death is
	// recorded the same tick).
	DiedOf string `json:"-"`
	// CarriedAt is the level tick a carrier last held them (live only).
	CarriedAt uint64 `json:"-"`
	// NoCarryUntil is the level tick a failed carry leaves them be until
	// (live only).
	NoCarryUntil uint64 `json:"-"`
	// NoTreatUntil is the level tick the Medic leaves them be until, having no
	// way to them but over radiated ground (live only).
	NoTreatUntil uint64 `json:"-"`

	// Being fed while down (stage 3, piece 1; workerai/feed_downed.go), all
	// live only and worked out anew each turn they lie hungry. Food is where
	// their next meal stands (workerai.Food...), FoodBy who is bringing it,
	// or who last fed them. NoFoodUntil is the level tick a failed bringing
	// leaves them be until; FoodAlerted that the player was told this bout.
	Food        string `json:"-"`
	FoodBy      string `json:"-"`
	NoFoodUntil uint64 `json:"-"`
	FoodAlerted bool   `json:"-"`
}

// WorryNote is a friend's or kin's worry felt for a hurt person: their
// stable id and the step (Worry) they felt it at.
type WorryNote struct {
	ID   string `json:"id"`
	Step int    `json:"step"`
}

func (w *WoundsComponent) GetType() ecs.ComponentType { return Wounds }

// WoundsOf returns e's Wounds component, or nil.
func WoundsOf(e *ecs.Entity) *WoundsComponent {
	if e == nil || !e.HasComponent(Wounds) {
		return nil
	}
	return e.GetComponent(Wounds).(*WoundsComponent)
}
