package takeapart

import "testing"

// The repository's data loads, with the plan's drafts.
func TestDataLoads(t *testing.T) {
	d, err := Load("../../data/take_apart.json")
	if err != nil {
		t.Fatal(err)
	}
	if d.OwnShare <= 0 || d.OwnShare > 1 || d.WorkShare <= 0 {
		t.Errorf("shares %+v", *d)
	}
	for _, m := range []map[string]float64{d.FoundFactor, d.StationFoundFactor} {
		prev := 2.0
		for _, k := range Conditions {
			f, ok := m[k]
			if !ok || f > 1 || f > prev {
				t.Errorf("found factor %s %v: each at most the one before, at most 1 (found never beats built)", k, f)
			}
			prev = f
		}
	}
	for _, k := range Conditions {
		if d.StationFoundFactor[k] > d.FoundFactor[k] {
			t.Errorf("a station's %s factor above a wreck's", k)
		}
	}
	if !d.LeastAt(3) || d.LeastAt(0) {
		t.Error("the least is a derelict fixture's only (decision 10)")
	}
}

// Text says a return as the hover does.
func TestText(t *testing.T) {
	if got := Text(map[string]int{"metal": 2, "machine_parts": 1}); got != "1 machine parts, 2 metal" {
		t.Errorf("%q", got)
	}
	if got := Text(nil); got != "nothing" {
		t.Errorf("%q", got)
	}
}
