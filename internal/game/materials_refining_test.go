package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// Materials stage 2: alien flora drops fibre and a lichen bloom resin, not
// biomass; both are foraged like any plant.
func TestForageFloraGivesFibreAndResin(t *testing.T) {
	useContentTables(t)
	for _, tc := range []struct{ plant, item string }{{"alien_flora", "fibre"}, {"resin_bloom", "resin"}} {
		t.Run(tc.plant, func(t *testing.T) {
			c := newE2EColony(t)
			chest := c.addChest(t, 20, 2, nil)
			p, err := factory.Create(tc.plant, 10, 2, 0)
			if err != nil {
				t.Fatal(err)
			}
			c.ms.level.AddEntity(p)
			if !orderForage(c.ms.MainSettlement, c.ms.level, 10, 2, 0) {
				t.Fatalf("no forage order on %s", tc.plant)
			}
			c.tickUntil(t, tc.item+" stored", func() bool { return chest.CountResource(tc.item) >= 1 })
			if chest.CountResource("biomass") != 0 {
				t.Errorf("%s still gave biomass", tc.plant)
			}
		})
	}
}

// The loom, the press and the tannery open the Refiner's job, and their
// recipes are the Refiner's alone (decision 3); each turns its raw thing
// into its made one.
func TestRefinerMachines(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	cx, cy, cz := ship.HullCenter()
	d := lives.Get()
	for i, m := range []struct{ machine, recipe, in, out string }{
		{"loom", "weave_cloth", "fibre", "cloth"},
		{"resin_press", "press_plastic", "resin", "plastic"},
		{"tannery", "tan_hide", "hide", "leather"},
	} {
		if !d.Job("refiner").Takes("craft", false, m.machine) || d.Job("crafter").Takes("craft", false, m.machine) {
			t.Errorf("the %s's craft is not the Refiner's alone", m.machine)
		}
		r, ok := crafting.GetRecipe(m.recipe)
		if !ok || r.Station != m.machine || r.Output != m.out || r.Cost[m.in] == 0 || len(r.Cost) != 1 {
			t.Errorf("%s: %+v, want %s from %s at the %s", m.recipe, r, m.out, m.in, m.machine)
		}
		e, err := factory.Create(m.machine, cx+2+i, cy+2, cz)
		if err != nil {
			t.Fatal(err)
		}
		lvl := soleShip(wm).level()
		lvl.AddEntity(e)
		open := false
		for _, j := range workerai.OpenJobs(lvl) {
			open = open || j.ID == "refiner"
		}
		if !open {
			t.Errorf("a %s did not open the Refiner's job", m.machine)
		}
		lvl.RemoveEntity(e)
	}
}

// What stage 2 re-prices: a sleeping bag is cloth, a medkit cloth and
// biomass; anything organic still digests to biomass.
func TestRefiningRecipes(t *testing.T) {
	for key, want := range map[string]map[string]int{
		"sleeping_bag": {"cloth": 2},
		"medkit":       {"cloth": 1, "biomass": 1},
		"digest_fibre": {"fibre": 2},
		"digest_resin": {"resin": 2},
		"digest_hide":  {"hide": 2},
	} {
		r, ok := crafting.GetRecipe(key)
		if !ok {
			t.Errorf("no recipe %s", key)
			continue
		}
		if len(r.Cost) != len(want) {
			t.Errorf("%s costs %v, want %v", key, r.Cost, want)
		}
		for k, v := range want {
			if r.Cost[k] != v {
				t.Errorf("%s costs %v, want %v", key, r.Cost, want)
			}
		}
		if strings.HasPrefix(key, "digest_") && (r.Output != "biomass" || r.Station != "digester") {
			t.Errorf("%s makes %s at %s, want biomass at the digester", key, r.Output, r.Station)
		}
	}
}

// The hive and the autonz take fibre, resin and hide in as biomass, at full
// worth (decisions 4 and 8); the greys take fibre and resin (a stopgap until
// their chains, stage 5); the player's colony converts nothing.
func TestRefiningConversion(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	put := func(bp string, x int, owner string, stock map[string]int) *components.StorageComponent {
		e, err := factory.Create(bp, x, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		sc := e.GetComponent(components.Storage).(*components.StorageComponent)
		sc.OwnedBy = owner
		for k, n := range stock {
			if got := addToStorage(sc, k, n); got != n {
				t.Fatalf("%s refused %s: took %d of %d", bp, k, got, n)
			}
		}
		c.ms.level.AddEntity(e)
		return sc
	}
	raw := map[string]int{"fibre": 3, "resin": 2, "hide": 1}
	hive := put("biomass_pool", 3, "hive:t", raw)
	autonz := put("storage_locker", 5, "autonz:t", raw)
	grey := put("storage_locker", 7, "greyish:t", raw)
	mine := c.addChest(t, 9, 1, raw)
	// A hive body's bag converts too; a colonist's does not.
	carrier := func(x int, owner string) *rlcomponents.InventoryComponent {
		e, err := factory.Create("colonist", x, 4, 0)
		if err != nil {
			t.Fatal(err)
		}
		e.AddComponent(&components.SettlementComponent{Name: owner})
		if !e.HasComponent(components.Worker) {
			e.AddComponent(&components.WorkerComponent{})
		}
		inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		f, _ := factory.Create("fibre", 0, 0, 0)
		f.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 3
		inv.Bag = append(inv.Bag, f)
		c.ms.level.AddEntity(e)
		return inv
	}
	viner := carrier(3, "hive:t")
	colonist := carrier(5, c.ms.MainSettlement.Name)
	c.ms.tick = convertEvery * 7
	c.ms.stepConversions()
	held := func(inv *rlcomponents.InventoryComponent, bp string) int {
		n := 0
		for _, it := range inv.Bag {
			if it != nil && it.Blueprint == bp {
				n += it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
			}
		}
		return n
	}
	if held(viner, "biomass") != 3 || held(viner, "fibre") != 0 {
		t.Errorf("hive body's bag: biomass %d fibre %d, want 3 0", held(viner, "biomass"), held(viner, "fibre"))
	}
	if held(colonist, "fibre") != 3 || held(colonist, "biomass") != 0 {
		t.Error("a colonist's fibre converted")
	}
	for name, sc := range map[string]*components.StorageComponent{"hive": hive, "autonz": autonz} {
		if sc.CountResource("biomass") != 6 || sc.CountResource("fibre")+sc.CountResource("resin")+sc.CountResource("hide") != 0 {
			t.Errorf("%s: biomass %d, want 6 and nothing raw left", name, sc.CountResource("biomass"))
		}
	}
	if grey.CountResource("biomass") != 5 || grey.CountResource("hide") != 1 {
		t.Errorf("greys: biomass %d hide %d, want 5 1", grey.CountResource("biomass"), grey.CountResource("hide"))
	}
	if mine.CountResource("biomass") != 0 || mine.CountResource("fibre") != 3 {
		t.Error("the player's colony converted its fibre")
	}
}
