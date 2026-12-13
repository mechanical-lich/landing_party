package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// shipVat is the ship's one vat.
func shipVat(t *testing.T, wm *WorldManager) (*ecs.Entity, *components.VatComponent) {
	t.Helper()
	vats := workerai.Vats(wm.shipLevel.level)
	if len(vats) != 1 {
		t.Fatalf("%d vats aboard, want 1", len(vats))
	}
	return vats[0], components.VatOf(vats[0])
}

// shipAlgae is the algae in the ship's stores.
func shipAlgae(wm *WorldManager) int {
	return storage.Summarize(storage.LevelProvider{Level: wm.shipLevel.level}, []string{wm.shipSettlementName()})["algae"]
}

// A human ship starts with one vat, empty and untended, where the spot
// says; nothing grows until a Farmer tends it.
func TestFarmStartingVat(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	vat, v := shipVat(t, wm)
	pc := vat.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if at := ship.VatSpot(); pc.GetX() != at[0] || pc.GetY() != at[1] || pc.GetZ() != at[2] {
		t.Errorf("vat at %d,%d,%d, want %v", pc.GetX(), pc.GetY(), pc.GetZ(), at)
	}
	for _, e := range wm.ShipColonists() {
		workerai.SetJob(e, "labourer")
	}
	setHour(wm, 9)
	shipTicks(wm, 400)
	if v.Grown != 0 || lives.VatTended(v, lives.Now()) {
		t.Errorf("an untended vat grew: %+v", *v)
	}
	if !strings.Contains(foodLine("Ship", wm.shipLevel.level), "no Farmer") {
		t.Errorf("food line %q does not say the vat has no Farmer", foodLine("Ship", wm.shipLevel.level))
	}
}

// A vat grows by the clock while tended, whatever ticks it: counted at any
// cadence, it grows the same; untended, it holds what it has.
func TestFarmVatGrowsByTheClock(t *testing.T) {
	f := lives.Get().Farm
	a, b := &components.VatComponent{}, &components.VatComponent{}
	start := 10 * lives.TicksPerDay
	lives.VatGrow(a, start)
	lives.VatGrow(b, start)
	lives.TendVat(a, start)
	lives.TendVat(b, start)
	for now := start; now <= start+f.TendTicks+500; now++ { // a live level: every tick
		lives.VatGrow(a, now)
	}
	lives.VatGrow(b, start+f.TendTicks+500) // a level frozen the while: once
	if a.Grown != b.Grown || a.Grown != min(f.TendTicks, f.GrowTicks()) {
		t.Errorf("grown %d counted every tick, %d at once, want %d", a.Grown, b.Grown, min(f.TendTicks, f.GrowTicks()))
	}
	held := a.Grown
	lives.VatGrow(a, start+5*lives.TicksPerDay)
	if a.Grown != held {
		t.Errorf("an untended vat went on from %d to %d", held, a.Grown)
	}
	// Tended for its whole growth, it ripens in grow_days and holds there.
	c := &components.VatComponent{}
	lives.VatGrow(c, start)
	for d := 0; d < f.GrowDays+2; d++ {
		lives.TendVat(c, start+d*f.TendTicks)
	}
	lives.VatGrow(c, start+(f.GrowDays+2)*f.TendTicks)
	if !lives.VatRipe(c) || c.Grown != f.GrowTicks() {
		t.Errorf("after %d tended days: grown %d of %d", f.GrowDays+2, c.Grown, f.GrowTicks())
	}
	if n := lives.HarvestVat(c, start+(f.GrowDays+2)*f.TendTicks); n != f.Yield || c.Grown != 0 {
		t.Errorf("harvest gave %d (want %d), left %d grown", n, f.Yield, c.Grown)
	}
}

