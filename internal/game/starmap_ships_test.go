package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

// The Star Map, the dashboard header and renaming with several ships aboard
// (docs/brainstorm/multiple_ships_plan.md).

// The Star Map selects a ship: Next ship and a click on its marker bring it
// into view, and the map plans for it.
func TestStarMapSelectsShip(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	_ = wm.setViewShip(second.rec.ID)
	if err := wm.Travel(w.empty); err != nil { // the second ship elsewhere
		t.Fatal(err)
	}
	_ = wm.setViewShip(first.rec.ID)
	d := NewDashboardState(w.c, wm)
	p := d.starMapPanel()
	p.nextShip()
	if wm.viewedShip() != second || p.ship() != second || p.shipPlace() != w.empty || p.selectedLocation() == nil || p.selectedLocation().ID != w.empty {
		t.Fatalf("Next ship: in view %s, place %q", wm.viewedShip().title(), p.shipPlace())
	}
	x, y, ok := p.shipPoint(first)
	if !ok || !p.hitShip(int(x), int(y)) || wm.viewedShip() != first {
		t.Error("a click on the first ship's marker did not select it")
	}
}

// One ship: no Next ship, no markers to click, the journey drawn as before.
func TestStarMapOneShip(t *testing.T) {
	w := newRemoteWorld(t, 42)
	p := NewDashboardState(w.c, w.wm).starMapPanel()
	x, y, _ := p.shipPoint(soleShip(w.wm))
	if p.hitShip(int(x), int(y)) || w.wm.underWay() != 0 {
		t.Error("a ship marker hit with one ship")
	}
}

// Renaming: the ship's own name changes, its settlement's does not; empty,
// too long and taken names are refused; it is saved.
func TestRenameShip(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	settled := second.name()
	if err := wm.RenameShip(second.rec.ID, "  Second   Wind "); err != nil {
		t.Fatal(err)
	}
	if second.title() != "Second Wind" || second.name() != settled {
		t.Errorf("renamed %q (settlement %q)", second.title(), second.name())
	}
	for _, bad := range []string{"", "   ", strings.Repeat("x", shipNameMax+1), strings.ToLower(first.title())} {
		if err := wm.RenameShip(second.rec.ID, bad); err == nil {
			t.Errorf("renamed to %q", bad)
		}
	}
	// The Ships tab renames the ship in view.
	_ = wm.setViewShip(first.rec.ID)
	sp := newShipsPanel(w.c, wm)
	if sp.nameInput.Text != first.title() {
		t.Errorf("name field %q", sp.nameInput.Text)
	}
	sp.nameInput.SetText("Old Faithful")
	sp.rename()
	if first.title() != "Old Faithful" {
		t.Errorf("the Ships tab's rename gave %q (%s)", first.title(), sp.status)
	}
	loaded := saveAndLoad(t, wm)
	if loaded.ships[0].title() != "Old Faithful" || loaded.ships[1].title() != "Second Wind" {
		t.Errorf("names after loading %q, %q", loaded.ships[0].title(), loaded.ships[1].title())
	}
}

// The dashboard's header fits left of To Site at its longest: a name at
// the rename limit, a long destination, three ships under way.
func TestDashboardHeaderFits(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	third, err := wm.AddPlayerShip("")
	if err != nil {
		t.Fatal(err)
	}
	dest := w.c.Locations[w.empty]
	dest.Name = strings.Repeat("Longwater ", 5)[:48]
	for _, sh := range []*playerShip{third, second, first} {
		_ = wm.setViewShip(sh.rec.ID)
		if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
			t.Fatal(err)
		}
	}
	if err := wm.RenameShip(first.rec.ID, strings.Repeat("W", shipNameMax)); err != nil {
		t.Fatal(err)
	}
	d := NewDashboardState(w.c, wm)
	line := d.headerLine()
	if wd, _ := mlge_text.Measure(line, 14); int(wd) > d.headerRoom() || line == "" {
		t.Errorf("header %q is %.0f wide, room %d", line, wd, d.headerRoom())
	}
	if !strings.HasPrefix(line, first.title()) {
		t.Errorf("the header lost the ship's name: %q", line)
	}
	if full := wm.transitLine(); !strings.Contains(full, dest.Name) || !strings.Contains(full, "(3 under way)") {
		t.Errorf("the full journey line %q", full)
	}
}

