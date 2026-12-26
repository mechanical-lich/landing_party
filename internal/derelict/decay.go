package derelict

// Decay in play (derelicts_corruption_plan.md, stage 2; docs/developer/lore.md,
// "Derelict decay"): what a place's decay does to its power, doors,
// breaches, defences, loot and sleepers. A wreck's decay waits for the
// level to be built (Queue, run by LayPending), so nothing a later feature
// of the same site finds has moved; the station's is laid by its primer
// (internal/generation) through the helpers here. Every roll draws from the
// place's own source, salted apart from its look's and its growth's.

import (
	"math/rand"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// DecaySalt seeds a place's decay ("Rust").
const DecaySalt = 0x52757374

// ForceBuild is the hidden buildable a dead door's force order builds
// (data/build.json): it opens the door where it stands.
const ForceBuild = "force_door"

// BreachTile is the hull breach middle (hull_breach_plan.md).
const BreachTile = "hull_breach"

// Dead and forced name suffixes (DRAFT).
const (
	DeadSuffix   = " (dead)"
	ForcedSuffix = " (forced)"
)

// DecayRules are data/derelicts.json "decay": each list by decay level.
type DecayRules struct {
	GridLivePct       map[string]int      `json:"grid_live_percent"`
	GridLiveAbandoned int                 `json:"grid_live_abandoned_percent"`
	GridLiveTrouble   int                 `json:"grid_live_trouble_percent"`
	WreckDoors        int                 `json:"wreck_doors_percent"`
	LightsPowered     []int               `json:"lights_powered_percent"`
	BridgeDoorDead    []int               `json:"bridge_door_dead_percent"`
	DoorwayWorks      []int               `json:"doorway_works"`
	DoorwayDead       []int               `json:"doorway_dead"`
	DoorwayOpen       []int               `json:"doorway_open"`
	ForceWork         int                 `json:"force_work"`
	Breached          [][2]int            `json:"breached_modules"`
	HullHoles         [][2]int            `json:"hull_holes"`
	DefenceBP         string              `json:"defence_blueprint"`
	Defences          map[string][][2]int `json:"defences"`
	DefenceHealth     []int               `json:"defence_health_percent"`
	LootKeep          []int               `json:"loot_keep_percent"`
	LootApart         []string            `json:"loot_apart"`
	OldFind           []int               `json:"old_find_percent"`
	OldFinds          []OldFind           `json:"old_finds"`
	SleepersAlive     []int               `json:"sleepers_alive_percent"`
}

// OldFind is one thing an old place may still hold.
type OldFind struct {
	Blueprint string `json:"blueprint"`
	Min       int    `json:"min"`
	Max       int    `json:"max"`
	Weight    int    `json:"weight"`
}

// Rules is the data's decay rules (empty when the data has none).
func Rules() *DecayRules {
	d := Get()
	if d.Decay == nil {
		return &DecayRules{}
	}
	return d.Decay
}

// At is a by-level list's value at decay (0 past its end).
func At(list []int, decay int) int {
	if decay < 0 || decay >= len(list) {
		return 0
	}
	return list[decay]
}

// Between draws a count in a by-level range.
func Between(rng *rand.Rand, ranges [][2]int, decay int) int {
	if decay < 0 || decay >= len(ranges) {
		return 0
	}
	r := ranges[decay]
	if r[1] <= r[0] {
		return max(r[0], 0)
	}
	return r[0] + rng.Intn(r[1]-r[0]+1)
}

// GridLiveChance is the chance (percent) a station at decay still has its
// grid live: none past clean; at clean by its purpose, less when its history
// left it abandoned or a chapter's trouble is aboard.
func (r *DecayRules) GridLiveChance(decay int, purpose string, abandoned, trouble bool) int {
	if decay != Clean || r.GridLivePct == nil {
		return 0
	}
	pct, ok := r.GridLivePct[purpose]
	if !ok {
		pct = r.GridLivePct["default"]
	}
	if abandoned {
		pct = min(pct, r.GridLiveAbandoned)
	}
	if trouble {
		pct = min(pct, r.GridLiveTrouble)
	}
	return pct
}

// gridSalt seeds the live-grid roll ("Grid").
const gridSalt = 0x47726964

// RollGridLive is whether a station's grid is live, from its own seed (a
// source of its own, so the Star Map reads it before the station is built).
func (r *DecayRules) RollGridLive(seed int64, decay int, purpose string, abandoned, trouble bool) bool {
	chance := r.GridLiveChance(decay, purpose, abandoned, trouble)
	live := rand.New(rand.NewSource(seed^gridSalt)).Intn(100) < chance
	if ForceGrid != nil && decay == Clean {
		return ForceGrid(live)
	}
	return live
}

// ForceGrid, when set (a vmtest debug command), decides whether a clean
// station's grid is live, from what was rolled.
var ForceGrid func(rolled bool) bool

// Doorway outcomes.
const (
	DoorOpen = iota
	DoorWorks
	DoorDead
)

// RollDoorway draws a doorway's door at decay: open, working or dead.
func (r *DecayRules) RollDoorway(rng *rand.Rand, decay int) int {
	switch pickIndex(rng, []int{At(r.DoorwayOpen, decay), At(r.DoorwayWorks, decay), At(r.DoorwayDead, decay)}) {
	case 1:
		return DoorWorks
	case 2:
		return DoorDead
	}
	return DoorOpen
}

// Queue lays a place's decay out for LayPending, and records it.
func Queue(level *world.Level, p world.PendingPlace) {
	if level == nil || p.W <= 0 || p.H <= 0 {
		return
	}
	level.PendingPlaces = append(level.PendingPlaces, p)
}

// QuietSite reports whether a level's site wakes no defences: a quiet
// tier, or none given (a start with no chapter, a debug stamp).
func QuietSite(level *world.Level) bool {
	tier, _ := level.Flags["tier"].(string)
	return tier == "" || tier == "quiet"
}

// layPlaces runs every queued place's decay, in the order they were laid.
func layPlaces(level *world.Level) {
	for _, p := range level.PendingPlaces {
		// Read at the end of the build: a docked hull is laid before the
		// site's flags are set.
		p.Quiet = p.Quiet || QuietSite(level)
		DecayShip(level, p)
		level.DecayedPlaces = append(level.DecayedPlaces, p)
	}
	level.PendingPlaces = nil
}

// EntitiesIn lists the entities standing in the rect on deck z, in reading
// order (a seeded stream walks them).
func EntitiesIn(level *world.Level, x, y, z, w, h int) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(rlcomponents.Position) {
				continue
			}
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			if pc.GetZ() == z && pc.GetX() >= x && pc.GetY() >= y && pc.GetX() < x+w && pc.GetY() < y+h {
				out = append(out, e)
			}
		}
	}
	SortEntities(out)
	return out
}

