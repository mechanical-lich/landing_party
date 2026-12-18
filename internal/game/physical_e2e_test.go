package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/mlge/task"
)

// One chest, one colonist, the recipe's exact inputs. A load this size fits in one
// trip and is delivered in one tick, so the hover goes unpaid 0/n straight to paid.
func TestE2E_SingleChestCraft(t *testing.T) {
	_, recipes := useRealCosts(t)
	c := newE2EColony(t)
	const id = "pistol_shield"
	recipe := recipes[id]
	chest := c.addChest(t, 2, 0, recipe.Cost)
	benchX, benchY := e2eWidth-2, 2
	tk := c.queueCraft(t, id, recipe, benchX, benchY)

	sawUnpaid, paidBeforeUnpaid, sawPaid := false, false, false
	ticks := c.tickUntil(t, "craft completes", func() bool {
		needs, paid := c.ms.taskNeedsAt(benchX, benchY, 0)
		if !tk.Completed {
			if needs != nil {
				sawUnpaid = true
				if sawPaid {
					paidBeforeUnpaid = true
				}
				if len(needs) != len(recipe.Cost) {
					t.Fatalf("hover lists %d inputs, want %d", len(needs), len(recipe.Cost))
				}
			}
			sawPaid = sawPaid || paid
		}
		return tk.Completed
	})
	t.Logf("completed in %d ticks", ticks)

	if !sawUnpaid || !sawPaid || paidBeforeUnpaid {
		t.Errorf("hover sequence: unpaid=%v paid=%v paidBeforeUnpaid=%v, want unpaid then paid", sawUnpaid, sawPaid, paidBeforeUnpaid)
	}
	for name := range recipe.Cost {
		if got := chest.CountResource(name); got != 0 {
			t.Errorf("chest still holds %d %s, want exactly the cost removed", got, name)
		}
		if got := c.bagUnits(name); got != 0 {
			t.Errorf("bag still holds %d %s", got, name)
		}
	}
	if c.bagUnits(recipe.Output) != 1 || len(c.bag()) != 1 {
		t.Errorf("bag = %d items, want only the crafted %s", len(c.bag()), recipe.Output)
	}
}

// bulkRecipe costs 25 biomass against a carry limit of 20, split 15 + 10.
func TestE2E_TwoChestTwoTripCraft(t *testing.T) {
	_, recipes := useRealCosts(t)
	addBulkRecipe(recipes)
	c := newE2EColony(t)
	const id = bulkRecipe
	recipe := recipes[id]
	if recipe.Cost["biomass"] <= workerai.CarryCapacity(c.colonist) {
		t.Fatalf("recipe no longer exceeds the carry limit: %v", recipe.Cost)
	}
	first := c.addChest(t, 2, 0, map[string]int{"biomass": 15})
	second := c.addChest(t, 12, 0, map[string]int{"biomass": 10})
	benchX, benchY := e2eWidth-2, 2
	tk := c.queueCraft(t, id, recipe, benchX, benchY)
	colonists := countLevelColonists(c.ms.level, c.name)

	var tallies []int
	ticks := c.tickUntil(t, "craft completes", func() bool {
		d := total(craftDelivered(tk))
		if len(tallies) == 0 || tallies[len(tallies)-1] != d {
			tallies = append(tallies, d)
		}
		return tk.Completed
	})
	t.Logf("completed in %d ticks; tally went %v", ticks, tallies)

	if first.CountResource("biomass") != 0 || second.CountResource("biomass") != 0 {
		t.Errorf("chests hold %d and %d, want both drained", first.CountResource("biomass"), second.CountResource("biomass"))
	}
	if len(tallies) != 3 || tallies[1] != 20 || tallies[2] != 25 {
		t.Errorf("tally went %v, want 0, 20 (full bag), 25", tallies)
	}
	if got := craftDelivered(tk)["biomass"]; got != 25 {
		t.Errorf("delivered %d, want 25", got)
	}
	if got := countLevelColonists(c.ms.level, c.name); got != colonists+1 {
		t.Errorf("%d workers, want the printed robot added to %d", got, colonists)
	}
	if c.bagUnits("biomass") != 0 {
		t.Errorf("bag still holds %d biomass", c.bagUnits("biomass"))
	}
}

