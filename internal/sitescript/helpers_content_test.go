package sitescript_test

// The content tests' own helpers: a throwaway script, a structure's
// snapshot, the damages every ruin is built at. The helpers the game's
// tests share are in sitescripttest.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// contentScript writes a throwaway structure script for one test.
func contentScript(t *testing.T, name, code string) {
	t.Helper()
	p := filepath.Join("data", "scripts", "structures", name+".basic")
	if err := os.WriteFile(p, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(p); sitescript.ClearCache() })
	sitescript.ClearCache()
}

// contentSnapshot is a structure's tiles (every level) and entities.
func contentSnapshot(t *testing.T, script string, w, h int, params map[string]any, seed int64) string {
	t.Helper()
	level := sitescripttest.FlatLevel(t, w+10, h+10)
	if err := sitescript.RunStructure(level, script, 5, 5, w, h, params, seed); err != nil {
		t.Fatal(err)
	}
	var out []string
	for z := 0; z < level.GetDepth(); z++ {
		for y := 0; y < h+10; y++ {
			for x := 0; x < w+10; x++ {
				tl := level.GetTilePtr(x, y, z)
				// A look of a tile (a derelict's restyled hull) is its base:
				// the layout, not the look (derelicts_corruption_plan.md).
				out = append(out, fmt.Sprint(world.TileBaseIndex(tl.Floor.Type), "/", world.TileBaseIndex(tl.Middle.Type)))
			}
		}
	}
	var ents []string
	for _, e := range level.Entities {
		if pc, ok := entityPos(e); ok {
			ents = append(ents, fmt.Sprint(e.Blueprint, pc.GetX(), pc.GetY(), pc.GetZ(), e.HasComponent(components.QuestTarget)))
		}
	}
	sort.Strings(ents)
	return fmt.Sprint(out, ents)
}

var contentDamages = []any{0.0, 1.0, 2.0, 3.0}

// entityPos is e's position, if it has one.
func entityPos(e *ecs.Entity) (*rlcomponents.PositionComponent, bool) {
	if e == nil || !e.HasComponent(rlcomponents.Position) {
		return nil, false
	}
	pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return pc, ok
}
