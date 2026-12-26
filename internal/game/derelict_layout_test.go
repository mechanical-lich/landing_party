package game

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The stage 1 golden (testdata/derelict_layout_golden.json) was written on
// dev c8b7b7a by this file's stage 1 version with LP_WRITE_DERELICT_GOLDEN=1
// and the hooks of helpers_derelict_test.go made no-ops (dev has no looks):
// the layout, solidity, loot and inhabitants every case built there. It is
// no longer written; see TestDerelictLayoutUnchanged for what it checks now.

const derelictGolden = "internal/game/testdata/derelict_layout_golden.json"

// derelictLayout is a level's layout as a digest: each tile's floor and
// middle by their base names (a look counts as the tile it is a look of) and
// its solidity, the rooms and modules, and every entity but the growths by
// blueprint, place, name, contents and door state. Looks are left out.
func derelictLayout(level *world.Level) string {
	return derelictDigest(level, nil)
}

// goldenCrops are the crops whose wild plants the goldens were written with
// (farming stage 2's). A crop added since (farming stage 4) scatters its
// wild plant from a random stream of its own, after everything else, so it
// adds a plant to a world without moving anything; the digest leaves those
// plants out, as it leaves out the growths.
var goldenCrops = map[string]bool{"grain": true, "tuber": true, "gourd": true}

// newerWildCrop reports whether bp is the wild plant of a crop newer than
// the goldens.
func newerWildCrop(bp string) bool {
	for _, c := range lives.Get().Farm.Crops {
		if c.Wild == bp && !goldenCrops[c.ID] {
			return true
		}
	}
	return false
}

// derelictOutside is the digest of everything outside the level's decayed
// places (stage 2): what a wreck's decay must leave as it was.
func derelictOutside(level *world.Level) string {
	places := level.DecayedPlaces
	return derelictDigest(level, func(x, y, z int) bool {
		for _, p := range places {
			if z == p.Z && x >= p.X && y >= p.Y && x < p.X+p.W && y < p.Y+p.H {
				return false
			}
		}
		return true
	})
}

// derelictDigest digests the tiles and entities keep takes (nil: all), and
// the rooms and modules when it takes all.
func derelictDigest(level *world.Level, keep func(x, y, z int) bool) string {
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
				if keep != nil && !keep(x, y, z) {
					continue
				}
				t := level.GetTilePtr(x, y, z)
				fmt.Fprintf(h, "%s/%s/%v;", name(t.Floor.Type, t.Floor.IsEmpty()), name(t.Middle.Type, t.Middle.IsEmpty()), t.IsSolid())
			}
		}
	}
	if keep == nil {
		rooms := append([]string(nil), fmt.Sprint(level.Rooms))
		fmt.Fprint(h, rooms, level.Modules)
	}
	var ents []string
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || strings.HasPrefix(e.Blueprint, "growth_") || newerWildCrop(e.Blueprint) {
				continue
			}
			var b strings.Builder
			b.WriteString(e.Blueprint)
			if pc, ok := entityPos(e); ok {
				if keep != nil && !keep(pc.GetX(), pc.GetY(), pc.GetZ()) {
					continue
				}
				fmt.Fprint(&b, " ", pc.GetX(), ",", pc.GetY(), ",", pc.GetZ())
			}
			if e.HasComponent(rlcomponents.Description) {
				fmt.Fprint(&b, " ", e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name)
			}
			if e.HasComponent(components.Storage) {
				var items []string
				for _, it := range e.GetComponent(components.Storage).(*components.StorageComponent).Items {
					if it.Blueprint == "medicine" {
						continue // added since the goldens (wounds stage 3), from a stream of its own
					}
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
	full, _ := derelictLayoutsBoth(t)
	return full
}

// derelictLayoutsBoth is every case's digest and the digest of what lies
// outside its decayed places.
func derelictLayoutsBoth(t *testing.T) (map[string]string, map[string]string) {
	t.Helper()
	sitescripttest.LoadData(t)
	out := map[string]string{}
	outside := map[string]string{}
	for _, c := range derelictWreckCases() {
		// A crew's names come from the global source.
		seedGlobalRand(t, c.seed)
		level := sitescripttest.FlatLevel(t, c.w+10, c.h+10)
		if err := sitescript.RunStructure(level, "crashed_ship", 5, 5, c.w, c.h, c.params, c.seed); err != nil {
			t.Fatal(err)
		}
		layPendingForTest(level)
		out[c.key] = derelictLayout(level)
		outside[c.key] = derelictOutside(level)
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
		level := sitescripttest.BuildTerrain(t, lib, h, site)
		tp := map[string]any{}
		if ev := h.Evidence(lib, site); ev.Station != nil {
			tp[generation.StationPlanParam] = ev.Station.ToParam()
		}
		dressStationForTest(level, tp, site.Seed)
		layPendingForTest(level)
		out[fmt.Sprintf("station/s%d", seed)] = derelictLayout(level)
		outside[fmt.Sprintf("station/s%d", seed)] = derelictOutside(level)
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
			level := sitescripttest.BuildTerrain(t, lib, h, site)
			layPendingForTest(level)
			out[fmt.Sprintf("site/%s/s%d", mapID, seed)] = derelictLayout(level)
			outside[fmt.Sprintf("site/%s/s%d", mapID, seed)] = derelictOutside(level)
			found++
		}
	}
	if found < 4 {
		t.Errorf("found %d history sites with a wreck, want 4", found)
	}
	return out, outside
}

