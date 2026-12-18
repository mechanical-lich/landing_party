package game

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
	"github.com/mechanical-lich/landing_party/internal/takeapart"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// Taking things apart, stage 2 (docs/brainstorm/dismantling_plan.md, "As
// built (stage 2)"): stripping a found place of everything the order
// allows never loses what a run needs. On every kind of wreck and on
// stations, at every condition, on 50 seeds: everything the order allows is
// taken apart; every need (a quest's or mission's thing, a log, the
// keycard, the generator, a sleeper, a gate's controls) still stands, and
// what a colonist reached before (the way in, the stairs, every need) is
// still reached. The test also tallies what the stripping gives, by
// material, with no research and with all of it, and its Labourer hours:
// the measure that sets the shares.

// stripColony is the player's colony name in the strip test.
const stripColony = "Strip Colony"

// stripState is a MainState with only what the order's rules read: the
// level, the colony's name, no ship, no campaign, no research.
func stripState(level *world.Level) *MainState {
	return &MainState{level: level, settlementCfg: SettlementConfig{ColonyName: stripColony}}
}

// stripNeed reports a thing a run needs on a found place.
func stripNeed(e *ecs.Entity) bool {
	if e == nil {
		return false
	}
	if e.HasComponent(components.QuestTarget) || e.HasComponent(components.Datapad) || derelict.IsSleeper(e) {
		return true
	}
	if sp := components.StasisPodOf(e); sp != nil && (sp.Found || sp.Sleeper != nil) {
		return true
	}
	return e.Blueprint == generation.StationKeycard || strings.HasPrefix(e.Blueprint, "station_generator") ||
		strings.HasPrefix(e.Blueprint, "gate_controls")
}

// stripNeeds counts the needs on level.
func stripNeeds(level *world.Level) int {
	n := 0
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if stripNeed(e) {
				n++
			}
		}
	}
	return n
}

// stripTally is what stripping one place gave.
type stripTally struct {
	fixtures   int
	debris     int            // Fallen Plating a beaten turret left
	none, full map[string]int // by material, no research and all of it
	steps      int            // the Labourers' work steps
}

// stripPlace takes apart everything the order allows on level (in the rect,
// or the whole level for a station) and tallies it. Each fixture's return
// with all the research is rolled from the same key before it goes, so the
// two columns are of the same fixtures.
func stripPlace(t *testing.T, level *world.Level, inRect func(e *ecs.Entity) bool) stripTally {
	t.Helper()
	s := stripState(level)
	d := takeapart.Get()
	tally := stripTally{none: map[string]int{}, full: map[string]int{}}
	var list []*ecs.Entity
	list = append(list, level.Entities...)
	list = append(list, level.StaticEntities...)
	for _, e := range list {
		if e == nil || !isFixture(e) || !inRect(e) || s.takeApartWhy(e) != "" {
			continue
		}
		f := s.takeApartFound(e)
		if !f.Found {
			t.Fatalf("%s on a found place reads as the colony's", e.Blueprint)
		}
		none := d.FoundShare(d.OwnShare, f.Decay, f.Station)
		full := d.FoundShare(d.ShareFor(func(string) bool { return true }), f.Decay, f.Station)
		least := d.LeastAt(f.Decay)
		if want := s.takeApartShareOf(e); want != none {
			t.Fatalf("%s: the hover's share %v, the roll's %v", e.Blueprint, want, none)
		}
		if e.Blueprint == turretDebris {
			tally.debris++
		}
		for k, n := range workerai.TakeApartGives(e, full, least) {
			tally.full[k] += n
		}
		_, bt, _ := workerai.TakeApartCost(e.Blueprint)
		tally.steps += takeapart.Work(bt)
		for k, n := range workerai.TakeApartAt(level, e, stripColony, none, least) {
			tally.none[k] += n
		}
		tally.fixtures++
	}
	return tally
}

// beatTurrets kills every derelict sentry turret on level as a fight
// would, through the game's death hook (turretFell), and returns how many.
func beatTurrets(level *world.Level) int {
	n := 0
	for _, e := range append([]*ecs.Entity(nil), level.Entities...) {
		if e != nil && isDefence(e) {
			turretFell(level, e)
			level.RemoveEntity(e)
			n++
		}
	}
	return n
}

