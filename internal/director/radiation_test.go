package director

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The director's own choices keep the unprotected off radiated ground
// (radiation_avoidance_plan.md, section 2): a target on it is ordered only
// when a colonist is protected (the workers leave it to them), and a
// structure goes on clean ground.

// irradiateBox sets radiation r on every tile from (x0, y0) to (x1, y1).
func irradiateBox(lvl *world.Level, x0, y0, x1, y1 int, r uint8) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			lvl.GetTilePtr(x, y, 0).Radiation = r
		}
	}
}

// unsuit takes every colonist's gear off: a colonist starts in the enviro
// suit, which protects from radiation.
func unsuit(s *Site) {
	for _, e := range s.Level.Entities {
		if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok && e.Blueprint == "colonist" {
			inv.Head, inv.Torso, inv.Legs, inv.Feet = nil, nil, nil, nil
		}
	}
}

// suitUp puts a radiation helmet on the site's first colonist: one piece is
// protection.
func suitUp(t *testing.T, s *Site) {
	t.Helper()
	helmet, err := factory.Create("radiation_head", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range s.Level.Entities {
		if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok && e.Blueprint == "colonist" {
			inv.Head = helmet
			return
		}
	}
	t.Fatal("no colonist to suit")
}

func countAction(s *Site, a string) int {
	n := 0
	for _, tk := range s.Tasks.GetTasks() {
		if string(tk.Action) == a {
			n++
		}
	}
	return n
}

func TestDirectorForageSkipsRadiatedTree(t *testing.T) {
	for _, suited := range []bool{false, true} {
		s, _ := testSite(t, 2, map[string]int{"metal_ore": 50, "crystal": 20, "fruit": 10})
		tree, err := factory.Create("pointed_tree", 24, 20, 0)
		if err != nil {
			t.Fatal(err)
		}
		s.Level.AddEntity(tree)
		irradiateBox(s.Level, 24, 20, 24, 20, 60)
		unsuit(s)
		if suited {
			suitUp(t, s)
		}
		New(1).Plan(s, 0)
		if got := countAction(s, string(task_requests.ForageAction)) > 0; got != suited {
			t.Errorf("suited %v: forage ordered %v, want %v", suited, got, suited)
		}
	}
}

func TestDirectorHaulSkipsRadiatedItems(t *testing.T) {
	for _, suited := range []bool{false, true} {
		s, _ := testSite(t, 1, map[string]int{"metal": 50, "metal_ore": 50, "crystal": 20})
		for i := 0; i < 3; i++ {
			e, _ := factory.Create("ration_pack", 25+i, 25, 0)
			s.Level.AddEntity(e)
		}
		irradiateBox(s.Level, 25, 25, 27, 25, 40)
		unsuit(s)
		if suited {
			suitUp(t, s)
		}
		New(1).Plan(s, 0)
		if got := countAction(s, string(task_requests.RetrieveAction)) > 0; got != suited {
			t.Errorf("suited %v: haul ordered %v, want %v", suited, got, suited)
		}
	}
}

// The ore faces stand in radiation: unsuited, nothing is mined there.
func TestDirectorMineSkipsRadiatedFaces(t *testing.T) {
	for _, suited := range []bool{false, true} {
		s, _ := testSite(t, 2, nil)
		irradiateBox(s.Level, 34, 16, 38, 24, 80)
		unsuit(s)
		if suited {
			suitUp(t, s)
		}
		d := New(1)
		d.Plan(s, 0)
		d.Plan(s, 100)
		if got := countAction(s, string(task_requests.MineAction)) > 0; got != suited {
			t.Errorf("suited %v: mine ordered %v, want %v", suited, got, suited)
		}
	}
}

// A structure goes on clean ground while anyone is unprotected, even with
// one colonist suited.
func TestDirectorBuildsOnCleanGround(t *testing.T) {
	s, o := testSite(t, 2, map[string]int{"metal": 50, "metal_ore": 50, "crystal": 20, "wood": 20, "fruit": 10})
	o.instant = true
	irradiateBox(s.Level, 15, 15, 25, 20, 50) // the north half of the camp
	unsuit(s)
	suitUp(t, s)
	d := New(1)
	for tick := 0; tick < 600; tick += 30 {
		d.Plan(s, tick)
	}
	built := 0
	for _, e := range append(append([]*ecs.Entity{}, s.Level.Entities...), s.Level.StaticEntities...) {
		if e.Blueprint == "colonist" || e.Blueprint == "storage_locker" || !e.HasComponent(rlcomponents.Position) {
			continue
		}
		x, y, z, _ := pos(e)
		if e.HasComponent(rlcomponents.Item) {
			continue
		}
		built++
		if world.RadiatedTarget(s.Level, x, y, z) > 0 {
			t.Errorf("%s built on radiated ground at %d,%d", e.Blueprint, x, y)
		}
	}
	if built == 0 {
		t.Fatalf("nothing built: %v", o.log)
	}
}
