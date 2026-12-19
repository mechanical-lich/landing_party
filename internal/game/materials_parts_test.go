package game

import (
	"slices"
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
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/mlge/task"
)

// stage4Parts are the made parts (materials stage 4).
var stage4Parts = []string{"machine_parts", "circuits", "seals"}

// costsParts reports whether cost asks for any made part.
func costsParts(cost map[string]int) bool {
	for _, p := range stage4Parts {
		if cost[p] > 0 {
			return true
		}
	}
	return false
}

// stage4PartsAllowed are the costs that may ask for parts without a
// research tech: the basic benches (the owner's choice B, 2026-12-05) and
// the ship's and stations' machinery.
var stage4PartsAllowed = map[string]bool{
	"gun_bench": true, "basic_armor_bench": true, // the basic benches
	"ftl_drive": true, "station_generator": true, "stasis_pod": true, "transit_shield": true, "repair_shield": true,
}

// shipMachinery reports a ship station built aboard: the ship's machinery,
// which may cost parts (the owner, 2026-12-12, ship stations stage 1); and
// a shipyard's, built on a site (its console and welding arm, getting a
// ship stage 4: a draft reading of the rule, for the owner).
func shipMachinery(key string) bool {
	e, err := factory.Create(key, 0, 0, 0)
	if err != nil || components.ShipStationOf(e) == nil {
		return false
	}
	b := construction.GetBuildable(key)
	return b.ShipOnly || b.Category == "shipyard" && components.ShipStationOf(e).Department == "Shipyard"
}

// The re-pricing rule (materials stage 4, the owner's choices of
// 2026-12-05): a cost asks for parts only behind a research tech, or as a
// basic bench or the ship's or a station's machinery. No research asks for
// parts, nothing of the hive's, the autonz' or the greys' does, and nothing
// a new run builds first or the tutorial builds before its drive step does.
func TestPartsRule(t *testing.T) {
	useContentTables(t)
	for key, b := range construction.ListBuildables() {
		if costsParts(b.Cost) && b.RequiredTech == "" && !stage4PartsAllowed[key] && !shipMachinery(key) {
			t.Errorf("build %s costs parts with no tech and is no bench or machinery: %v", key, b.Cost)
		}
	}
	for _, r := range crafting.AllRecipes() {
		if costsParts(r.Cost) && r.RequiresTech == "" && !stage4PartsAllowed[r.Key] && r.Station != "robot_workbench" {
			t.Errorf("recipe %s costs parts with no tech: %v", r.Key, r.Cost)
		}
	}
	for key, tech := range research.AllTechs() {
		if costsParts(tech.Cost) {
			t.Errorf("research %s costs parts: %v", key, tech.Cost)
		}
	}
	// The first builds of a run, the lab, the Refiner's machines and what
	// the tutorial builds stay in plain materials.
	for _, key := range []string{"bed", "dining_table", "storage_locker", "basic_workbench", "research_lab", "hull_patch",
		"hull_wall", "hull_floor", "stairs_up", "stairs_down", "teleporter", "stove", "suit_rack",
		"smelter", "digester", "loom", "resin_press", "tannery", "algae_vat", "grow_tray", "farm_plot", "fuel_refiner"} {
		if b := construction.GetBuildable(key); b.Name == "" || costsParts(b.Cost) {
			t.Errorf("%s costs %v, want plain materials", key, b.Cost)
		}
	}
	// Some of each kind of thing the owner named does cost parts.
	for _, key := range []string{"gun_bench", "basic_armor_bench", "advanced_armor_bench", "robot_workbench", "reactor", "ftl_drive", "stasis_pod", "transit_shield"} {
		if !costsParts(construction.GetBuildable(key).Cost) {
			t.Errorf("%s costs %v, want parts", key, construction.GetBuildable(key).Cost)
		}
	}
	for _, key := range []string{"hauler_robot", "excavator_robot", "security_robot", "construction_robot", "super_heavy_torso", "repair_shield"} {
		if r, ok := crafting.GetRecipe(key); !ok || !costsParts(r.Cost) {
			t.Errorf("%s costs %v, want parts", key, r.Cost)
		}
	}
	fd := campaign.LoadFactionData()
	for _, dk := range []string{"hive", "autonz", "greyish"} {
		st := fd.Doctrine(dk).Settlement
		for _, key := range st.Buildables {
			if costsParts(construction.GetBuildable(key).Cost) {
				t.Errorf("%s build %s costs parts", dk, key)
			}
		}
		for _, key := range append(append([]string(nil), st.Recipes...), st.Units...) {
			if r, ok := crafting.GetRecipe(key); ok && costsParts(r.Cost) {
				t.Errorf("%s recipe %s costs parts", dk, key)
			}
		}
		for _, key := range st.Research {
			if tech, ok := research.GetTech(key); ok && costsParts(tech.Cost) {
				t.Errorf("%s research %s costs parts", dk, key)
			}
		}
	}
}