// stripTable sums tallies by place and condition.
type stripTable struct {
	n          map[string]*[4]int
	fixtures   map[string]*[4]int
	debris     map[string]*[4]int
	steps      map[string]*[4]int
	none, full map[string]*[4]map[string]int
}

func (st *stripTable) add(kind string, decay int, t stripTally) {
	if st.n == nil {
		st.n, st.fixtures, st.steps, st.debris = map[string]*[4]int{}, map[string]*[4]int{}, map[string]*[4]int{}, map[string]*[4]int{}
		st.none, st.full = map[string]*[4]map[string]int{}, map[string]*[4]map[string]int{}
	}
	if st.n[kind] == nil {
		st.n[kind], st.fixtures[kind], st.steps[kind], st.debris[kind] = &[4]int{}, &[4]int{}, &[4]int{}, &[4]int{}
		st.none[kind], st.full[kind] = &[4]map[string]int{}, &[4]map[string]int{}
	}
	st.n[kind][decay]++
	st.fixtures[kind][decay] += t.fixtures
	st.steps[kind][decay] += t.steps
	st.debris[kind][decay] += t.debris
	for _, side := range []struct {
		into *[4]map[string]int
		from map[string]int
	}{{st.none[kind], t.none}, {st.full[kind], t.full}} {
		if side.into[decay] == nil {
			side.into[decay] = map[string]int{}
		}
		for k, v := range side.from {
			side.into[decay][k] += v
		}
	}
}

// avg is a sum's mean over n places, as the table prints it.
func avgText(m map[string]int, n int) string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %.1f", k, float64(m[k])/float64(n)))
	}
	return strings.Join(parts, ", ")
}

func (st *stripTable) String() string {
	var kinds []string
	for k := range st.n {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	var b strings.Builder
	for _, k := range kinds {
		for d := 0; d < 4; d++ {
			n := st.n[k][d]
			if n == 0 {
				continue
			}
			fmt.Fprintf(&b, "%s, %s (%d places): %.1f fixtures (%.1f turrets' plating), %.1f Labourer hours of work\n  no research: %s\n  all research: %s\n",
				k, takeapart.Conditions[d], n, float64(st.fixtures[k][d])/float64(n), float64(st.debris[k][d])/float64(n), float64(st.steps[k][d])/float64(n)/750,
				avgText(st.none[k][d], n), avgText(st.full[k][d], n))
		}
	}
	return b.String()
}

func TestTakeApartStripKeepsWhatARunNeeds(t *testing.T) {
	if testing.Short() {
		t.Skip("builds 200 stations and 1400 wrecks")
	}
	useRealCosts(t)
	sitescripttest.LoadData(t)
	lib, err := history.DefaultLibrary()
	if err != nil {
		t.Fatal(err)
	}
	var table stripTable
	for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
		forceDerelictDecay(t, decay)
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
				pl := level.DecayedPlaces[0]
				before, _ := wreckReachProblems(level, pl)
				needs := stripNeeds(level)
				inRect := func(e *ecs.Entity) bool {
					x, y, z, ok := entityXYZ(e)
					return ok && z == pl.Z && x >= pl.X && y >= pl.Y && x < pl.X+pl.W && y < pl.Y+pl.H
				}
				beatTurrets(level)
				tally := stripPlace(t, level, inRect)
				if got := stripNeeds(level); got != needs {
					t.Errorf("%s wreck, decay %d, seed %d: %d needs before stripping, %d after", k.name, decay, seed, needs, got)
				}
				after, _ := wreckReachProblems(level, pl)
				if len(after) > len(before) {
					t.Errorf("%s wreck, decay %d, seed %d: stripped, %v out of reach (before: %v)", k.name, decay, seed, after, before)
				}
				table.add("wreck "+k.name, decay, tally)
			}
		}
		for seed := int64(1); seed <= derelictReachSeeds; seed++ {
			h := history.New(seed * 7919)
			site, err := h.BindSite(lib, "abandoned_station", h.Seed+131)
			if err != nil {
				t.Fatal(err)
			}
			level, err := sitescripttest.BuildTerrainErr(lib, h, site)
			if err != nil {
				t.Fatal(err)
			}
			level.Flags["tier"] = "threat"
			tp := map[string]any{}
			if ev := h.Evidence(lib, site); ev.Station != nil {
				tp[generation.StationPlanParam] = ev.Station.ToParam()
			}
			generation.DressStation(level, tp, site.Seed)
			derelict.LayPending(level)
			if v, _ := level.Flags["station_decay"].(float64); int(v) != decay {
				t.Fatalf("station seed %d: decay %v, forced %d", seed, level.Flags["station_decay"], decay)
			}
			before, _ := stationReachProblems(level)
			needs := stripNeeds(level)
			beatTurrets(level)
			tally := stripPlace(t, level, func(*ecs.Entity) bool { return true })
			if got := stripNeeds(level); got != needs {
				t.Errorf("station, decay %d, seed %d: %d needs before stripping, %d after", decay, seed, needs, got)
			}
			after, _ := stationReachProblems(level)
			if len(after) > len(before) {
				t.Errorf("station, decay %d, seed %d: stripped, %v out of reach (before: %v)", decay, seed, after, before)
			}
			table.add("station", decay, tally)
		}
	}
	t.Logf("Stripping a place, on average over %d seeds:\n%s", derelictReachSeeds, table.String())
}

