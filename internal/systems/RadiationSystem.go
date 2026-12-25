package systems

import (
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// RadiationSystem deals damage each turn to entities standing on a tile with
// nonzero Radiation, unless the entity has the "radiation_resist" skill
// (innate or via equipped gear). Damage scales with tile radiation level.
type RadiationSystem struct{}

var radiationSystemRequires = []ecs.ComponentType{rlcomponents.Position, rlcomponents.Health, rlcomponents.MyTurn}

func (s *RadiationSystem) Requires() []ecs.ComponentType { return radiationSystemRequires }

func (s *RadiationSystem) UpdateSystem(data interface{}) error { return nil }

const (
	RadiationResistSkill = skills.RadiationResist // immunity — grantable by armor
	RadiationHealSkill   = skills.RadiationHeal   // heals from radiation — innate only
)

func (s *RadiationSystem) UpdateEntity(levelInterface interface{}, entity *ecs.Entity) error {
	level := levelInterface.(*world.Level)

	if entity.HasComponent(rlcomponents.Dead) {
		return nil
	}

	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	tile := level.GetTilePtr(pc.GetX(), pc.GetY(), pc.GetZ())
	if tile == nil || tile.Radiation == 0 {
		return nil
	}

	hc := entity.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)

	// radiation_heal: heals from radiation instead of taking damage.
	if skills.Has(entity, RadiationHealSkill) {
		if hc.Health < hc.MaxHealth {
			heal := int(tile.Radiation)/128 + 1
			hc.Health += heal
			if hc.Health > hc.MaxHealth {
				hc.Health = hc.MaxHealth
			}
		}
		return nil
	}

	// radiation_resist: immunity only, no healing.
	if skills.Has(entity, RadiationResistSkill) {
		return nil
	}

	// 0..255 radiation maps to 0..4 damage per turn (very low so it's
	// survivable for short crossings but lethal for camping).
	dmg := int(tile.Radiation) / 64
	if dmg < 1 {
		dmg = 1
	}
	hc.Health -= dmg
	workerai.Dose(entity, dmg) // got across alive, it may make them sick (wounds stage 3)
	return nil
}
