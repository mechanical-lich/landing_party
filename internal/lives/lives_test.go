package lives

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

func init() {
	Path = "../../data/lives.json"
	lore.NamesPath = "../../data/names.json"
	paperdoll.ManifestPath = "../../data/colonist_layers.json"
}

// The shipped data loads and checks.
func TestDataLoads(t *testing.T) {
	d, err := Load(Path)
	if err != nil {
		t.Fatal(err)
	}
	if d.Sleepers <= 0 {
		t.Errorf("sleepers %d", d.Sleepers)
	}
	for _, id := range []string{"expedition", "earlier", "forgotten"} {
		if d.Origin(id) == nil {
			t.Errorf("no origin %s", id)
		}
	}
}

// A seed gives the same person; another seed (almost surely) another.
func TestRollIsSeeded(t *testing.T) {
	a := Roll(rand.New(rand.NewSource(7)), "")
	b := Roll(rand.New(rand.NewSource(7)), "")
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("same seed, different people:\n%+v\n%+v", a, b)
	}
	c := Roll(rand.New(rand.NewSource(8)), "")
	if reflect.DeepEqual(a, c) {
		t.Errorf("seeds 7 and 8 gave the same person %+v", a)
	}
}

// Every person: an adult age in range, an origin, two or three traits with
// one of each group and no excluded pair, past lines with no unfilled key.
func TestRollShape(t *testing.T) {
	d := Get()
	rng := rand.New(rand.NewSource(1))
	origins := map[string]int{}
	for i := 0; i < 500; i++ {
		p := Roll(rng, "")
		l := p.Life
		if p.Name == "" {
			t.Fatal("no name")
		}
		if p.Build == "" || p.Body == "" || p.Hair == "" {
			t.Fatalf("no look: %+v", p)
		}
		if l.Age < d.Age.Min || l.Age > d.Age.Max {
			t.Fatalf("age %d", l.Age)
		}
		origins[l.Origin]++
		if n := len(l.Traits); n < 2 || n > 3 {
			t.Fatalf("%d traits: %v", n, l.Traits)
		}
		groups := map[string]bool{}
		for _, id := range l.Traits {
			tr := d.Trait(id)
			groups[tr.Group] = true
			for _, x := range tr.Excludes {
				for _, o := range l.Traits {
					if o == x {
						t.Fatalf("%s with %s", id, x)
					}
				}
			}
		}
		if !groups[GroupWork] || !groups[GroupOthers] {
			t.Fatalf("traits %v miss a group", l.Traits)
		}
		if n := len(l.Past); n < 2 || n > 3 {
			t.Fatalf("past %v", l.Past)
		}
		for _, line := range l.Past {
			if strings.ContainsAny(line, "{}") {
				t.Fatalf("unfilled: %q", line)
			}
		}
	}
	for _, o := range d.Origins {
		if o.Weight > 0 && origins[o.ID] == 0 {
			t.Errorf("origin %s never rolled in 500", o.ID)
		}
	}
	if p := Roll(rng, OriginExpedition); p.Life.Origin != OriginExpedition {
		t.Errorf("asked for the expedition, got %s", p.Life.Origin)
	}
}

func colonistLike() *ecs.Entity {
	e := &ecs.Entity{Blueprint: "colonist"}
	e.AddComponent(&rlcomponents.DescriptionComponent{Name: "X"})
	e.AddComponent(&rlcomponents.StatsComponent{Str: 10, Dex: 10, Int: 10})
	e.AddComponent(&rlcomponents.HealthComponent{Health: 20, MaxHealth: 20})
	e.AddComponent(&components.NeedsComponent{MaxExhaustion: 300, HungerRate: 20})
	e.AddComponent(&components.WorkerComponent{})
	e.AddComponent(&components.EquipmentAppearanceComponent{Layers: true})
	return e
}

