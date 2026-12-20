// Package expedition is the human expedition's setup (expedition_setup_plan.md,
// stages 1 and 2): the vessels, missions and crew sizes of New Expedition's
// three rows, from data/expeditions.json, and how a run's choices resolve
// (Random rolls from the seed on a stream of its own, so the galaxy for a
// seed never changes with them).
package expedition

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sync"

	"github.com/mechanical-lich/landing_party/internal/lives"
)

// Path is the data file; tests point it elsewhere before the first Get.
var Path = "data/expeditions.json"

// Random is a row's Random choice (its default: decision 5), as an id.
const Random = ""

// Crew size ids, in row order.
const (
	SizeSmall    = "small"
	SizeStandard = "standard"
	SizeLarge    = "large"
)

// Sizes is the crew size ids in row order.
var Sizes = []string{SizeSmall, SizeStandard, SizeLarge}

// Hold is a vessel's starting hold: fuel, rations, and materials by
// blueprint.
type Hold struct {
	Fuel    int            `json:"fuel"`
	Rations int            `json:"rations"`
	Stock   map[string]int `json:"stock"`
}

// Vessel is a type of ship (decision 6: any can take any mission).
type Vessel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Short is the vessel in a sentence ("a colony ship").
	Short string `json:"short"`
	// Blurb is the line under the row.
	Blurb string `json:"blurb"`
	// Hull is the ship package's hull id (stage 2).
	Hull string `json:"hull"`
	// Crew is the vessel's own small, standard and large (decision 7):
	// how many pods are full.
	Crew map[string]int `json:"crew"`
	Hold Hold           `json:"hold"`
	// Knowledge is techs already researched.
	Knowledge []string   `json:"knowledge"`
	Lean      lives.Lean `json:"lean"`
	// Stowed fills the hull's stowage structures at the start (stage 2):
	// by structure blueprint, the items spread across that structure's
	// instances aboard.
	Stowed map[string]map[string]int `json:"stowed,omitempty"`
	// Rival is what the vessel makes of a rival human expedition (stage 4).
	Rival RivalVessel `json:"rival"`
}

// RivalVessel is a vessel as a rival human expedition flies it (stage 4):
// its own numbers, never the player's.
type RivalVessel struct {
	// Class is the crashed_ship class its boarded deck is stamped as; Make
	// the ship's make and the word for its class (never a hull id: a
	// claimed ship whose make is a hull id would be taken for that hull).
	Class string `json:"class"`
	Make  string `json:"make"`
	// Crew is its crew at landing; Kit what it carries on top of the rival
	// block's kit; Fuel its fuel at launch (0: the table's fleet_fuel).
	Crew int            `json:"crew"`
	Kit  map[string]int `json:"kit,omitempty"`
	Fuel int            `json:"fuel,omitempty"`
	// Knowledge is techs it starts with (those in its research walk).
	Knowledge []string `json:"knowledge,omitempty"`
	// EvadeIndex is its entry in the intercept rules' lists; FightBack
	// divides its crew's surrender chance; Arms: its boarders take the
	// weapons in its hold.
	EvadeIndex int     `json:"evade_index"`
	FightBack  float64 `json:"fight_back"`
	Arms       bool    `json:"arms,omitempty"`
}

// Mission is what the crew was sent to do. Stage 1 records it and gives
// the crew its past and leaning; its place in the galaxy is stage 3.
type Mission struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Blurb string `json:"blurb"`
	// Premise is the mission in the first-run message ("sent to resupply
	// a young colony").
	Premise string `json:"premise"`
	// Past is the first line of every starting sleeper's past (replacing
	// the expedition origin's own); {vessel} is the vessel's Short.
	Past []string   `json:"past"`
	Lean lives.Lean `json:"lean"`

	// Stage 3: the mission's place in the galaxy, as the crew remember it.
	// Line is the dashboard's sentence before anyone goes ("Sent to resupply
	// a young colony."); Chart the old charts' label on the Star Map
	// ("where the colony should be"); Tag the list's tag once the place is
	// seen ("[the colony?]"). Gate: the place is the nearest gate's
	// controls world, already in the galaxy; otherwise a new world.
	Line string `json:"line"`
	// Rival is what the mission makes a rival human expedition do (stage 4).
	Rival    RivalMission `json:"rival"`
	Chart    string       `json:"chart"`
	Tag      string       `json:"tag"`
	Gate     bool         `json:"gate,omitempty"`
	Outcomes []Outcome    `json:"outcomes"`
}

