package game

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Feeding the downed (wounds_sickness_plan.md, stage 3, piece 1). Each test
// sets up its own ship, its people and its food.

func needsOf(e *ecs.Entity) *components.NeedsComponent {
	return e.GetComponent(components.Needs).(*components.NeedsComponent)
}

// edibleItem is anything a person eats, raw food included.
func edibleItem(it *ecs.Entity) bool {
	_, raw := lives.Get().Farm.RawFood[it.Blueprint]
	return raw || it.HasComponent(rlcomponents.Food)
}

// noFoodAboard empties the ship's stores and everyone's bags of food.
func noFoodAboard(lvl *world.Level) {
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range list {
			if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok {
				sc.Items = slices.DeleteFunc(sc.Items, edibleItem)
			}
			if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok {
				inv.Bag = slices.DeleteFunc(inv.Bag, edibleItem)
			}
		}
	}
}

func stockFood(t *testing.T, sc *components.StorageComponent, bp string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		it, err := factory.Create(bp, 0, 0, 0)
		if err != nil || !sc.AddItem(it) {
			t.Fatalf("no %s in the hold (%v)", bp, err)
		}
	}
}

// downedShip is a ship at hour with its people labourers and no food aboard;
// the first of them is gravely wounded.
func downedShip(t *testing.T, hour int) (*WorldManager, *world.Level, []*ecs.Entity) {
	t.Helper()
	_, wm := livesExpedition(t, 5)
	lvl := soleShip(wm).level()
	setHour(wm, hour)
	crew := soleShip(wm).colonists()
	for _, e := range crew {
		workerai.SetJob(e, "labourer")
	}
	noFoodAboard(lvl)
	woundPerson(t, crew[0], "cut", "grave")
	return wm, lvl, crew
}

func hears(t *testing.T) *[]string {
	t.Helper()
	var whys []string
	old := workerai.OnDownedUnfed
	workerai.OnDownedUnfed = func(l *world.Level, e *ecs.Entity, why string) {
		whys = append(whys, why)
		old(l, e, why)
	}
	t.Cleanup(func() { workerai.OnDownedUnfed = old })
	return &whys
}

// Gravely wounded with an empty bag and no Medic, a person is brought food
// each time they grow hungry, day and night, and lives; without it hunger
// kills them within the same day.
func TestDownedFedAndLive(t *testing.T) {
	for _, feeding := range []bool{true, false} {
		t.Run(fmt.Sprintf("feeding=%v", feeding), func(t *testing.T) {
			if !feeding {
				d := *wounds.Get()
				d.Feeding = wounds.Feeding{}
				t.Cleanup(wounds.Set(&d))
			}
			wm, _, crew := downedShip(t, 10)
			seedGlobalRand(t, 1)
			hold := holdOf(t, wm)
			down := crew[0]
			needsOf(down).Hunger = 50
			fed, top := 0, 0
			for i := 0; i < lives.TicksPerDay && !down.HasComponent(rlcomponents.Dead); i++ {
				if i%1000 == 0 && !hold.HasItem("ration_pack") {
					stockFood(t, hold, "ration_pack", 6)
				}
				before := needsOf(down).Hunger
				// The wound held as it is: this is about hunger alone.
				components.WoundsOf(down).List = []components.Wound{{Kind: "cut", Severity: "grave", Age: 1}}
				shipTicks(wm, 1)
				if needsOf(down).Hunger < before {
					fed++
				}
				top = max(top, needsOf(down).Hunger)
			}
			dead := down.HasComponent(rlcomponents.Dead)
			if feeding && (dead || fed < 2 || top > needsOf(down).StarveThreshold) {
				t.Errorf("dead %v, fed %d times, hunger at most %d", dead, fed, top)
			}
			if !feeding && !dead {
				t.Error("nobody fed them and they lived: the test shows nothing")
			}
		})
	}
}

