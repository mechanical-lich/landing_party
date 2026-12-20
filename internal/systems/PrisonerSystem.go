package systems

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// PrisonerSystem is a prisoner's turn (getting_a_ship_plan.md, stage 2):
// they are held, so they do nothing but heal or worsen, grow hungry and eat
// (workerai.TickPrisoner).
type PrisonerSystem struct{}

var prisonerSystemRequires = []ecs.ComponentType{rlcomponents.Position, components.Prisoner, rlcomponents.MyTurn}

func (s *PrisonerSystem) Requires() []ecs.ComponentType       { return prisonerSystemRequires }
func (s *PrisonerSystem) UpdateSystem(data interface{}) error { return nil }

func (s *PrisonerSystem) UpdateEntity(levelInterface interface{}, entity *ecs.Entity) error {
	workerai.TickPrisoner(levelInterface.(*world.Level), entity)
	return nil
}