// Stop as the game's own call sites use it: Stop alone leaves a worker holding the
// task, so each one also clears CurrentTask. Removing the task keeps it from being
// picked up again once its short cooldown ends.
func TestE2E_CancelMidDelivery_Stop(t *testing.T) {
	builds, _ := useRealCosts(t)
	c, tk, before := startPartialBuild(t, builds)

	tk.Stop()
	c.worker().CurrentTask = nil
	c.ms.MainSettlement.Tasks.RemoveTask(tk)

	assertMaterialsReturned(t, c, tk, before)
}

// The player's cancel action: Complete and remove, leaving the worker's pointer.
func TestE2E_CancelMidDelivery_PlayerAction(t *testing.T) {
	builds, _ := useRealCosts(t)
	c, tk, before := startPartialBuild(t, builds)

	tk.Complete()
	c.ms.MainSettlement.Tasks.RemoveTask(tk)

	assertMaterialsReturned(t, c, tk, before)
}

// Freeze with 20 of 25 biomass delivered and the last 5 in the bag, thaw from disk,
// and finish on the restored queue and restored bag.
func TestE2E_SaveAndLoadMidGather(t *testing.T) {
	_, recipes := useRealCosts(t)
	addBulkRecipe(recipes)
	c := newE2EColony(t)
	const id = bulkRecipe
	chest := c.addChest(t, 2, 0, map[string]int{"biomass": 30})
	benchX, benchY := e2eWidth-2, 2
	tk := c.queueCraft(t, id, recipes[id], benchX, benchY)

	ticks := c.tickUntil(t, "tally partly filled with a load in the bag", func() bool {
		return craftDelivered(tk)["biomass"] == 20 && c.bagUnits("biomass") > 0
	})
	t.Logf("froze after %d ticks", ticks)
	if chest.CountResource("biomass") != 5 {
		t.Fatalf("chest holds %d at freeze, want 5", chest.CountResource("biomass"))
	}

	if err := c.wm.Freeze(c.wm.Campaign.ShipLocation(runShip(c.wm.Campaign)), c.ms); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	c.ms.teardown()
	if err := c.wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw: %v", err)
	}
	ms, err := c.wm.EnterCurrent()
	if err != nil {
		t.Fatalf("enter: %v", err)
	}
	c.ms = ms
	c.ms.gm.suppressSpawns = true
	c.colonist = nil
	for _, e := range ms.level.Entities {
		if e.Blueprint == "colonist" {
			c.colonist = e
		}
	}
	if c.colonist == nil {
		t.Fatal("colonist not restored")
	}
	if c.bagUnits("biomass") != 5 {
		t.Errorf("bag holds %d biomass after thaw, want the 5 carried at freeze", c.bagUnits("biomass"))
	}

	var restored *task.Task
	for _, q := range ms.MainSettlement.Tasks.GetTasks() {
		if q.Action == task_requests.CraftAction {
			restored = q
		}
	}
	if restored == nil {
		t.Fatal("craft task not restored")
	}
	if got := craftDelivered(restored)["biomass"]; got != 20 {
		t.Errorf("tally after thaw = %d, want 20", got)
	}

	ticks = c.tickUntil(t, "restored craft completes", func() bool { return restored.Completed })
	t.Logf("completed %d ticks after thaw", ticks)

	if got := craftDelivered(restored)["biomass"]; got != 25 {
		t.Errorf("delivered %d, want 25", got)
	}
	if got := c.stock()["biomass"]; got != 5 {
		t.Errorf("stock = %d, want 5: 30 less exactly the 25 cost", got)
	}
	if c.bagUnits("biomass") != 0 {
		t.Errorf("bag still holds %d biomass", c.bagUnits("biomass"))
	}
}
