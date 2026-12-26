package game

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Medicine (wounds_sickness_plan.md, stage 3, piece 3): what the Medic does
// with it, and where it and feverwort come from. How it acts on a sickness is
// in internal/sickness.

func giveMedicine(t *testing.T, e *ecs.Entity, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		it, err := factory.Create("medicine", 0, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		bagOf(e).AddItem(it)
	}
}

// noMedicineAboard empties the hold and the bags of it.
func noMedicineAboard(wm *WorldManager) {
	for _, list := range [][]*ecs.Entity{soleShip(wm).level().StaticEntities, soleShip(wm).level().Entities} {
		for _, e := range list {
			if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok {
				for sc.TakeOne("medicine") != nil {
				}
			} else if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok {
				for inv.RemoveItemByName("medicine") {
				}
			}
		}
	}
}

// The Medic fetches medicine from the hold, as they do medkits, and treats a
// sick person with one a day; the page and the crew list say so.
func TestMedicTreatsWithMedicine(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	cx, cy, cz := shipHullCenter()
	placeEntity(t, soleShip(wm).ms, "treatment_bed", cx+2, cy+1, cz)
	medic, e := crew[1], crew[0]
	workerai.SetJob(medic, workerai.MedicJob)
	if n := heldOn(lvl, "medicine"); n != startingMedicine {
		t.Fatalf("%d medicine aboard at the start, want %d", n, startingMedicine)
	}
	makeSick(e, radSick, "grave")
	for left := startingMedicine - 1; left >= startingMedicine-2; left-- {
		for i := 0; i < 4000 && !sickOf(e)[0].Treated(); i++ {
			shipTicks(wm, 1)
		}
		if c := sickOf(e)[0]; !c.Treated() || c.Treatment != sickness.TreatMedicine {
			t.Fatalf("treated %v, %q", c.Treated(), c.Treatment)
		}
		if n := heldOn(lvl, "medicine"); n != left {
			t.Fatalf("%d medicine left, want %d", n, left)
		}
		if left == startingMedicine-1 {
			page := strings.Join(woundLines(e), "\n")
			if !strings.Contains(page, "Radiation sickness, grave: a test, star date 1, treated with medicine") {
				t.Errorf("page %q", page)
			}
			if sum := woundSummary([]*world.Level{lvl}, crew); !strings.HasSuffix(sum, "medicine 3") {
				t.Errorf("crew summary %q", sum)
			}
			sickOf(e)[0].TreatedUntil = 0 // the next day
		}
	}
	if !lives.HasMood(components.LifeOf(e), workerai.MoodTreated) {
		t.Error("not glad of it")
	}
}

// What the patient carries is used when the Medic has none; a wound takes none; with none anywhere the Medic treats without.
func TestMedicineIsForTheSick(t *testing.T) {
	wm, _, crew := sickShip(t, 10)
	noMedicineAboard(wm)
	medic, e, hurt := crew[1], crew[0], crew[2]
	makeSick(e, radSick, "minor")
	giveMedicine(t, e, 1)
	workerai.Treat(medic, e)
	if c := sickOf(e)[0]; c.Treatment != sickness.TreatMedicine || bagCount(e, "medicine") != 0 {
		t.Errorf("their own medicine: treated %q, %d left", c.Treatment, bagCount(e, "medicine"))
	}
	sickOf(e)[0].TreatedUntil = 0
	workerai.Treat(medic, e)
	if c := sickOf(e)[0]; c.Treatment != sickness.TreatPlain || !c.Treated() {
		t.Errorf("with none: treated %q", c.Treatment)
	}

	// Infected, and no Blood fever yet: a wound takes no medicine.
	giveMedicine(t, medic, 1)
	woundPerson(t, hurt, "cut", "serious")
	components.WoundsOf(hurt).List[0].Infected = true
	workerai.Treat(medic, hurt)
	if w := components.WoundsOf(hurt).List[0]; w.Treatment != wounds.TreatPlain || bagCount(medic, "medicine") != 1 {
		t.Errorf("an infected wound: treated %q, %d medicine left of 1", w.Treatment, bagCount(medic, "medicine"))
	}
}

