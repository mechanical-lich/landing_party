package game

import (
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/world"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

// worldYield is the Star Map's hint of what a world holds: wood, fibre and
// metal, each 0..1 against the richest map type for that resource. Fibre took
// biomass's place in materials stage 2: no wild plant drops biomass any more
// (it is made in a digester). Resin has no bar: lichen blooms grow only where
// the hive spreads its lichen, which a map type does not say. The metal bar
// is labelled Ore since materials stage 3: a world holds metal ore, which a
// smelter makes metal of.
//
// It is read from the map type alone (Location.MapID), never by generating
// the level: the expected count of every scatter_entity feature (the map's own
// and each listed biome's, count..count_max averaged) times the wood or
// fibre its blueprint drops, and the expected area of every ore_vein whose
// tile is a metal (count averaged times the mean radius squared). The seed
// only rolls those counts and the map's size, so two worlds of one type read
// alike; the hint says "this kind of world", not "this exact site". What a
// history overlay adds (ruins, a fallen colony's stores) is not counted.
type worldYield struct {
	Wood, Fibre, Metal float64
}

var (
	yieldMu    sync.Mutex
	yieldByMap map[string]worldYield
)

// yieldFor is the hint for a map type; ok is false for an unknown map. The
// table is built once, on the first call after the map types have loaded.
func yieldFor(mapID string) (worldYield, bool) {
	yieldMu.Lock()
	defer yieldMu.Unlock()
	if yieldByMap == nil && len(mapdef.All()) > 0 {
		buildYieldTable()
	}
	y, ok := yieldByMap[mapID]
	return y, ok
}

// buildYieldTable estimates every map type's raw yield and scales each
// resource by its largest value across the map types.
func buildYieldTable() {
	raw := map[string]worldYield{}
	var top worldYield
	for _, md := range mapdef.All() {
		y := rawYield(md)
		raw[md.ID] = y
		top.Wood = max(top.Wood, y.Wood)
		top.Fibre = max(top.Fibre, y.Fibre)
		top.Metal = max(top.Metal, y.Metal)
	}
	scale := func(v, t float64) float64 {
		if t <= 0 {
			return 0
		}
		return v / t
	}
	yieldByMap = make(map[string]worldYield, len(raw))
	for id, y := range raw {
		yieldByMap[id] = worldYield{
			Wood:    scale(y.Wood, top.Wood),
			Fibre:   scale(y.Fibre, top.Fibre),
			Metal:   scale(y.Metal, top.Metal),
		}
	}
}

// rawYield is a map type's expected wood and fibre (items dropped) and metal
// (ore tiles, roughly) before scaling.
func rawYield(md mapdef.MapDef) worldYield {
	var y worldYield
	add := func(kind string, count, countMax int, params map[string]any) {
		n := float64(count)
		if countMax > count {
			n = float64(count+countMax) / 2
		}
		switch kind {
		case "scatter_entity":
			bp, _ := params["blueprint"].(string)
			wood, fibre := blueprintDrops(bp)
			y.Wood += n * float64(wood)
			y.Fibre += n * float64(fibre)
		case "ore_vein":
			tile, _ := params["tile"].(string)
			if tileMaterial(tile) != "metal" {
				return
			}
			r := paramNum(params, "radius", 1)
			if rm := paramNum(params, "radius_max", r); rm > r {
				r = (r + rm) / 2
			}
			y.Metal += n * r * r
		}
	}
	for _, f := range md.Features {
		add(f.Kind, f.Count, f.CountMax, f.Params)
	}
	if !md.SkipBiomeFeatures {
		ids := append([]string(nil), md.BiomeMap.Biomes...)
		if md.BiomeMap.Single != "" {
			ids = append(ids, md.BiomeMap.Single)
		}
		for _, id := range ids {
			if b := generation.GetBiome(id); b != nil {
				for _, f := range b.Features {
					add(f.Kind, f.Count, f.CountMax, f.Params)
				}
			}
		}
	}
	return y
}

// blueprintDrops counts the wood and the fibre a blueprint drops.
func blueprintDrops(bp string) (wood, fibre int) {
	if bp == "" || !factory.BlueprintExists(bp) {
		return 0, 0
	}
	e := factory.GetBlueprint(bp)
	if e == nil || !e.HasComponent(components.Drops) {
		return 0, 0
	}
	for _, it := range e.GetComponent(components.Drops).(*components.DropsComponent).Items {
		switch it {
		case "wood":
			wood++
		case "fibre":
			fibre++
		}
	}
	return wood, fibre
}

func tileMaterial(name string) string {
	i, ok := world.TileNameToIndex[name]
	if !ok || i < 0 || i >= len(world.TileDefinitions) {
		return ""
	}
	return world.TileDefinitions[i].Material
}

func paramNum(params map[string]any, key string, def float64) float64 {
	switch v := params[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	}
	return def
}

// yieldWord is a bar's reading in a word (the vmtest state and the player
// guide). DRAFT thresholds.
func yieldWord(v float64) string {
	switch {
	case v <= 0:
		return "none" // DRAFT
	case v < 0.34:
		return "scarce" // DRAFT
	case v < 0.67:
		return "some" // DRAFT
	}
	return "rich" // DRAFT
}

// yieldGraphH is the height drawYieldGraph takes: a label row, the bars and
// a gap.
const yieldGraphH = 14 + 6 + 6

var (
	yieldWoodColor    = color.RGBA{190, 135, 80, 255}
	yieldFibreColor   = color.RGBA{120, 200, 95, 255}
	yieldMetalColor   = color.RGBA{170, 185, 205, 255}
	yieldTrackColor   = color.RGBA{40, 50, 65, 255}
	yieldNoneColor    = color.RGBA{90, 100, 115, 255}
)

// drawYieldGraph draws the world's wood, fibre and metal hint as three
// labelled bars side by side and returns the y below them. A resource the
// world lacks has a dim label over an empty track. It draws nothing (and
// returns y) for a map type it does not know or when it would run past maxY.
func drawYieldGraph(screen *ebiten.Image, mapID string, x, y, w, maxY int) int {
	yl, ok := yieldFor(mapID)
	if !ok || y+yieldGraphH > maxY {
		return y
	}
	const gap, barH = 10, 6
	colW := (w - 2*gap) / 3
	if colW > 80 {
		colW = 80
	}
	rows := []struct {
		label string
		v     float64
		col   color.RGBA
	}{
		{"Wood", yl.Wood, yieldWoodColor},          // DRAFT
		{"Fibre", yl.Fibre, yieldFibreColor},       // DRAFT
		{"Ore", yl.Metal, yieldMetalColor},         // DRAFT: metal ore (smelted into metal since materials stage 3)
	}
	for i, r := range rows {
		cx := x + i*(colW+gap)
		lc := dashBodyColor
		if r.v <= 0 {
			lc = yieldNoneColor
		}
		mlge_text.Draw(screen, r.label, 11, cx, y, lc)
		bx, by := float32(cx), float32(y+14)
		vector.DrawFilledRect(screen, bx, by, float32(colW), barH, yieldTrackColor, false)
		if fill := float32(min(max(r.v, 0), 1)) * float32(colW); fill > 0 {
			vector.DrawFilledRect(screen, bx, by, max(fill, 3), barH, r.col, false)
		}
	}
	return y + yieldGraphH
}
