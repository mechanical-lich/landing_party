package game

import (
	"hash/fnv"
	"math/rand"
	"sort"
	"strconv"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Spawnables (the full soaks' food; owner, 2026-12-06): a site's biomes
// list what may appear on their open natural ground while it is played,
// plants and wildlife (data/biomes, "spawnables"). Each is checked once an
// hour of the campaign clock: under its Max standing in the biome's
// columns, PerDay on average appear, on natural ground (the ground the
// biome paints, never a player's or a faction's built floor), nothing on
// the tile or beside it. Every check draws from a source of its own,
// seeded by the site's seed, the biome, the blueprint and the hour (as the
// wild crops' stream is: generation.PlaceStreamFeatures), so a seed plays
// the same each run and nothing else's random draws move.

// spawnCheckTicks is how often (ticks of the campaign clock) a site's
// spawnables are checked: an hour of a person's day.
const spawnCheckTicks = 750

// spawnTries is how many columns a spawn tries before it gives up.
const spawnTries = 30

// stepSpawnables runs the hour's spawn check, once an hour. A level the
// game master keeps quiet (the ship, a test's) spawns nothing.
func (s *MainState) stepSpawnables() {
	if s.level == nil || s.level.BiomeMap == nil || s.gm.suppressSpawns {
		return
	}
	hour := gatherNow(s.level) / spawnCheckTicks
	if hour == s.spawnHour {
		return
	}
	s.spawnHour = hour
	spawnHour(s.level, s.settlementCfg.Seed, hour, &s.spawnCols)
}

// spawnHour is one hour's check on level, whose generation seed is seed.
// cols caches each biome's columns (the biome map never changes).
func spawnHour(level *world.Level, seed int64, hour int, cols *map[string][][2]int) {
	if *cols == nil {
		*cols = map[string][][2]int{}
		for _, id := range levelBiomes(level) {
			if b := generation.GetBiome(id); b != nil && len(b.Spawnables) > 0 {
				(*cols)[id] = level.ColumnsWithBiome(id)
			}
		}
	}
	ids := make([]string, 0, len(*cols))
	for id := range *cols {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return
	}
	standing := standingByBiome(level)
	for _, id := range ids {
		b := generation.GetBiome(id)
		for _, sp := range b.Spawnables {
			have := standing[id][sp.Blueprint]
			if have >= sp.Max || !factory.BlueprintExists(sp.Blueprint) {
				continue
			}
			rng := spawnRand(seed, id, sp.Blueprint, hour)
			want := sp.PerDay * spawnCheckTicks / float64(lives.TicksPerDay)
			n := int(want)
			if rng.Float64() < want-float64(n) {
				n++
			}
			for i := 0; i < min(n, sp.Max-have); i++ {
				spawnOne(level, (*cols)[id], sp.Blueprint, rng)
			}
		}
	}
}

// spawnRand is a check's own source: the site's seed mixed with an FNV hash
// of the biome, blueprint and hour.
func spawnRand(seed int64, biome, bp string, hour int) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte("spawn:" + biome + ":" + bp + ":" + strconv.Itoa(hour)))
	return rand.New(rand.NewSource(seed ^ int64(h.Sum64())))
}

// spawnOne puts bp on a free tile of natural ground in one of cols, trying
// spawnTries columns.
func spawnOne(level *world.Level, cols [][2]int, bp string, rng *rand.Rand) bool {
	if len(cols) == 0 {
		return false
	}
	for i := 0; i < spawnTries; i++ {
		c := cols[rng.Intn(len(cols))]
		z := level.GetSurfaceZ(c[0], c[1])
		if z < 0 || !naturalGround(level, c[0], c[1], z) || crowded(level, c[0], c[1], z) {
			continue
		}
		e, err := factory.Create(bp, c[0], c[1], z)
		if err != nil {
			return false
		}
		level.AddEntity(e)
		return true
	}
	return false
}

// crowded reports whether anything stands on (x, y, z) or a tile beside
// it: a spawn never closes a doorway or walls a worker in.
func crowded(level *world.Level, x, y, z int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if e := level.GetEntityAt(x+dx, y+dy, z); e != nil && !isGrazer(e) { // a grazer wanders off
				return true
			}
		}
	}
	return false
}

// naturalGround reports whether (x, y, z) is open ground of its column's
// biome as the biome painted it: its floor (or tile) one of the biome's
// surface tiles, nothing solid or water on it. A built floor, a wall, a
// hive's resin or a road is not. A level with no biome map, or a column of
// no biome, has no say: natural.
func naturalGround(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil || t.IsSolid() || t.IsWater() || world.IsSpaceTile(t) {
		return false
	}
	if level.BiomeMap == nil {
		return true
	}
	b := generation.GetBiome(level.GetBiome(x, y))
	if b == nil {
		return true // a column of no biome (a test's level, a station): no say
	}
	name := ""
	if !t.Floor.IsEmpty() {
		name = world.TileIndexToName[t.Floor.Type]
	}
	if !t.Middle.IsEmpty() && !world.TileDefinitions[t.Middle.Type].Air {
		return false // something stands in the tile's middle: built or grown
	}
	for _, r := range b.Rules {
		if r.Kind != "surface" {
			continue
		}
		if name != "" && (name == r.Tile || name == r.Floor) {
			return true
		}
	}
	return false
}

// levelBiomes is the biomes level's columns hold, sorted.
func levelBiomes(level *world.Level) []string {
	seen := map[string]bool{}
	for _, id := range level.BiomeMap {
		if id != "" {
			seen[id] = true
		}
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// standingByBiome counts the living things standing on level by the biome
// of their column and blueprint (a felled tree's stump is not its tree; a
// dead creature is not counted).
func standingByBiome(level *world.Level) map[string]map[string]int {
	out := map[string]map[string]int{}
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if e == nil || e.HasComponent(rlcomponents.Dead) || e.HasComponent(rlcomponents.Item) {
				continue
			}
			if e.HasComponent(components.Settlement) {
				continue // a colony's own
			}
			if components.KeptOf(e) != nil {
				continue // a kept animal is no longer the wild's (farming stage 3)
			}
			x, y, _, ok := entityXYZ(e)
			if !ok {
				continue
			}
			id := level.GetBiome(x, y)
			if out[id] == nil {
				out[id] = map[string]int{}
			}
			out[id][e.Blueprint]++
		}
	}
	return out
}
