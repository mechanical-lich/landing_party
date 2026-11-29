package game

import (
	"log"
	"math/rand"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// A wild patch (a scenario's wild_patch: the hive scenarios'
// exterminate_xenos and troid_outbreak) is a wild Mother Plant on a disc of
// lichen. The plant is a rooted scripted creature (data/scripts/hive/
// wild_mother.basic: it shoots what comes near); this file places it and
// spawns its Crawlers. It has no director and is never a faction: it does
// not research, build, raid, launch seeds or spread its lichen. Its
// Crawlers mature on their own through the wild life cycle (hatchling →
// stage2 → stage3, the kin of the plant's blueprint prefix). Killing it
// stops the spawning; what it spawned lives on.

// wildPatchOriginKey is the level's origin flag for the plant's tile.
const wildPatchOriginKey = "wild_patch"

// Defaults for a wild_patch block that leaves them out.
const (
	wildPatchCap    = 8
	wildPatchEvery  = 900
	wildPatchRadius = 5
	// wildPatchBand is how many steps past the nearest fit a calm site's
	// plant may stand.
	wildPatchBand = 40
)

func wildPatchDefaults(wp *scenario.WildPatch) (cap, every, radius, minDist int) {
	cap, every, radius, minDist = wp.Cap, wp.EveryTicks, wp.Radius, wp.MinDistance
	if cap <= 0 {
		cap = wildPatchCap
	}
	if every <= 0 {
		every = wildPatchEvery
	}
	if radius <= 0 {
		radius = wildPatchRadius
	}
	if minDist <= 0 {
		b := generation.Budget()
		minDist = b.HazardKeepOut + b.LandingHalf
	}
	return
}

// wildWalkable is a tile a body can cross: open ground, or a door in a wall
// (the landing camp's airlock).
func wildWalkable(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil || t.IsWater() || world.IsSpaceTile(t) {
		return false
	}
	if !t.IsSolid() {
		return true
	}
	if e := level.GetSolidEntityAt(x, y, z); e != nil && e.HasComponent(rlcomponents.Door) {
		return true
	}
	return false
}

// campReach is how far round the colony's start the walk search begins: the
// camp a setup script carves (7x7) can open onto rock (docs/brainstorm/
// todo.md, "Start camps can open onto rock"), and the party digs out of it,
// so the open ground just outside it counts as reached.
const campReach = 6

// reachableFrom is every tile on deck z walkable from the colony's camp
// round (sx, sy) (campReach), with its step distance (8-neighbour).
func reachableFrom(level *world.Level, sx, sy, z int) map[[2]int]int {
	out := map[[2]int]int{}
	var queue [][2]int
	for dy := -campReach; dy <= campReach; dy++ {
		for dx := -campReach; dx <= campReach; dx++ {
			if wildWalkable(level, sx+dx, sy+dy, z) {
				p := [2]int{sx + dx, sy + dy}
				out[p] = max(absI(dx), absI(dy))
				queue = append(queue, p)
			}
		}
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		d := out[p]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				q := [2]int{p[0] + dx, p[1] + dy}
				if _, seen := out[q]; seen || (dx == 0 && dy == 0) {
					continue
				}
				if !wildWalkable(level, q[0], q[1], z) {
					continue
				}
				out[q] = d + 1
				queue = append(queue, q)
			}
		}
	}
	return out
}

// wildPatchSite picks the plant's tile: walkable from the colony's camp
// (sx, sy, sz), standable, at least minDist from the start and outside the
// landing reserve's keep-out, with most of its patch open ground; nearest
// the chapter's origin when the history left one, else a random pick among
// the fits within wildPatchBand steps of the nearest. Falls back to the
// farthest reachable tile.
func wildPatchSite(level *world.Level, rng *rand.Rand, sx, sy, sz, radius, minDist int) (int, int, bool) {
	reach := reachableFrom(level, sx, sy, sz)
	if len(reach) == 0 {
		return 0, 0, false
	}
	ox, oy, _, hasOrigin := generation.Origin(level, generation.ChapterOrigin)
	keep := generation.Budget().HazardKeepOut
	open := func(x, y int) int {
		n := 0
		for dy := -radius; dy <= radius; dy++ {
			for dx := -radius; dx <= radius; dx++ {
				if _, ok := reach[[2]int{x + dx, y + dy}]; ok {
					n++
				}
			}
		}
		return n
	}
	want := (2*radius + 1) * (2*radius + 1) * 2 / 3
	var fits [][2]int
	near := 1 << 30
	far, farD := [2]int{}, -1
	for p, d := range reach {
		cheb := max(absI(p[0]-sx), absI(p[1]-sy))
		if !isStandable(level, p[0], p[1], sz) {
			continue
		}
		if d > farD || (d == farD && (p[0] < far[0] || (p[0] == far[0] && p[1] < far[1]))) {
			far, farD = p, d
		}
		if cheb < minDist || landingKeepOut(level, p[0], p[1]) < keep || onStamp(level, p[0], p[1], radius) {
			continue
		}
		fits = append(fits, p)
		near = min(near, d)
	}
	// Map order is random: sort for a seed-stable pick.
	sortPoints(fits)
	if hasOrigin {
		best, bestD := -1, 1<<30
		for i, p := range fits {
			if d := max(absI(p[0]-ox), absI(p[1]-oy)); d < bestD && open(p[0], p[1]) >= want {
				best, bestD = i, d
			}
		}
		if best >= 0 {
			return fits[best][0], fits[best][1], true
		}
	}
	// A calm site: within a walk of the keep-out, not across the map.
	var band [][2]int
	for _, p := range fits {
		if reach[p] <= near+wildPatchBand {
			band = append(band, p)
		}
	}
	if len(band) > 0 {
		fits = band
	}
	for tries := 0; tries < 200 && len(fits) > 0; tries++ {
		p := fits[rng.Intn(len(fits))]
		if open(p[0], p[1]) >= want {
			return p[0], p[1], true
		}
	}
	if len(fits) > 0 {
		p := fits[rng.Intn(len(fits))]
		return p[0], p[1], true
	}
	if farD > 0 {
		return far[0], far[1], true
	}
	return 0, 0, false
}

