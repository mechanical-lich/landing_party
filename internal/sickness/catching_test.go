package sickness

import (
	"math"
	"math/rand"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/wounds"
)

const (
	landing = "landing_fever"
	spores  = "spore_lung"
)

func TestCatchingDataChecks(t *testing.T) {
	load(t, nil)
	for name, spoil := range map[string]func(*Data){
		"a world of a kind not from air": func(d *Data) { d.Worlds = map[string]Source{"alien": {Kind: rad, Chance: 1}} },
		"a chance over one":              func(d *Data) { d.Worlds = map[string]Source{"alien": {Kind: spores, Chance: 2}} },
		"a story of no kind":             func(d *Data) { d.Stories = map[string]string{"toxic_bloom": "x"} },
		"a burst of no kind":             func(d *Data) { d.Bursts = map[string]Source{"spore_pod": {Kind: "x"}} },
		"certain air":                    func(d *Data) { d.AirChance = 1 },
	} {
		bad := *Get()
		spoil(&bad)
		if bad.Check() == nil {
			t.Errorf("%s passed the check", name)
		}
	}
}

// The seed decides, at the map type's chance, and always the same way; the
// story settles it, on those map types only.
func TestWorldAir(t *testing.T) {
	d := load(t, nil)
	for id, w := range d.Worlds {
		n := 0
		const sites = 20000
		for seed := int64(0); seed < sites; seed++ {
			got := WorldAir(id, "", seed)
			if got != WorldAir(id, "", seed) {
				t.Fatal("the same site twice, two answers")
			}
			if got != "" {
				n++
				if got != w.Kind {
					t.Fatalf("%s: %s, want %s", id, got, w.Kind)
				}
			}
			if WorldAir(id, "toxic_bloom", seed) != spores {
				t.Fatalf("%s with the bloom: no Spore lung", id)
			}
		}
		if p := float64(n) / sites; math.Abs(p-w.Chance) > 0.015 {
			t.Errorf("%s: %.3f of sites, want %.2f", id, p, w.Chance)
		}
	}
	for _, id := range []string{"desert_planet", "frozen_planet", "moon", "asteroid", "abandoned_station", "tutorial", ""} {
		if WorldAir(id, "toxic_bloom", 1) != "" {
			t.Errorf("%q is sick", id)
		}
	}
}

// Landing fever shows half a day after it is caught; it passes on, and is
// caught again, only as the note says.
func TestCatchThenShow(t *testing.T) {
	load(t, nil)
	sc := &components.SicknessComponent{}
	if !CanCatch(nil, landing) || !CanCatch(sc, landing) || CanCatch(sc, "x") {
		t.Fatal("who can catch it")
	}
	Catch(sc, components.Caught{Kind: landing})
	if CanCatch(sc, landing) || !CanCatch(sc, spores) || len(Passing(sc)) != 0 {
		t.Fatal("caught, not showing")
	}
	turns := 0
	var out []components.Caught
	for ; len(out) == 0; turns++ {
		out = Showing(sc)
	}
	if turns != wounds.Get().TurnsPerDay/2 || len(sc.Caught) != 0 {
		t.Fatalf("shows after %d turns", turns)
	}
	Give(sc, landing, "minor", "x", 1)
	Give(sc, spores, "minor", "x", 1)
	if p := Passing(sc); len(p) != 1 || p[0] != landing || CanCatch(sc, landing) {
		t.Fatalf("passing %v", p)
	}
	days(sc, 3.01, StepOpts{Roll: never})
	if len(sc.List) != 0 || CanCatch(sc, landing) || CanCatch(sc, spores) {
		t.Fatalf("over it: %+v", sc)
	}
	sc.Had = append(sc.Had, rad)
	if !CanCatch(sc, rad) {
		t.Error("Radiation sickness comes only once")
	}
}

// Spore lung never turns grave, tires sooner, and a case that was serious
// leaves weak lungs when it is over, but not on someone ever treated for it.
func TestSporeLung(t *testing.T) {
	d := load(t, nil)
	if TireMult(nil) != 1 || TireMult(sick(rad, "minor")) != 1 || TireMult(sick(spores, "minor")) != d.Kind(spores).Tires {
		t.Error("tiring")
	}
	sc := sick(spores, "serious")
	days(sc, 5, StepOpts{Roll: always, Turn: 5})
	if sc.List[0].Severity != "serious" {
		t.Fatalf("serious climbed or eased early: %+v", sc.List[0])
	}
	for _, treated := range []bool{false, true} {
		sc, marks := sick(spores, "serious"), 0
		if treated {
			Treat(sc, nil)
		}
		onlyMark := func(_ components.Sick, what string) float64 {
			return map[bool]float64{true: 0, false: 1}[what == "mark"]
		}
		for len(sc.List) > 0 {
			marks += len(Step(sc, StepOpts{Roll: onlyMark}).Marks)
		}
		if want := map[bool]int{false: 1, true: 0}[treated]; marks != want {
			t.Errorf("treated %v: %d marks, want %d", treated, marks, want)
		}
	}
}

// How the two world sicknesses run from the day they show, on someone of 20
// health, with the care the design note's table has. The odds go to the log.
func TestWorldSicknessOdds(t *testing.T) {
	load(t, nil)
	tpd := wounds.Get().TurnsPerDay
	died := map[string]float64{}
	for _, kind := range []string{landing, spores} {
		for _, care := range []string{"floor", "bed", "medic", "medicine"} {
			rng := rand.New(rand.NewSource(1))
			roll := func(components.Sick, string) float64 { return rng.Float64() }
			const trials = 1500
			dead, down, serious, marks, turns := 0, 0, 0, 0, 0
			for i := 0; i < trials; i++ {
				sc, health, wasDown, wasSerious := sick(kind, "minor"), 20, false, false
				for n := 0; len(sc.List) > 0 && health > 0; n++ {
					if n > 200*tpd {
						t.Fatalf("%s, %s: still sick after 200 days", kind, care)
					}
					if n >= tpd && Untreated(sc) {
						switch care {
						case "medic":
							Treat(sc, nil)
						case "medicine":
							Treat(sc, func() bool { return true })
						}
					}
					r := Step(sc, StepOpts{InBed: care != "floor", Roll: roll})
					health -= r.Damage
					marks += len(r.Marks)
					wasDown = wasDown || sc.Down
					wasSerious = wasSerious || WantsBed(sc)
					turns++
				}
				if health <= 0 {
					dead++
				}
				if wasDown {
					down++
				}
				if wasSerious {
					serious++
				}
			}
			pc := func(n int) float64 { return 100 * float64(n) / trials }
			died[kind+" "+care] = pc(dead)
			t.Logf("%-13s %-8s: %4.1f days, serious %3.0f%%, grave %3.0f%%, died %3.0f%%, marked %3.1f%%", kind, care,
				float64(turns)/trials/float64(tpd), pc(serious), pc(down), pc(dead), pc(marks))
		}
	}
	if p := died[landing+" floor"]; p < 14 || p > 28 {
		t.Errorf("Landing fever left alone kills %.0f%%, the design note says 21%%", p)
	}
	for _, k := range []string{landing + " medic", landing + " medicine", spores + " floor"} {
		if died[k] > 1 {
			t.Errorf("%s: died %.0f%%", k, died[k])
		}
	}
}
