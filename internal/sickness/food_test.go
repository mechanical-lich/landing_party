package sickness

import (
	"math/rand"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/wounds"
)

const gut = "gut_rot"

func TestFoodDataChecks(t *testing.T) {
	load(t, nil)
	for name, spoil := range map[string]func(*Data){
		"a raw food of a kind from air": func(d *Data) { d.Raw = map[string]Source{"algae": {Kind: spores}} },
		"no fed turns":                  func(d *Data) { d.Underfed.FedTurns = 0 },
		"steps out of order": func(d *Data) {
			d.Underfed.Steps = []UnderfedStage{{Name: "a", Days: 1, Work: 1}, {Name: "b", Days: 0.5, Work: 1}}
		},
		"a count short of the last step": func(d *Data) { d.Underfed.Most = 0.7 },
	} {
		bad := *Get()
		spoil(&bad)
		if bad.Check() == nil {
			t.Errorf("%s passed the check", name)
		}
	}
}

// Gut rot gets no medicine while minor, and is treated without; serious, it
// does. It never turns grave, does not pass on, and can come again.
func TestGutRotCare(t *testing.T) {
	load(t, nil)
	for sev, want := range map[string]string{"minor": TreatPlain, "serious": TreatMedicine} {
		sc := sick(gut, sev)
		if !Untreated(sc) || NeedsMedicine(sc) != (want == TreatMedicine) {
			t.Errorf("%s: untreated %v, needs medicine %v", sev, Untreated(sc), NeedsMedicine(sc))
		}
		Treat(sc, func() bool { return true })
		if got := sc.List[0].Treatment; got != want {
			t.Errorf("%s treated %q, want %q", sev, got, want)
		}
	}
	for _, kind := range []string{landing, spores, rad} {
		if !NeedsMedicine(sick(kind, "minor")) {
			t.Errorf("a minor %s no longer takes medicine", kind)
		}
	}
	sc := sick(gut, "serious")
	days(sc, 1, StepOpts{Roll: always, Turn: 5})
	if sc.List[0].Severity != "serious" || len(Passing(sc)) != 0 {
		t.Errorf("serious: %+v", sc.List[0])
	}
	sc.List, sc.Had = nil, []string{gut}
	if !CanCatch(sc, gut) {
		t.Error("only once")
	}
}

// It passes by itself in about two days, and kills nobody.
func TestGutRotPasses(t *testing.T) {
	load(t, nil)
	rng := rand.New(rand.NewSource(1))
	turns, serious := 0, 0
	const trials = 2000
	for i := 0; i < trials; i++ {
		sc, bad := sick(gut, "minor"), false
		for len(sc.List) > 0 {
			if r := Step(sc, StepOpts{Roll: func(components.Sick, string) float64 { return rng.Float64() }}); r.Damage > 0 {
				t.Fatal("it takes health")
			}
			bad = bad || WantsBed(sc)
			turns++
		}
		if bad {
			serious++
		}
	}
	d := float64(turns) / trials / float64(wounds.Get().TurnsPerDay)
	t.Logf("%.1f days, serious %.0f%%", d, 100*float64(serious)/trials)
	if d < 1.7 || d > 2.3 {
		t.Errorf("%.1f days, the design note says about two", d)
	}
}

// person is a colonist's hunger, by the blueprint's numbers.
func person() *components.NeedsComponent {
	return &components.NeedsComponent{MaxHunger: 100, HungerThreshold: 70, StarveThreshold: 90, HungerRate: 20}
}

// Someone sick with Gut rot gets hungry half again as fast.
func TestGutRotHungers(t *testing.T) {
	load(t, nil)
	points := func(sc *components.SicknessComponent) float64 {
		nc, n := person(), 0
		for i := 0; i < 10000; i++ {
			if nc.TickHungerBy(HungerMult(sc)) {
				n++
			}
		}
		return float64(n)
	}
	if got := points(sick(gut, "minor")) / points(nil); got < 1.45 || got > 1.55 {
		t.Errorf("%.2f times as fast", got)
	}
	if points(sick(rad, "minor")) != points(nil) {
		t.Error("Radiation sickness makes them hungry")
	}
}

// Hungry turns add up and fed ones pay them off, four to one; the count stops.
func TestUnderfedCount(t *testing.T) {
	d := load(t, nil)
	day := wounds.Get().TurnsPerDay
	nc := person()
	at := func(n int, want string) {
		t.Helper()
		if got := UnderfedNote(nc); nc.Unfed != n || got != want {
			t.Errorf("count %d %q, want %d %q", nc.Unfed, got, n, want)
		}
	}
	run := func(turns, hunger int) {
		for nc.Hunger = hunger; turns > 0; turns-- {
			CountUnfed(nc)
		}
	}
	run(100, 70)
	at(0, "") // not yet hungry
	run(day/2-1, 80)
	at(day/2-1, "")
	run(1, 80)
	at(day/2, ", underfed")
	if got := HungerWords(nc, "hungry"); got != " (hungry), underfed" {
		t.Errorf("hungry: %q", got)
	}
	nc.Hunger = 40
	if got := HungerWords(nc, "fed"); got != ", underfed" {
		t.Errorf("fed: %q", got)
	}
	run(day/2, 80)
	at(day, ", badly underfed")
	run(5*day, 80)
	at(int(d.Underfed.Most*float64(day)), ", badly underfed")
	run(2*day, 40)
	at(day, ", badly underfed")
	run(4, 40)
	at(day-1, ", underfed")
	run(2*day, 40)
	at(day/2-1, "")
	if HungerWords(nc, "fed") != " (fed)" || HungerWords(person(), "fed") != " (fed)" {
		t.Error("the fed read otherwise")
	}
}

// The note's two lives: a crew that eats within a quarter of a day of getting
// hungry is never underfed; one that eats one raw algae each time it is about to
// starve is, in about a day and a half, and badly in about two and a half.
func TestUnderfedLives(t *testing.T) {
	load(t, nil)
	day := wounds.Get().TurnsPerDay
	live := func(eatAt, amount, days int) (first, badly float64, most int) {
		nc := person()
		for i := 1; i <= days*day; i++ {
			if nc.TickHunger() {
				nc.Hunger++
			}
			if nc.Hunger >= eatAt {
				nc.Eat(amount)
			}
			CountUnfed(nc)
			most = max(most, nc.Unfed)
			if s := UnderfedStep(nc); s != nil && first == 0 {
				first = float64(i) / float64(day)
			} else if s != nil && s.NoRest && badly == 0 {
				badly = float64(i) / float64(day)
			}
		}
		return
	}
	for _, meal := range []int{40, 30, 20} { // rations and meals, raw algae, a protein bar
		if first, _, most := live(75, meal, 20); first != 0 {
			t.Errorf("meals of %d when hungry: underfed on day %.1f (count %d)", meal, first, most)
		}
	}
	first, badly, _ := live(90, 30, 5)
	t.Logf("a raw algae at the last moment: underfed after %.1f days, badly after %.1f", first, badly)
	if first < 1.3 || first > 1.8 || badly < 2.2 || badly > 2.8 {
		t.Errorf("underfed after %.1f days, badly after %.1f; the design note says 1.5 and 2.5", first, badly)
	}
}
