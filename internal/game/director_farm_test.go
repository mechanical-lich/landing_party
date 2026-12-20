package game

import (
	"reflect"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Farming, stage 4 (docs/developer/farming.md, "The director farms"): the
// settlement director farms where its site lets it.

// directedColony lands four of seed's crew on the start system's world
// with the observer soak's kit and more wood and metal, the director running them
// (the observer lock); with biome set, every column of the level takes its
// climate (the ground is not repainted).
func directedColony(t *testing.T, seed int64, biome string) (*WorldManager, *MainState) {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	useObserver(t)
	loadTutorialData(t)
	deterministicTaskStops(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("Farm", seed, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	crew := soleShip(wm).colonists()
	for i := 0; i < soakParty && i < len(crew); i++ {
		if err := wm.BeamDown(crew[i]); err != nil {
			t.Fatal(err)
		}
	}
	ms, err := wm.EnterCurrent()
	if err != nil {
		t.Fatal(err)
	}
	for bp, q := range soakKit {
		_ = wm.BeamResourceDown(bp, q)
	}
	_ = wm.BeamResourceDown("wood", 40)
	_ = wm.BeamResourceDown("metal", 20) // the farming, not the colony's metal, is under test
	lvl := ms.level
	if biome == "" {
		return wm, ms
	}
	if lvl.BiomeMap == nil {
		lvl.AllocTerrain()
	}
	for y := 0; y < lvl.GetHeight(); y++ {
		for x := 0; x < lvl.GetWidth(); x++ {
			lvl.SetBiome(x, y, biome)
		}
	}
	return wm, ms
}

// runDirected steps the colony (as the observer soak does) up to ticks,
// until done.
func runDirected(wm *WorldManager, ms *MainState, ticks int, done func() bool) bool {
	for i := 0; i < ticks; i++ {
		if done() {
			return true
		}
		fspath.ResetFrameCounter()
		ms.stepWorld()
		wm.TickBackground(ms)
		if ms.tick%30 == 0 {
			ms.purgeCompletedTasks()
		}
		ms.advanceClock()
	}
	return done()
}

// placeNear puts n of bp on free ground near the colony's centre, d tiles
// out and two apart.
func placeNear(t *testing.T, ms *MainState, bp string, n, d int) []*ecs.Entity {
	t.Helper()
	st := ms.MainSettlement
	var out []*ecs.Entity
	for dx := -12; dx <= 12 && len(out) < n; dx += 2 {
		x, y, z := st.CenterX+dx, st.CenterY+d, st.CenterZ
		if !naturalGround(ms.level, x, y, z) || ms.level.GetEntityAt(x, y, z) != nil {
			continue
		}
		e, err := factory.Create(bp, x, y, z)
		if err != nil {
			t.Fatal(err)
		}
		ms.level.AddEntity(e)
		out = append(out, e)
	}
	if len(out) < n {
		t.Fatalf("placed %d of %d %s", len(out), n, bp)
	}
	return out
}

// foodCropHere is the first food crop that grows at the colony's centre.
func foodCropHere(t *testing.T, ms *MainState) *lives.CropSpecies {
	t.Helper()
	st := ms.MainSettlement
	cl := climateOf(ms.level, &components.VatComponent{Plot: true}, st.CenterX, st.CenterY)
	for i := range lives.Get().Farm.Crops {
		if c := &lives.Get().Farm.Crops[i]; c.PerMeal > 0 && c.GrowsIn(cl) {
			return c
		}
	}
	t.Fatalf("no food crop grows at the centre (%v)", cl)
	return nil
}

func plotsOn(ms *MainState) (built, sown int) {
	for _, vat := range workerai.Vats(ms.level) {
		if v := components.VatOf(vat); v.Plot {
			built++
			if v.Sown {
				sown++
			}
		}
	}
	return
}

// Where a food crop grows and is found wild, the director researches
// Agronomy (making its biomass from algae), forages seed, builds plots and
// its Farmers sow them; the same seed gives the same orders.
func TestDirectorFarmsWhereCropsGrow(t *testing.T) {
	run := func() (*MainState, []string) {
		wm, ms := directedColony(t, 3, "")
		crop := foodCropHere(t, ms)
		placeNear(t, ms, crop.Wild, 3, 7)
		lab, _ := factory.Create("research_lab", ms.MainSettlement.CenterX-3, ms.MainSettlement.CenterY+3, ms.MainSettlement.CenterZ)
		components.MarkBuilt(lab, ms.MainSettlement.Name)
		ms.level.AddEntity(lab)
		ok := runDirected(wm, ms, 30000, func() bool { _, sown := plotsOn(ms); return sown >= 2 })
		if !ok {
			for _, vat := range workerai.Vats(ms.level) {
				v := components.VatOf(vat)
				x, y, z, _ := entityXYZ(vat)
				t.Logf("grower %d,%d,%d plot %v crop %q sown %v grown %d owner %q", x, y, z, v.Plot, v.Crop, v.Sown, v.Grown, v.Owner)
			}
			for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
				if !tk.Completed {
					t.Logf("task %s at %d,%d inprog %v data %+v", tk.Action, tk.X, tk.Y, tk.InProgress, tk.Data)
				}
			}
			for _, e := range colonyWorkers(ms) {
				if l := components.LifeOf(e); l != nil {
					t.Logf("%s job %s", e.Blueprint, l.Job)
				}
			}
			built, sown := plotsOn(ms)
			t.Fatalf("plots %d, sown %d after 30000 ticks; orders %v; techs %v; stock %v", built, sown, ms.director.Ordered, ms.knownTechs(), ms.buildEvalContext().ResourceCounts)
		}
		if !ms.hasTech("agronomy") {
			t.Error("plots sown with no Agronomy")
		}
		var log []string
		for _, l := range ms.director.Log {
			log = append(log, l)
		}
		return ms, log
	}
	ms, a := run()
	if ms.director.Ordered["research:agronomy"] == 0 || ms.director.Ordered["build:farm_plot"] < 2 {
		t.Errorf("orders %v", ms.director.Ordered)
	}
	if ms.director.Ordered["forage:"+foodCropHere(t, ms).Seed] == 0 {
		t.Errorf("no seed foraged: %v", ms.director.Ordered)
	}
	_, b := run()
	if !reflect.DeepEqual(a, b) {
		t.Errorf("the same seed farmed differently:\n%v\n%v", a, b)
	}
}

// Where nothing grows (no air), the director neither researches Agronomy
// nor builds a plot, though seed is in its stores.
func TestDirectorDoesNotFarmWhereNothingGrows(t *testing.T) {
	wm, ms := directedColony(t, 3, "regolith")
	_ = wm.BeamResourceDown("grain_seed", 6)
	runDirected(wm, ms, 6000, func() bool { return false })
	if ms.director == nil {
		t.Fatal("no director")
	}
	if n := ms.director.Ordered["research:agronomy"] + ms.director.Ordered["build:farm_plot"]; n != 0 {
		t.Errorf("farmed where nothing grows: %v", ms.director.Ordered)
	}
}

// With Agronomy and Husbandry known, its plots standing and wild fowl about,
// the director lays a fenced pen with a gate and a trough and catches a
// fowl into it while the stores hold feed.
func TestDirectorPensAndCatches(t *testing.T) {
	wm, ms := directedColony(t, 3, "")
	wm.Campaign.UnlockTech("agronomy")
	wm.Campaign.UnlockTech("husbandry")
	st := ms.MainSettlement
	for i := 0; i < 4; i++ {
		plot, _ := factory.Create("farm_plot", st.CenterX-4+2*i, st.CenterY-4, st.CenterZ)
		components.VatOf(plot).Owner = st.Name
		ms.level.AddEntity(plot)
	}
	_ = wm.BeamResourceDown(foodCropHere(t, ms).Seed, 8)
	_ = wm.BeamResourceDown("biomass", 30)
	placeNear(t, ms, "fowl", 3, 9)
	ok := runDirected(wm, ms, 60000, func() bool {
		for _, p := range levelPens(ms.level) {
			if p.why == "" && len(penned(ms.level, p)) > 0 {
				return true
			}
		}
		return false
	})
	if !ok {
		forgetPens(ms.level)
		var why []string
		for _, p := range levelPens(ms.level) {
			why = append(why, p.why)
		}
		for _, tr := range workerai.Troughs(ms.level) {
			x, y, z, _ := entityXYZ(tr)
			for yy := y - 3; yy <= y+3; yy++ {
				line := ""
				for xx := x - 4; xx <= x+4; xx++ {
					c := "."
					tl := ms.level.GetTilePtr(xx, yy, z)
					switch {
					case !tl.Middle.IsEmpty():
						c = "#"
					case tl.Floor.IsEmpty():
						c = "_"
					}
					var buf []*ecs.Entity
					ms.level.GetEntitiesAt(xx, yy, z, &buf)
					for _, e := range buf {
						c = e.Blueprint[:2]
						t.Logf("  %d,%d %s", xx, yy, e.Blueprint)
					}
					line += c + " "
				}
				t.Logf("%d %s", yy, line)
			}
		}
		for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
			if !tk.Completed {
				t.Logf("open %s at %d,%d,%d inprog %v %+v", tk.Action, tk.X, tk.Y, tk.Z, tk.InProgress, tk.Data)
			}
		}
		t.Logf("stock %v", ms.buildEvalContext().ResourceCounts)
		t.Fatalf("no animal penned: pens %v, orders %v, log %v", why, ms.director.Ordered, ms.director.Log)
	}
	if ms.director.Ordered["catch:fowl"] == 0 || ms.director.Ordered["build:pen_gate"] == 0 || ms.director.Ordered["build:trough"] == 0 {
		t.Errorf("orders %v", ms.director.Ordered)
	}
}

// With its pen full, the director slaughters the surplus: one grown animal
// at a time, of the kind it keeps most of, never below a breeding pair (the
// owner, 2026-12-20).
func TestDirectorSlaughtersSurplus(t *testing.T) {
	wm, ms := directedColony(t, 3, "")
	wm.Campaign.UnlockTech("agronomy")
	wm.Campaign.UnlockTech("husbandry")
	st := ms.MainSettlement
	for i := 0; i < 4; i++ {
		plot, _ := factory.Create("farm_plot", st.CenterX-4+2*i, st.CenterY-4, st.CenterZ)
		components.VatOf(plot).Owner = st.Name
		ms.level.AddEntity(plot)
	}
	_ = wm.BeamResourceDown(foodCropHere(t, ms).Seed, 8)
	_ = wm.BeamResourceDown("biomass", 30)
	// A 4 x 3 pen of open ground near the camp, four grown fowl in it (room
	// 3 each: full).
	var x0, y0 int
	found := false
	for r := 6; r < 30 && !found; r++ {
		for _, c := range [][2]int{{st.CenterX + r, st.CenterY}, {st.CenterX - r - 4, st.CenterY}, {st.CenterX, st.CenterY + r}, {st.CenterX, st.CenterY - r - 3}} {
			ok := true
			for y := c[1] - 1; y <= c[1]+3 && ok; y++ {
				for x := c[0] - 1; x <= c[0]+4 && ok; x++ {
					ok = naturalGround(ms.level, x, y, st.CenterZ) && ms.level.GetEntityAt(x, y, st.CenterZ) == nil
				}
			}
			if ok {
				x0, y0, found = c[0], c[1], true
				break
			}
		}
	}
	if !found {
		t.Skip("no open ground for a pen near the camp")
	}
	trough := fencedPenAt(t, ms.level, x0, y0, 4, 3, st.CenterZ)
	sp := lives.Get().Farm.AnimalByID("fowl")
	var fowl []*ecs.Entity
	for i := 0; i < 4; i++ {
		e, _ := factory.Create("fowl", x0+i, y0, st.CenterZ)
		ms.level.AddEntity(e)
		workerai.KeepAnimal(e, sp, ms.colonyName())
		ms.level.RemoveEntity(e)
		ms.level.AddEntity(e) // kept: in the live list, as a catch leaves it
		fowl = append(fowl, e)
	}
	components.TroughOf(trough).Feed = 30
	forgetPens(ms.level)
	slaughtered := 0
	runDirected(wm, ms, 6000, func() bool {
		slaughtered = 0
		for _, e := range fowl {
			if animalGone(ms.level, e) {
				slaughtered++
			}
		}
		return slaughtered > 0 && ms.tick > 5000
	})
	if ms.director.Ordered["slaughter:fowl"] == 0 || slaughtered == 0 {
		t.Fatalf("no surplus fowl slaughtered: orders %v, log %v", ms.director.Ordered, ms.director.Log)
	}
	if left := len(fowl) - slaughtered; left < 2 {
		t.Errorf("%d fowl left, want a breeding pair at least", left)
	}
}

// A person of a crew with no lives (a rival colony's) takes farm work; a
// robot does not.
func TestLifelessPersonFarms(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	tend := &task.Task{Action: task_requests.TendAction, Data: task_requests.FarmRequest{Required: 1}}
	person := soleShip(wm).colonists()[0]
	person.RemoveComponent(components.Life)
	if !components.IsPerson(person) || !workerai.WouldTake(ms.level, person, tend) {
		t.Error("a person with no life does not take a tend")
	}
	robot, err := factory.Create("hauler_robot", 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if components.IsPerson(robot) || workerai.WouldTake(ms.level, robot, tend) {
		t.Error("a robot takes a tend")
	}
	_ = lives.Get()
}
