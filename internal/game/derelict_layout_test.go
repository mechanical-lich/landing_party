package game

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Derelicts stage 1 changes looks only (derelicts_corruption_plan.md, "As
// built (stage 1)"): every wreck class and the abandoned station build the
// layout, solidity, loot and inhabitants they built on dev c8b7b7a, whatever
// look they roll. The golden (testdata/derelict_layout_golden.json) was
// written on dev by this file with LP_WRITE_DERELICT_GOLDEN=1 and the hooks
// of derelict_hooks_test.go made no-ops (dev has no looks).

const derelictGolden = "internal/game/testdata/derelict_layout_golden.json"

// derelictLayout is a level's layout as a digest: each tile's floor and
// middle by their base names (a look counts as the tile it is a look of) and
// its solidity, the rooms and modules, and every entity but the growths by
// blueprint, place, name, contents and door state. Looks are left out.
func derelictLayout(level *world.Level) string {
	h := sha256.New()
	name := func(slot int, empty bool) string {
		if empty {
			return "-"
		}
		return derelictBaseName(world.TileIndexToName[slot])
	}
	for z := 0; z < level.GetDepth(); z++ {
		for y := 0; y < level.GetHeight(); y++ {
			for x := 0; x < level.GetWidth(); x++ {
				t := level.GetTilePtr(x, y, z)
				fmt.Fprintf(h, "%s/%s/%v;", name(t.Floor.Type, t.Floor.IsEmpty()), name(t.Middle.Type, t.Middle.IsEmpty()), t.IsSolid())
			}
		}
	}
	rooms := append([]string(nil), fmt.Sprint(level.Rooms))
	fmt.Fprint(h, rooms, level.Modules)
	var ents []string
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || strings.HasPrefix(e.Blueprint, "growth_") {
				continue
			}
			var b strings.Builder
			b.WriteString(e.Blueprint)
			if pc, ok := entityPos(e); ok {
				fmt.Fprint(&b, " ", pc.GetX(), ",", pc.GetY(), ",", pc.GetZ())
			}
			if e.HasComponent(rlcomponents.Description) {
				fmt.Fprint(&b, " ", e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name)
			}
			if e.HasComponent(components.Storage) {
				var items []string
				for _, it := range e.GetComponent(components.Storage).(*components.StorageComponent).Items {
					items = append(items, it.Blueprint)
				}
				sort.Strings(items)
				fmt.Fprint(&b, " holds ", items)
			}
			if e.HasComponent(rlcomponents.Door) {
				dc := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
				fmt.Fprint(&b, " door ", dc.Open, dc.Locked, dc.KeyId, dc.OwnedBy)
			}
			fmt.Fprint(&b, " solid ", e.HasComponent(rlcomponents.Solid), " quest ", e.HasComponent(components.QuestTarget))
			ents = append(ents, b.String())
		}
	}
	sort.Strings(ents)
	fmt.Fprint(h, ents)
	return fmt.Sprintf("%x", h.Sum(nil))
}

// derelictWreckCases is every wreck class at every damage with its crew
// dead, alive and in cryo (the hop derelict's and the mission's params
// among them), on three seeds.
func derelictWreckCases() []struct {
	key    string
	w, h   int
	params map[string]any
	seed   int64
} {
	type c = struct {
		key    string
		w, h   int
		params map[string]any
		seed   int64
	}
	var out []c
	sizes := map[string][2]int{"scout": {13, 9}, "freighter": {29, 15}, "colony": {31, 17}, "warship": {29, 15}, "mothership": {60, 60}}
	for _, class := range []string{"scout", "freighter", "colony", "warship", "mothership"} {
		for _, dmg := range []string{"0", "1", "2", "3"} {
			for _, crew := range []string{"dead", "alive", "cryo"} {
				for seed := int64(1); seed <= 3; seed++ {
					p := map[string]any{"class": class, "damage": dmg, "crew": crew, "purpose": "cargo", "holds": "ship_cargo", "event": "ev1"}
					if crew == "cryo" {
						p["crew"], p["occupants"] = "dead", "cryo"
					}
					s := sizes[class]
					out = append(out, c{fmt.Sprintf("wreck/%s/d%s/%s/s%d", class, dmg, crew, seed), s[0], s[1], p, seed})
				}
			}
		}
	}
	return out
}

