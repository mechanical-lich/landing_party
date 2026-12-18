package game

import (
	"reflect"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/mlge/task"
)

// assertShipSettlementIntact checks what workers actually read: the map entry
// must be the object the ship's MainState queues orders on, and must own the
// ship's storage.
func assertShipSettlementIntact(t *testing.T, wm *WorldManager) *settlement.Settlement {
	t.Helper()
	name := soleShip(wm).name()
	got, ok := settlement.Settlements[name]
	if !ok {
		t.Fatalf("ship settlement %q missing from global map", name)
	}
	if got != soleShip(wm).ms.MainSettlement {
		t.Errorf("map entry %p and ship MainSettlement %p have diverged: player orders go to one, workers read the other",
			got, soleShip(wm).ms.MainSettlement)
	}
	sc := soleShip(wm).locker()
	if sc == nil {
		t.Fatal("ship has no storage container")
	}
	if sc.OwnedBy != got.Name {
		t.Errorf("ship storage owned by %q, want %q", sc.OwnedBy, got.Name)
	}
	if wm.ShipHoldEntity().GetComponent(components.Storage) == nil {
		t.Error("ship hold lost its storage component")
	}
	return got
}

// A build order queued on the ship must still be visible to its workers after a
// planet save, whose settlement snapshot predates the order, is thawed.
func TestShipBuildOrderSurvivesLocationThaw(t *testing.T) {
	wm := shipTestWorld(t)
	order := queueShipBuildOrder(soleShip(wm).ms.MainSettlement)

	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	if _, err := wm.EnterShip(); err != nil {
		t.Fatalf("enter ship: %v", err)
	}
	t.Cleanup(soleShip(wm).ms.teardown)

	got := assertShipSettlementIntact(t, wm)
	if !hasTask(got, order) {
		t.Errorf("build order lost from ship queue after thaw; queue has %d tasks", len(got.Tasks.GetTasks()))
	}
	colony := wm.currentColonyName()
	if s := settlement.Settlements[colony]; s == nil || s != wm.Current().MainSettlement {
		t.Errorf("thawed planet's MainSettlement %p is not the map's colony entry %p", wm.Current().MainSettlement, s)
	}
}

// Orders queued before a save must come back on both the ship and the planet, in
// the form workers need: not in progress, with Data of the type handlers assert.
func TestQueuedOrdersSurviveCampaignSaveAndLoad(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	shipOrder := task_requests.BuildRequest{Type: "hull_wall", X: 3, Y: 3, Required: 10}
	soleShip(wm).ms.MainSettlement.Tasks.AddTask(&task.Task{X: 3, Y: 3, Action: task_requests.BuildAction, Data: shipOrder})
	planetOrder := task_requests.DigRequest{X: 2, Y: 2, Required: 5}
	wm.Current().MainSettlement.Tasks.AddTask(&task.Task{X: 2, Y: 2, Action: task_requests.DigAction, Data: planetOrder, InProgress: true})

	loaded := reloadCampaign(t, wm)

	got := assertShipSettlementIntact(t, loaded).Tasks.GetNextTask()
	if got == nil {
		t.Fatal("ship build order not restored, or not available to workers")
	}
	if data, ok := got.Data.(task_requests.BuildRequest); !ok || !reflect.DeepEqual(data, shipOrder) {
		t.Errorf("ship order Data = %#v, want %#v", got.Data, shipOrder)
	}
	colony := settlement.Settlements[loaded.currentColonyName()]
	if colony == nil || colony != loaded.Current().MainSettlement {
		t.Fatal("planet MainSettlement is not the map's colony entry")
	}
	got = colony.Tasks.GetNextTask()
	if got == nil {
		t.Fatal("planet dig order not restored, or not available to workers")
	}
	if data, ok := got.Data.(task_requests.DigRequest); !ok || data != planetOrder {
		t.Errorf("planet order Data = %#v, want %#v", got.Data, planetOrder)
	}
}

// Full campaign cycle: save, drop all process state, load, enter the ship. Orders
// queued afterwards must reach the settlement workers consult, including across
// a further thaw of the planet.
func TestShipSettlementSurvivesCampaignLoad(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	if err := wm.SaveCampaign(wm.Current()); err != nil {
		t.Fatalf("save campaign: %v", err)
	}

	settlement.Settlements = make(map[string]*settlement.Settlement) // a new process
	c, err := LoadCampaign(wm.Campaign.Name)
	if err != nil {
		t.Fatalf("load campaign: %v", err)
	}
	loaded := NewWorldManager(c)
	if err := loaded.EnterStartingOrbit(); err != nil {
		t.Fatalf("enter orbit: %v", err)
	}
	if _, err := loaded.EnterShip(); err != nil {
		t.Fatalf("enter ship: %v", err)
	}
	t.Cleanup(soleShip(loaded).ms.teardown)
	got := assertShipSettlementIntact(t, loaded)

	order := queueShipBuildOrder(soleShip(loaded).ms.MainSettlement)
	if !hasTask(got, order) {
		t.Error("order queued on the ship is not in the settlement workers read")
	}

	delete(loaded.loaded, "planet")
	soleShip(loaded).orbitID = ""
	if err := loaded.EnterStartingOrbit(); err != nil {
		t.Fatalf("re-thaw planet: %v", err)
	}
	got = assertShipSettlementIntact(t, loaded)
	if !hasTask(got, order) {
		t.Error("build order lost from ship queue after re-thawing the planet")
	}
}
