package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlsystems"
	"github.com/mechanical-lich/mlge/ecs"
)

// hiveTestLevel is a small level of resin (x < 8) and bare ground, with a
// hive settlement "hive:site" registered for the test.
func hiveTestLevel(t *testing.T) (*world.Level, *settlement.Settlement) {
	t.Helper()
	lvl := world.NewLevel(16, 12, 3)
	for x := 0; x < 16; x++ {
		for y := 0; y < 12; y++ {
			floor := "hive_resin"
			if x >= 8 {
				floor = "alien_ground"
			}
			lvl.SetFloor(x, y, 1, floor, 0)
		}
	}
	st := &settlement.Settlement{Name: "hive:site", CenterX: 4, CenterY: 6, CenterZ: 1}
	settlement.Settlements[st.Name] = st
	t.Cleanup(func() { delete(settlement.Settlements, st.Name) })
	return lvl, st
}

// A hive structure is ordered only on resin, through the build order path
// the player's cursor and every director share.
func TestHiveBuildNeedsResin(t *testing.T) {
	lvl, st := hiveTestLevel(t)
	if construction.GetBuildable("biomass_pool").Name == "" {
		if err := construction.Load("data/build.json"); err != nil {
			t.Fatal(err)
		}
	}
	if orderBuild(st, lvl, "biomass_pool", 10, 4, 1) {
		t.Error("a biomass pool ordered on bare ground")
	}
	if !orderBuild(st, lvl, "biomass_pool", 3, 4, 1) {
		t.Error("a biomass pool refused on resin")
	}
	if !orderBuild(st, lvl, "storage_locker", 10, 4, 1) {
		t.Error("a locker (no floor rule) refused")
	}
}

// A settled egg (one its settlement laid) hatches a nursery hatchling of its
// type, which grows into the morph's crew body: a worker of the settlement
// in its type's colour, stats, role and tasks. A wild egg's line stays wild.
func TestSettledEggGrowsAWorker(t *testing.T) {
	lvl, _ := hiveTestLevel(t)
	egg, err := factory.CreateTyped("xeno_egg", 3, 3, 1, "hive_guard", "fp1")
	if err != nil {
		t.Fatal(err)
	}
	components.KinOf(egg).Settlement = "hive:site"
	lvl.AddEntity(egg)
	h := factory.SpawnKin(egg, "hatchling", 3, 3, 1)
	if h == nil || h.Blueprint != "xeno_hatchling" {
		t.Fatalf("hatchling %v", h)
	}
	if sc := h.GetComponent(components.ScriptedAI).(*components.ScriptedAIComponent); sc.Script != nurseryScript || !h.HasComponent(rlcomponents.AIMemory) {
		t.Errorf("settled hatchling runs %s", sc.Script)
	}
	if n := h.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name; n != "Hive Guard Sprout" {
		t.Errorf("hatchling named %q", n)
	}
	a := factory.SpawnKin(h, "stage2", 3, 3, 1)
	if a == nil || a.Blueprint != "xeno_crew" {
		t.Fatalf("adult %v", a)
	}
	if !components.IsColonyWorker(a, "hive:site") || a.HasComponent(components.ScriptedAI) {
		t.Error("the adult is not a scriptless worker of its settlement")
	}
	d := campaign.LoadFactionData().Doctrine("hive")
	w := d.Types["hive_guard"]
	wc := a.GetComponent(components.Worker).(*components.WorkerComponent)
	hp := a.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	ap := a.GetComponent(components.Appearance).(*components.AppearanceComponent)
	k := components.KinOf(a)
	if wc.Role != "guard" || len(wc.AllowedTasks) != 1 || hp.MaxHealth != w.Health || ap.SpriteX != hiveSpriteX(t, "xeno_crew")+d.Types["hive_guard"].SpriteDX || k.Type != "hive_guard" || k.Presence != "fp1" {
		t.Errorf("adult: role %s tasks %v hp %d sprite %d kin %+v", wc.Role, wc.AllowedTasks, hp.MaxHealth, ap.SpriteX, k)
	}
	if n := a.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name; n != "Hive Guard" {
		t.Errorf("adult named %q, want its type's name", n)
	}

	wild, _ := factory.Create("xeno_egg", 5, 5, 1)
	wh := factory.SpawnKin(wild, "hatchling", 5, 5, 1)
	if sc := wh.GetComponent(components.ScriptedAI).(*components.ScriptedAIComponent); sc.Script == nurseryScript {
		t.Error("a wild hatchling runs the nursery")
	}
	if wa := factory.SpawnKin(wh, "stage2", 5, 5, 1); wa == nil || wa.Blueprint != "xeno_stage2" || wa.HasComponent(components.Worker) {
		t.Errorf("a wild line grew %v", wa)
	}
	if n := wild.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name; n != "Wild Seed Pod" {
		t.Errorf("wild egg named %q", n)
	}
}