// derelictLayouts builds every case and returns its digest by key: the
// wrecks on flat ground, and history sites of the abandoned station and of
// worlds with a wreck stamped by their history (built with their features,
// so what is placed after a wreck is checked too).
func derelictLayouts(t *testing.T) map[string]string {
	t.Helper()
	loreLoadData(t)
	out := map[string]string{}
	for _, c := range derelictWreckCases() {
		// A crew's names come from the global source.
		seedGlobalRand(t, c.seed)
		level := loreFlatLevel(t, c.w+10, c.h+10)
		if err := RunStructureScriptWithParams(level, "crashed_ship", 5, 5, c.w, c.h, c.params, c.seed); err != nil {
			t.Fatal(err)
		}
		layPendingForTest(level)
		out[c.key] = derelictLayout(level)
	}
	lib, err := history.DefaultLibrary()
	if err != nil {
		t.Fatal(err)
	}
	for seed := int64(1); seed <= 6; seed++ {
		h := history.New(seed * 7919)
		site, err := h.BindSite(lib, "abandoned_station", h.Seed+131)
		if err != nil {
			t.Fatal(err)
		}
		seedGlobalRand(t, seed)
		level := contentBuildTerrain(t, lib, h, site)
		tp := map[string]any{}
		if ev := h.Evidence(lib, site); ev.Station != nil {
			tp[generation.StationPlanParam] = ev.Station.ToParam()
		}
		dressStationForTest(level, tp, site.Seed)
		layPendingForTest(level)
		out[fmt.Sprintf("station/s%d", seed)] = derelictLayout(level)
	}
	// Worlds whose history stamped a wreck: the first four found.
	found := 0
	for seed := int64(1); seed <= 200 && found < 4; seed++ {
		h := history.New(seed * 104729)
		for _, mapID := range []string{"alien", "desert_planet", "earth_like", "frozen_planet"} {
			if found >= 4 || mapdef.ByID(mapID) == nil {
				continue
			}
			site, err := h.BindSite(lib, mapID, h.Seed+int64(len(mapID)))
			if err != nil {
				continue
			}
			ev := h.Evidence(lib, site)
			wreck := false
			for _, fb := range ev.Features {
				if s, _ := fb.Params["script"].(string); s == "crashed_ship" {
					wreck = wreck || fb.Params["class"] != "saucer"
				}
			}
			if !wreck {
				continue
			}
			seedGlobalRand(t, seed)
			level := contentBuildTerrain(t, lib, h, site)
			layPendingForTest(level)
			out[fmt.Sprintf("site/%s/s%d", mapID, seed)] = derelictLayout(level)
			found++
		}
	}
	if found < 4 {
		t.Errorf("found %d history sites with a wreck, want 4", found)
	}
	return out
}

// Every wreck class, the abandoned station and worlds with a wreck build
// what dev built for the same seed, with the looks they roll and with every
// look forced to the worst (derelict and consuming, so the growths are
// laid), and to a clean standard hull.
func TestDerelictLayoutUnchanged(t *testing.T) {
	if testing.Short() {
		t.Skip("builds stations and sites")
	}
	if os.Getenv("LP_WRITE_DERELICT_GOLDEN") != "" {
		got := derelictLayouts(t)
		b, _ := json.MarshalIndent(got, "", " ")
		if err := os.MkdirAll(filepath.Dir(derelictGolden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(derelictGolden, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %d cases", len(got))
		return
	}
	b, err := os.ReadFile(derelictGolden)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	for _, mode := range derelictForceModes {
		t.Run(mode, func(t *testing.T) {
			forceDerelictLooks(t, mode)
			got := derelictLayouts(t)
			if len(got) != len(want) {
				t.Errorf("%d cases, the golden has %d", len(got), len(want))
			}
			var keys []string
			for k := range want {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if got[k] != want[k] {
					t.Errorf("%s: the layout differs from dev's", k)
				}
			}
		})
	}
}