// wildPatchNear is the standable tile walkable from (ox, oy) on deck z with
// the most open ground round it among those nearest the origin (within 3
// steps of the nearest): a station module's plant.
func wildPatchNear(level *world.Level, ox, oy, z, radius int) (int, int, bool) {
	reach := reachableFrom(level, ox, oy, z)
	best, bestD, bestOpen := [2]int{}, 1<<30, -1
	pts := make([][2]int, 0, len(reach))
	for p := range reach {
		pts = append(pts, p)
	}
	sortPoints(pts)
	nearest := 1 << 30
	for _, p := range pts {
		if isStandable(level, p[0], p[1], z) {
			nearest = min(nearest, max(absI(p[0]-ox), absI(p[1]-oy)))
		}
	}
	for _, p := range pts {
		if !isStandable(level, p[0], p[1], z) {
			continue
		}
		d := max(absI(p[0]-ox), absI(p[1]-oy))
		if d > nearest+3 {
			continue
		}
		open := 0
		for dy := -radius; dy <= radius; dy++ {
			for dx := -radius; dx <= radius; dx++ {
				if _, ok := reach[[2]int{p[0] + dx, p[1] + dy}]; ok {
					open++
				}
			}
		}
		if open > bestOpen || (open == bestOpen && d < bestD) {
			best, bestD, bestOpen = p, d, open
		}
	}
	return best[0], best[1], bestOpen >= 0
}

// onStamp reports whether a patch of radius r round (x, y) overlaps a stamp
// already on the level (a history's ruin, a hive presence's nest).
func onStamp(level *world.Level, x, y, r int) bool {
	for _, f := range level.StampFootprints {
		if x+r >= f[0] && x-r < f[0]+f[2] && y+r >= f[1] && y-r < f[1]+f[3] {
			return true
		}
	}
	return false
}

// landingKeepOut is how far (x, y) lies outside the landing reserve box, a
// large number on a level with none.
func landingKeepOut(level *world.Level, x, y int) int {
	lx, ly, _, ok := generation.Landing(level)
	if !ok {
		return 1 << 20
	}
	return max(absI(x-lx), absI(y-ly)) - generation.Budget().LandingHalf
}

// sortPoints orders ps by y, then x (row-major), so a pick from them is
// the same every run.
func sortPoints(ps [][2]int) {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i][1] != ps[j][1] {
			return ps[i][1] < ps[j][1]
		}
		return ps[i][0] < ps[j][0]
	})
}

