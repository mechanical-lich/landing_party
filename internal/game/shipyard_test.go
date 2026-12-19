package game

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// Building a ship on a shipyard (getting_a_ship_plan.md, section 5 and
// stage 4): the hull on a yard, the criteria for a ship, the launch.

// The closed-hull check: a box of walls is closed; a wall tile missing
// opens it; a door or a window in the wall closes it as a wall does; walls
// on the yard's edge close it, a floor on the edge does not.
func TestShipyardHullClosed(t *testing.T) {
	_, ms, yd, _ := yardScene(t)
	lv, z := ms.level, yd.Z
	x0, y0 := yd.X+2, yd.Y+1
	x1, y1 := x0+8, y0+6
	cases := []struct {
		name   string
		build  func()
		open   int
		inside int
	}{
		{"closed", func() { stampBox(lv, x0, y0, x1, y1, z) }, 0, 7 * 5},
		{"open", func() {
			stampBox(lv, x0, y0, x1, y1, z)
			lv.ClearMiddle(x1, y0+3, z)
		}, 1, 7*5 + 1}, // the gap is a floor now, open to the yard
		{"doored", func() {
			stampBox(lv, x0, y0, x1, y1, z)
			lv.ClearMiddle(x0+4, y1, z)
			standAt(t, lv, "airlock", x0+4, y1, z, "")
		}, 0, 7 * 5},
		{"windowed", func() {
			stampBox(lv, x0, y0, x1, y1, z)
			lv.SetMiddle(x0+4, y0, z, "hull_window", 0)
		}, 0, 7 * 5},
		{"walls on the edge", func() { stampBox(lv, yd.X, yd.Y, yd.X+8, yd.Y+6, z) }, 0, 7 * 5},
		{"floor on the edge", func() {
			stampBox(lv, yd.X, yd.Y+1, yd.X+8, yd.Y+7, z)
			lv.ClearMiddle(yd.X, yd.Y+4, z) // the wall on the yard's west edge a floor
		}, 1, 7*5 + 1},
		{"a bare plate inside", func() {
			stampBox(lv, x0, y0, x1, y1, z)
			lv.SetFloor(x0+3, y0+3, z, world.YardFloor, 0) // a plate never covered
		}, 4, 7*5 - 1},
	}
	for _, tc := range cases {
		bareYard(lv, yd)
		tc.build()
		r := checkYard(lv, yd)
		if len(r.Open) != tc.open || r.Inside != tc.inside {
			t.Errorf("%s: open at %v (%d, want %d), %d inside (want %d)", tc.name, r.Open, len(r.Open), tc.open, r.Inside, tc.inside)
		}
	}
}

// Each criterion failing alone says so alone: the yard unfinished, the
// hull open, no helm, too small. A closed hull with a helm, large enough,
// on a finished yard has none.
func TestShipyardCriteriaEachAlone(t *testing.T) {
	_, ms, yd, ground := yardScene(t)
	lv, z := ms.level, yd.Z
	x0, y0 := yd.X+2, yd.Y+1
	ship9x7 := func() { stampBox(lv, x0, y0, x0+8, y0+6, z) }
	helm := func() { standAt(t, lv, helmBlueprint, x0+4, y0+3, z, "") }
	cases := []struct {
		name  string
		build func()
		want  string // the one problem ("" none)
	}{
		{"a ship", func() { ship9x7(); helm() }, ""},
		{"no helm", ship9x7, "The hull has no helm."},
		{"open", func() { ship9x7(); helm(); lv.ClearMiddle(x0+8, y0+3, z) }, fmt.Sprintf("The hull is open at 1 tiles: %d,%d.", x0+8, y0+3)},
		{"too small", func() {
			stampBox(lv, x0, y0, x0+4, y0+4, z) // 3 by 3 inside
			standAt(t, lv, helmBlueprint, x0+2, y0+2, z, "")
		}, fmt.Sprintf("The hull is too small: 9 floor tiles inside, a ship needs %d.", ship.Shipyard().LeastSize)},
		{"unfinished", func() {
			ship9x7()
			helm()
			p := lv.GetTilePtr(yd.X+yd.W-1, yd.Y+yd.H-1, z)
			p.Floor = ground.Floor // a plate not laid yet
		}, "The yard is not finished: 1 plates to lay."},
	}
	for _, tc := range cases {
		bareYard(lv, yd)
		tc.build()
		p := checkYard(lv, yd).problems()
		switch {
		case tc.want == "" && len(p) != 0:
			t.Errorf("%s: %v", tc.name, p)
		case tc.want != "" && (len(p) != 1 || !strings.HasPrefix(p[0], tc.want)):
			t.Errorf("%s: %v, want one: %q", tc.name, p, tc.want)
		}
	}
	if ship.Shipyard().LeastSize <= 9 {
		t.Fatalf("the least size %d lets a 3 by 3 hull go", ship.Shipyard().LeastSize)
	}
}

