package game

import (
	"encoding/json"
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/objective"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Derelicts stage 2 (derelicts_corruption_plan.md, "As built (stage 2)"):
// what each decay level does in play, the rules one by one.

// decayStation builds history station seed at decay on a site that wakes
// its defences, as the game does (built, dressed, its pending laid).
func decayStation(t *testing.T, seed int64, decay int) *world.Level {
	t.Helper()
	sitescripttest.LoadData(t)
	lib, err := history.DefaultLibrary()
	if err != nil {
		t.Fatal(err)
	}
	forceDerelictDecay(t, decay)
	h := history.New(seed * 7919)
	site, err := h.BindSite(lib, "abandoned_station", h.Seed+131)
	if err != nil {
		t.Fatal(err)
	}
	level := sitescripttest.BuildTerrain(t, lib, h, site)
	level.Flags["tier"] = "threat"
	tp := map[string]any{}
	if ev := h.Evidence(lib, site); ev.Station != nil {
		tp[generation.StationPlanParam] = ev.Station.ToParam()
	}
	generation.DressStation(level, tp, site.Seed)
	derelict.LayPending(level)
	return level
}

// decayWreck builds a wreck of class at decay on open ground (a site that
// wakes its defences), its decay laid.
func decayWreck(t *testing.T, class string, w, h int, params map[string]any, seed int64, decay int) (*world.Level, world.PendingPlace) {
	t.Helper()
	sitescripttest.LoadData(t)
	forceDerelictDecay(t, decay)
	p := map[string]any{"class": class, "damage": "1", "crew": "dead", "purpose": "cargo", "holds": "ship_cargo"}
	for k, v := range params {
		p[k] = v
	}
	seedGlobalRand(t, seed)
	level := sitescripttest.FlatLevel(t, w+10, h+10)
	level.Flags["tier"] = "threat"
	if err := sitescript.RunStructure(level, "crashed_ship", 5, 5, w, h, p, seed); err != nil {
		t.Fatal(err)
	}
	derelict.LayPending(level)
	if len(level.DecayedPlaces) != 1 {
		t.Fatalf("%d places decayed, want 1", len(level.DecayedPlaces))
	}
	return level, level.DecayedPlaces[0]
}

// allEntities is every entity of the level.
func allEntities(level *world.Level) []*ecs.Entity {
	return append(append([]*ecs.Entity(nil), level.Entities...), level.StaticEntities...)
}

// stationCounts are what a built station shows of its decay.
type stationCounts struct {
	lights, dead, deadDoors, works, breached, turrets int
	gridLive, bridgeDead                              bool
}

func countStation(level *world.Level) stationCounts {
	var c stationCounts
	for _, e := range allEntities(level) {
		if e == nil {
			continue
		}
		name := rlentityName(e)
		switch {
		case e.Blueprint == "station_light":
			c.lights++
			if strings.HasSuffix(name, derelict.DeadSuffix) {
				c.dead++
			}
		case e.Blueprint == "station_generator":
			c.gridLive = true
		case e.Blueprint == "sentry_turret":
			c.turrets++
		}
		if derelict.IsDeadDoor(e) {
			c.deadDoors++
			if m := level.ModuleAt(derelictPos(e)); m != nil && m.Kind == "bridge" {
				c.bridgeDead = true
			}
		}
		if e.Blueprint == "airlock" && e.HasComponent(rlcomponents.Door) && !derelict.IsDeadDoor(e) {
			c.works++
		}
	}
	for _, r := range level.Rooms {
		if r.Name == "Breached Section" {
			c.breached++
		}
	}
	return c
}

func derelictPos(e *ecs.Entity) (int, int, int) {
	pc, _ := entityPos(e)
	return pc.GetX(), pc.GetY(), pc.GetZ()
}

// Each station rule at each level, over ten stations: a live grid only when
// clean; the lit share of lights near the data's; dead doors none when
// clean and some otherwise; breached sections within the data's range (none
// before failing); defences within the data's range at the data's health.
func TestDerelictStationRulesByLevel(t *testing.T) {
	if testing.Short() {
		t.Skip("builds 40 stations")
	}
	r := derelict.Rules()
	for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
		var lights, dead, deadDoors, breached, turrets, live int
		for seed := int64(1); seed <= 10; seed++ {
			level := decayStation(t, seed, decay)
			c := countStation(level)
			lights += c.lights
			dead += c.dead
			deadDoors += c.deadDoors
			breached += c.breached
			// Only a clean station's grid can be live; when it is, its flag
			// is set and marked found (its Power Restored goal pays nothing).
			if c.gridLive && decay != derelict.Clean || c.gridLive != (level.Flags["power:main"] == 1.0) || c.gridLive != (level.Flags["power:main"+generation.FoundSuffix] == 1.0) {
				t.Errorf("decay %d seed %d: grid live %v, flag %v, found %v", decay, seed, c.gridLive, level.Flags["power:main"], level.Flags["power:main"+generation.FoundSuffix])
			}
			if c.gridLive {
				live++
			}
			if b := r.Breached[decay]; c.breached > b[1] {
				t.Errorf("decay %d seed %d: %d sections breached, at most %d", decay, seed, c.breached, b[1])
			}
			// Station turrets: in its modules (a docked wreck's are a ship's).
			n := 0
			for _, e := range allEntities(level) {
				if e != nil && e.Blueprint == "sentry_turret" {
					if m := level.ModuleAt(derelictPos(e)); m != nil && m.Kind != generation.WreckModule {
						n++
						hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
						if want := max(1, hc.MaxHealth*derelict.At(r.DefenceHealth, decay)/100); hc.Health != want {
							t.Errorf("decay %d seed %d: a turret at %d health, want %d", decay, seed, hc.Health, want)
						}
					}
				}
			}
			if d := r.Defences[derelict.Station][decay]; n > d[1] {
				t.Errorf("decay %d seed %d: %d turrets, at most %d", decay, seed, n, d[1])
			}
			turrets += n
		}
		lit := 100 * (lights - dead) / max(lights, 1)
		want := derelict.At(r.LightsPowered, decay)
		if lit < want-15 || lit > want+15 {
			t.Errorf("decay %d: %d%% of %d lights lit, want about %d%%", decay, lit, lights, want)
		}
		if decay == derelict.Clean && (live == 0 || live == 10) {
			t.Errorf("clean: %d of ten stations live; want some live and some dark", live)
		}
		if (deadDoors == 0) != (decay == derelict.Clean) {
			t.Errorf("decay %d: %d dead doors over ten stations", decay, deadDoors)
		}
		if b := r.Breached[decay]; b[1] == 0 && breached > 0 || b[0] > 0 && breached == 0 {
			t.Errorf("decay %d: %d sections breached over ten stations, want %v each", decay, breached, b)
		}
		if d := r.Defences[derelict.Station][decay]; d[1] == 0 && turrets > 0 || d[0] > 0 && turrets < 10*d[0] {
			t.Errorf("decay %d: %d turrets over ten stations, want %v each", decay, turrets, d)
		}
	}
}

