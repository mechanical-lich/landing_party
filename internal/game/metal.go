package game

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Materials stage 3 (docs/brainstorm/materials_plan.md): costs ask for
// metal, which a Refiner smelts from metal ore at a smelter. A colony whose
// hold and stores have run out of metal before a smelter stands builds
// nothing that costs metal (decision 7 allows the dead end); the order's
// hover says why it waits.

// smelterBlueprint is the Refiner's machine that turns metal ore into metal.
const smelterBlueprint = "smelter"

// metalWaiting is why order t waits for metal (DRAFT): it still needs
// metal and owner's stores on level hold none, with or without a smelter
// to make more; "" when it needs none or some is in store.
func metalWaiting(level *world.Level, owner string, t *task.Task) string {
	short := false
	for _, n := range workerai.TaskNeeds(t) {
		if n.Blueprint == "metal" && n.Delivered < n.Required {
			short = true
		}
	}
	if !short || storage.Summarize(storage.LevelProvider{Level: level}, []string{owner})["metal"] > 0 {
		return ""
	}
	if !standing(level, smelterBlueprint) {
		return "no metal in store, and no smelter to make it from ore (a smelter is built of stone)" // DRAFT
	}
	return "no metal in store: a Refiner smelts it from metal ore at the smelter" // DRAFT
}

// standing reports whether a structure of blueprint bp stands on level.
func standing(level *world.Level, bp string) bool {
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == bp {
				return true
			}
		}
	}
	return false
}

// The reactor (materials stage 3, the owner's option A, 2026-12-05): a
// Refiner's machine that enriches radioactive material with metal into
// fuel. It has no power role (option B, auxiliary power aboard, is left for
// the ship's power work, on the same building). It shows its running look
// while someone works a craft at it, its idle look otherwise.
const (
	reactorBlueprint   = "reactor"
	reactorIdleSpriteX = 0
	reactorRunSpriteX  = 32
	reactorLookEvery   = 10
)

// stepReactors sets each reactor's look on the level: running while a
// worker beside it has worked a craft there, idle otherwise.
func (s *MainState) stepReactors() {
	if s.level == nil || s.tick%reactorLookEvery != 0 {
		return
	}
	var reactors []*ecs.Entity
	for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == reactorBlueprint && e.HasComponent(components.Appearance) {
				reactors = append(reactors, e)
			}
		}
	}
	if len(reactors) == 0 {
		return
	}
	working := map[[3]int]bool{}
	for _, e := range s.level.Entities {
		if e == nil || !e.HasComponent(components.Worker) {
			continue
		}
		t := e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask
		if t == nil || t.Action != task_requests.CraftAction {
			continue
		}
		cr, ok := t.Data.(task_requests.CraftRequest)
		if !ok || cr.Progress <= 0 {
			continue
		}
		if pc, ok := entityPos(e); ok && max(abs(pc.GetX()-cr.WorkbenchX), abs(pc.GetY()-cr.WorkbenchY)) <= 1 && pc.GetZ() == cr.WorkbenchZ {
			working[[3]int{cr.WorkbenchX, cr.WorkbenchY, cr.WorkbenchZ}] = true
		}
	}
	for _, r := range reactors {
		pc, ok := entityPos(r)
		if !ok {
			continue
		}
		ac := r.GetComponent(components.Appearance).(*components.AppearanceComponent)
		ac.SpriteX = reactorIdleSpriteX
		if working[[3]int{pc.GetX(), pc.GetY(), pc.GetZ()}] {
			ac.SpriteX = reactorRunSpriteX
		}
	}
}
