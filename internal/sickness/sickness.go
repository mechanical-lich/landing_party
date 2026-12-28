// Package sickness is what a person can be sick with (wounds_sickness_plan.md,
// stage 3, pieces 2 to 5; docs/developer/wounds.md, "Sickness"): its data
// (data/sickness.json) and the rules that need no world: how a sickness
// starts, climbs, eases, is treated and slows. Severities are the wounds'. The
// person's turn, their bed and the Medic's work are in workerai.
package sickness

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/mlge/ecs"
)

// Path is the data file (tests point it at the repository's copy).
var Path = "data/sickness.json"

// What gives a kind (Kind.From).
const (
	FromRadiation = "radiation"
	FromInfection = "infection"
	FromAir       = "air"  // a sick world's air, or a burst (catching.go)
	FromFood      = "food" // a raw meal (catching.go)
)

// Ways of treating (rows of the data's treatments): a Medic without medicine,
// and with it.
const (
	TreatPlain    = "plain"
	TreatMedicine = "medicine"
)

// Severity is how a severity of any sickness acts, mildest first in the data.
type Severity struct {
	ID     string  `json:"id"`
	Work   float64 `json:"work"`
	Mood   int     `json:"mood"`
	Rate   float64 `json:"rate"`
	Bed    bool    `json:"bed,omitempty"`
	NoRest bool    `json:"no_rest,omitempty"`
	Down   bool    `json:"down,omitempty"`
	Damage int     `json:"damage,omitempty"`
	Clear  float64 `json:"clear,omitempty"`
}

// Kind is a sickness.
type Kind struct {
	ID    string             `json:"id"`
	Name  string             `json:"name"`
	From  string             `json:"from"`
	Days  float64            `json:"days,omitempty"`
	Climb map[string]float64 `json:"climb,omitempty"`
	Line  string             `json:"line,omitempty"`
	// Shows is the days from catching it until it shows; Once, that nobody
	// has it twice; Passes, that it passes to people nearby.
	Shows  float64 `json:"shows,omitempty"`
	Once   bool    `json:"once,omitempty"`
	Passes bool    `json:"passes,omitempty"`
	// Tires is how much faster work tires them (0: no faster).
	Tires float64 `json:"tires,omitempty"`
	// Mark is the lasting mark a case that turned serious and was never
	// treated leaves when it is over, by MarkChance.
	Mark       string  `json:"mark,omitempty"`
	MarkChance float64 `json:"mark_chance,omitempty"`
	// Hungers is how much faster they get hungry (0: no faster).
	Hungers float64 `json:"hungers,omitempty"`
	// MedicineFrom is the mildest severity medicine is used on, "" for any.
	MedicineFrom string `json:"medicine_from,omitempty"`
}

// ByWound reports a kind that runs by an infected wound and not by itself.
func (k *Kind) ByWound() bool { return k.From == FromInfection }

// Treatment is what a way of treating does.
type Treatment struct {
	Words  string  `json:"words"`
	Rate   float64 `json:"rate"`
	Harm   float64 `json:"harm"`
	Damage int     `json:"damage"`
}

// Data is data/sickness.json.
type Data struct {
	Bodies     []string             `json:"bodies"`
	Severities []Severity           `json:"severities"`
	Kinds      []Kind               `json:"kinds"`
	Treatments map[string]Treatment `json:"treatments"`
	// Medicine is the item a treatment with medicine uses, MedicineCarry how
	// many a Medic takes from the stores at once.
	Medicine      string  `json:"medicine"`
	MedicineCarry int     `json:"medicine_carry"`
	BedRate       float64 `json:"bed_rate"`
	CrossingTurns int     `json:"crossing_turns"`
	// Sick worlds (catching.go): Worlds by map type, Stories by the event a
	// site's history ends in; AirChance a day on one's ground; Near passing
	// it on; Bursts by the blueprint whose hit gives one.
	Worlds    map[string]Source `json:"worlds"`
	Stories   map[string]string `json:"stories"`
	AirChance float64           `json:"air_chance"`
	Near      Near              `json:"near"`
	Bursts    map[string]Source `json:"bursts"`
	// Raw is what a meal of a raw food may give, by its blueprint.
	Raw map[string]Source `json:"raw"`
	// Underfed is long hunger (underfed.go).
	Underfed Underfed `json:"underfed"`
}

