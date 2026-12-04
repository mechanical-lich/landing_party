package director

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/mlge/ecs"
)

// Materials stage 1: a fruit tree drops fruit, which the hive's stores take
// in as biomass (its converts), so the hive's forage rung forages it for
// biomass with the forage order, and counts the open order as biomass.
func TestDirectorHiveForagesFruitAsBiomass(t *testing.T) {
	s, o := hiveDirSite(t, []string{"viner"}, 0, 0, "forage")
	tree, err := factory.Create("fruit_tree", 24, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	s.Level.AddEntity(tree)
	d := New(1)
	d.Plan(s, 0)
	found := false
	for _, tk := range s.Tasks.GetTasks() {
		if tk.Action == task_requests.ForageAction && tk.X == 24 && tk.Y == 20 {
			found = true
		}
		if tk.Action == task_requests.MineAction {
			t.Errorf("a mine order on %d,%d: a plant is foraged", tk.X, tk.Y)
		}
	}
	if !found {
		t.Fatalf("no forage order on the fruit tree: %v %v", o.log, d.Log)
	}
	snap := d.look(s, s.Doctrine.Director)
	if snap.mines["biomass"] != 1 {
		t.Errorf("open forage counted as %v, want biomass 1", snap.mines)
	}
	// A carried or stored stack of fruit counts as biomass too.
	var pool *ecs.Entity
	for _, e := range s.Level.Entities {
		if e.Blueprint == "biomass_pool" {
			pool = e
		}
	}
	if pool == nil {
		t.Fatal("no pool")
	}
	fruit, _ := factory.Create("fruit", 0, 0, 0)
	fruit.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 3
	pool.GetComponent(components.Storage).(*components.StorageComponent).AddItem(fruit)
	if snap := d.look(s, s.Doctrine.Director); snap.stock["biomass"] != 3 {
		t.Errorf("stored fruit counted as %v, want biomass 3", snap.stock)
	}
}

// The colony's forage rung gathers wood (for beds) from trees with the
// forage order, and no tree is mined.
func TestDirectorColonyForagesWood(t *testing.T) {
	s, o := testSite(t, 2, map[string]int{"metal_ore": 50, "crystal": 20, "fruit": 10})
	tree, err := factory.Create("pointed_tree", 24, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	s.Level.AddEntity(tree)
	d := New(1)
	d.Plan(s, 0)
	if !strings.Contains(strings.Join(o.log, " "), "forage") {
		t.Fatalf("no forage order with no wood and a tree in reach: %v", o.log)
	}
	for _, l := range d.Log {
		if strings.Contains(l, "mine wood") {
			t.Errorf("wood mined, not foraged: %s", l)
		}
	}
}

// A stump does not hold a build or deploy site (the build clears it); a
// standing tree does.
func TestStumpsDoNotOccupyASite(t *testing.T) {
	stump, err := factory.Create("pointed_tree_stump", 3, 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	tree, _ := factory.Create("pointed_tree", 3, 3, 0)
	if occupied([]*ecs.Entity{stump}) {
		t.Error("a stump occupies its tile")
	}
	if !occupied([]*ecs.Entity{stump, tree}) {
		t.Error("a tree does not occupy its tile")
	}
}
