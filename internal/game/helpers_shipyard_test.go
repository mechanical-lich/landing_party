package game

import (
	"sort"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Shipyard scenes (getting_a_ship_plan.md, stage 4): a colony on a world
// with a small yard laid out beside it.

// yardScene is newRemoteWorld's colony (two people on world a, the ship
// over b) with a small shipyard laid out near the colony and its plates
// laid at once, the saves in a folder of the test's own. ground is the
// floor the yard covered (a tile's, for unlaying one).
func yardScene(t *testing.T) (w *remoteWorld, ms *MainState, yd world.Yard, ground world.Tile) {
	t.Helper()
	saveInTempDir(t)
	w = newRemoteWorld(t, 42)
	ms = w.wm.loaded[w.a]
	if ms == nil || ms.MainSettlement == nil {
		t.Fatal("no colony at a")
	}
	st := ms.MainSettlement
	z := st.CenterZ
	found := false
	for r := 4; r < 60 && !found; r += 2 {
		for _, d := range [][2]int{{r, 0}, {-r - 14, 0}, {0, r}, {0, -r - 10}, {r, r}, {-r - 14, -r - 10}} {
			x, y := st.CenterX+d[0], st.CenterY+d[1]
			if yardClearWhy(ms.level, x, y, z, 14, 10) == "" {
				ground = *ms.level.GetTilePtr(x, y, z)
				ms.camera.Z = z
				if why := ms.layYard("shipyard_small", x, y); why != "" {
					t.Fatalf("lay the yard: %s", why)
				}
				found = true
				break
			}
		}
	}
	if !found {
		t.Skip("no clear ground for a yard near the colony")
	}
	yd = ms.level.Yards[0]
	layPlates(ms.level, yd)
	for _, tk := range append([]*task.Task(nil), st.Tasks.GetTasks()...) {
		if yd.In(tk.X, tk.Y, tk.Z) {
			tk.Complete()
			st.Tasks.RemoveTask(tk) // laid at once: no plate left to order
		}
	}
	return w, ms, yd, ground
}

// layPlates lays every plate of yd at once.
func layPlates(level *world.Level, yd world.Yard) {
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			level.SetFloor(x, y, yd.Z, world.YardFloor, yd.FloorVariant(x, y))
		}
	}
}

// bareYard takes everything off yd (a test's fresh start): bare plates,
// nothing standing on them.
func bareYard(level *world.Level, yd world.Yard) {
	for _, list := range [][]*ecs.Entity{append([]*ecs.Entity(nil), level.Entities...), append([]*ecs.Entity(nil), level.StaticEntities...)} {
		for _, e := range list {
			if x, y, z, ok := entityXYZ(e); ok && yd.In(x, y, z) && !e.HasComponent(components.Worker) {
				level.RemoveEntity(e)
			}
		}
	}
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			level.ClearMiddle(x, y, yd.Z)
		}
	}
	layPlates(level, yd)
}

// stampBox lays a hull on level: hull floor from (x0, y0) to (x1, y1) on
// deck z, hull walls round its edge.
func stampBox(level *world.Level, x0, y0, x1, y1, z int) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			level.SetFloor(x, y, z, "hull_floor", 0)
			if x == x0 || x == x1 || y == y0 || y == y1 {
				level.SetMiddle(x, y, z, "hull_wall", 0)
			}
		}
	}
}

// standAt puts a new entity of bp at (x, y, z) on level, built by name
// when name is not "".
func standAt(t *testing.T, level *world.Level, bp string, x, y, z int, name string) *ecs.Entity {
	t.Helper()
	e, err := factory.Create(bp, x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	if name != "" {
		components.MarkBuilt(e, name)
		if e.HasComponent(components.Storage) {
			e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = name
		}
	}
	level.AddEntity(e)
	return e
}

// moveTo moves e on level to (x, y, z).
func moveTo(level *world.Level, e *ecs.Entity, x, y, z int) {
	level.RemoveEntity(e)
	pc, _ := entityPos(e)
	pc.SetPosition(x, y, z)
	level.AddEntity(e)
}

// stationYardScene is a human campaign whose ship has travelled to a
// station site, the nearest one, with two of its colonists beamed down onto
// it; nil when the galaxy of the seeds tried has none.
func stationYardScene(t *testing.T) (*remoteWorld, *MainState, string) {
	t.Helper()
	saveInTempDir(t)
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	for _, seed := range []int64{42, 7, 11, 23} {
		ownSaves(t)
		c, wm, err := newExpedition("Gantry", seed, false)
		if err != nil {
			t.Fatal(err)
		}
		var stations []string
		for id, loc := range c.Locations {
			if loc.Kind == "station" && loc.HasSite() {
				stations = append(stations, id)
			}
		}
		sort.Slice(stations, func(i, j int) bool {
			fi, fj := c.FuelCost(runShip(c), stations[i]), c.FuelCost(runShip(c), stations[j])
			if fi != fj {
				return fi < fj
			}
			return stations[i] < stations[j]
		})
		if len(stations) == 0 {
			continue
		}
		id := stations[0]
		c.Locations[id].Identified = true
		if err := wm.Travel(id); err != nil {
			continue
		}
		w := &remoteWorld{c: c, wm: wm, a: id}
		w.colony = append(w.colony, soleShip(wm).colonists()[:2]...)
		for _, e := range w.colony {
			if err := wm.BeamDown(e); err != nil {
				t.Fatal(err)
			}
		}
		ms := wm.loaded[id]
		if ms == nil || ms.MainSettlement == nil || !stationLevel(ms.level) {
			t.Fatalf("seed %d: no colony on the station %s", seed, id)
		}
		return w, ms, id
	}
	t.Skip("no station site in the galaxies tried")
	return nil, nil, ""
}

// gantrySpotNear is the first place on the station's dock deck where a
// gantry w by h may be laid, scanning outward from the colony ring by
// ring.
func gantrySpotNear(ms *MainState, w, h int) (int, int, yardSpot, bool) {
	st := ms.MainSettlement
	lv := ms.level
	for r := 0; r <= max(lv.GetWidth(), lv.GetHeight()); r++ {
		for oy := -r; oy <= r; oy++ {
			for ox := -r; ox <= r; ox++ {
				if max(absI(ox), absI(oy)) != r {
					continue
				}
				x, y := st.CenterX+ox, st.CenterY+oy
				if sp := yardSpotAt(lv, x, y, st.CenterZ, w, h); sp.why == "" && sp.gantry {
					return x, y, sp, true
				}
			}
		}
	}
	return 0, 0, yardSpot{}, false
}
