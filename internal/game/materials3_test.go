package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Materials stage 3, decision 7: no build, recipe or research cost asks for
// raw ore; costs ask for metal. Only the smelter's own recipe takes ore in.
func TestStage3NoOreInCosts(t *testing.T) {
	useContentTables(t)
	for key, b := range construction.ListBuildables() {
		if b.Cost["metal_ore"] > 0 {
			t.Errorf("build %s costs metal ore: %v", key, b.Cost)
		}
	}
	for _, r := range crafting.AllRecipes() {
		if r.Cost["metal_ore"] > 0 && r.Key != "smelt_metal" {
			t.Errorf("recipe %s costs metal ore: %v", r.Key, r.Cost)
		}
	}
	for key, tech := range research.AllTechs() {
		if tech.Cost["metal_ore"] > 0 {
			t.Errorf("research %s costs metal ore: %v", key, tech.Cost)
		}
	}
	// What merged since the plan asks for metal too.
	for _, key := range []string{"hull_patch", "suit_rack", "grow_tray", "digester", "loom", "resin_press", "tannery"} {
		if construction.GetBuildable(key).Cost["metal"] == 0 {
			t.Errorf("%s costs %v, want metal", key, construction.GetBuildable(key).Cost)
		}
	}
	for _, key := range []string{"refine_fuel", "repair_shield"} {
		if r, ok := crafting.GetRecipe(key); !ok || r.Cost["metal"] == 0 {
			t.Errorf("%s costs %v, want metal", key, r.Cost)
		}
	}
}

// The smelter needs no metal (a colony with none can build one), takes ore
// in and gives metal out one for one, opens the Refiner's job and is the
// Refiner's alone (decisions 3 and 6). Heavy builds take stone.
func TestStage3Smelter(t *testing.T) {
	useContentTables(t)
	b := construction.GetBuildable("smelter")
	if b.Name == "" || b.Cost["stone"] == 0 || b.Cost["metal"] > 0 || b.Cost["ferrite"] > 0 {
		t.Errorf("smelter costs %v, want stone and no metal", b.Cost)
	}
	r, ok := crafting.GetRecipe("smelt_metal")
	if !ok || r.Station != "smelter" || r.Output != "metal" || len(r.Cost) != 1 || r.Cost["metal_ore"] != max(r.Count, 1) {
		t.Errorf("smelt_metal: %+v, want ore into as much metal at the smelter", r)
	}
	d := lives.Get()
	if !d.Job("refiner").Takes("craft", false, "smelter") || d.Job("crafter").Takes("craft", false, "smelter") {
		t.Error("the smelter's craft is not the Refiner's alone")
	}
	for _, key := range []string{"bunker_wall", "bunker_floor", "advanced_wall", "advanced_floor", "mineral_bin", "hazmat_vault"} {
		if construction.GetBuildable(key).Cost["stone"] == 0 {
			t.Errorf("%s costs %v, want stone", key, construction.GetBuildable(key).Cost)
		}
	}
	if !colonySettlement(t).CanBuild("smelter") || !colonySettlement(t).CanCraft("smelt_metal") {
		t.Error("the colony cannot build a smelter or smelt")
	}
}

// A smelter standing aboard opens the Refiner's job.
func TestStage3SmelterOpensRefiner(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	cx, cy, cz := ship.HullCenter()
	e, err := factory.Create("smelter", cx+2, cy+2, cz)
	if err != nil {
		t.Fatal(err)
	}
	wm.shipLevel.level.AddEntity(e)
	open := false
	for _, j := range workerai.OpenJobs(wm.shipLevel.level) {
		open = open || j.ID == "refiner"
	}
	if !open {
		t.Error("a smelter did not open the Refiner's job")
	}
}

// A Refiner smelts stored ore into metal.
func TestStage3Smelt(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	workerai.SetJob(c.colonist, "refiner")
	chest := c.addChest(t, 20, 2, map[string]int{"metal_ore": 4})
	sm, err := factory.Create("smelter", 10, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	c.ms.level.AddEntity(sm)
	r, _ := crafting.GetRecipe("smelt_metal")
	c.ms.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.CraftAction, X: 10, Y: 2, Z: 0,
		Data: task_requests.CraftRequest{RecipeID: "smelt_metal", WorkbenchX: 10, WorkbenchY: 2, WorkbenchZ: 0, Required: r.BuildTime}})
	c.tickUntil(t, "metal smelted", func() bool { return chest.CountResource("metal")+c.bagUnits("metal") >= r.Count })
	if chest.CountResource("metal_ore") != 4-r.Cost["metal_ore"] {
		t.Errorf("ore left %d, want %d", chest.CountResource("metal_ore"), 4-r.Cost["metal_ore"])
	}
}

