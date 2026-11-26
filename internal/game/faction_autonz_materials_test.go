package game

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// autonzMaterialWant is each autonz material's row, AC change and initiative
// factor (autonz_materials_plan.md, "Materials on the doctrine").
var autonzMaterialWant = map[string]struct {
	dy, ac int
	init   float64
}{
	"metal": {0, 2, 1.2}, "mixed": {48, 0, 1}, "flesh": {96, -2, 0.8},
}

// Every autonz type printed from every material: the material's row (both
// frames), its AC and initiative on the type's (health and str unchanged),
// its Kin material, its wreck's drops, and all of it kept through a save.
func TestAutonzMaterialsSpawn(t *testing.T) {
	d := campaign.LoadFactionData().Doctrine("autonz")
	if d.Materials == nil || len(d.Materials.Kinds) != 3 || d.BaseMaterial() != "metal" || d.StartMaterial() != "flesh" {
		t.Fatalf("autonz materials %+v", d.Materials)
	}
	for typ, x := range autonzTypeX {
		dt := d.Types[typ]
		id := "fp_mat_" + typ
		notePresenceTechs(id, nil)
		for mat, w := range autonzMaterialWant {
			e, err := factory.CreateTyped(dt.Blueprint, 0, 0, 0, typ, id)
			if err != nil {
				t.Fatal(err)
			}
			ferrite := 0
			for _, it := range e.GetComponent(components.Drops).(*components.DropsComponent).Items {
				if it == "ferrite" {
					ferrite++
				}
			}
			factory.ApplyMaterial(e, mat)
			check := func(when string) {
				a := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
				h := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
				s := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
				ic := e.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent)
				k := components.KinOf(e)
				wantInit := max(1, int(math.Round(float64(dt.Initiative)*w.init)))
				if a.SpriteX != x || a.SpriteY != w.dy || !a.Bounces {
					t.Errorf("%s %s %s: sprite (%d,%d) bounces %v, want (%d,%d)", when, typ, mat, a.SpriteX, a.SpriteY, a.Bounces, x, w.dy)
				}
				if s.AC != max(0, dt.AC+w.ac) || ic.DefaultValue != wantInit || h.MaxHealth != dt.Health || s.Str != dt.Str {
					t.Errorf("%s %s %s: ac %d init %d hp %d str %d", when, typ, mat, s.AC, ic.DefaultValue, h.MaxHealth, s.Str)
				}
				if k.Material != mat {
					t.Errorf("%s %s %s: kin %+v", when, typ, mat, k)
				}
				fe, bio := 0, 0
				for _, it := range e.GetComponent(components.Drops).(*components.DropsComponent).Items {
					switch it {
					case "ferrite":
						fe++
					case "biomass":
						bio++
					}
				}
				wantBio := map[string]int{"metal": 0, "mixed": int(math.Round(float64(ferrite) * 0.5)), "flesh": ferrite}[mat]
				if bio != wantBio || fe+bio != ferrite {
					t.Errorf("%s %s %s: wreck ferrite %d biomass %d (of %d)", when, typ, mat, fe, bio, ferrite)
				}
			}
			check("spawned")
			e = world.RebuildLiveEntity(world.EntityToSaveEntity(e))
			check("saved")
		}
	}
}

