// Package takeapart is what taking a fixture apart gives back
// (docs/brainstorm/dismantling_plan.md, stage 1; docs/developer/
// take_apart.md): the shares and work from data/take_apart.json, and the
// roll of what comes back.
//
// Each unit of the fixture's build cost comes back on its own roll at the
// share, made parts whole, so it never gives more than the cost. The roll
// draws from a source of its own seeded by a key the caller gives (the
// fixture's blueprint and tile), so it moves no other random draw in the
// game, and the same fixture always gives the same: a save and a load
// cannot roll it again.
package takeapart

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync"
)

// Path is the data file (tests point it at the repository's copy).
var Path = "data/take_apart.json"

// Data is data/take_apart.json. Every number is a draft.
type Data struct {
	// OwnShare is the chance each unit of an own fixture's cost comes back
	// before any research.
	OwnShare float64 `json:"own_share"`
	// OwnShareByTech raises it: the highest share of the techs known.
	OwnShareByTech []TechShare `json:"own_share_by_tech,omitempty"`
	// WorkShare is the share of the fixture's build time the work takes.
	WorkShare float64 `json:"work_share"`
	// FoundFactor scales the own share for a found fixture by its place's
	// condition ("clean", "stained", "failing", "derelict": Conditions).
	FoundFactor map[string]float64 `json:"found_factor,omitempty"`
	// StationFoundFactor is FoundFactor for a station's fixtures.
	StationFoundFactor map[string]float64 `json:"station_found_factor,omitempty"`
	// FoundUnknown is the condition of a place with no recorded decay.
	FoundUnknown string `json:"found_unknown,omitempty"`
	// FoundLeast is what a found fixture at FoundLeastAt gives when its
	// roll gives nothing.
	FoundLeast   map[string]int `json:"found_least,omitempty"`
	FoundLeastAt string         `json:"found_least_at,omitempty"`
	// FoundLeastChance is the chance the least comes when the roll gives
	// nothing (decision 14: one in four); 0 or unset: always.
	FoundLeastChance float64 `json:"found_least_chance,omitempty"`
	// Costless gives a fixture with no build cost a cost and build time.
	Costless map[string]Costless `json:"costless,omitempty"`
}

// Costless is a costless fixture's cost and build time.
type Costless struct {
	Cost      map[string]int `json:"cost"`
	BuildTime int            `json:"build_time"`
}

// Conditions are the found conditions by derelict decay level
// (derelict.Clean..Derelict).
var Conditions = []string{"clean", "stained", "failing", "derelict"}

// Condition is the decay level of a condition name, -1 for none.
func Condition(name string) int {
	for i, c := range Conditions {
		if c == name {
			return i
		}
	}
	return -1
}

// UnknownDecay is the decay level a place with no recorded decay counts as.
func (d *Data) UnknownDecay() int {
	if c := Condition(d.FoundUnknown); c >= 0 {
		return c
	}
	return 1
}

// FoundShare is the share of a found fixture at decay: own (with its
// research) times the condition's factor, a station's (station) or a
// wreck's and a ruin's.
func (d *Data) FoundShare(own float64, decay int, station bool) float64 {
	if decay < 0 || decay >= len(Conditions) {
		decay = d.UnknownDecay()
	}
	factors := d.FoundFactor
	if station && d.StationFoundFactor != nil {
		factors = d.StationFoundFactor
	}
	f, ok := factors[Conditions[decay]]
	if !ok {
		f = 1
	}
	return own * f
}

// leastComes is the least's own roll for the fixture keyed key, at
// FoundLeastChance: from a source of its own seeded by the key (salted
// apart from the return's), so it moves no other draw and a save and a
// load cannot roll it again.
func (d *Data) leastComes(key string) bool {
	if d.FoundLeastChance <= 0 || d.FoundLeastChance >= 1 {
		return true
	}
	h := fnv.New64a()
	h.Write([]byte("take_apart_least:" + key))
	return rand.New(rand.NewSource(int64(h.Sum64()))).Float64() < d.FoundLeastChance
}

// LeastText is the least as the hover says it, "" for none: never a
// promise when it is a chance.
func (d *Data) LeastText(decay int) string {
	if len(d.FoundLeast) == 0 || !d.LeastAt(decay) {
		return ""
	}
	if d.FoundLeastChance > 0 && d.FoundLeastChance < 1 {
		return fmt.Sprintf("If nothing comes back, a %d%% chance of %s.", int(d.FoundLeastChance*100+0.5), Text(d.FoundLeast)) // DRAFT
	}
	return "At least " + Text(d.FoundLeast) + "." // DRAFT
}

// LeastAt reports whether a found fixture at decay gives FoundLeast when
// its roll gives nothing (at FoundLeastAt only; anywhere found when unset).
func (d *Data) LeastAt(decay int) bool {
	if d.FoundLeastAt == "" {
		return true
	}
	return decay == Condition(d.FoundLeastAt)
}

