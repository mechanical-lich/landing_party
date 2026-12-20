package game

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/director"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// directorFarm is what the settlement director's farming rung asks of the
// game for settlement st on level (farming stage 4; docs/developer/farming.md,
// "The director farms"): whether a crop grows in a plot at a tile, open
// natural ground, its pen round a trough, and the Catch order.
func directorFarm(level *world.Level, st *settlement.Settlement) *director.FarmSite {
	if level == nil || st == nil {
		return nil
	}
	z := st.CenterZ
	return &director.FarmSite{
		Grows: func(c *lives.CropSpecies, x, y int) bool {
			return c.GrowsIn(climateOf(level, &components.VatComponent{Plot: true}, x, y))
		},
		Ground: func(x, y int) bool { return naturalGround(level, x, y, z) },
		Pen: func(trough *ecs.Entity) (int, string) {
			for _, p := range levelPens(level) {
				if p.trough != trough {
					continue
				}
				if p.why != "" {
					return 0, p.why
				}
				return p.room() - lives.PenRoomUsed(penAnimals(penned(level, p))), ""
			}
			return 0, "no pen"
		},
		CatchWhy: func(animal *ecs.Entity) string { return catchWhy(level, animal) },
		Catch:    func(animal *ecs.Entity) bool { return orderCatch(st, level, animal) == "" },
		Slaughter: func(animal *ecs.Entity) bool {
			return orderSlaughter(st, animal) == ""
		},
	}
}