// An old save's bronze body loads as a plain unit: no tier in its line.
func TestAutonzOldBronzeIsPlain(t *testing.T) {
	e, err := factory.Create("enforcer_crew", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	e.AddComponent(&components.KinComponent{Type: "enforcer", Tier: "bronze"})
	c := &campaign.Campaign{}
	if got := unitTypeLine(c, e); got != "enforcer" && !strings.HasPrefix(got, "enforcer") || strings.Contains(got, "bronze") {
		t.Errorf("line %q", got)
	}
}

// A body with no material (an old save's print, a wild autonz) reads as
// metal and is drawn and statted as today's.
func TestAutonzNoMaterialIsMetal(t *testing.T) {
	d := campaign.LoadFactionData().Doctrine("autonz")
	e, err := factory.Create("enforcer_crew", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := bodyMaterial(d, e); got != "metal" {
		t.Errorf("material %q", got)
	}
	if a := e.GetComponent(components.Appearance).(*components.AppearanceComponent); a.SpriteY != 0 {
		t.Errorf("row %d", a.SpriteY)
	}
}

// autonzStock is the autonz settlement's stored materials.
func autonzStock(ms *MainState) map[string]int {
	return storage.Summarize(storage.LevelProvider{Level: ms.level}, []string{ms.colonyName()})
}

// The fabricator's panel chooses what its prints are made of: each setting
// lists the wire placer once, costed by it (metal 4 ore; mixed 2 ore and 2
// biomass; flesh 4 biomass), and the print hauls and spends exactly that and
// makes a body of that material on its row.
func TestAutonzRunMaterialSelector(t *testing.T) {
	c, wm, ms := raceRun(t, "autonz", 7, 0)
	gm := ms.guiManager
	ms.panelToggle(worldToggle, true) // the director stays out of it
	var fab *ecs.Entity
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == "autonz_fabricator" {
				fab = e
			}
		}
	}
	if fab == nil {
		t.Fatal("no fabricator")
	}
	st := ms.MainSettlement
	fillFactionStock(ms.level, st.Name, map[string]int{"metal_ore": 20, "biomass": 20}, st.CenterX, st.CenterY, st.CenterZ)
	d := campaign.PlayerDoctrine(c)
	want := map[string]map[string]int{
		"metal": {"metal_ore": 4},
		"mixed": {"metal_ore": 2, "biomass": 2},
		"flesh": {"biomass": 4},
	}
	// As available (the default): the wire placer listed as the director's
	// rule makes it from the stock.
	if err := ms.HandleEvent(gui.StationClickedEvent{Station: fab}); err != nil {
		t.Fatal(err)
	}
	auto := d.AvailablePrint("print_wire_placer", autonzStock(ms))
	if !contains(gm.CraftingRecipeIDs(), auto) {
		t.Errorf("as available: rows %v, want %s", gm.CraftingRecipeIDs(), auto)
	}
	for _, mat := range []string{"metal", "mixed", "flesh"} {
		ms.openStructurePanel(fab)
		if got := gm.StructurePanelShown(); !reflect.DeepEqual(got, []string{"text", "material_select", "action"}) {
			t.Fatalf("fabricator panel %v", got)
		}
		ms.panelToggle(materialToggle+mat, true)
		if stationMaterial(fab) != mat {
			t.Fatalf("%s: station material %q", mat, stationMaterial(fab))
		}
		ms.panelAction("open_station", "") // queues the station click
		if gm.StructurePanelVisible() {
			t.Errorf("%s: Print... left the panel up", mat)
		}
		if err := ms.HandleEvent(gui.StationClickedEvent{Station: fab}); err != nil {
			t.Fatal(err)
		}
		key := d.PrintVariant("print_wire_placer", mat)
		ids := gm.CraftingRecipeIDs()
		n := 0
		for _, id := range ids {
			if b, _ := campaign.SplitPrintVariant(id); b == "print_wire_placer" {
				n++
				if id != key {
					t.Errorf("%s: listed %s, want %s", mat, id, key)
				}
			}
		}
		if n != 1 {
			t.Fatalf("%s: wire placer rows %d in %v", mat, n, ids)
		}
		r, _ := crafting.GetRecipe(key)
		if !reflect.DeepEqual(r.Cost, want[mat]) {
			t.Errorf("%s: cost %v, want %v", mat, r.Cost, want[mat])
		}
		before := autonzStock(ms)
		had := map[*ecs.Entity]bool{}
		for _, e := range settlementWorkers(ms.level, st.Name) {
			had[e] = true
		}
		if err := ms.HandleEvent(gui.CraftRequestedEvent{RecipeID: key, Station: fab}); err != nil {
			t.Fatal(err)
		}
		var printed *ecs.Entity
		for i := 0; i < 8000 && printed == nil; i++ {
			stepRun(wm, ms, 1)
			for _, e := range settlementWorkers(ms.level, st.Name) {
				if !had[e] {
					printed = e
				}
			}
		}
		if printed == nil {
			t.Fatalf("%s: nothing printed", mat)
		}
		k := components.KinOf(printed)
		a := printed.GetComponent(components.Appearance).(*components.AppearanceComponent)
		if k.Type != "wire_placer" || k.Material != mat || a.SpriteY != autonzMaterialWant[mat].dy {
			t.Errorf("%s: printed %s %s at row %d", mat, k.Type, k.Material, a.SpriteY)
		}
		after := autonzStock(ms)
		for _, res := range []string{"metal_ore", "biomass"} {
			if spent := before[res] - after[res]; spent != want[mat][res] {
				t.Errorf("%s: spent %d %s, want %d (before %v after %v)", mat, spent, res, want[mat][res], before, after)
			}
		}
	}
}