// What one Miner brings in over a working day, beside the strip table:
// one Miner on two rows of rich ore deposits (40 each, so the deposits
// never run out) next to a store, 7,500 ticks (the
// ten hours of a Miner's shift at 750 ticks an hour), counting the ore
// stored and lying loose. Run with TAKEAPART_MEASURE=1; it is a measure,
// not a check.
func TestTakeApartMeasureMinerDay(t *testing.T) {
	if os.Getenv("TAKEAPART_MEASURE") == "" {
		t.Skip("a measure: TAKEAPART_MEASURE=1")
	}
	useRealCosts(t)
	deterministicTaskStops(t)
	seedGlobalRand(t, 1)
	c := newE2EColony(t)
	lvl := c.ms.level
	workerai.SetJob(c.colonist, "miner")
	c.addChest(t, 1, 4, nil)
	for x := 4; x < e2eWidth-1; x++ {
		for _, y := range []int{0, 4} {
			lvl.SetMiddle(x, y, 0, "ore_deposit", 0)
			lvl.SetResourceAmount(x, y, 0, 40) // never mined out in a day: the Miner's pace is what is measured
			c.ms.queueMine(x, y, 0)
		}
	}
	for i := 0; i < 7500; i++ {
		fspath.ResetFrameCounter()
		c.ms.stepWorld()
	}
	loose := 0
	for _, e := range lvl.Entities {
		if e != nil && e.Blueprint == "metal_ore" && e.HasComponent(components.Material) {
			loose += e.GetComponent(components.Material).(*components.MaterialComponent).Quantity
		}
	}
	t.Logf("one Miner, 7,500 ticks next to the store: %d metal ore stored, %d loose", c.stock()["metal_ore"], loose)
}

// stripWreck builds a freighter wreck at decay on a flat level (seed 3) and
// returns the level and its place.
func stripWreck(t *testing.T, decay int) (*world.Level, world.PendingPlace) {
	t.Helper()
	sitescripttest.LoadData(t)
	forceDerelictDecay(t, decay)
	seedGlobalRand(t, 3)
	level := sitescripttest.FlatLevel(t, 39, 25)
	p := map[string]any{"purpose": "cargo", "holds": "ship_cargo", "class": "freighter", "damage": "1", "crew": "dead"}
	if err := sitescript.RunStructure(level, "crashed_ship", 5, 5, 29, 15, p, 3); err != nil {
		t.Fatal(err)
	}
	layPendingForTest(level)
	return level, level.DecayedPlaces[0]
}

// firstIn is the first fixture of bp in the place.
func firstIn(level *world.Level, p world.PendingPlace, bp string) *ecs.Entity {
	for _, e := range derelict.EntitiesIn(level, p.X, p.Y, p.Z, p.W, p.H) {
		if e.Blueprint == bp {
			return e
		}
	}
	return nil
}

