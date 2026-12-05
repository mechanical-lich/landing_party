package director

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
)

// colonyRungs narrows s's table to the colony's rungs by id.
func colonyRungs(s *Site, ids ...string) {
	ds := *s.Doctrine
	dir := *ds.Director
	dir.Priorities = nil
	for _, p := range s.Doctrine.Director.Priorities {
		for _, id := range ids {
			if p.ID == id {
				dir.Priorities = append(dir.Priorities, p)
			}
		}
	}
	ds.Director = &dir
	s.Doctrine = &ds
}

// Materials stage 3: the settlement director learns the chain. Once its lab
// stands (not before: the two builds would share the labourers) it builds a
// smelter of stone, then smelts ore to keep metal in stock.
func TestDirectorSmeltsAfterTheLab(t *testing.T) {
	s, o := testSite(t, 2, map[string]int{"metal_ore": 10, "stone": 10})
	colonyRungs(s, "smelter", "smelt")
	d := New(1)
	d.Plan(s, 0)
	if logHas(o, "build:smelter") != 0 {
		t.Fatalf("a smelter before the lab: %v", o.log)
	}
	lab, err := factory.Create("research_lab", 10, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	s.Level.AddEntity(lab)
	o.instant = true
	d.Plan(s, 100)
	if logHas(o, "build:smelter") != 1 {
		t.Fatalf("no smelter once the lab stands: %v", o.log)
	}
	d.Plan(s, 200)
	if logHas(o, "craft:smelt_metal") != 1 {
		t.Errorf("no smelt with ore in stock and the smelter up: %v", o.log)
	}
}

// With metal stocked to the rung's want, it smelts no more.
func TestDirectorSmeltsToTheWant(t *testing.T) {
	s, o := testSite(t, 2, map[string]int{"metal_ore": 10, "metal": 20})
	colonyRungs(s, "smelt")
	sm, _ := factory.Create("smelter", 12, 12, 0)
	s.Level.AddEntity(sm)
	New(1).Plan(s, 0)
	if logHas(o, "craft:smelt_metal") != 0 {
		t.Errorf("smelted with metal enough: %v", o.log)
	}
}

// The autonz want metal and mine ore for it: a deposit that yields ore is a
// source of metal through their conversion.
func TestAutonzMinesOreForMetal(t *testing.T) {
	s, o := autonzDirSite(t, []string{"wire_placer", "wire_placer"}, 0, nil, "materials")
	for _, e := range s.Level.Entities {
		if e != nil && e.HasComponent(components.Storage) {
			e.GetComponent(components.Storage).(*components.StorageComponent).Items = nil
		}
	}
	for y := 18; y <= 22; y++ {
		s.Level.SetMiddle(30, y, 0, "ore_deposit", 0)
	}
	if s.Doctrine.ConvertsTo("metal_ore") != "metal" {
		t.Fatal("the autonz do not take ore in as metal")
	}
	want := 0
	for _, p := range s.Doctrine.Director.Priorities {
		want += p.Mine["metal"]
	}
	if want == 0 {
		t.Fatalf("the materials rung wants no metal: %+v", s.Doctrine.Director.Priorities)
	}
	New(1).Plan(s, 0)
	if logHas(o, "mine") == 0 {
		t.Errorf("short of metal beside ore, mined nothing: %v", o.log)
	}
}