// tileKey is what a tile is, for comparing a level's tiles before and
// after.
func tileKey(t *world.Tile) string {
	if t == nil {
		return "nil"
	}
	return fmt.Sprintf("%d/%d:%d/%d", t.Floor.Type, t.Floor.Variant, t.Middle.Type, t.Middle.Variant)
}

// The launch: the hull's tiles, its fixtures, what lies on it, its rooms
// and the colony's people on it move to the new ship's deck, of the
// standard size, the hull centred; a stranger on it and the colony's people
// on bare plates stay; the yard is left bare; nothing off the yard moves.
// The ship is the player's for every reader, before and after a load.
func TestShipyardLaunchMovesTheHull(t *testing.T) {
	w, ms, yd, _ := yardScene(t)
	wm, lv, z := w.wm, ms.level, yd.Z
	colony := ms.colonyName()
	x0, y0 := yd.X+2, yd.Y+1
	x1, y1 := x0+8, y0+6
	stampBox(lv, x0, y0, x1, y1, z)
	lv.ClearMiddle(x0+4, y1, z)
	door := standAt(t, lv, "airlock", x0+4, y1, z, colony)
	lv.SetMiddle(x0+4, y0, z, "hull_window", 0)
	helm := standAt(t, lv, helmBlueprint, x0+4, y0+3, z, colony)
	locker := standAt(t, lv, "storage_locker", x0+1, y0+1, z, colony)
	addToStorage(locker.GetComponent(components.Storage).(*components.StorageComponent), "metal", 7)
	item := standAt(t, lv, "metal", x0+6, y0+4, z, "")
	lv.AddRoom(x0+1, y0+1, z, 7, 5, "Bridge")
	inside, outside := w.colony[0], w.colony[1]
	moveTo(lv, inside, x0+2, y0+4, z)
	moveTo(lv, outside, yd.X+yd.W-1, yd.Y+yd.H-1, z) // a bare plate
	critter := standAt(t, lv, "critter", x0+6, y0+2, z, "")
	off := standAt(t, lv, "storage_locker", yd.X+yd.W+2, yd.Y, z, colony)
	walls := 0
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if p := lv.GetTilePtr(x, y, z); !p.Middle.IsEmpty() {
				walls++
			}
		}
	}
	// The tiles round the yard, which must not change.
	around := map[[3]int]string{}
	for y := yd.Y - 6; y < yd.Y+yd.H+6; y++ {
		for x := yd.X - 6; x < yd.X+yd.W+6; x++ {
			if !yd.In(x, y, z) {
				around[[3]int{x, y, z}] = tileKey(lv.GetTilePtr(x, y, z))
			}
		}
	}
	// An order on the hull, which goes with the launch.
	orderBuild(ms.MainSettlement, lv, "hull_wall", x0+2, y0+2, z)

	sh, why := wm.launchYard(ms, yd.ID)
	if why != "" || sh == nil {
		t.Fatalf("launch: %s", why)
	}
	dl := sh.level()
	if dl.GetWidth() != ship.LevelWidth || dl.GetHeight() != ship.LevelHeight || dl.GetDepth() != ship.LevelDepth {
		t.Fatalf("the deck is %dx%dx%d", dl.GetWidth(), dl.GetHeight(), dl.GetDepth())
	}
	hx, hy, hz, _ := entityXYZ(helm)
	dx, dy := hx-(x0+4), hy-(y0+3)
	if hz != ship.HullDeck || absI((x0+x1)/2+dx-ship.LevelWidth/2) > 1 || absI((y0+y1)/2+dy-ship.LevelHeight/2) > 1 {
		t.Errorf("the hull is not centred: offset %d,%d deck %d", dx, dy, hz)
	}
	moved := 0
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			p := dl.GetTilePtr(x+dx, y+dy, hz)
			if !p.Middle.IsEmpty() {
				moved++
			}
			if p.Floor.IsEmpty() || world.TileDefinitions[p.Floor.Type].Name != "hull_floor" {
				t.Errorf("deck %d,%d: floor %s", x+dx, y+dy, tileKey(p))
			}
		}
	}
	if moved != walls || world.TileDefinitions[dl.GetTilePtr(x0+4+dx, y0+dy, hz).Middle.Type].Name != "hull_window" {
		t.Errorf("%d walls on the deck, %d on the yard; window %s", moved, walls, tileKey(dl.GetTilePtr(x0+4+dx, y0+dy, hz)))
	}
	on := func(e *ecs.Entity, level *world.Level, x, y int) bool {
		ex, ey, ez, ok := entityXYZ(e)
		return ok && ex == x && ey == y && ez == hz && (slices.Contains(level.Entities, e) || slices.Contains(level.StaticEntities, e))
	}
	for name, e := range map[string]*ecs.Entity{"the door": door, "the locker": locker, "the item": item, "the person": inside} {
		if !slices.Contains(dl.Entities, e) && !slices.Contains(dl.StaticEntities, e) {
			t.Errorf("%s did not go with the hull", name)
		}
	}
	if !on(door, dl, x0+4+dx, y1+dy) || !on(locker, dl, x0+1+dx, y0+1+dy) || !on(item, dl, x0+6+dx, y0+4+dy) || !on(inside, dl, x0+2+dx, y0+4+dy) {
		t.Error("what went with the hull is not where it stood on it")
	}
	if n := countInStorage(locker, "metal"); n != 7 {
		t.Errorf("the locker holds %d metal, want 7", n)
	}
	if ow := locker.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy; ow != sh.name() || components.BuiltBy(helm) != sh.name() {
		t.Errorf("the hold is %q's, the helm built by %q, want the ship's %q", ow, components.BuiltBy(helm), sh.name())
	}
	if !components.IsColonyWorker(inside, sh.name()) || len(sh.colonists()) != 1 {
		t.Errorf("the person aboard is not the ship's crew (%d aboard)", len(sh.colonists()))
	}
	if !slices.Contains(lv.Entities, outside) || !components.IsColonyWorker(outside, colony) {
		t.Error("the person on a bare plate left the colony")
	}
	if cx, cy, _, _ := entityXYZ(critter); !slices.Contains(lv.Entities, critter) || cx != x0+6 || cy != y0+2 {
		t.Error("the critter on the hull went with it")
	}
	if !slices.Contains(lv.StaticEntities, off) && !slices.Contains(lv.Entities, off) {
		t.Error("the locker off the yard moved")
	}
	if len(dl.Rooms) != 1 || dl.Rooms[0] != (world.Room{X: x0 + 1 + dx, Y: y0 + 1 + dy, Z: hz, W: 7, H: 5, Name: "Bridge"}) ||
		slices.ContainsFunc(lv.Rooms, func(r world.Room) bool { return r.X == x0+1 && r.Y == y0+1 && r.Z == z }) {
		t.Errorf("the room: deck %v", dl.Rooms)
	}
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			p := lv.GetTilePtr(x, y, z)
			if !world.IsYardFloor(p) || p.Floor.Variant != yd.FloorVariant(x, y) || !p.Middle.IsEmpty() {
				t.Fatalf("the yard at %d,%d is not bare: %s", x, y, tileKey(p))
			}
		}
	}
	for at, k := range around {
		if got := tileKey(lv.GetTilePtr(at[0], at[1], at[2])); got != k {
			t.Fatalf("off the yard %v changed: %s to %s", at, k, got)
		}
	}
	for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
		if br, ok := tk.Data.(task_requests.BuildRequest); ok && br.Type == "hull_wall" {
			t.Error("the hull's order is still on the colony's queue")
		}
	}
	hx0, hy0, _ := sh.hull().Center()
	if !insideTile(dl, hx0, hy0, hz) || sh.hull().Name != yardDisplayName {
		t.Errorf("the hull's middle %d,%d; its name %q", hx0, hy0, sh.hull().Name)
	}
	if r := checkYard(lv, yd); r.Pieces != 0 || r.Unlaid != 0 {
		t.Errorf("the yard after: %+v", r)
	}

	// The player's, for every reader.
	check := func(wm *WorldManager, when string) {
		t.Helper()
		lc := wm.Campaign
		launched := wm.shipByID(sh.rec.ID)
		if launched == nil || len(wm.ships) != 2 || !wm.manyShips() {
			t.Fatalf("%s: the game holds %d ships", when, len(wm.ships))
		}
		if rec := lc.ShipByID(sh.rec.ID); rec.Owner != campaign.OwnerPlayer || rec.Make != yardBuiltMake || rec.LocationID != w.a || rec.Fleet != nil || rec.Title == "" {
			t.Errorf("%s: the record %+v", when, rec)
		}
		if launched.orbitID != w.a {
			t.Errorf("%s: in orbit of %q, want %s", when, launched.orbitID, w.a)
		}
		if len(lc.ShipsOf(campaign.OwnerPlayer)) != 2 || !lc.ShipAt(campaign.OwnerPlayer, w.a) {
			t.Errorf("%s: the campaign's ships of the player's", when)
		}
		if ps, ok := vmPlayerShips(wm).([]any); !ok || len(ps) != 2 || ps[1].(map[string]any)["deck"] != "100x100x4" {
			t.Errorf("%s: the vmtest's ships %v", when, vmPlayerShips(wm))
		}
		d := NewDashboardState(lc, wm)
		d.selectTabByID("ships")
		if sp, ok := d.tabs[d.active].panel.(*shipsPanel); !ok || len(sp.ids) != 2 || sp.ids[1] != sh.rec.ID {
			t.Errorf("%s: the Ships tab lists %v", when, sp.ids)
		}
		for _, r := range newColoniesPanel(lc, wm).rows {
			if r.ID == w.a && !r.ShipHere {
				t.Errorf("%s: the colony is listed with no ship of the player's over it", when)
			}
		}
		labels := ""
		for _, s := range newGlobalInventoryData(wm).collectSites() {
			labels += s.label + "|"
		}
		if !strings.Contains(labels, launched.name()+" Hold") {
			t.Errorf("%s: the inventory's rows %s", when, labels)
		}
		if err := wm.ViewShip(sh.rec.ID); err != nil {
			t.Fatal(err)
		}
		p := NewDashboardState(lc, wm).starMapPanel()
		p.refreshCrew()
		if len(p.shipEnts) != len(launched.colonists()) || len(launched.colonists()) != 1 {
			t.Errorf("%s: the Star Map lists %d aboard, the ship has %d", when, len(p.shipEnts), len(launched.colonists()))
		}
		if len(helmsOn(launched.level())) != 1 {
			t.Errorf("%s: %d helms aboard", when, len(helmsOn(launched.level())))
		}
	}
	check(wm, "in play")
	loaded := reloadCampaign(t, wm)
	check(loaded, "after a load")
	site := loaded.loaded[w.a]
	if site == nil {
		var err error
		if site, err = loaded.ViewLocation(w.a); err != nil {
			t.Fatal(err)
		}
	}
	if len(site.level.Yards) != 1 || site.level.Yards[0] != yd {
		t.Errorf("the yard after a load: %v", site.level.Yards)
	}
}

