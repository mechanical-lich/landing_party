package game

import (
	"hash/fnv"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Wild grazers (farming stage 4, docs/developer/farming.md, "Stage 4"): the
// wild animals that can be caught and kept and have no fighting AI of their
// own (the wildlife sheet's fowl, beetles, birds and the rest,
// data/blueprints/entities/wildlife.json). They are not solid and drop
// nothing when killed, so no faction hunts them and nobody is blocked by
// one; they amble about their open ground by a hash of the clock, drawing
// on no shared random source. They are Inanimate, so they sit in the
// level's static list and no system steps them: with them in the live list
// the hive soak played differently though no system acted on them (traced
// to the tick, not to the reader). A spawn does not count one as crowding
// its tile. So a site's play is the same with them as without until
// somebody catches one; caught, it loses Inanimate (workerai.KeepAnimal).

// grazeChance is the chance (percent) a wild grazer steps on a farm step.
const grazeChance = 5

// isGrazer reports whether e is a wild grazer: a creature of a kept
// species, not kept, with no AI of its own.
func isGrazer(e *ecs.Entity) bool {
	if e == nil || components.KeptOf(e) != nil || e.HasComponent(rlcomponents.Dead) ||
		e.HasComponent(components.FactionAI) || e.HasComponent(components.ScriptedAI) ||
		e.HasComponent(rlcomponents.Item) || !e.HasComponent(rlcomponents.Health) || !e.HasComponent(rlcomponents.Position) {
		return false
	}
	return lives.Get().Farm.AnimalByBlueprint(e.Blueprint) != nil
}

// stepGrazers walks the level's wild grazers a step now and then, onto
// free natural ground beside them.
func (s *MainState) stepGrazers() {
	if s.level == nil || s.tick%farmEvery != 0 || len(lives.Get().Farm.Animals) == 0 {
		return
	}
	dirs := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for _, e := range s.level.StaticEntities {
		if !isGrazer(e) {
			continue
		}
		x, y, z, ok := entityXYZ(e)
		if !ok {
			continue
		}
		h := grazeHash(e.Blueprint, x, y, s.tick)
		if int(h%100) >= grazeChance {
			continue
		}
		d := dirs[(h>>8)%4]
		nx, ny := x+d[0], y+d[1]
		if s.level.GetEntityAt(nx, ny, z) != nil || !naturalGround(s.level, nx, ny, z) {
			continue
		}
		s.level.PlaceEntity(nx, ny, z, e)
	}
}

// grazeHash mixes a grazer's kind, its tile and the tick.
func grazeHash(bp string, x, y, tick int) uint32 {
	h := fnv.New32a()
	h.Write([]byte(bp))
	v := h.Sum32() ^ uint32(x)*73856093 ^ uint32(y)*19349663 ^ uint32(tick)*2654435761
	v ^= v >> 13
	v *= 0x5bd1e995
	v ^= v >> 15
	return v
}
