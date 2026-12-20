package game

import (
	"fmt"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// Hulls of several decks (getting_a_ship_plan.md, decision 23, the owner:
// "Let's support multideck builds"): a hull built on a yard and the decks
// over it is checked and launched whole.

// The yard's column is the standard ship's depth.
func TestShipyardColumnIsTheShipsDepth(t *testing.T) {
	if world.YardDecks != ship.LevelDepth || ship.HullDeck != 0 {
		t.Fatalf("a yard's column is %d decks, a ship %d (its hull on deck %d)", world.YardDecks, ship.LevelDepth, ship.HullDeck)
	}
	_, ms, yd, _ := yardScene(t)
	if top := yd.Top(ms.level.GetDepth()); top < yd.Z+1 {
		t.Fatalf("the site has no deck over the yard (yard on %d of %d)", yd.Z, ms.level.GetDepth())
	}
	if p := ms.level.GetTilePtr(yd.X, yd.Y, yd.Z+1); !p.Floor.IsEmpty() || !p.IsAir() {
		t.Fatalf("over the yard is not open air: %s", tileKey(p))
	}
}

// twoDecks stamps a hull of two decks on yd: a 9 by 7 box on the yard's
// deck and one over it, joined by stairs at the box's (2, 2), and returns
// the box's corner and the stairs' place.
func twoDecks(lv *world.Level, yd world.Yard) (x0, y0, sx, sy int) {
	x0, y0 = yd.X+2, yd.Y+1
	stampBox(lv, x0, y0, x0+8, y0+6, yd.Z)
	stampBox(lv, x0, y0, x0+8, y0+6, yd.Z+1)
	sx, sy = x0+2, y0+2
	lv.SetMiddle(sx, sy, yd.Z, "stairs_up", 0)
	lv.SetMiddle(sx, sy, yd.Z+1, "stairs_down", 0)
	return x0, y0, sx, sy
}

// unstack clears the deck over yd back to open air.
func unstack(lv *world.Level, yd world.Yard) {
	for z := yd.Z + 1; z <= yd.Top(lv.GetDepth()); z++ {
		for y := yd.Y - 2; y < yd.Y+yd.H+2; y++ {
			for x := yd.X - 2; x < yd.X+yd.W+2; x++ {
				lv.ClearFloor(x, y, z)
				lv.SetMiddle(x, y, z, "air", 0)
			}
		}
	}
	var gone []*ecs.Entity
	for _, list := range [][]*ecs.Entity{lv.Entities, lv.StaticEntities} {
		for _, e := range list {
			if x, y, z, ok := entityXYZ(e); ok && z > yd.Z && yd.InColumn(x, y, z) && !e.HasComponent(components.Worker) {
				gone = append(gone, e)
			}
		}
	}
	for _, e := range gone {
		lv.RemoveEntity(e)
	}
}

// The closed-hull check across decks: two decks joined by stairs are a
// closed hull; an upper deck open at a wall tile is open on deck 2, named
// so; a stairwell climbing into no hull opens the deck it reaches; a helm
// on the upper deck counts; decks that do not line up (an upper deck off
// the yard's edge, or one with no stairs to the deck below) are named; the
// least size counts the floors of every deck.
func TestShipyardHullAcrossDecks(t *testing.T) {
	_, ms, yd, _ := yardScene(t)
	lv, z := ms.level, yd.Z
	least := ship.Shipyard().LeastSize
	cases := []struct {
		name  string
		build func()
		want  []string // the problems, each a prefix ("" none)
		decks int
	}{
		{"two decks, a helm below", func() {
			x0, y0, _, _ := twoDecks(lv, yd)
			standAt(t, lv, helmBlueprint, x0+4, y0+3, z, "")
		}, nil, 2},
		{"a helm on the upper deck", func() {
			x0, y0, _, _ := twoDecks(lv, yd)
			standAt(t, lv, helmBlueprint, x0+4, y0+3, z+1, "")
		}, nil, 2},
		{"no helm on either deck", func() { twoDecks(lv, yd) }, []string{"The hull has no helm."}, 2},
		{"an open upper deck", func() {
			x0, y0, _, _ := twoDecks(lv, yd)
			standAt(t, lv, helmBlueprint, x0+4, y0+3, z, "")
			lv.ClearMiddle(x0+8, y0+3, z+1)
		}, []string{fmt.Sprintf("Deck 2: the hull is open at 1 tiles: %d,%d.", yd.X+10, yd.Y+4)}, 2},
		{"a stairwell into no hull", func() {
			x0, y0 := yd.X+2, yd.Y+1
			stampBox(lv, x0, y0, x0+8, y0+6, z)
			standAt(t, lv, helmBlueprint, x0+4, y0+3, z, "")
			lv.SetMiddle(x0+2, y0+2, z, "stairs_up", 0)
			lv.SetMiddle(x0+2, y0+2, z+1, "stairs_down", 0)
		}, []string{fmt.Sprintf("Deck 2: the hull is open at 1 tiles: %d,%d.", yd.X+4, yd.Y+3)}, 2},
		{"an upper deck off the yard's edge", func() {
			x0, y0, _, _ := twoDecks(lv, yd)
			standAt(t, lv, helmBlueprint, x0+4, y0+3, z, "")
			// The upper box shifted east past the yard: its floors on the
			// yard's last column are open to the edge.
			for y := y0; y <= y0+6; y++ {
				for x := x0; x <= x0+8; x++ {
					lv.ClearFloor(x, y, z+1)
					lv.SetMiddle(x, y, z+1, "air", 0)
				}
			}
			stampBox(lv, yd.X+yd.W-5, y0, yd.X+yd.W+3, y0+6, z+1)
		}, []string{"Deck 1: the hull is open at 1 tiles", "Deck 2: the hull is open at", "Deck 2: not joined to the deck below"}, 2}, // the stairs below climb into no hull
		{"decks with no stairs between", func() {
			x0, y0, sx, sy := twoDecks(lv, yd)
			standAt(t, lv, helmBlueprint, x0+4, y0+3, z, "")
			lv.ClearMiddle(sx, sy, z)
			lv.SetMiddle(sx, sy, z+1, "air", 0)
		}, []string{"Deck 2: not joined to the deck below"}, 2},
		{"small decks, large enough together", func() {
			x0, y0 := yd.X+2, yd.Y+1
			stampBox(lv, x0, y0, x0+4, y0+4, z)   // 3 by 3 inside
			stampBox(lv, x0, y0, x0+5, y0+4, z+1) // 4 by 3 inside
			lv.SetMiddle(x0+1, y0+1, z, "stairs_up", 0)
			lv.SetMiddle(x0+1, y0+1, z+1, "stairs_down", 0)
			standAt(t, lv, helmBlueprint, x0+2, y0+2, z, "")
		}, nil, 2},
	}
	if least > 21 || least <= 12 {
		t.Fatalf("the least size %d: the small decks' case reads 9 and 12 floors as too small alone, large enough together", least)
	}
	for _, tc := range cases {
		bareYard(lv, yd)
		unstack(lv, yd)
		tc.build()
		r := checkYard(lv, yd)
		p := r.problems()
		if len(r.Decks) != tc.decks {
			t.Errorf("%s: hull on decks %v", tc.name, r.Decks)
		}
		if len(p) != len(tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, p, tc.want)
			continue
		}
		for i := range p {
			if !strings.HasPrefix(p[i], tc.want[i]) {
				t.Errorf("%s: %q, want %q", tc.name, p, tc.want)
			}
		}
	}
	// The small decks alone are too small.
	bareYard(lv, yd)
	unstack(lv, yd)
	stampBox(lv, yd.X+2, yd.Y+1, yd.X+6, yd.Y+5, z)
	standAt(t, lv, helmBlueprint, yd.X+4, yd.Y+3, z, "")
	if p := checkYard(lv, yd).problems(); len(p) != 1 || !strings.HasPrefix(p[0], "The hull is too small: 9 floor tiles inside") {
		t.Errorf("one small deck: %q", p)
	}
	// The readout names the decks.
	bareYard(lv, yd)
	unstack(lv, yd)
	twoDecks(lv, yd)
	console := standAt(t, lv, yardConsoleBlueprint, yd.X, yd.Y+yd.H, z, "")
	text := strings.Join(yardReadout(lv, console), "\n")
	if !strings.Contains(text, "on 2 decks") || !strings.Contains(text, "decks high") {
		t.Errorf("the readout:\n%s", text)
	}
}