// Each part has a recipe of its own at the workbench, the Crafter's and not
// the Refiner's (decision 3), in the colony's recipes; about cost-neutral
// (the owner's choice A): a batch's inputs make as many parts.
func TestPartRecipes(t *testing.T) {
	useContentTables(t)
	d := lives.Get()
	if !d.Job("crafter").Takes("craft", false, "basic_workbench") || d.Job("refiner").Takes("craft", false, "basic_workbench") {
		t.Error("the workbench's craft is not the Crafter's alone")
	}
	st := colonySettlement(t)
	for key, want := range map[string]struct {
		out string
		in  []string
	}{
		"make_machine_parts": {"machine_parts", []string{"metal", "crystal"}},
		"etch_circuits":      {"circuits", []string{"crystal", "metal"}},
		"cut_seals":          {"seals", []string{"leather"}},
		"mould_seals":        {"seals", []string{"plastic"}},
	} {
		r, ok := crafting.GetRecipe(key)
		if !ok || r.Station != "basic_workbench" || r.Output != want.out || len(r.Cost) != len(want.in) {
			t.Errorf("%s: %+v, want %v into %s at the workbench", key, r, want.in, want.out)
			continue
		}
		in := 0
		for _, k := range want.in {
			if r.Cost[k] == 0 {
				t.Errorf("%s costs %v, want %s", key, r.Cost, k)
			}
			in += r.Cost[k]
		}
		if r.Count < 2 || r.Count > 2*in {
			t.Errorf("%s makes %d of %d in", key, r.Count, in)
		}
		if !st.CanCraft(key) {
			t.Errorf("the colony cannot craft %s", key)
		}
	}
	// Leather and people's plastic have a use now.
	for _, k := range []string{"leather", "plastic"} {
		used := false
		for _, key := range st.Recipes {
			if r, ok := crafting.GetRecipe(key); ok && r.Cost[k] > 0 {
				used = true
			}
		}
		if !used {
			t.Errorf("no colony recipe takes %s", k)
		}
	}
}

