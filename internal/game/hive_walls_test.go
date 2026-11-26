package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// A plant wall heals on its timer; cut down, it leaves a stump of its
// settlement that grows back into a whole wall, waiting while a body stands
// in it. The wall is a hive buildable on lichen behind its research.
func TestPlantWallRegrows(t *testing.T) {
	lvl := podsTestLevel(t)
	d := campaign.LoadFactionData().Doctrine("hive")
	w := d.Settlement.Walls
	if w == nil {
		t.Fatal("no walls block")
	}
	if b := construction.GetBuildable(w.Blueprint); !b.RequiredFloor.Has("hive_resin") || b.RequiredTech != "hive_plant_walls" || !d.Settlement.CanBuild(w.Blueprint) {
		t.Errorf("buildable %+v", b)
	}
	st := settlementOf(t, "hive:site")
	wall := placeHiveThing(lvl, w.Blueprint, "fp1", "hive:site", 6, 3, 1)
	hc := wall.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	hc.Health = hc.MaxHealth - 3
	for tick := 1; tick <= w.RegrowEvery*2; tick++ {
		stepHiveWalls(lvl, d, st, tick)
	}
	if hc.Health != hc.MaxHealth-3+2*w.RegrowHP {
		t.Errorf("health %d after two regrowths, want %d", hc.Health, hc.MaxHealth-3+2*w.RegrowHP)
	}
	plantWallFell(lvl, wall)
	lvl.RemoveEntity(wall)
	stump := firstOf(lvl.Entities, lvl.StaticEntities, w.Stump)
	if stump == nil || stump.HasComponent(rlcomponents.Solid) {
		t.Fatalf("stump %v (a stump is walkable)", stump)
	}
	for tick := 1; tick < w.StumpTicks; tick++ {
		stepHiveWalls(lvl, d, st, tick)
	}
	if firstOf(lvl.Entities, lvl.StaticEntities, w.Blueprint) != nil {
		t.Fatal("grew back early")
	}
	body := spawnHiveAdult(t, lvl, "xeno_crew", "viner", 6)
	body.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent).SetPosition(6, 3, 1)
	lvl.RemoveEntity(body)
	lvl.AddEntity(body)
	stepHiveWalls(lvl, d, st, w.StumpTicks)
	if firstOf(lvl.Entities, lvl.StaticEntities, w.Blueprint) != nil {
		t.Fatal("grew through a body")
	}
	lvl.RemoveEntity(body)
	stepHiveWalls(lvl, d, st, w.StumpTicks+1)
	again := firstOf(lvl.Entities, lvl.StaticEntities, w.Blueprint)
	if again == nil || firstOf(lvl.Entities, lvl.StaticEntities, w.Stump) != nil {
		t.Fatal("the stump did not grow back")
	}
	if h := again.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent); h.Health != h.MaxHealth {
		t.Errorf("regrown at %d of %d", h.Health, h.MaxHealth)
	}
}