// countInStorage is how many of bp a container holds.
func countInStorage(e *ecs.Entity, bp string) int {
	n := 0
	for _, it := range e.GetComponent(components.Storage).(*components.StorageComponent).Items {
		if it.Blueprint == bp {
			n++
			if mc, ok := it.GetComponent(components.Material).(*components.MaterialComponent); ok {
				n += mc.Quantity - 1
			}
		}
	}
	return n
}

// A yard is saved with its site: half laid (its plates still ordered), and
// with a hull on it, as it was.
func TestShipyardSaveRoundTrip(t *testing.T) {
	w, ms, yd, ground := yardScene(t)
	lv, z := ms.level, yd.Z
	// Half laid: the plates of its lower half taken up again and ordered.
	for y := yd.Y + yd.H/2; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			lv.GetTilePtr(x, y, z).Floor = ground.Floor
			orderBuild(ms.MainSettlement, lv, world.YardFloor, x, y, z)
		}
	}
	plates := func(ms *MainState) int {
		n := 0
		for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
			if br, ok := tk.Data.(task_requests.BuildRequest); ok && br.Type == world.YardFloor && yd.In(br.X, br.Y, br.Z) {
				n++
			}
		}
		return n
	}
	reload := func(wm *WorldManager) (*WorldManager, *MainState) {
		t.Helper()
		loaded := reloadCampaign(t, wm)
		site := loaded.loaded[w.a]
		if site == nil {
			var err error
			if site, err = loaded.ViewLocation(w.a); err != nil {
				t.Fatal(err)
			}
		}
		if len(site.level.Yards) != 1 || site.level.Yards[0] != yd {
			t.Fatalf("the yard after a load: %v", site.level.Yards)
		}
		return loaded, site
	}
	before := checkYard(lv, yd)
	wantPlates := plates(ms)
	if before.Unlaid != yd.W*(yd.H-yd.H/2) || wantPlates != before.Unlaid {
		t.Fatalf("half laid: %d unlaid, %d ordered", before.Unlaid, wantPlates)
	}
	wm, site := reload(w.wm)
	if r := checkYard(site.level, yd); r.Unlaid != before.Unlaid || plates(site) != wantPlates {
		t.Errorf("half laid after a load: %d unlaid, %d ordered", r.Unlaid, plates(site))
	}
	// A hull on it.
	layPlates(site.level, yd)
	stampBox(site.level, yd.X+2, yd.Y+1, yd.X+10, yd.Y+7, z)
	standAt(t, site.level, helmBlueprint, yd.X+6, yd.Y+4, z, site.colonyName())
	before = checkYard(site.level, yd)
	_, site = reload(wm)
	after := checkYard(site.level, yd)
	if fmt.Sprint(before) != fmt.Sprint(after) || len(after.problems()) != 0 {
		t.Errorf("the hull after a load: %+v, before %+v", after, before)
	}
}

