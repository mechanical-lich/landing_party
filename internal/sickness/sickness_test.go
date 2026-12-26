package sickness

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/wounds"
)

func TestMain(m *testing.M) {
	Path = "../../data/sickness.json"
	wounds.Path = "../../data/wounds.json"
	m.Run()
}

const (
	fever = "blood_fever"
	rad   = "radiation_sickness"
)

// load gives the test a copy of the repository's data, changed by f.
func load(t *testing.T, f func(*Data)) *Data {
	t.Helper()
	d, err := Load("../../data/sickness.json")
	if err != nil {
		t.Fatal(err)
	}
	if f != nil {
		f(d)
	}
	t.Cleanup(Set(d))
	return d
}

func sick(kind, severity string) *components.SicknessComponent {
	sc := &components.SicknessComponent{}
	Give(sc, kind, severity, "a test", 3)
	return sc
}

// always is a roll that every chance above 0 passes, never one none does.
func always(components.Sick, string) float64 { return 0 }
func never(components.Sick, string) float64  { return 1 }

// days runs n days of sc's turns and returns the health they took.
func days(sc *components.SicknessComponent, n float64, o StepOpts) int {
	took := 0
	for i := 0; i < int(n*float64(wounds.Get().TurnsPerDay)); i++ {
		r := Step(sc, o)
		took += r.Damage
	}
	return took
}

func TestSicknessDataChecks(t *testing.T) {
	d := load(t, nil)
	for i, s := range d.Severities {
		if s.ID != wounds.Get().Severities[i].ID {
			t.Errorf("severity %d is %s, the wounds' is %s", i, s.ID, wounds.Get().Severities[i].ID)
		}
	}
	for name, spoil := range map[string]func(*Data){
		"two severities": func(d *Data) { d.Severities = d.Severities[:2] },
		"no plain care":  func(d *Data) { d.Treatments = nil },
		"no medicine":    func(d *Data) { d.Medicine = "" },
		"no care with medicine": func(d *Data) {
			d.Treatments = map[string]Treatment{TreatPlain: d.Treatments[TreatPlain]}
		},
		"unknown from": func(d *Data) { d.Kinds = []Kind{{ID: "x", Name: "X", From: "luck", Days: 1}} },
		"no days":      func(d *Data) { d.Kinds = []Kind{{ID: "x", Name: "X", From: FromRadiation}} },
	} {
		bad := *d
		spoil(&bad)
		if bad.Check() == nil {
			t.Errorf("%s passed the check", name)
		}
	}
}

// A minor case left alone is over in its days, quicker in a bed, and is
// remembered; a serious one takes twice as long a step.
func TestSicknessEases(t *testing.T) {
	load(t, nil)
	sc := sick(rad, "minor")
	days(sc, 1.99, StepOpts{Roll: never})
	if len(sc.List) != 1 {
		t.Fatal("over before its two days")
	}
	days(sc, 0.02, StepOpts{Roll: never})
	if len(sc.List) != 0 || len(sc.Had) != 1 || sc.Had[0] != rad {
		t.Fatalf("after two days: %+v", sc)
	}
	sc = sick(rad, "serious")
	days(sc, 2.7, StepOpts{InBed: true, Roll: never}) // 2 / (0.5 * 1.5) = 2.67
	if sc.List[0].Severity != "minor" {
		t.Fatalf("serious in a bed: %+v", sc.List[0])
	}
}

// An untreated grave case takes 3 health a day; a Medic without medicine
// brings that to 1, and it eases under the care.
func TestSicknessPlainCareHalvesTheHarm(t *testing.T) {
	load(t, nil)
	if took := days(sick(rad, "grave"), 3, StepOpts{Roll: never}); took != 9 {
		t.Errorf("untreated: %d health in three days, want 9", took)
	}
	sc := sick(rad, "grave")
	if !Untreated(sc) || !sc.Down {
		t.Fatalf("a new grave case: %+v", sc)
	}
	Treat(sc, nil)
	if Untreated(sc) {
		t.Error("treated, and wants treating")
	}
	if took := days(sc, 1, StepOpts{Roll: never}); took != 1 {
		t.Errorf("treated: %d health in a day, want 1", took)
	}
	if !Untreated(sc) {
		t.Error("a treatment outlasted its day")
	}
	// The climb: a roll between half the chance and the whole of it.
	d := Get()
	at := func(components.Sick, string) float64 { return d.Kind(rad).Climb["serious"] * 0.75 }
	for _, treated := range []bool{false, true} {
		sc := sick(rad, "serious")
		if treated {
			Treat(sc, nil)
		}
		days(sc, 1, StepOpts{Roll: at})
		if climbed := sc.List[0].Severity == "grave"; climbed == treated {
			t.Errorf("treated %v: climbed %v", treated, climbed)
		}
	}
}

// A second dose is the same sickness, as bad as the worse of the two.
func TestSicknessOneOfAKind(t *testing.T) {
	load(t, nil)
	sc := sick(rad, "serious")
	if _, worse := Give(sc, rad, "minor", "again", 4); worse || len(sc.List) != 1 || sc.List[0].Severity != "serious" {
		t.Fatalf("a lesser dose: %+v", sc.List)
	}
	if _, worse := Give(sc, rad, "grave", "again", 4); !worse || len(sc.List) != 1 || !sc.Down {
		t.Fatalf("a worse dose: %+v", sc)
	}
}