// A quiet site wakes no defences, at any decay.
func TestDerelictQuietSiteHasNoDefences(t *testing.T) {
	sitescripttest.LoadData(t)
	forceDerelictDecay(t, derelict.Clean)
	level := sitescripttest.FlatLevel(t, 39, 25)
	level.Flags["tier"] = "quiet"
	if err := sitescript.RunStructure(level, "crashed_ship", 5, 5, 29, 15, map[string]any{"class": "warship", "crew": "dead"}, 3); err != nil {
		t.Fatal(err)
	}
	derelict.LayPending(level)
	for _, e := range allEntities(level) {
		if e != nil && e.Blueprint == "sentry_turret" {
			t.Fatal("a turret on a quiet site")
		}
	}
}

// Each wreck rule at each level: its hull's holes within the data's range
// (open ground on a world, breaches on a docked hull), its lights' lit
// share, defences within range, none on a derelict one.
func TestDerelictWreckRulesByLevel(t *testing.T) {
	r := derelict.Rules()
	for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
		lights, lit, turrets := 0, 0, 0
		for seed := int64(1); seed <= 20; seed++ {
			// The same wreck built clean, to count the walls decay opened.
			cleanLevel, _ := decayWreck(t, "freighter", 29, 15, nil, seed, derelict.Clean)
			level, p := decayWreck(t, "freighter", 29, 15, nil, seed, decay)
			walls := func(l *world.Level) int {
				n := 0
				for y := p.Y; y < p.Y+p.H; y++ {
					for x := p.X; x < p.X+p.W; x++ {
						if tl := l.GetTilePtr(x, y, p.Z); !tl.Middle.IsEmpty() && world.TileBase(world.TileDefinitions[tl.Middle.Type].Name) == derelict.HullWall {
							n++
						}
					}
				}
				return n
			}
			holes := walls(cleanLevel) - walls(level) - (len(holesOf(cleanLevel, p)) - len(holesOf(level, p)))
			if h := r.HullHoles[decay]; holes < h[0] || holes > h[1] {
				t.Errorf("decay %d seed %d: %d holes, want %v", decay, seed, holes, h)
			}
			for _, e := range derelict.EntitiesIn(level, p.X, p.Y, p.Z, p.W, p.H) {
				switch e.Blueprint {
				case "work_light":
					lights++
					if !strings.HasSuffix(rlentityName(e), derelict.DeadSuffix) {
						lit++
					}
				case "sentry_turret":
					turrets++
				}
			}
		}
		if d := r.Defences[derelict.Ship][decay]; d[1] == 0 && turrets > 0 || d[0] > 0 && turrets < 20*d[0] {
			t.Errorf("decay %d: %d turrets over 20 wrecks, want %v each", decay, turrets, d)
		}
		pct := 100 * lit / max(lights, 1)
		if want := derelict.At(r.LightsPowered, decay); pct < want-20 || pct > want+20 {
			t.Errorf("decay %d: %d%% of %d work lights lit, want about %d%%", decay, pct, lights, want)
		}
	}
}