// A colonist lays the yard's plates as any floor, each by its place in the
// yard; a welding arm doubles the work on the yard near it, and does
// nothing off the yard or out of its reach.
func TestShipyardBuiltByAColonist(t *testing.T) {
	w, ms, yd, ground := yardScene(t)
	lv, z := ms.level, yd.Z
	setHour(w.wm, 9)
	// Three plates to lay, the stone for them in a locker by the yard.
	for _, x := range []int{yd.X, yd.X + 1, yd.X + 2} {
		lv.GetTilePtr(x, yd.Y, z).Floor = ground.Floor
		orderBuild(ms.MainSettlement, lv, world.YardFloor, x, yd.Y, z)
	}
	locker := standAt(t, lv, "storage_locker", yd.X-2, yd.Y-2, z, ms.colonyName())
	addToStorage(locker.GetComponent(components.Storage).(*components.StorageComponent), "stone", 10)
	laid := func() int {
		n := 0
		for _, x := range []int{yd.X, yd.X + 1, yd.X + 2} {
			if world.IsYardFloor(lv.GetTilePtr(x, yd.Y, z)) {
				n++
			}
		}
		return n
	}
	for tick := 0; tick < 4000 && laid() < 3; tick++ {
		stepLevel(ms, 1, nil)
	}
	if laid() != 3 {
		t.Fatalf("%d of 3 plates laid", laid())
	}
	for _, x := range []int{yd.X, yd.X + 1, yd.X + 2} {
		if p := lv.GetTilePtr(x, yd.Y, z); p.Floor.Variant != yd.FloorVariant(x, yd.Y) {
			t.Errorf("the plate at %d,%d: variant %d, want %d", x, yd.Y, p.Floor.Variant, yd.FloorVariant(x, yd.Y))
		}
	}
	reach := ship.Shipyard().ArmReach
	if weldingSpeed(lv, yd.X+1, yd.Y+1, z) != 0 {
		t.Error("work goes faster with no welding arm")
	}
	standAt(t, lv, weldingArmBlueprint, yd.X-1, yd.Y, z, ms.colonyName())
	if got := weldingSpeed(lv, yd.X+1, yd.Y+1, z); got != ship.Shipyard().ArmSpeed || got <= 1 {
		t.Errorf("by the arm: %v", got)
	}
	if weldingSpeed(lv, yd.X+reach, yd.Y+reach+1, z) != 0 || weldingSpeed(lv, yd.X-2, yd.Y-2, z) != 0 {
		t.Error("the arm speeds work out of its reach or off the yard")
	}
}