// A kill by a worker of a settlement with kill drops (the hive) puts them in
// its bag: every corpse is biomass.
func TestHiveKillDropsBiomass(t *testing.T) {
	lvl, _ := hiveTestLevel(t)
	d := campaign.LoadFactionData().Doctrine("hive")
	old := d.Settlement
	if d.Settlement == nil {
		d.Settlement = &campaign.DoctrineSettlement{KillDrops: map[string]int{"biomass": 3}}
		t.Cleanup(func() { d.Settlement = old })
	}
	drone, err := factory.Create("xeno_crew", 3, 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	enrolHiveWorker(drone, "hive:site")
	lvl.AddEntity(drone)
	victim, err := factory.Create("colonist", 4, 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	lvl.AddEntity(victim)
	grantKillDrops(lvl, victim)
	n := 0
	for _, it := range drone.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag {
		if it.Blueprint == "biomass" {
			n += it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
		}
	}
	if n != d.Settlement.KillDrops["biomass"] {
		t.Errorf("killer carries %d biomass, want %d", n, d.Settlement.KillDrops["biomass"])
	}
}

// spawnHiveAdult is a crew body of typ of presence fp1 in settlement
// hive:site.
func spawnHiveAdult(t *testing.T, lvl *world.Level, bp, typ string, x int) *ecs.Entity {
	t.Helper()
	e, err := factory.Create(bp, x, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	enrolHiveWorker(e, "hive:site")
	factory.ApplyType(e, typ, "fp1")
	lvl.AddEntity(e)
	return e
}

// Known upgrades reach new spawns and, when researched, the living: a
// settlement that knows Guard Bark II has 1.56x-health guards, drawn in
// their own cell (the rework's sheet has no evolved frame). An old save's
// entry ids reach the same upgrades through the doctrine's tech aliases.
func TestHiveUpgrades(t *testing.T) {
	lvl, st := hiveTestLevel(t)
	if research.AllTechs()["hive_guard_bark_2"].Evolve == nil {
		if err := research.Load("data/research.json"); err != nil {
			t.Fatal(err)
		}
	}
	presenceSettlement["fp1"] = st.Name
	t.Cleanup(func() { delete(presenceSettlement, "fp1") })
	d := campaign.LoadFactionData().Doctrine("hive")
	w := d.Types["hive_guard"]

	old := spawnHiveAdult(t, lvl, "xeno_crew", "hive_guard", 2)
	if hp := old.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).MaxHealth; hp != w.Health {
		t.Fatalf("fresh guard hp %d", hp)
	}
	// Bark I by its Phase E2 id (an old save), Bark II by its own.
	for _, k := range []string{"hive_guard_graft", "hive_warrior_carapace_1", "hive_guard_bark_2"} {
		st.UnlockTech(k)
		retypeSettlement(lvl, st.Name, k)
	}
	retypeSettlement(lvl, st.Name, "hive_guard_bark_1")
	fresh := spawnHiveAdult(t, lvl, "xeno_crew", "hive_guard", 4)
	for name, e := range map[string]*ecs.Entity{"living": old, "new": fresh} {
		hp := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).MaxHealth
		str := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent).Str
		x := e.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteX
		if want := hiveSpriteX(t, "xeno_crew") + w.SpriteDX; hp != 50 || str != 19 || x != want {
			t.Errorf("%s guard: hp %d (want 32 x 1.5625 = 50), str %d (want 19), sprite x %d (want %d)", name, hp, str, x, want)
		}
	}
	viner := spawnHiveAdult(t, lvl, "xeno_crew", "viner", 6)
	if x := viner.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteX; x != hiveSpriteX(t, "xeno_crew") {
		t.Errorf("a viner took the guard's upgrade: sprite %d", x)
	}
	st.UnlockTech("hive_viner_vigour")
	retypeSettlement(lvl, st.Name, "hive_viner_vigour")
	wc := viner.GetComponent(components.Worker).(*components.WorkerComponent)
	if hp := viner.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).MaxHealth; hp != 18 || wc.WorkMult != 1.25 {
		t.Errorf("viner vigour: hp %d (want 18), work %.2f", hp, wc.WorkMult)
	}
	// The Slasher works a tenth better than a Viner, and its sinew on top.
	sl := spawnHiveAdult(t, lvl, "xeno_crew", "slasher", 7)
	if wc := sl.GetComponent(components.Worker).(*components.WorkerComponent); wc.WorkMult != 1.1 {
		t.Errorf("slasher work %.2f, want 1.1", wc.WorkMult)
	}
	st.UnlockTech("hive_slasher_sinew_1")
	retypeSettlement(lvl, st.Name, "hive_slasher_sinew_1")
	if wc := sl.GetComponent(components.Worker).(*components.WorkerComponent); wc.WorkMult < 1.374 || wc.WorkMult > 1.376 {
		t.Errorf("slasher work %.3f with sinew, want 1.1 x 1.25", wc.WorkMult)
	}
}

