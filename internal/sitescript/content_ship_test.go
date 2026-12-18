package sitescript_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
)

// Every ship class builds inside its footprint at its smallest and a larger
// size, at every damage, crew state and occupants, with no doubled or lone
// hull wall, in under 100 ms, its rooms named.
func TestContentShipsBuild(t *testing.T) {
	sitescripttest.LoadData(t)
	for _, c := range []struct {
		class string
		sizes [][2]int
	}{
		{"scout", [][2]int{{13, 9}, {17, 11}}},
		{"freighter", [][2]int{{25, 13}, {31, 15}}},
		{"colony", [][2]int{{31, 17}, {37, 19}}},
		{"warship", [][2]int{{29, 15}, {35, 19}}},
		{"mothership", [][2]int{{60, 60}, {72, 72}}},
		{"saucer", [][2]int{{17, 17}, {21, 21}}},
	} {
		for _, size := range c.sizes {
			for _, dmg := range []float64{0, 1, 2, 3} {
				for _, crew := range []string{"alive", "dead"} {
					for _, occ := range []string{"", "none", "cryo"} {
						for seed := int64(1); seed <= 2; seed++ {
							params := map[string]any{"class": c.class, "damage": dmg, "crew": crew}
							if occ != "" {
								params["occupants"] = occ
							}
							level, z := sitescripttest.Build(t, "crashed_ship", size[0], size[1], params, seed, "hull_wall")
							if c.class != "saucer" && len(level.Rooms) < 3 {
								t.Errorf("%s %v damage %v: %d named rooms", c.class, size, dmg, len(level.Rooms))
							}
							_ = z
						}
					}
				}
			}
		}
	}
}

// A ship tells why it came: its bridge holds a datapad with the history's
// clue, and its hold is stocked from the purpose's loot table.
func TestContentShipPurposeDiscoverable(t *testing.T) {
	sitescripttest.LoadData(t)
	params := map[string]any{"class": "freighter", "damage": 0.0, "occupants": "none", "event": "ev3",
		"clue": "Manifest: forty crates of seed stock, for the colony at the rim.", "holds": "colony_stores", "room_cargo": "Seed Hold"}
	level, z := sitescripttest.Build(t, "crashed_ship", 25, 13, params, 4, "hull_wall")
	pad := false
	items := map[string]int{}
	for _, e := range level.Entities {
		pc, ok := entityPos(e)
		if !ok {
			continue
		}
		if e.HasComponent(components.Datapad) {
			dp := e.GetComponent(components.Datapad).(*components.DatapadComponent)
			pad = dp.Text == params["clue"] && dp.EventID == "ev3" && level.RoomAt(pc.GetX(), pc.GetY(), z) == "Bridge"
		}
		if e.HasComponent(components.Storage) && level.RoomAt(pc.GetX(), pc.GetY(), z) == "Seed Hold" {
			for _, it := range e.GetComponent(components.Storage).(*components.StorageComponent).Items {
				items[it.Blueprint]++
			}
		}
	}
	if !pad {
		t.Error("no datapad with the ship's clue on its bridge")
	}
	if items["ration_pack"]+items["medkit"]+items["biomass"] == 0 {
		t.Errorf("the seed hold holds %v, nothing from colony_stores", items)
	}
}

// crashed_ufo is a wrapper: it builds exactly what the old script did,
// tile for tile and entity for entity, quest target included.
func TestContentCrashedUfoUnchanged(t *testing.T) {
	sitescripttest.LoadData(t)
	old, err := os.ReadFile(filepath.Join("internal", "game", "testdata", "frozen_structures", "crashed_ufo.basic"))
	if err != nil {
		t.Fatal(err)
	}
	contentScript(t, "content_old_crashed_ufo", string(old))
	snap := func(script string, params map[string]any, seed int64) string {
		level := sitescripttest.FlatLevel(t, 30, 30)
		if err := sitescript.RunStructure(level, script, 5, 5, 17, 17, params, seed); err != nil {
			t.Fatal(err)
		}
		z := level.GetSurfaceZ(13, 13)
		var out []string
		for y := 4; y < 23; y++ {
			for x := 4; x < 23; x++ {
				tl := level.GetTilePtr(x, y, z)
				out = append(out, fmt.Sprint(tl.Floor.Type, "/", tl.Middle.Type))
			}
		}
		var ents []string
		for _, e := range level.Entities {
			if pc, ok := entityPos(e); ok {
				ents = append(ents, fmt.Sprint(e.Blueprint, pc.GetX(), pc.GetY(), e.HasComponent(components.QuestTarget)))
			}
		}
		sort.Strings(ents)
		return fmt.Sprint(out, ents)
	}
	for seed := int64(1); seed <= 12; seed++ {
		for _, p := range []map[string]any{{}, {"crew": "dead"}, {"occupants": "none"}, {"quest_id": "q1"}} {
			if snap("crashed_ufo", p, seed) != snap("content_old_crashed_ufo", p, seed) {
				t.Errorf("seed %d %v: crashed_ufo differs from the old script", seed, p)
			}
		}
	}
}