// The console is the yard's within its reach, and reads its hull: what
// keeps it from launching, or that it may.
func TestShipyardConsoleReadout(t *testing.T) {
	_, ms, yd, _ := yardScene(t)
	lv, z := ms.level, yd.Z
	console := standAt(t, lv, yardConsoleBlueprint, yd.X, yd.Y+yd.H, z, ms.colonyName())
	far := standAt(t, lv, yardConsoleBlueprint, yd.X, yd.Y+yd.H+ship.Shipyard().ConsoleReach+1, z, ms.colonyName())
	if yardOfConsole(lv, console) == nil || yardOfConsole(lv, far) != nil {
		t.Fatal("which console serves the yard")
	}
	got := strings.Join(yardReadout(lv, console), "\n")
	if !strings.Contains(got, "There is no hull on the yard.") || !strings.Contains(got, "Not a ship yet") {
		t.Errorf("bare yard: %s", got)
	}
	stampBox(lv, yd.X+2, yd.Y+1, yd.X+10, yd.Y+7, z)
	standAt(t, lv, helmBlueprint, yd.X+6, yd.Y+4, z, ms.colonyName())
	if got := strings.Join(yardReadout(lv, console), "\n"); !strings.Contains(got, "Ready to launch") {
		t.Errorf("a ship: %s", got)
	}
	if why := ms.launchFromConsole(far); why == "" {
		t.Error("a console serving no yard launched")
	}
	if why := ms.launchFromConsole(console); why != "" {
		t.Errorf("launch: %s", why)
	}
}