// holesOf are the hull breach tiles in the place (a docked hull's holes).
func holesOf(level *world.Level, p world.PendingPlace) [][2]int {
	var out [][2]int
	for y := p.Y; y < p.Y+p.H; y++ {
		for x := p.X; x < p.X+p.W; x++ {
			if tl := level.GetTilePtr(x, y, p.Z); !tl.Middle.IsEmpty() && world.TileDefinitions[tl.Middle.Type].Name == derelict.BreachTile {
				out = append(out, [2]int{x, y})
			}
		}
	}
	return out
}

// A hull docked at a station has its holes open to space: hull breaches,
// patchable, where a wreck on a world has open ground.
func TestDerelictDockedHullBreaches(t *testing.T) {
	sitescripttest.LoadData(t)
	level := sitescripttest.FlatLevel(t, 39, 25)
	p := world.PendingPlace{Kind: derelict.Ship, Make: "standard", Decay: derelict.Derelict, X: 5, Y: 5, Z: 0, W: 29, H: 15, Seed: 7, Docked: true, Quiet: true}
	if err := sitescript.RunStructure(level, "crashed_ship", 5, 5, 29, 15, map[string]any{"class": "freighter", "crew": "dead", "looks": "none"}, 7); err != nil {
		t.Fatal(err)
	}
	p.Z = level.SurfaceZ
	for y := 5; y < 20 && p.Z == level.SurfaceZ; y++ {
		if tl := level.GetTilePtr(10, y, level.SurfaceZ); tl != nil && !tl.Middle.IsEmpty() {
			break
		}
	}
	// Find the hull's deck: the first deck with a hull wall in the rect.
	for z := 0; z < level.GetDepth(); z++ {
		if tl := level.GetTilePtr(5+14, 5, z); tl != nil && !tl.Middle.IsEmpty() && world.TileBase(world.TileDefinitions[tl.Middle.Type].Name) == derelict.HullWall {
			p.Z = z
		}
	}
	derelict.Queue(level, p)
	derelict.LayPending(level)
	got := len(holesOf(level, p))
	if h := derelict.Rules().HullHoles[derelict.Derelict]; got < h[0] || got > h[1] {
		t.Errorf("%d breaches in a derelict docked hull, want %v", got, h)
	}
}