// CostOf is what taking apart a fixture of bp is reckoned from: its build
// cost and time when it has a cost, else its costless entry (ok false for
// neither: nothing to take apart into).
func (d *Data) CostOf(bp string, buildCost map[string]int, buildTime int) (map[string]int, int, bool) {
	if len(buildCost) > 0 {
		return buildCost, buildTime, true
	}
	if c, ok := d.Costless[bp]; ok && len(c.Cost) > 0 {
		return c.Cost, c.BuildTime, true
	}
	return nil, 0, false
}

// Gives is what comes back of cost at share for the fixture keyed key
// (Roll); least: a roll of nothing gives FoundLeast (a derelict fixture).
func (d *Data) Gives(key string, cost map[string]int, share float64, least bool) map[string]int {
	out := Roll(key, cost, share)
	if least && len(out) == 0 && d.leastComes(key) {
		for k, n := range d.FoundLeast {
			out[k] = n
		}
	}
	return out
}

// TechShare is the own share a tech gives.
type TechShare struct {
	Tech  string  `json:"tech"`
	Share float64 `json:"share"`
}

// defaults are the plan's drafts, used when the file cannot be read.
var defaults = Data{OwnShare: 0.5, WorkShare: 0.5}

// ShareFor is the own share with the techs knows reports known: the
// highest of the base share and each known tech's.
func (d *Data) ShareFor(knows func(tech string) bool) float64 {
	share := d.OwnShare
	for _, ts := range d.OwnShareByTech {
		if ts.Share > share && knows != nil && knows(ts.Tech) {
			share = ts.Share
		}
	}
	return share
}

var (
	once sync.Once
	mu   sync.Mutex
	data *Data
)

// Get returns the data, loading Path once. A missing or bad file leaves the
// plan's drafts.
func Get() *Data {
	once.Do(func() {
		d, err := Load(Path)
		if err != nil {
			log.Printf("takeapart: %v", err)
			c := defaults
			d = &c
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

// Load reads and checks a take-apart file.
func Load(path string) (*Data, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d Data
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if d.OwnShare < 0 || d.OwnShare > 1 {
		return nil, fmt.Errorf("%s: own_share %v is not a chance", path, d.OwnShare)
	}
	if d.WorkShare <= 0 {
		return nil, fmt.Errorf("%s: work_share %v must be above 0", path, d.WorkShare)
	}
	for _, ts := range d.OwnShareByTech {
		if ts.Tech == "" || ts.Share < 0 || ts.Share > 1 {
			return nil, fmt.Errorf("%s: own_share_by_tech %+v", path, ts)
		}
	}
	for _, m := range []map[string]float64{d.FoundFactor, d.StationFoundFactor} {
		for k, v := range m {
			if Condition(k) < 0 || v < 0 || v > 1 {
				return nil, fmt.Errorf("%s: found factor %s %v", path, k, v)
			}
		}
	}
	if d.FoundLeastChance < 0 || d.FoundLeastChance > 1 {
		return nil, fmt.Errorf("%s: found_least_chance %v is not a chance", path, d.FoundLeastChance)
	}
	if d.FoundLeastAt != "" && Condition(d.FoundLeastAt) < 0 {
		return nil, fmt.Errorf("%s: found_least_at %q is no condition", path, d.FoundLeastAt)
	}
	if d.FoundUnknown != "" && Condition(d.FoundUnknown) < 0 {
		return nil, fmt.Errorf("%s: found_unknown %q is no condition", path, d.FoundUnknown)
	}
	return &d, nil
}

// Work is the work taking apart a fixture that took buildTime to build
// takes: the work share of it, at least one step.
func Work(buildTime int) int {
	return max(1, int(float64(buildTime)*Get().WorkShare+0.5))
}

// Roll is what comes back of cost at share, for the fixture keyed id: each
// unit on its own roll, blueprints in name order. It never holds more of
// anything than cost. The same id, cost and share give the same.
func Roll(id string, cost map[string]int, share float64) map[string]int {
	h := fnv.New64a()
	h.Write([]byte("take_apart:" + id))
	rng := rand.New(rand.NewSource(int64(h.Sum64())))
	out := map[string]int{}
	for _, k := range sortedKeys(cost) {
		for i := 0; i < cost[k]; i++ {
			if rng.Float64() < share {
				out[k]++
			}
		}
	}
	return out
}

// Text is a cost or a return as the hover says it: "2 metal, 1 crystal",
// "nothing" for none.
func Text(m map[string]int) string {
	var parts []string
	for _, k := range sortedKeys(m) {
		if m[k] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", m[k], strings.ReplaceAll(k, "_", " ")))
		}
	}
	if len(parts) == 0 {
		return "nothing"
	}
	return strings.Join(parts, ", ")
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
