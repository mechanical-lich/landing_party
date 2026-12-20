package game

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// A station's gantry (getting_a_ship_plan.md, decision 24): a yard over
// open space beside the station's hull.

// A gantry needs the station: at a station every yard size fits over open
// space against its hull, with a way out for its builders (a hatch to cut,
// or a floor to step off); open space away from the hull, or a rectangle
// partly over the station, is refused. On a world a yard needs ground: the
// air over a yard is no place for one.
func TestShipyardGantryNeedsAStationEdge(t *testing.T) {
	_, ms, _ := stationYardScene(t)
	lv, z := ms.level, ms.MainSettlement.CenterZ
	for _, kind := range []string{"shipyard_small", "shipyard_medium", "shipyard_large"} {
		w, h, _ := construction.GetBuildable(kind).YardSize()
		x, y, sp, ok := gantrySpotNear(ms, w, h)
		if !ok {
			t.Errorf("%s: no gantry spot on the station (%dx%d)", kind, lv.GetWidth(), lv.GetHeight())
			continue
		}
		if sp.hatch != nil {
			hx, hy := sp.hatch[0], sp.hatch[1]
			if !stationTile(lv, hx, hy, z) || standable(lv, hx, hy, z) {
				t.Errorf("%s: the hatch at %d,%d is not in the station's wall", kind, hx, hy)
			}
			if hx < x-1 || hx > x+w || hy < y-1 || hy > y+h {
				t.Errorf("%s: the hatch at %d,%d is not beside the yard at %d,%d", kind, hx, hy, x, y)
			}
		}
	}
	// Open space with nothing of the station beside it: the level's corner.
	if sp := yardSpotAt(lv, 1, 1, z, 14, 10); sp.why == "" || !strings.Contains(sp.why, "against the station's hull") {
		t.Errorf("a yard in open space away from the station: %+v", sp)
	}
	// Partly over the station: a gantry spot moved a tile into the hull.
	if x, y, _, ok := gantrySpotNear(ms, 14, 10); ok {
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if sp := yardSpotAt(lv, nx, ny, z, 14, 10); sp.gantry && sp.why == "" {
				continue // still clear of the station that way
			} else if sp.why == "" {
				t.Errorf("a yard over the station and open space at %d,%d: %+v", nx, ny, sp)
			}
		}
	}
	// A world: the air over the yard is refused; no gantry on ground.
	_, wms, yd, _ := yardScene(t)
	if sp := yardSpotAt(wms.level, yd.X+30, yd.Y, yd.Z+1, 14, 10); sp.why == "" || sp.gantry {
		t.Errorf("a yard in the air over a world: %+v", sp)
	}
	if x, y, ok := clearYardSpot(wms, 14, 10); ok {
		if sp := yardSpotAt(wms.level, x, y, wms.camera.Z, 14, 10); sp.gantry {
			t.Error("a world's yard is a gantry")
		}
	}
}

