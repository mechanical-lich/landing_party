package game

import (
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/workerai"
)

// The plan of the ship alongside in the guns' panel (ship_combat_plan.md,
// stage 1, piece 2a; the owner's approval of 2026-12-23: how much is shown
// depends on the sensors). Nobody at the sensor console: the hull's outline
// and its holes. Another bridge officer: the rooms, where the hits
// landed, and her engine room while the guns are aimed at her engines. A Sensors officer: her crew, and which rooms have no air.

// sensorSteps is how much of another ship sh's sensors show now, 0 to 2.
func (sh *playerShip) sensorSteps() int {
	switch b := sh.staffOf(jobSensors); {
	case b >= 1:
		return 2
	case b > 0:
		return 1
	}
	return 0
}

// deckPlan is the plan of ship rec, whose deck is loc, loaded as ms, as sh
// sees her; nil for a deck with no hull on it.
func (wm *WorldManager) deckPlan(sh *playerShip, rec *campaign.Ship, loc *campaign.Location, ms *MainState) *gui.DeckPlan {
	lvl := ms.level
	deck := hullDeck(lvl)
	if len(deck) == 0 {
		return nil
	}
	steps := sh.sensorSteps()
	z := deck[0][2]
	cells := map[[2]int]gui.PlanCell{}
	for _, t := range deck {
		if t[2] == z {
			cells[[2]int{t[0], t[1]}] = gui.PlanDeck
		}
	}
	// The walls round the deck, of the hull where open space is beside them.
	var around [][2]int
	for t := range cells {
		around = append(around, t)
	}
	for _, t := range around {
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				x, y := t[0]+dx, t[1]+dy
				if _, ok := cells[[2]int{x, y}]; ok || openVoid(lvl, x, y, z) {
					continue
				}
				c := gui.PlanWall
				for ax := -1; ax <= 1; ax++ {
					for ay := -1; ay <= 1; ay++ {
						if openVoid(lvl, x+ax, y+ay, z) {
							c = gui.PlanHull
						}
					}
				}
				if c == gui.PlanWall && steps == 0 {
					c = gui.PlanDeck
				}
				if workerai.IsBreach(lvl, x, y, z) {
					c = gui.PlanHole
				}
				cells[[2]int{x, y}] = c
			}
		}
	}
	mark := func(x, y int, c gui.PlanCell) {
		if cells[[2]int{x, y}] != gui.PlanHole {
			cells[[2]int{x, y}] = c
		}
	}
	if steps >= 2 {
		for _, t := range deck {
			if t[2] == z && lvl.Airless(t[0], t[1], z) {
				mark(t[0], t[1], gui.PlanNoAir)
			}
		}
	}
	if steps >= 1 && wm.fighting(sh) && wm.Campaign.Fight.Aim == campaign.AimEngines {
		for _, t := range engineRoom(lvl, deck) {
			if t[2] == z {
				mark(t[0], t[1], gui.PlanAim)
			}
		}
	}
	if steps >= 1 {
		for _, t := range rec.HitAt {
			if _, ok := cells[[2]int{t[0], t[1]}]; ok && t[2] == z {
				mark(t[0], t[1], gui.PlanHit)
			}
		}
	}
	if steps >= 2 {
		crew, _ := deckCrew(wm.Campaign, loc, ms)
		for _, e := range crew {
			if x, y, ez, ok := entityXYZ(e); ok && ez == z {
				mark(x, y, gui.PlanCrew)
			}
		}
	}

	x0, y0, x1, y1 := 1<<30, 1<<30, -1, -1
	for t := range cells {
		x0, y0, x1, y1 = min(x0, t[0]), min(y0, t[1]), max(x1, t[0]), max(y1, t[1])
	}
	p := &gui.DeckPlan{W: x1 - x0 + 3, H: y1 - y0 + 3} // a square of space round her
	p.Cells = make([]gui.PlanCell, p.W*p.H)
	for t, c := range cells {
		p.Cells[(t[1]-y0+1)*p.W+t[0]-x0+1] = c
	}
	return p
}
