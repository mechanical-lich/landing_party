package wounds

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
)

func TestMain(m *testing.M) {
	Path = "../../data/wounds.json"
	m.Run()
}

// load points the package at the repository's data for one test.
func load(t *testing.T) *Data {
	t.Helper()
	d, err := Load("../../data/wounds.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(Set(d))
	return d
}

func TestDataChecks(t *testing.T) {
	d := load(t)
	if !Takes("colonist") || Takes("xeno_stage2") || Takes("hauler_robot") {
		t.Fatalf("bodies: colonist only, got %v", d.Bodies)
	}
	bad := *d
	bad.Severities = bad.Severities[:2]
	if bad.Check() == nil {
		t.Fatal("two severities passed the check")
	}
}

func TestSeverityByShare(t *testing.T) {
	load(t)
	for _, c := range []struct {
		dmg  int
		want string
	}{{1, ""}, {3, ""}, {4, "minor"}, {6, "minor"}, {7, "serious"}, {9, "serious"}, {10, "grave"}, {18, "grave"}} {
		if got := SeverityFor(c.dmg, 20); got != c.want {
			t.Errorf("%d of 20: %q, want %q", c.dmg, got, c.want)
		}
	}
}

func TestKindByDamage(t *testing.T) {
	load(t)
	for dt, want := range map[string]string{"energy": "burn", "fire": "burn", "ballistic": "cut", "physical": "cut",
		"explosive": "break", "bludgeoning": "cut", "unknown_type": "cut"} {
		if got := KindFor(dt, false); got != want {
			t.Errorf("%s: %s, want %s", dt, got, want)
		}
	}
	if KindFor("bludgeoning", true) != "break" {
		t.Error("bare hands should leave a break")
	}
}

func TestSlowingByKind(t *testing.T) {
	load(t)
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "serious", "x", 1)
	if WorkMult(wc) != 0.75 || WalkMult(wc) != 1 || CarryMult(wc) != 1 {
		t.Fatalf("a serious cut: work %v walk %v carry %v", WorkMult(wc), WalkMult(wc), CarryMult(wc))
	}
	Add(wc, "break", "minor", "x", 1)
	if WalkMult(wc) != 0.9 || CarryMult(wc) != 0.9 || WorkMult(wc) != 0.75 {
		t.Fatalf("plus a minor break: work %v walk %v carry %v", WorkMult(wc), WalkMult(wc), CarryMult(wc))
	}
	Add(wc, "burn", "serious", "x", 1)
	Add(wc, "cut", "serious", "x", 1)
	Add(wc, "cut", "grave", "x", 1)
	if WorkMult(wc) != Get().MinMult {
		t.Fatalf("many work wounds floor at min_mult, got %v", WorkMult(wc))
	}
	if MoodValue(wc) != Get().MoodFloor {
		t.Fatalf("mood floors at %d, got %d", Get().MoodFloor, MoodValue(wc))
	}
}

func TestGraveDownsAndHealsUp(t *testing.T) {
	d := load(t)
	wc := &components.WoundsComponent{}
	Add(wc, "break", "grave", "a yeti", 3)
	if !wc.Down {
		t.Fatal("a grave wound puts a person down")
	}
	// Treated with a medkit, in a bed, every day: it steps down to serious.
	up := false
	for turn := 0; turn < 20*d.TurnsPerDay && !up; turn++ {
		if !wc.List[0].Treated() {
			Treat(&wc.List[0], TreatMedkit)
		}
		res := Step(wc, StepOpts{InBed: true, Roll: func() float64 { return 1 }})
		up = res.Up
	}
	if !up || wc.Down || wc.List[0].Severity != "serious" {
		t.Fatalf("not up: down %v, %+v", wc.Down, wc.List)
	}
	days := float64(wc.List[0].Age) / float64(d.TurnsPerDay)
	want := d.Severities[2].Days / (d.Rates[TreatMedkit] * d.Rates["bed"])
	if days < want-0.05 || days > want+0.05 {
		t.Fatalf("up after %.2f days, want about %.2f", days, want)
	}
}