// The autonz and the greys take metal ore in as metal, in their stores and
// their workers' bags, unit for unit (decisions 4 and 8; the greys' is a
// stopgap until their chains); the colony takes salvaged ferrite in as
// metal (decision 7) and keeps its ore for the smelter; the hive, which has
// no metal, converts neither.
func TestStage3Conversion(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	put := func(bp string, x int, owner string, stock map[string]int) *components.StorageComponent {
		e, err := factory.Create(bp, x, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		sc := e.GetComponent(components.Storage).(*components.StorageComponent)
		sc.OwnedBy = owner
		for k, n := range stock {
			if got := addToStorage(sc, k, n); got != n {
				t.Fatalf("%s refused %s: took %d of %d", bp, k, got, n)
			}
		}
		c.ms.level.AddEntity(e)
		return sc
	}
	raw := map[string]int{"metal_ore": 3, "ferrite": 2}
	autonz := put("storage_locker", 5, "autonz:t", raw)
	grey := put("storage_locker", 7, "greyish:t", raw)
	mine := c.addChest(t, 9, 1, raw)
	carrier := func(x int, owner string) *rlcomponents.InventoryComponent {
		e, err := factory.Create("colonist", x, 4, 0)
		if err != nil {
			t.Fatal(err)
		}
		e.AddComponent(&components.SettlementComponent{Name: owner})
		if !e.HasComponent(components.Worker) {
			e.AddComponent(&components.WorkerComponent{})
		}
		inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		ore, _ := factory.Create("metal_ore", 0, 0, 0)
		ore.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 3
		inv.Bag = []*ecs.Entity{ore}
		c.ms.level.AddEntity(e)
		return inv
	}
	placer := carrier(5, "autonz:t")
	colonist := carrier(7, c.ms.MainSettlement.Name)
	c.ms.tick = convertEvery * 7
	c.ms.stepConversions()
	held := func(inv *rlcomponents.InventoryComponent, bp string) int {
		n := 0
		for _, it := range inv.Bag {
			if it != nil && it.Blueprint == bp {
				n += it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
			}
		}
		return n
	}
	if held(placer, "metal") != 3 || held(placer, "metal_ore") != 0 {
		t.Errorf("autonz bag: metal %d ore %d, want 3 0", held(placer, "metal"), held(placer, "metal_ore"))
	}
	if held(colonist, "metal_ore") != 3 {
		t.Error("a colonist's ore converted: the colony smelts its ore")
	}
	for name, sc := range map[string]*components.StorageComponent{"autonz": autonz, "greys": grey} {
		if sc.CountResource("metal") != 3 || sc.CountResource("metal_ore") != 0 || sc.CountResource("ferrite") != 2 {
			t.Errorf("%s: metal %d ore %d ferrite %d, want 3 0 2", name,
				sc.CountResource("metal"), sc.CountResource("metal_ore"), sc.CountResource("ferrite"))
		}
	}
	if mine.CountResource("metal") != 2 || mine.CountResource("ferrite") != 0 || mine.CountResource("metal_ore") != 3 {
		t.Errorf("colony: metal %d ferrite %d ore %d, want 2 0 3",
			mine.CountResource("metal"), mine.CountResource("ferrite"), mine.CountResource("metal_ore"))
	}
	fd := campaign.LoadFactionData()
	if hive := fd.Doctrine("hive"); hive == nil || hive.Settlement.ConvertsTo("metal_ore") != "metal_ore" {
		t.Error("the hive converts metal ore")
	}
}

// Every vessel's hold, and the default and tutorial holds, carry metal
// enough for the first locker, workbench, lab and Basic Metallurgy and the
// opening's worst hull breach, so nothing a new run does first waits on a
// smelter (decision 5).
func TestStage3HoldsCarryMetal(t *testing.T) {
	useContentTables(t)
	first := 0
	for _, key := range []string{"storage_locker", "basic_workbench", "research_lab"} {
		first += construction.GetBuildable(key).Cost["metal"]
	}
	if tech, ok := research.GetTech("basic_metallurgy"); ok {
		first += tech.Cost["metal"]
	}
	breach := campaign.OpeningConfiguration().BreachTilesMax * construction.GetBuildable(patchBuild).Cost["metal"]
	d := expedition.Get()
	if d == nil || len(d.Vessels) == 0 {
		t.Fatal("no vessels")
	}
	for _, v := range d.Vessels {
		if got := v.Hold.Stock["metal"]; got < first+breach {
			t.Errorf("%s carries %d metal, want at least %d", v.ID, got, first+breach)
		}
	}
	if got := defaultHoldStock()["metal"]; got < first+breach {
		t.Errorf("the default hold carries %d metal, want at least %d", got, first+breach)
	}
	tut := tutorialHoldStock()
	if tut["metal"] != first+tutorialPatchMetal() || tut["metal_ore"] != 0 {
		t.Errorf("the tutorial hold carries metal %d ore %d, want %d and none", tut["metal"], tut["metal_ore"], first+tutorialPatchMetal())
	}
	fd := campaign.LoadFactionData()
	if kit := fd.Doctrine("colony").Expedition.Kit; kit["metal"] == 0 || kit["stone"] < construction.GetBuildable("smelter").Cost["stone"] || kit["metal_ore"] != 0 {
		t.Errorf("the expedition kit %v, want metal and the smelter's stone", kit)
	}
}

// An order short of metal with none in store says why on hover: no smelter,
// or a Refiner to smelt at the one there is.
func TestStage3MetalWaiting(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	c.addChest(t, 20, 2, map[string]int{"metal_ore": 4})
	if !c.ms.queueBuild("storage_locker", 12, 2, 0) {
		t.Fatal("locker order refused")
	}
	why := c.ms.taskWaitingAt(12, 2, 0)
	if !strings.Contains(why, "no smelter") {
		t.Errorf("no metal, no smelter: %q", why)
	}
	sm, _ := factory.Create("smelter", 16, 2, 0)
	c.ms.level.AddEntity(sm)
	if why := c.ms.taskWaitingAt(12, 2, 0); why == "" || strings.Contains(why, "no smelter") {
		t.Errorf("no metal, a smelter: %q", why)
	}
	c.addChest(t, 22, 2, map[string]int{"metal": 2})
	if why := c.ms.taskWaitingAt(12, 2, 0); why != "" {
		t.Errorf("metal in store: %q", why)
	}
}

// The reactor (the owner's option A, 2026-12-05): a Refiner's machine,
// behind Radiation Shielding, making more fuel per unit of input than the
// fuel refiner's biomass recipe.
func TestStage3Reactor(t *testing.T) {
	useContentTables(t)
	b := construction.GetBuildable("reactor")
	if b.Name == "" || b.RequiredTech != "radiation_shielding" || b.Cost["metal_ore"] > 0 {
		t.Errorf("reactor: %+v", b)
	}
	r, ok := crafting.GetRecipe("enrich_fuel")
	if !ok || r.Station != "reactor" || r.Output != "fuel" || r.Cost["radioactive_material"] == 0 {
		t.Fatalf("enrich_fuel: %+v", r)
	}
	per := func(r crafting.Recipe) float64 {
		in := 0
		for _, n := range r.Cost {
			in += n
		}
		return float64(max(r.Count, 1)) / float64(in)
	}
	bio, _ := crafting.GetRecipe("refine_fuel")
	if per(r) <= per(bio) {
		t.Errorf("enrich_fuel %.2f fuel a unit, refine_fuel %.2f: want more", per(r), per(bio))
	}
	d := lives.Get()
	if !d.Job("refiner").Takes("craft", false, "reactor") || d.Job("crafter").Takes("craft", false, "reactor") {
		t.Error("the reactor's craft is not the Refiner's alone")
	}
	if !colonySettlement(t).CanBuild("reactor") || !colonySettlement(t).CanCraft("enrich_fuel") {
		t.Error("the colony cannot build a reactor or enrich fuel")
	}
}

// A Refiner enriches fuel at a reactor, which shows its running look while
// worked and its idle look after.
func TestStage3ReactorRuns(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	workerai.SetJob(c.colonist, "refiner")
	chest := c.addChest(t, 20, 2, map[string]int{"radioactive_material": 2, "metal": 1})
	re, err := factory.Create("reactor", 10, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	c.ms.level.AddEntity(re)
	ac := re.GetComponent(components.Appearance).(*components.AppearanceComponent)
	r, _ := crafting.GetRecipe("enrich_fuel")
	c.ms.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.CraftAction, X: 10, Y: 2, Z: 0,
		Data: task_requests.CraftRequest{RecipeID: "enrich_fuel", WorkbenchX: 10, WorkbenchY: 2, WorkbenchZ: 0, Required: r.BuildTime}})
	ran := false
	c.tickUntil(t, "fuel enriched", func() bool {
		c.ms.stepReactors()
		ran = ran || ac.SpriteX == reactorRunSpriteX
		return chest.CountResource("fuel")+c.bagUnits("fuel") >= r.Count
	})
	if !ran {
		t.Error("the reactor never showed its running look")
	}
	for i := 0; i < reactorLookEvery; i++ {
		c.ms.tick++
		c.ms.stepReactors()
	}
	if ac.SpriteX != reactorIdleSpriteX {
		t.Errorf("idle reactor at SpriteX %d, want %d", ac.SpriteX, reactorIdleSpriteX)
	}
}
