package game

import (
	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Derelicts stage 1 (derelicts_corruption_plan.md, "As built (stage 1)"):
// every make's tiles, doors, fixtures and growths wired, the scripts build
// each make, decay and corruption, the roll is the seed's own, and a rolled
// place saves and loads.

// derelictSheets opens the sheets of data/assets.json by key, cached.
type derelictSheets struct {
	t      *testing.T
	paths  map[string]string
	images map[string]image.Image
}

func newDerelictSheets(t *testing.T) *derelictSheets {
	t.Helper()
	b, err := os.ReadFile("data/assets.json")
	if err != nil {
		t.Fatal(err)
	}
	var paths map[string]string
	if err := json.Unmarshal(b, &paths); err != nil {
		t.Fatal(err)
	}
	return &derelictSheets{t: t, paths: paths, images: map[string]image.Image{}}
}

func (s *derelictSheets) image(key string) image.Image {
	s.t.Helper()
	if img, ok := s.images[key]; ok {
		return img
	}
	path := s.paths[key]
	if path == "" {
		s.t.Fatalf("sheet %q is not in data/assets.json", key)
	}
	f, err := os.Open(path)
	if err != nil {
		s.t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		s.t.Fatalf("%s: %v", path, err)
	}
	s.images[key] = img
	return img
}

// filled reports whether the 32x32 cell at (x, y) of the sheet is inside it
// and has a drawn pixel.
func (s *derelictSheets) filled(key string, x, y int) bool {
	img := s.image(key)
	r := image.Rect(x, y, x+32, y+32)
	if !r.In(img.Bounds()) {
		return false
	}
	for yy := r.Min.Y; yy < r.Max.Y; yy++ {
		for xx := r.Min.X; xx < r.Max.X; xx++ {
			if _, _, _, a := img.At(xx, yy).RGBA(); a > 0 {
				return true
			}
		}
	}
	return false
}

// Every make of both kinds has its wall, floor and door at every state,
// each cell inside its sheet and drawn; every growth is drawn; every
// fixture on a sheet with looks is drawn in each look, the look's sheet the
// size of its own.
func TestDerelictSheetCells(t *testing.T) {
	d := derelict.Get()
	if !d.Ready() {
		t.Fatal("data/derelicts.json did not load")
	}
	sheets := newDerelictSheets(t)
	tiles := 0
	for _, kind := range []string{derelict.Ship, derelict.Station} {
		for _, mk := range d.Makes(kind) {
			for st := 0; st < derelict.States(kind); st++ {
				for _, name := range []string{derelict.WallTile(kind, mk, st), derelict.FloorTile(kind, mk, st)} {
					i, ok := world.TileNameToIndex[name]
					if !ok {
						t.Errorf("no tile %s", name)
						continue
					}
					def := world.TileDefinitions[i]
					if !strings.HasPrefix(def.Description, "DRAFT.") || def.Label == "" {
						t.Errorf("%s: label %q, description %q", name, def.Label, def.Description)
					}
					base := world.TileDefinitions[world.TileNameToIndex[def.Base]]
					if def.Base == "" || def.Solid != base.Solid || def.Layer != base.Layer || def.AutoTile != base.AutoTile || def.MixID != base.MixID {
						t.Errorf("%s: not a look of %q", name, def.Base)
					}
					for _, v := range def.Variants {
						if !sheets.filled(def.Resource, v.SpriteX, v.SpriteY) {
							t.Errorf("%s variant %d: %s (%d,%d) empty or outside", name, v.Variant, def.Resource, v.SpriteX, v.SpriteY)
						}
					}
					tiles++
				}
				bp := derelict.DoorBlueprint(kind, mk, st)
				e, err := factory.Create(bp, 0, 0, 0)
				if err != nil || !e.HasComponent(rlcomponents.Door) {
					t.Errorf("no door %s: %v", bp, err)
					continue
				}
				ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
				dc := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
				if !sheets.filled(ac.Resource, ac.SpriteX, ac.SpriteY) || !sheets.filled(ac.Resource, dc.OpenedSpriteX, dc.OpenedSpriteY) {
					t.Errorf("%s: %s closed (%d,%d) or open (%d,%d) empty", bp, ac.Resource, ac.SpriteX, ac.SpriteY, dc.OpenedSpriteX, dc.OpenedSpriteY)
				}
			}
		}
	}
	if want := (7*4 + 4*7) * 2; tiles != want || len(d.ShipMakes) != 7 || len(d.StationShells) != 4 {
		t.Errorf("%d tiles of %d makes and %d shells, want %d of 7 and 4", tiles, len(d.ShipMakes), len(d.StationShells), want)
	}
	for _, g := range d.Growths() {
		e, err := factory.Create(g, 0, 0, 0)
		if err != nil {
			t.Errorf("growth %s: %v", g, err)
			continue
		}
		ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
		if !sheets.filled(ac.Resource, ac.SpriteX, ac.SpriteY) || e.HasComponent(rlcomponents.Solid) || !e.HasComponent(rlcomponents.Inanimate) {
			t.Errorf("growth %s: %s (%d,%d), solid %v", g, ac.Resource, ac.SpriteX, ac.SpriteY, e.HasComponent(rlcomponents.Solid))
		}
	}
	if n := len(d.Growths()); n != 8 {
		t.Errorf("%d growths, want the 8 drawn", n)
	}
	// Fixtures: every blueprint on a sheet with looks, in each look.
	for sheet, looks := range d.FixtureLooks {
		own := sheets.image(sheet).Bounds()
		for _, l := range looks {
			if b := sheets.image(sheet + "_" + l).Bounds(); b != own {
				t.Errorf("%s_%s is %v, its sheet %v", sheet, l, b, own)
			}
		}
	}
	for _, f := range []string{"doors", "furniture", "workbenches", "expedition", "gate", "ship_stations"} {
		b, err := os.ReadFile(filepath.Join("data", "blueprints", "structures", f+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Fatal(err)
		}
		for id := range raw {
			e, err := factory.Create(id, 0, 0, 0)
			if err != nil || !e.HasComponent(components.Appearance) {
				continue
			}
			ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
			for _, l := range d.FixtureLooks[ac.Resource] {
				if sheets.filled(ac.Resource, ac.SpriteX, ac.SpriteY) && !sheets.filled(ac.Resource+"_"+l, ac.SpriteX, ac.SpriteY) {
					t.Errorf("%s: no %s look at %s (%d,%d)", id, l, ac.Resource, ac.SpriteX, ac.SpriteY)
				}
			}
		}
	}
}

// A place's look is its seed's: the same seed rolls the same look, the roll
// draws nothing from the game's global source, and over many seeds the
// odds are the data's (corruption in about one place in five, consuming
// rare, the builder make rare).
func TestDerelictRoll(t *testing.T) {
	seedGlobalRand(t, 77)
	want := rand.Int63()
	seedGlobalRand(t, 77)
	for seed := int64(0); seed < 50; seed++ {
		if a, b := derelict.RollShip("freighter", seed), derelict.RollShip("freighter", seed); a != b {
			t.Errorf("seed %d: %v then %v", seed, a, b)
		}
		if a, b := derelict.RollStation("research", 1, seed), derelict.RollStation("research", 1, seed); a != b || a.Decay < derelict.Stained {
			t.Errorf("station seed %d: %v then %v", seed, a, b)
		}
	}
	if got := rand.Int63(); got != want {
		t.Error("rolling a look drew from the global source")
	}
	const n = 20000
	corrupt, consuming, builder, makes := 0, 0, 0, map[string]int{}
	for seed := int64(0); seed < n; seed++ {
		l := derelict.RollShip("", seed)
		makes[l.Make]++
		if l.Corruption > derelict.None {
			corrupt++
		}
		if l.Corruption == derelict.Consuming {
			consuming++
		}
		if l.Make == "builder" {
			builder++
		}
	}
	if p := float64(corrupt) / n; p < 0.18 || p > 0.22 {
		t.Errorf("corrupted %.3f of places, want about 0.2", p)
	}
	if p := float64(consuming) / n; p > 0.03 {
		t.Errorf("consuming %.3f of places, want rare", p)
	}
	if p := float64(builder) / n; p > 0.03 {
		t.Errorf("builder make %.3f of places, want rare", p)
	}
	if len(makes) != 7 {
		t.Errorf("makes rolled: %v", makes)
	}
	// A given make changes the make only.
	for seed := int64(0); seed < 20; seed++ {
		a := derelict.RollShip("scout", seed)
		b := derelict.Override(a, map[string]any{"make": "liner"})
		if b.Make != "liner" || b.Decay != a.Decay || b.Corruption != a.Corruption {
			t.Errorf("seed %d: %v overridden to %v", seed, a, b)
		}
	}
}

// derelictTiles counts the hull tiles in the rect on z by name.
func derelictTiles(level *world.Level, x, y, w, h, z int) map[string]int {
	out := map[string]int{}
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			t := level.GetTilePtr(xx, yy, z)
			for _, s := range []rllayeredSlot{{t.Floor.Type, t.Floor.IsEmpty()}, {t.Middle.Type, t.Middle.IsEmpty()}} {
				if !s.empty {
					if n := world.TileIndexToName[s.typ]; world.TileBase(n) == derelict.HullWall || world.TileBase(n) == derelict.HullFloor {
						out[n]++
					}
				}
			}
		}
	}
	return out
}