// A found fixture gives the own share times its place's condition factor
// (the hover's share is the one rolled), never more than a built one, and
// at least a metal ore when its roll gives nothing; what it held is set
// down first, old finds included. One the colony built in the wreck is its
// own.
func TestTakeApartFoundByCondition(t *testing.T) {
	useRealCosts(t)
	d := takeapart.Get()
	for _, decay := range []int{derelict.Clean, derelict.Derelict} {
		level, p := stripWreck(t, decay)
		s := stripState(level)
		locker := firstIn(level, p, "storage_locker")
		if locker == nil {
			t.Fatalf("decay %d: no locker in the wreck", decay)
		}
		if why := s.takeApartWhy(locker); why != "" {
			t.Fatalf("decay %d: a found locker refused: %q", decay, why)
		}
		f := s.takeApartFound(locker)
		if !f.Found || f.Decay != decay || f.Station {
			t.Errorf("decay %d: %+v", decay, f)
		}
		share := s.takeApartShareOf(locker)
		if want := d.OwnShare * d.FoundFactor[takeapart.Conditions[decay]]; share != want || share > d.OwnShare {
			t.Errorf("decay %d: share %v, want %v (never above built's %v)", decay, share, want, d.OwnShare)
		}
		if text := shareText(share); !strings.Contains(text, fmt.Sprintf("%d%%", int(share*100+0.5))) {
			t.Errorf("decay %d: the hover's share text %q", decay, text)
		}
		// What it held, set down first.
		x, y, z, _ := entityXYZ(locker)
		sc := locker.GetComponent(components.Storage).(*components.StorageComponent)
		held := map[string]int{}
		for _, it := range sc.Items {
			n := 1
			if it.HasComponent(components.Material) {
				n = it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
			}
			held[it.Blueprint] += n
		}
		before := map[string]int{}
		for k := range held {
			before[k] = looseAt(level, k, x, y, z)
		}
		gave := workerai.TakeApartAt(level, locker, stripColony, share, d.LeastAt(decay))
		for k, n := range held {
			if looseAt(level, k, x, y, z)-before[k] < n {
				t.Errorf("decay %d: %d %s held, not all set down", decay, n, k)
			}
		}

		for k, n := range gave {
			if k != "metal_ore" && n > construction.GetBuildable("storage_locker").Cost[k] {
				t.Errorf("decay %d: gave %d %s", decay, n, k)
			}
		}
		// The colony's own, built in the wreck.
		if mine := firstIn(level, p, "bed"); mine != nil {
			components.MarkBuilt(mine, stripColony)
			if s.takeApartFound(mine).Found {
				t.Errorf("decay %d: a bed the colony built in the wreck reads as found", decay)
			}
		}
	}
	// At derelict only, a roll of nothing may give the least (decision
	// 10), one time in four (decision 14), the same for one key every time.
	ores := 0
	for i := 0; i < 2000; i++ {
		key := fmt.Sprintf("k%d", i)
		got := d.Gives(key, map[string]int{"metal": 1}, 0, d.LeastAt(derelict.Derelict))
		if len(got) > 1 || len(got) == 1 && got["metal_ore"] != 1 {
			t.Fatalf("a derelict roll of nothing gave %v", got)
		}
		ores += got["metal_ore"]
		if again := d.Gives(key, map[string]int{"metal": 1}, 0, true); again["metal_ore"] != got["metal_ore"] {
			t.Fatalf("%s: the least rolled again differently", key)
		}
	}
	if share := float64(ores) / 2000; share < 0.22 || share > 0.28 {
		t.Errorf("the least came %.3f of the time, want about 0.25", share)
	}
	if text := d.LeastText(derelict.Derelict); !strings.Contains(text, "25% chance") || strings.Contains(text, "At least") {
		t.Errorf("the hover's least %q promises an ore", text)
	}
	for _, decay := range []int{derelict.Clean, derelict.Stained, derelict.Failing} {
		if got := d.Gives("any", map[string]int{"metal": 1}, 0, d.LeastAt(decay)); len(got) != 0 {
			t.Errorf("decay %d: a roll of nothing gave %v", decay, got)
		}
	}
	// A station's fixtures follow the station's gentler factors (decision 9).
	lvl := sitescripttest.FlatLevel(t, 12, 12)
	lvl.Flags["station_decay"] = float64(derelict.Clean)
	st := stripState(lvl)
	console := placeFixture(t, lvl, "station_console", 5, 5, 0, "")
	if f := st.takeApartFound(console); !f.Found || !f.Station || f.Decay != derelict.Clean {
		t.Errorf("a station's console: %+v", f)
	}
	if got, want := st.takeApartShareOf(console), d.OwnShare*d.StationFoundFactor["clean"]; got != want {
		t.Errorf("a clean station's console share %v, want %v", got, want)
	}
}

