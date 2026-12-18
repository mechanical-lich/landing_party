package game

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Decay never takes what a run needs (derelicts_corruption_plan.md, "As
// built (stage 2)"): on every kind of place, at every decay, on 50 seeds, a
// colonist with no suit reaches from the way in everything the run needs
// and the stairs. A dead door counts as passable (an ordinary colonist can
// force it); a keycard door only once the keycard is reached, the bridge's
// powered door only once the generator is; a breach, space and a shut door
// nobody owns do not.

const derelictReachSeeds = 50

// reachCell is a tile.
type reachCell struct{ x, y, z int }

// derelictReach is every tile a colonist with no suit reaches from starts,
// through stairs, with the keycard's and the grid's doors open when keyOK
// and powerOK.
func derelictReach(level *world.Level, starts []reachCell, keyOK, powerOK bool) map[reachCell]bool {
	return derelictReachForce(level, starts, keyOK, powerOK, true)
}

// derelictReachForce is derelictReach with dead doors forced or not.
func derelictReachForce(level *world.Level, starts []reachCell, keyOK, powerOK, force bool) map[reachCell]bool {
	pass := func(c reachCell) bool {
		if !derelict.Walkable(level, c.x, c.y, c.z) && !creatureBlocks(level, c) {
			return false
		}
		var buf []*ecs.Entity
		level.GetEntitiesAt(c.x, c.y, c.z, &buf)
		for _, e := range buf {
			if !e.HasComponent(rlcomponents.Door) {
				continue
			}
			d := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
			switch {
			case d.Open:
			case derelict.IsDeadDoor(e):
				if !force {
					return false
				}
			case d.Locked && d.KeyId != "":
				if !keyOK {
					return false
				}
			case e.HasComponent(components.Powered):
				if !powerOK {
					return false
				}
			case d.Locked:
				return false
			case d.OwnedBy == "" && e.HasComponent(rlcomponents.Solid):
				return false // nobody's door: it opens for nobody
			}
		}
		return true
	}
	seen := map[reachCell]bool{}
	var queue []reachCell
	for _, s := range starts {
		if pass(s) && !seen[s] {
			seen[s] = true
			queue = append(queue, s)
		}
	}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		next := []reachCell{{c.x + 1, c.y, c.z}, {c.x - 1, c.y, c.z}, {c.x, c.y + 1, c.z}, {c.x, c.y - 1, c.z}}
		if t := level.GetTilePtr(c.x, c.y, c.z); t != nil && !t.Middle.IsEmpty() {
			switch world.TileDefinitions[t.Middle.Type].Name {
			case "stairs_up":
				next = append(next, reachCell{c.x, c.y, c.z + 1})
			case "stairs_down":
				next = append(next, reachCell{c.x, c.y, c.z - 1})
			}
		}
		for _, n := range next {
			if !seen[n] && pass(n) {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return seen
}

// rlentityName is an entity's name.
func rlentityName(e *ecs.Entity) string {
	if e == nil || !e.HasComponent(rlcomponents.Description) {
		return ""
	}
	return e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
}

// creatureBlocks reports whether only a creature stands in the way at c (a
// chapter's dormant enforcer in a corridor): it moves or is killed, so the
// tile is no wall.
func creatureBlocks(level *world.Level, c reachCell) bool {
	t := level.GetTilePtr(c.x, c.y, c.z)
	if t == nil || t.Floor.IsEmpty() || world.IsSpaceTile(t) || !t.Middle.IsEmpty() && t.IsSolid() {
		return false
	}
	e := level.GetSolidEntityAt(c.x, c.y, c.z)
	return e != nil && e.HasComponent(rlcomponents.Health) && !e.HasComponent(rlcomponents.Inanimate)
}

// reachedNear reports whether a colonist reaches (x, y, z) or a tile beside
// it (where it works a fixture from).
func reachedNear(seen map[reachCell]bool, x, y, z int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if seen[reachCell{x + dx, y + dy, z}] {
				return true
			}
		}
	}
	return false
}

// rectReached reports whether any tile of the rect is reached.
func rectReached(seen map[reachCell]bool, x, y, z, w, h int) bool {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			if seen[reachCell{xx, yy, z}] {
				return true
			}
		}
	}
	return false
}

// derelictTally is one place's effect in play.
type derelictTally struct {
	loot, defences, rooms, reached, open, breached, deadDoors, lights, lit, live, doors int
}

// lootUnits counts what the containers among ents hold (a stack's
// quantity).
func lootUnits(ents []*ecs.Entity) int {
	n := 0
	for _, e := range ents {
		if e == nil || !e.HasComponent(components.Storage) {
			continue
		}
		for _, it := range e.GetComponent(components.Storage).(*components.StorageComponent).Items {
			q := 1
			if it.HasComponent(components.Material) {
				q = max(1, it.GetComponent(components.Material).(*components.MaterialComponent).Quantity)
			}
			n += q
		}
	}
	return n
}