// A two-deck hull launches whole: every deck moves by one offset, the
// yard's deck to the ship's bottom deck and the one over it to the next;
// what stands on each deck's hull goes (a locker below, the helm and a
// person above); a stranger on the upper deck's hull and a person on a bare
// plate stay; the upper deck's tiles over the yard are open air again and
// nothing off the hull changes. A hull on one deck leaves the ship's upper
// decks empty, as before.
func TestShipyardLaunchCarriesEveryDeck(t *testing.T) {
	w, ms, yd, _ := yardScene(t)
	wm, lv, z := w.wm, ms.level, yd.Z
	colony := ms.colonyName()
	x0, y0, sx, sy := twoDecks(lv, yd)
	helm := standAt(t, lv, helmBlueprint, x0+4, y0+3, z+1, colony)
	locker := standAt(t, lv, "storage_locker", x0+1, y0+1, z, colony)
	upper, plate := w.colony[0], w.colony[1]
	moveTo(lv, upper, x0+5, y0+4, z+1)
	moveTo(lv, plate, yd.X+yd.W-1, yd.Y+yd.H-1, z)
	critter := standAt(t, lv, "critter", x0+6, y0+2, z+1, "")
	// The deck over the yard round the hull, which must not change.
	around := map[[3]int]string{}
	for tz := z + 1; tz <= yd.Top(lv.GetDepth()); tz++ {
		for y := yd.Y - 3; y < yd.Y+yd.H+3; y++ {
			for x := yd.X - 3; x < yd.X+yd.W+3; x++ {
				if x < x0 || x > x0+8 || y < y0 || y > y0+6 || tz > z+1 {
					around[[3]int{x, y, tz}] = tileKey(lv.GetTilePtr(x, y, tz))
				}
			}
		}
	}
	air := tileKey(lv.GetTilePtr(yd.X-3, yd.Y-3, z+1))

	sh, why := wm.launchYard(ms, yd.ID)
	if why != "" || sh == nil {
		t.Fatalf("launch: %s", why)
	}
	dl := sh.level()
	lx, ly, lz, _ := entityXYZ(locker)
	dx, dy := lx-(x0+1), ly-(y0+1)
	if lz != ship.HullDeck {
		t.Fatalf("the lower deck went to deck %d", lz)
	}
	if hx, hy, hz, _ := entityXYZ(helm); hz != ship.HullDeck+1 || hx != x0+4+dx || hy != y0+3+dy {
		t.Errorf("the helm at %d,%d,%d, want %d,%d,%d", hx, hy, hz, x0+4+dx, y0+3+dy, ship.HullDeck+1)
	}
	if ux, uy, uz, _ := entityXYZ(upper); !slices.Contains(dl.Entities, upper) || uz != ship.HullDeck+1 || ux != x0+5+dx || uy != y0+4+dy {
		t.Error("the person on the upper deck did not go with it")
	}
	if stairsAt(dl, sx+dx, sy+dy, ship.HullDeck) <= 0 || stairsAt(dl, sx+dx, sy+dy, ship.HullDeck+1) >= 0 {
		t.Error("the stairs between the decks did not go")
	}
	for tz := ship.HullDeck; tz <= ship.HullDeck+1; tz++ {
		for y := y0; y <= y0+6; y++ {
			for x := x0; x <= x0+8; x++ {
				p := dl.GetTilePtr(x+dx, y+dy, tz)
				if p.Floor.IsEmpty() || (!p.Middle.IsEmpty() && p.IsAir()) {
					t.Fatalf("deck %d at %d,%d: %s (no floor, or the site's air)", tz, x+dx, y+dy, tileKey(p))
				}
			}
		}
	}
	if !slices.Contains(lv.Entities, critter) || !slices.Contains(lv.Entities, plate) {
		t.Error("the stranger on the upper deck, or the person on a bare plate, left the site")
	}
	for y := y0; y <= y0+6; y++ {
		for x := x0; x <= x0+8; x++ {
			if got := tileKey(lv.GetTilePtr(x, y, z+1)); got != air {
				t.Fatalf("the upper deck over the yard at %d,%d is %s, not open air %s", x, y, got, air)
			}
		}
	}
	for at, k := range around {
		if got := tileKey(lv.GetTilePtr(at[0], at[1], at[2])); got != k {
			t.Fatalf("off the hull %v changed: %s to %s", at, k, got)
		}
	}
	if r := checkYard(lv, yd); r.Pieces != 0 || len(r.Decks) != 0 {
		t.Errorf("the yard after: %+v", r)
	}
	if loaded := reloadCampaign(t, wm); loaded.shipByID(sh.rec.ID) == nil || len(helmsOn(loaded.shipByID(sh.rec.ID).level())) != 1 {
		t.Error("the two-deck ship after a load")
	}

	// A hull on one deck: the ship's upper decks hold nothing.
	_, ms2, yd2, _ := yardScene(t)
	stampBox(ms2.level, yd2.X+2, yd2.Y+1, yd2.X+10, yd2.Y+7, yd2.Z)
	standAt(t, ms2.level, helmBlueprint, yd2.X+6, yd2.Y+4, yd2.Z, ms2.colonyName())
	sh2, why := ms2.wm.launchYard(ms2, yd2.ID)
	if why != "" {
		t.Fatalf("one deck: %s", why)
	}
	for tz := ship.HullDeck + 1; tz < ship.LevelDepth; tz++ {
		for y := 0; y < ship.LevelHeight; y++ {
			for x := 0; x < ship.LevelWidth; x++ {
				if p := sh2.level().GetTilePtr(x, y, tz); !p.Floor.IsEmpty() || !p.Middle.IsEmpty() {
					t.Fatalf("one deck: deck %d holds %s at %d,%d", tz, tileKey(p), x, y)
				}
			}
		}
	}
}