// The bringer's task, the line on the downed person's page, and what they
// are brought: one meal from the hold.
func TestDownedFeedingShown(t *testing.T) {
	wm, _, crew := downedShip(t, 10)
	hold := holdOf(t, wm)
	stockFood(t, hold, "ration_pack", 2)
	down := crew[0]
	needsOf(down).Hunger = 65
	var by *ecs.Entity
	for i := 0; i < 200 && by == nil; i++ {
		shipTicks(wm, 1)
		for _, e := range crew[1:] {
			if tk := e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask; tk != nil && tk.Action == task_requests.FeedDownedAction {
				by = e
			}
		}
	}
	if by == nil {
		t.Fatal("nobody went to feed them")
	}
	shipTicks(wm, 10)
	page := strings.Join(woundLines(down), "\n")
	if want := "Food: " + colonistName(by) + " is bringing some"; !strings.Contains(page, want) {
		t.Errorf("page %q, want %q", page, want)
	}
	for i := 0; i < 3000 && needsOf(down).Hunger > 60; i++ {
		shipTicks(wm, 1)
	}
	if h := needsOf(down).Hunger; h > 40 {
		t.Fatalf("hunger %d after 3000 ticks", h)
	}
	if n := hold.CountResource("ration_pack"); n != 1 {
		t.Errorf("%d rations left in the hold, want 1", n)
	}
	page = strings.Join(woundLines(down), "\n")
	if want := "Food: fed by " + colonistName(by); !strings.Contains(page, want) {
		t.Errorf("page %q, want %q", page, want)
	}
}

// A Medic at work brings it, not whoever else stands free.
func TestDownedFedByMedic(t *testing.T) {
	wm, _, crew := downedShip(t, 10)
	cx, cy, cz := shipHullCenter()
	placeEntity(t, soleShip(wm).ms, "treatment_bed", cx+2, cy+1, cz)
	medic := crew[1]
	workerai.SetJob(medic, workerai.MedicJob)
	stockFood(t, holdOf(t, wm), "ration_pack", 2)
	down := crew[0]
	needsOf(down).Hunger = 61
	for i := 0; i < 3000 && needsOf(down).Hunger > 60; i++ {
		shipTicks(wm, 1)
	}
	if wc := components.WoundsOf(down); wc.FoodBy != colonistName(medic) || wc.Food != workerai.FoodFed {
		t.Errorf("food %q by %q, want fed by the Medic, %s", wc.Food, wc.FoodBy, colonistName(medic))
	}
}

// With only raw food aboard they are brought a meal's worth of it.
func TestDownedFedRawFood(t *testing.T) {
	wm, _, crew := downedShip(t, 10)
	stockFood(t, holdOf(t, wm), "fruit", 6)
	down := crew[0]
	needsOf(down).Hunger = 65
	for i := 0; i < 3000 && needsOf(down).Hunger > 60; i++ {
		shipTicks(wm, 1)
	}
	if h := needsOf(down).Hunger; h > 30 {
		t.Errorf("hunger %d after a meal of fruit", h)
	}
}

// Everyone asleep: past the urgent mark somebody gets up and feeds them,
// and nobody does before it.
func TestDownedFedAtNight(t *testing.T) {
	wm, _, crew := downedShip(t, 2)
	stockFood(t, holdOf(t, wm), "ration_pack", 4)
	down := crew[0]
	urgent := wounds.Get().Feeding.Urgent
	for i := 0; i < 1500; i++ { // everyone to bed
		needsOf(down).Hunger = 61
		shipTicks(wm, 1)
	}
	for _, e := range crew[1:] {
		if workerai.PhaseOf(e) != lives.PhaseSleep {
			t.Fatalf("%s is up at this hour", colonistName(e))
		}
	}
	if wc := components.WoundsOf(down); wc.Food != workerai.FoodWait {
		t.Fatalf("before it is urgent: %q by %q", wc.Food, wc.FoodBy)
	}
	needsOf(down).Hunger = urgent
	for i := 0; i < 1500 && needsOf(down).Hunger >= urgent; i++ {
		shipTicks(wm, 1)
	}
	if wc := components.WoundsOf(down); wc.Food != workerai.FoodFed {
		t.Fatalf("urgent, and not fed: %q by %q, hunger %d", wc.Food, wc.FoodBy, needsOf(down).Hunger)
	}
}