// SortEntities orders entities by place, then blueprint (a stable order to
// draw over).
func SortEntities(list []*ecs.Entity) {
	pos := func(e *ecs.Entity) (int, int, int) {
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		return pc.GetZ(), pc.GetY(), pc.GetX()
	}
	sort.SliceStable(list, func(i, j int) bool {
		zi, yi, xi := pos(list[i])
		zj, yj, xj := pos(list[j])
		if zi != zj {
			return zi < zj
		}
		if yi != yj {
			return yi < yj
		}
		if xi != xj {
			return xi < xj
		}
		return list[i].Blueprint < list[j].Blueprint
	})
}

// IsLight reports whether e is a light fixture decay can kill: a station
// light (on a grid) or a wreck's work light.
func IsLight(e *ecs.Entity) bool {
	return e != nil && e.HasComponent(rlcomponents.Light) && !e.HasComponent(components.Worker) &&
		(e.HasComponent(components.Powered) || e.Blueprint == "work_light")
}

// KillLight leaves a light dark for good: off its grid, its light out, its
// name marked dead.
func KillLight(e *ecs.Entity) {
	e.RemoveComponent(components.Powered)
	if e.HasComponent(rlcomponents.Light) {
		lc := e.GetComponent(rlcomponents.Light).(*rlcomponents.LightComponent)
		lc.Level = 0
	}
	markName(e, DeadSuffix)
}

