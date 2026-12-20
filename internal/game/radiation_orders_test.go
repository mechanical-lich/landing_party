package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The player's order on radiated ground (radiation_avoidance_plan.md,
// section 3): what the player's input queues is marked as theirs and taken
// by the unprotected; the director's order through the same queue function
// is the game's and left to the protected. The order's hover says so.

func radiationScene(t *testing.T) (*MainState, *ecs.Entity) {
	t.Helper()
	prev := settlement.Settlements
	settlement.Settlements = map[string]*settlement.Settlement{}
	t.Cleanup(func() { settlement.Settlements = prev })
	ms := multiPlanet(t, "Rad Colony")
	w := multiWorker(t, ms, 2, 2)
	inv := w.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	inv.Head, inv.Torso, inv.Legs, inv.Feet = nil, nil, nil, nil // out of the enviro suit
	return ms, w
}

func looseOre(t *testing.T, ms *MainState, x, y int) *ecs.Entity {
	t.Helper()
	ore, err := factory.Create("metal_ore", x, y, 0)
	if err != nil {
		t.Fatal(err)
	}
	ms.level.AddEntity(ore)
	ms.level.GetTilePtr(x, y, 0).Radiation = 60
	return ore
}

func lastTask(ms *MainState) *task.Task {
	ts := ms.MainSettlement.Tasks.GetTasks()
	return ts[len(ts)-1]
}

func TestPlayerPickupOnRadiationIsTheirOrder(t *testing.T) {
	ms, w := radiationScene(t)
	ours := looseOre(t, ms, 6, 3)
	theirs := looseOre(t, ms, 6, 5)

	ms.asPlayerOrder(func() { ms.queueRetrieve(ours, 6, 3, 0) })
	player := lastTask(ms)
	directorOrders{ms}.Retrieve(theirs)
	game := lastTask(ms)
	if player == game {
		t.Fatal("no second task queued")
	}
	if !ms.MainSettlement.Ordered(player) || ms.MainSettlement.Ordered(game) {
		t.Fatalf("ordered: player's %v, director's %v", ms.MainSettlement.Ordered(player), ms.MainSettlement.Ordered(game))
	}
	sname := ms.MainSettlement.Name
	if workerai.RadiationKeepsOff(ms.level, w, player, sname) {
		t.Error("the unprotected colonist leaves the player's pickup")
	}
	if !workerai.RadiationKeepsOff(ms.level, w, game, sname) {
		t.Error("the unprotected colonist takes the director's fetch on radiated ground")
	}
}

// A handler that ran the simulation marks nothing.
func TestPlayerOrderNotMarkedWhenTheClockMoved(t *testing.T) {
	ms, _ := radiationScene(t)
	ore := looseOre(t, ms, 6, 3)
	ms.asPlayerOrder(func() { ms.queueRetrieve(ore, 6, 3, 0); ms.tick++ })
	if ms.MainSettlement.Ordered(lastTask(ms)) {
		t.Error("marked a task queued while the simulation ran")
	}
}

func TestRadiationHoverNote(t *testing.T) {
	ms, w := radiationScene(t)
	ms.level.GetTilePtr(6, 3, 0).Radiation = 60
	if note := ms.radiationHoverNote(6, 4, 0); note != "" {
		t.Errorf("clean ground: %q", note)
	}
	note := ms.radiationHoverNote(6, 3, 0)
	if !strings.Contains(note, "Radiated ground (60)") || !strings.Contains(note, "None of your") {
		t.Errorf("unprotected: %q", note)
	}
	helmet, err := factory.Create("radiation_head", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	w.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Head = helmet
	if note := ms.radiationHoverNote(6, 3, 0); !strings.Contains(note, "All your") {
		t.Errorf("protected: %q", note)
	}

	ms.hoverNote = "NOTE"
	ms.SetContext("Retrieve: Ore", "Order colonists to pick this up.", "")
	ms.hoverNote = ""
	if !strings.HasSuffix(ms.contextBody, "\nNOTE") {
		t.Errorf("the order's hint does not carry the note: %q", ms.contextBody)
	}
}

// The player may build on radiated ground (the owner, 2026-12-20): the
// build order is accepted, marked as theirs, and taken by the unprotected.
// Only the director keeps its own build sites clean.
func TestPlayerBuildOnRadiation(t *testing.T) {
	ms, w := radiationScene(t)
	ms.level.GetTilePtr(6, 3, 0).Radiation = 60
	var ok bool
	ms.asPlayerOrder(func() { ok = ms.queueBuild("hull_wall", 6, 3, 0) })
	if !ok {
		t.Fatal("the build order on radiated ground was refused")
	}
	tk := lastTask(ms)
	if !ms.MainSettlement.Ordered(tk) {
		t.Error("the player's build is not marked as theirs")
	}
	if workerai.RadiationKeepsOff(ms.level, w, tk, ms.MainSettlement.Name) {
		t.Error("the unprotected colonist leaves the player's build")
	}
}