func TestMinorHealsUntreated(t *testing.T) {
	d := load(t)
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "minor", "x", 1)
	healed := 0
	for turn := 0; turn < 10*d.TurnsPerDay && len(wc.List) > 0; turn++ {
		healed = turn + 1
		Step(wc, StepOpts{Roll: func() float64 { return 0 }})
	}
	if len(wc.List) != 0 {
		t.Fatal("a minor wound never healed by itself")
	}
	if want := int(d.Severities[0].Days) * d.TurnsPerDay; healed < want-1 || healed > want+1 {
		t.Fatalf("healed after %d turns, want %d", healed, want)
	}
}

func TestUntreatedSeriousWorsensTreatedDoesNot(t *testing.T) {
	d := load(t)
	always := func() float64 { return 0 }
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "serious", "x", 1)
	var worse bool
	for turn := 0; turn < d.TurnsPerDay; turn++ {
		res := Step(wc, StepOpts{Roll: always})
		worse = worse || len(res.Worsened) > 0
	}
	if !worse || wc.List[0].Severity != "grave" || !wc.Down || !wc.List[0].Worsened {
		t.Fatalf("an untreated serious wound did not worsen on a sure roll: %+v", wc.List)
	}
	if !strings.Contains(Line(wc.List[0]), "(worse)") {
		t.Fatalf("the line does not say it worsened: %s", Line(wc.List[0]))
	}

	wc = &components.WoundsComponent{}
	Add(wc, "cut", "serious", "x", 1)
	for turn := 0; turn < 5*d.TurnsPerDay && len(wc.List) > 0; turn++ { // it may heal first (2 days)
		if !wc.List[0].Treated() {
			Treat(&wc.List[0], TreatPlain)
		}
		if res := Step(wc, StepOpts{Roll: always}); len(res.Worsened) > 0 {
			t.Fatal("a treated wound worsened")
		}
	}

	// A grave wound has no worse severity to step to; untreated, it turns
	// infected instead (stage 2).
	wc = &components.WoundsComponent{}
	Add(wc, "burn", "grave", "x", 1)
	for turn := 0; turn < 3*d.TurnsPerDay; turn++ {
		if res := Step(wc, StepOpts{Roll: always}); len(res.Worsened) > 0 {
			t.Fatal("a grave wound worsened")
		}
	}
	if !wc.List[0].Infected {
		t.Fatalf("an untreated grave wound did not turn infected on a sure roll: %+v", wc.List[0])
	}
}

func TestTreatmentLastsADay(t *testing.T) {
	d := load(t)
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "serious", "x", 1)
	Treat(&wc.List[0], TreatMedkit)
	for turn := 0; turn < d.TurnsPerDay-1; turn++ {
		Step(wc, StepOpts{})
	}
	if !wc.List[0].Treated() || Untreated(wc) {
		t.Fatal("a treatment ended before the day")
	}
	Step(wc, StepOpts{})
	if wc.List[0].Treated() || !Untreated(wc) || wc.List[0].Treatment != "" {
		t.Fatalf("a treatment outlasted its day: %+v", wc.List[0])
	}
}

func TestLinesWorstFirst(t *testing.T) {
	load(t)
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "minor", "Asha", 12)
	Add(wc, "burn", "grave", "a grey", 14)
	Treat(&wc.List[1], TreatMedkit)
	lines := Lines(wc)
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "Down") ||
		lines[1] != "Burn, grave: a grey, star date 14, treated with a medkit" ||
		lines[2] != "Cut, minor: Asha, star date 12, untreated" {
		t.Fatalf("lines: %q", lines)
	}
}

// Stage 2: infection, marks, the odds of an untreated day.

// rolls returns draws from a fixed list, then 1 (never under a chance).
func rolls(vals ...float64) func() float64 {
	return func() float64 {
		if len(vals) == 0 {
			return 1
		}
		v := vals[0]
		vals = vals[1:]
		return v
	}
}