// materialsOf counts settlement name's bodies on ms's level by material.
func materialsOf(ms *MainState, d *campaign.Doctrine, name string) map[string]int {
	out := map[string]int{}
	for _, e := range settlementWorkers(ms.level, name) {
		out[bodyMaterial(d, e)]++
	}
	return out
}

// A presence that was printing flesh still has flesh when the level is
// built again: materialise prints its remembered mix, reconcile writes the
// living one back, and a thaw onto a fresh level prints that mix again.
func TestAutonzMaterialsSurviveFreezeAndThaw(t *testing.T) {
	useContentTables(t)
	d := autonzDoc(t)
	mix := map[string]int{"metal": 2, "mixed": 3, "flesh": 3}
	ms, loc, c := autonzTestSite(t, "moon", "", 11, campaign.FactionPresence{Population: 8, Stage: 1, Conversion: 0.5, Materials: mix})
	materialiseFactions(c, loc, ms.level, ms.scenario)
	p := loc.PresenceByID("fpa")
	name := factionSettlementName(p, loc.ID)
	if got := materialsOf(ms, d, name); !reflect.DeepEqual(got, mix) {
		t.Fatalf("materialised %v, want %v", got, mix)
	}
	// One flesh body is lost; reconcile writes what lives.
	for _, e := range settlementWorkers(ms.level, name) {
		if bodyMaterial(d, e) == "flesh" {
			removeBody(ms.level, e)
			break
		}
	}
	reconcileFactions(c, loc, ms.level)
	p = loc.PresenceByID("fpa")
	want := map[string]int{"metal": 2, "mixed": 3, "flesh": 2}
	if !reflect.DeepEqual(p.Materials, want) {
		t.Fatalf("reconciled %v, want %v", p.Materials, want)
	}
	// Thawed onto a fresh level from the record.
	thawed := *p
	thawed.Materialized = false
	ms2, loc2, c2 := autonzTestSite(t, "moon", "", 11, thawed)
	materialiseFactions(c2, loc2, ms2.level, ms2.scenario)
	if got := materialsOf(ms2, d, name); !reflect.DeepEqual(got, want) {
		t.Errorf("thawed %v, want %v", got, want)
	}

	// No mix remembered (a new node, a woken sleeper): every body the start
	// material, flesh, and reconcile records it.
	ms3, loc3, c3 := autonzTestSite(t, "moon", "", 11, campaign.FactionPresence{Population: 8, Stage: 1, Conversion: 0.5})
	materialiseFactions(c3, loc3, ms3.level, ms3.scenario)
	if got := materialsOf(ms3, d, name); got["flesh"] != 8 {
		t.Errorf("no mix: %v", got)
	}
	reconcileFactions(c3, loc3, ms3.level)
	if m := loc3.PresenceByID("fpa").Materials; !reflect.DeepEqual(m, map[string]int{"flesh": 8}) {
		t.Errorf("flesh start recorded as %v", m)
	}
}