// Outcome is what is at the mission's place now (stage 3): the mission is
// stale, so it is rolled, by Weight, and rarely what the crew expected.
type Outcome struct {
	ID     string `json:"id"`
	Weight int    `json:"weight"`
	// The world it is on (a new world only): its map, scenario and the
	// summary once identified.
	Map      string `json:"map,omitempty"`
	Scenario string `json:"scenario,omitempty"`
	Summary  string `json:"summary,omitempty"`
	// Built there, out from the landing: structure scripts with params.
	Fixtures []Fixture `json:"fixtures,omitempty"`
	// Survivors: how many stasis pods on the site still hold someone
	// (an earlier crossing's people), woken where they stand.
	Survivors [2]int `json:"survivors,omitempty"`
	// Found: Line replaces the mission's on the dashboard; Tag the list's;
	// Legends the history line ({place} is its name); Mood what the crew of
	// this expedition feel; Memory a line added to the past of those awake.
	Line    string `json:"line"`
	Tag     string `json:"tag"`
	Legends string `json:"legends"`
	Mood    Mood   `json:"mood"`
	Memory  string `json:"memory"`
}

// RivalMission is a mission as a rival human expedition carries it
// (stage 4): Settle, it stays on its target once there; Stale, what it
// found there, in its Legends line.
type RivalMission struct {
	Settle bool   `json:"settle,omitempty"`
	Stale  string `json:"stale"`
}

// RivalTarget places a rival's mission target and weights its way there
// (stage 4): a site DistanceMin..Max from its arrival; PerUnit the score
// per unit a site is nearer it than where the ship stands, Bonus the
// target's own, StayPenalty what staying anywhere short of it costs while
// it is open (the crew will not settle on the way), SettleBonus for staying on it once reached (a settling
// mission); GiveUpDays unreached and it gives up.
type RivalTarget struct {
	DistanceMin float64 `json:"distance_min"`
	DistanceMax float64 `json:"distance_max"`
	PerUnit     float64 `json:"per_unit"`
	Bonus       float64 `json:"bonus"`
	StayPenalty float64 `json:"stay_penalty"`
	SettleBonus float64 `json:"settle_bonus"`
	GiveUpDays  int     `json:"give_up_days"`
	// HopRisk scales the hop risk of a leg toward the target (0..1).
	HopRisk float64 `json:"hop_risk"`
}

// Rival is the rival human expeditions' block (stage 4).
type Rival struct {
	Target RivalTarget `json:"target"`
}

// Fixture is a structure built at the mission's place.
type Fixture struct {
	Structure string            `json:"structure"`
	W         int               `json:"w"`
	H         int               `json:"h"`
	Params    map[string]string `json:"params,omitempty"`
}

// Mood is a mood reason given on finding the place.
type Mood struct {
	Label string `json:"label"`
	Value int    `json:"value"`
	Ticks int    `json:"ticks"`
}

// Target is where a mission's new world is placed and how well the crew
// remember it (stage 3).
type Target struct {
	// DistanceMin..Max from the ship's arrival, inward of the rim.
	DistanceMin float64 `json:"distance_min"`
	DistanceMax float64 `json:"distance_max"`
	// ChartRadius is the old charts' circle; ChartOffset how far its centre
	// may be from the true place.
	ChartRadius float64 `json:"chart_radius"`
	ChartOffset float64 `json:"chart_offset"`
	// YearsMin..Max is how late the ship is, rolled, never shown.
	YearsMin int `json:"years_min"`
	YearsMax int `json:"years_max"`
}

