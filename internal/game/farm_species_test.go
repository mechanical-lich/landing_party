package game

import (
	"reflect"
	"sort"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Farming, stage 4 (docs/developer/farming.md, "Stage 4"): more crops and
// animals per biome, and the yields that are not plain food.

// settledBiomes are the biomes a colony settles with air to breathe (the
// earth-like, desert, frozen, alien and ocean worlds' land). The moon's and
// the asteroids' have none, so nothing grows outdoors there; a shallow sea
// is water.
var settledBiomes = []string{"forest", "plains", "tundra", "desert", "volcanic_island", "alien_forest", "crystal_field"}

// biomeWildCrops is the crops found wild in a biome (a wild plant scattered
// or spawned there) that also grow there, in data order.
func biomeWildCrops(t *testing.T, id string) []string {
	t.Helper()
	b := generation.GetBiome(id)
	if b == nil {
		t.Fatalf("no biome %s", id)
	}
	wild := map[string]bool{}
	for _, f := range b.Features {
		if bp, _ := f.Params["blueprint"].(string); bp != "" {
			wild[bp] = true
		}
	}
	for _, sp := range b.Spawnables {
		wild[sp.Blueprint] = true
	}
	var out []string
	for _, c := range lives.Get().Farm.Crops {
		if wild[c.Wild] && c.GrowsIn(lives.Climate(b.Climate)) {
			out = append(out, c.ID)
		}
	}
	return out
}

// biomeAnimals is the kept species that turn up wild in a biome, in data
// order.
func biomeAnimals(t *testing.T, id string) []string {
	t.Helper()
	b := generation.GetBiome(id)
	var out []string
	for _, a := range lives.Get().Farm.Animals {
		for _, sp := range b.Spawnables {
			if sp.Blueprint == a.Blueprint && sp.Max > 0 && sp.PerDay > 0 {
				out = append(out, a.ID)
				break
			}
		}
	}
	return out
}

// Every biome a colony can settle has a choice of crops (found wild there
// and growing there) and of animals (wild there), with different needs and
// returns.
func TestFarmSpeciesByBiome(t *testing.T) {
	useContentTables(t)
	loadFarmWorlds(t)
	want := map[string][2][]string{
		"forest":          {{"grain", "bean", "feverwort"}, {"critter", "fowl", "scurrier"}},
		"plains":          {{"grain", "flax"}, {"critter", "fowl", "scurrier"}},
		"tundra":          {{"tuber", "flax"}, {"critter", "yeti", "snowbird"}},
		"desert":          {{"gourd", "gumweed"}, {"beetle", "lizard"}},
		"volcanic_island": {{"gumweed", "bean"}, {"beetle", "lizard"}},
		"alien_forest":    {{"bean", "bloompod", "feverwort"}, {"critter", "bulb_walker"}},
		"crystal_field":   {{"lichen", "sedge"}, {"critter", "mote"}},
	}
	for _, id := range settledBiomes {
		crops, animals := biomeWildCrops(t, id), biomeAnimals(t, id)
		if !reflect.DeepEqual(crops, want[id][0]) {
			t.Errorf("%s: wild crops %v, want %v", id, crops, want[id][0])
		}
		if !reflect.DeepEqual(animals, want[id][1]) {
			t.Errorf("%s: animals %v, want %v", id, animals, want[id][1])
		}
		if len(crops) < 2 || len(animals) < 2 {
			t.Errorf("%s: no choice: crops %v, animals %v", id, crops, animals)
		}
		// A choice: the crops differ in what they give or how they grow.
		f := &lives.Get().Farm
		if len(crops) >= 2 {
			a, b := f.CropByID(crops[0]), f.CropByID(crops[1])
			if a.Item == b.Item && a.GrowDays == b.GrowDays && a.Yield == b.Yield {
				t.Errorf("%s: %s and %s are the same crop", id, a.ID, b.ID)
			}
		}
	}
	// Every wild plant and animal named is a blueprint, and every new one is
	// placed from a random stream of its own (so the rest of a world is as
	// it was).
	for _, id := range settledBiomes {
		for _, f := range generation.GetBiome(id).Features {
			bp, _ := f.Params["blueprint"].(string)
			for _, c := range lives.Get().Farm.Crops {
				if c.Wild == bp && f.Stream == "" {
					t.Errorf("%s: wild crop %s scattered from the shared stream", id, bp)
				}
			}
		}
		for _, sp := range generation.GetBiome(id).Spawnables {
			if !factory.BlueprintExists(sp.Blueprint) {
				t.Errorf("%s spawns %s, no blueprint", id, sp.Blueprint)
			}
		}
	}
}

// Each crop loads, grows in a plot on its own ground and is harvested for
// its yield; each animal's pen gives its produce and breeds.
func TestFarmSpeciesGrowAndYield(t *testing.T) {
	useContentTables(t)
	loadFarmWorlds(t)
	f := &lives.Get().Farm
	for _, c := range f.Crops {
		var home string
		for _, id := range settledBiomes {
			for _, w := range biomeWildCrops(t, id) {
				if w == c.ID && home == "" {
					home = id
				}
			}
		}
		if home == "" {
			t.Errorf("%s: found wild nowhere a colony settles", c.ID)
			continue
		}
		if !factory.BlueprintExists(c.Item) || !factory.BlueprintExists(c.Seed) || !factory.BlueprintExists(c.Wild) {
			t.Errorf("%s: item %s, seed %s or wild %s has no blueprint", c.ID, c.Item, c.Seed, c.Wild)
		}
		v := &components.VatComponent{Plot: true, Crop: c.ID}
		if !c.GrowsIn(lives.Climate(generation.GetBiome(home).Climate)) {
			t.Errorf("%s does not grow in %s", c.ID, home)
		}
		lives.SowVat(v, 1000)
		for now := 1000; now < 1000+lives.GrowTicksOf(v); now += lives.Get().Farm.TendTicks / 2 {
			lives.TendVat(v, now)
		}
		now := 1000 + lives.GrowTicksOf(v) + 1
		lives.TendVat(v, now)
		if !lives.VatRipe(v) {
			t.Errorf("%s: not ripe after %d days tended (%d%%)", c.ID, c.GrowDays, lives.VatPercent(v))
			continue
		}
		item, n := lives.YieldOf(v)
		if got := lives.HarvestVat(v, now); got != c.Yield || item != c.Item || n != c.Yield {
			t.Errorf("%s: harvest %d %s, want %d %s", c.ID, got, item, c.Yield, c.Item)
		}
		if lives.IsFood(&components.VatComponent{Plot: true, Crop: c.ID}) != (c.PerMeal > 0) {
			t.Errorf("%s: food %v with per_meal %d", c.ID, !(c.PerMeal > 0), c.PerMeal)
		}
	}
	for _, a := range f.Animals {
		sp := f.AnimalByID(a.ID)
		if !factory.BlueprintExists(a.Blueprint) {
			t.Errorf("%s: no blueprint %s", a.ID, a.Blueprint)
			continue
		}
		pair := []lives.PenAnimal{{Species: sp}, {Species: sp}}
		tr := &components.TroughComponent{Feed: 1000}
		lives.PenStep(tr, pair, 10*a.Room, 1000)
		out := lives.PenStep(tr, pair, 10*a.Room, 1000+sp.BreedTicks())
		if out.Born[a.ID] != 1 {
			t.Errorf("%s: born %v after breed days, want one", a.ID, out.Born)
		}
		if a.Produce != "" {
			if !factory.BlueprintExists(a.Produce) {
				t.Errorf("%s: produce %s has no blueprint", a.ID, a.Produce)
			}
			tr = &components.TroughComponent{Feed: 1000}
			lives.PenStep(tr, pair, 10*a.Room, 1000)
			out = lives.PenStep(tr, pair, 10*a.Room, 1000+lives.TicksPerDay)
			want := 2 * a.ProducePerDay
			if got := out.Produced[a.Produce]; got < want-0.01 {
				t.Errorf("%s: produced %.2f %s, want %.2f", a.ID, got, a.Produce, want)
			}
		}
		for item := range a.Slaughter {
			if !factory.BlueprintExists(item) {
				t.Errorf("%s: slaughter gives %s, no blueprint", a.ID, item)
			}
		}
		if len(a.Slaughter) == 0 && a.Produce == "" {
			t.Errorf("%s gives nothing", a.ID)
		}
	}
}

// The yields that are not plain food each feed a chain that exists: a
// recipe of the colony's takes it (fibre the loom, resin the press, hide
// the tannery, biomass the fuel refiner) or a build costs it (crystal); a
// bloompod cooks into a hearty meal.
func TestFarmSpecialYieldsReachTheirRecipes(t *testing.T) {
	useContentTables(t)
	st := colonySettlement(t)
	takes := map[string][]string{}
	for _, key := range st.Recipes {
		if r, ok := crafting.GetRecipe(key); ok {
			for item := range r.Cost {
				takes[item] = append(takes[item], key)
			}
		}
	}
	f := &lives.Get().Farm
	special := map[string]bool{}
	for _, c := range f.Crops {
		if c.PerMeal == 0 {
			special[c.Item] = true
		}
	}
	for _, a := range f.Animals {
		if a.Produce != "" && f.Pens.MealUnits[a.Produce] == 0 && lives.Get().Farm.RawFood[a.Produce] == 0 {
			special[a.Produce] = true
		}
		for item := range a.Slaughter {
			if item != "meat" {
				special[item] = true
			}
		}
	}
	chain := map[string]string{"fibre": "weave_cloth", "resin": "press_plastic", "hide": "tan_hide", "biomass": "refine_fuel", "feverwort": "medicine"}
	for item := range special {
		if want, ok := chain[item]; ok {
			found := false
			for _, k := range takes[item] {
				found = found || k == want
			}
			if !found {
				t.Errorf("%s: no %s among the recipes that take it %v", item, want, takes[item])
			}
			continue
		}
		if item == "crystal" {
			continue // a build material (research, the vat, the lab)
		}
		t.Errorf("special yield %s feeds no chain this test knows", item)
	}
	if r, ok := crafting.GetRecipe("cook_bloompod"); !ok || r.Output != "hearty_meal" || r.Cost["bloompod"] != 2 {
		t.Errorf("cook_bloompod %+v", r)
	}
}

// A flax harvest is fibre in the stores, and the Refiner weaves it into
// cloth at the loom; bloompods are cooked into a hearty meal before algae.
func TestFarmSpecialYieldIntoItsChain(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	s := settlement.Settlements[soleShip(wm).name()]
	tray, v := addTray(t, wm, 3, 0)
	v.Crop = "flax"
	lives.SowVat(v, 0)
	v.Grown = lives.GrowTicksOf(v)
	if !lives.VatRipe(v) {
		t.Fatal("flax tray not ripe")
	}
	hold := wm.ShipHoldEntity().GetComponent(components.Storage).(*components.StorageComponent)
	before := hold.CountResource("fibre")
	farmer := soleShip(wm).colonists()[0]
	workerai.SetJob(farmer, "farmer")
	queueAll := func() {
		workerai.QueueVatWork(ms.level, s, tray, lives.Now())
	}
	queueAll()
	if !runUntil(t, wm, func() bool { return hold.CountResource("fibre")+bagCount(farmer, "fibre") >= before+40 }) {
		t.Fatalf("flax harvest never reached the stores: %d fibre (was %d)", hold.CountResource("fibre"), before)
	}
	t.Logf("fibre %d (was %d), farmer bag %d, tick %d", hold.CountResource("fibre"), before, bagCount(farmer, "fibre"), ms.tick)
	// The fibre is the loom's: a Refiner weaves it.
	cx, cy, cz := ship.HullCenter()
	loom, err := factory.Create("loom", cx-2, cy+2, cz)
	if err != nil {
		t.Fatal(err)
	}
	ms.level.AddEntity(loom)
	refiner := soleShip(wm).colonists()[1]
	workerai.SetJob(refiner, "refiner")
	clothBefore := hold.CountResource("cloth")
	if !queueCraftAt(ms, s, "weave_cloth", loom) {
		t.Fatal("weave_cloth refused")
	}
	if !runUntil(t, wm, func() bool { return hold.CountResource("cloth")+bagCount(refiner, "cloth") > clothBefore }) {
		t.Errorf("no cloth woven from the flax's fibre")
	}
	t.Logf("cloth %d (was %d), tick %d", hold.CountResource("cloth"), clothBefore, ms.tick)
}

// colonySettlementOf is the colony doctrine's settlement block.
func colonySettlementOf() *campaign.DoctrineSettlement {
	return campaign.PlayerDoctrine(nil).Settlement
}

// bagCount is units of bp in e's bag.
func bagCount(e *ecs.Entity, bp string) int {
	n := 0
	for _, it := range e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
		if it.Blueprint == bp {
			n += carriedUnits(it)
		}
	}
	return n
}