var (
	once sync.Once
	mu   sync.Mutex
	data *Data
)

// Get returns the data, loading Path once. A missing or bad file leaves an
// empty set: nobody falls sick.
func Get() *Data {
	once.Do(func() {
		d, err := Load(Path)
		if err != nil {
			log.Printf("sickness: %v", err)
			d = &Data{}
		}
		mu.Lock()
		data = d
		mu.Unlock()
	})
	mu.Lock()
	defer mu.Unlock()
	return data
}

// Set replaces the data (tests); it returns a func restoring the old.
func Set(d *Data) (restore func()) {
	Get()
	swap := func(to *Data) *Data {
		mu.Lock()
		defer mu.Unlock()
		old := data
		data = to
		return old
	}
	old := swap(d)
	return func() { swap(old) }
}

// Load reads and checks a sickness file.
func Load(path string) (*Data, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d Data
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := d.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &d, nil
}

// Check validates the data.
func (d *Data) Check() error {
	chance := func(p float64) bool { return p >= 0 && p <= 1 }
	if len(d.Severities) != 3 {
		return fmt.Errorf("want three severities (minor, serious, grave), have %d", len(d.Severities))
	}
	for _, s := range d.Severities {
		if s.ID == "" || s.Work <= 0 || s.Work > 1 || s.Rate < 0 || s.Damage < 0 || !chance(s.Clear) || s.Rate == 0 && s.Clear == 0 {
			return fmt.Errorf("severity %q: needs an id, work in (0,1], rate and damage >= 0, clear in [0,1], and a rate or a clear above 0", s.ID)
		}
	}
	for _, k := range d.Kinds {
		switch {
		case k.ID == "" || k.Name == "":
			return fmt.Errorf("a kind needs an id and a name")
		case k.From != FromRadiation && k.From != FromInfection && k.From != FromAir && k.From != FromFood:
			return fmt.Errorf("kind %s: unknown from %q", k.ID, k.From)
		case !k.ByWound() && k.Days <= 0:
			return fmt.Errorf("kind %s: days must be above 0", k.ID)
		case k.MedicineFrom != "" && d.rank(k.MedicineFrom) < 0:
			return fmt.Errorf("kind %s: medicine_from must name a severity", k.ID)
		case k.Shows < 0 || k.Tires < 0 || k.Hungers < 0 || !chance(k.MarkChance):
			return fmt.Errorf("kind %s: shows, tires and hungers must be >= 0, mark_chance in [0,1]", k.ID)
		}
		for sev, p := range k.Climb {
			if _, r := d.Severity(sev); r < 0 || !chance(p) {
				return fmt.Errorf("kind %s: climb.%s must name a severity and be in [0,1]", k.ID, sev)
			}
		}
	}
	for _, how := range []string{TreatPlain, TreatMedicine} {
		if t, ok := d.Treatments[how]; !ok {
			return fmt.Errorf("treatments needs %s", how)
		} else if t.Rate <= 0 {
			return fmt.Errorf("treatments.%s: rate must be above 0", how)
		}
	}
	if d.Medicine == "" || d.MedicineCarry <= 0 {
		return fmt.Errorf("medicine and medicine_carry are needed")
	}
	if d.BedRate <= 0 || d.CrossingTurns <= 0 {
		return fmt.Errorf("bed_rate and crossing_turns must be above 0")
	}
	if err := d.Underfed.check(); err != nil {
		return err
	}
	return d.checkCatching()
}

// Severity returns the severity id's data and its rank (0 mildest), or nil
// and -1.
func (d *Data) Severity(id string) (*Severity, int) {
	for i := range d.Severities {
		if d.Severities[i].ID == id {
			return &d.Severities[i], i
		}
	}
	return nil, -1
}

