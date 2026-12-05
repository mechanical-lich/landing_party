package generation

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// placements lists a level's entities as "blueprint x,y,z", sorted, those
// whose blueprint has the prefix wild left out when skipWild.
func placements(level *world.Level, skipWild bool) []string {
	var out []string
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if skipWild && strings.HasPrefix(e.Blueprint, "wild_") {
				continue
			}
			pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if !ok {
				continue
			}
			out = append(out, fmt.Sprintf("%s %d,%d,%d", e.Blueprint, pc.GetX(), pc.GetY(), pc.GetZ()))
		}
	}
	sort.Strings(out)
	return out
}

// A feature with a stream of its own (farming stage 2's wild crops) is
// placed apart: a world built with it is the world built without it, every
// other entity where it was, plus its own.
func TestStreamFeaturesLeaveTheRestAlone(t *testing.T) {
	loadPlacementData(t)
	opts := BuildWorldOptions{Width: 140, Height: 140, Depth: 12, Seed: 7, Terrain: "planet",
		BiomeMapType: "perlin_temp_humidity", BiomeMapScale: 40, BiomeLatitudeWeight: 0.7,
		BiomeIDs: []string{"tundra", "forest", "plains", "desert"}}
	with, err := BuildWorld(opts)
	if err != nil {
		t.Fatal(err)
	}
	streams := 0
	for _, id := range opts.BiomeIDs {
		b := GetBiome(id)
		saved := b.Features
		var keep []FeatureSpec
		for _, f := range saved {
			if f.Stream == "" {
				keep = append(keep, f)
			} else {
				streams++
			}
		}
		b.Features = keep
		t.Cleanup(func() { b.Features = saved })
	}
	if streams == 0 {
		t.Fatal("no biome declares a stream feature")
	}
	without, err := BuildWorld(opts)
	if err != nil {
		t.Fatal(err)
	}
	a, b := placements(with, true), placements(without, false)
	if strings.Join(a, "\n") != strings.Join(b, "\n") {
		t.Errorf("the rest of the world moved: %d entities with the stream features (wild left out), %d without", len(a), len(b))
	}
	if wild := len(placements(with, false)) - len(a); wild == 0 {
		t.Error("no wild crop was placed")
	}
}