// Someone takes the Farmer's job once the vat's tend is queued, tends it,
// and harvests it when ripe: algae in the hold. A robot never takes the
// work.
func TestFarmFarmerTendsAndHarvests(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	_, v := shipVat(t, wm)
	setHour(wm, 9)
	shipTicks(wm, 200)
	if farmersOn(wm.shipLevel.level) == 0 {
		t.Fatal("nobody took the Farmer's job with a vat to tend")
	}
	shipTicks(wm, 600)
	if !lives.VatTended(v, lives.Now()) {
		t.Fatalf("the vat was not tended: %+v (now %d)", *v, lives.Now())
	}
	v.Grown = lives.Get().Farm.GrowTicks()
	before := shipAlgae(wm)
	shipTicks(wm, 900)
	if v.Grown >= lives.Get().Farm.GrowTicks() {
		for _, tk := range settlement.Settlements[wm.shipSettlementName()].Tasks.GetTasks() {
			t.Logf("task %s %d,%d done=%v inprog=%v data=%+v", tk.Action, tk.X, tk.Y, tk.Completed, tk.InProgress, tk.Data)
		}
		for _, e := range wm.ShipColonists() {
			l := components.LifeOf(e)
			t.Logf("%s %s phase=%v", colonistName(e), l.Job, workerai.PhaseOf(e))
		}
		t.Fatal("the ripe vat was not harvested")
	}
	if got := shipAlgae(wm) - before; got <= 0 {
		// The harvest may still be in the Farmer's bag on its way.
		carried := 0
		for _, e := range wm.ShipColonists() {
			for _, it := range e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
				if it.Blueprint == "algae" {
					carried += it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
				}
			}
		}
		if carried == 0 {
			t.Errorf("harvested, but no algae stored or carried")
		}
	}
}

// A farm task is a person's: a worker with no life passes it by.
func TestFarmWorkIsForPeople(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	s := settlement.Settlements[wm.shipSettlementName()]
	for _, e := range wm.ShipColonists() {
		workerai.SetJob(e, "labourer")
	}
	robot, err := factory.Create("hauler_robot", 0, 0, 0)
	if err != nil {
		t.Skip("no hauler robot blueprint")
	}
	cx, cy, cz := ship.HullCenter()
	robot.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent).SetPosition(cx, cy, cz)
	tagColonistSettlement(robot, wm.shipSettlementName())
	wm.shipLevel.level.AddEntity(robot)
	setHour(wm, 9)
	shipTicks(wm, 300)
	for _, tk := range s.Tasks.GetTasks() {
		if task_requests.IsFarmAction(tk.Action) && (tk.InProgress || tk.Completed) {
			t.Fatalf("a %s was taken with no Farmer", tk.Action)
		}
	}
}