// A yard is laid out only on clear ground: not over another yard, a
// structure or off the level; laid, its plates are ordered.
func TestShipyardLaidOnClearGround(t *testing.T) {
	_, ms, yd, _ := yardScene(t)
	lv, z := ms.level, yd.Z
	if why := yardClearWhy(lv, yd.X+3, yd.Y+3, z, 14, 10); why == "" {
		t.Error("a yard over another")
	}
	if why := yardClearWhy(lv, lv.GetWidth()-5, yd.Y, z, 14, 10); why == "" {
		t.Error("a yard off the level")
	}
	x := yd.X + yd.W + 4
	standAt(t, lv, "storage_locker", x+3, yd.Y+3, z, "")
	if why := yardClearWhy(lv, x, yd.Y, z, 14, 10); why == "" && lv.GetTilePtr(x+3, yd.Y+3, z) != nil {
		t.Error("a yard over a locker")
	}
	before := len(ms.MainSettlement.Tasks.GetTasks())
	for dy := -40; dy <= 40; dy += 2 {
		for dx := -40; dx <= 40; dx += 2 {
			if yardClearWhy(lv, yd.X+dx, yd.Y+dy, z, 14, 10) != "" {
				continue
			}
			if why := ms.layYard("shipyard_small", yd.X+dx, yd.Y+dy); why != "" {
				t.Fatal(why)
			}
			if n := len(ms.MainSettlement.Tasks.GetTasks()) - before; n != 14*10 || len(lv.Yards) != 2 || lv.Yards[1].ID != 2 {
				t.Errorf("laid: %d plates ordered, %d yards", n, len(lv.Yards))
			}
			return
		}
	}
	t.Skip("no second clear spot")
}