// DecayLights kills each light in list but the decay's powered share.
func DecayLights(list []*ecs.Entity, rng *rand.Rand, decay int) {
	pct := At(Rules().LightsPowered, decay)
	for _, e := range list {
		if IsLight(e) && rng.Intn(100) >= pct {
			KillLight(e)
		}
	}
}

// markName adds suffix to e's name (once).
func markName(e *ecs.Entity, suffix string) {
	if !e.HasComponent(rlcomponents.Description) {
		return
	}
	dc := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent)
	base := strings.TrimSuffix(strings.TrimSuffix(dc.Name, DeadSuffix), ForcedSuffix)
	dc.Name = base + suffix
}

// KillDoor makes a door dead: shut, locked, nobody's, off any grid, and
// forceable (a Repairable whose build is ForceBuild).
func KillDoor(e *ecs.Entity) {
	if e == nil || !e.HasComponent(rlcomponents.Door) {
		return
	}
	d := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
	d.Open, d.Locked, d.OwnedBy, d.KeyId = false, true, "", ""
	if !e.HasComponent(rlcomponents.Solid) {
		e.AddComponent(&rlcomponents.SolidComponent{})
	}
	e.RemoveComponent(components.Powered)
	e.RemoveComponent(components.Repairable)
	e.AddComponent(&components.RepairableComponent{Into: ForceBuild})
	if e.HasComponent(components.Appearance) {
		e.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteX = d.ClosedSpriteX
		e.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteY = d.ClosedSpriteY
	}
	markName(e, DeadSuffix)
}

// IsDeadDoor reports whether e is a dead door waiting to be forced.
func IsDeadDoor(e *ecs.Entity) bool {
	return e != nil && e.HasComponent(rlcomponents.Door) && e.HasComponent(components.Repairable) &&
		e.GetComponent(components.Repairable).(*components.RepairableComponent).Into == ForceBuild
}

// ForceDoor forces the dead door at (x, y, z) open for faction: it stands
// open for good (jammed in its frame), and is the faction's. Reports
// whether there was one.
func ForceDoor(level *world.Level, x, y, z int, faction string) bool {
	for _, e := range EntitiesIn(level, x, y, z, 1, 1) {
		if !IsDeadDoor(e) {
			continue
		}
		d := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
		d.Locked, d.Open, d.OwnedBy, d.AutoOpened = false, true, faction, false
		e.RemoveComponent(components.Repairable)
		e.RemoveComponent(rlcomponents.Solid)
		if e.HasComponent(components.Appearance) {
			ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
			ac.SpriteX, ac.SpriteY = d.OpenedSpriteX, d.OpenedSpriteY
		}
		markName(e, ForcedSuffix)
		return true
	}
	return false
}

// KeepLoot leaves in a container what keep says survived, rolled for each item
// from rng. The items the rules name in loot_apart are rolled from a source of
// their own, of seed, so that adding them to a loot table moves nothing else in
// a place.
func KeepLoot(st *components.StorageComponent, rng *rand.Rand, seed int64, keep func(*rand.Rand) bool) {
	apart := rand.New(rand.NewSource(seed))
	kept := st.Items[:0]
	for _, it := range st.Items {
		roll := rng
		if it != nil && slices.Contains(Rules().LootApart, it.Blueprint) {
			roll = apart
		}
		if keep(roll) {
			kept = append(kept, it)
		}
	}
	for i := len(kept); i < len(st.Items); i++ {
		st.Items[i] = nil
	}
	st.Items = kept
}