// A gantry laid, built and launched: its record says gantry; its plates
// are ordered and, where it meets the hull's wall, its hatch; a laid plate
// is in vacuum (suited work); the hull built on it launches as a ship of
// the player's beside the station, its inside sealed (no vacuum aboard);
// the plates left bare are open to space again; the yard is a gantry after
// a load.
func TestShipyardGantryLaidAndLaunched(t *testing.T) {
	w, ms, id := stationYardScene(t)
	wm, lv, st := w.wm, ms.level, ms.MainSettlement
	z := st.CenterZ
	x, y, sp, ok := gantrySpotNear(ms, 14, 10)
	if !ok {
		t.Fatal("no gantry spot on the station")
	}
	ms.camera.Z = z
	if why := ms.layYard("shipyard_small", x, y); why != "" {
		t.Fatalf("lay the gantry: %s", why)
	}
	yd := lv.Yards[len(lv.Yards)-1]
	if !yd.Gantry {
		t.Fatalf("the yard is no gantry: %+v", yd)
	}
	plates, hatch := 0, 0
	for _, tk := range append(st.Tasks.GetTasks()[:0:0], st.Tasks.GetTasks()...) {
		br, ok := tk.Data.(task_requests.BuildRequest)
		switch {
		case !ok:
		case br.Type == world.YardFloor && yd.In(br.X, br.Y, br.Z):
			plates++
			tk.Complete()
			st.Tasks.RemoveTask(tk)
		case br.Type == gantryHatch:
			hatch++
			if sp.hatch == nil || [3]int{br.X, br.Y, br.Z} != *sp.hatch {
				t.Errorf("the hatch ordered at %d,%d, the spot's %v", br.X, br.Y, sp.hatch)
			}
		}
	}
	if plates != yd.W*yd.H || (sp.hatch != nil) != (hatch == 1) {
		t.Fatalf("%d plates and %d hatches ordered", plates, hatch)
	}
	// The plates laid, as a builder lays them: a floor in vacuum.
	for py := yd.Y; py < yd.Y+yd.H; py++ {
		for px := yd.X; px < yd.X+yd.W; px++ {
			lv.PaintTile(px, py, z, world.YardFloor, yd.FloorVariant(px, py))
		}
	}
	if !workerai.InVacuum(lv, yd.X+3, yd.Y+3, z) || !lv.IsWalkable(yd.X+3, yd.Y+3, z) {
		t.Fatal("a laid gantry plate is not a walkable tile in vacuum")
	}
	if r := checkYard(lv, yd); r.Unlaid != 0 || r.Pieces != 0 {
		t.Fatalf("the laid gantry: %+v", r)
	}
	// A hull on it: floors laid over the plates (still in vacuum), walls round.
	x0, y0 := yd.X+2, yd.Y+1
	for hy := y0; hy <= y0+6; hy++ {
		for hx := x0; hx <= x0+8; hx++ {
			lv.PaintTile(hx, hy, z, "hull_floor", 0)
			if hx == x0 || hx == x0+8 || hy == y0 || hy == y0+6 {
				lv.SetMiddle(hx, hy, z, "hull_wall", 0)
			}
		}
	}
	standAt(t, lv, helmBlueprint, x0+4, y0+3, z, ms.colonyName())
	if p := checkYard(lv, yd).problems(); len(p) != 0 {
		t.Fatalf("the hull on the gantry: %v", p)
	}
	sh, why := wm.launchYard(ms, yd.ID)
	if why != "" {
		t.Fatalf("launch from the gantry: %s", why)
	}
	if sh.orbitID != id || sh.rec.LocationID != id {
		t.Errorf("the ship is at %q (%q), not beside the station %s", sh.orbitID, sh.rec.LocationID, id)
	}
	dl := sh.level()
	hx, hy, _, _ := entityXYZ(helmsOn(dl)[0])
	for dy := -2; dy <= 2; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if p := dl.GetTilePtr(hx+dx, hy+dy, ship.HullDeck); world.IsSpaceTile(p) {
				t.Fatalf("vacuum aboard at %d,%d: %s", hx+dx, hy+dy, tileKey(p))
			}
		}
	}
	for py := yd.Y; py < yd.Y+yd.H; py++ {
		for px := yd.X; px < yd.X+yd.W; px++ {
			if p := lv.GetTilePtr(px, py, z); !world.IsYardFloor(p) || !world.IsSpaceTile(p) {
				t.Fatalf("the gantry's plate at %d,%d after the launch: %s", px, py, tileKey(p))
			}
		}
	}
	loaded := reloadCampaign(t, wm)
	site := loaded.loaded[id]
	if site == nil {
		var err error
		if site, err = loaded.ViewLocation(id); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.ContainsFunc(site.level.Yards, func(o world.Yard) bool { return o.ID == yd.ID && o.Gantry }) {
		t.Errorf("the gantry after a load: %+v", site.level.Yards)
	}
}

