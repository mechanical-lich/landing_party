package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

func multiStepBoth(a, b *MainState) {
	fspath.ResetFrameCounter()
	a.stepWorld()
	b.stepBackground()
}

func multiTakeUntil(t *testing.T, a, b *MainState, worker *ecs.Entity, tk *task.Task) {
	t.Helper()
	for i := 0; i < 500; i++ {
		if multiCurrentTask(worker) == tk {
			return
		}
		multiStepBoth(a, b)
	}
	t.Fatalf("worker never picked up its own task; holds %+v", multiCurrentTask(worker))
}

// Workers on two loaded planets each work only their own planet's queue.
func TestWorkersOnlyTakeTheirOwnPlanetsTasks(t *testing.T) {
	useRealCosts(t)
	c := multiCampaign(t, "a", "b")
	installCampaignStorageHook(c)
	a := multiPlanet(t, locationColonyName(c, c.Locations["a"]))
	b := multiPlanet(t, locationColonyName(c, c.Locations["b"]))
	if a.MainSettlement == b.MainSettlement {
		t.Fatal("planets share a settlement")
	}
	workerA, workerB := multiWorker(t, a, 1, 1), multiWorker(t, b, 1, 1)
	multiStock(t, a, 2, 2)
	multiStock(t, b, 2, 2)

	taskA := multiQueueBuild(a, 8, 4)
	multiTakeUntil(t, a, b, workerA, taskA)
	if got := multiCurrentTask(workerB); got == taskA {
		t.Error("worker B took planet A's task")
	}

	taskB := multiQueueBuild(b, 8, 4)
	multiTakeUntil(t, a, b, workerB, taskB)
	if got := multiCurrentTask(workerA); got == taskB {
		t.Error("worker A took planet B's task")
	}
}

// Beaming down tags for the destination planet, and beaming up for the ship.
func TestBeamTagsColonistForDestinationPlanet(t *testing.T) {
	c := multiCampaign(t, "a", "b")
	wm := NewWorldManager(c)
	wm.SeedShipCrew(1)
	colonist := soleShip(wm).colonists()[0]
	settlementOf := func() string {
		return colonist.GetComponent(components.Settlement).(*components.SettlementComponent).Name
	}

	for _, id := range []string{"a", "b"} {
		placeShip(c, id)
		wm.setOrbit(soleShip(wm), id, multiPlanet(t, locationColonyName(c, c.Locations[id])))
		wm.land = nil
		if err := wm.BeamDown(colonist); err != nil {
			t.Fatalf("beam down to %s: %v", id, err)
		}
		if got, want := settlementOf(), c.Locations[id].SettlementName; got != want {
			t.Errorf("on %s tagged %q, want %q", id, got, want)
		}
		if err := wm.BeamUp(colonist); err != nil {
			t.Fatalf("beam up from %s: %v", id, err)
		}
		if got, want := settlementOf(), soleShip(wm).name(); got != want {
			t.Errorf("back aboard tagged %q, want %q", got, want)
		}
	}
}

// A location's level built from scratch records its settlement on the location
// and adopts it, and two locations in one campaign get different names.
func TestGeneratedLocationRecordsItsSettlement(t *testing.T) {
	if err := mapdef.Load("data/maps"); err != nil {
		t.Fatalf("load maps: %v", err)
	}
	if err := scenario.Load("data/scenarios"); err != nil {
		t.Fatalf("load scenarios: %v", err)
	}
	empty := t.TempDir()
	t.Cleanup(func() {
		_ = mapdef.Load(empty)
		_ = scenario.Load(empty)
	})
	c := multiCampaign(t, "a", "b")
	for id, loc := range c.Locations {
		loc.MapID, loc.ScenarioID, loc.Seed = "moon", "", 7
		loc.Name = "Loc " + id
	}
	wm := NewWorldManager(c)
	for _, id := range []string{"a", "b"} {
		ms, err := wm.buildParked(id)
		if err != nil {
			t.Fatalf("build %s: %v", id, err)
		}
		loc := c.Locations[id]
		if !strings.HasSuffix(loc.SettlementName, " @ Loc "+id) {
			t.Errorf("location %s settlement name = %q", id, loc.SettlementName)
		}
		if ms.MainSettlement == nil || ms.MainSettlement != settlement.Settlements[loc.SettlementName] {
			t.Errorf("location %s did not adopt its settlement", id)
		}
	}
	if c.Locations["a"].SettlementName == c.Locations["b"].SettlementName {
		t.Error("two locations got the same settlement name")
	}
}
