package director

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/mlge/ecs"
)

// setAutonzStock replaces the site's locker contents with stock.
func setAutonzStock(t *testing.T, s *Site, stock map[string]int) {
	t.Helper()
	for _, e := range append(append([]*ecs.Entity{}, s.Level.Entities...), s.Level.StaticEntities...) {
		if e == nil || e.Blueprint != "storage_locker" {
			continue
		}
		sc := e.GetComponent(components.Storage).(*components.StorageComponent)
		sc.Items = nil
		for bp, q := range stock {
			if q <= 0 {
				continue
			}
			it, err := factory.Create(bp, 0, 0, 0)
			if err != nil {
				t.Fatal(err)
			}
			it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = q
			sc.AddItem(it)
		}
	}
}

// A print is as much metal as the stock can spare with the reserve (12 metal
// ore) left: a wire placer (4 ore of body) is metal from 16 ore, mixed (2
// ore, 2 biomass) from 14, flesh (4 biomass) below; with too little biomass
// for flesh it waits rather than eat into the reserve.
func TestAutonzPrintMaterialByReserve(t *testing.T) {
	for _, c := range []struct {
		ore, bio int
		want     string
	}{
		{200, 0, "craft:print_wire_placer"},
		{16, 20, "craft:print_wire_placer"},
		{15, 20, "craft:print_wire_placer@mixed"},
		{14, 20, "craft:print_wire_placer@mixed"},
		{13, 20, "craft:print_wire_placer@flesh"},
		{0, 4, "craft:print_wire_placer@flesh"},
		{13, 3, ""},
	} {
		s, o := autonzDirSite(t, []string{"enforcer", "enforcer"}, 0, nil, "placers")
		setAutonzStock(t, s, map[string]int{"metal_ore": c.ore, "crystal": 40, "biomass": c.bio})
		New(1).Plan(s, 0)
		got := ""
		if len(o.log) > 0 {
			got = o.log[0]
		}
		if got != c.want || len(o.log) > 1 {
			t.Errorf("ore %d biomass %d: orders %v, want %q", c.ore, c.bio, o.log, c.want)
		}
	}
}

// The forage rung chops flora for biomass up to its target, ore or no ore.
func TestAutonzForages(t *testing.T) {
	s, _ := autonzDirSite(t, []string{"wire_placer", "wire_placer"}, 0, nil, "forage")
	setAutonzStock(t, s, map[string]int{"metal_ore": 200, "crystal": 40, "biomass": 4})
	tree, err := factory.Create("round_tree", 30, 30, 0)
	if err != nil {
		t.Fatal(err)
	}
	s.Level.AddEntity(tree)
	d := New(1)
	d.Plan(s, 0)
	if d.Ordered["mine:biomass"] != 1 {
		t.Errorf("ordered %v, want the tree chopped", d.Ordered)
	}
}

// A station whose material was chosen on its panel prints that one.
func TestAutonzStationMaterialWins(t *testing.T) {
	s, o := autonzDirSite(t, []string{"enforcer", "enforcer"}, 0, nil, "placers")
	setAutonzStock(t, s, map[string]int{"metal_ore": 200, "crystal": 40, "biomass": 20})
	for _, e := range append(append([]*ecs.Entity{}, s.Level.Entities...), s.Level.StaticEntities...) {
		if e != nil && e.Blueprint == "autonz_fabricator" {
			e.GetComponent(components.CraftingStation).(*components.CraftingStationComponent).Material = "flesh"
		}
	}
	New(1).Plan(s, 0)
	if logHas(o, "craft:print_wire_placer@flesh") != 1 {
		t.Errorf("orders %v, want a flesh print", o.log)
	}
}

// The reforge rung sends the fleshiest body first, one at a time, and only
// from ore beyond the reserve: a wire placer's step costs 2 ore, so 14 free
// ore sends one and 13 none.
func TestAutonzReforgeRung(t *testing.T) {
	for _, c := range []struct {
		ore  int
		want string
	}{{14, "reforge:wire_placer_crew"}, {13, ""}} {
		s, o := autonzDirSite(t, []string{"enforcer", "wire_placer"}, 0, nil, "reforge")
		setAutonzStock(t, s, map[string]int{"metal_ore": c.ore, "crystal": 40})
		mats := []string{"mixed", "flesh"} // the enforcer grafted, the placer flesh
		i := 0
		for _, e := range s.Level.Entities {
			if k := components.KinOf(e); k != nil && k.Type != "" {
				k.Material = mats[i]
				i++
			}
		}
		d := New(1)
		d.Plan(s, 0)
		got := ""
		if len(o.log) > 0 {
			got = o.log[0]
		}
		if got != c.want || len(o.log) > 1 {
			t.Errorf("ore %d: orders %v, want %q", c.ore, o.log, c.want)
		}
		if c.want != "" {
			d.Plan(s, 30)
			if len(o.log) != 1 {
				t.Errorf("ore %d: a second reforge while one is out: %v", c.ore, o.log)
			}
		}
	}
}