// The gantry's hatch is cut by a colonist from inside the station (the
// wall gone, an airlock in its place) and the plate beyond it laid by a
// Labourer suited from a rack: the builders' way out, and suited work.
func TestShipyardGantryHatchAndPlateByColonists(t *testing.T) {
	w, ms, _ := stationYardScene(t)
	lv, st := ms.level, ms.MainSettlement
	z := st.CenterZ
	// The station's dead doors forced, as its colony would: the way to the
	// hull's walls open.
	for _, list := range [][]*ecs.Entity{append([]*ecs.Entity(nil), lv.Entities...), append([]*ecs.Entity(nil), lv.StaticEntities...)} {
		for _, e := range list {
			if derelict.IsDeadDoor(e) {
				dx, dy, dz, _ := entityXYZ(e)
				derelict.ForceDoor(lv, dx, dy, dz, ms.colonyName())
			}
		}
	}
	var x, y int
	var sp yardSpot
	// A spot whose hatch the builders can walk to from the deck behind it:
	// tiles there from which a colonist reaches the tile behind the hatch.
	var free [][2]int
	found := false
	for oy := 0; oy+10 <= lv.GetHeight() && !found; oy++ {
		for ox := 0; ox+14 <= lv.GetWidth() && !found; ox++ {
			s := yardSpotAt(lv, ox, oy, z, 14, 10)
			if s.why != "" || !s.gantry || s.hatch == nil {
				continue
			}
			ix, iy := s.hatch[0]+(s.hatch[0]-clampI(s.hatch[0], ox, ox+13)), s.hatch[1]+(s.hatch[1]-clampI(s.hatch[1], oy, oy+9))
			var good [][2]int
			for _, f := range freeTilesNear(lv, ix, iy, z, 8) {
				moveTo(lv, w.colony[0], f[0], f[1], z)
				if walkTo(lv, w.colony[0], ix, iy, z) {
					good = append(good, f)
				}
			}
			if len(good) >= 3 {
				x, y, sp, free, found = ox, oy, s, good, true
			}
		}
	}
	if !found {
		t.Skip("no gantry spot needing a hatch the colony can walk to on this station")
	}
	ms.camera.Z = z
	if why := ms.layYard("shipyard_small", x, y); why != "" {
		t.Fatal(why)
	}
	yd := lv.Yards[len(lv.Yards)-1]
	hx, hy := sp.hatch[0], sp.hatch[1]
	px, py := clampI(hx, yd.X, yd.X+yd.W-1), clampI(hy, yd.Y, yd.Y+yd.H-1) // the plate beyond the hatch
	for _, tk := range append(st.Tasks.GetTasks()[:0:0], st.Tasks.GetTasks()...) {
		if br, ok := tk.Data.(task_requests.BuildRequest); ok && br.Type == world.YardFloor && (br.X != px || br.Y != py) {
			tk.Complete()
			st.Tasks.RemoveTask(tk)
		}
	}
	// What the work needs, behind the hatch: materials and a rack of suits.
	// The colony moved to the deck behind the hatch (its people, its stores
	// and its centre): a station's colony may have landed in a shelter
	// walled off from that part of the hull.
	ix, iy := hx+(hx-px), hy+(hy-py)
	st.CenterX, st.CenterY = free[0][0], free[0][1]
	for i, e := range w.colony {
		moveTo(lv, e, free[i][0], free[i][1], z)
	}
	for _, e := range w.colony {
		if !walkTo(lv, e, ix, iy, z) {
			t.Fatalf("the colony behind the hatch cannot walk to it at %d,%d", ix, iy)
		}
	}
	// What the work needs: the materials in the builders' bags, a rack of
	// suits at the far end of the corridor.
	for _, e := range w.colony {
		inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		for bp, n := range map[string]int{"metal": 5, "crystal": 2, "stone": 2} {
			it := standAt(t, lv, bp, 0, 0, 0, "")
			lv.RemoveEntity(it)
			it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = n
			inv.Bag = append(inv.Bag, it)
		}
	}
	rack := standAt(t, lv, suitRackBlueprint, free[len(free)-1][0], free[len(free)-1][1], z, ms.colonyName())
	addToStorage(rack.GetComponent(components.Storage).(*components.StorageComponent), workerai.SuitBlueprint, 1)
	addToStorage(rack.GetComponent(components.Storage).(*components.StorageComponent), workerai.SuitBlueprint, 1)
	for _, e := range w.colony {
		stripVacuumGear(e) // suited from the rack, not their own gear
	}
	setHour(w.wm, 9)
	laid := func() bool { return world.IsYardFloor(lv.GetTilePtr(px, py, z)) }
	suited := false
	for tick := 0; tick < 12000 && !laid(); tick++ {
		stepLevel(ms, 1, nil)
		suited = suited || workerai.SuitsWorn(lv, ms.colonyName()) > 0
	}
	if !doorAt(lv, hx, hy, z) || !lv.GetTilePtr(hx, hy, z).Middle.IsEmpty() {
		t.Fatalf("the hatch at %d,%d is not cut: %s", hx, hy, tileKey(lv.GetTilePtr(hx, hy, z)))
	}
	if !laid() {
		t.Fatalf("the plate beyond the hatch at %d,%d is not laid", px, py)
	}
	if !world.IsSpaceTile(lv.GetTilePtr(px, py, z)) {
		t.Error("the laid plate is not in vacuum")
	}
	if !suited {
		t.Error("the plate in vacuum was laid by nobody in a suit")
	}
}