// Loot thins by level and an old place holds old finds: over 400
// containers of ten stacks each, the kept share and the old finds' share
// are near the data's.
func TestDerelictLootByLevel(t *testing.T) {
	sitescripttest.LoadData(t)
	r := derelict.Rules()
	finds := map[string]bool{}
	for _, f := range r.OldFinds {
		finds[f.Blueprint] = true
	}
	for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
		rng := rand.New(rand.NewSource(int64(decay) + 1))
		kept, withFind := 0, 0
		const boxes, stacks = 400, 10
		for i := 0; i < boxes; i++ {
			box, err := factory.Create("storage_locker", 1, 1, 0)
			if err != nil {
				t.Fatal(err)
			}
			st := box.GetComponent(components.Storage).(*components.StorageComponent)
			for j := 0; j < stacks; j++ {
				it, _ := factory.Create("metal", 1, 1, 0)
				st.Items = append(st.Items, it)
			}
			derelict.DecayLoot(box, rng, decay)
			found := false
			for _, it := range st.Items {
				if finds[it.Blueprint] {
					found = true
				} else {
					kept++
				}
			}
			if found {
				withFind++
			}
		}
		keep := 100 * kept / (boxes * stacks)
		if want := derelict.At(r.LootKeep, decay); keep < want-5 || keep > want+5 {
			t.Errorf("decay %d: %d%% of stacks kept, want about %d%%", decay, keep, want)
		}
		share := 100 * withFind / boxes
		if want := derelict.At(r.OldFind, decay); share < want-7 || share > want+7 {
			t.Errorf("decay %d: %d%% of containers with an old find, want about %d%%", decay, share, want)
		}
	}
	// A container someone owns (the dock's spares, claimed) is never touched.
	box, _ := factory.Create("storage_locker", 1, 1, 0)
	st := box.GetComponent(components.Storage).(*components.StorageComponent)
	st.OwnedBy = "Colony"
	it, _ := factory.Create("metal", 1, 1, 0)
	st.Items = append(st.Items, it)
	derelict.DecayLoot(box, rand.New(rand.NewSource(1)), derelict.Derelict)
	if len(st.Items) != 1 {
		t.Error("an owned container lost its stores")
	}
}

// Sleepers live by level; a mission's survivors (their pods) and a quest
// target are never touched.
func TestDerelictSleepersByLevel(t *testing.T) {
	sitescripttest.LoadData(t)
	r := derelict.Rules()
	for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
		level := world.NewLevel(60, 60, 1)
		var list []*ecs.Entity
		for i := 0; i < 400; i++ {
			e, err := factory.Create("greyish", i%60, i/60, 0)
			if err != nil {
				t.Fatal(err)
			}
			e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name = "Cryo Sleeper"
			level.AddEntity(e)
			list = append(list, e)
		}
		boss, _ := factory.Create("whitish", 1, 59, 0)
		boss.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name = "Cryo Sleeper"
		boss.AddComponent(&components.QuestTargetComponent{})
		level.AddEntity(boss)
		derelict.DecaySleepers(level, append(list, boss), rand.New(rand.NewSource(int64(decay)+3)), decay)
		alive := 0
		for _, e := range level.Entities {
			if e != boss && derelict.IsSleeper(e) {
				alive++
			}
		}
		pct := 100 * alive / 400
		if want := derelict.At(r.SleepersAlive, decay); pct < want-7 || pct > want+7 {
			t.Errorf("decay %d: %d%% of sleepers alive, want about %d%%", decay, pct, want)
		}
		found := false
		for _, e := range level.Entities {
			found = found || e == boss
		}
		if !found {
			t.Errorf("decay %d: the quest target was taken", decay)
		}
	}
}