// moduleBreached reports whether most of a module is open to space.
func moduleBreached(level *world.Level, m world.Module) bool {
	space, all := 0, 0
	for y := m.Y + 1; y < m.Y+m.H-1; y++ {
		for x := m.X + 1; x < m.X+m.W-1; x++ {
			all++
			if t := level.GetTilePtr(x, y, m.Z); t != nil && world.IsSpaceTile(t) {
				space++
			}
		}
	}
	return all > 0 && space*2 > all
}

// stationReachProblems is what a station's colonists cannot reach that a
// run needs, and its tally.
func stationReachProblems(level *world.Level) ([]string, derelictTally) {
	var problems []string
	var tally derelictTally
	dock := level.ModuleByID("dock")
	if dock == nil {
		return []string{"no dock"}, tally
	}
	var starts []reachCell
	for y := dock.Y + 1; y < dock.Y+dock.H-1; y++ {
		for x := dock.X + 1; x < dock.X+dock.W-1; x++ {
			starts = append(starts, reachCell{x, y, dock.Z})
		}
	}
	// The keycard and the generator open the rest, each once reached.
	keyOK, powerOK := false, false
	seen := derelictReach(level, starts, false, false)
	for {
		k, p := keyOK, powerOK
		for _, e := range append(append([]*ecs.Entity(nil), level.Entities...), level.StaticEntities...) {
			pc, ok := entityPos(e)
			if !ok {
				continue
			}
			switch {
			case e.Blueprint == generation.StationKeycard && reachedNear(seen, pc.GetX(), pc.GetY(), pc.GetZ()):
				k = true
			case strings.HasPrefix(e.Blueprint, "station_generator") && reachedNear(seen, pc.GetX(), pc.GetY(), pc.GetZ()):
				p = true
			}
		}
		if k == keyOK && p == powerOK {
			break
		}
		keyOK, powerOK = k, p
		seen = derelictReach(level, starts, keyOK, powerOK)
	}
	for z := 0; z < level.GetDepth(); z++ {
		for y := 0; y < level.GetHeight(); y++ {
			for x := 0; x < level.GetWidth(); x++ {
				t := level.GetTilePtr(x, y, z)
				if t == nil || t.Middle.IsEmpty() {
					continue
				}
				if n := world.TileDefinitions[t.Middle.Type].Name; (n == "stairs_up" || n == "stairs_down") && !seen[reachCell{x, y, z}] {
					problems = append(problems, fmt.Sprintf("stairs at %d,%d,%d", x, y, z))
				}
			}
		}
	}
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			pc, ok := entityPos(e)
			if !ok {
				continue
			}
			x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
			need := strings.HasPrefix(e.Blueprint, "station_generator") || e.Blueprint == generation.StationKeycard ||
				e.HasComponent(components.Datapad) && e.GetComponent(components.Datapad).(*components.DatapadComponent).Log ||
				e.HasComponent(components.QuestTarget)
			if need && !reachedNear(seen, x, y, z) {
				problems = append(problems, fmt.Sprintf("%s at %d,%d,%d", e.Blueprint, x, y, z))
			}
			if e.Blueprint == "sentry_turret" {
				tally.defences++
			}
		}
	}
	unforced := derelictReachForce(level, starts, keyOK, powerOK, false)
	if level.Flags["power:main"+generation.FoundSuffix] == 1.0 {
		tally.live++
	}
	inRect := func(e *ecs.Entity, m *world.Module) bool {
		pc, ok := entityPos(e)
		return ok && m != nil && pc.GetZ() == m.Z && pc.GetX() >= m.X && pc.GetY() >= m.Y && pc.GetX() < m.X+m.W && pc.GetY() < m.Y+m.H
	}
	wreck := level.ModuleByID(generation.WreckModule)
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e != nil && !inRect(e, dock) && !inRect(e, wreck) {
				tally.loot += lootUnits([]*ecs.Entity{e})
			}
			if derelict.IsDeadDoor(e) {
				tally.deadDoors++
			}
			if e != nil && e.Blueprint == "station_light" {
				tally.lights++
				if !strings.HasSuffix(rlentityName(e), derelict.DeadSuffix) {
					tally.lit++
				}
			}
		}
	}
	// The tally counts every named room of the station (its modules and
	// its bays), not the dock's or a docked wreck's.
	within := func(r world.Room, m *world.Module) bool {
		return m != nil && r.Z == m.Z && r.X >= m.X && r.Y >= m.Y && r.X+r.W <= m.X+m.W && r.Y+r.H <= m.Y+m.H
	}
	for _, r := range level.Rooms {
		if within(r, dock) || within(r, level.ModuleByID(generation.WreckModule)) {
			continue
		}
		rm := world.Module{X: r.X, Y: r.Y, Z: r.Z, W: r.W, H: r.H}
		tally.rooms++
		if moduleBreached(level, rm) {
			tally.breached++
			continue
		}
		if rectReached(unforced, r.X+1, r.Y+1, r.Z, r.W-2, r.H-2) {
			tally.open++
		}
		if rectReached(seen, r.X+1, r.Y+1, r.Z, r.W-2, r.H-2) {
			tally.reached++
		}
	}
	for _, m := range level.Modules {
		if m.Kind == "dock" || m.Kind == generation.WreckModule {
			continue
		}
		if rectReached(seen, m.X+1, m.Y+1, m.Z, m.W-2, m.H-2) || moduleBreached(level, m) {
			continue
		}
		{
			problems = append(problems, fmt.Sprintf("module %s (%s) at %d,%d,%d", m.ID, m.Kind, m.X, m.Y, m.Z))
		}
	}
	return problems, tally
}

