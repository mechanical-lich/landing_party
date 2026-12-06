package wounds

import (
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

	// A grave wound does not worsen in stage 1 (infection and death are
	// stage 2): it holds, and heals slowly.
	wc = &components.WoundsComponent{}
	Add(wc, "burn", "grave", "x", 1)
	for turn := 0; turn < 3*d.TurnsPerDay; turn++ {
		if res := Step(wc, StepOpts{Roll: always}); len(res.Worsened) > 0 {
			t.Fatal("a grave wound worsened")
		}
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