// The same seed builds the same place, at every decay: a station and a
// wreck built twice digest the same.
func TestDerelictSameSeedSamePlace(t *testing.T) {
	if testing.Short() {
		t.Skip("builds stations")
	}
	for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
		a := derelictLayout(decayStation(t, 4, decay))
		b := derelictLayout(decayStation(t, 4, decay))
		if a != b {
			t.Errorf("decay %d: the station differs between two builds of one seed", decay)
		}
		la, _ := decayWreck(t, "colony", 31, 17, map[string]any{"occupants": "cryo"}, 5, decay)
		lb, _ := decayWreck(t, "colony", 31, 17, map[string]any{"occupants": "cryo"}, 5, decay)
		if derelictLayout(la) != derelictLayout(lb) {
			t.Errorf("decay %d: the wreck differs between two builds of one seed", decay)
		}
	}
}

// Every frame builds a station with every module placed, and the new frames
// are rolled: over 50 history stations, each frame is laid.
func TestDerelictStationFrames(t *testing.T) {
	if testing.Short() {
		t.Skip("builds stations")
	}
	for _, f := range []string{generation.FrameSpine, generation.FrameRing, generation.FrameCross, generation.FrameTwin, generation.FrameComb} {
		saved := generation.ForceFrame
		generation.ForceFrame = func(string) string { return f }
		for seed := int64(1); seed <= 6; seed++ {
			level := decayStation(t, seed, derelict.Failing)
			if problems, _ := stationReachProblems(level); len(problems) > 0 {
				t.Errorf("%s frame, seed %d: %v out of reach", f, seed, problems)
			}
			if level.ModuleByID("dock") == nil || level.ModuleByID("generator") == nil {
				t.Errorf("%s frame, seed %d: no dock or generator", f, seed)
			}
		}
		generation.ForceFrame = saved
	}
	seen := map[string]bool{}
	for seed := int64(1); seed <= 50; seed++ {
		for _, planned := range []string{generation.FrameSpine, generation.FrameRing, generation.FrameCross} {
			seen[generation.RollFrame(planned, seed)] = true
		}
	}
	for _, f := range []string{generation.FrameSpine, generation.FrameRing, generation.FrameCross, generation.FrameTwin, generation.FrameComb} {
		if !seen[f] {
			t.Errorf("the %s frame is never rolled", f)
		}
	}
}

// deadDoorRun is a run aboard its ship with one Labourer awake and a dead
// door in the engine room, beside them.
func deadDoorRun(t *testing.T) (*WorldManager, *MainState, *ecs.Entity, *ecs.Entity) {
	t.Helper()
	_, wm, ms, worker := breachRun(t, expedition.Get().Vessels[0].ID, 0)
	lvl := ms.level
	r := soleShip(wm).hull().EngineRoom()
	var door *ecs.Entity
	for _, c := range roomCorners(r) {
		if lvl.GetEntityAt(c[0], c[1], ship.HullDeck) != nil {
			continue
		}
		d, err := factory.Create("airlock", c[0], c[1], ship.HullDeck)
		if err != nil {
			t.Fatal(err)
		}
		derelict.KillDoor(d)
		lvl.AddEntity(d)
		door = d
		break
	}
	if door == nil {
		t.Fatal("no free corner for the door")
	}
	return wm, ms, worker, door
}

// forceTask is the open force order, nil if none.
func forceTask(ms *MainState) *task.Task {
	for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
		if isForceTask(tk) && !tk.Completed {
			return tk
		}
	}
	return nil
}