// With no ship left (the ships plan's decision 7, which nothing in play
// reaches today: the test drops the run's only ship), a colony launches
// one and it is the ship in view, before and after a load.
func TestShipyardLaunchWithNoShipLeft(t *testing.T) {
	w, ms, yd, _ := yardScene(t)
	wm, c, lv, z := w.wm, w.c, ms.level, yd.Z
	gone := soleShip(wm)
	wm.ships, wm.view.ship = nil, ""
	c.Ships = slices.DeleteFunc(c.Ships, func(s *campaign.Ship) bool { return s == gone.rec })
	stampBox(lv, yd.X+2, yd.Y+1, yd.X+10, yd.Y+7, z)
	standAt(t, lv, helmBlueprint, yd.X+6, yd.Y+4, z, ms.colonyName())
	moveTo(lv, w.colony[0], yd.X+4, yd.Y+3, z)
	sh, why := wm.launchYard(ms, yd.ID)
	if why != "" {
		t.Fatalf("launch: %s", why)
	}
	if wm.viewedShip() != sh || len(wm.ships) != 1 || len(c.ShipsOf(campaign.OwnerPlayer)) != 1 {
		t.Fatalf("the launched ship is not the one in view (%d ships)", len(wm.ships))
	}
	if aboard, err := wm.EnterShip(); err != nil || aboard != sh.ms {
		t.Fatalf("aboard: %v", err)
	}
	loaded := reloadCampaign(t, wm)
	if v := loaded.viewedShip(); v == nil || v.rec.ID != sh.rec.ID || len(v.colonists()) != 1 {
		t.Errorf("after a load the ship in view is %v", v)
	}
}

// FTL Drive Construction (the owner, 2026-12-19: "Let's make the FTL
// something we can research how to build, which then unlocks it as
// something we can build for new ships"): before the research the drive is
// locked and a click orders nothing; after it a click on the yard orders
// one, which places the run's own FTL drive blueprint. No director ever
// researches it.
func TestShipyardFTLDriveNeedsResearch(t *testing.T) {
	_, ms, yd, _ := yardScene(t)
	const kind = "ftl_drive_build"
	b := construction.GetBuildable(kind)
	if b.Type != driveBlueprint || !b.IsEntity || b.RequiredTech != "ftl_drive_construction" || !b.YardPiece || !b.ShipOnly {
		t.Fatalf("the drive's entry: %+v", b)
	}
	if tech, ok := research.GetTech(b.RequiredTech); !ok || !tech.ManualOnly || tech.RequiresTech == "" {
		t.Fatalf("the research: %+v", tech)
	}
	orders := func() int {
		n := 0
		for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
			if br, ok := tk.Data.(task_requests.BuildRequest); ok && br.Type == kind {
				n++
			}
		}
		return n
	}
	ms.camera.Z = yd.Z
	ms.buildMode = kind
	x, y := yd.X+5, yd.Y+5
	if !ms.techLocked(kind) || ms.canPlaceBuild(kind, x, y) {
		t.Error("the drive is open before its research")
	}
	ms.addBuildTask(x, y)
	if orders() != 0 {
		t.Fatal("a drive ordered before its research")
	}
	ms.unlockTech(b.RequiredTech)
	if ms.techLocked(kind) || !ms.canPlaceBuild(kind, x, y) {
		t.Error("the drive is locked after its research")
	}
	if ms.canPlaceBuild(kind, yd.X-3, yd.Y-3) {
		t.Error("a drive off the yard, on a site")
	}
	ms.addBuildTask(x, y)
	if orders() != 1 {
		t.Fatalf("%d drives ordered after the research", orders())
	}
}

