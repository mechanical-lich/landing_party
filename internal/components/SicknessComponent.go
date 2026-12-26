package components

import "github.com/mechanical-lich/mlge/ecs"

// Sickness is the component type of what a person is sick with
// (docs/brainstorm/wounds_sickness_plan.md, stage 3; docs/developer/wounds.md,
// "Sickness"). A body with none has no such component, or an empty one.
const Sickness ecs.ComponentType = "Sickness"

// Sick is one sickness a person has: a kind of data/sickness.json and a
// severity (the wounds' words). Its clocks count the person's own turns, as a
// wound's do, so in a pod or on a frozen world it stands still.
type Sick struct {
	Kind     string `json:"kind"`
	Severity string `json:"severity"`
	// Cause is what gave it ("radiated ground", "an infected cut"); Day the
	// star date it began (0 with no campaign clock).
	Cause string `json:"cause,omitempty"`
	Day   int    `json:"day,omitempty"`
	// Age is the person's turns since it began; Heal the days of healing done
	// toward its next step down.
	Age  int     `json:"age"`
	Heal float64 `json:"heal,omitempty"`
	// TreatedUntil is the Age it counts as treated until (a day); Treatment
	// how (a row of the data's treatments: "medicine", or "plain" without).
	TreatedUntil int    `json:"treated_until,omitempty"`
	Treatment    string `json:"treatment,omitempty"`
	// Worsened: it has climbed a step since it began (shown on the person).
	Worsened bool `json:"worsened,omitempty"`
}

// Treated reports whether the sickness counts as treated now.
func (s *Sick) Treated() bool { return s.TreatedUntil > s.Age }

// SicknessComponent is the sicknesses a person has, one of each kind at most.
type SicknessComponent struct {
	List []Sick `json:"list,omitempty"`
	// Down: one of them is grave and has put them down, as a grave wound does.
	Down bool `json:"down,omitempty"`
	// Had is the kinds they have got over.
	Had []string `json:"had,omitempty"`

	// Dose is the health the radiated ground they are crossing has taken so
	// far, and Clear the turns since it last took any: enough of them and the
	// crossing is over, and the dose says how sick they are.
	Dose  int `json:"dose,omitempty"`
	Clear int `json:"clear,omitempty"`

	// BedFails counts the steps toward a treatment bed that failed, and
	// NoBedUntil is the level tick they look for another kind of bed until
	// after too many (both live only).
	BedFails   int    `json:"-"`
	NoBedUntil uint64 `json:"-"`
}

func (s *SicknessComponent) GetType() ecs.ComponentType { return Sickness }

// SicknessOf returns e's Sickness component, or nil.
func SicknessOf(e *ecs.Entity) *SicknessComponent {
	if e == nil || !e.HasComponent(Sickness) {
		return nil
	}
	return e.GetComponent(Sickness).(*SicknessComponent)
}