// A dead door is forced by an ordinary colonist: the click orders it (the
// repair order's path, its work the data's), a Labourer does it, and the
// door stands open for good, passable to all. Its task has the force look.
func TestDerelictForceDoor(t *testing.T) {
	wm, ms, _, door := deadDoorRun(t)
	if !derelict.IsDeadDoor(door) || !door.HasComponent(rlcomponents.Solid) {
		t.Fatal("the door is not dead")
	}
	ms.addRepairTask(door)
	tk := forceTask(ms)
	if tk == nil {
		t.Fatal("no force order")
	}
	if br := tk.Data.(task_requests.BuildRequest); br.Required != derelict.Rules().ForceWork || !construction.GetBuildable(br.Type).Force {
		t.Errorf("force order %+v, want work %d", br, derelict.Rules().ForceWork)
	}
	if taskLookID(tk) != "force" {
		t.Errorf("the force order's look is %q", taskLookID(tk))
	}
	tick := tickClock(t)
	for i := 0; i < 20000 && derelict.IsDeadDoor(door); i++ {
		tick()
		wm.TickBackground(nil)
	}
	d := door.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
	if derelict.IsDeadDoor(door) || !d.Open || d.Locked || door.HasComponent(rlcomponents.Solid) {
		t.Fatalf("the door after forcing: dead %v open %v locked %v solid %v", derelict.IsDeadDoor(door), d.Open, d.Locked, door.HasComponent(rlcomponents.Solid))
	}
	if !strings.HasSuffix(rlentityName(door), derelict.ForcedSuffix) {
		t.Errorf("forced door named %q", rlentityName(door))
	}
	// It stays open with nobody beside it.
	for i := 0; i < 600; i++ {
		tick()
		wm.TickBackground(nil)
	}
	if !d.Open || door.HasComponent(rlcomponents.Solid) {
		t.Error("the forced door closed again")
	}
}

// A station with dead doors, breaches and a half-forced door survives a save
// and load: the doors stay dead (forceable), the breaches breached, and the
// force order keeps its work done.
func TestDerelictDecaySaveLoad(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a station")
	}
	level := decayStation(t, 2, derelict.Failing)
	c := countStation(level)
	if c.deadDoors == 0 || c.breached == 0 {
		t.Fatalf("seed 2 at failing: %d dead doors, %d breached; pick a seed with both", c.deadDoors, c.breached)
	}
	var door *ecs.Entity
	for _, e := range allEntities(level) {
		if derelict.IsDeadDoor(e) {
			door = e
			break
		}
	}
	x, y, z := derelictPos(door)
	st := settlement.NewSettlement(0, 0, 0)
	st.Tasks.AddTask(&task.Task{Action: task_requests.BuildAction, X: x, Y: y, Z: z,
		Data: task_requests.BuildRequest{X: x, Y: y, Z: z, Type: derelict.ForceBuild, Required: 40, Progress: 17, Replace: true}})
	breaches := 0
	for zz := 0; zz < level.GetDepth(); zz++ {
		for yy := 0; yy < level.GetHeight(); yy++ {
			for xx := 0; xx < level.GetWidth(); xx++ {
				if tl := level.GetTilePtr(xx, yy, zz); world.IsSpaceTile(tl) && !tl.Floor.IsEmpty() {
					breaches++
				}
			}
		}
	}
	lb, err := json.Marshal(world.SaveLevel(level))
	if err != nil {
		t.Fatal(err)
	}
	sb, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	var data world.SaveData
	if err := json.Unmarshal(lb, &data); err != nil {
		t.Fatal(err)
	}
	back := world.LoadSaveData(data)
	var st2 settlement.Settlement
	if err := json.Unmarshal(sb, &st2); err != nil {
		t.Fatal(err)
	}
	if got := countStation(back); got.deadDoors != c.deadDoors || got.breached != c.breached || got.dead != c.dead {
		t.Errorf("after load: %+v, before %+v", got, c)
	}
	n := 0
	for zz := 0; zz < back.GetDepth(); zz++ {
		for yy := 0; yy < back.GetHeight(); yy++ {
			for xx := 0; xx < back.GetWidth(); xx++ {
				if tl := back.GetTilePtr(xx, yy, zz); world.IsSpaceTile(tl) && !tl.Floor.IsEmpty() {
					n++
				}
			}
		}
	}
	if n != breaches {
		t.Errorf("%d tiles open to space after load, %d before", n, breaches)
	}
	var again *ecs.Entity
	for _, e := range allEntities(back) {
		if px, py, pz := derelictPos(e); px == x && py == y && pz == z && e.HasComponent(rlcomponents.Door) {
			again = e
		}
	}
	if !derelict.IsDeadDoor(again) {
		t.Fatal("the half-forced door is not dead after load")
	}
	tasks := st2.Tasks.GetTasks()
	if len(tasks) != 1 {
		t.Fatalf("%d tasks after load", len(tasks))
	}
	if br, ok := tasks[0].Data.(task_requests.BuildRequest); !ok || br.Progress != 17 || br.Type != derelict.ForceBuild {
		t.Errorf("the force order after load: %+v", tasks[0].Data)
	}
	// Forced now, it opens.
	if !derelict.ForceDoor(back, x, y, z, "colony") || derelict.IsDeadDoor(again) {
		t.Error("the loaded door does not force")
	}
}