// placeWildPatch places sc's wild patch on a fresh level: the lichen disc,
// the plant at its centre, its starting creatures on the lichen, the
// plant's tile kept as the wild_patch origin flag. (sx, sy, sz) is the
// colony's start. A level that already has the flag (a reload) is left as
// it is.
func placeWildPatch(level *world.Level, sc *scenario.Scenario, sx, sy, sz int, seed int64) bool {
	if sc == nil || sc.WildPatch == nil || level == nil {
		return false
	}
	if _, _, _, ok := generation.Origin(level, wildPatchOriginKey); ok {
		return false
	}
	wp := sc.WildPatch
	_, _, radius, minDist := wildPatchDefaults(wp)
	rng := rand.New(rand.NewSource(seed ^ 0x5eedfa7c))
	x, y, ok := 0, 0, false
	if ox, oy, oz, has := generation.Origin(level, generation.ChapterOrigin); has && len(level.Modules) > 0 && oz != sz {
		// A station whose chapter is on another deck: the plant grows in
		// the chapter's module, off the dock's deck.
		x, y, ok = wildPatchNear(level, ox, oy, oz, radius)
		sz = oz
	} else {
		x, y, ok = wildPatchSite(level, rng, sx, sy, sz, radius, minDist)
	}
	if !ok {
		log.Printf("[wild] %s: no site for the wild patch", sc.ID)
		return false
	}
	layWildLichen(level, x, y, sz, radius)
	m, err := factory.Create(wp.Mother, x, y, sz)
	if err != nil {
		log.Printf("[wild] %s: %v", wp.Mother, err)
		return false
	}
	clearSolidAt(level, x, y, sz)
	level.AddEntity(m)
	generation.SetOrigin(level, wildPatchOriginKey, x, y, sz)
	level.StampFootprints = append(level.StampFootprints, [6]int{x - radius, y - radius, 2*radius + 1, 2*radius + 1, x, y})
	keys := make([]string, 0, len(wp.Start))
	for bp := range wp.Start {
		keys = append(keys, bp)
	}
	sort.Strings(keys)
	for _, bp := range keys {
		for i := 0; i < wp.Start[bp]; i++ {
			tx, ty, ok := spawnTile(level, x, y, sz)
			if !ok {
				break
			}
			if e, err := factory.Create(bp, tx, ty, sz); err == nil {
				level.AddEntity(e)
			}
		}
	}
	return true
}

// layWildLichen lays lichen on the walkable ground within r (a disc) of the
// plant.
func layWildLichen(level *world.Level, cx, cy, cz, r int) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy > r*r+r {
				continue
			}
			x, y := cx+dx, cy+dy
			t := level.GetTilePtr(x, y, cz)
			if t == nil || t.IsSolid() || t.IsWater() || t.Floor.IsEmpty() || world.IsSpaceTile(t) {
				continue
			}
			level.SetFloor(x, y, cz, resinTile, world.TileVariantAt(resinTile, x, y, cz))
		}
	}
}

// clearSolidAt removes a non-creature solid thing (a tree, a rock) on the
// plant's tile.
func clearSolidAt(level *world.Level, x, y, z int) {
	if e := level.GetSolidEntityAt(x, y, z); e != nil && !e.HasComponent(rlcomponents.Health) {
		level.RemoveEntity(e)
	}
}

// wildMothers are the living wild Mother Plants on level (sc's mother
// blueprint, belonging to no settlement).
func wildMothers(level *world.Level, bp string) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == bp && !e.HasComponent(rlcomponents.Dead) && !settledKin(e) {
				out = append(out, e)
			}
		}
	}
	return out
}

func settledKin(e *ecs.Entity) bool {
	k := components.KinOf(e)
	return k != nil && (k.Settlement != "" || k.Presence != "")
}

// wildKinCount is how many living wild bodies of the plant's line are on
// level: every blueprint with mother's prefix but the plant itself, pods
// included, split pods and settled bodies (a hive presence's crew) not.
func wildKinCount(level *world.Level, mother string) int {
	i := strings.IndexByte(mother, '_')
	if i <= 0 {
		return 0
	}
	prefix := mother[:i+1]
	n := 0
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || e.Blueprint == mother || !strings.HasPrefix(e.Blueprint, prefix) {
				continue
			}
			if e.HasComponent(rlcomponents.Dead) || e.HasComponent(rlcomponents.Inanimate) || settledKin(e) {
				continue
			}
			n++
		}
	}
	return n
}

// stepWildPatch spawns the wild Mother Plants' Crawlers on a tick: every
// every_ticks each living plant spawns one on the lichen beside it while
// fewer than cap of its line are alive.
func stepWildPatch(level *world.Level, sc *scenario.Scenario, tick int) {
	if sc == nil || sc.WildPatch == nil || level == nil {
		return
	}
	wp := sc.WildPatch
	cap, every, _, _ := wildPatchDefaults(wp)
	if tick <= 0 || tick%every != 0 {
		return
	}
	mothers := wildMothers(level, wp.Mother)
	if len(mothers) == 0 {
		return
	}
	n := wildKinCount(level, wp.Mother)
	for _, m := range mothers {
		if n >= cap {
			return
		}
		pc, ok := entityPos(m)
		if !ok {
			continue
		}
		x, y, ok := spawnTile(level, pc.GetX(), pc.GetY(), pc.GetZ())
		if !ok {
			continue
		}
		e, err := factory.Create(wp.Spawn, x, y, pc.GetZ())
		if err != nil {
			continue
		}
		level.AddEntity(e)
		n++
	}
}

// stepWildPatches is the live level's wild patch step.
func (s *MainState) stepWildPatches() {
	stepWildPatch(s.level, s.scenario, s.tick)
}