// Salvaged machine parts are the made item (the owner's choice A): one
// blueprint, a made material, that the loot tables still name.
func TestSalvagedPartsAreMade(t *testing.T) {
	useContentTables(t)
	e, err := factory.Create("machine_parts", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	tags := e.GetComponent(components.Material).(*components.MaterialComponent).Tags
	if !slices.Contains(tags, "made_material") || slices.Contains(tags, "relic") {
		t.Errorf("machine parts tags %v, want a made material and no relic", tags)
	}
	if r, _ := crafting.GetRecipe("make_machine_parts"); r.Output != "machine_parts" {
		t.Errorf("make_machine_parts makes %q", r.Output)
	}
	if b := construction.GetBuildable("station_generator"); b.Cost["machine_parts"] == 0 {
		t.Errorf("the generator repair costs %v, want the salvaged parts", b.Cost)
	}
}

// Every vessel's hold, and the default and tutorial holds, carry the parts
// for the opening's drive repair and a shield repair, and (but the
// tutorial's) the first gun bench and armour bench, so nothing a new run
// does first waits on a Crafter (decision 5).
func TestHoldsCarryParts(t *testing.T) {
	useContentTables(t)
	drive := construction.GetBuildable("ftl_drive").Cost
	shield, _ := crafting.GetRecipe("repair_shield")
	need := map[string]int{}
	for _, c := range []map[string]int{drive, shield.Cost, construction.GetBuildable("gun_bench").Cost, construction.GetBuildable("basic_armor_bench").Cost} {
		for _, p := range stage4Parts {
			need[p] += c[p]
		}
	}
	check := func(who string, stock map[string]int, need map[string]int) {
		for _, p := range stage4Parts {
			if stock[p] < need[p] {
				t.Errorf("%s carries %d %s, want at least %d", who, stock[p], p, need[p])
			}
		}
	}
	d := expedition.Get()
	if d == nil || len(d.Vessels) == 0 {
		t.Fatal("no vessels")
	}
	for _, v := range d.Vessels {
		check(v.ID, v.Hold.Stock, need)
	}
	check("the default hold", defaultHoldStock(), need)
	check("the tutorial hold", tutorialHoldStock(), drive)
}

// The autonz and the greys take machine parts in as metal (they have no
// intermediate materials); the colony keeps its parts, and the hive, which
// has no metal, converts none.
func TestPartsConversion(t *testing.T) {
	useContentTables(t)
	fd := campaign.LoadFactionData()
	for _, dk := range []string{"autonz", "greyish"} {
		if got := fd.Doctrine(dk).Settlement.ConvertsTo("machine_parts"); got != "metal" {
			t.Errorf("%s converts machine parts to %q, want metal", dk, got)
		}
	}
	for _, dk := range []string{"colony", "hive"} {
		if got := fd.Doctrine(dk).Settlement.ConvertsTo("machine_parts"); got != "machine_parts" {
			t.Errorf("%s converts machine parts to %q", dk, got)
		}
	}
}

// The colony director makes what its builds cost: every build rung that
// costs a part has a craft rung for that part above it.
func TestDirectorMakesItsParts(t *testing.T) {
	useContentTables(t)
	dir := colonySettlement(t).Director
	made := map[string]bool{}
	for _, p := range dir.Priorities {
		if p.Craft != "" {
			if r, ok := crafting.GetRecipe(p.Craft); ok {
				made[r.Output] = true
			}
		}
		if p.Build == "" {
			continue
		}
		for _, part := range stage4Parts {
			if construction.GetBuildable(p.Build).Cost[part] > 0 && !made[part] {
				t.Errorf("rung %s builds %s of %s with no rung above making it", p.ID, p.Build, part)
			}
		}
	}
	if !made["machine_parts"] {
		t.Error("the colony director makes no machine parts")
	}
}

// A Crafter makes machine parts at a workbench, and a gun bench is built of
// them.
func TestMakePartsAndBuild(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	chest := c.addChest(t, 20, 2, map[string]int{"metal": 8, "crystal": 4})
	r, _ := crafting.GetRecipe("make_machine_parts")
	c.queueCraft(t, "make_machine_parts", r, 10, 2)
	c.tickUntil(t, "machine parts made", func() bool { return chest.CountResource("machine_parts")+c.bagUnits("machine_parts") >= r.Count })
	gb := construction.GetBuildable("gun_bench")
	if gb.Cost["machine_parts"] > r.Count {
		t.Fatalf("a batch makes %d parts, the gun bench costs %d", r.Count, gb.Cost["machine_parts"])
	}
	c.ms.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.BuildAction, X: 14, Y: 4, Z: 0,
		Data: task_requests.BuildRequest{Type: "gun_bench", X: 14, Y: 4, Z: 0, Required: gb.BuildTime}})
	c.tickUntil(t, "gun bench built", func() bool { return standing(c.ms.level, "gun_bench") })
	if got := c.stock()["machine_parts"] + c.bagUnits("machine_parts"); got != r.Count-gb.Cost["machine_parts"] {
		t.Errorf("%d machine parts left, want %d", got, r.Count-gb.Cost["machine_parts"])
	}
}

// An order short of a part with none in store says why on hover.
func TestPartWaiting(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	c.addChest(t, 20, 2, map[string]int{"metal": 10, "crystal": 4})
	if !c.ms.queueBuild("gun_bench", 12, 2, 0) {
		t.Fatal("gun bench order refused")
	}
	if why := c.ms.taskWaitingAt(12, 2, 0); !strings.Contains(why, "machine parts") {
		t.Errorf("no machine parts: %q", why)
	}
	c.addChest(t, 22, 2, map[string]int{"machine_parts": 2})
	if why := c.ms.taskWaitingAt(12, 2, 0); why != "" {
		t.Errorf("parts in store: %q", why)
	}
}
