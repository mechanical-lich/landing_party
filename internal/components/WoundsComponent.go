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
	// CarriedAt is the level tick a carrier last held them (live only).
	CarriedAt uint64 `json:"-"`
	// NoCarryUntil is the level tick a failed carry leaves them be until
	// (live only).
	NoCarryUntil uint64 `json:"-"`
}

func (w *WoundsComponent) GetType() ecs.ComponentType { return Wounds }

// WoundsOf returns e's Wounds component, or nil.
func WoundsOf(e *ecs.Entity) *WoundsComponent {
	if e == nil || !e.HasComponent(Wounds) {
		return nil
	}
	return e.GetComponent(Wounds).(*WoundsComponent)
}
