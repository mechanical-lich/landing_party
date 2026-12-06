package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Farming, stage 2 (docs/developer/farming.md): farm plots, grow trays and
// native crops.

// shipStock is a blueprint's count in the ship's stores and its people's
// bags.
func shipStock(wm *WorldManager, bp string) int {
	n := storage.Summarize(storage.LevelProvider{Level: wm.shipLevel.level}, []string{wm.shipSettlementName()})[bp]
	for _, e := range wm.ShipColonists() {
		for _, it := range e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
			if it.Blueprint == bp {
				n += carriedUnits(it)
			}
		}
	}
	return n
}

func carriedUnits(it *ecs.Entity) int {
	if it.HasComponent(components.Material) {
		return it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
	}
	return 1
}

// loadFarmWorlds loads the map types and biomes (their climates), before
// any t.Chdir.
func loadFarmWorlds(t *testing.T) {
	t.Helper()
	if err := mapdef.Load("data/maps"); err != nil {
		t.Fatalf("load maps: %v", err)
	}
	if err := generation.LoadBiomes("data/biomes"); err != nil {
		t.Fatalf("load biomes: %v", err)
	}
}

// addTray puts a grow tray aboard at the hull centre plus (dx, dy).
func addTray(t *testing.T, wm *WorldManager, dx, dy int) (*ecs.Entity, *components.VatComponent) {
	t.Helper()
	cx, cy, cz := ship.HullCenter()
	tray, err := factory.Create("grow_tray", cx+dx, cy+dy, cz)
	if err != nil {
		t.Fatal(err)
	}
	wm.shipLevel.level.AddEntity(tray)
	v := components.VatOf(tray)
	if v == nil || !v.Plot || !v.Tray {
		t.Fatalf("grow tray's component %+v", v)
	}
	return tray, v
}

// Each crop's needs decide where it grows: a tray (lit, temperate, soil)
// grows grain and gourds, not cold-world tubers; the biomes' climates give
// grain to forest and plains, tubers to tundra, gourds to the desert; the
// moon grows nothing.
func TestFarmCropNeeds(t *testing.T) {
	useContentTables(t)
	loadFarmWorlds(t)
	f := lives.Get().Farm
	grows := func(crop, biome string) bool {
		c := f.CropByID(crop)
		if c == nil {
			t.Fatalf("no crop %s", crop)
		}
		if biome == "tray" {
			return c.GrowsIn(f.TrayClimate)
		}
		b := generation.GetBiome(biome)
		if b == nil {
			t.Fatalf("no biome %s", biome)
		}
		return c.GrowsIn(lives.Climate(b.Climate))
	}
	for _, tc := range []struct {
		crop, where string
		want        bool
	}{
		{"grain", "tray", true}, {"gourd", "tray", true}, {"tuber", "tray", false},
		{"grain", "forest", true}, {"grain", "plains", true}, {"grain", "tundra", false}, {"grain", "desert", false},
		{"tuber", "tundra", true}, {"tuber", "forest", false},
		{"gourd", "desert", true}, {"gourd", "tundra", false},
		{"grain", "regolith", false}, {"tuber", "regolith", false}, {"gourd", "regolith", false},
	} {
		if got := grows(tc.crop, tc.where); got != tc.want {
			t.Errorf("%s in %s: grows %v, want %v", tc.crop, tc.where, got, tc.want)
		}
	}
	// The reason is told by need: a cold-world tuber in a tray wants cold.
	if why := whyNot(f.CropByID("tuber"), f.TrayClimate); !strings.Contains(why, "cold") || !strings.Contains(why, "temperate") {
		t.Errorf("tuber in a tray: %q", why)
	}
	if got := strings.Join(trayCrops(), ","); got != "Grain,Gourd" {
		t.Errorf("trays grow %q", got)
	}
	if got := strings.Join(mapCrops("earth_like"), ","); got != "Grain,Tuber,Gourd" {
		t.Errorf("an earth-like world grows %q", got)
	}
	if got := mapCrops("moon"); len(got) != 0 {
		t.Errorf("the moon grows %v", got)
	}
}