// SizeInfo is a crew size's name and line.
type SizeInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Blurb string `json:"blurb"`
}

// Picks is a run's three choices (Random as "").
type Picks struct {
	Vessel  string `json:"vessel,omitempty"`
	Mission string `json:"mission,omitempty"`
	Crew    string `json:"crew,omitempty"`
}

// Data is data/expeditions.json.
type Data struct {
	Vessels  []Vessel   `json:"vessels"`
	Missions []Mission  `json:"missions"`
	Sizes    []SizeInfo `json:"crew_sizes"`
	// Tutorial is the guided first landing's fixed choices (decision 10).
	Tutorial Picks `json:"tutorial"`
	// RandomBlurb is the line under a row left on Random.
	RandomBlurb string `json:"random_blurb"`
	// Target places the missions' worlds (stage 3).
	Target Target `json:"mission_target"`
	// Rival is the rival human expeditions' block (stage 4).
	Rival Rival `json:"rival"`
}

var (
	once sync.Once
	data *Data
)

// Get returns the data, loading it on first use (an empty table, logged,
// when the file cannot be read).
func Get() *Data {
	once.Do(func() {
		d, err := Load(Path)
		if err != nil {
			log.Printf("expedition: %v", err)
			d = &Data{}
		}
		data = d
	})
	return data
}

// Set replaces the data (tests).
func Set(d *Data) {
	once.Do(func() {})
	data = d
}

// Load reads and checks an expeditions file.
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

// Check reports the first thing wrong with the data (what it cannot check
// alone, the hulls, techs and blueprints, the game's tests check).
func (d *Data) Check() error {
	if len(d.Vessels) == 0 || len(d.Missions) == 0 {
		return fmt.Errorf("no vessels or no missions")
	}
	seen := map[string]bool{}
	for _, v := range d.Vessels {
		if v.ID == "" || seen["v:"+v.ID] {
			return fmt.Errorf("vessel id %q empty or repeated", v.ID)
		}
		seen["v:"+v.ID] = true
		prev := 0
		for _, s := range Sizes {
			n := v.Crew[s]
			if n <= prev {
				return fmt.Errorf("vessel %s: crew %s %d (sizes must rise)", v.ID, s, n)
			}
			prev = n
		}
		if v.Hull == "" {
			return fmt.Errorf("vessel %s: no hull", v.ID)
		}
	}
	for _, m := range d.Missions {
		if m.ID == "" || seen["m:"+m.ID] {
			return fmt.Errorf("mission id %q empty or repeated", m.ID)
		}
		seen["m:"+m.ID] = true
		if len(m.Outcomes) == 0 {
			return fmt.Errorf("mission %s: no outcomes", m.ID)
		}
		for _, o := range m.Outcomes {
			if o.ID == "" || o.Weight <= 0 || o.Line == "" || o.Legends == "" {
				return fmt.Errorf("mission %s outcome %q: id, weight, line and legends are needed", m.ID, o.ID)
			}
			if !m.Gate && (o.Map == "" || o.Scenario == "") {
				return fmt.Errorf("mission %s outcome %s: a new world needs a map and a scenario", m.ID, o.ID)
			}
			if o.Survivors[1] < o.Survivors[0] {
				return fmt.Errorf("mission %s outcome %s: survivors %v", m.ID, o.ID, o.Survivors)
			}
		}
	}
	if t := d.Target; t.DistanceMin <= 0 || t.DistanceMax < t.DistanceMin || t.YearsMax < t.YearsMin {
		return fmt.Errorf("mission_target %+v", t)
	}
	if t := d.Rival.Target; t.DistanceMin <= 0 || t.DistanceMax < t.DistanceMin || t.GiveUpDays <= 0 || t.HopRisk < 0 || t.HopRisk > 1 {
		return fmt.Errorf("rival target %+v", t)
	}
	for _, v := range d.Vessels {
		if r := v.Rival; r.Class == "" || r.Make == "" || r.Crew <= 0 || r.FightBack <= 0 || r.EvadeIndex < 0 {
			return fmt.Errorf("vessel %s: rival block %+v", v.ID, r)
		}
		for _, o := range d.Vessels {
			if v.Rival.Make == o.Hull || v.Rival.Make == o.ID {
				return fmt.Errorf("vessel %s: rival make %q is a hull or vessel id", v.ID, v.Rival.Make)
			}
		}
	}
	for _, m := range d.Missions {
		if m.Rival.Stale == "" {
			return fmt.Errorf("mission %s: no rival stale line", m.ID)
		}
	}
	if len(d.Sizes) != len(Sizes) {
		return fmt.Errorf("crew_sizes: want %d", len(Sizes))
	}
	for i, s := range d.Sizes {
		if s.ID != Sizes[i] {
			return fmt.Errorf("crew_sizes[%d] is %q, want %q", i, s.ID, Sizes[i])
		}
	}
	if d.Vessel(d.Tutorial.Vessel) == nil || d.Mission(d.Tutorial.Mission) == nil || d.Size(d.Tutorial.Crew) == nil {
		return fmt.Errorf("tutorial picks %+v", d.Tutorial)
	}
	return nil
}