// placedShipLabels is drawShips' labels, in its order.
func placedShipLabels(p *starMapPanel) ([]labelRect, []labelRect) {
	world := p.worldLabelRects()
	taken := append([]labelRect(nil), world...)
	var ships []labelRect
	for _, sh := range p.wm.ships {
		if sx, sy, ok := p.shipPoint(sh); ok {
			x, y, w := p.labelSpot(sh.title(), sx, sy, &taken)
			ships = append(ships, labelRect{x, y, w, 12})
		}
	}
	return world, ships
}

// Ship names on the map do not cover each other or a world's name: three
// ships at one world, and one of them just leaving.
func TestStarMapShipLabelsApart(t *testing.T) {
	playedJourneys(t)
	w, first, _ := twoShips(t, 42, "")
	wm := w.wm
	if _, err := wm.AddPlayerShip("military"); err != nil {
		t.Fatal(err)
	}
	p := NewDashboardState(w.c, wm).starMapPanel()
	check := func(when string) {
		t.Helper()
		world, ships := placedShipLabels(p)
		for i, a := range ships {
			for j, b := range ships {
				if i < j && a.overlaps(b) {
					t.Errorf("%s: ship labels %d and %d overlap: %v %v", when, i, j, a, b)
				}
			}
			for _, wl := range world {
				if a.overlaps(wl) {
					t.Errorf("%s: ship label %d covers a world's name", when, i)
				}
			}
		}
		pts := map[[2]int]bool{}
		for _, sh := range wm.ships {
			x, y, _ := p.shipPoint(sh)
			k := [2]int{int(x), int(y)}
			if pts[k] {
				t.Errorf("%s: two ships' markers at one point", when)
			}
			pts[k] = true
		}
	}
	check("three at one world")
	_ = wm.setViewShip(first.rec.ID)
	if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	wm.TickBackground(nil)
	check("one leaving")
}

// World names on the map step aside from each other where worlds crowd:
// four worlds a few pixels apart, each name clear of the others', and the
// same spots on every call (no flicker from frame to frame).
func TestStarMapWorldLabelsApart(t *testing.T) {
	playedJourneys(t)
	w, _, _ := twoShips(t, 42, "")
	p := NewDashboardState(w.c, w.wm).starMapPanel()
	var crowd []*campaign.Location
	for _, id := range p.locIDs {
		if loc := w.c.Locations[id]; loc != nil && loc.Boarding == nil && len(crowd) < 4 {
			crowd = append(crowd, loc)
		}
	}
	if len(crowd) < 4 {
		t.Fatalf("only %d worlds", len(crowd))
	}
	base := crowd[0]
	step := 6 / p.zoom // six pixels apart on screen
	for i, loc := range crowd {
		loc.Identified = true
		loc.Name = fmt.Sprintf("Crowded World %d", i+1)
		loc.X, loc.Y = base.X+float64(i%2)*step, base.Y+float64(i/2)*step
	}
	spots := p.worldLabelSpots()
	for i, a := range crowd {
		ra, ok := spots[a.ID]
		if !ok {
			t.Fatalf("%s has no name on the map", a.Name)
		}
		for _, b := range crowd[i+1:] {
			if rb := spots[b.ID]; ra.overlaps(rb) {
				t.Errorf("%s's name %+v covers %s's %+v", a.Name, ra, b.Name, rb)
			}
		}
	}
	again := p.worldLabelSpots()
	for id, r := range spots {
		if again[id] != r {
			t.Errorf("%s's name moved between frames: %+v then %+v", id, r, again[id])
		}
	}
}
