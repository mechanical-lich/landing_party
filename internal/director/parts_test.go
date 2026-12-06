package director

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/factory"
)

// partsSite is a colony site with a workbench standing and the parts and
// defences rungs only (materials stage 4).
func partsSite(t *testing.T, stock map[string]int) (*Site, *fakeOrders) {
	t.Helper()
	s, o := testSite(t, 2, stock)
	colonyRungs(s, "parts", "defences")
	wb, err := factory.Create("basic_workbench", 22, 22, 0)
	if err != nil {
		t.Fatal(err)
	}
	s.Level.AddEntity(wb)
	return s, o
}

// Materials stage 4: the gun bench costs machine parts, so the colony has
// them made at the workbench before it can order the bench.
func TestDirectorMakesPartsForTheGunBench(t *testing.T) {
	s, o := partsSite(t, map[string]int{"metal": 20, "crystal": 10})
	New(1).Plan(s, 0)
	if logHas(o, "craft:make_machine_parts") != 1 {
		t.Errorf("no machine parts made for the gun bench: %v", o.log)
	}
	if logHas(o, "build:gun_bench") != 0 {
		t.Errorf("a gun bench ordered with no parts to pay for it: %v", o.log)
	}
}

// With the parts in stock the bench is ordered and no more are made.
func TestDirectorBuildsTheGunBenchOfParts(t *testing.T) {
	s, o := partsSite(t, map[string]int{"metal": 20, "crystal": 10, "machine_parts": 2})
	New(1).Plan(s, 0)
	if logHas(o, "build:gun_bench") != 1 || logHas(o, "craft:make_machine_parts") != 0 {
		t.Errorf("want the gun bench and no parts made: %v", o.log)
	}
}

// Once the gun bench stands (or is ordered) the rung makes no more parts,
// though the stock is empty: nothing else the colony builds asks for them.
func TestDirectorPartsUntilTheGunBench(t *testing.T) {
	s, o := partsSite(t, map[string]int{"metal": 20, "crystal": 10})
	gb, err := factory.Create("gun_bench", 18, 22, 0)
	if err != nil {
		t.Fatal(err)
	}
	s.Level.AddEntity(gb)
	New(1).Plan(s, 0)
	if logHas(o, "craft:make_machine_parts") != 0 {
		t.Errorf("parts made with the gun bench standing: %v", o.log)
	}
	s2, o2 := partsSite(t, map[string]int{"metal": 20, "crystal": 10})
	if !o2.Build("gun_bench", 18, 22, 0) {
		t.Fatal("no build order")
	}
	o2.log = nil
	New(1).Plan(s2, 0)
	if logHas(o2, "craft:make_machine_parts") != 0 {
		t.Errorf("parts made with the gun bench ordered: %v", o2.log)
	}
}