// What a found place holds that is refused, with its reason: a live sentry
// turret, a dead door (force it first), a broken generator; a working found
// door, a station light and a console (costless, from the data) can go.
func TestTakeApartFoundRefusals(t *testing.T) {
	useRealCosts(t)
	level, p := stripWreck(t, derelict.Failing)
	s := stripState(level)
	place := func(bp string, dx int) *ecs.Entity {
		return placeFixture(t, level, bp, p.X+p.W+2, p.Y+dx, p.Z, "")
	}
	turret := place(derelict.Rules().DefenceBP, 0)
	if !isFixture(turret) || !strings.Contains(s.takeApartWhy(turret), "turret") {
		t.Errorf("a live turret: fixture %v, %q", isFixture(turret), s.takeApartWhy(turret))
	}
	door := place("airlock", 2)
	if why := s.takeApartWhy(door); why != "" {
		t.Errorf("a working found door: %q", why)
	}
	derelict.KillDoor(door)
	if why := s.takeApartWhy(door); !strings.Contains(why, "force it open") {
		t.Errorf("a dead door: %q", why)
	}
	if why := s.takeApartWhy(place("station_generator_broken", 4)); !strings.Contains(why, "repaired") {
		t.Errorf("a broken generator: %q", why)
	}
	for i, bp := range []string{"station_light", "station_console"} {
		e := place(bp, 6+2*i)
		if why := s.takeApartWhy(e); why != "" {
			t.Errorf("%s: %q", bp, why)
		}
		if cost := takeApartCost(e); len(cost) == 0 {
			t.Errorf("%s: no cost from the data", bp)
		}
	}
	if why := s.takeApartWhy(place("grave_marker", 12)); !strings.Contains(why, "never built") {
		t.Errorf("a grave marker: %q", why)
	}
	// The growths are refused, the reason only what a crew would see
	// (decision 11), and a drag box skips them.
	for i, g := range derelict.Get().Growths() {
		e := place(g, 14+2*i)
		why := s.takeApartWhy(e)
		if why == "" || strings.Contains(strings.ToLower(why), "growth") || strings.Contains(strings.ToLower(why), "corrupt") {
			t.Errorf("%s: %q", g, why)
		}
		if _, ok := takeapart.Get().Costless[g]; ok {
			t.Errorf("%s still has a cost entry", g)
		}
	}
	// A beaten turret leaves Fallen Plating (decision 13), which can be
	// taken apart; a turret of a settlement's leaves nothing.
	tx, ty, tz, _ := entityXYZ(turret)
	turretFell(level, turret)
	level.RemoveEntity(turret)
	debris := fixtureUnder(level, tx, ty, tz)
	if debris == nil || debris.Blueprint != turretDebris {
		t.Fatalf("a beaten turret left %v", debris)
	}
	if why := s.takeApartWhy(debris); why != "" {
		t.Errorf("a beaten turret's plating: %q", why)
	}
	owned := place(derelict.Rules().DefenceBP, 40)
	owned.AddComponent(&components.SettlementComponent{Name: "Rivals"})
	ox, oy, oz, _ := entityXYZ(owned)
	turretFell(level, owned)
	level.RemoveEntity(owned)
	if e := fixtureUnder(level, ox, oy, oz); e != nil {
		t.Errorf("a settlement's turret left %s", e.Blueprint)
	}
}
