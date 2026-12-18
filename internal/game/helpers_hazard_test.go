package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
	"github.com/mechanical-lich/landing_party/internal/systems"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Hazards: open ground with one hazard and one colonist, its health, and
// letting turns pass. The structure-building helpers are in
// internal/sitescript/sitescripttest.

// contentHazardScene is open ground with one hazard entity and one colonist.
func contentHazardScene(t *testing.T, bp string, dx int) (*world.Level, *ecs.Entity, *ecs.Entity) {
	t.Helper()
	sitescripttest.LoadData(t)
	level := sitescripttest.FlatLevel(t, 30, 30)
	z := level.GetSurfaceZ(15, 15)
	h, err := factory.Create(bp, 15, 15, z)
	if err != nil {
		t.Fatal(err)
	}
	level.AddEntity(h)
	c, err := spawnColonist(level, "Hazard Colony", 15+dx, 15, z)
	if err != nil {
		t.Fatal(err)
	}
	return level, h, c
}

func contentHealth(e *ecs.Entity) int {
	return e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health
}

// contentTurns runs the hazard's AI for n turns.
func contentTurns(level *world.Level, e *ecs.Entity, n int) {
	ai := &systems.ScriptedAISystem{}
	for i := 0; i < n && !e.HasComponent(rlcomponents.Dead); i++ {
		_ = ai.UpdateEntity(level, e)
	}
}