// A wild crop plant is foraged for its seed and a little of its harvest,
// leaving a gathered look that regrows into it, and every wild plant's drops still convert to biomass for the hive, the
// autonz and the greys (decision 8 of the materials plan: nothing lost).
func TestFarmWildCropsAndConversion(t *testing.T) {
	useContentTables(t)
	fd := campaign.LoadFactionData()
	for _, c := range lives.Get().Farm.Crops {
		e := factory.GetBlueprint(c.Wild)
		if e == nil || !components.IsForageable(e) || !e.HasComponent(components.Drops) {
			t.Fatalf("wild %s: not a forageable plant with drops", c.Wild)
		}
		// Foraged, it leaves its gathered look, which grows back into it.
		ch := e.GetComponent(components.Choppable).(*components.ChoppableComponent)
		if g := components.GatheredOf(factory.GetBlueprint(ch.Gathered)); g == nil || g.RegrowInto != c.Wild || g.RegrowDays <= 0 {
			t.Errorf("wild %s leaves %q, gathered %+v", c.Wild, ch.Gathered, g)
		}
		drops := map[string]int{}
		for _, it := range e.GetComponent(components.Drops).(*components.DropsComponent).Items {
			drops[it]++
		}
		if drops[c.Seed] < 1 || drops[c.Item] < 1 {
			t.Errorf("wild %s drops %v, want its seed and %s", c.Wild, drops, c.Item)
		}
		for _, doc := range []string{"hive", "autonz", "greyish"} {
			st := fd.Doctrine(doc).Settlement
			for bp := range drops {
				if st.ConvertsTo(bp) != "biomass" {
					t.Errorf("%s does not convert %s (from %s) to biomass", doc, bp, c.Wild)
				}
			}
		}
	}
}

// Plots and trays are behind Agronomy; the vat is not. The plot is built on
// a site only, the tray aboard only.
func TestFarmPlotsNeedResearch(t *testing.T) {
	useContentTables(t)
	if _, ok := research.GetTech("agronomy"); !ok {
		t.Fatal("no agronomy tech")
	}
	plot, tray, vat := construction.GetBuildable("farm_plot"), construction.GetBuildable("grow_tray"), construction.GetBuildable("algae_vat")
	if plot.RequiredTech != "agronomy" || tray.RequiredTech != "agronomy" || vat.RequiredTech != "" {
		t.Errorf("techs: plot %q, tray %q, vat %q", plot.RequiredTech, tray.RequiredTech, vat.RequiredTech)
	}
	if !plot.SiteOnly || plot.ShipOnly || !tray.ShipOnly || tray.SiteOnly {
		t.Errorf("plot site-only %v, tray ship-only %v", plot.SiteOnly, tray.ShipOnly)
	}
	offered := func(techs []string) bool {
		for _, b := range construction.ListBuildablesForTechs(techs) {
			if b.Name == plot.Name {
				return true
			}
		}
		return false
	}
	if offered(nil) || !offered([]string{"agronomy"}) {
		t.Errorf("the farm plot offered without agronomy %v, with it %v", offered(nil), offered([]string{"agronomy"}))
	}
}

// Aboard a colony ship (grain seed in its hold), a grow tray picks grain,
// a Farmer fetches a seed and sows it, tends it, and harvests it when ripe:
// grain and seed back to the stores; the tray waits to be sown again. A
// tuber is refused (a cold-world crop), and why is said.
func TestFarmTrayAboard(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	s := settlement.Settlements[wm.shipSettlementName()]
	tray, v := addTray(t, wm, 2, -1)
	// The Farmer is the person nearest the tray, set by the player. Left to
	// choose, who farms follows the disliked-job hash, which moves whenever
	// a job is added (wounds stage 1 added the Medic); a Farmer from the
	// start room's bottom row then cannot path past the crowd to the tray
	// (the known crowd limit of the pathfinder), which is not this test's
	// subject.
	tx, ty, _, _ := posOf(tray)
	var farmer *ecs.Entity
	for _, e := range wm.ShipColonists() {
		x, y, _, _ := posOf(e)
		if fx, fy, _, _ := posOf(farmer); farmer == nil || max(abs(x-tx), abs(y-ty)) < max(abs(fx-tx), abs(fy-ty)) {
			farmer = e
		}
	}
	workerai.SetJob(farmer, "farmer")
	seed0 := shipStock(wm, "grain_seed")
	if seed0 == 0 {
		t.Fatal("the colony ship's hold has no grain seed")
	}
	if why := sowPlot(wm.shipLevel.level, s, tray, "tuber"); !strings.Contains(why, "will not grow") {
		t.Errorf("tuber in a tray: %q, want a refusal", why)
	}
	setHour(wm, 9)
	shipTicks(wm, 20)
	if v.Crop != "grain" {
		t.Fatalf("the tray picked %q, want grain", v.Crop)
	}
	// Up to a day: the Farmer's path to the tray may be blocked by the
	// crowd in the start room (the pathfinder's known limit) until the
	// others leave for their shifts or their beds. 1,500 ticks once spanned
	// two days; a day is now 18,000. A stopped task waits its delay in
	// ticks, as in the game.
	tick := tickClock(t)
	for i := 0; i < lives.TicksPerDay && !v.Sown; i++ {
		shipTicks(wm, 1)
		tick()
	}
	if !v.Sown {
		for _, tk := range s.Tasks.GetTasks() {
			t.Logf("task %s %d,%d done=%v inprog=%v data=%+v", tk.Action, tk.X, tk.Y, tk.Completed, tk.InProgress, tk.Data)
		}
		t.Fatalf("the tray was not sown: %+v (farmers %d)", *v, farmersOn(wm.shipLevel.level))
	}
	if got := shipStock(wm, "grain_seed"); got != seed0-1 {
		t.Errorf("grain seed %d after sowing, want %d", got, seed0-1)
	}
	if lives.VatLook(v) == "tilled" {
		t.Errorf("a sown tray looks tilled")
	}
	if why := sowPlot(wm.shipLevel.level, s, tray, "gourd"); why == "" {
		t.Error("a sown tray took another crop")
	}
	c := lives.Get().Farm.CropByID("grain")
	v.Grown = lives.GrowTicksOf(v)
	grain0 := shipStock(wm, "grain")
	shipTicks(wm, 1500)
	if v.Sown && v.Grown >= lives.GrowTicksOf(v) {
		t.Fatal("the ripe tray was not harvested")
	}
	if got := shipStock(wm, "grain") - grain0; got < c.Yield {
		t.Errorf("harvest gave %d grain, want %d", got, c.Yield)
	}
	// Seed: one sown, seed_back back, and perhaps another sown since.
	if got := shipStock(wm, "grain_seed"); got < seed0-2+c.SeedBack {
		t.Errorf("grain seed %d after the harvest, want at least %d", got, seed0-2+c.SeedBack)
	}
}

