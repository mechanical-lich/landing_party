// Package sitescripttest holds the test helpers that the sitescript tests
// and the game's tests both build structures with: open ground to stamp on,
// the data a stamp needs, a checked build, a charted site's terrain, and
// the wall faults the autotiler draws as posts. It imports sitescript, so
// sitescript's own tests are package sitescript_test.
package sitescripttest

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// LoadData loads generation data as the game does, structure scripts
// included (stamps are how history evidence and scenario hulls are built).
func LoadData(t *testing.T) {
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
	prev := settlement.Settlements
	settlement.Settlements = make(map[string]*settlement.Settlement)
	t.Cleanup(func() { settlement.Settlements = prev })
	generation.SetStructureRunner(func(level *world.Level, name string, x, y, w, h int, params map[string]any, seed int64) error {
		return sitescript.RunStructure(level, name, x, y, w, h, params, seed)
	})
	t.Cleanup(func() { generation.SetStructureRunner(nil) })
}

// FlatLevel is an open planet surface for running one structure script.
func FlatLevel(t *testing.T, w, h int) *world.Level {
	t.Helper()
	level := world.NewLevel(w, h, 10)
	if err := (generation.PlanetPrimer{}).Prime(level, map[string]any{"mountain_frequency": 0.0}, 1); err != nil {
		t.Fatal(err)
	}
	return level
}

// Posts counts the two wall faults the autotiler draws as rows of posts:
// a 2x2 block of wall (two walls laid side by side a tile apart, as when a
// chamber misses the keep wall by one) and a wall tile with no wall on any
// side.
func Posts(level *world.Level, wall string, x0, y0, w, h, z int) (posts int, where []string) {
	return PostsWhere(level, wall, x0, y0, w, h, z, nil)
}

// PostsWhere is Posts limited to the tiles keep accepts (nil: all).
func PostsWhere(level *world.Level, wall string, x0, y0, w, h, z int, keep func(dx, dy int) bool) (posts int, where []string) {
	isWall := func(x, y int) bool {
		t := level.GetTilePtr(x, y, z)
		if t == nil || t.Middle.IsEmpty() {
			return false
		}
		if wall == "" {
			return t.IsSolid()
		}
		return world.TileDefinitions[t.Middle.Type].Name == wall
	}
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			if !isWall(x, y) || (keep != nil && !keep(x-x0, y-y0)) {
				continue
			}
			lone := !isWall(x-1, y) && !isWall(x+1, y) && !isWall(x, y-1) && !isWall(x, y+1)
			block := isWall(x+1, y) && isWall(x, y+1) && isWall(x+1, y+1)
			if lone || block {
				posts++
				where = append(where, fmt.Sprintf("%d,%d", x-x0, y-y0))
			}
		}
	}
	return posts, where
}

// MaxBuild is the budget for one structure generation.
const MaxBuild = 100 * time.Millisecond

// NoStackedFurniture fails when two solid entities (furniture,
// lockers, beds) cover the same tile; a multi-tile one (a bed is 1x2,
// anchored at its lower tile) covers its whole Size.
func NoStackedFurniture(t *testing.T, level *world.Level, what string) {
	t.Helper()
	at := map[[3]int]string{}
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			pc, ok := entityPos(e)
			if !ok || !e.HasComponent(rlcomponents.Solid) {
				continue
			}
			w, h := 1, 1
			if e.HasComponent(rlcomponents.Size) {
				sc := e.GetComponent(rlcomponents.Size).(*rlcomponents.SizeComponent)
				w, h = max(sc.Width, 1), max(sc.Height, 1)
			}
			x0, y0 := pc.GetX()-w/2, pc.GetY()-h/2
			for y := y0; y < y0+h; y++ {
				for x := x0; x < x0+w; x++ {
					k := [3]int{x, y, pc.GetZ()}
					if other, taken := at[k]; taken {
						t.Errorf("%s: %s and %s both on (%d,%d,%d)", what, other, e.Blueprint, x, y, pc.GetZ())
					}
					at[k] = e.Blueprint
				}
			}
		}
	}
}