// Medicine does for a medkit on the infected wound of someone with Blood
// fever, when there is no medkit: as well as one, and on no other wound.
func TestMedicineStandsInForBloodFever(t *testing.T) {
	fevered := func(t *testing.T) (*WorldManager, *ecs.Entity, *ecs.Entity) {
		wm, _, crew := sickShip(t, 10)
		noMedicineAboard(wm)
		e := crew[0]
		woundPerson(t, e, "break", "serious")
		woundPerson(t, e, "cut", "serious")
		components.WoundsOf(e).List[1].Infected = true
		makeSick(e, bloodFever, "serious")
		return wm, crew[1], e
	}
	how := func(e *ecs.Entity) string {
		l := components.WoundsOf(e).List
		return l[0].Treatment + " " + l[1].Treatment
	}
	t.Run("no medkit", func(t *testing.T) {
		_, medic, e := fevered(t)
		giveMedicine(t, medic, 2)
		workerai.Treat(medic, e)
		if how(e) != "plain medicine" || bagCount(medic, "medicine") != 1 {
			t.Fatalf("break and infected cut treated %q, %d medicine left of 2", how(e), bagCount(medic, "medicine"))
		}
		w := components.WoundsOf(e).List[1]
		kit := w
		kit.Treatment = wounds.TreatMedkit
		if wounds.Rate(&w, true) != wounds.Rate(&kit, true) {
			t.Errorf("heals at %v, with a medkit %v", wounds.Rate(&w, true), wounds.Rate(&kit, true))
		}
		if page := strings.Join(woundLines(e), "\n"); !strings.Contains(page, "infected: a test, star date 1, treated with medicine") || !strings.Contains(page, "treated through the wound") {
			t.Errorf("page %q", page)
		}
	})
	t.Run("medkits first", func(t *testing.T) {
		_, medic, e := fevered(t)
		giveMedicine(t, medic, 1)
		giveMedkits(t, func(k *ecs.Entity) { bagOf(medic).AddItem(k) }, 2)
		workerai.Treat(medic, e)
		if how(e) != "medkit medkit" || bagCount(medic, "medicine") != 1 {
			t.Errorf("treated %q, %d medicine left of 1", how(e), bagCount(medic, "medicine"))
		}
	})
	t.Run("fetched", func(t *testing.T) {
		wm, medic, e := fevered(t)
		cx, cy, cz := shipHullCenter()
		placeEntity(t, soleShip(wm).ms, "treatment_bed", cx+2, cy+1, cz)
		workerai.SetJob(medic, workerai.MedicJob)
		addToStorage(holdOf(t, wm), "medicine", 2)
		for i := 0; i < 4000 && !components.WoundsOf(e).List[1].Treated(); i++ {
			shipTicks(wm, 1)
		}
		if how(e) != "plain medicine" || heldOn(soleShip(wm).level(), "medicine") != 1 {
			t.Errorf("treated %q, %d medicine left of 2", how(e), heldOn(soleShip(wm).level(), "medicine"))
		}
	})
}

