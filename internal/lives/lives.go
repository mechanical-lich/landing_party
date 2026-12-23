// Package lives makes the player's humans into people (colonist lives,
// stage 0: docs/brainstorm/colonist_lives_plan.md, docs/developer/lives.md):
// the data in data/lives.json (origins, traits, past lines, the sleeper
// count), a seeded roll of one Person, the trait effects that work today,
// and the Life page the interface shows.
package lives

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"sync"
)

// Path is the data file; tests point it elsewhere before the first Get.
var Path = "data/lives.json"

// Effect kinds. Stat, Need and Work are applied when a person becomes an
// entity; Tie (stage 2) and Mood (stage 1) are recorded and unused.
const (
	EffectStat = "stat"
	EffectNeed = "need"
	EffectWork = "work"
	EffectTie  = "tie"
	EffectMood = "mood"
	// EffectBehaviour is a mark's rule the game reads by target
	// ("no_pods": will not go into a stasis pod; ftl_travel_plan.md stage 3).
	EffectBehaviour = "behaviour"
	// EffectWalk multiplies how fast they walk (a limp, wounds stage 2:
	// Mult below 1 loses steps); EffectNone does nothing (a scar: a line
	// in their story).
	EffectWalk = "walk"
	EffectNone = "none"
)

// Behaviour targets.
const BehaviourNoPods = "no_pods"

// Trait groups: a person gets one of each, and a third from either.
const (
	GroupWork   = "work"
	GroupOthers = "others"
	// GroupMarked is the marks an awake FTL hop leaves (ftl_travel_plan.md,
	// stage 3): never rolled at birth, never inherited, never lost.
	GroupMarked = "marked"
	// GroupWound is the lasting marks a bad wound leaves as it heals
	// (wounds_sickness_plan.md, stage 2): as a hop's marks, never rolled,
	// never inherited, never lost.
	GroupWound = "wound"
)

// Lasting reports whether a trait of group is a mark a person gains in
// their life (a hop's or a wound's) rather than one they are born with.
func Lasting(group string) bool { return group == GroupMarked || group == GroupWound }

// Range is an inclusive [Min, Max].
type Range struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// Origin is an arrival a person belongs to.
type Origin struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Short is the crew list's word for it.
	Short       string `json:"short"`
	Description string `json:"description"`
	// Weight is how often a sleeper rolls it (0: never).
	Weight int `json:"weight"`
	// Past is this origin's line templates: one is rolled for each person
	// of it, before the shared ones.
	Past []string `json:"past"`
}

// Effect is what a trait does. Target names the stat ("Str", "Dex", "Int",
// "Con", "MaxHealth"), the need ("hunger_rate", "max_exhaustion"), the work
// ("all", "mine", "dig", "farm"), or for the unused kinds what a later stage
// reads.
type Effect struct {
	Kind   string  `json:"kind"`
	Target string  `json:"target"`
	Add    int     `json:"add,omitempty"`
	Mult   float64 `json:"mult,omitempty"`
}

// Trait is one of a person's two or three traits.
type Trait struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Group       string   `json:"group"`
	Effect      Effect   `json:"effect"`
	Excludes    []string `json:"excludes,omitempty"`
}

// Data is data/lives.json.
type Data struct {
	Sleepers int `json:"sleepers"`
	// ExpeditionSleepers: the first this many pods hold the ship's own
	// crew, always of this expedition.
	ExpeditionSleepers int      `json:"expedition_sleepers"`
	Age                Range    `json:"age"`
	TraitsPerPerson    Range    `json:"traits_per_person"`
	Origins            []Origin `json:"origins"`
	Traits             []Trait  `json:"traits"`
	// Past is the shared line templates (each person rolls one after their
	// origin's) and Fills the pools their {placeholders} draw from.
	Past  []string            `json:"past"`
	Fills map[string][]string `json:"fills"`

	// Stage 1: the jobs, the day's rules and the mood's.
	Jobs []Job     `json:"jobs"`
	Day  DayRules  `json:"day"`
	Mood MoodRules `json:"mood"`

	// Stage 2: ties.
	Ties TieRules `json:"ties"`

	// Stage 3: friction.
	Friction FrictionRules `json:"friction"`

	// Stage 4: families.
	Family FamilyRules `json:"family"`

	// Farming, stage 1 (farming_plan.md): the algae vat.
	Farm FarmRules `json:"farm"`

	// The ship's living fixtures (ship_stations_plan.md, stage 1).
	Places PlaceRules `json:"places"`
}

