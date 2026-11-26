package game

import (
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Plant walls (docs/brainstorm/hive_rework_plan.md, e): a hive's walls
// (settlement.walls) regain health on a timer; one destroyed leaves a stump
// that grows back into the wall. Built by Slashers like any structure, on
// lichen, once the settlement knows its research.

// wallsOf is the walls block of the settlement that owns e (its Kin), nil
// for none.
func wallsOf(e *ecs.Entity) (*campaign.DoctrineWalls, *components.KinComponent) {
	k := components.KinOf(e)
	if k == nil || k.Settlement == "" {
		return nil, nil
	}
	d := settlementDoctrine(k.Settlement)
	if d == nil || d.Settlement == nil {
		return nil, nil
	}
	return d.Settlement.Walls, k
}

// plantWallFell puts a stump where a settlement's wall was destroyed.
func plantWallFell(level *world.Level, wall *ecs.Entity) {
	w, k := wallsOf(wall)
	if w == nil || wall.Blueprint != w.Blueprint || w.Stump == "" {
		return
	}
	pc, ok := entityPos(wall)
	if !ok {
		return
	}
	stump, err := factory.Create(w.Stump, pc.GetX(), pc.GetY(), pc.GetZ())
	if err != nil {
		return
	}
	sk := components.KinOf(stump)
	if sk == nil {
		sk = &components.KinComponent{Morph: structureMorph}
		stump.AddComponent(sk)
	}
	sk.Presence, sk.Settlement = k.Presence, k.Settlement
	if !stump.HasComponent(components.Regrow) {
		stump.AddComponent(&components.RegrowComponent{})
	}
	stampSettlementFaction(stump, k.Settlement)
	level.AddEntity(stump)
}

// stepHiveWalls regrows settlement st's walls and stumps one tick.
func stepHiveWalls(level *world.Level, d *campaign.Doctrine, st *settlement.Settlement, tick int) {
	w := d.Settlement.Walls
	if w == nil {
		return
	}
	var grown []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			k := components.KinOf(e)
			if k == nil || k.Settlement != st.Name {
				continue
			}
			switch e.Blueprint {
			case w.Blueprint:
				if w.RegrowEvery > 0 && tick%w.RegrowEvery == 0 && e.HasComponent(rlcomponents.Health) {
					hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
					hc.Health = min(hc.MaxHealth, hc.Health+max(w.RegrowHP, 1))
				}
			case w.Stump:
				if rc, ok := e.GetComponent(components.Regrow).(*components.RegrowComponent); ok && rc != nil {
					rc.Ticks++
					if rc.Ticks >= w.StumpTicks {
						grown = append(grown, e)
					}
				}
			}
		}
	}
	for _, stump := range grown {
		pc, _ := entityPos(stump)
		k := components.KinOf(stump)
		if level.GetSolidEntityAt(pc.GetX(), pc.GetY(), pc.GetZ()) != nil {
			continue // a body stands in it: it waits
		}
		x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
		level.RemoveEntity(stump)
		wall, err := factory.Create(w.Blueprint, x, y, z)
		if err != nil {
			continue
		}
		if wk := components.KinOf(wall); wk != nil {
			wk.Presence, wk.Settlement = k.Presence, k.Settlement
		}
		stampSettlementFaction(wall, k.Settlement)
		level.AddEntity(wall)
	}
}
