package systems

import (
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/combat"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

type WorkerSystem struct{}

var workerSystemRequires = []ecs.ComponentType{rlcomponents.Position, components.Worker, rlcomponents.MyTurn}

func (s *WorkerSystem) Requires() []ecs.ComponentType { return workerSystemRequires }

func (s *WorkerSystem) UpdateSystem(data interface{}) error { return nil }

func (s *WorkerSystem) UpdateEntity(levelInterface interface{}, entity *ecs.Entity) error {
	level := levelInterface.(*world.Level)

	if entity.HasComponent(rlcomponents.Dead) {
		return nil
	}

	raw := entity.GetComponent(rlcomponents.AIMemory)
	if raw == nil {
		return nil
	}
	aiMemory := raw.(*rlcomponents.AIMemoryComponent)
	if aiMemory.State == "" {
		aiMemory.State = "idle"
		return nil
	}

	// A wait at an airlock that did not go on this turn is over.
	if level.Airlocks != nil {
		if wc, ok := entity.GetComponent(components.Worker).(*components.WorkerComponent); ok {
			defer workerai.AirlockTurn(wc)
		}
	}

	// Wounds (stage 1): they heal or worsen; a body that is down lies there
	// (or rests in the bed it was carried to) and does nothing else.
	if workerai.TickWounds(level, entity) {
		return nil
	}

	// Counted down on every turn that walks, a flight from no air included:
	// left standing, one swapped back into a room without air could never
	// swap out again, nor be swapped with, and died at its door.
	if wc := entity.GetComponent(components.Worker); wc != nil {
		workerC := wc.(*components.WorkerComponent)
		if workerC.SwapCooldown > 0 {
			workerC.SwapCooldown--
		}
		if workerC.Displaced > 0 {
			workerC.Displaced--
		}
		if workerC.NoSuitTurns > 0 {
			workerC.NoSuitTurns--
		}
	}

	// Caught without air aboard (ship stations stage 2b): out first.
	if workerai.FleeAir(level, entity) {
		return nil
	}

	// Player-controlled colonists run no autonomous AI; they act only on
	// direct player input handled in the game state.
	if wc := entity.GetComponent(components.Worker); wc != nil {
		if wc.(*components.WorkerComponent).RogueControlled {
			return nil
		}
	}

	// Self-defense: counter-attack whoever just hit this worker, then return.
	if wc := entity.GetComponent(components.Worker); wc != nil {
		workerC := wc.(*components.WorkerComponent)
		if aiMemory.Attacked {
			emotes.Set(entity, emotes.Exclamation, 3, 3)
		}
		if workerC.SelfDefend && aiMemory.Attacked {
			selfPC := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			attacker := level.GetSolidEntityAt(aiMemory.AttackerX, aiMemory.AttackerY, selfPC.GetZ())
			aiMemory.Attacked = false
			if attacker != nil && attacker.HasComponent(rlcomponents.Health) {
				combat.MeleeAttack(level, entity, aiMemory.AttackerX, aiMemory.AttackerY, selfPC.GetZ())
				return nil
			}
		}
	}

	// A person's day (colonist lives, stage 1): their job, the shift's start
	// and end, a guard's or cook's own work.
	workerai.TickLife(level, entity)

	switch aiMemory.State {
	case "eat_table":
		workerai.HandleEatAtTable(level, entity)
	case "idle":
		workerai.HandleWorkerIdleState(level, entity)
	case "task":
		workerai.HandleTaskState(level, entity)
	case "dropoff":
		workerai.HandleDropOffState(level, entity)
	case "gather_materials":
		workerai.HandleGatherMaterialsState(level, entity)
	case "findfood":
		workerai.HandleFindFood(level, entity)
	case "findbedroll":
		workerai.HandleFindBedroll(level, entity)
	case "haul":
		workerai.HandleHaulState(level, entity)
	}

	return nil
}
