package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/mlge/ecs"
)

// The hive run's unit modal (hive_rework_plan.md, j): a Crawler's mature
// section offers the Viner (and names what the Spitter needs); choosing it
// arms the pod placement, a click on lichen orders the pod; the Mother
// Plant's shows its spawn line; the cancel order on a pod gives the unit
// back.
func TestHiveRunMatureSection(t *testing.T) {
	_, wm, ms := hiveRun(t, 7, 0)
	name := ms.MainSettlement.Name
	var crawler, mother *ecs.Entity
	for _, e := range settlementWorkers(ms.level, name) {
		switch components.KinOf(e).Type {
		case "crawler":
			crawler = e
		case "mother_plant":
			mother = e
		}
	}
	if crawler == nil || mother == nil {
		t.Fatal("no crawler or Mother Plant at the start")
	}
	ms.openColonistModal(crawler)
	if got := ms.guiManager.UnitModalShown(); !contains(got, gui.SectionMature) {
		t.Fatalf("unit modal %v: want the mature section", got)
	}
	if got := ms.guiManager.UnitActionIDs(); len(got) != 2 || got[0] != "mature:viner" || got[1] != "mature:pool_tender" {
		t.Fatalf("crawler actions %v, want the viner and the pool tender (the spitter is locked)", got)
	}
	lines, acts := ms.unitExtras(crawler)
	if len(lines) != 0 || len(acts) != 3 || acts[1].Enabled || !strings.Contains(acts[1].Label, "needs") || !acts[2].Enabled {
		t.Errorf("crawler extras %v %+v", lines, acts)
	}
	lines, _ = ms.unitExtras(mother)
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "Plants ") {
		t.Errorf("Mother Plant lines %v", lines)
	}
	// Choose the viner, then click: off lichen refused, on lichen ordered.
	if err := ms.HandleEvent(gui.UnitActionEvent{Entity: crawler, ID: "mature:viner"}); err != nil {
		t.Fatal(err)
	}
	if ms.CursorMode != gui.CursorModeMature {
		t.Fatalf("cursor %s, want mature", ms.CursorMode)
	}
	pc, _ := entityPos(crawler)
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	if floorNameAt(ms.level, x, y, z) != resinTile {
		t.Skip("the start's crawler stands off lichen")
	}
	ms.matureAt(x, y, z)
	if ms.CursorMode != gui.CursorModeDefault || maturingInto(crawler) != "viner" {
		t.Fatalf("after the click: cursor %s, maturing into %q", ms.CursorMode, maturingInto(crawler))
	}
	stepRun(wm, ms, 60)
	var pod *ecs.Entity
	for _, e := range hivePods(ms.level, name) {
		if p, _ := entityPos(e); p.GetX() == x && p.GetY() == y {
			pod = e
		}
	}
	if pod == nil {
		t.Fatalf("no pod where the crawler was sent (%d pods)", len(hivePods(ms.level, name)))
	}
	if !ms.cancelPodAt(x, y, z) || components.PodOf(pod) == nil || containsPod(hivePods(ms.level, name), pod) {
		t.Fatal("the cancel order left the pod")
	}
	back := false
	for _, e := range settlementWorkers(ms.level, name) {
		if p, _ := entityPos(e); p.GetX() == x && p.GetY() == y && components.KinOf(e).Type == "crawler" {
			back = true
		}
	}
	if !back {
		t.Error("the crawler did not come back where its pod stood")
	}
}

func containsPod(list []*ecs.Entity, e *ecs.Entity) bool {
	for _, x := range list {
		if x == e {
			return true
		}
	}
	return false
}