// queueCraftAt queues recipe at station in st's queue, as the crafting
// modal does.
func queueCraftAt(ms *MainState, st *settlement.Settlement, recipe string, station *ecs.Entity) bool {
	return orderCraft(st, colonySettlementOf(), func(string) bool { return true }, recipe, station)
}

// The Cook makes a hearty meal of bloompods before algae mash.
func TestFarmCookStocksBloompods(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	s := settlement.Settlements[soleShip(wm).name()]
	cx, cy, cz := ship.HullCenter()
	stove, err := factory.Create("stove", cx-2, cy+2, cz)
	if err != nil {
		t.Fatal(err)
	}
	ms.level.AddEntity(stove)
	hold := wm.ShipHoldEntity().GetComponent(components.Storage).(*components.StorageComponent)
	hold.DeductResource("fruit", hold.CountResource("fruit"))
	for _, bp := range []string{"algae", "bloompod"} {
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
	if got != "cook_bloompod" {
		t.Errorf("with bloompods and algae the cook queued %q, want cook_bloompod", got)
	}
}

// A wild grazer (a kept species with no AI of its own) ambles by the clock
// alone, on natural ground, the same every run; it is not solid, drops
// nothing and is no faction's prey, and it can be caught.
func TestWildGrazers(t *testing.T) {
	useContentTables(t)
	run := func() [][3]int {
		lvl := world.NewLevel(30, 30, 1)
		ms := &MainState{level: lvl}
		var gs []*ecs.Entity
		for i, bp := range []string{"fowl", "black_beetle", "white_bird", "bulb_walker"} {
			e, err := factory.Create(bp, 10+i*3, 15, 0)
			if err != nil {
				t.Fatal(err)
			}
			lvl.AddEntity(e)
			gs = append(gs, e)
			if !isGrazer(e) {
				t.Fatalf("%s is not a grazer", bp)
			}
			if e.HasComponent(rlcomponents.Solid) || e.HasComponent(components.Drops) || e.HasComponent(components.FactionAI) {
				t.Errorf("%s: solid, drops or a faction AI", bp)
			}
		}
		if len(lvl.StaticEntities) != len(gs) {
			t.Fatalf("grazers not in the static list: %d", len(lvl.StaticEntities))
		}
		for tick := 0; tick < 5000; tick += farmEvery {
			ms.tick = tick
			ms.stepGrazers()
		}
		var at [][3]int
		for _, e := range gs {
			x, y, z, _ := entityXYZ(e)
			at = append(at, [3]int{x, y, z})
		}
		return at
	}
	a, b := run(), run()
	if !reflect.DeepEqual(a, b) {
		t.Errorf("grazers walked differently: %v, then %v", a, b)
	}
	moved := 0
	for i, p := range a {
		if p != [3]int{10 + i*3, 15, 0} {
			moved++
		}
	}
	if moved == 0 {
		t.Error("no grazer moved in 5000 ticks")
	}
	// A grazer is Inanimate (no system steps it) until it is kept.
	lvl := world.NewLevel(10, 10, 1)
	fowl, _ := factory.Create("fowl", 3, 3, 0)
	lvl.AddEntity(fowl)
	if !fowl.HasComponent(rlcomponents.Inanimate) || len(lvl.Entities) != 0 {
		t.Error("a wild fowl is not in the static list")
	}
	workerai.KeepAnimal(fowl, lives.Get().Farm.AnimalByBlueprint("fowl"), "")
	if fowl.HasComponent(rlcomponents.Inanimate) || isGrazer(fowl) || len(keptAnimals(lvl)) != 1 {
		t.Error("a kept fowl is still a wild grazer, or not found as kept")
	}
	// The critter keeps its own wandering AI: not a grazer.
	c, _ := factory.Create("critter", 1, 1, 0)
	if isGrazer(c) {
		t.Error("the critter counted as a grazer")
	}
	if workerai.SpeciesOf(c) == nil {
		t.Error("the critter is no longer a kept species")
	}
	// Each kept species' wild animal is catchable.
	var ids []string
	for _, sp := range lives.Get().Farm.Animals {
		e, err := factory.Create(sp.Blueprint, 2, 2, 0)
		if err != nil {
			t.Fatal(err)
		}
		if workerai.SpeciesOf(e) == nil || !e.HasComponent(rlcomponents.Health) {
			t.Errorf("%s cannot be caught", sp.ID)
		}
		ids = append(ids, sp.ID)
	}
	sort.Strings(ids)
	if len(ids) != 9 {
		t.Errorf("kept species %v", ids)
	}
}