// Build runs a structure script on open ground with a margin, and
// checks what every structure must: nothing changed or spawned outside its
// footprint, no wall of the given tile doubled or standing alone, built in
// time. It returns the level and the surface z.
func Build(t *testing.T, script string, w, h int, params map[string]any, seed int64, wall string) (*world.Level, int) {
	t.Helper()
	const m = 4
	level := FlatLevel(t, w+2*m, h+2*m)
	z := level.GetSurfaceZ(m+w/2, m+h/2)
	before := map[[2]int]string{}
	ring := func(fn func(x, y int)) {
		for y := 0; y < h+2*m; y++ {
			for x := 0; x < w+2*m; x++ {
				if x < m || y < m || x >= m+w || y >= m+h {
					fn(x, y)
				}
			}
		}
	}
	// Every level: an underground part must stay under the footprint too.
	tileKey := func(x, y int) string {
		var k strings.Builder
		for lz := 0; lz < level.GetDepth(); lz++ {
			tl := level.GetTilePtr(x, y, lz)
			fmt.Fprint(&k, tl.Floor.Type, "/", tl.Middle.Type, ";")
		}
		return k.String()
	}
	ring(func(x, y int) { before[[2]int{x, y}] = tileKey(x, y) })
	start := time.Now()
	if err := sitescript.RunStructure(level, script, m, m, w, h, params, seed); err != nil {
		t.Fatal(err)
	}
	took := time.Since(start)
	what := fmt.Sprintf("%s %dx%d %v seed %d", script, w, h, params, seed)
	if took > MaxBuild {
		t.Errorf("%s: built in %v, over %v", what, took, MaxBuild)
	}
	ring(func(x, y int) {
		if tileKey(x, y) != before[[2]int{x, y}] {
			t.Errorf("%s: changed (%d,%d), outside its footprint", what, x-m, y-m)
		}
	})
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if pc, ok := entityPos(e); ok && e.Blueprint != "" && (pc.GetX() < m || pc.GetY() < m || pc.GetX() >= m+w || pc.GetY() >= m+h) {
				if !GroundCover[e.Blueprint] {
					t.Errorf("%s: %s at (%d,%d), outside its footprint", what, e.Blueprint, pc.GetX()-m, pc.GetY()-m)
				}
			}
		}
	}
	NoStackedFurniture(t, level, what)
	walls := []string{wall}
	if wall == "*" {
		// Every structural wall tile in the footprint, each checked alone.
		walls = nil
		seen := map[string]bool{}
		for y := m; y < m+h; y++ {
			for x := m; x < m+w; x++ {
				if tl := level.GetTilePtr(x, y, z); !tl.Middle.IsEmpty() {
					n := world.TileDefinitions[tl.Middle.Type].Name
					if strings.HasSuffix(n, "_wall") && !strings.HasPrefix(n, "rubble_") && !seen[n] {
						seen[n] = true
						walls = append(walls, n)
					}
				}
			}
		}
	}
	for _, wl := range walls {
		if wl == "" {
			continue
		}
		if n, where := Posts(level, wl, m, m, w, h, z); n > 0 {
			t.Errorf("%s: %d doubled or lone %s at %v", what, n, wl, where)
		}
	}
	return level, z
}

// GroundCover is what the flat test ground grows by itself.
var GroundCover = map[string]bool{"round_tree": true, "fruit_tree": true, "critter": true}

// BuildTerrain builds a charted site's level the way MainState.generate
// does (the map's, the scenario's and the history's features, origins and
// keep-outs) but without setup scripts, structure scripts or a MainState: the
// stamps' footprints are recorded, nothing is painted.
func BuildTerrain(t *testing.T, lib *history.Library, h *history.History, site *history.SiteHistory) *world.Level {
	t.Helper()
	level, err := BuildTerrainErr(lib, h, site)
	if err != nil {
		t.Fatal(err)
	}
	return level
}

// BuildTerrainErr is BuildTerrain without the test, for a
// goroutine (which may not call t.Fatal).
func BuildTerrainErr(lib *history.Library, h *history.History, site *history.SiteHistory) (*world.Level, error) {
	md := mapdef.ByID(site.Map)
	w, hh, z := md.Size.Roll(site.Seed)
	ev := h.Evidence(lib, site)
	opts := generation.BuildWorldOptions{
		Width: w, Height: hh, Depth: z, Seed: site.Seed,
		Terrain: md.Terrain, TerrainParams: md.TerrainParams,
		BiomeMapType: md.BiomeMap.Type, BiomeMapScale: md.BiomeMap.Scale,
		BiomeLatitudeWeight: md.BiomeMap.LatitudeWeight, BiomeIDs: md.BiomeMap.Biomes,
		BiomeSingle: md.BiomeMap.Single, ReferenceArea: md.Size.MidArea(),
		SkipBiomeFeatures: md.SkipBiomeFeatures,
		Origins:           ev.Origins, ChapterEvent: ev.Chapter, OriginKeepOut: ev.KeepOut,
		Flags: h.LoreFlags(lib, site), OriginModules: ev.OriginModules,
	}
	if ev.Station != nil {
		tp := map[string]any{generation.StationPlanParam: ev.Station.ToParam()}
		for k, v := range md.TerrainParams {
			tp[k] = v
		}
		opts.TerrainParams = tp
	}
	blocks := append([]mapdef.FeatureBlock(nil), md.Features...)
	if sc := scenario.ByID(site.Scenario); sc != nil {
		blocks = append(blocks, sc.Features...)
	}
	blocks = append(blocks, ev.Features...)
	for _, fb := range blocks {
		opts.Features = append(opts.Features, generation.FeatureSpec{
			Kind: fb.Kind, Count: fb.Count, CountMax: fb.CountMax, Biome: fb.Biome,
			InRegion: fb.InRegion, Jitter: fb.Jitter, MinZ: fb.MinZ, MaxZ: fb.MaxZ,
			Params: fb.Params, At: fb.At,
		})
	}
	level, err := generation.BuildWorld(opts)
	if err != nil {
		return nil, fmt.Errorf("%s seed %d: %w", site.Map, site.Seed, err)
	}
	return level, nil
}

// entityPos is e's position, if it has one.
func entityPos(e *ecs.Entity) (*rlcomponents.PositionComponent, bool) {
	if e == nil || !e.HasComponent(rlcomponents.Position) {
		return nil, false
	}
	pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return pc, ok
}