// wreckReachProblems is what a colonist walking up to a wreck on open
// ground cannot reach that a run needs (its live crew's leader, its
// sleepers), and its tally.
func wreckReachProblems(level *world.Level, p world.PendingPlace) ([]string, derelictTally) {
	var problems []string
	var tally derelictTally
	seen := derelictReach(level, []reachCell{{0, 0, p.Z}}, true, true)
	ents := derelict.EntitiesIn(level, p.X, p.Y, p.Z, p.W, p.H)
	tally.loot = lootUnits(ents)
	for _, e := range ents {
		if derelict.IsDeadDoor(e) {
			tally.deadDoors++
		}
		if e.Blueprint == "airlock" {
			tally.doors++
		}
		if e.Blueprint == "work_light" {
			tally.lights++
			if !strings.HasSuffix(rlentityName(e), derelict.DeadSuffix) {
				tally.lit++
			}
		}
		pc, _ := entityPos(e)
		if (e.HasComponent(components.QuestTarget) || derelict.IsSleeper(e)) && !reachedNear(seen, pc.GetX(), pc.GetY(), pc.GetZ()) {
			problems = append(problems, fmt.Sprintf("%s at %d,%d", e.Blueprint, pc.GetX(), pc.GetY()))
		}
		if e.Blueprint == "sentry_turret" {
			tally.defences++
		}
	}
	for _, r := range level.Rooms {
		if r.Z != p.Z || r.X < p.X || r.Y < p.Y || r.X+r.W > p.X+p.W || r.Y+r.H > p.Y+p.H {
			continue
		}
		tally.rooms++
		if rectReached(seen, r.X+1, r.Y+1, r.Z, r.W-2, r.H-2) {
			tally.reached++
			tally.open++
		}
	}
	return problems, tally
}

// derelictWreckKinds are the wrecks a run meets: every class, a rival lost
// to a bad hop (its sleepers aboard) and a mission's derelict.
var derelictWreckKinds = []struct {
	name   string
	w, h   int
	params map[string]any
}{
	{"scout", 13, 9, map[string]any{"class": "scout"}},
	{"freighter", 29, 15, map[string]any{"class": "freighter"}},
	{"colony", 31, 17, map[string]any{"class": "colony"}},
	{"warship", 29, 15, map[string]any{"class": "warship"}},
	{"mothership", 60, 60, map[string]any{"class": "mothership"}},
	{"hop", 25, 13, map[string]any{"class": "freighter", "crew": "dead", "occupants": "cryo", "damage": "1"}},
	{"mission", 29, 15, map[string]any{"class": "colony", "crew": "dead", "occupants": "none"}},
}

// derelictTable is the averages a test gathers, by kind and decay.
type derelictTable struct {
	mu   sync.Mutex
	sums map[string]*[4]derelictTally
	n    map[string]*[4]int
}

func (dt *derelictTable) add(kind string, decay int, t derelictTally) {
	dt.mu.Lock()
	defer dt.mu.Unlock()
	if dt.sums == nil {
		dt.sums, dt.n = map[string]*[4]derelictTally{}, map[string]*[4]int{}
	}
	if dt.sums[kind] == nil {
		dt.sums[kind], dt.n[kind] = &[4]derelictTally{}, &[4]int{}
	}
	s := &dt.sums[kind][decay]
	s.loot += t.loot
	s.defences += t.defences
	s.rooms += t.rooms
	s.reached += t.reached
	s.open += t.open
	s.breached += t.breached
	s.deadDoors += t.deadDoors
	s.lights += t.lights
	s.lit += t.lit
	s.live += t.live
	if t.doors > 0 {
		s.doors++
	}
	dt.n[kind][decay]++
}

