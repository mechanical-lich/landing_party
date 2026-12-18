package components

import "testing"

// Seeded, the IDs repeat from the same seed and differ between seeds, as
// the VM test guest needs; unseeded they stay random.
func TestSeedStableIDsRepeats(t *testing.T) {
	t.Cleanup(func() {
		stableIDMu.Lock()
		stableIDSrc = nil
		stableIDMu.Unlock()
	})
	run := func(seed uint64) []string {
		SeedStableIDs(seed)
		var ids []string
		for range 5 {
			ids = append(ids, NewStableID().ID)
		}
		return ids
	}
	a, b, c := run(1), run(1), run(2)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("seed 1 gave %v, then %v", a, b)
		}
	}
	if a[0] == c[0] {
		t.Errorf("seeds 1 and 2 both start %s", a[0])
	}
	stableIDMu.Lock()
	stableIDSrc = nil
	stableIDMu.Unlock()
	if x, y := NewStableID().ID, NewStableID().ID; x == y || x == a[0] {
		t.Errorf("unseeded IDs %s, %s repeat", x, y)
	}
}