// Apply names the entity, gives it the life and applies the effects that
// work today; tie and mood effects change nothing.
func TestApplyTraits(t *testing.T) {
	cases := map[string]func(e *ecs.Entity) bool{
		"strong_back": func(e *ecs.Entity) bool {
			return e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent).Str == 12
		},
		"hardy": func(e *ecs.Entity) bool {
			h := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
			return h.MaxHealth == 24 && h.Health == 24
		},
		"light_eater": func(e *ecs.Entity) bool {
			return e.GetComponent(components.Needs).(*components.NeedsComponent).HungerRate == 26
		},
		"tireless": func(e *ecs.Entity) bool {
			return e.GetComponent(components.Needs).(*components.NeedsComponent).MaxExhaustion == 375
		},
		"diligent": func(e *ecs.Entity) bool {
			return e.GetComponent(components.Worker).(*components.WorkerComponent).WorkMult == 1.1
		},
		"rockhound": func(e *ecs.Entity) bool {
			return e.GetComponent(components.Worker).(*components.WorkerComponent).MineMult == 1.25
		},
		"warm": func(e *ecs.Entity) bool {
			return reflect.DeepEqual(e.GetComponent(rlcomponents.Stats), colonistLike().GetComponent(rlcomponents.Stats)) &&
				e.GetComponent(components.Worker).(*components.WorkerComponent).WorkMult == 0
		},
	}
	for id, ok := range cases {
		e := colonistLike()
		Apply(e, components.Person{Name: "Vera", Build: "mid", Body: "pale", Hair: "short",
			Life: components.LifeComponent{Age: 30, Origin: "expedition", Traits: []string{id}}})
		if !ok(e) {
			t.Errorf("%s: effect not as expected", id)
		}
		if n := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name; n != "Vera" {
			t.Errorf("name %q", n)
		}
		if l := components.LifeOf(e); l == nil || l.Age != 30 {
			t.Errorf("life %+v", l)
		}
		if got := PersonOf(e); got.Name != "Vera" || got.Build != "mid" || got.Life.Traits[0] != id {
			t.Errorf("PersonOf %+v", got)
		}
	}
}

// The page has Who, Traits and Past, in that order.
func TestPage(t *testing.T) {
	l := &components.LifeComponent{Age: 41, Origin: "earlier", Traits: []string{"sharp", "loner"}, Past: []string{"A line."}}
	page := Page("Ann", l)
	var titles []string
	for _, s := range page {
		titles = append(titles, s.Title)
	}
	if !reflect.DeepEqual(titles, []string{"Who", "Traits", "Past"}) {
		t.Fatalf("sections %v", titles)
	}
	text := strings.Join(Lines(page), "\n")
	for _, want := range []string{"Age: 41", "An earlier arrival", "Sharp", "Loner", "A line."} {
		if !strings.Contains(text, want) {
			t.Errorf("page lacks %q:\n%s", want, text)
		}
	}
	if s := Summary(l); s != "41 · Earlier arrival" {
		t.Errorf("summary %q", s)
	}
}

// The day's clock starts at start_hour; TickOfHour inverts HourOf; sleep is
// sleep_hours before the shift.
func TestDayClock(t *testing.T) {
	d := Get().Day
	if HourOf(0) != d.StartHour || d.StartHour != 8 {
		t.Errorf("first tick is hour %d", HourOf(0))
	}
	for h := 0; h < 24; h++ {
		if got := HourOf(TickOfHour(h)); got != h {
			t.Errorf("hour %d: tick %d reads %d", h, TickOfHour(h), got)
		}
	}
	if b := Bedtime(Shift{Start: 8, End: 18}); b != 2 || d.SleepHours != 6 {
		t.Errorf("bedtime %d", b)
	}
	l := &components.LifeComponent{Job: "labourer"}
	sleeping := 0
	for h := 0; h < 24; h++ {
		if PhaseAt("Ann", l, h) == PhaseSleep {
			sleeping++
		}
	}
	if sleeping != d.SleepHours {
		t.Errorf("%d sleeping hours", sleeping)
	}
}

// A mark (an awake hop's lasting trait) is never rolled at birth and never
// inherited (ftl_travel_plan.md, stage 3).
func TestMarksNotRolledNorInherited(t *testing.T) {
	d := Get()
	if len(d.Marks()) == 0 {
		t.Fatal("no marks in the data")
	}
	rng := rand.New(rand.NewSource(3))
	for i := 0; i < 500; i++ {
		p := Roll(rng, "")
		for _, id := range p.Life.Traits {
			if Lasting(d.Trait(id).Group) {
				t.Fatalf("born with the mark %s", id)
			}
		}
	}
	var a, b components.LifeComponent
	for _, m := range d.Traits {
		if Lasting(m.Group) { // a hop's marks and, wounds stage 2, a wound's
			a.Traits = append(a.Traits, m.ID)
			b.Traits = append(b.Traits, m.ID)
		}
	}
	for n := uint32(0); n < 50; n++ {
		for _, id := range Inherit(&a, &b, n) {
			if Lasting(d.Trait(id).Group) {
				t.Fatalf("inherited the mark %s", id)
			}
		}
	}
}