// withDoors is a wreck kind's share with doors ("-" for a station, whose
// dock always has its airlocks).
func withDoors(kind string, doors, n int) string {
	if kind == "station" || n == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(doors)/float64(n))
}

func (dt *derelictTable) String() string {
	var b strings.Builder
	b.WriteString("| Place | Decay | Loot (units) | Defences | Power on found | Lights lit | With doors | Dead doors | Rooms | Breached | Open without forcing | Reachable |\n|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	kinds := make([]string, 0, len(dt.sums))
	for k := range dt.sums {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	names := []string{"clean", "stained", "failing", "derelict"}
	for _, k := range kinds {
		for d := 0; d < 4; d++ {
			n := dt.n[k][d]
			if n == 0 {
				continue
			}
			s := dt.sums[k][d]
			pct := func(a, b int) string {
				if b == 0 {
					return "-"
				}
				return fmt.Sprintf("%.0f%%", 100*float64(a)/float64(b))
			}
			f := float64(n)
			fmt.Fprintf(&b, "| %s | %s | %.1f | %.2f | %s | %s | %s | %.1f | %.1f | %.1f | %s | %s |\n", k, names[d], float64(s.loot)/f, float64(s.defences)/f,
				pct(s.live, n), pct(s.lit, s.lights), withDoors(k, s.doors, n), float64(s.deadDoors)/f, float64(s.rooms)/f, float64(s.breached)/f, pct(s.open, s.rooms), pct(s.reached, s.rooms))
		}
	}
	return b.String()
}

// Every kind of place, at every decay, on 50 seeds: nothing a run needs is
// out of reach without a suit. Logs the effect in play by level (go test
// -v): the average loot, defences and rooms reached of each kind, on a
// site that is not quiet.
func TestDerelictReachable(t *testing.T) {
	if testing.Short() {
		t.Skip("builds 200 stations and 1400 wrecks")
	}
	sitescripttest.LoadData(t)
	lib, err := history.DefaultLibrary()
	if err != nil {
		t.Fatal(err)
	}
	var table derelictTable
	for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
		forceDerelictDecay(t, decay)
		// Wrecks, on open ground on a site that wakes its defences.
		for _, k := range derelictWreckKinds {
			for seed := int64(1); seed <= derelictReachSeeds; seed++ {
				p := map[string]any{"purpose": "cargo", "holds": "ship_cargo"}
				for kk, v := range k.params {
					p[kk] = v
				}
				if _, ok := p["damage"]; !ok {
					p["damage"] = fmt.Sprint(seed % 4)
				}
				if k.name == "mission" {
					p["damage"] = fmt.Sprint(2 + seed%2)
				}
				if _, ok := p["crew"]; !ok {
					p["crew"] = []string{"dead", "alive"}[seed%2]
				}
				seedGlobalRand(t, seed)
				level := sitescripttest.FlatLevel(t, k.w+10, k.h+10)
				level.Flags["tier"] = "threat"
				if err := sitescript.RunStructure(level, "crashed_ship", 5, 5, k.w, k.h, p, seed); err != nil {
					t.Fatal(err)
				}
				layPendingForTest(level)
				if len(level.DecayedPlaces) != 1 {
					t.Fatalf("%s s%d: %d places decayed", k.name, seed, len(level.DecayedPlaces))
				}
				problems, tally := wreckReachProblems(level, level.DecayedPlaces[0])
				for _, pr := range problems {
					t.Errorf("%s wreck, decay %d, seed %d: %s out of reach", k.name, decay, seed, pr)
				}
				table.add("wreck "+k.name, decay, tally)
			}
		}
		// Stations, from their histories, every frame among them.
		var errs []string
		for seed := int64(1); seed <= derelictReachSeeds; seed++ {
			func(seed int64) {
				h := history.New(seed * 7919)
				site, err := h.BindSite(lib, "abandoned_station", h.Seed+131)
				if err != nil {
					errs = append(errs, err.Error())
					return
				}
				level, err := sitescripttest.BuildTerrainErr(lib, h, site)
				if err != nil {
					errs = append(errs, err.Error())
					return
				}
				level.Flags["tier"] = "threat"
				tp := map[string]any{}
				if ev := h.Evidence(lib, site); ev.Station != nil {
					tp[generation.StationPlanParam] = ev.Station.ToParam()
				}
				generation.DressStation(level, tp, site.Seed)
				derelict.LayPending(level)
				problems, tally := stationReachProblems(level)
				for _, pr := range problems {
					errs = append(errs, fmt.Sprintf("station, decay %d, seed %d: %s out of reach", decay, seed, pr))
				}
				table.add("station", decay, tally)
			}(seed)
		}
		sort.Strings(errs)
		for _, e := range errs {
			t.Error(e)
		}
	}
	t.Logf("Effect in play over %d seeds, by level:\n%s", derelictReachSeeds, table.String())
}
