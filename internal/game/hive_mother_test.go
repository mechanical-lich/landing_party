package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// motherTestLevel is podsTestLevel with a Mother Plant of fp1 at the centre
// (4, 6) and a pool of biomass.
func motherTestLevel(t *testing.T, biomass int) (*world.Level, *campaign.Doctrine, *campaign.FactionPresence) {
	t.Helper()
	lvl := podsTestLevel(t)
	d := campaign.LoadFactionData().Doctrine("hive")
	p := &campaign.FactionPresence{ID: "fp1", Faction: "hive", Doctrine: "hive"}
	spawnHiveCrew(lvl, d, p, "hive:site", "mother_plant", 4, 6, 1, false)
	pool, err := factory.Create("biomass_pool", 1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	sc := pool.GetComponent(components.Storage).(*components.StorageComponent)
	sc.OwnedBy = "hive:site"
	if biomass > 0 {
		it, _ := factory.Create("biomass", 0, 0, 0)
		it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = biomass
		sc.AddItem(it)
	}
	lvl.AddEntity(pool)
	return lvl, d, p
}

func countType(lvl *world.Level, typ string) int {
	n := 0
	for _, e := range settlementWorkers(lvl, "hive:site") {
		if components.KinOf(e).Type == typ {
			n++
		}
	}
	return n
}

// The Mother Plant spawns a Crawler beside it on its timer, a biomass each
// from the pools, until the bodies (the plant counted) reach the cap of
// ten; a Hive Node raises it by ten; the site's capacity bounds it.
func TestMotherPlantSpawnsToTheCap(t *testing.T) {
	lvl, d, p := motherTestLevel(t, 40)
	st := settlementOf(t, "hive:site")
	every := d.Settlement.Spawn.EveryTicks
	stepHiveSpawn(lvl, d, p, st, every-1, 0)
	if countType(lvl, "crawler") != 0 {
		t.Fatal("spawned off its timer")
	}
	for tick := every; tick <= every*30; tick += every {
		stepHiveSpawn(lvl, d, p, st, tick, 0)
	}
	if n := hivePopulation(lvl, "fp1", "hive:site"); n != 10 || countType(lvl, "crawler") != 9 {
		t.Fatalf("bodies %d (crawlers %d), want the cap of 10", n, countType(lvl, "crawler"))
	}
	if got := storage.CountResource(storage.LevelProvider{Level: lvl}, []string{"hive:site"}, "biomass"); got != 31 {
		t.Errorf("biomass %d, want 40 - 9", got)
	}
	if b, cap, nodes, state := hiveSpawnState(lvl, d, p, st, 0); b != 10 || cap != 10 || nodes != 0 || state == "spawning" {
		t.Errorf("panel %d/%d nodes %d %q", b, cap, nodes, state)
	}
	node := placeHiveThing(lvl, "hive_node", "fp1", "hive:site", 6, 9, 1)
	if node == nil {
		t.Fatal("no node")
	}
	for tick := every * 31; tick <= every*60; tick += every {
		stepHiveSpawn(lvl, d, p, st, tick, 0)
	}
	if n := hivePopulation(lvl, "fp1", "hive:site"); n != 20 {
		t.Errorf("bodies %d with a node, want 20", n)
	}
	for tick := every * 61; tick <= every*70; tick += every {
		stepHiveSpawn(lvl, d, p, st, tick, 22)
	}
	if n := hivePopulation(lvl, "fp1", "hive:site"); n != 20 {
		t.Errorf("bodies %d, want still 20", n)
	}
	if cap := hiveSpawnCap(lvl, d, st, 14); cap != 14 {
		t.Errorf("cap %d on a site of capacity 14, want 14", cap)
	}
}

// With the pools empty the plant waits; with no Mother Plant nothing
// spawns, and the nest lives on.
func TestMotherPlantWaitsAndDies(t *testing.T) {
	lvl, d, p := motherTestLevel(t, 0)
	st := settlementOf(t, "hive:site")
	every := d.Settlement.Spawn.EveryTicks
	for tick := every; tick <= every*5; tick += every {
		stepHiveSpawn(lvl, d, p, st, tick, 0)
	}
	if countType(lvl, "crawler") != 0 {
		t.Error("spawned with no biomass")
	}
	if _, _, _, state := hiveSpawnState(lvl, d, p, st, 0); state != "waiting for biomass" {
		t.Errorf("panel state %q", state)
	}
	lvl2, d2, p2 := motherTestLevel(t, 40)
	for _, e := range hiveMothers(lvl2, "hive:site", "mother_plant") {
		lvl2.RemoveEntity(e)
	}
	spawnHiveCrew(lvl2, d2, p2, "hive:site", "viner", 3, 3, 1, false)
	for tick := every; tick <= every*5; tick += every {
		stepHiveSpawn(lvl2, d2, p2, settlementOf(t, "hive:site"), tick, 0)
	}
	if countType(lvl2, "crawler") != 0 || hivePopulation(lvl2, "fp1", "hive:site") != 1 {
		t.Error("spawned with no Mother Plant, or the nest died")
	}
}

// Nodes for the cap: a settlement of n bodies needs ceil((n - 10) / 10).
func TestNodesFor(t *testing.T) {
	d := campaign.LoadFactionData().Doctrine("hive")
	for pop, want := range map[int]int{0: 0, 10: 0, 11: 1, 20: 1, 21: 2, 35: 3} {
		if got := d.Settlement.NodesFor(pop); got != want {
			t.Errorf("%d bodies: %d nodes, want %d", pop, got, want)
		}
	}
}