// Vessel is the vessel id (nil when none).
func (d *Data) Vessel(id string) *Vessel {
	for i := range d.Vessels {
		if d.Vessels[i].ID == id {
			return &d.Vessels[i]
		}
	}
	return nil
}

// Mission is the mission id (nil when none).
func (d *Data) Mission(id string) *Mission {
	for i := range d.Missions {
		if d.Missions[i].ID == id {
			return &d.Missions[i]
		}
	}
	return nil
}

// Size is the crew size id's name and line (nil when none).
func (d *Data) Size(id string) *SizeInfo {
	for i := range d.Sizes {
		if d.Sizes[i].ID == id {
			return &d.Sizes[i]
		}
	}
	return nil
}

// Chosen is a run's resolved choices, saved with the campaign.
type Chosen struct {
	Vessel  string `json:"vessel"`
	Mission string `json:"mission"`
	Crew    string `json:"crew"`
	// Sleepers is how many pods are full at the start (the vessel's crew
	// size), before the crossing's dead.
	Sleepers int `json:"sleepers"`
	// Picked is what the player chose on the rows (Random as "").
	Picked Picks `json:"picked,omitempty"`
}

// rng is the stream Random rolls from: the seed alone, its own, so the
// galaxy, the crew and the simulation draw nothing different.
func rng(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed*6_700_417 + 2_147_483_647))
}

// Resolve turns a run's picks into its choices: each Random rolled, in
// the order vessel, mission, crew, from the seed's own stream (the same
// seed with the same picks gives the same run). An unknown id counts as
// Random.
func (d *Data) Resolve(seed int64, p Picks) Chosen {
	r := rng(seed)
	out := Chosen{Picked: p}
	// Every roll is drawn whatever was picked, so a pick on one row never
	// moves another row's Random.
	vi, mi, ci := r.Intn(len(d.Vessels)), r.Intn(len(d.Missions)), r.Intn(len(Sizes))
	out.Vessel, out.Mission, out.Crew = d.Vessels[vi].ID, d.Missions[mi].ID, Sizes[ci]
	if d.Vessel(p.Vessel) != nil {
		out.Vessel = p.Vessel
	}
	if d.Mission(p.Mission) != nil {
		out.Mission = p.Mission
	}
	if d.Size(p.Crew) != nil {
		out.Crew = p.Crew
	}
	out.Sleepers = d.Vessel(out.Vessel).Crew[out.Crew]
	return out
}

// Outcome is the mission's outcome with id, or nil.
func (m *Mission) Outcome(id string) *Outcome {
	for i := range m.Outcomes {
		if m.Outcomes[i].ID == id {
			return &m.Outcomes[i]
		}
	}
	return nil
}