// A ship's pieces may be built on the decks over a yard (the helm on the
// upper deck), and not beside the yard's column; a colonist builds one
// there, up the hull's stairs.
func TestShipyardPiecesOnTheDeckAbove(t *testing.T) {
	w, ms, yd, _ := yardScene(t)
	ms.camera.Z = yd.Z + 1
	if !ms.canPlaceBuild(helmBlueprint, yd.X+4, yd.Y+3) {
		t.Error("no helm over the yard")
	}
	if ms.canPlaceBuild(helmBlueprint, yd.X-3, yd.Y+3) {
		t.Error("a helm beside the yard's column")
	}
	if ms.onYard(yd.X+1, yd.Y+1, yd.Z+world.YardDecks) {
		t.Error("the column reaches past its decks")
	}
	// A colonist climbs the stairs and builds the helm on the upper deck
	// (the lower deck's wall left open for them to walk in).
	x0, y0, _, _ := twoDecks(ms.level, yd)
	ms.level.ClearMiddle(x0+4, y0+6, yd.Z)
	hx, hy := x0+5, y0+3
	if !ms.queueBuild(helmBlueprint, hx, hy, yd.Z+1) {
		t.Fatal("no helm ordered on the upper deck")
	}
	for _, e := range w.colony {
		inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		for bp, n := range construction.GetBuildable(helmBlueprint).Cost {
			it := standAt(t, ms.level, bp, 0, 0, 0, "")
			ms.level.RemoveEntity(it)
			it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = n
			inv.Bag = append(inv.Bag, it)
		}
	}
	setHour(w.wm, 9)
	built := func() bool {
		for _, e := range helmsOn(ms.level) {
			if x, y, z, _ := entityXYZ(e); x == hx && y == hy && z == yd.Z+1 {
				return true
			}
		}
		return false
	}
	for tick := 0; tick < 8000 && !built(); tick++ {
		stepLevel(ms, 1, nil)
	}
	if !built() {
		t.Fatal("no colonist built the helm on the upper deck")
	}
	if r := checkYard(ms.level, yd); r.Helms != 1 {
		t.Errorf("the yard reads %d helms", r.Helms)
	}
}