type rllayeredSlot struct {
	typ   int
	empty bool
}

// derelictEntities sorts what stands in the rect: growths, doors by sheet,
// fixtures by sheet.
func derelictEntities(level *world.Level, x, y, w, h int) (growths int, sheets map[string]int) {
	sheets = map[string]int{}
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			pc, ok := entityPos(e)
			if !ok || pc.GetX() < x || pc.GetY() < y || pc.GetX() >= x+w || pc.GetY() >= y+h {
				continue
			}
			if strings.HasPrefix(e.Blueprint, "growth_") {
				growths++
				continue
			}
			if e.HasComponent(components.Appearance) {
				sheets[e.GetComponent(components.Appearance).(*components.AppearanceComponent).Resource]++
			}
		}
	}
	return growths, sheets
}

// crashed_ship builds every make at every decay and corruption: only its
// make's tiles, its doors the make's, its fixtures derelict from failing on
// and corrupt where the growth is, growths only when corrupted, and the
// worst state drawn the place's level.
func TestDerelictWrecksBuildEveryLook(t *testing.T) {
	loreLoadData(t)
	d := derelict.Get()
	const w, h = 29, 15
	for _, mk := range d.ShipMakes {
		for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
			for c := derelict.None; c <= derelict.Consuming; c++ {
				what := fmt.Sprintf("%s decay %d corruption %d", mk, decay, c)
				// Docked (frame station): only then has a wreck doors, its
				// hangar's blast doors.
				p := map[string]any{"class": "warship", "damage": 0.0, "crew": "dead", "frame": "station", "make": mk, "decay": float64(decay), "corruption": float64(c)}
				level, z := contentBuild(t, "crashed_ship", w, h, p, 7, "*")
				derelict.LayPending(level)
				const m = 4
				worst := 0
				for name := range derelictTiles(level, m, m, w, h, z) {
					var st int
					if _, err := fmt.Sscanf(name[strings.LastIndex(name, "_")+1:], "%d", &st); err != nil || !strings.HasPrefix(name, "ship_"+mk+"_") {
						t.Errorf("%s: tile %s", what, name)
						continue
					}
					worst = max(worst, st)
				}
				if worst != c {
					t.Errorf("%s: worst tile state %d", what, worst)
				}
				growths, sheets := derelictEntities(level, m, m, w, h)
				if (growths > 0) != (c > 0) {
					t.Errorf("%s: %d growths", what, growths)
				}
				if sheets["ship_doors"] == 0 || sheets["colony_structures"]+sheets["colony_structures_derelict"]+sheets["colony_structures_corrupt"] == 0 {
					t.Errorf("%s: no make's door or no fixture: %v", what, sheets)
				}
				switch {
				case c == derelict.Consuming && (sheets["colony_structures"] > 0 || sheets["colony_structures_corrupt"] == 0):
					t.Errorf("%s: a fixture out of the growth: %v", what, sheets)
				case c == derelict.None && decay >= derelict.Failing && (sheets["colony_structures"] > 0 || sheets["colony_structures_corrupt"] > 0):
					t.Errorf("%s: fixtures not derelict: %v", what, sheets)
				case c == derelict.None && decay < derelict.Failing && sheets["colony_structures"] == 0:
					t.Errorf("%s: fixtures not as built: %v", what, sheets)
				}
			}
		}
	}
	// looks "none" (a rival's living ship) and the saucer keep the plain hull.
	for _, p := range []map[string]any{{"class": "freighter", "looks": "none", "corruption": 3.0}, {"class": "saucer", "corruption": 3.0}} {
		level, z := contentBuild(t, "crashed_ship", 29, 17, p, 3, "*")
		for name := range derelictTiles(level, 4, 4, 29, 17, z) {
			if name != derelict.HullWall && name != derelict.HullFloor {
				t.Errorf("%v: tile %s", p, name)
			}
		}
	}
}

