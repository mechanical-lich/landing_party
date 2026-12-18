//go:debug randseednop=0

package game

import (
	"encoding/json"
	"math/rand"
	"os"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/mlge/task"
)

// Setup every kind of test uses: the content tables, real costs, isolated
// settlements, the tutorial data, and a seeded global math/rand.

// seedGlobalRand seeds the global math/rand source that the AI, needs,
// combat and dice code draw from (here and in ml-rogue-lib and mlge), so a
// long headless run plays the same way every time. Go 1.24 made rand.Seed a
// no-op; the go:debug line above turns it back on for this test binary.
func seedGlobalRand(t *testing.T, seed int64) {
	t.Helper()
	rand.Seed(seed) //nolint:staticcheck // deliberate: the game's global source
}

// deterministicTaskStops makes a worker's stopped task go straight back to
// the queue (task.ReQueue) instead of mlge's five-real-second restart delay
// (task.Stop), which made a headless run depend on CPU load: thousands of
// ticks pass in five seconds at soak speed. A long run then plays the same
// way every time for the same seed (with seedSimRand, from NewWorldManager).
func deterministicTaskStops(t *testing.T) {
	t.Helper()
	prev := workerai.StopTask
	workerai.StopTask = (*task.Task).ReQueue
	t.Cleanup(func() { workerai.StopTask = prev })
}

// useContentTables makes sure a test runs on the real content tables and
// puts them back after it (a test may swap one for a fixture).
func useContentTables(t *testing.T) {
	t.Helper()
	if err := loadContentTables(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = loadContentTables() })
}

// loadContentTables loads the real content tables (TestMain, and after a
// test that swapped one).
func loadContentTables() error {
	for _, ct := range contentTables {
		if err := ct.fn(ct.path); err != nil {
			return err
		}
	}
	return nil
}

// The cost registries read data/ at package init, before TestMain moves to the repo
// root, so they are empty here. These tests load the same files into the worker
// AI's lookups, so they run on real costs.
func useRealCosts(t *testing.T) (map[string]construction.Buildable, map[string]crafting.Recipe) {
	t.Helper()
	load := func(path string, into any) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if err := json.Unmarshal(raw, into); err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
	}
	builds := map[string]construction.Buildable{}
	recipes := map[string]crafting.Recipe{}
	techs := map[string]research.Tech{}
	load("data/build.json", &builds)
	load("data/crafting_recipes.json", &recipes)
	load("data/research.json", &techs)
	t.Cleanup(workerai.SetCostLookups(
		func(k string) construction.Buildable { return builds[k] },
		func(k string) (crafting.Recipe, bool) {
			r, ok := recipes[k]
			if !ok && crafting.Derive != nil {
				return crafting.Derive(k) // a print from a material, as the real table answers it
			}
			return r, ok
		},
		func(k string) (research.Tech, bool) { r, ok := techs[k]; return r, ok },
	))
	return builds, recipes
}

// isolateSettlements gives the test its own settlement map without leaving the
// repo root (the setup script is read by relative path).
func isolateSettlements(t *testing.T) {
	t.Helper()
	prev := settlement.Settlements
	settlement.Settlements = make(map[string]*settlement.Settlement)
	t.Cleanup(func() { settlement.Settlements = prev })
}

// loadTutorialData loads the real maps, biomes and scenarios so newGame can
// resolve the Training Ground. Scenarios are unloaded again afterwards, as the
// other level tests do, so no test leaks an active scenario.
func loadTutorialData(t *testing.T) {
	t.Helper()
	if err := mapdef.Load("data/maps"); err != nil {
		t.Fatalf("load maps: %v", err)
	}
	if err := generation.LoadBiomes("data/biomes"); err != nil {
		t.Fatalf("load biomes: %v", err)
	}
	if err := scenario.Load("data/scenarios"); err != nil {
		t.Fatalf("load scenarios: %v", err)
	}
	empty := t.TempDir()
	t.Cleanup(func() { _ = scenario.Load(empty) })
}

func contains(list []string, s string) bool { return containsStr(list, s) }