func (d *Data) rank(id string) int {
	_, r := d.Severity(id)
	return r
}

// Kind returns the kind id's data, or nil.
func (d *Data) Kind(id string) *Kind {
	for i := range d.Kinds {
		if d.Kinds[i].ID == id {
			return &d.Kinds[i]
		}
	}
	return nil
}

// KindFrom is the kind a cause gives, or nil.
func (d *Data) KindFrom(from string) *Kind {
	for i := range d.Kinds {
		if d.Kinds[i].From == from {
			return &d.Kinds[i]
		}
	}
	return nil
}

// Catches reports whether e can fall sick: a body of the data's with a life,
// or one the player holds prisoner. Rival camps' and an observer run's people
// have neither.
func Catches(e *ecs.Entity) bool {
	return e != nil && slices.Contains(Get().Bodies, e.Blueprint) &&
		(components.LifeOf(e) != nil || components.PrisonerOf(e) != nil)
}

// Of returns e's Sickness component, made if it has none.
func Of(e *ecs.Entity) *components.SicknessComponent {
	sc := components.SicknessOf(e)
	if sc == nil {
		sc = &components.SicknessComponent{}
		e.AddComponent(sc)
	}
	return sc
}

// Give makes sc sick with kind at severity: a new sickness, or, when they
// have that kind already, the one they have, as bad as the worse of the two
// and its healing begun again. It returns the one held and whether anything
// is worse than it was.
func Give(sc *components.SicknessComponent, kind, severity, cause string, day int) (s components.Sick, worse bool) {
	d := Get()
	for i := range sc.List {
		c := &sc.List[i]
		if c.Kind != kind {
			continue
		}
		c.Heal = 0
		_, had := d.Severity(c.Severity)
		if _, now := d.Severity(severity); now > had {
			c.Severity, c.Worsened, worse = severity, true, true
		}
		settle(sc)
		return *c, worse
	}
	s = components.Sick{Kind: kind, Severity: severity, Cause: cause, Day: day}
	sc.List = append(sc.List, s)
	settle(sc)
	return s, true
}

// settle recomputes Down from the sicknesses held.
func settle(sc *components.SicknessComponent) {
	sc.Down = false
	for _, c := range sc.List {
		if s, _ := Get().Severity(c.Severity); s != nil && s.Down {
			sc.Down = true
		}
	}
}

// Worst is the severity of sc's worst sickness, nil with none.
func Worst(sc *components.SicknessComponent) *Severity {
	if sc == nil {
		return nil
	}
	var worst *Severity
	best := -1
	for _, c := range sc.List {
		if s, r := Get().Severity(c.Severity); r > best {
			worst, best = s, r
		}
	}
	return worst
}

// WorkMult is a sick person's work speed, by the worst they have; 1 with none.
func WorkMult(sc *components.SicknessComponent) float64 {
	if s := Worst(sc); s != nil {
		return s.Work
	}
	return 1
}

// MoodValue is the sick mood's value, by the worst they have; 0 with none.
func MoodValue(sc *components.SicknessComponent) int {
	if s := Worst(sc); s != nil {
		return s.Mood
	}
	return 0
}

// WantsBed reports a sickness bad enough to keep to bed with.
func WantsBed(sc *components.SicknessComponent) bool {
	s := Worst(sc)
	return s != nil && s.Bed
}

// NoRest reports a sickness that keeps sleep from giving back health.
func NoRest(sc *components.SicknessComponent) bool {
	s := Worst(sc)
	return s != nil && s.NoRest
}

// HasByWound reports a sickness that runs by an infected wound.
func HasByWound(sc *components.SicknessComponent) bool {
	if sc != nil {
		for _, c := range sc.List {
			if k := Get().Kind(c.Kind); k != nil && k.ByWound() {
				return true
			}
		}
	}
	return false
}

// wantsCare reports whether c wants treating today. One that runs by a wound is
// treated through the wound.
func wantsCare(c *components.Sick) bool {
	k := Get().Kind(c.Kind)
	return k != nil && !k.ByWound() && !c.Treated()
}