// The abandoned station builds every shell at every decay and its worst
// corruption: its decks restyled to the shell, a docked wreck's hull its
// own, growths only when corrupted.
func TestDerelictStationBuildsEveryLook(t *testing.T) {
	if testing.Short() {
		t.Skip("builds stations")
	}
	loreLoadData(t)
	plan := generation.DefaultStationPlan(5, 3)
	plan.Wreck = &generation.PlanWreck{W: 25, H: 13, Params: map[string]any{"class": "freighter", "damage": 1.0, "make": "scrap"}}
	for _, shell := range derelict.Get().StationShells {
		for _, look := range [][2]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {2, 3}} {
			what := fmt.Sprintf("%s decay %d corruption %d", shell, look[0], look[1])
			tp := map[string]any{generation.StationPlanParam: plan.ToParam(), "make": shell, "decay": float64(look[0]), "corruption": float64(look[1])}
			level, err := generation.BuildWorld(generation.BuildWorldOptions{Width: 110, Height: 90, Depth: 3, Seed: 5, Terrain: "station", TerrainParams: tp})
			if err != nil {
				t.Fatal(err)
			}
			got := generation.DressStation(level, tp, 5)
			if got.Make != shell || got.Decay != look[0] || got.Corruption != look[1] {
				t.Fatalf("%s: dressed as %v", what, got)
			}
			derelict.LayPending(level)
			names := map[string]int{}
			for z := 0; z < level.GetDepth(); z++ {
				for k, v := range derelictTiles(level, 0, 0, level.GetWidth(), level.GetHeight(), z) {
					names[k] += v
				}
			}
			worst, wreck := 0, 0
			for name, n := range names {
				var st int
				switch {
				case strings.HasPrefix(name, "ship_scrap_"):
					wreck += n
				case strings.HasPrefix(name, "station_"+shell+"_"):
					fmt.Sscanf(name[strings.LastIndex(name, "_")+1:], "%d", &st)
					worst = max(worst, st)
				default:
					t.Errorf("%s: %d of %s", what, n, name)
				}
			}
			want := look[0]
			if look[1] > 0 {
				want = derelict.Derelict + look[1]
			}
			if worst != want || wreck == 0 {
				t.Errorf("%s: worst state %d (want %d), %d wreck tiles", what, worst, want, wreck)
			}
			growths, _ := derelictEntities(level, 0, 0, level.GetWidth(), level.GetHeight())
			if (growths > 0) != (look[1] > 0) {
				t.Errorf("%s: %d growths", what, growths)
			}
		}
	}
}