// Feverwort sown in a tray is harvested as leaf, with seed back, and the
// Crafter makes medicine of it at the workbench: no research, no meal.
func TestFeverwortTrayToMedicine(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms, s := soleShip(wm).ms, settlement.Settlements[soleShip(wm).name()]
	noMedicineAboard(wm)
	f := &lives.Get().Farm
	c := f.CropByID("feverwort")
	if c == nil || c.PerMeal != 0 || f.RawFood[c.Item] != 0 || factory.GetBlueprint(c.Item).HasComponent(rlcomponents.Food) {
		t.Fatalf("feverwort %+v is not a crop, or is food", c)
	}
	tray, v := addTray(t, wm, 3, 0)
	if why := sowPlot(ms.level, s, tray, "feverwort"); why != "" {
		t.Fatalf("refused in a tray: %s", why)
	}
	lives.SowVat(v, 0)
	v.Grown = lives.GrowTicksOf(v)
	farmer, crafter := soleShip(wm).colonists()[0], soleShip(wm).colonists()[1]
	workerai.SetJob(farmer, "farmer")
	workerai.QueueVatWork(ms.level, s, tray, lives.Now())
	if !runUntil(t, wm, func() bool { return holdCount(wm, "feverwort") >= c.Yield }) {
		t.Fatalf("%d leaves in the hold, want %d", holdCount(wm, "feverwort"), c.Yield)
	}
	if n := shipStock(wm, "feverwort_seed"); n != c.SeedBack {
		t.Errorf("%d seed back, want %d", n, c.SeedBack)
	}

	r, ok := crafting.GetRecipe("medicine")
	if !ok || r.Station != "basic_workbench" || !slices.Contains(colonySettlementOf().Recipes, "medicine") {
		t.Fatalf("recipe %+v", r)
	}
	cx, cy, cz := shipHullCenter()
	bench := placeEntity(t, ms, "basic_workbench", cx-2, cy+2, cz)
	workerai.SetJob(crafter, "crafter")
	if !queueCraftAt(ms, s, "medicine", bench) {
		t.Fatal("refused at the workbench")
	}
	if !runUntil(t, wm, func() bool { return heldOn(ms.level, "medicine") == 1 }) {
		t.Fatal("no medicine made")
	}
	if n := shipStock(wm, "feverwort"); n != c.Yield-2 {
		t.Errorf("%d leaves left of %d, want 2 used", n, c.Yield)
	}
}

// Wild feverwort is scattered a few to a forest, from a stream of its own:
// every other plant stands where it did without it.
func TestWildFeverwortMovesNoOtherPlant(t *testing.T) {
	for _, biome := range []string{"forest", "alien_forest"} {
		plants := func(with bool) (fever int, rest []string) {
			lvl := plainsLevel(t, 60, 60, 0)
			for y := 0; y < 60; y++ {
				for x := 0; x < 60; x++ {
					lvl.SetBiome(x, y, biome)
				}
			}
			var specs []generation.FeatureSpec
			for _, f := range generation.GetBiome(biome).Features {
				if with || f.Params["blueprint"] != "wild_feverwort" {
					specs = append(specs, f)
				}
			}
			generation.PlaceStreamFeatures(lvl, specs, 7)
			for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
				for _, e := range list {
					if e.Blueprint == "wild_feverwort" {
						fever++
						continue
					}
					x, y, _, _ := entityXYZ(e)
					rest = append(rest, e.Blueprint+"@"+fmt.Sprint(x, y))
				}
			}
			return
		}
		n, with := plants(true)
		none, without := plants(false)
		if n < 1 || n > 4 || none != 0 {
			t.Errorf("%s: %d wild feverwort (%d without it), want 1 to 4", biome, n, none)
		}
		if len(without) == 0 || !slices.Equal(with, without) {
			t.Errorf("%s: other plants moved: %v, without it %v", biome, with, without)
		}
	}
}

// Every vessel's hold carries the starting medicine, and the default and the
// guided landing's; an observer run's fleet none.
func TestStartingMedicine(t *testing.T) {
	useContentTables(t)
	vessels := expedition.Get().Vessels
	if len(vessels) == 0 {
		t.Fatal("no vessels")
	}
	for _, v := range vessels {
		if n := v.Hold.Stock["medicine"]; n != startingMedicine {
			t.Errorf("%s: %d medicine, want %d", v.ID, n, startingMedicine)
		}
	}
	if a, b := crewHoldStock()["medicine"], tutorialHoldStock()["medicine"]; a != startingMedicine || b != startingMedicine {
		t.Errorf("the default hold has %d, the guided landing's %d", a, b)
	}
	if n := defaultHoldStock()["medicine"]; n != 0 {
		t.Errorf("an observer run's fleet carries %d", n)
	}
}
