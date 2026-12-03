package expedition

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/lives"
)

func load(t *testing.T) *Data {
	t.Helper()
	lives.Path = "../../data/lives.json"
	d, err := Load("../../data/expeditions.json")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// The data loads, checks, and names only jobs and traits the lives data
// has.
func TestDataChecks(t *testing.T) {
	d := load(t)
	ld, err := lives.Load("../../data/lives.json")
	if err != nil {
		t.Fatal(err)
	}
	check := func(who string, l lives.Lean) {
		for id := range l.Traits {
			if ld.Trait(id) == nil {
				t.Errorf("%s: trait %q", who, id)
			}
		}
		for id := range l.Jobs {
			if ld.Job(id) == nil {
				t.Errorf("%s: job %q", who, id)
			}
		}
		for s := range l.Stats {
			if s != "Str" && s != "Dex" && s != "Int" && s != "Con" {
				t.Errorf("%s: stat %q", who, s)
			}
		}
	}
	for _, v := range d.Vessels {
		check(v.ID, v.Lean)
		if v.Hold.Fuel <= 0 || v.Name == "" || v.Short == "" || v.Blurb == "" {
			t.Errorf("%s: %+v", v.ID, v)
		}
	}
	for _, m := range d.Missions {
		check(m.ID, m.Lean)
		if len(m.Past) == 0 || m.Premise == "" || m.Blurb == "" {
			t.Errorf("%s: no past, premise or blurb", m.ID)
		}
	}
	if len(d.Vessels) != 5 || len(d.Missions) != 5 {
		t.Errorf("%d vessels, %d missions", len(d.Vessels), len(d.Missions))
	}
}

// Random rolls from the seed: the same seed and picks give the same
// choices; a pick is kept; a pick on one row does not move another row's
// Random.
func TestResolve(t *testing.T) {
	d := load(t)
	a, b := d.Resolve(7, Picks{}), d.Resolve(7, Picks{})
	if a != b {
		t.Fatalf("seed 7 twice: %+v vs %+v", a, b)
	}
	if v := d.Vessel(a.Vessel); v == nil || a.Sleepers != v.Crew[a.Crew] {
		t.Fatalf("resolved %+v", a)
	}
	p := d.Resolve(7, Picks{Vessel: "transport"})
	if p.Vessel != "transport" || p.Mission != a.Mission || p.Crew != a.Crew {
		t.Fatalf("picked transport: %+v vs random %+v", p, a)
	}
	seen := map[string]bool{}
	for s := int64(1); s <= 60; s++ {
		ch := d.Resolve(s, Picks{})
		seen[ch.Vessel] = true
		seen[ch.Mission] = true
		seen[ch.Crew] = true
	}
	if len(seen) != len(d.Vessels)+len(d.Missions)+len(Sizes) {
		t.Errorf("60 seeds rolled only %d of the choices", len(seen))
	}
	if u := d.Resolve(7, Picks{Vessel: "nope", Crew: "huge"}); u.Vessel != a.Vessel || u.Crew != a.Crew {
		t.Errorf("unknown picks did not count as Random: %+v", u)
	}
}