// An untreated serious wound turns infected on its day's roll; an infected
// wound does not heal, takes health each untreated day and names itself.
func TestUntreatedSeriousTurnsInfected(t *testing.T) {
	d := load(t)
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "serious", "a stalker", 1)
	// The day's rolls: worsen (no), infect (yes).
	var res StepResult
	for turn := 0; turn < d.TurnsPerDay; turn++ {
		r := Step(wc, StepOpts{Roll: rolls(0.99, 0.0)})
		if len(r.Infected) > 0 {
			res = r
		}
	}
	w := wc.List[0]
	if len(res.Infected) != 1 || !w.Infected || !w.WasInfected || w.Severity != "serious" || !Infected(wc) {
		t.Fatalf("not infected: %+v", w)
	}
	if !strings.Contains(Line(w), "infected") || Named(w) != "an infected cut" {
		t.Fatalf("line %q, named %q", Line(w), Named(w))
	}
	heal := w.Heal
	// An untreated day of the infection (the roll to clear fails): damage,
	// no healing.
	var dmg int
	for turn := 0; turn < d.TurnsPerDay; turn++ {
		r := Step(wc, StepOpts{InBed: true, Roll: rolls(0.99, 0.99)})
		dmg += r.Damage
		if r.Damage > 0 && (r.Killer == nil || !r.Killer.Infected) {
			t.Fatal("the damage names no infected wound")
		}
	}
	if dmg != d.Infection.Damage || wc.List[0].Heal != heal || !wc.List[0].Infected {
		t.Fatalf("a day infected: damage %d (want %d), heal %v to %v", dmg, d.Infection.Damage, heal, wc.List[0].Heal)
	}
	if MoodValue(wc) != d.Severities[1].Mood+d.Infection.Mood {
		t.Fatalf("hurt mood %d, want the severity's and the infection's", MoodValue(wc))
	}
}

// Treatment stops the turning: a treated serious wound neither worsens nor
// turns infected on sure rolls, and a treated infection takes no health
// and clears in its cure days at the treatment's rate.
func TestTreatmentStopsTurningAndCures(t *testing.T) {
	d := load(t)
	always := func() float64 { return 0 }
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "serious", "x", 1)
	for turn := 0; turn < 3*d.TurnsPerDay && len(wc.List) > 0; turn++ {
		if !wc.List[0].Treated() {
			Treat(&wc.List[0], TreatMedkit)
		}
		if r := Step(wc, StepOpts{Roll: always}); len(r.Worsened)+len(r.Infected) > 0 || r.Damage > 0 {
			t.Fatalf("a treated wound turned: %+v", r)
		}
	}
	wc = &components.WoundsComponent{}
	Add(wc, "burn", "grave", "x", 1)
	wc.List[0].Infected, wc.List[0].WasInfected = true, true
	cleared := -1
	for turn := 0; turn < 3*d.TurnsPerDay && cleared < 0; turn++ {
		if !wc.List[0].Treated() {
			Treat(&wc.List[0], TreatMedkit)
		}
		r := Step(wc, StepOpts{InBed: true, Roll: always})
		if r.Damage > 0 {
			t.Fatal("a treated infection took health")
		}
		if len(r.Cleared) > 0 {
			cleared = turn + 1
		}
	}
	want := d.Infection.CureDays / (d.Rates[TreatMedkit] * d.Rates["bed"]) * float64(d.TurnsPerDay)
	if cleared < 0 || float64(cleared) < want-2 || float64(cleared) > want+2 || wc.List[0].Infected {
		t.Fatalf("cleared after %d turns, want about %.0f", cleared, want)
	}
	if wc.List[0].Care != TreatMedkit {
		t.Fatalf("care %q, want medkit", wc.List[0].Care)
	}
}

// Hunger, tiredness and age each raise the odds of an untreated day.
func TestTurnMult(t *testing.T) {
	d := load(t)
	tu := d.Turning
	if m := TurnMult(false, 0, 100, 30); m != 1 {
		t.Fatalf("a fed, rested young person: %v", m)
	}
	if m := TurnMult(true, 0, 100, 30); m != tu.Hungry {
		t.Fatalf("hungry: %v", m)
	}
	if m := TurnMult(false, int(tu.TiredAt*100), 100, 30); m != tu.Tired {
		t.Fatalf("tired: %v", m)
	}
	if m := TurnMult(true, 100, 100, tu.OldAge); m != tu.Hungry*tu.Tired*tu.Old {
		t.Fatalf("hungry, tired and old: %v", m)
	}
	// The multiplier moves the roll: a chance of 0.05 at x1.5 is under 0.07.
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "serious", "x", 1)
	infected := false
	for turn := 0; turn < d.TurnsPerDay; turn++ {
		r := Step(wc, StepOpts{Roll: rolls(0.99, 0.07), Turn: 1.5})
		infected = infected || len(r.Infected) > 0
	}
	if !infected {
		t.Fatal("x1.5 did not raise the infect chance past 0.07")
	}
}

