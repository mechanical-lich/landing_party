package game

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// A hole in the start room with six people awake in it (ship combat stage 1,
// piece 2, the trace): everyone gets out by the doorway alive, and the hole
// is patched. People swapped back into the room once stood at its door until
// they died, pushed one another back in across the doorway, and someone cut
// off from the suits kept the patch from the one who had one. Seeds 21, 24
// and 27 each showed one of the three.
func TestHoledRoomEmptiesAndIsPatched(t *testing.T) {
	for _, cleared := range []bool{true, false} {
		for _, seed := range []int64{21, 24, 27} {
			t.Run(fmt.Sprintf("cleared_%v_seed_%d", cleared, seed), func(t *testing.T) {
				useContentTables(t)
				_, wm := newSetupRun(t, seed, expedition.Picks{Vessel: "colony", Crew: "standard"})
				sh := soleShip(wm)
				lvl := sh.level()
				wakeCrew(t, wm, 6)
				setHour(wm, 9)
				if cleared {
					for _, dw := range sh.hull().Doorways() {
						if tl := lvl.GetTilePtr(dw.X, dw.Y, ship.HullDeck); tl != nil && !tl.Middle.IsEmpty() {
							lvl.ClearMiddle(dw.X, dw.Y, ship.HullDeck)
						}
					}
				}
				shipTicks(wm, 200)
				people := append([]*ecs.Entity{}, sh.colonists()...)
				x, y, _ := sh.hull().Center()
				openHull(lvl, hullDeck(lvl), [3]int{x, y, ship.HullDeck}, 1, rand.New(rand.NewSource(1)))
				for _, b := range sh.breaches() {
					if !orderPatch(sh.ms.MainSettlement, lvl, b[0], b[1], b[2], sh.rec) {
						t.Fatal("no Patch ordered")
					}
				}
				for i := 0; i < 2000 && len(sh.breaches()) > 0; i++ {
					shipTicks(wm, 1)
				}
				if n := len(sh.breaches()); n > 0 {
					t.Errorf("%d holes still open after 2000 ticks", n)
				}
				for _, e := range people {
					if e.HasComponent(rlcomponents.Dead) {
						t.Errorf("%s died in the holed room", colonistName(e))
					}
				}
			})
		}
	}
}