// A spawn rule that names hull_floor holds on a station's restyled floor,
// and the hover panel reads a look by its label.
func TestDerelictTilesCountAsTheirBase(t *testing.T) {
	r := scenario.SpawnRule{SpawnRate: 10, Tiles: []string{"hull_floor"}}
	for _, name := range []string{"hull_floor", "station_research_floor_2", "ship_liner_floor_3"} {
		if !r.Matches(name, 0, 0, 0) {
			t.Errorf("%s does not count as hull_floor", name)
		}
	}
	if r.Matches("ship_liner_wall_0", 0, 0, 0) {
		t.Error("a wall counts as hull_floor")
	}
	def := world.TileDefinitions[world.TileNameToIndex["ship_liner_floor_2"]]
	if def.DisplayName() != "Liner deck, overgrown" {
		t.Errorf("hover reads %q", def.DisplayName())
	}
}

// A rolled place saves and loads as it was: its tiles by name, its doors'
// and fixtures' sheets, its growths. The level's save has no new field (the
// look is its tiles and sheets), so the campaign stays at version 21: a
// place built before this stage loads as it was, the standard make, clean,
// uncorrupted.
func TestDerelictSaveLoad(t *testing.T) {
	loreLoadData(t)
	if campaign.CampaignVersion != 21 {
		t.Errorf("campaign version %d: this stage needs no new one", campaign.CampaignVersion)
	}
	snap := func(level *world.Level) string {
		var b strings.Builder
		for z := 0; z < level.GetDepth(); z++ {
			for y := 0; y < level.GetHeight(); y++ {
				for x := 0; x < level.GetWidth(); x++ {
					t := level.GetTilePtr(x, y, z)
					fmt.Fprint(&b, world.TileIndexToName[t.Floor.Type], "/", world.TileIndexToName[t.Middle.Type], ";")
				}
			}
		}
		var ents []string
		for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
			for _, e := range list {
				if pc, ok := entityPos(e); ok && e.HasComponent(components.Appearance) {
					ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
					s := fmt.Sprint(e.Blueprint, pc.GetX(), pc.GetY(), pc.GetZ(), ac.Resource, ac.SpriteX, ac.SpriteY)
					if e.HasComponent(rlcomponents.Door) {
						dc := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
						s += fmt.Sprint(" door", dc.OpenedSpriteX, dc.OpenedSpriteY)
					}
					ents = append(ents, s)
				}
			}
		}
		sort.Strings(ents)
		return b.String() + strings.Join(ents, "|")
	}
	dir := t.TempDir()
	for i, p := range []map[string]any{
		{"class": "warship", "damage": 1.0, "make": "liner", "decay": 3.0, "corruption": 3.0},
		{"class": "warship", "damage": 1.0, "looks": "none"}, // as dev built it
	} {
		level, _ := contentBuild(t, "crashed_ship", 29, 15, p, 11, "*")
		derelict.LayPending(level)
		before := snap(level)
		file := filepath.Join(dir, fmt.Sprintf("place%d.json", i))
		if err := world.SaveLevelToFile(level, file); err != nil {
			t.Fatal(err)
		}
		loaded, err := world.LoadLevelFromFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if after := snap(loaded); after != before {
			t.Errorf("%v: differs after save and load", p)
		}
		if p["looks"] == "none" && (strings.Contains(before, "ship_standard") || strings.Contains(before, "growth_") || strings.Contains(before, "_derelict")) {
			t.Errorf("%v: an unlooked place has a look", p)
		}
	}
}