// Blood fever runs by the wound: as bad as the infected wound and never less
// than serious, taking no health of its own, over when the infection clears.
func TestBloodFeverFollowsTheWound(t *testing.T) {
	load(t, nil)
	wc := &components.WoundsComponent{}
	w := wounds.Add(wc, "cut", "serious", "x", 1)
	w.Infected = true
	sc := sick(fever, "serious")
	if Untreated(sc) {
		t.Error("the fever wants a treatment of its own")
	}
	if took := days(sc, 5, StepOpts{Roll: always, Wounds: wc}); took != 0 || sc.List[0].Severity != "serious" {
		t.Fatalf("took %d, %+v", took, sc.List)
	}
	wc.List[0].Severity = "grave"
	Step(sc, StepOpts{Wounds: wc})
	if sc.List[0].Severity != "grave" || !sc.Down {
		t.Fatalf("a grave wound under it: %+v", sc)
	}
	if l := Line(sc.List[0], wc); !strings.HasSuffix(l, "untreated") {
		t.Errorf("line %q", l)
	}
	wounds.Treat(&wc.List[0], wounds.TreatMedkit)
	if l := Line(sc.List[0], wc); !strings.HasSuffix(l, "treated through the wound") {
		t.Errorf("line %q", l)
	}
	wc.List[0].Infected = false
	if r := Step(sc, StepOpts{Wounds: wc}); len(r.Over) != 1 || len(sc.List) != 0 || sc.Down {
		t.Fatalf("the infection cleared: %+v", sc)
	}
}

// With medicine a day neither gets worse nor takes health, whatever the rolls,
// and healing runs at 2. Each sickness takes one, and one that runs by a wound
// none; when there is no more, the rest go without.
func TestSicknessMedicine(t *testing.T) {
	d := load(t, nil)
	tpd := wounds.Get().TurnsPerDay
	one := func() bool { return true }
	for _, sev := range []string{"minor", "serious", "grave"} {
		sc := sick(rad, sev)
		turns := 0
		for ; len(sc.List) > 0 && sc.List[0].Severity == sev; turns++ {
			if turns > 10*tpd {
				t.Fatalf("%s: no better in ten days", sev)
			}
			if Untreated(sc) {
				Treat(sc, one)
			}
			if r := Step(sc, StepOpts{Roll: always, Turn: 5}); r.Damage > 0 || len(r.Worsened) > 0 {
				t.Fatalf("%s with medicine: %+v", sev, r)
			}
		}
		if want := int(d.Kind(rad).Days / 2 * float64(tpd)); turns != want {
			t.Errorf("%s eased in %d turns, want %d", sev, turns, want)
		}
	}

	left := 1
	take := func() bool { left--; return left >= 0 }
	restore := Set(&Data{Severities: d.Severities, Treatments: d.Treatments, Medicine: d.Medicine, MedicineCarry: d.MedicineCarry,
		Kinds: []Kind{{ID: "a", From: FromRadiation, Days: 1}, {ID: "b", From: FromRadiation, Days: 1}, {ID: "c", From: FromInfection}}})
	defer restore()
	sc := &components.SicknessComponent{List: []components.Sick{{Kind: "c", Severity: "serious"}, {Kind: "a", Severity: "minor"}, {Kind: "b", Severity: "minor"}}}
	Treat(sc, take)
	if got := []string{sc.List[0].Treatment, sc.List[1].Treatment, sc.List[2].Treatment}; got[0] != "" || got[1] != TreatMedicine || got[2] != TreatPlain {
		t.Errorf("one medicine between three: %q", got)
	}
	if left = 1; NeedsMedicine(sc) {
		t.Error("treated today, and wants medicine")
	}
	if Treat(sc, take); left != 1 {
		t.Error("a second treatment the same day took a medicine")
	}
}

// How long Radiation sickness runs and how often it kills, by the dose, with
// nobody to treat it and with a Medic, without medicine and with it, from half a
// day in. It always ends. The odds go to the log.
func TestRadiationSicknessOdds(t *testing.T) {
	load(t, nil)
	tpd := wounds.Get().TurnsPerDay
	died := map[string]float64{}
	for _, dose := range []struct {
		severity string
		health   int
	}{{"minor", 16}, {"serious", 13}, {"grave", 10}} {
		for _, care := range []string{"floor", "bed", "medic", "medicine"} {
			rng := rand.New(rand.NewSource(1))
			roll := func(components.Sick, string) float64 { return rng.Float64() }
			const trials = 1500
			dead, down, turns := 0, 0, 0
			for i := 0; i < trials; i++ {
				sc, health, wentDown := sick(rad, dose.severity), dose.health, false
				for n := 0; len(sc.List) > 0 && health > 0; n++ {
					if n > 100*tpd {
						t.Fatalf("%s, %s: still sick after 100 days", dose.severity, care)
					}
					if n >= tpd/2 && Untreated(sc) {
						switch care {
						case "medic":
							Treat(sc, nil)
						case "medicine":
							Treat(sc, func() bool { return true })
						}
					}
					wentDown = wentDown || sc.Down
					health -= Step(sc, StepOpts{InBed: care != "floor", Roll: roll}).Damage
					turns++
				}
				if health <= 0 {
					dead++
				}
				if wentDown {
					down++
				}
			}
			p := float64(dead) / trials
			died[dose.severity+" "+care] = p
			t.Logf("%-7s %-8s: %4.1f days, down %3.0f%%, died %3.0f%%", dose.severity, care,
				float64(turns)/trials/float64(tpd), 100*float64(down)/trials, 100*p)
		}
	}
	if p := died["grave floor"]; p < 0.5 || p > 0.7 {
		t.Errorf("an untreated grave case kills %.2f, the design note says about 0.6", p)
	}
	for k, p := range died {
		if strings.HasSuffix(k, "medic") && p > 0.05 {
			t.Errorf("%s: died %.2f under a Medic's care", k, p)
		}
		if strings.HasSuffix(k, "medicine") && p > 0 {
			t.Errorf("%s: died %.2f with medicine from half a day in", k, p)
		}
	}
}