// With food in the stores a person eats it; with only algae they eat it
// raw, at a mood. A Cook makes algae mash from it before biomass meals.
func TestFarmEatingAlgae(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	lvl := wm.shipLevel.level
	noFood := func(items []*ecs.Entity) []*ecs.Entity {
		var keep []*ecs.Entity
		for _, it := range items {
			if !it.HasComponent(rlcomponents.Food) && it.Blueprint != "fruit" { // fruit is eaten before algae
				keep = append(keep, it)
			}
		}
		return keep
	}
	for _, e := range lvl.Entities { // no food anywhere aboard: the rations go
		if e.HasComponent(components.Storage) {
			st := e.GetComponent(components.Storage).(*components.StorageComponent)
			st.Items = noFood(st.Items)
		}
		if e.HasComponent(rlcomponents.Inventory) {
			inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
			inv.Bag = noFood(inv.Bag)
		}
	}
	sc := wm.ShipHoldEntity().GetComponent(components.Storage).(*components.StorageComponent)
	algae, err := factory.Create("algae", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	algae.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 20
	sc.Items = append(sc.Items, algae)
	e := wm.ShipColonists()[0]
	nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
	nc.Hunger = nc.MaxHunger - 5
	if !workerai.FoodAvailable(lvl, e) {
		t.Fatal("algae alone is not food to a hungry person")
	}
	setHour(wm, 9)
	l := components.LifeOf(e)
	for i := 0; i < 400 && !lives.HasMood(l, "ate_raw_algae"); i++ {
		shipTicks(wm, 1)
	}
	if !lives.HasMood(l, "ate_raw_algae") {
		t.Fatalf("%s did not eat raw algae (hunger %d)", colonistName(e), nc.Hunger)
	}
	if lvl.Food.Eaten <= 0 {
		t.Error("the food line counted nothing eaten")
	}
}

// The cook's stock reaches for meals from fruit first (materials stage 1),
// and for algae mash when there is no fruit.
func TestFarmCookStocksAlgae(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := wm.shipLevel
	s := settlement.Settlements[wm.shipSettlementName()]
	cx, cy, cz := ship.HullCenter()
	stove, err := factory.Create("stove", cx-2, cy+2, cz)
	if err != nil {
		t.Fatal(err)
	}
	ms.level.AddEntity(stove)
	recipeQueued := func() string {
		for _, tk := range s.Tasks.GetTasks() {
			if cr, ok := tk.Data.(task_requests.CraftRequest); ok && !tk.Completed {
				return cr.RecipeID
			}
		}
		return ""
	}
	workerai.StockMealsForTest(ms.level, s)
	if got := recipeQueued(); got != "cook_meal" {
		t.Errorf("with fruit in the hold the cook queued %q, want cook_meal", got)
	}
	var crafts []*task.Task
	for _, tk := range s.Tasks.GetTasks() {
		if _, ok := tk.Data.(task_requests.CraftRequest); ok {
			crafts = append(crafts, tk)
		}
	}
	for _, tk := range crafts {
		s.Tasks.RemoveTask(tk)
	}
	hold := wm.ShipHoldEntity().GetComponent(components.Storage).(*components.StorageComponent)
	hold.DeductResource("fruit", hold.CountResource("fruit"))
	algae, _ := factory.Create("algae", 0, 0, 0)
	algae.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 5
	hold.Items = append(hold.Items, algae)
	workerai.StockMealsForTest(ms.level, s)
	if got := recipeQueued(); got != "cook_algae" {
		t.Errorf("with algae and no fruit the cook queued %q, want cook_algae", got)
	}
}

// The Farmer opens with a vat, the Refiner with a digester; the digester's
// recipe is the Refiner's alone.
func TestFarmJobsOpen(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	open := func() map[string]bool {
		m := map[string]bool{}
		for _, j := range workerai.OpenJobs(wm.shipLevel.level) {
			m[j.ID] = true
		}
		return m
	}
	if o := open(); !o["farmer"] || o["refiner"] {
		t.Errorf("aboard with a vat: open %v", o)
	}
	cx, cy, cz := ship.HullCenter()
	dig, err := factory.Create("digester", cx+2, cy+2, cz)
	if err != nil {
		t.Fatal(err)
	}
	wm.shipLevel.level.AddEntity(dig)
	if !open()["refiner"] {
		t.Error("a digester did not open the Refiner's job")
	}
	d := lives.Get()
	if !d.Job("refiner").Takes("craft", false, "digester") || d.Job("crafter").Takes("craft", false, "digester") {
		t.Error("the digester's craft is not the Refiner's alone")
	}
	if !d.Job("crafter").Takes("craft", false, "fuel_refiner") || d.Job("refiner").Takes("craft", false, "fuel_refiner") {
		t.Error("the fuel refiner is not the Crafter's")
	}
}

// The food line's counts are saved with each level: after a save and a
// load mid-day, the ship's and the site's ledgers and lines are as they
// were, and the day carries on rather than rolling.
func TestFarmFoodLineSurvivesSaveAndLoad(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	if lives.Now == nil {
		t.Fatal("no campaign clock")
	}
	cx, cy, cz := ship.HullCenter()
	vat, err := factory.Create("algae_vat", cx+2, cy, cz)
	if err != nil {
		t.Fatal(err)
	}
	wm.shipLevel.level.AddEntity(vat)
	day := lives.Now() / lives.TicksPerDay
	shipFood, siteFood := &wm.shipLevel.level.Food, &wm.Current().level.Food
	shipFood.NoteGrown(day-1, 2.5)
	shipFood.NoteEaten(day-1, 120)
	shipFood.NoteGrown(day, 1.25) // yesterday rolls into Prev
	shipFood.NoteEaten(day, 40)
	siteFood.NoteEaten(day, 80) // the first day: today so far
	wantShip, wantSite := *shipFood, *siteFood
	wantLines := [2]string{foodLine("Ship", wm.shipLevel.level), foodLine("Site", wm.Current().level)}
	if !strings.Contains(wantLines[0], "yesterday") || !strings.Contains(wantLines[1], "today so far") || wantSite.HasPrev {
		t.Fatalf("set-up lines %q", wantLines)
	}

	loaded := reloadCampaign(t, wm)
	if got := loaded.shipLevel.level.Food; got != wantShip {
		t.Errorf("ship ledger %+v after load, want %+v", got, wantShip)
	}
	if got := loaded.Current().level.Food; got != wantSite {
		t.Errorf("site ledger %+v after load, want %+v", got, wantSite)
	}
	gotLines := [2]string{foodLine("Ship", loaded.shipLevel.level), foodLine("Site", loaded.Current().level)}
	if gotLines != wantLines {
		t.Errorf("lines after load %q, want %q", gotLines, wantLines)
	}
	// Still today: counting on adds to the saved day, no early roll.
	loaded.shipLevel.level.Food.NoteEaten(day, 40)
	if f := loaded.shipLevel.level.Food; f.Eaten != 80 || f.PrevEaten != 120 || f.Day != day {
		t.Errorf("after counting on the same day: %+v", f)
	}
}

// Aboard, with nobody set to a job, someone chooses the Farmer's work and
// keeps the ship's vat tended day after day: farming suits a constitution
// of 10 as well as any work suits its stat (farmers by choice, 2026-12-13;
// before, a colonist had no Con, Farmer's stat, and nobody chose it over
// the job they fell into).
func TestFarmFarmerByChoiceKeepsVatTended(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	_, v := shipVat(t, wm)
	setHour(wm, 9)
	tended, samples, farmed := 0, 0, 0
	for i := 0; i < 2*lives.TicksPerDay/50; i++ {
		shipTicks(wm, 50)
		if i < 20 {
			continue // the first tend: someone notices, walks there, tends
		}
		samples++
		if lives.VatTended(v, lives.Now()) || lives.VatRipe(v) {
			tended++
		}
		if farmersOn(wm.shipLevel.level) > 0 {
			farmed++
		}
	}
	if farmed*100 < samples*95 {
		t.Errorf("someone held Farmer in %d of %d samples", farmed, samples)
	}
	if tended*100 < samples*95 {
		t.Errorf("the vat was tended in %d of %d samples: %+v", tended, samples, *v)
	}
}

// A person from a save made before colonists had a Con (version 21: Con 0,
// or a vessel's lean points) loads with the blueprint's Con added, so they
// farm like anyone; one saved since keeps theirs (farmers by choice,
// 2026-12-13). The save's shape does not change.
func TestOldSavePersonGetsCon(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	e := wm.ShipColonists()[0]
	sc := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
	base := sc.Con
	if base < 10 {
		t.Fatalf("a colonist with Con %d", base)
	}
	for _, c := range []struct{ saved, want int }{{0, 10}, {2, 12}, {base, base}, {base + 3, base + 3}} {
		sc.Con = c.saved
		got := world.RebuildLiveEntity(world.EntityToSaveEntity(e))
		if gc := got.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent).Con; gc != c.want {
			t.Errorf("saved Con %d loads as %d, want %d", c.saved, gc, c.want)
		}
	}
	sc.Con = base
}