// With no seed held, a plot waits for seed and the food line says so; a
// plot on a site reads its biome's climate; a plot off any biome (the ship,
// a station) grows nothing.
func TestFarmPlotClimateAndTrouble(t *testing.T) {
	loadFarmWorlds(t)
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	site := wm.Current()
	lvl := site.level
	if lvl.BiomeMap == nil {
		lvl.AllocTerrain()
	}
	x, y, z := 3, 3, 0
	plot, err := factory.Create("farm_plot", x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	lvl.AddEntity(plot)
	v := components.VatOf(plot)
	lvl.SetBiome(x, y, "tundra")
	if why := sowPlot(lvl, site.MainSettlement, plot, "grain"); !strings.Contains(why, "cold") {
		t.Errorf("grain on tundra: %q", why)
	}
	if why := sowPlot(lvl, site.MainSettlement, plot, "tuber"); why != "" {
		t.Errorf("tuber on tundra refused: %q", why)
	}
	if v.Crop != "tuber" {
		t.Fatalf("crop %q", v.Crop)
	}
	if lines := strings.Join(plotLines(lvl, plot), "\n"); !strings.Contains(lines, "Grain: will not grow here") || !strings.Contains(lines, "Tuber: grows here") {
		t.Errorf("inspector lines:\n%s", lines)
	}
	if why := vatTrouble(lvl, workerai.Vats(lvl)); !strings.Contains(why, "a plot waits for seed") {
		t.Errorf("trouble %q, want a plot waiting for seed", why)
	}
	lvl.SetBiome(x, y, "forest")
	if why := whyNot(lives.Get().Farm.CropByID("grain"), climateOf(lvl, v, x, y)); why != "" {
		t.Errorf("grain in a forest: %q", why)
	}
	lvl.SetBiome(x, y, "")
	if cl := climateOf(lvl, v, x, y); len(cl) != 0 {
		t.Errorf("off any biome the ground gives %v", cl)
	}
	// Aboard, the plot is refused; a tray is the ship's.
	wm.shipLevel.MainSettlement = settlement.Settlements[wm.shipSettlementName()]
	if wm.shipLevel.queueBuild("farm_plot", 2, 2, 0) {
		t.Error("a farm plot was ordered aboard")
	}
}

// A sown tray's growth counts on the food line in meals (two grain a meal),
// and a tray waiting on a Farmer is named.
func TestFarmFoodLineCountsTrays(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	for _, e := range wm.ShipColonists() {
		workerai.SetJob(e, "labourer")
	}
	_, v := addTray(t, wm, 2, -1)
	now := lives.Now()
	v.Crop = "grain"
	lives.VatGrow(v, now)
	lives.SowVat(v, now)
	lvl := wm.shipLevel.level
	before := lvl.Food.Grown
	c := lives.Get().Farm.CropByID("grain")
	ticks := lives.Get().Farm.TendTicks / 2
	for i := 0; i < ticks; i++ {
		wm.TickBackground(nil)
	}
	got := lvl.Food.Grown - before
	if lvl.Food.HasPrev && lvl.Food.Day != now/lives.TicksPerDay {
		t.Skip("the day rolled during the run")
	}
	vatShare := float64(lives.Get().Farm.Yield) / float64(lives.Get().Farm.GrowTicks()) // the vat's, if it was tended
	want := float64(lives.Now()-now) * float64(c.Yield) / float64(lives.GrowTicksOf(v)) / float64(c.PerMeal)
	if got < want*0.9 || got > want*1.1+vatShare*float64(ticks) {
		t.Errorf("the food line grew %.3f meals, want about %.3f", got, want)
	}
	v.TendedUntil = lives.Now()
	if why := vatTrouble(lvl, workerai.Vats(lvl)); !strings.Contains(why, "tray") || !strings.Contains(why, "no Farmer") {
		t.Errorf("trouble %q, want the tray named with no Farmer", why)
	}
}

// The Cook makes meals from crops when there is no fruit, before algae
// mash (a meal has no mood).
func TestFarmCookStocksCrops(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := wm.shipLevel
	s := settlement.Settlements[wm.shipSettlementName()]
	cx, cy, cz := ship.HullCenter()
	stove, err := factory.Create("stove", cx-2, cy+2, cz)
	if err != nil {
		t.Fatal(err)
	}
	ms.level.AddEntity(stove)
	hold := wm.ShipHoldEntity().GetComponent(components.Storage).(*components.StorageComponent)
	hold.DeductResource("fruit", hold.CountResource("fruit"))
	for _, bp := range []string{"algae", "gourd"} {
		it, _ := factory.Create(bp, 0, 0, 0)
		it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 6
		hold.Items = append(hold.Items, it)
	}
	workerai.StockMealsForTest(ms.level, s)
	got := ""
	for _, tk := range s.Tasks.GetTasks() {
		if cr, ok := tk.Data.(task_requests.CraftRequest); ok && !tk.Completed {
			got = cr.RecipeID
		}
	}
	if got != "cook_gourd" {
		t.Errorf("with gourds and algae the cook queued %q, want cook_gourd", got)
	}
}

// A tray's crop and sowing, and a queued sowing with its seed delivered,
// survive a save and a load.
func TestFarmTraySurvivesSaveAndLoad(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	cx, cy, cz := ship.HullCenter()
	tray, err := factory.Create("grow_tray", cx+2, cy, cz)
	if err != nil {
		t.Fatal(err)
	}
	wm.shipLevel.level.AddEntity(tray)
	v := components.VatOf(tray)
	v.Crop, v.Sown, v.Grown, v.Last, v.TendedUntil = "gourd", true, 300, 1000, 1500
	other, _ := factory.Create("grow_tray", cx+3, cy, cz)
	wm.shipLevel.level.AddEntity(other)
	components.VatOf(other).Crop = "grain"
	wm.shipLevel.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.SowAction, X: cx + 3, Y: cy, Z: cz,
		Data: task_requests.FarmRequest{Required: 8, Cost: map[string]int{"grain_seed": 1}, Delivered: map[string]int{"grain_seed": 1}}})
	loaded := reloadCampaign(t, wm)
	var gotSown, gotWaiting *components.VatComponent
	for _, e := range workerai.Vats(loaded.shipLevel.level) {
		if g := components.VatOf(e); g.Plot && g.Sown {
			gotSown = g
		} else if g.Plot {
			gotWaiting = g
		}
	}
	if gotSown == nil || *gotSown != *v {
		t.Errorf("sown tray after load %+v, want %+v", gotSown, *v)
	}
	if gotWaiting == nil || gotWaiting.Crop != "grain" || !gotWaiting.Tray {
		t.Errorf("waiting tray after load %+v", gotWaiting)
	}
	var sow *task.Task
	for _, tk := range loaded.shipLevel.MainSettlement.Tasks.GetTasks() {
		if tk.Action == task_requests.SowAction {
			sow = tk
		}
	}
	if sow == nil {
		t.Fatal("the sowing was not saved")
	}
	if fr, ok := sow.Data.(task_requests.FarmRequest); !ok || fr.Cost["grain_seed"] != 1 || fr.Delivered["grain_seed"] != 1 {
		t.Errorf("sowing after load %+v", sow.Data)
	}
}

// posOf is e's tile (zeros and false for nil or no position).
func posOf(e *ecs.Entity) (int, int, int, bool) {
	if e == nil {
		return 0, 0, 0, false
	}
	pc, ok := entityPos(e)
	if !ok {
		return 0, 0, 0, false
	}
	return pc.GetX(), pc.GetY(), pc.GetZ(), true
}