// No food, or nobody to bring it: the player is told, once a bout, and why.
func TestDownedUnfedAlert(t *testing.T) {
	for _, c := range []struct{ name, why, line string }{
		{"no food", workerai.FoodNone, "there is no food to bring them"},
		{"nobody", workerai.FoodNobody, "there is nobody to bring them food"},
	} {
		t.Run(c.name, func(t *testing.T) {
			wm, _, crew := downedShip(t, 10)
			whys := hears(t)
			if c.why == workerai.FoodNobody {
				stockFood(t, holdOf(t, wm), "ration_pack", 4)
				for _, e := range crew[1:] {
					woundPerson(t, e, "cut", "grave")
				}
			}
			down := crew[0]
			nc := needsOf(down)
			nc.Hunger = wounds.Get().Feeding.Urgent - 2
			shipTicks(wm, 30)
			if len(*whys) != 0 {
				t.Fatalf("told before it is urgent: %v", *whys)
			}
			nc.Hunger = wounds.Get().Feeding.Urgent
			shipTicks(wm, 300)
			if len(*whys) != 1 || (*whys)[0] != c.why {
				t.Fatalf("told %v, want %s once", *whys, c.why)
			}
			want := colonistName(down) + " is down and will starve: " + c.line + "."
			found := false
			for _, r := range soleShip(wm).rec.Reports {
				found = found || strings.Contains(r.Text, want)
			}
			if !found {
				t.Errorf("no report %q in %+v", want, soleShip(wm).rec.Reports)
			}
		})
	}
}

// People with no life (a rival camp's) feed their own the same way, and
// nobody is told of it.
func TestDownedFedInACampWithNoLives(t *testing.T) {
	wm, _, crew := downedShip(t, 10)
	whys := hears(t)
	stockFood(t, holdOf(t, wm), "ration_pack", 4)
	for _, e := range crew {
		e.RemoveComponent(components.Life)
	}
	down := crew[0]
	needsOf(down).Hunger = 65
	for i := 0; i < 3000 && needsOf(down).Hunger > 60; i++ {
		shipTicks(wm, 1)
	}
	if wc := components.WoundsOf(down); wc.Food != workerai.FoodFed {
		t.Errorf("not fed: %q, hunger %d", wc.Food, needsOf(down).Hunger)
	}
	if len(*whys) != 0 {
		t.Errorf("told of %v", *whys)
	}
}

// With nobody down a colony runs exactly as it does with the feeding taken
// out: the same people in the same places at the same work, as hungry.
func TestNobodyDownRunsTheSame(t *testing.T) {
	run := func(t *testing.T, feeding bool) string {
		d := *wounds.Get()
		if !feeding {
			d.Feeding = wounds.Feeding{}
		}
		defer wounds.Set(&d)()
		_, wm := livesExpedition(t, 5)
		setHour(wm, 10)
		seedGlobalRand(t, 1)
		crew := soleShip(wm).colonists()
		for i, e := range crew {
			needsOf(e).Hunger = 55 + 5*i
		}
		woundPerson(t, crew[1], "cut", "serious") // hurt, and on their feet
		var b strings.Builder
		for i := 0; i < 40; i++ {
			shipTicks(wm, 100)
			for _, e := range crew {
				pc, _ := entityPos(e)
				ai := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
				task := ""
				if tk := e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask; tk != nil {
					task = string(tk.Action)
				}
				fmt.Fprintln(&b, i, colonistName(e), pc.GetX(), pc.GetY(), pc.GetZ(), ai.State, task, needsOf(e).Hunger, needsOf(e).Exhaustion)
			}
		}
		return b.String()
	}
	var with, without string
	t.Run("with", func(t *testing.T) { with = run(t, true) })
	t.Run("without", func(t *testing.T) { without = run(t, false) })
	if with == "" || with != without {
		a, b := strings.Split(with, "\n"), strings.Split(without, "\n")
		for i := range a {
			if i >= len(b) || a[i] != b[i] {
				t.Fatalf("line %d: with %q, without %q", i, a[i], b[min(i, len(b)-1)])
			}
		}
		t.Fatal("the runs differ")
	}
}