// PlaceRules is data/lives.json's places block: the ship's living fixtures
// (ship_stations_plan.md, stage 1, section 5). They are found and used as
// the day's seats, tables and beds are; these lists say which of them give
// a mood of their own.
type PlaceRules struct {
	// MessTables are the tables of a mess: a meal at one with a Galley
	// fixture within GalleyReach is a meal in the mess.
	MessTables  []string `json:"mess_tables"`
	Galley      []string `json:"galley"`
	GalleyReach int      `json:"galley_reach"`
	// RecSeats are the rec room's seats: free time at one is better than a
	// bench. People in their free time go to one before any other seat
	// within RecPrefer tiles more.
	RecSeats  []string `json:"rec_seats"`
	RecPrefer int      `json:"rec_prefer"`
	// Lockers and Keepsakes: a person waking in their own bed with one of
	// each within QuartersReach has a place of their own.
	Lockers       []string `json:"lockers"`
	Keepsakes     []string `json:"keepsakes"`
	QuartersReach int      `json:"quarters_reach"`
	// The small comforts, within ComfortReach: a wash unit by the bed one
	// wakes in, a view port by the seat of one's free time, free time in a
	// lounge chair.
	Wash         []string `json:"wash"`
	Views        []string `json:"views"`
	Lounges      []string `json:"lounges"`
	ComfortReach int      `json:"comfort_reach"`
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
			log.Printf("lives: %v", err)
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

// Load reads and checks a lives file.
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

// Check reports the first thing wrong with the data.
func (d *Data) Check() error {
	if d.Age.Min <= 0 || d.Age.Max < d.Age.Min {
		return fmt.Errorf("age %+v", d.Age)
	}
	if d.TraitsPerPerson.Min < 2 || d.TraitsPerPerson.Max < d.TraitsPerPerson.Min {
		return fmt.Errorf("traits_per_person %+v", d.TraitsPerPerson)
	}
	if d.Origin(OriginExpedition) == nil {
		return fmt.Errorf("no %q origin", OriginExpedition)
	}
	seen := map[string]bool{}
	groups := map[string]int{}
	for _, t := range d.Traits {
		if t.ID == "" || seen[t.ID] {
			return fmt.Errorf("trait id %q empty or repeated", t.ID)
		}
		seen[t.ID] = true
		if t.Group != GroupWork && t.Group != GroupOthers && !Lasting(t.Group) {
			return fmt.Errorf("trait %s: group %q", t.ID, t.Group)
		}
		groups[t.Group]++
		switch t.Effect.Kind {
		case EffectStat:
			if !validStat[t.Effect.Target] {
				return fmt.Errorf("trait %s: stat %q", t.ID, t.Effect.Target)
			}
		case EffectNeed:
			if t.Effect.Target != "hunger_rate" && t.Effect.Target != "max_exhaustion" || t.Effect.Mult <= 0 {
				return fmt.Errorf("trait %s: need %q x%v", t.ID, t.Effect.Target, t.Effect.Mult)
			}
		case EffectWork:
			if t.Effect.Target != "all" && t.Effect.Target != "mine" && t.Effect.Target != "dig" && t.Effect.Target != "farm" || t.Effect.Mult <= 0 {
				return fmt.Errorf("trait %s: work %q x%v", t.ID, t.Effect.Target, t.Effect.Mult)
			}
		case EffectTie, EffectMood, EffectNone:
		case EffectWalk:
			if t.Effect.Mult <= 0 || t.Effect.Mult > 1 {
				return fmt.Errorf("trait %s: walk x%v must be in (0,1]", t.ID, t.Effect.Mult)
			}
		case EffectBehaviour:
			if t.Effect.Target != BehaviourNoPods {
				return fmt.Errorf("trait %s: behaviour %q", t.ID, t.Effect.Target)
			}
		default:
			return fmt.Errorf("trait %s: effect kind %q", t.ID, t.Effect.Kind)
		}
	}
	for _, t := range d.Traits {
		for _, x := range t.Excludes {
			if !seen[x] {
				return fmt.Errorf("trait %s excludes unknown %q", t.ID, x)
			}
		}
	}
	jobs := map[string]bool{}
	defaults := 0
	for _, j := range d.Jobs {
		if j.ID == "" || jobs[j.ID] {
			return fmt.Errorf("job id %q empty or repeated", j.ID)
		}
		jobs[j.ID] = true
		if j.Default {
			defaults++
		}
		if j.Shift.Start == j.Shift.End {
			return fmt.Errorf("job %s: empty shift", j.ID)
		}
		if j.LeadPost != "" && !hasString(j.Posts, j.LeadPost) {
			return fmt.Errorf("job %s: lead_post %q is none of its posts", j.ID, j.LeadPost)
		}
	}
	for _, j := range d.Jobs {
		for _, st := range j.Stations {
			for _, o := range d.Jobs {
				if o.ID != j.ID && hasString(o.Stations, st) {
					return fmt.Errorf("jobs %s and %s both name station %s", j.ID, o.ID, st)
				}
			}
		}
	}
	if f := d.Farm; f.Vat != "" && (f.GrowDays <= 0 || f.Yield <= 0 || f.TendTicks <= 0 || f.Crop == "") {
		return fmt.Errorf("farm: %+v", f)
	}
	crops := map[string]bool{}
	for _, c := range d.Farm.Crops {
		if c.ID == "" || crops[c.ID] || c.Item == "" || c.Seed == "" || c.GrowDays <= 0 || c.Yield <= 0 || c.PerMeal < 0 {
			return fmt.Errorf("farm crop: %+v", c)
		}
		crops[c.ID] = true
		for axis := range c.Needs {
			if !hasString(NeedAxes, axis) {
				return fmt.Errorf("farm crop %s: need %q", c.ID, axis)
			}
		}
	}
	animals := map[string]bool{}
	for _, a := range d.Farm.Animals {
		if a.ID == "" || animals[a.ID] || a.Blueprint == "" || a.Room <= 0 || a.FeedPerDay <= 0 || a.StarveDays <= 0 ||
			a.BreedDays <= 0 || a.GrowDays <= 0 || a.YoungSheet == "" || a.Produce != "" && a.ProducePerDay <= 0 {
			return fmt.Errorf("farm animal: %+v", a)
		}
		animals[a.ID] = true
	}
	if p := d.Farm.Pens; len(d.Farm.Animals) > 0 && (p.Trough == "" || p.Gate == "" || p.MaxTiles <= 0 || len(p.Feed) == 0 || p.FillDays <= 0) {
		return fmt.Errorf("farm pens: %+v", p)
	}
	if len(d.Jobs) > 0 && defaults != 1 {
		return fmt.Errorf("jobs: %d defaults, want 1", defaults)
	}
	for id := range d.Mood.Reasons {
		if id == "" {
			return fmt.Errorf("mood reason with no id")
		}
	}
	if groups[GroupWork] < 2 || groups[GroupOthers] < 2 {
		return fmt.Errorf("traits: need at least two of each group, have %v", groups)
	}
	return nil
}

var validStat = map[string]bool{"Str": true, "Dex": true, "Int": true, "Con": true, "MaxHealth": true}

// OriginExpedition is this expedition, the starting crew's origin;
// OriginBorn a child born here (stage 4).
const (
	OriginExpedition = "expedition"
	OriginBorn       = "born"
)

// (Origin "born" has weight 0: no sleeper rolls it; stage 4's children
// are born to it.)

// Origin returns the origin with id, or nil.
func (d *Data) Origin(id string) *Origin {
	for i := range d.Origins {
		if d.Origins[i].ID == id {
			return &d.Origins[i]
		}
	}
	return nil
}

// Trait returns the trait with id, or nil.
func (d *Data) Trait(id string) *Trait {
	for i := range d.Traits {
		if d.Traits[i].ID == id {
			return &d.Traits[i]
		}
	}
	return nil
}

// OriginName is an origin's name, the id itself when unknown.
func OriginName(id string) string {
	if o := Get().Origin(id); o != nil {
		return o.Name
	}
	return id
}

// OriginShort is an origin's crew-list word, the name when it has none.
func OriginShort(id string) string {
	if o := Get().Origin(id); o != nil {
		if o.Short != "" {
			return o.Short
		}
		return o.Name
	}
	return id
}

// fillKeys is the pools in order, for a repeatable roll.
func (d *Data) fillKeys() []string {
	keys := make([]string, 0, len(d.Fills))
	for k := range d.Fills {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