// Derelicts stage 2 gives decay rules (derelicts_corruption_plan.md, "As
// built (stage 2)"), so a place's layout, doors, loot and inhabitants now
// change with its decay, on purpose. What still holds, checked here:
//
//   - At clean decay, on the frame its plan names, with the two things only
//     a clean place gains switched off (a live grid and woken defences,
//     checked apart in derelict_decay_test.go), every wreck class, the
//     abandoned station and worlds with a wreck build exactly what dev
//     built for the same seed (the stage 1 golden, written on dev c8b7b7a),
//     whatever make and corruption they roll.
//   - At every decay and as rolled, everything on a site outside its
//     wrecks (other features, wildlife, deposits) is exactly what the clean
//     build has, so exactly dev's.
//   - The same seed builds the same place at every decay: the stage 2
//     golden (testdata/derelict_decay_golden.json), written on this branch
//     with LP_WRITE_DERELICT_GOLDEN=1, pins each.
func TestDerelictLayoutUnchanged(t *testing.T) {
	if testing.Short() {
		t.Skip("builds stations and sites")
	}
	b, err := os.ReadFile(derelictGolden)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	var devOutside map[string]string
	t.Run("clean_is_dev", func(t *testing.T) {
		forceDerelictDecay(t, derelict.Clean)
		cleanAsDev(t)
		got, outside := derelictLayoutsBoth(t)
		devOutside = outside
		derelictCompare(t, got, want, "the layout differs from dev's")
	})
	if devOutside == nil {
		t.Fatal("no clean build")
	}
	modes := []string{"rolled", "stained", "failing", "derelict", "worst"}
	decayGot := map[string]string{}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			forceDerelictMode(t, mode)
			full, outside := derelictLayoutsBoth(t)
			for k, v := range full {
				decayGot[mode+"/"+k] = v
			}
			// Stations are the whole site: only wreck cases have an outside.
			for k, v := range devOutside {
				if strings.HasPrefix(k, "station/") {
					continue
				}
				if outside[k] != v {
					t.Errorf("%s: outside its wrecks, the site differs from the clean build", k)
				}
			}
		})
	}
	if os.Getenv("LP_WRITE_DERELICT_GOLDEN") != "" {
		b, _ := json.MarshalIndent(decayGot, "", " ")
		if err := os.WriteFile(derelictDecayGolden, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %d cases", len(decayGot))
		return
	}
	b, err = os.ReadFile(derelictDecayGolden)
	if err != nil {
		t.Fatal(err)
	}
	var wantDecay map[string]string
	if err := json.Unmarshal(b, &wantDecay); err != nil {
		t.Fatal(err)
	}
	derelictCompare(t, decayGot, wantDecay, "the place differs from the stage 2 golden for its seed")
}

// derelictDecayGolden pins every case at every decay mode (stage 2).
const derelictDecayGolden = "internal/game/testdata/derelict_decay_golden.json"

func derelictCompare(t *testing.T, got, want map[string]string, msg string) {
	t.Helper()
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
			t.Errorf("%s: %s", k, msg)
		}
	}
}