// DecayLoot thins a container's stacks to the decay's share, and may leave
// an old find. Never a container someone owns.
func DecayLoot(e *ecs.Entity, rng *rand.Rand, decay int) {
	if e == nil || !e.HasComponent(components.Storage) {
		return
	}
	st := e.GetComponent(components.Storage).(*components.StorageComponent)
	r := Rules()
	keep := At(r.LootKeep, decay)
	find := rng.Intn(100) < At(r.OldFind, decay)
	pick := rng.Intn(1 << 20)
	if st.OwnedBy != "" {
		return
	}
	if len(r.LootKeep) > 0 {
		KeepLoot(st, rng, int64(pick), func(roll *rand.Rand) bool { return roll.Intn(100) < keep })
	}
	if !find || len(r.OldFinds) == 0 {
		return
	}
	total := 0
	for _, f := range r.OldFinds {
		total += max(f.Weight, 0)
	}
	if total == 0 {
		return
	}
	n := pick % total
	for _, f := range r.OldFinds {
		n -= max(f.Weight, 0)
		if n >= 0 {
			continue
		}
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		item, err := factory.Create(f.Blueprint, pc.GetX(), pc.GetY(), pc.GetZ())
		if err != nil {
			return
		}
		qty := f.Min
		if f.Max > f.Min {
			qty += (pick >> 8) % (f.Max - f.Min + 1)
		}
		if item.HasComponent(components.Material) {
			item.GetComponent(components.Material).(*components.MaterialComponent).Quantity = max(qty, 1)
		}
		st.AddItem(item)
		return
	}
}

// IsSleeper reports whether e sleeps in a cryo berth of the place (a
// mission's survivors, in their pods outside the hull, are not).
func IsSleeper(e *ecs.Entity) bool {
	if e == nil || !e.HasComponent(rlcomponents.Description) || e.HasComponent(components.QuestTarget) {
		return false
	}
	return e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name == "Cryo Sleeper"
}

// DecaySleepers leaves each sleeper alive at the decay's odds; a berth
// that failed leaves nobody.
func DecaySleepers(level *world.Level, list []*ecs.Entity, rng *rand.Rand, decay int) {
	pct := At(Rules().SleepersAlive, decay)
	for _, e := range list {
		if IsSleeper(e) && rng.Intn(100) >= pct {
			level.RemoveEntity(e)
		}
	}
}

// Walkable reports whether a colonist with no suit may stand on (x, y, z):
// a floor that is not space, nothing solid in its middle (a breach is not
// crossed), and no solid fixture but a door (a dead one can be forced).
func Walkable(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil || t.Floor.IsEmpty() || world.IsSpaceTile(t) {
		return false
	}
	if !t.Middle.IsEmpty() {
		name := world.TileDefinitions[t.Middle.Type].Name
		if name == BreachTile || t.IsSolid() {
			return false
		}
	}
	if e := level.GetSolidEntityAt(x, y, z); e != nil && !e.HasComponent(rlcomponents.Door) && !e.HasComponent(components.Worker) {
		return false
	}
	return true
}

// components counts the connected walkable regions inside the rect on z
// (4-way), with an extra cell taken as blocked.
func regionCount(level *world.Level, x, y, z, w, h int, blocked cell) int {
	seen := map[cell]bool{}
	n := 0
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			c := cell{xx, yy, z}
			if seen[c] || c == blocked || !Walkable(level, xx, yy, z) {
				continue
			}
			n++
			stack := []cell{c}
			seen[c] = true
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					q := cell{p.x + d[0], p.y + d[1], z}
					if q.x < x || q.y < y || q.x >= x+w || q.y >= y+h || seen[q] || q == blocked || !Walkable(level, q.x, q.y, z) {
						continue
					}
					seen[q] = true
					stack = append(stack, q)
				}
			}
		}
	}
	return n
}

