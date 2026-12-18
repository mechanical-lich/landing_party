package game

import (
	"math/rand"
	"strings"
	"testing"

	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"

	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// wildPatchCase is one scenario build to check.
type wildPatchCase struct {
	scenario, mapID, chapter string
	seed                     int64
}

// wildPatchCases: each scenario on a calm build (no history) and under its
// normal roll (a chapter with an origin), across its maps.
var wildPatchCases = []wildPatchCase{
	{"exterminate_xenos", "moon", "", 41},
	{"exterminate_xenos", "earth_like", "", 7},
	{"exterminate_xenos", "moon", "meteor_seeding", 41},
	{"exterminate_xenos", "alien", "infested_colonists", 12},
	{"exterminate_xenos", "asteroid", "", 5},
	{"exterminate_xenos", "abandoned_station", "infested_colonists", 9},
	{"troid_outbreak", "moon", "", 53},
	{"troid_outbreak", "moon", "impact_colony", 53},
	{"troid_outbreak", "desert_planet", "", 3},
	{"troid_outbreak", "frozen_planet", "impact_colony", 8},
	{"troid_outbreak", "asteroid", "", 11},
}

// The wild Mother Plant stands on its lichen, walkable from the landing,
// outside the landing reserve and its keep-out, with its first creatures,
// one per build; the old eggs are gone.
func TestWildPatchPlaced(t *testing.T) {
	for _, c := range wildPatchCases {
		ms, _, _, _ := loreBuild(t, loreSite{Map: c.mapID, Scenario: c.scenario, Seed: c.seed, Chapter: c.chapter})
		sc := scenario.ByID(c.scenario)
		wp := sc.WildPatch
		mothers := wildMothers(ms.level, wp.Mother)
		name := c.scenario + "/" + c.mapID + "/" + c.chapter
		if len(mothers) != 1 {
			t.Errorf("%s: %d wild Mother Plants", name, len(mothers))
			continue
		}
		pc, _ := entityPos(mothers[0])
		x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
		sx, sy := loreStart(ms.level)
		reach := reachableFrom(ms.level, sx, sy, z)
		steps, ok := reach[[2]int{x, y}]
		dist := max(absI(x-sx), absI(y-sy))
		lichen := 0
		for dy := -5; dy <= 5; dy++ {
			for dx := -5; dx <= 5; dx++ {
				if floorNameAt(ms.level, x+dx, y+dy, z) == resinTile {
					lichen++
				}
			}
		}
		t.Logf("%s: plant at %d,%d,%d, %d tiles (%d steps) from the start %d,%d, keep-out %d, lichen %d, kin %d",
			name, x, y, z, dist, steps, sx, sy, landingKeepOut(ms.level, x, y), lichen, wildKinCount(ms.level, wp.Mother))
		if !ok {
			t.Errorf("%s: the plant is not walkable from the landing", name)
		}
		if landingKeepOut(ms.level, x, y) <= 0 {
			t.Errorf("%s: the plant is inside the landing reserve", name)
		}
		if floorNameAt(ms.level, x, y, z) != resinTile || lichen < 20 {
			t.Errorf("%s: %d lichen tiles round the plant", name, lichen)
		}
		if n := wildKinCount(ms.level, wp.Mother); n == 0 {
			t.Errorf("%s: no starting creatures", name)
		}
		if n, _ := loreNear(ms.level, []string{"xeno_egg", "troid_egg"}, x, y, 1000); n != 0 {
			t.Errorf("%s: %d scattered eggs remain", name, n)
		}
		checkHiveMorph(t, ms.level, "crawler", wp.Mother)
		if _, _, _, ok := generation.Origin(ms.level, wildPatchOriginKey); !ok {
			t.Errorf("%s: no wild_patch origin flag", name)
		}
	}
}

// The plant spawns its line's Crawler every every_ticks up to the cap and
// holds there; with the plant dead no more come and the survivors stay.
func TestWildPatchSpawnsToTheCap(t *testing.T) {
	ms, _, _, _ := loreBuild(t, loreSite{Map: "moon", Scenario: "exterminate_xenos", Seed: 41})
	sc := scenario.ByID("exterminate_xenos")
	cap, every, _, _ := wildPatchDefaults(sc.WildPatch)
	if cap != 8 || every != 900 {
		t.Fatalf("defaults cap %d every %d", cap, every)
	}
	start := wildKinCount(ms.level, "xeno_mother")
	for i := 1; i <= 20; i++ {
		stepWildPatch(ms.level, sc, i*every)
		stepWildPatch(ms.level, sc, i*every+1) // off the timer: nothing
		want := min(start+i, cap)
		if n := wildKinCount(ms.level, "xeno_mother"); n != want {
			t.Fatalf("after %d spawns: %d kin, want %d", i, n, want)
		}
	}
	m := wildMothers(ms.level, "xeno_mother")[0]
	m.AddComponent(&rlcomponents.DeadComponent{})
	// Free room under the cap: a dead plant still spawns nothing.
	for _, e := range append([]*ecs.Entity(nil), ms.level.Entities...) {
		if e != nil && e.Blueprint == "xeno_hatchling" {
			e.AddComponent(&rlcomponents.DeadComponent{})
		}
	}
	before := wildKinCount(ms.level, "xeno_mother")
	for i := 21; i <= 30; i++ {
		stepWildPatch(ms.level, sc, i*every)
	}
	if n := wildKinCount(ms.level, "xeno_mother"); n != before || before == 0 {
		t.Errorf("after the plant died: %d kin, was %d (survivors should stay, none added)", n, before)
	}
}

// Live on a calm moon with a landing party of five: for the first 9,000
// ticks (two and a half minutes at normal speed) no wild creature comes
// within 20 tiles of the landing and no one dies; the roaming line's
// Crawlers have grown into Hive Guards (xeno_stage3) that range from their
// plant, the holding line's into Spitters and Lobbers that stand by it.
func TestWildPatchLive(t *testing.T) {
	for _, c := range []struct {
		sc   string
		seed int64
		roam bool
	}{{"exterminate_xenos", 41, true}, {"troid_outbreak", 53, false}} {
		sitescripttest.LoadData(t)
		prev := plazaIntn
		plazaIntn = rand.New(rand.NewSource(c.seed)).Intn
		ms, err := NewMainState(SettlementConfig{Name: "Lore Colony", ColonyName: "Lore Colony", MapID: "moon", ScenarioID: c.sc, Seed: c.seed})
		plazaIntn = prev
		if err != nil {
			t.Fatal(err)
		}
		sc := scenario.ByID(c.sc)
		sx, sy := loreStart(ms.level)
		mpc, _ := entityPos(wildMothers(ms.level, sc.WildPatch.Mother)[0])
		mx, my := mpc.GetX(), mpc.GetY()
		nearest, farthest := 1<<30, 0
		counts := map[string]int{}
		for tick := 1; tick <= 9000; tick++ {
			fspath.ResetFrameCounter()
			ms.stepWorld()
			if tick%300 != 0 {
				continue
			}
			counts = map[string]int{}
			for _, e := range ms.level.Entities {
				if e == nil || e.HasComponent(rlcomponents.Dead) || e.Blueprint == sc.WildPatch.Mother || settledKin(e) {
					continue
				}
				if !strings.HasPrefix(e.Blueprint, "xeno_") && !strings.HasPrefix(e.Blueprint, "troid_") {
					continue
				}
				counts[e.Blueprint]++
				pc, _ := entityPos(e)
				nearest = min(nearest, max(absI(pc.GetX()-sx), absI(pc.GetY()-sy)))
				farthest = max(farthest, max(absI(pc.GetX()-mx), absI(pc.GetY()-my)))
			}
		}
		crew := countLevelColonists(ms.level, "Lore Colony")
		t.Logf("%s: %v, nearest the landing %d, farthest from the plant %d, crew %d", c.sc, counts, nearest, farthest, crew)
		if crew != 5 {
			t.Errorf("%s: %d of 5 crew left", c.sc, crew)
		}
		if nearest < 20 {
			t.Errorf("%s: a wild creature came within %d tiles of the landing", c.sc, nearest)
		}
		total := 0
		for _, n := range counts {
			total += n
		}
		if total != 8 {
			t.Errorf("%s: %d wild creatures, want the cap 8", c.sc, total)
		}
		if c.roam {
			if counts["xeno_stage3"] == 0 || farthest < 8 {
				t.Errorf("%s: no roaming Hive Guards (%v, farthest %d)", c.sc, counts, farthest)
			}
		} else if counts["troid_stage2"] == 0 || counts["troid_stage3"] == 0 || farthest > 3 {
			t.Errorf("%s: want Spitters and Lobbers by the plant (%v, farthest %d)", c.sc, counts, farthest)
		}
		ms.teardown()
	}
}
