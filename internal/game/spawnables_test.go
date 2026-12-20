package game

import (
	"fmt"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// plainsLevel is a w by h level of plains, its surface grass at z 0, the
// first built columns (x < built) a hull floor: built ground.
func plainsLevel(t *testing.T, w, h, built int) *world.Level {
	t.Helper()
	useContentTables(t)
	loadFarmWorlds(t)
	lvl := world.NewLevel(w, h, 1)
	lvl.AllocTerrain()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			lvl.SetBiome(x, y, "plains")
			lvl.SetSurfaceZ(x, y, 0)
			lvl.SetTerrainKind(x, y, 0, world.TKSurface)
			if x < built {
				lvl.SetFloor(x, y, 0, "hull_floor", 0)
			} else {
				lvl.SetFloor(x, y, 0, "grass", 0)
			}
		}
	}
	return lvl
}

// countOn counts bp on lvl, and how many of them stand on built ground.
func countOn(lvl *world.Level, bp string, built int) (n, onBuilt int) {
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range list {
			if e.Blueprint != bp {
				continue
			}
			n++
			if x, _, _, ok := entityXYZ(e); ok && x < built {
				onBuilt++
			}
		}
	}
	return
}

// The plains' spawnables appear on its grass, never on the built floor,
// never beside something standing, up to each one's max; the same seed
// spawns the same.
func TestSpawnablesFillToTheirMax(t *testing.T) {
	const w, h, built = 60, 60, 10
	run := func(seed int64) (*world.Level, string) {
		lvl := plainsLevel(t, w, h, built)
		var cols map[string][][2]int
		for hour := 1; hour <= 24*20; hour++ {
			spawnHour(lvl, seed, hour, &cols)
		}
		sig := ""
		for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
			for _, e := range list {
				x, y, _, _ := entityXYZ(e)
				sig += fmt.Sprintf("%s@%d,%d ", e.Blueprint, x, y)
			}
		}
		return lvl, sig
	}
	lvl, sig := run(7)
	b := generation.GetBiome("plains")
	if b == nil || len(b.Spawnables) == 0 {
		t.Fatal("plains has no spawnables")
	}
	for _, sp := range b.Spawnables {
		n, onBuilt := countOn(lvl, sp.Blueprint, built)
		if n == 0 || n > sp.Max {
			t.Errorf("%s: %d after twenty days, want 1 to %d", sp.Blueprint, n, sp.Max)
		}
		if onBuilt > 0 {
			t.Errorf("%s: %d on built ground", sp.Blueprint, onBuilt)
		}
	}
	// Nothing spawned beside another spawn (a wild grazer wanders, so a spawn
	// does not count one as crowding it: farming stage 4).
	at := map[[2]int]bool{}
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range list {
			if isGrazer(e) {
				continue
			}
			x, y, _, _ := entityXYZ(e)
			at[[2]int{x, y}] = true
		}
	}
	for p := range at {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if (dx != 0 || dy != 0) && at[[2]int{p[0] + dx, p[1] + dy}] {
					t.Fatalf("two spawns side by side at %v", p)
				}
			}
		}
	}
	if _, again := run(7); again != sig {
		t.Error("the same seed spawned differently")
	}
	if _, other := run(8); other == sig {
		t.Error("another seed spawned the same")
	}
}

