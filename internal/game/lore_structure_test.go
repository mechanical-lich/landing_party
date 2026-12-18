package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
)

// The castle's chambers share the keep's walls exactly: across footprints
// (odd and even, down to its minimum) and seeds, no wall stands alone.
func TestLoreCastleHasNoPosts(t *testing.T) {
	sitescripttest.LoadData(t)
	for _, size := range [][2]int{{28, 22}, {29, 23}, {18, 16}, {19, 17}, {21, 19}, {25, 25}} {
		for seed := int64(1); seed <= 20; seed++ {
			level := sitescripttest.FlatLevel(t, 40, 40)
			x0, y0 := 5, 5
			if err := sitescript.RunStructure(level, "castle", x0, y0, size[0], size[1], map[string]any{"occupants": "none"}, seed); err != nil {
				t.Fatal(err)
			}
			if n, where := sitescripttest.Posts(level, "stone_wall", x0, y0, size[0], size[1], level.GetSurfaceZ(x0+size[0]/2, y0+size[1]/2)); n > 0 {
				t.Errorf("castle %dx%d seed %d: %d doubled or lone wall tiles at %v", size[0], size[1], seed, n, where)
			}
		}
	}
}

// The structures history stamps, at the sizes it stamps them, lay no two walls
// side by side and leave no wall standing alone: the faults the autotiler
// draws as rows of posts, round towers' outlines included. The reactor's solid
// core and the crashed ship are checked by their own tests.
func TestLoreHistoryStructuresHaveNoPosts(t *testing.T) {
	sitescripttest.LoadData(t)
	for _, c := range []struct {
		script string
		w, h   int
		wall   string // "" any solid; a ruin leaves rubble piles, so names its wall
	}{{"castle", 28, 22, ""}, {"underground_hideout", 21, 17, ""}, {"underground_bunker", 15, 13, ""},
		{"bunker", 11, 9, ""}, {"underground_dungeon", 25, 21, ""},
		{"circle_tower", 25, 25, ""}, {"circle_ruined_tower", 25, 25, "temple_wall"}} {
		for seed := int64(1); seed <= 20; seed++ {
			level := sitescripttest.FlatLevel(t, 40, 40)
			x0, y0 := 5, 5
			sz := level.GetSurfaceZ(x0+c.w/2, y0+c.h/2)
			if err := sitescript.RunStructure(level, c.script, x0, y0, c.w, c.h, map[string]any{"occupants": "none"}, seed); err != nil {
				t.Fatal(err)
			}
			// Round towers too, outline and all: carve_round_room lays a
			// 4-connected outline with no doubled cells.
			if n, where := sitescripttest.PostsWhere(level, c.wall, x0, y0, c.w, c.h, sz, nil); n > 0 {
				t.Errorf("%s %dx%d seed %d: %d doubled or lone wall tiles at %v", c.script, c.w, c.h, seed, n, where)
			}
		}
	}
}