// The Factions tab's hive row lists units by type, by name, in a normal
// campaign as in an observer run.
func TestHiveUnitsLine(t *testing.T) {
	d := campaign.LoadFactionData().Doctrine("hive")
	p := &campaign.FactionPresence{Units: map[string]int{"viner": 5, "hive_guard": 2, "scythe": 3, "crawler": 1}, Larvae: 2}
	xeno := &campaign.Location{ScenarioID: "earth_like"}
	prev := observerRunActive
	t.Cleanup(func() { observerRunActive = prev })
	observerRunActive = false
	if got := unitsLine(d, p, xeno); got != "1 crawler, 2 hive guard, 3 scythe, 5 viner, 2 larvae" {
		t.Errorf("normal campaign: %q", got)
	}
	observerRunActive = true
	if got := unitsLine(d, p, xeno); got != "1 crawler, 2 hive guard, 3 scythe, 5 viner, 2 larvae" {
		t.Errorf("observer run: %q", got)
	}
}

// hiveSpriteX is a hive blueprint's sprite x, before any type block.
func hiveSpriteX(t *testing.T, blueprint string) int {
	t.Helper()
	e, err := factory.Create(blueprint, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	return e.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteX
}

// The hive does not sleep (hive_plan.md): every morph's crew body is granted
// its turn at night, as the greyish and autonz crews are. Without NeverSleep a
// hive on a day/night level stood still for the whole night (9,000 ticks), its
// workers holding whatever they carried at dusk.
func TestHiveCrewActsAtNight(t *testing.T) {
	lvl, _ := hiveTestLevel(t)
	lvl.Hour = 0
	if !lvl.IsNight() {
		t.Fatal("hour 0 is not night")
	}
	init := tileInitiative{&rlsystems.InitiativeSystem{Speed: 1}}
	for id, d := range campaign.LoadFactionData().Doctrines {
		for morph, m := range d.Morphs {
			bp := m.Blueprint + "_crew"
			if m.Blueprint == "" || !factory.BlueprintExists(bp) {
				continue
			}
			e, err := factory.Create(bp, 10, 6, 1)
			if err != nil {
				t.Fatalf("%s: %v", bp, err)
			}
			got := false
			for i := 0; i < 100 && !got; i++ {
				if err := init.UpdateEntity(lvl, e); err != nil {
					t.Fatal(err)
				}
				got = e.HasComponent(rlcomponents.MyTurn)
			}
			if !got {
				t.Errorf("%s (%s morph %s) sleeps through the night", bp, id, morph)
			}
		}
	}
}

// An old save's crew body, saved before its blueprint carried NeverSleep,
// gets it when its presence adopts its bodies on load.
func TestHiveAdoptionWakesOldSaveCrew(t *testing.T) {
	lvl, _ := hiveTestLevel(t)
	d := campaign.LoadFactionData().Doctrine("hive")
	p := &campaign.FactionPresence{ID: "fp_old_sleep", Faction: "f_old_sleep"}
	var typ string
	for name := range d.Types {
		if crewBlueprint(d, name) != "" && (typ == "" || name < typ) {
			typ = name
		}
	}
	e := spawnHiveCrew(lvl, d, p, "hive:site", typ, 10, 6, 1, false)
	if e == nil {
		t.Fatalf("no crew body of %s", typ)
	}
	e.RemoveComponent(rlcomponents.NeverSleep)
	adoptHiveBodies(lvl, d, p, "hive:site", false)
	if !e.HasComponent(rlcomponents.NeverSleep) {
		t.Error("an old save's crew body still sleeps after adoption")
	}
}