// A ship launched from a shipyard cannot jump by FTL until an FTL drive is
// built aboard (a broken one does not count); regular speed is not refused.
// The run's own ship keeps its drive; a claimed rival's hull is not held to
// it. The same after a load.
func TestShipyardShipNeedsADriveToHop(t *testing.T) {
	w, ms, yd, _ := yardScene(t)
	wm, lv, z := w.wm, ms.level, yd.Z
	stampBox(lv, yd.X+2, yd.Y+1, yd.X+10, yd.Y+7, z)
	standAt(t, lv, helmBlueprint, yd.X+6, yd.Y+4, z, ms.colonyName())
	sh, why := wm.launchYard(ms, yd.ID)
	if why != "" {
		t.Fatal(why)
	}
	first := wm.ships[0]
	if r := ftlRefuses(first, campaign.ModeFTL); r != "" || first.drive() == nil {
		t.Fatalf("the run's own ship: %q", r)
	}
	if r := ftlRefuses(sh, campaign.ModeFTL); r != noDriveReason {
		t.Errorf("no drive aboard: %q", r)
	}
	if r := ftlRefuses(sh, campaign.ModeRegular); r != "" {
		t.Errorf("regular speed refused: %q", r)
	}
	if err := wm.beginJourney(sh, w.b, campaign.ModeFTL); err == nil || err.Error() != noDriveReason {
		t.Errorf("an FTL journey with no drive: %v", err)
	}
	if err := wm.beginJourney(sh, w.b, campaign.ModeRegular); err != nil && err.Error() == noDriveReason {
		t.Error("a regular journey refused for want of a drive")
	}
	hx, hy, hz := sh.hull().Center()
	broken := standAt(t, sh.level(), driveDownBlueprint, hx+1, hy, hz, sh.name())
	if ftlRefuses(sh, campaign.ModeFTL) != noDriveReason {
		t.Error("a broken drive lets it jump")
	}
	sh.level().RemoveEntity(broken)
	loaded := reloadCampaign(t, wm)
	if r := ftlRefuses(loaded.shipByID(sh.rec.ID), campaign.ModeFTL); r != noDriveReason {
		t.Errorf("no drive after a load: %q", r)
	}
	standAt(t, sh.level(), driveBlueprint, hx+1, hy, hz, sh.name())
	if r := ftlRefuses(sh, campaign.ModeFTL); r != "" {
		t.Errorf("with a drive aboard: %q", r)
	}
	loaded = reloadCampaign(t, wm)
	if r := ftlRefuses(loaded.shipByID(sh.rec.ID), campaign.ModeFTL); r != "" {
		t.Errorf("with a drive, after a load: %q", r)
	}
	if !sh.rec.NeedsDrive || noDriveAboard(&playerShip{rec: &campaign.Ship{Owner: campaign.OwnerPlayer, Make: "saucer"}}) {
		t.Error("a launched ship not held to a drive, or a claimed rival's hull held to one")
	}
}

// A launched ship's state is a ship's: its build menu has the ship's
// categories and not the shipyard's, before and after a load.
func TestShipyardLaunchedShipHasAShipsMenu(t *testing.T) {
	w, ms, yd, _ := yardScene(t)
	stampBox(ms.level, yd.X+2, yd.Y+1, yd.X+10, yd.Y+7, yd.Z)
	standAt(t, ms.level, helmBlueprint, yd.X+6, yd.Y+4, yd.Z, ms.colonyName())
	sh, why := w.wm.launchYard(ms, yd.ID)
	if why != "" {
		t.Fatal(why)
	}
	check := func(s *MainState, when string) {
		t.Helper()
		ids := map[string]bool{}
		for _, c := range s.guiManager.BuildMenuCategories() {
			ids[c.ID] = true
		}
		if !s.aboardShip() || !ids["ship_engineering"] || ids["shipyard"] {
			t.Errorf("%s: aboard %v, menu %v", when, s.aboardShip(), ids)
		}
	}
	check(sh.ms, "launched")
	loaded := reloadCampaign(t, w.wm)
	check(loaded.shipByID(sh.rec.ID).ms, "after a load")
}