// A two-deck hull half built survives a load: its upper deck's tiles, the
// helm ordered there and the yard's report, the same after as before.
func TestShipyardDecksSaveRoundTrip(t *testing.T) {
	w, ms, yd, _ := yardScene(t)
	lv, z := ms.level, yd.Z
	x0, y0, _, _ := twoDecks(lv, yd)
	lv.ClearMiddle(x0+8, y0+3, z+1) // a wall still to build upstairs
	if !ms.queueBuild(helmBlueprint, x0+5, y0+3, z+1) || !orderBuild(ms.MainSettlement, lv, "hull_wall", x0+8, y0+3, z+1) {
		t.Fatal("the upper deck's orders")
	}
	orders := func(ms *MainState) string {
		var out []string
		for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
			if br, ok := tk.Data.(task_requests.BuildRequest); ok && br.Z == z+1 {
				out = append(out, fmt.Sprintf("%s@%d,%d,%d", br.Type, br.X, br.Y, br.Z))
			}
		}
		slices.Sort(out)
		return strings.Join(out, " ")
	}
	before, wantOrders := checkYard(lv, yd), orders(ms)
	if len(before.Decks) != 2 || len(before.Open) == 0 || before.Helms != 0 || !strings.Contains(wantOrders, helmBlueprint) {
		t.Fatalf("half built: %+v, orders %s", before, wantOrders)
	}
	upper := map[[2]int]string{}
	for y := y0; y <= y0+6; y++ {
		for x := x0; x <= x0+8; x++ {
			upper[[2]int{x, y}] = tileKey(lv.GetTilePtr(x, y, z+1))
		}
	}
	loaded := reloadCampaign(t, w.wm)
	site := loaded.loaded[w.a]
	if site == nil {
		var err error
		if site, err = loaded.ViewLocation(w.a); err != nil {
			t.Fatal(err)
		}
	}
	if after := checkYard(site.level, yd); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Errorf("the yard after a load: %+v, before %+v", after, before)
	}
	if got := orders(site); got != wantOrders {
		t.Errorf("the upper deck's orders after a load: %s, before %s", got, wantOrders)
	}
	for at, k := range upper {
		if got := tileKey(site.level.GetTilePtr(at[0], at[1], z+1)); got != k {
			t.Fatalf("the upper deck at %v after a load: %s, before %s", at, got, k)
		}
	}
}