// PlaceDefences wakes n defences on free deck tiles in the rect on z, each
// where it splits no walkable region in two, at the decay's health. ok,
// when given, says whether a tile may take one. Returns how many stand.
func PlaceDefences(level *world.Level, x, y, z, w, h, n int, rng *rand.Rand, decay int, ok func(x, y int) bool) int {
	r := Rules()
	if n <= 0 || r.DefenceBP == "" {
		return 0
	}
	var free []cell
	for yy := y + 1; yy < y+h-1; yy++ {
		for xx := x + 1; xx < x+w-1; xx++ {
			t := level.GetTilePtr(xx, yy, z)
			if t == nil || t.Floor.IsEmpty() || !t.Middle.IsEmpty() || world.IsSpaceTile(t) || level.GetEntityAt(xx, yy, z) != nil {
				continue
			}
			if world.TileBase(world.TileDefinitions[t.Floor.Type].Name) != HullFloor || (ok != nil && !ok(xx, yy)) || nearDoor(level, xx, yy, z) {
				continue
			}
			free = append(free, cell{xx, yy, z})
		}
	}
	order := rng.Perm(len(free))
	base := regionCount(level, x, y, z, w, h, cell{-1, -1, -1})
	placed := 0
	for _, i := range order {
		if placed >= n {
			break
		}
		c := free[i]
		if level.GetEntityAt(c.x, c.y, c.z) != nil || regionCount(level, x, y, z, w, h, c) > base {
			continue
		}
		e, err := factory.Create(r.DefenceBP, c.x, c.y, c.z)
		if err != nil {
			return placed
		}
		if e.HasComponent(rlcomponents.Health) {
			hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
			hc.Health = max(1, hc.MaxHealth*At(r.DefenceHealth, decay)/100)
		}
		level.AddEntity(e)
		placed++
	}
	return placed
}

// nearDoor reports whether a door stands on or beside (x, y, z).
func nearDoor(level *world.Level, x, y, z int) bool {
	for _, e := range EntitiesIn(level, x-1, y-1, z, 3, 3) {
		if e.HasComponent(rlcomponents.Door) {
			return true
		}
	}
	return false
}

// DecayShip lays a wreck's decay (Queue): its lights, holes in its hull,
// its loot, its sleepers and its defences, in that order, from its own
// source.
func DecayShip(level *world.Level, p world.PendingPlace) {
	rng := rand.New(rand.NewSource(p.Seed ^ DecaySalt))
	r := Rules()
	ents := EntitiesIn(level, p.X, p.Y, p.Z, p.W, p.H)
	DecayLights(ents, rng, p.Decay)
	// Holes: the hull's outer walls, each opening onto its own deck.
	holes := Between(rng, r.HullHoles, p.Decay)
	walls := outerWalls(level, p)
	for _, i := range rng.Perm(len(walls)) {
		if holes <= 0 {
			break
		}
		c := walls[i]
		if p.Docked {
			level.SetMiddle(c.x, c.y, c.z, BreachTile, 0)
		} else {
			level.ClearMiddle(c.x, c.y, c.z)
		}
		holes--
	}
	// Doors in its keel doorways, on some wrecks (the owner, 2026-12-15:
	// sometimes), each in its make's door and rolled as a station's doorway.
	if rng.Intn(100) < r.WreckDoors {
		for _, dw := range keelDoorways(level, p) {
			outcome := r.RollDoorway(rng, p.Decay)
			for _, c := range dw {
				wreckDoor(level, p, c, outcome)
			}
		}
	}
	for _, e := range ents {
		DecayLoot(e, rng, p.Decay)
	}
	DecaySleepers(level, ents, rng, p.Decay)
	n := Between(rng, r.Defences[Ship], p.Decay)
	if !p.Quiet {
		PlaceDefences(level, p.X, p.Y, p.Z, p.W, p.H, n, rng, p.Decay, nil)
	}
}

