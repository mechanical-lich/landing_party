package systems

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// AirSystem is the harm of a room without air aboard the player's ships
// (ship_stations_plan.md, stage 2b, decision 24). One who breathes and is
// not protected against vacuum loses a health every HarmTurns of their
// turns on a tile without air. Getting out (or protected again), the
// health lost names a vacuum wound by the wounds system's thresholds, as a
// hit's does (under a fifth of max health, none). A death of it is "of lack
// of air". A level with no air map is passed over. The exposure under way
// is not saved: a load starts it again.
type AirSystem struct {
	// exposed is each body's exposure under way: its turns and the health
	// it has taken.
	exposed map[*ecs.Entity]*airExposure
}

type airExposure struct {
	turns, lost int
}

// airDeath is what a death without air is of (WoundsComponent.DiedOf).
const airDeath = "lack of air" // DRAFT

var airSystemRequires = []ecs.ComponentType{rlcomponents.Position, rlcomponents.Health, rlcomponents.MyTurn}

func (s *AirSystem) Requires() []ecs.ComponentType       { return airSystemRequires }
func (s *AirSystem) UpdateSystem(data interface{}) error { return nil }

func (s *AirSystem) UpdateEntity(levelInterface interface{}, entity *ecs.Entity) error {
	level := levelInterface.(*world.Level)
	ex := s.exposed[entity]
	if level.Air == nil && ex == nil {
		return nil
	}
	if entity.HasComponent(rlcomponents.Dead) {
		delete(s.exposed, entity)
		return nil
	}
	if !workerai.CaughtWithoutAir(level, entity) {
		if ex != nil {
			delete(s.exposed, entity)
			airWound(entity, ex.lost)
		}
		return nil
	}
	every := level.Air.HarmTurns
	if every <= 0 {
		return nil
	}
	if ex == nil {
		if s.exposed == nil {
			s.exposed = map[*ecs.Entity]*airExposure{}
		}
		ex = &airExposure{}
		s.exposed[entity] = ex
	}
	ex.turns++
	if ex.turns%every != 0 {
		return nil
	}
	hc := entity.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	hc.Health--
	ex.lost++
	emotes.Set(entity, emotes.Cross, 3, 1)
	if hc.Health <= 0 {
		if wounds.Takes(entity.Blueprint) {
			wc := components.WoundsOf(entity)
			if wc == nil {
				wc = &components.WoundsComponent{}
				entity.AddComponent(wc)
			}
			wc.DiedOf = airDeath
		}
		delete(s.exposed, entity)
	}
	return nil
}

// airWound is the vacuum wound lost health leaves on e, if any.
func airWound(e *ecs.Entity, lost int) {
	hc, ok := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	if !ok || lost <= 0 || hc.Health <= 0 {
		return
	}
	sev := wounds.SeverityFor(lost, hc.MaxHealth)
	if sev == "" {
		return
	}
	day := 0
	if lives.Now != nil {
		day = lives.Now() / lives.TicksPerDay
	}
	wounds.Inflict(e, airWoundKind, sev, "no air", day) // DRAFT cause
}

// airWoundKind is the wound kind of time without air (data/wounds.json).
const airWoundKind = "vacuum"