// walkTo reports whether e can walk to (x, y, z) on level: a path there
// whose every step is a floor with no solid thing standing on it but a
// door (a station's dead door blocks).
func walkTo(lv *world.Level, e *ecs.Entity, x, y, z int) bool {
	ex, ey, ez, _ := entityXYZ(e)
	from, to := lv.GetTilePtr(ex, ey, ez), lv.GetTilePtr(x, y, z)
	if from == nil || to == nil || !standable(lv, x, y, z) {
		return false
	}
	fspath.ResetFrameCounter() // a test's many asks are no frame's
	steps := fspath.GetPossiblePathForEntity(lv, e, from, to, nil)
	if len(steps) == 0 {
		return false
	}
	for _, id := range steps[1:] {
		sx, sy, sz := lv.Level.GetTilePtrIndex(id).Coords()
		if doorAt(lv, sx, sy, sz) {
			if b := lv.GetSolidEntityAt(sx, sy, sz); b != nil && derelict.IsDeadDoor(b) {
				return false
			}
			continue
		}
		if !lv.IsWalkable(sx, sy, sz) || lv.GetSolidEntityAt(sx, sy, sz) != nil {
			return false
		}
	}
	x1, y1, z1 := lv.Level.GetTilePtrIndex(steps[len(steps)-1]).Coords()
	return x1 == x && y1 == y && z1 == z
}

// freeTilesNear is up to n free floor tiles round (x, y, z), nearest
// first: standable, nothing built or standing there.
func freeTilesNear(lv *world.Level, x, y, z, n int) [][2]int {
	var out [][2]int
	for r := 1; r <= 6 && len(out) < n; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				fx, fy := x+dx, y+dy
				if max(absI(dx), absI(dy)) == r && len(out) < n && standable(lv, fx, fy, z) && !builtOn(lv, fx, fy, z) && lv.GetSolidEntityAt(fx, fy, z) == nil {
					out = append(out, [2]int{fx, fy})
				}
			}
		}
	}
	return out
}

// clampI is v held between lo and hi.
func clampI(v, lo, hi int) int { return min(max(v, lo), hi) }

// The yard floor tile has a variant for every plate a gantry can ask for:
// a gantry's plates are the ground yard's eleven, drawn as an open truss.
func TestGantryPlateVariantsExist(t *testing.T) {
	def := world.TileDefinitions[world.TileNameToIndex[world.YardFloor]]
	have := map[int]bool{}
	for _, v := range def.Variants {
		have[v.Variant] = true
	}
	for _, yd := range []world.Yard{{W: 14, H: 10}, {W: 14, H: 10, Gantry: true}} {
		for y := 0; y < yd.H; y++ {
			for x := 0; x < yd.W; x++ {
				if v := yd.FloorVariant(x, y); !have[v] {
					t.Fatalf("gantry %v: the plate at %d,%d asks for variant %d, which %s lacks", yd.Gantry, x, y, v, world.YardFloor)
				}
			}
		}
	}
}