// outerWalls are the hull's walls with open ground (or space) on one side
// and its own deck on the other, none beside a door, in reading order.
func outerWalls(level *world.Level, p world.PendingPlace) []cell {
	isHull := func(x, y int) (floor, wall bool) {
		t := level.GetTilePtr(x, y, p.Z)
		if t == nil || t.Floor.IsEmpty() {
			return false, false
		}
		f := world.TileBase(world.TileDefinitions[t.Floor.Type].Name) == HullFloor
		w := !t.Middle.IsEmpty() && world.TileBase(world.TileDefinitions[t.Middle.Type].Name) == HullWall
		return f, w
	}
	var out []cell
	for y := p.Y; y < p.Y+p.H; y++ {
		for x := p.X; x < p.X+p.W; x++ {
			if _, w := isHull(x, y); !w {
				continue
			}
			inside, outside := false, false
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				f, w := isHull(x+d[0], y+d[1])
				switch {
				case f && !w && Walkable(level, x+d[0], y+d[1], p.Z):
					inside = true
				case !f && !w:
					outside = true
				}
			}
			if inside && outside && !nearDoor(level, x, y, p.Z) {
				out = append(out, cell{x, y, p.Z})
			}
		}
	}
	return out
}

// keelDoorways are a wreck's doorways between its sections: a run of one or
// two walkable hull tiles in a column of hull wall near the hull's middle
// row, deck either side, in reading order.
func keelDoorways(level *world.Level, p world.PendingPlace) [][]cell {
	wall := func(x, y int) bool {
		t := level.GetTilePtr(x, y, p.Z)
		return t != nil && !t.Middle.IsEmpty() && world.TileBase(world.TileDefinitions[t.Middle.Type].Name) == HullWall
	}
	deck := func(x, y int) bool {
		t := level.GetTilePtr(x, y, p.Z)
		return t != nil && !t.Floor.IsEmpty() && t.Middle.IsEmpty() &&
			world.TileBase(world.TileDefinitions[t.Floor.Type].Name) == HullFloor && level.GetSolidEntityAt(x, y, p.Z) == nil
	}
	var out [][]cell
	for x := p.X + 1; x < p.X+p.W-1; x++ {
		for y := p.Y + 1; y < p.Y+p.H-1; y++ {
			// crashed_ship cuts its keel doorways on the hull's middle row
			// (a broken keel's aft half a row out of line); a gap elsewhere
			// is a fallen wall, not a doorway.
			if mid := p.Y + p.H/2; y < mid-3 || y > mid+2 || !deck(x, y) || !wall(x, y-1) {
				continue
			}
			run := []cell{{x, y, p.Z}}
			if deck(x, y+1) && wall(x, y+2) {
				run = append(run, cell{x, y + 1, p.Z})
			} else if !wall(x, y+1) {
				continue
			}
			ok := true
			for _, c := range run {
				ok = ok && deck(c.x-1, c.y) && deck(c.x+1, c.y) && !wall(c.x-1, c.y) && !wall(c.x+1, c.y)
			}
			if ok && level.GetEntityAt(x, y, p.Z) == nil {
				out = append(out, run)
			}
		}
	}
	return out
}

// wreckDoor puts a doorway's door in a wreck: a working airlock (the
// colony's) or a dead one, drawn as its make's door at the tile's state
// (read from its floor's look); none when open.
func wreckDoor(level *world.Level, p world.PendingPlace, c cell, outcome int) {
	if outcome == DoorOpen {
		return
	}
	t := level.GetTilePtr(c.x, c.y, c.z)
	state := 0
	if t != nil && !t.Floor.IsEmpty() {
		name := world.TileDefinitions[t.Floor.Type].Name
		if i := strings.LastIndex(name, "_"); i >= 0 && strings.HasPrefix(name, p.Kind+"_") {
			if n, err := strconv.Atoi(name[i+1:]); err == nil {
				state = n
			}
		}
	}
	e, err := factory.Create("airlock", c.x, c.y, c.z)
	if err != nil || !e.HasComponent(rlcomponents.Door) {
		return
	}
	if p.Make != "" && e.HasComponent(components.Appearance) {
		restyleDoor(e, e.GetComponent(components.Appearance).(*components.AppearanceComponent), DoorBlueprint(p.Kind, p.Make, state))
	}
	if outcome == DoorWorks {
		e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).OwnedBy = "colony"
	} else {
		KillDoor(e)
	}
	level.AddEntity(e)
}
