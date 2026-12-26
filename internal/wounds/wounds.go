// Package wounds is the named wounds of a body (wounds_sickness_plan.md,
// stages 1 and 2; docs/developer/wounds.md): their data (data/wounds.json)
// and the rules that need no world: what a hit leaves, how a wound slows,
// heals, worsens, turns infected and is treated, and the mark a bad one
// leaves. The walking, carrying and the Medic's work are in
// workerai.
package wounds

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcombat"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlentity"
	"github.com/mechanical-lich/mlge/ecs"
)

// Path is the data file (tests point it at the repository's copy).
var Path = "data/wounds.json"

// Kind is a wound kind: what it slows.
type Kind struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Work  bool   `json:"work,omitempty"`
	Walk  bool   `json:"walk,omitempty"`
	Carry bool   `json:"carry,omitempty"`
	Mood  int    `json:"mood,omitempty"`
}

// Severity is a wound severity, mildest first in the data.
type Severity struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Slow      float64 `json:"slow"`
	Days      float64 `json:"days"`
	Untreated float64 `json:"untreated"`
	Worsen    float64 `json:"worsen"`
	// Infect is the chance an untreated day turns it infected (stage 2).
	Infect float64 `json:"infect,omitempty"`
	Down   bool    `json:"down,omitempty"`
	Mood   int     `json:"mood,omitempty"`
}

// Treatment kinds (Wound.Treatment).
const (
	TreatMedkit = "medkit"
	TreatPlain  = "plain"
	TreatSelf   = "self"
	TreatCamp   = "camp"
	// TreatMedicine stands in for a medkit on the infected wound of someone
	// with Blood fever (stage 3, piece 3).
	TreatMedicine = "medicine"
)

// Turning is what moves the odds of an untreated day (stage 2): each of
// hungry, tired and old multiplies a wound's worsen and infect chances.
type Turning struct {
	Hungry  float64 `json:"hungry"`
	Tired   float64 `json:"tired"`
	TiredAt float64 `json:"tired_at"`
	Old     float64 `json:"old"`
	OldAge  int     `json:"old_age"`
}

// Infection is an infected wound's course (stage 2).
type Infection struct {
	// Damage is the health an untreated day takes.
	Damage int `json:"damage"`
	// ClearUntreated is the chance an untreated day clears it by itself.
	ClearUntreated float64 `json:"clear_untreated"`
	// CureDays is the days of curing (at the treatment's rate) that clear it.
	CureDays float64 `json:"cure_days"`
	// Mood is the hurt mood's extra value while infected.
	Mood int `json:"mood"`
}

// Marks is the lasting marks a bad case leaves when it heals (stage 2).
type Marks struct {
	// Chance by the worst severity reached ("serious", "grave"), plus
	// "infected" when it ever was.
	Chance map[string]float64 `json:"chance"`
	// Care multiplies the chance by the best treatment it had ("none").
	Care map[string]float64 `json:"care"`
	// ByKind is the marks (data/lives.json trait ids) a kind can leave,
	// with their weights.
	ByKind map[string]map[string]int `json:"by_kind"`
}

// Feeding is how someone who is down is fed by another (stage 3, piece 1).
type Feeding struct {
	// Hunger is the hunger past which a meal is brought (0: nobody brings
	// one). Urgent is the hunger at which someone asleep or at work is
	// fetched to do it and, with nobody or nothing to bring, the player told.
	Hunger int `json:"hunger"`
	Urgent int `json:"urgent"`
	// Turns is the work beside them.
	Turns int `json:"turns"`
}

// CareNone is the Marks.Care key of a wound never treated.
const CareNone = "none"