// The Star Map's condition line is read from the same rolls the place is
// built with (the owner, 2026-12-15): on seed 114's campaign, every station
// site, the first sites whose history left a wreck, and a lost rival's
// wreck added as a fixture, the condition read before landing is what is
// built: a station's decay and live grid, a wreck's decay by its own seed.
func TestDerelictStarMapConditionMatchesTheSite(t *testing.T) {
	if testing.Short() {
		t.Skip("builds sites")
	}
	loadTutorialData(t)
	sitescripttest.LoadData(t)
	isolateSettlements(t)
	c, wm := newSetupRun(t, 114, expedition.Picks{Vessel: expedition.Get().Vessels[0].ID, Crew: "standard"})
	var ids []string
	for id := range c.Locations {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	// A lost rival's wreck on the first planet that has no station.
	for _, id := range ids {
		loc := c.Locations[id]
		if loc.Kind == "planet" {
			loc.Fixtures = append(loc.Fixtures, campaign.QuestFixture{Kind: campaign.DerelictKind, Structure: "crashed_ship", StructW: 25, StructH: 13,
				EventID: "test_hop", Params: map[string]string{"class": "freighter", "crew": "dead", "occupants": "cryo", "damage": "1"}})
			break
		}
	}
	stations, wrecks, fixtures := 0, 0, 0
	for _, id := range ids {
		loc := c.Locations[id]
		sc, ok := siteConditionOf(c, loc)
		if !ok {
			continue
		}
		hasFixture := false
		for _, f := range loc.Fixtures {
			hasFixture = hasFixture || f.Structure == "crashed_ship"
		}
		if sc.Look.Kind == derelict.Ship && !hasFixture && wrecks >= 4 {
			continue
		}
		ms, err := wm.buildParked(id)
		if err != nil {
			t.Fatal(err)
		}
		lvl := ms.level
		if sc.Look.Kind == derelict.Station {
			stations++
			if got := lvl.Flags["station_decay"]; got != float64(sc.Look.Decay) {
				t.Errorf("%s: station decay %v built, %d read from orbit", id, got, sc.Look.Decay)
			}
			if live := lvl.Flags["power:main"+generation.FoundSuffix] == 1.0; live != sc.Live {
				t.Errorf("%s: grid live %v built, %v read from orbit", id, live, sc.Live)
			}
		} else {
			if hasFixture {
				fixtures++
			} else {
				wrecks++
			}
			found := false
			for _, p := range lvl.DecayedPlaces {
				if p.Seed == sc.Seed {
					found = true
					if p.Decay != sc.Look.Decay || p.Make != sc.Look.Make {
						t.Errorf("%s: wreck built %s decay %d, read from orbit %s decay %d", id, p.Make, p.Decay, sc.Look.Make, sc.Look.Decay)
					}
				}
			}
			if !found {
				n := 0
				for _, e := range lvl.StaticEntities {
					if e != nil && strings.HasPrefix(e.Blueprint, "growth_") {
						n++
					}
				}
				t.Errorf("%s (%s, %s): no wreck built with the seed read from orbit (%d places, %d pending, fixture %v)", id, loc.MapID, loc.Kind, len(lvl.DecayedPlaces), len(lvl.PendingPlaces), hasFixture)
			}
		}
		if sc.Line() == "" || strings.Contains(strings.ToLower(sc.Line()), "grow") {
			t.Errorf("%s: line %q", id, sc.Line())
		}
		ms.teardown()
	}
	if stations < 4 || wrecks < 1 || fixtures < 1 {
		t.Errorf("checked %d stations, %d history wrecks, %d fixture wrecks", stations, wrecks, fixtures)
	}
}

// Some wrecks have doors in their keel doorways (the owner, 2026-12-15:
// sometimes), in their make's door art, working, dead or open by decay as a
// station's doorways; a clean wreck's are never dead.
func TestDerelictWreckDoors(t *testing.T) {
	r := derelict.Rules()
	for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
		withDoors, dead := 0, 0
		const n = 30
		for seed := int64(1); seed <= n; seed++ {
			level, p := decayWreck(t, "colony", 31, 17, nil, seed, decay)
			doors := 0
			for _, e := range derelict.EntitiesIn(level, p.X, p.Y, p.Z, p.W, p.H) {
				if !e.HasComponent(rlcomponents.Door) || e.Blueprint != "airlock" {
					continue
				}
				doors++
				if !strings.HasPrefix(e.GetComponent(components.Appearance).(*components.AppearanceComponent).Resource, "ship_doors") {
					t.Errorf("decay %d seed %d: a wreck door drawn from %q", decay, seed, e.GetComponent(components.Appearance).(*components.AppearanceComponent).Resource)
				}
				if _, y, _ := derelictPos(e); y < p.Y+p.H/2-3 || y > p.Y+p.H/2+2 {
					t.Errorf("decay %d seed %d: a door off the keel at row %d", decay, seed, y)
				}
				if derelict.IsDeadDoor(e) {
					dead++
				}
			}
			if doors > 0 {
				withDoors++
			}
		}
		share := 100 * withDoors / n
		if share == 0 && derelict.At(r.DoorwayOpen, decay) < 100 || share > r.WreckDoors+25 {
			t.Errorf("decay %d: %d%% of wrecks with doors, want about %d%% (less where every doorway rolls open)", decay, share, r.WreckDoors)
		}
		if decay == derelict.Clean && dead > 0 {
			t.Errorf("clean: %d dead doors in wrecks", dead)
		}
		if decay >= derelict.Failing && dead == 0 {
			t.Errorf("decay %d: no dead wreck doors over %d wrecks", decay, n)
		}
	}
}

// A goal met by a flag the place already had when it was found (a station
// whose grid was still live: "power:main:found") is met with no reward; one
// the player's people met is paid (draft choice, 2026-12-15).
func TestDerelictFoundPowerPaysNothing(t *testing.T) {
	lvl := world.NewLevel(4, 4, 1)
	q := &campaign.Quest{Objective: objective.Rule{Trigger: objective.TriggerFlagSet, Flag: "power:main"}}
	lvl.Flags["power:main"] = 1.0
	if foundSet(lvl, q) {
		t.Error("a repaired grid counts as found running")
	}
	lvl.Flags["power:main"+generation.FoundSuffix] = 1.0
	if !foundSet(lvl, q) {
		t.Error("a grid found running pays its goal")
	}
	if foundSet(lvl, &campaign.Quest{Objective: objective.Rule{Trigger: objective.TriggerFlagSet, Flag: "door:archive"}}) {
		t.Error("another goal counts as found")
	}
}
