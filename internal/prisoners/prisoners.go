// Package prisoners is the data and the rules that need no world for
// surrender and the brig (getting_a_ship_plan.md, stage 2;
// docs/developer/prisoners.md): who can surrender, the roll at a claim, the
// refusal, the break-out, what makes a cell, and the two weights the owner
// wants later (a crew's fight back, a colonist's willingness to kill the
// downed). Taking, holding and letting out are the game's.
package prisoners

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"sync"
)

// Path is the data file (tests point it at the repository's copy).
var Path = "data/prisoners.json"

// Surrender is the roll's numbers.
type Surrender struct {
	Base    float64 `json:"base"`
	PerOdds float64 `json:"per_odds"`
	PerHurt float64 `json:"per_hurt"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
}

// KillDowned is the chance one of the player's people kills an enemy who
// goes down without an order: Base plus the adds of the traits they hold.
type KillDowned struct {
	Base   float64            `json:"base"`
	Traits map[string]float64 `json:"traits"`
}

// Cell is what makes a real brig's cell.
type Cell struct {
	Cot   string   `json:"cot"`
	Needs []string `json:"needs"`
	Reach int      `json:"reach"`
}

// Data is data/prisoners.json.
type Data struct {
	NeverSurrender  []string           `json:"never_surrender"`
	Bodies          []string           `json:"bodies"`
	Surrender       Surrender          `json:"surrender"`
	FightBack       map[string]float64 `json:"fight_back"`
	KillDowned      KillDowned         `json:"kill_downed"`
	Refuse          float64            `json:"refuse"`
	BreakOutPerHour float64            `json:"break_out_per_hour"`
	Cell            Cell               `json:"cell"`
}

var (
	once sync.Once
	data *Data
	mu   sync.Mutex
)

// Get returns the data, loading Path once. A missing or bad file leaves an
// empty set: nobody can be held.
func Get() *Data {
	once.Do(func() {
		d, err := Load(Path)
		if err != nil {
			log.Printf("prisoners: %v", err)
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
	data = d
	mu.Unlock()
	return func() {
		mu.Lock()
		data = old
		mu.Unlock()
	}
}

// Load reads and checks a prisoners file.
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

func in01(v float64) bool { return v >= 0 && v <= 1 }

// Check validates the data.
func (d *Data) Check() error {
	s := d.Surrender
	if !in01(s.Base) || !in01(s.Min) || !in01(s.Max) || s.Min > s.Max || s.PerOdds < 0 || s.PerHurt < 0 {
		return fmt.Errorf("surrender: base, min, max in [0,1] with min <= max; per_odds and per_hurt not negative")
	}
	if !in01(d.Refuse) || !in01(d.BreakOutPerHour) || !in01(d.KillDowned.Base) {
		return fmt.Errorf("refuse, break_out_per_hour and kill_downed.base must be in [0,1]")
	}
	for k, w := range d.FightBack {
		if w <= 0 {
			return fmt.Errorf("fight_back %q: a weight must be above 0", k)
		}
	}
	if d.Cell.Cot == "" || len(d.Cell.Needs) == 0 || d.Cell.Reach < 0 {
		return fmt.Errorf("cell: needs a cot, what it needs and a reach")
	}
	return nil
}

// Surrenders reports whether a crew of doctrine can surrender (decision 12).
func (d *Data) Surrenders(doctrine string) bool {
	return d != nil && !slices.Contains(d.NeverSurrender, doctrine)
}

// Holds reports whether a body of blueprint can be held prisoner.
func (d *Data) Holds(blueprint string) bool {
	return d != nil && slices.Contains(d.Bodies, blueprint)
}

// Odds is what the surrender roll weighs: those able to fight aboard on
// each side, the crew alive (able and down) and how many of them are hurt
// or down, and the crew's fight back (1 for none).
type Odds struct {
	Ours, Theirs int
	Crew, Hurt   int
	FightBack    float64
}

// SurrenderChance is the chance a crew with odds o surrenders: likelier the
// worse they are outnumbered and the more of them are hurt or down
// (decision 27), less the more they fight back.
func (d *Data) SurrenderChance(o Odds) float64 {
	if d == nil || o.Theirs <= 0 {
		return 0
	}
	s := d.Surrender
	c := s.Base + s.PerOdds*(float64(o.Ours)/float64(o.Theirs)-1)
	if o.Crew > 0 {
		c += s.PerHurt * float64(o.Hurt) / float64(o.Crew)
	}
	if o.FightBack > 0 {
		c /= o.FightBack
	}
	return min(max(c, s.Min), s.Max)
}

// FightBackOf is a person's fight back: the product of the weights of the
// traits they hold, 1 for none.
func (d *Data) FightBackOf(traits []string) float64 {
	w := 1.0
	if d == nil {
		return w
	}
	for _, t := range traits {
		if v, ok := d.FightBack[t]; ok {
			w *= v
		}
	}
	return w
}

// KillDownedChance is the chance a person with traits kills an enemy who
// goes down without an order (0 today: nobody does).
func (d *Data) KillDownedChance(traits []string) float64 {
	if d == nil {
		return 0
	}
	c := d.KillDowned.Base
	for _, t := range traits {
		c += d.KillDowned.Traits[t]
	}
	return min(max(c, 0), 1)
}

// CellNeeds reports whether blueprint is one of what makes a cot a cell.
func (d *Data) CellNeeds(blueprint string) bool {
	return d != nil && slices.Contains(d.Cell.Needs, blueprint)
}