// takesMedicine reports whether a treatment of c uses medicine when there is
// any: every sickness, at any severity, but a kind that goes without until it
// is bad enough (Gut rot).
func takesMedicine(c *components.Sick) bool {
	d := Get()
	if !wantsCare(c) {
		return false
	}
	from := d.Kind(c.Kind).MedicineFrom
	return from == "" || d.rank(c.Severity) >= d.rank(from)
}

// Untreated reports a sickness that wants treating today.
func Untreated(sc *components.SicknessComponent) bool { return anyOf(sc, wantsCare) }

// NeedsMedicine reports a sickness not treated today that a treatment would
// use medicine on.
func NeedsMedicine(sc *components.SicknessComponent) bool { return anyOf(sc, takesMedicine) }

func anyOf(sc *components.SicknessComponent, is func(*components.Sick) bool) bool {
	if sc == nil {
		return false
	}
	for i := range sc.List {
		if is(&sc.List[i]) {
			return true
		}
	}
	return false
}

// Treat treats every sickness not treated today, for a day: with a medicine
// each while take gives one (nil: there is none), else without.
func Treat(sc *components.SicknessComponent, take func() bool) {
	if sc == nil {
		return
	}
	for i := range sc.List {
		c := &sc.List[i]
		if !wantsCare(c) {
			continue
		}
		how := TreatPlain
		if take != nil && takesMedicine(c) && take() {
			how = TreatMedicine
		}
		c.TreatedUntil, c.Treatment, c.Cared = c.Age+wounds.Get().TurnsPerDay, how, true
	}
}

// StepOpts is what a person's turn knows of their circumstances.
type StepOpts struct {
	// InBed: resting in a bed.
	InBed bool
	// Turn multiplies the chance of getting worse (hungry, tired, old:
	// wounds.TurnMult). 0 counts as 1.
	Turn float64
	// Roll draws in [0, 1) for c's day; what tells the draws of one day apart.
	Roll func(c components.Sick, what string) float64
	// Wounds is what they are wounded with (a kind that runs by a wound).
	Wounds *components.WoundsComponent
}

// StepResult is what changed in a turn: a sickness that eased, got worse or
// is over, and the health the day took, Killer the sickness that took it.
type StepResult struct {
	Eased, Worsened, Over []components.Sick
	// Marks is the sicknesses that left their kind's lasting mark.
	Marks  []components.Sick
	Damage int
	Killer *components.Sick
}

// Changed reports whether anything in r is worth telling.
func (r *StepResult) Changed() bool {
	return len(r.Eased)+len(r.Worsened)+len(r.Over) > 0 || r.Damage > 0
}