// A reforged body is exactly a fresh print of its new material: row, AC,
// initiative and wreck, its health kept.
func TestAutonzRematerialMatchesAPrint(t *testing.T) {
	d := campaign.LoadFactionData().Doctrine("autonz")
	notePresenceTechs("fp_reforge", nil)
	for typ := range autonzTypeX {
		dt := d.Types[typ]
		for _, step := range [][2]string{{"flesh", "mixed"}, {"mixed", "metal"}} {
			e, _ := factory.CreateTyped(dt.Blueprint, 0, 0, 0, typ, "fp_reforge")
			factory.ApplyMaterial(e, step[0])
			e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health = 3
			if !factory.Rematerial(e, step[1]) {
				t.Fatalf("%s %v: refused", typ, step)
			}
			want, _ := factory.CreateTyped(dt.Blueprint, 0, 0, 0, typ, "fp_reforge")
			factory.ApplyMaterial(want, step[1])
			ga, wa := e.GetComponent(components.Appearance).(*components.AppearanceComponent), want.GetComponent(components.Appearance).(*components.AppearanceComponent)
			gs, ws := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent), want.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
			gi, wi := e.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent), want.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent)
			gd, wd := e.GetComponent(components.Drops).(*components.DropsComponent), want.GetComponent(components.Drops).(*components.DropsComponent)
			if ga.SpriteY != wa.SpriteY || gs.AC != ws.AC || gi.DefaultValue != wi.DefaultValue || !reflect.DeepEqual(gd.Items, wd.Items) || components.KinOf(e).Material != step[1] {
				t.Errorf("%s %v: row %d ac %d init %d drops %v, want %d %d %d %v", typ, step, ga.SpriteY, gs.AC, gi.DefaultValue, gd.Items, wa.SpriteY, ws.AC, wi.DefaultValue, wd.Items)
			}
			if h := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health; h != 3 {
				t.Errorf("%s %v: health %d, want it kept", typ, step, h)
			}
		}
	}
}

// The Reforge order in an autonz run: a flesh wire placer clicked walks
// the 2 metal ore its biomass gives way to to the fabricator, comes out
// grafted with the 2 biomass back in stock; again, metal; a third click is
// refused. Nothing else in the stock moves.
func TestAutonzRunReforge(t *testing.T) {
	_, wm, ms := raceRun(t, "autonz", 7, 0)
	ms.panelToggle(worldToggle, true) // the director stays out of it
	st := ms.MainSettlement
	fillFactionStock(ms.level, st.Name, map[string]int{"metal_ore": 20}, st.CenterX, st.CenterY, st.CenterZ)
	if !contains(ms.guiManager.OrderIDs(), "reforge") {
		t.Fatalf("orders %v", ms.guiManager.OrderIDs())
	}
	var unit *ecs.Entity
	for _, e := range settlementWorkers(ms.level, st.Name) {
		if k := components.KinOf(e); k.Type == "wire_placer" && k.Material == "flesh" {
			unit = e
			break
		}
	}
	if unit == nil {
		t.Fatal("no flesh wire placer at the start")
	}
	for _, to := range []string{"mixed", "metal"} {
		before := autonzStock(ms)
		pc, _ := entityPos(unit)
		if !ms.reforgeAt(pc.GetX(), pc.GetY(), pc.GetZ()) {
			t.Fatalf("to %s: refused", to)
		}
		for i := 0; i < 6000 && components.KinOf(unit).Material != to; i++ {
			stepRun(wm, ms, 1)
		}
		if got := components.KinOf(unit).Material; got != to {
			t.Fatalf("still %s, want %s", got, to)
		}
		// The biomass comes home in its bag, then to storage.
		for i := 0; i < 3000 && autonzStock(ms)["biomass"] < before["biomass"]+2; i++ {
			stepRun(wm, ms, 1)
		}
		after := autonzStock(ms)
		if before["metal_ore"]-after["metal_ore"] != 2 || after["biomass"]-before["biomass"] != 2 {
			t.Errorf("to %s: ore %d → %d, biomass %d → %d", to, before["metal_ore"], after["metal_ore"], before["biomass"], after["biomass"])
		}
		if a := unit.GetComponent(components.Appearance).(*components.AppearanceComponent); a.SpriteY != autonzMaterialWant[to].dy {
			t.Errorf("to %s: row %d", to, a.SpriteY)
		}
	}
	pc, _ := entityPos(unit)
	if ms.reforgeAt(pc.GetX(), pc.GetY(), pc.GetZ()) {
		t.Error("a metal unit was sent to reforge")
	}
}