// Data is data/wounds.json.
type Data struct {
	Bodies      []string           `json:"bodies"`
	WoundAt     float64            `json:"wound_at"`
	SeriousAt   float64            `json:"serious_at"`
	GraveAt     float64            `json:"grave_at"`
	Kinds       []Kind             `json:"kinds"`
	DamageKinds map[string]string  `json:"damage_kinds"`
	UnarmedKind string             `json:"unarmed_kind"`
	BrawlKind   string             `json:"brawl_kind"`
	Severities  []Severity         `json:"severities"`
	Turning     Turning            `json:"turning"`
	Infection   Infection          `json:"infection"`
	Marks       Marks              `json:"marks"`
	MinMult     float64            `json:"min_mult"`
	MoodFloor   int                `json:"mood_floor"`
	Rates       map[string]float64 `json:"rates"`
	TurnsPerDay int                `json:"turns_per_day"`
	Medkit      string             `json:"medkit"`
	TreatTurns  int                `json:"treat_turns"`
	MedkitCarry int                `json:"medkit_carry"`
	Reach       int                `json:"reach"`
	Feeding     Feeding            `json:"feeding"`

	bodies map[string]bool
}

var (
	once sync.Once
	data *Data
	mu   sync.Mutex
)

// Get returns the data, loading Path once. A missing or bad file leaves an
// empty set: nothing takes wounds.
func Get() *Data {
	once.Do(func() {
		d, err := Load(Path)
		if err != nil {
			log.Printf("wounds: %v", err)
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
	mu.Lock()
	old := data
	if d != nil {
		d.index()
	}
	data = d
	mu.Unlock()
	return func() {
		mu.Lock()
		data = old
		mu.Unlock()
	}
}

// Load reads and checks a wounds file.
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
	d.index()
	return &d, nil
}

func (d *Data) index() {
	d.bodies = map[string]bool{}
	for _, b := range d.Bodies {
		d.bodies[b] = true
	}
}

// Check validates the data.
func (d *Data) Check() error {
	if d.WoundAt <= 0 || d.SeriousAt < d.WoundAt || d.GraveAt < d.SeriousAt {
		return fmt.Errorf("wound_at, serious_at, grave_at must rise from above 0")
	}
	if len(d.Severities) != 3 {
		return fmt.Errorf("want three severities (minor, serious, grave), have %d", len(d.Severities))
	}
	for _, s := range d.Severities {
		if s.ID == "" || s.Days <= 0 || s.Slow <= 0 || s.Slow > 1 || s.Untreated <= 0 || s.Worsen < 0 || s.Worsen > 1 ||
			s.Infect < 0 || s.Infect > 1 {
			return fmt.Errorf("severity %q: needs an id, days > 0, slow in (0,1], untreated > 0, worsen and infect in [0,1]", s.ID)
		}
	}
	if d.Infection.Damage < 0 || d.Infection.ClearUntreated < 0 || d.Infection.ClearUntreated > 1 ||
		d.Infection.CureDays <= 0 && d.Infecting() {
		return fmt.Errorf("infection: damage >= 0, clear_untreated in [0,1], cure_days > 0")
	}
	for _, m := range []float64{d.Turning.Hungry, d.Turning.Tired, d.Turning.Old} {
		if m < 0 {
			return fmt.Errorf("turning: multipliers must not be negative")
		}
	}
	kinds := map[string]bool{}
	for _, k := range d.Kinds {
		if k.ID == "" || k.Name == "" {
			return fmt.Errorf("a kind needs an id and a name")
		}
		kinds[k.ID] = true
	}
	for dt, k := range d.DamageKinds {
		if !kinds[k] {
			return fmt.Errorf("damage_kinds %s: unknown kind %q", dt, k)
		}
	}
	for _, k := range []string{d.UnarmedKind, d.BrawlKind} {
		if !kinds[k] {
			return fmt.Errorf("unknown kind %q", k)
		}
	}
	if _, ok := d.DamageKinds["bludgeoning"]; !ok {
		return fmt.Errorf("damage_kinds needs bludgeoning (the default damage type)")
	}
	for _, r := range []string{"bed", TreatMedkit, TreatPlain, TreatSelf, TreatCamp, TreatMedicine} {
		if d.Rates[r] <= 0 {
			return fmt.Errorf("rates.%s must be above 0", r)
		}
	}
	if d.TurnsPerDay <= 0 || d.TreatTurns <= 0 || d.MedkitCarry <= 0 || d.Reach <= 0 || d.Medkit == "" {
		return fmt.Errorf("turns_per_day, treat_turns, medkit_carry, reach and medkit are needed")
	}
	if f := d.Feeding; f.Hunger < 0 || f.Hunger > 0 && (f.Urgent < f.Hunger || f.Turns <= 0) {
		return fmt.Errorf("feeding: hunger >= 0, urgent no less than it, turns above 0")
	}
	if d.MinMult <= 0 || d.MinMult > 1 {
		return fmt.Errorf("min_mult must be in (0,1]")
	}
	for k, marks := range d.Marks.ByKind {
		if !kinds[k] {
			return fmt.Errorf("marks.by_kind: unknown kind %q", k)
		}
		for id, w := range marks {
			if id == "" || w < 0 {
				return fmt.Errorf("marks.by_kind.%s: bad mark %q weight %d", k, id, w)
			}
		}
	}
	for k, c := range d.Marks.Chance {
		if c < 0 || c > 1 {
			return fmt.Errorf("marks.chance.%s must be in [0,1]", k)
		}
	}
	return nil
}

// Infecting reports whether any severity can turn infected.
func (d *Data) Infecting() bool {
	for _, s := range d.Severities {
		if s.Infect > 0 {
			return true
		}
	}
	return false
}

// MarkIDs is every mark the data names (lives' traits of group wound).
func (d *Data) MarkIDs() []string {
	seen := map[string]bool{}
	var out []string
	for _, k := range d.Kinds {
		for id := range d.Marks.ByKind[k.ID] {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	sort.Strings(out)
	return out
}

// Takes reports whether a body of blueprint takes wounds.
func Takes(blueprint string) bool {
	d := Get()
	return d != nil && d.bodies[blueprint]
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

// Severity returns the severity id's data and its rank (0 mildest), or nil.
func (d *Data) Severity(id string) (*Severity, int) {
	for i := range d.Severities {
		if d.Severities[i].ID == id {
			return &d.Severities[i], i
		}
	}
	return nil, -1
}

// Minor, Serious and Grave are the severity ids by rank.
func Minor() string   { return Get().Severities[0].ID }
func Serious() string { return Get().Severities[1].ID }
func Grave() string   { return Get().Severities[2].ID }

// KindFor is the kind a hit of damageType leaves; unarmed is a person's bare
// hands (a blunt blow).
func KindFor(damageType string, unarmed bool) string {
	d := Get()
	if unarmed {
		return d.UnarmedKind
	}
	if k, ok := d.DamageKinds[damageType]; ok {
		return k
	}
	return d.DamageKinds["bludgeoning"]
}

// SeverityFor is the severity a hit taking damage of maxHealth leaves, ""
// for a graze.
func SeverityFor(damage, maxHealth int) string {
	d := Get()
	if maxHealth <= 0 || damage <= 0 || len(d.Severities) != 3 {
		return ""
	}
	share := float64(damage) / float64(maxHealth)
	switch {
	case share >= d.GraveAt:
		return d.Severities[2].ID
	case share >= d.SeriousAt:
		return d.Severities[1].ID
	case share >= d.WoundAt:
		return d.Severities[0].ID
	}
	return ""
}

// Add gives wc a new wound and returns it (a pointer into the list, valid
// until the list changes).
func Add(wc *components.WoundsComponent, kind, severity, cause string, day int) *components.Wound {
	wc.List = append(wc.List, components.Wound{Kind: kind, Severity: severity, Cause: cause, Day: day, Peak: severity})
	Settle(wc)
	return &wc.List[len(wc.List)-1]
}

// Settle recomputes Down from the wounds held.
func Settle(wc *components.WoundsComponent) {
	d := Get()
	wc.Down = false
	for _, w := range wc.List {
		if s, _ := d.Severity(w.Severity); s != nil && s.Down {
			wc.Down = true
		}
	}
	if len(wc.List) == 0 {
		wc.WalkDebt = 0
	}
}

// mult is the product of the wounds' slow on the kinds that slow by f,
// floored at MinMult.
func mult(wc *components.WoundsComponent, f func(*Kind) bool) float64 {
	if wc == nil || len(wc.List) == 0 {
		return 1
	}
	d := Get()
	m := 1.0
	for _, w := range wc.List {
		k := d.Kind(w.Kind)
		s, _ := d.Severity(w.Severity)
		if k == nil || s == nil || !f(k) {
			continue
		}
		m *= s.Slow
	}
	return max(m, d.MinMult)
}

// WorkMult is the wounds' work speed (cuts and burns), 1 with none.
func WorkMult(wc *components.WoundsComponent) float64 {
	return mult(wc, func(k *Kind) bool { return k.Work })
}

// WalkMult is the wounds' walking speed (breaks), 1 with none.
func WalkMult(wc *components.WoundsComponent) float64 {
	return mult(wc, func(k *Kind) bool { return k.Walk })
}

// CarryMult is the wounds' share of a gather trip's load (breaks).
func CarryMult(wc *components.WoundsComponent) float64 {
	return mult(wc, func(k *Kind) bool { return k.Carry })
}

// MoodValue is the hurt mood reason's value for the wounds held (0 none):
// each wound's severity and kind values, floored at MoodFloor.
func MoodValue(wc *components.WoundsComponent) int {
	if wc == nil {
		return 0
	}
	d := Get()
	v := 0
	for _, w := range wc.List {
		if s, _ := d.Severity(w.Severity); s != nil {
			v += s.Mood
		}
		if k := d.Kind(w.Kind); k != nil {
			v += k.Mood
		}
		if w.Infected {
			v += d.Infection.Mood
		}
	}
	if d.MoodFloor < 0 && v < d.MoodFloor {
		v = d.MoodFloor
	}
	return v
}

// NeedsMedkit reports whether a treatment of w uses a medkit (serious or
// grave).
func NeedsMedkit(w *components.Wound) bool {
	_, r := Get().Severity(w.Severity)
	return r >= 1
}

// Untreated reports whether wc holds a wound not treated today.
func Untreated(wc *components.WoundsComponent) bool {
	if wc == nil {
		return false
	}
	for i := range wc.List {
		if !wc.List[i].Treated() {
			return true
		}
	}
	return false
}

// UntreatedNeedingMedkit counts the wounds not treated today that a
// treatment would use a medkit on.
func UntreatedNeedingMedkit(wc *components.WoundsComponent) int {
	n := 0
	if wc == nil {
		return 0
	}
	for i := range wc.List {
		if !wc.List[i].Treated() && NeedsMedkit(&wc.List[i]) {
			n++
		}
	}
	return n
}

// Treat marks w treated for a day, how (TreatMedkit, ...).
func Treat(w *components.Wound, how string) {
	w.TreatedUntil = w.Age + Get().TurnsPerDay
	w.Treatment = how
	if careRank(how) > careRank(w.Care) {
		w.Care = how
	}
}

// careRank orders the treatments by how well they treat (a mark's odds):
// none, camp and plain, self, medkit and medicine.
func careRank(how string) int {
	switch how {
	case TreatMedkit, TreatMedicine:
		return 4
	case TreatSelf:
		return 3
	case TreatPlain, TreatCamp:
		return 2
	}
	return 0
}

// Infected reports whether wc holds an infected wound (stage 3 hangs a
// sickness on it).
func Infected(wc *components.WoundsComponent) bool {
	if wc == nil {
		return false
	}
	for i := range wc.List {
		if wc.List[i].Infected {
			return true
		}
	}
	return false
}

// StepOpts is what a body's turn knows of its circumstances.
type StepOpts struct {
	// InBed: resting in a bed.
	InBed bool
	// Roll draws in [0, 1) for a worsening roll.
	Roll func() float64
	// Turn multiplies an untreated day's worsen and infect chances (stage
	// 2: hungry, tired, old; TurnMult). 0 counts as 1.
	Turn float64
}

// StepResult is what changed in a turn.
type StepResult struct {
	// Healed: wounds gone; Eased: stepped down a severity; Worsened: stepped
	// up. Up: no longer down; WentDown: down now (a wound worsened to grave).
	Healed, Eased, Worsened []components.Wound
	Up, WentDown            bool
	// Stage 2. Infected: turned infected; Cleared: an infection cleared
	// (cured or by itself). Damage: the health the untreated infections
	// took this turn; Killer the infected wound that took it.
	Infected, Cleared []components.Wound
	Damage            int
	Killer            *components.Wound
	// Set by the body's turn (workerai): Marks the lasting marks healed
	// wounds left; Died: the infection took the last of their health.
	Marks []Marked
	Died  bool
}

// Marked is a lasting mark (a data/lives.json trait id) and the wound that
// left it.
type Marked struct {
	ID    string
	Wound components.Wound
}

// Changed reports whether anything in r is worth telling.
func (r *StepResult) Changed() bool {
	return len(r.Healed)+len(r.Eased)+len(r.Worsened)+len(r.Infected)+len(r.Cleared)+len(r.Marks) > 0 ||
		r.Up || r.WentDown || r.Died || r.Damage > 0
}

// Rate is a wound's healing rate this turn: untreated (by its severity) or
// its treatment's rate, times the bed's.
func Rate(w *components.Wound, inBed bool) float64 {
	d := Get()
	s, _ := d.Severity(w.Severity)
	if s == nil {
		return 0
	}
	r := s.Untreated
	if w.Treated() {
		if t := d.Rates[w.Treatment]; t > 0 {
			r = t
		}
	}
	if inBed {
		r *= d.Rates["bed"]
	}
	return r
}

// Step is one of the body's turns: every wound ages and heals; one that
// has healed its severity's days steps down (grave to serious to minor to
// gone); at each day's turn an untreated wound rolls to worsen.
func Step(wc *components.WoundsComponent, o StepOpts) StepResult {
	var res StepResult
	if wc == nil || len(wc.List) == 0 {
		return res
	}
	d := Get()
	wasDown := wc.Down
	kept := wc.List[:0]
	turn := o.Turn
	if turn <= 0 {
		turn = 1
	}
	roll := func(p float64) bool { return p > 0 && o.Roll != nil && o.Roll() < p }
	for _, w := range wc.List {
		// This turn's care is what held as it began: a treatment given at
		// age a covers the turns to a+TurnsPerDay, that day's roll among them.
		treated := w.Treated()
		s, rank := d.Severity(w.Severity)
		if s == nil {
			continue
		}
		if w.Peak == "" {
			w.Peak = w.Severity
		}
		if w.Infected {
			// Stage 2: an infection heals nothing; treatment cures it, and an
			// untreated day takes health or, by chance, clears it.
			if treated {
				w.Cure += Rate(&w, o.InBed) / float64(d.TurnsPerDay)
			}
			w.Age++
			switch {
			case w.Cure >= d.Infection.CureDays:
				w.Infected, w.Cure = false, 0
				res.Cleared = append(res.Cleared, w)
			case w.Age%d.TurnsPerDay == 0 && !treated:
				if roll(d.Infection.ClearUntreated) {
					w.Infected, w.Cure = false, 0
					res.Cleared = append(res.Cleared, w)
				} else if d.Infection.Damage > 0 {
					res.Damage += d.Infection.Damage
					k := w
					res.Killer = &k
				}
			}
			if w.Age%d.TurnsPerDay == 0 && !treated && w.Infected && s.Worsen > 0 && rank+1 < len(d.Severities) &&
				roll(s.Worsen*turn) {
				w = worsen(d, w, rank)
				res.Worsened = append(res.Worsened, w)
			}
			if !w.Treated() {
				w.Treatment = ""
			}
			kept = append(kept, w)
			continue
		}
		w.Heal += Rate(&w, o.InBed) / float64(d.TurnsPerDay)
		w.Age++
		if w.Heal >= s.Days {
			w.Heal = 0
			if rank == 0 {
				res.Healed = append(res.Healed, w)
				continue
			}
			w.Severity = d.Severities[rank-1].ID
			w.Worsened = false
			res.Eased = append(res.Eased, w)
		} else if w.Age%d.TurnsPerDay == 0 && !treated {
			if s.Worsen > 0 && rank+1 < len(d.Severities) && roll(s.Worsen*turn) {
				w = worsen(d, w, rank)
				res.Worsened = append(res.Worsened, w)
			}
			if s.Infect > 0 && roll(s.Infect*turn) {
				w.Infected, w.WasInfected, w.Cure = true, true, 0
				res.Infected = append(res.Infected, w)
			}
		}
		if !w.Treated() {
			w.Treatment = ""
		}
		kept = append(kept, w)
	}
	wc.List = kept
	Settle(wc)
	res.Up = wasDown && !wc.Down
	res.WentDown = !wasDown && wc.Down
	return res
}

// worsen steps w up from rank, keeping the worst severity it reached.
func worsen(d *Data, w components.Wound, rank int) components.Wound {
	w.Severity = d.Severities[rank+1].ID
	w.Heal = 0
	w.Worsened = true
	if _, peak := d.Severity(w.Peak); rank+1 > peak {
		w.Peak = w.Severity
	}
	return w
}

// TurnMult is an untreated day's odds multiplier for a body that is
// hungry, tired (exhaustion at the tired share of its most) and of age.
func TurnMult(hungry bool, exhaustion, maxExhaustion, age int) float64 {
	t := Get().Turning
	m := 1.0
	if hungry && t.Hungry > 0 {
		m *= t.Hungry
	}
	if maxExhaustion > 0 && t.TiredAt > 0 && float64(exhaustion) >= t.TiredAt*float64(maxExhaustion) && t.Tired > 0 {
		m *= t.Tired
	}
	if t.OldAge > 0 && age >= t.OldAge && t.Old > 0 {
		m *= t.Old
	}
	return m
}

// MarkChance is the chance a healed wound leaves a lasting mark: by the
// worst severity it reached and whether it was ever infected, times the
// care of its best treatment.
func MarkChance(w components.Wound) float64 {
	d := Get()
	peak := w.Peak
	if peak == "" {
		peak = w.Severity
	}
	p := d.Marks.Chance[peak]
	if w.WasInfected {
		p += d.Marks.Chance["infected"]
	}
	care := w.Care
	if care == "" {
		care = CareNone
	}
	if m, ok := d.Marks.Care[care]; ok {
		p *= m
	}
	return min(max(p, 0), 1)
}

// PickMark draws the mark a healed wound of kind leaves (by weight), passing
// over those has reports held; r draws in [0, 1). "" for none left.
func PickMark(kind string, has func(string) bool, r float64) string {
	marks := Get().Marks.ByKind[kind]
	ids := make([]string, 0, len(marks))
	total := 0
	for id, w := range marks {
		if w > 0 && !has(id) {
			ids = append(ids, id)
			total += w
		}
	}
	if total == 0 {
		return ""
	}
	sort.Strings(ids) // map order is random: draw in a fixed order
	n := int(r * float64(total))
	for _, id := range ids {
		if n -= marks[id]; n < 0 {
			return id
		}
	}
	return ids[len(ids)-1]
}

// Named is how a wound is named in a death or a story: "an infected cut".
// DRAFT.
func Named(w components.Wound) string {
	name := strings.ToLower(KindName(w.Kind))
	if w.Infected {
		name = "infected " + name
	}
	if strings.IndexAny(name[:1], "aeiou") == 0 {
		return "an " + name
	}
	return "a " + name
}

// KindName and SeverityName are the words shown.
func KindName(id string) string {
	if k := Get().Kind(id); k != nil {
		return k.Name
	}
	return id
}

func SeverityName(id string) string {
	if s, _ := Get().Severity(id); s != nil && s.Name != "" {
		return s.Name
	}
	return id
}

// treatmentWords is how a treatment reads on the person. DRAFT.
var treatmentWords = map[string]string{
	TreatMedkit:   "treated with a medkit",
	TreatPlain:    "treated, no medkit",
	TreatSelf:     "dressed with their own medkit",
	TreatCamp:     "tended",
	TreatMedicine: "treated with medicine",
}

// Line is a wound as the person's page shows it: "Cut, serious: a xeno,
// star date 3301, untreated". DRAFT.
func Line(w components.Wound) string {
	var b strings.Builder
	b.WriteString(KindName(w.Kind))
	b.WriteString(", ")
	b.WriteString(SeverityName(w.Severity))
	if w.Worsened {
		b.WriteString(" (worse)")
	}
	if w.Infected {
		b.WriteString(", infected")
	}
	b.WriteString(":")
	if w.Cause != "" {
		b.WriteString(" " + w.Cause + ",")
	}
	if w.Day > 0 {
		b.WriteString(fmt.Sprintf(" star date %d,", w.Day))
	}
	if w.Treated() {
		b.WriteString(" " + treatmentWords[w.Treatment])
	} else {
		b.WriteString(" untreated")
	}
	return b.String()
}

// Lines is every wound's Line, worst first, then "Down: ..." when down.
// nil with none.
func Lines(wc *components.WoundsComponent) []string {
	if wc == nil || len(wc.List) == 0 {
		return nil
	}
	d := Get()
	var out []string
	if wc.Down {
		out = append(out, "Down: cannot work or walk") // DRAFT
	}
	for r := len(d.Severities) - 1; r >= 0; r-- {
		for _, w := range wc.List {
			if _, rank := d.Severity(w.Severity); rank == r {
				out = append(out, Line(w))
			}
		}
	}
	return out
}

// Worst is the severity rank of wc's worst wound, -1 with none.
func Worst(wc *components.WoundsComponent) int {
	worst := -1
	if wc == nil {
		return worst
	}
	d := Get()
	for _, w := range wc.List {
		if _, r := d.Severity(w.Severity); r > worst {
			worst = r
		}
	}
	return worst
}

// OnWound, when set, hears every wound made on a body (the game's news and
// emote); OnChange every wound that worsened, eased or healed.
var OnWound func(e *ecs.Entity, w components.Wound)

// Inflict gives e a wound (its Wounds component made if it has none) and
// tells OnWound. Nothing for a body that takes no wounds.
func Inflict(e *ecs.Entity, kind, severity, cause string, day int) *components.Wound {
	if e == nil || !Takes(e.Blueprint) || kind == "" || severity == "" {
		return nil
	}
	wc := components.WoundsOf(e)
	if wc == nil {
		wc = &components.WoundsComponent{}
		e.AddComponent(wc)
	}
	w := Add(wc, kind, severity, cause, day)
	if OnWound != nil {
		OnWound(e, *w)
	}
	return w
}

// FromHit is the wound a hit of damage leaves on target, if any: its kind
// from the attacker's damage type (a person's bare hands a blunt blow), its
// severity from the share of health taken. A killing hit leaves none (the
// body is dead).
func FromHit(attacker, target *ecs.Entity, damage int, day int) *components.Wound {
	if attacker == nil || target == nil || !Takes(target.Blueprint) {
		return nil
	}
	hc, ok := target.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	if !ok || hc.Health <= 0 {
		return nil
	}
	sev := SeverityFor(damage, hc.MaxHealth)
	if sev == "" {
		return nil
	}
	return Inflict(target, KindOfAttack(attacker), sev, CauseName(attacker), day)
}

// KindOfAttack is the kind of wound attacker's blow leaves.
func KindOfAttack(attacker *ecs.Entity) string {
	unarmed := Takes(attacker.Blueprint)
	dt := rlcombat.DefaultDamageType
	if attacker.HasComponent(rlcomponents.Stats) {
		sc := attacker.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
		if sc.BaseDamageType != "" {
			dt = sc.BaseDamageType
		}
	}
	if inv, ok := attacker.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok && inv.RightHand != nil &&
		inv.RightHand.HasComponent(rlcomponents.Weapon) {
		unarmed = false
		if w := inv.RightHand.GetComponent(rlcomponents.Weapon).(*rlcomponents.WeaponComponent); w.DamageType != "" {
			dt = w.DamageType
		}
	}
	return KindFor(dt, unarmed)
}

// CauseName is how a wound names what made it: the attacker's own name,
// else its blueprint in words.
func CauseName(e *ecs.Entity) string {
	if n := rlentity.GetName(e); n != "" && n != "Unknown" {
		return n
	}
	return strings.ReplaceAll(e.Blueprint, "_", " ")
}