// Step is one of the person's turns: each sickness ages and heals; healed for
// its kind's days it eases a step (from minor, it is over). At each day's turn
// a grave one untreated breaks or takes health, treated takes what the
// treatment leaves; and any may climb a step.
func Step(sc *components.SicknessComponent, o StepOpts) StepResult {
	var res StepResult
	if sc == nil || len(sc.List) == 0 {
		return res
	}
	d := Get()
	day := wounds.Get().TurnsPerDay
	turn := o.Turn
	if turn <= 0 {
		turn = 1
	}
	kept := sc.List[:0]
	over := func(c components.Sick) {
		res.Over = append(res.Over, c)
		if !slices.Contains(sc.Had, c.Kind) {
			sc.Had = append(sc.Had, c.Kind)
		}
	}
	for _, c := range sc.List {
		k := d.Kind(c.Kind)
		s, rank := d.Severity(c.Severity)
		if k == nil || s == nil || day <= 0 {
			continue // no longer in the data
		}
		// This turn's care is what held as it began, as a wound's.
		how, treated := d.Treatments[c.Treatment]
		treated = treated && c.Treated()
		c.Age++
		c.Bad = c.Bad || rank > 0
		if k.ByWound() {
			w := worstInfected(o.Wounds)
			if w < 0 {
				over(c)
				continue
			}
			if at := max(w, 1); at != rank {
				c.Severity = d.Severities[at].ID
			}
			kept = append(kept, c)
			continue
		}
		roll := func(p float64, what string) bool { return p > 0 && o.Roll != nil && o.Roll(c, what) < p }
		rate := s.Rate
		if treated {
			rate = how.Rate
		}
		if o.InBed {
			rate *= d.BedRate
		}
		c.Heal += rate / float64(day)
		daysTurn := c.Age%day == 0
		eased := c.Heal+1e-9 >= k.Days
		if !eased && daysTurn && !treated && roll(s.Clear, "clear") {
			eased = true // it broke
		}
		switch {
		case eased && rank == 0:
			if k.Mark != "" && c.Bad && !c.Cared && roll(k.MarkChance, "mark") {
				res.Marks = append(res.Marks, c)
			}
			over(c)
			continue
		case eased:
			c.Severity, c.Heal, c.Worsened = d.Severities[rank-1].ID, 0, false
			res.Eased = append(res.Eased, c)
		case daysTurn:
			hurt, climb := s.Damage, k.Climb[s.ID]*turn
			if treated {
				hurt, climb = min(hurt, how.Damage), climb*how.Harm
			}
			if hurt > 0 {
				res.Damage += hurt
				by := c
				res.Killer = &by
			}
			if rank+1 < len(d.Severities) && roll(climb, "climb") {
				c.Severity, c.Heal, c.Worsened = d.Severities[rank+1].ID, 0, true
				res.Worsened = append(res.Worsened, c)
			}
		}
		if !c.Treated() {
			c.Treatment = ""
		}
		kept = append(kept, c)
	}
	sc.List = kept
	settle(sc)
	return res
}

// worstInfected is the severity rank of wc's worst infected wound, -1 for none.
func worstInfected(wc *components.WoundsComponent) int {
	worst := -1
	if wc == nil {
		return worst
	}
	for _, w := range wc.List {
		if _, r := wounds.Get().Severity(w.Severity); w.Infected && r > worst {
			worst = r
		}
	}
	return worst
}

// Name is the kind's name as shown.
func Name(kind string) string {
	if k := Get().Kind(kind); k != nil {
		return k.Name
	}
	return kind
}

// Line is a sickness as the person's page shows it: "Radiation sickness,
// serious: radiated ground, star date 12, untreated". One that runs by a wound
// is treated as its wounds are. DRAFT.
func Line(c components.Sick, wc *components.WoundsComponent) string {
	var b strings.Builder
	b.WriteString(Name(c.Kind) + ", " + wounds.SeverityName(c.Severity))
	if c.Worsened {
		b.WriteString(" (worse)")
	}
	b.WriteString(":")
	if c.Cause != "" {
		b.WriteString(" " + c.Cause + ",")
	}
	if c.Day > 0 {
		b.WriteString(fmt.Sprintf(" star date %d,", c.Day))
	}
	return b.String() + " " + care(c, wc)
}

// care is how c is treated today, in words. DRAFT.
func care(c components.Sick, wc *components.WoundsComponent) string {
	if k := Get().Kind(c.Kind); k != nil && k.ByWound() && wc != nil {
		for i := range wc.List {
			if wc.List[i].Infected && !wc.List[i].Treated() {
				return "untreated"
			}
		}
		return "treated through the wound"
	}
	if t, ok := Get().Treatments[c.Treatment]; ok && c.Treated() {
		return t.Words
	}
	return "untreated"
}

// Lines is every sickness's Line, worst first; nil with none.
func Lines(sc *components.SicknessComponent, wc *components.WoundsComponent) []string {
	if sc == nil {
		return nil
	}
	var out []string
	for r := len(Get().Severities) - 1; r >= 0; r-- {
		for _, c := range sc.List {
			if _, rank := Get().Severity(c.Severity); rank == r {
				out = append(out, Line(c, wc))
			}
		}
	}
	return out
}

// HadNames is the sicknesses they have got over, by name.
func HadNames(sc *components.SicknessComponent) []string {
	if sc == nil {
		return nil
	}
	var out []string
	for _, k := range sc.Had {
		out = append(out, Name(k))
	}
	return out
}