// A felled tree's stump grows back into its tree after its days, on
// natural ground only: one on a built floor stays a stump.
func TestStumpRegrowsOffBuiltGround(t *testing.T) {
	lvl := plainsLevel(t, 20, 10, 5)
	ms := &MainState{level: lvl}
	prevNow := lives.Now
	lives.Now = nil // the level's own tick is the clock
	t.Cleanup(func() { lives.Now = prevNow })
	place := func(x int) *ecs.Entity {
		tree, err := factory.Create("round_tree", x, 4, 0)
		if err != nil {
			t.Fatal(err)
		}
		lvl.AddEntity(tree)
		leaveGathered(lvl, tree)
		lvl.RemoveEntity(tree)
		return tree
	}
	place(2)  // built
	place(12) // grass
	stumps, _ := countOn(lvl, "round_tree_stump", 5)
	if stumps != 2 {
		t.Fatalf("%d stumps, want 2", stumps)
	}
	var g *components.GatheredComponent
	for _, e := range lvl.StaticEntities {
		if e.Blueprint == "round_tree_stump" {
			g = components.GatheredOf(e)
		}
	}
	if g == nil || g.RegrowInto != "round_tree" || g.RegrowDays <= 0 {
		t.Fatalf("a stump's regrowth %+v", g)
	}
	lvl.Tick = uint64(g.ReadyAt)
	ms.tick = regrowEvery
	ms.stepRegrowth()
	trees, treesBuilt := countOn(lvl, "round_tree", 5)
	stumps, stumpsBuilt := countOn(lvl, "round_tree_stump", 5)
	if trees != 1 || treesBuilt != 0 || stumps != 1 || stumpsBuilt != 1 {
		t.Errorf("after its days: %d trees (%d on built), %d stumps (%d on built); want the grass one a tree, the built one a stump",
			trees, treesBuilt, stumps, stumpsBuilt)
	}
}

// Wildlife is the biomes' to spawn and cap: it never counts toward a
// scenario's hostile_max.
func TestWildlifeIsNoHostile(t *testing.T) {
	lvl := plainsLevel(t, 10, 10, 0)
	gm := &GameMaster{level: lvl}
	critter, err := factory.Create("critter", 3, 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	lvl.AddEntity(critter)
	if !isWildlife(critter) || gm.hostiles() != 0 {
		t.Errorf("a critter counts as a hostile (wildlife %v, hostiles %d)", isWildlife(critter), gm.hostiles())
	}
	if critter.HasComponent(rlcomponents.Dead) {
		t.Fatal("dead")
	}
}

// On a generated site its biomes' ground is natural where the biome
// painted it, and an hour's checks over some days spawn on it.
func TestSpawnablesOnAGeneratedSite(t *testing.T) {
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("Spawn", 3, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	ms, err := wm.EnterCurrent()
	if err != nil {
		t.Fatal(err)
	}
	natural := 0
	for _, id := range levelBiomes(ms.level) {
		for _, col := range ms.level.ColumnsWithBiome(id) {
			if z := ms.level.GetSurfaceZ(col[0], col[1]); z >= 0 && naturalGround(ms.level, col[0], col[1], z) {
				natural++
			}
		}
	}
	if natural == 0 {
		t.Fatalf("no natural ground on the site (biomes %v)", levelBiomes(ms.level))
	}
	before := len(ms.level.Entities) + len(ms.level.StaticEntities)
	ms.gm.suppressSpawns = false
	for i := 0; i < 24*3; i++ {
		c.StarTick += spawnCheckTicks
		ms.stepSpawnables()
	}
	after := len(ms.level.Entities) + len(ms.level.StaticEntities)
	spawnable := false
	for _, id := range levelBiomes(ms.level) {
		if b := generation.GetBiome(id); b != nil && len(b.Spawnables) > 0 {
			spawnable = true
		}
	}
	if spawnable && after <= before {
		t.Errorf("three days spawned nothing on a site of %v (%d natural tiles)", levelBiomes(ms.level), natural)
	}
	t.Logf("biomes %v: %d natural tiles, %d things before, %d after three days", levelBiomes(ms.level), natural, before, after)
}

// The yeti turns up, rarely, on the tundra.
func TestYetiRareOnTundra(t *testing.T) {
	useContentTables(t)
	loadFarmWorlds(t)
	b := generation.GetBiome("tundra")
	for _, sp := range b.Spawnables {
		if sp.Blueprint == "yeti" {
			if sp.Max != 1 || sp.PerDay <= 0 || sp.PerDay > 0.5 {
				t.Errorf("tundra yeti %+v: want at most one, rarely", sp)
			}
			return
		}
	}
	t.Error("no yeti among the tundra's spawnables")
}