// A mark's chance: by the worst severity reached, more when it was
// infected, less with good care; none for a minor wound.
func TestMarkChance(t *testing.T) {
	d := load(t)
	ch, care := d.Marks.Chance, d.Marks.Care
	w := components.Wound{Kind: "cut", Severity: "minor", Peak: "minor"}
	if MarkChance(w) != 0 {
		t.Fatal("a minor wound left a mark")
	}
	w.Peak = "grave"
	if got := MarkChance(w); got != ch["grave"]*care[CareNone] {
		t.Fatalf("an untreated grave wound: %v", got)
	}
	w.WasInfected = true
	untreated := MarkChance(w)
	if untreated != (ch["grave"]+ch["infected"])*care[CareNone] {
		t.Fatalf("infected: %v", untreated)
	}
	Treat(&w, TreatPlain)
	Treat(&w, TreatMedkit)
	Treat(&w, TreatSelf) // the best care is kept
	if w.Care != TreatMedkit || MarkChance(w) >= untreated {
		t.Fatalf("care %q: %v not below %v", w.Care, MarkChance(w), untreated)
	}
	// A worsened wound keeps its peak.
	wc := &components.WoundsComponent{}
	Add(wc, "cut", "serious", "x", 1)
	for turn := 0; turn < d.TurnsPerDay; turn++ {
		Step(wc, StepOpts{Roll: rolls(0.0, 0.99)})
	}
	if wc.List[0].Severity != "grave" || wc.List[0].Peak != "grave" {
		t.Fatalf("worsened: %+v", wc.List[0])
	}
}

func TestPickMark(t *testing.T) {
	load(t)
	none := func(string) bool { return false }
	seen := map[string]bool{}
	for r := 0.0; r < 1; r += 0.01 {
		seen[PickMark("break", none, r)] = true
	}
	if !seen["limp"] || !seen["scar"] || len(seen) != 2 {
		t.Fatalf("a break's marks: %v", seen)
	}
	if got := PickMark("break", func(id string) bool { return id == "limp" }, 0); got != "scar" {
		t.Fatalf("with a limp already: %q", got)
	}
	if got := PickMark("break", func(string) bool { return true }, 0.5); got != "" {
		t.Fatalf("with every mark: %q", got)
	}
}

// With no Medic, an untreated grave wound always ends one way or the
// other: healed, or dead of its infection. Never down for ever. The log
// gives the odds for the as-built (go test -v -run NoMedic).
func TestNoMedicResolves(t *testing.T) {
	d := load(t)
	rng := rand.New(rand.NewSource(1))
	for _, c := range []struct {
		name  string
		inBed bool
	}{{"on the floor", false}, {"in a bed", true}} {
		const trials = 2000
		died, infected := 0, 0
		var days float64
		for i := 0; i < trials; i++ {
			wc := &components.WoundsComponent{}
			Add(wc, "cut", "grave", "x", 1)
			health := 10 // a grave hit took half a colonist's 20
			turns := 0
			for ; len(wc.List) > 0 && wc.List[0].Severity == "grave" && health > 0; turns++ {
				if turns > 200*d.TurnsPerDay {
					t.Fatalf("%s: still down after 200 days: %+v", c.name, wc.List[0])
				}
				if c.inBed && !wc.List[0].Infected {
					health = 20 // a bed's sleep gives it back while not infected
				}
				r := Step(wc, StepOpts{InBed: c.inBed, Roll: rng.Float64})
				health -= r.Damage
			}
			if len(wc.List) > 0 && wc.List[0].WasInfected {
				infected++
			}
			if health <= 0 {
				died++
			}
			days += float64(turns) / float64(d.TurnsPerDay)
		}
		t.Logf("untreated grave wound %s: %.0f%% infected, %.0f%% died, %.1f days down on average",
			c.name, 100*float64(infected)/trials, 100*float64(died)/trials, days/trials)
	}
}
