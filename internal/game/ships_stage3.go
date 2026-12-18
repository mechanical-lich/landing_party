package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// Multiple ships, stage 3 (docs/brainstorm/multiple_ships_plan.md, "As
// built (stage 3)"; docs/developer/the_ship.md): every ship of the
// player's on the Star Map, a ship selected there (it comes into view, and
// the map plans for it), several journeys at once, each with its own FTL
// outcomes, and the clock's rules over all of them. With one ship nothing
// here shows or changes anything.

// underWay is how many of the player's ships are under way.
func (wm *WorldManager) underWay() int {
	n := 0
	for _, sh := range wm.ships {
		if sh.rec.InTransit() {
			n++
		}
	}
	return n
}

// nextQueuedEncounter puts the next encounter another ship met in front
// of the player once none is pending: two ships may arrive with one each.
func (wm *WorldManager) nextQueuedEncounter() {
	c := wm.Campaign
	if c == nil || c.Encounter.Pending() || len(wm.encQueue) == 0 {
		return
	}
	e := wm.encQueue[0]
	wm.encQueue = wm.encQueue[1:]
	wm.noteInterception(e)
}

// SelectShip is the Star Map's ship selection: ship id comes into view, so
// the map's travel, scan, crew lists and fuel are its (stage 3). The ship
// does not move.
func (p *starMapPanel) selectShip(id string) {
	if p.wm.ViewShip(id) != nil {
		return
	}
	p.refreshLocations()
	p.refreshCrew()
	p.selectByID(p.shipPlace())
	p.status = "Selected " + p.ship().title() + "." // DRAFT
}

// buildShipControls makes the Next ship button, top right of the map.
func (p *starMapPanel) buildShipControls() {
	p.nextShipBtn = minui.NewButton("sm_next_ship", "Next ship") // DRAFT
	p.nextShipBtn.SetPosition(p.canvasX+p.canvasW-124, p.canvasY+6)
	p.nextShipBtn.SetSize(116, 22)
	p.nextShipBtn.OnClick = p.nextShip
}

// updateShipControls runs the Next ship button with more than one ship.
func (p *starMapPanel) updateShipControls() {
	if p.wm.manyShips() {
		p.nextShipBtn.Update()
	}
}

// nextShip selects the ship after the one in view, in the list's order.
func (p *starMapPanel) nextShip() {
	ships := p.wm.ships
	for i, sh := range ships {
		if sh == p.ship() {
			p.selectShip(ships[(i+1)%len(ships)].rec.ID)
			return
		}
	}
}

// shipMarkRadius is how near a click on a ship's marker selects it.
const shipMarkRadius = 9

// shipPoint is where sh's marker is drawn on the map (ok false with no
// place): along its journey; at a place, in a row centred above its world,
// one marker for each of the player's ships there, in the list's order
// (stage 4's fix: several ships at one world stay apart and off its name).
func (p *starMapPanel) shipPoint(sh *playerShip) (float32, float32, bool) {
	x, y, ok := p.campaign.ShipXY(sh.rec)
	if !ok {
		return 0, 0, false
	}
	sx, sy := p.worldToScreen(x, y)
	if sh.rec.InTransit() {
		return sx, sy, true
	}
	k, n := 0, 0
	for _, o := range p.wm.ships {
		if !o.rec.InTransit() && o.rec.LocationID == sh.rec.LocationID {
			if o == sh {
				k = n
			}
			n++
		}
	}
	r := float32(6)
	if loc := p.campaign.ShipLocation(sh.rec); loc != nil {
		r = siteRadius(loc)
	}
	return sx - float32(n-1)*shipMarkGap/2 + float32(k)*shipMarkGap, sy - r - 9, true
}

// shipMarkGap is the space between two ships' markers at one world.
const shipMarkGap = 14

// hitShip selects the ship whose marker is under (mx, my), with more than
// one ship; it reports whether one was hit.
func (p *starMapPanel) hitShip(mx, my int) bool {
	if !p.wm.manyShips() {
		return false
	}
	for _, sh := range p.wm.ships {
		if sx, sy, ok := p.shipPoint(sh); ok && math.Hypot(float64(sx)-float64(mx), float64(sy)-float64(my)) <= shipMarkRadius {
			if sh != p.ship() {
				p.selectShip(sh.rec.ID)
			}
			return true
		}
	}
	return false
}

// drawShips draws the player's ships: with one, its journey as before;
// with more, each ship's journey and a marker for each (the selected one,
// the ship in view, brighter), each with its name placed clear of the
// others' and of the worlds' names near it (labelSpot).
func (p *starMapPanel) drawShips(canvas *ebiten.Image) {
	if !p.wm.manyShips() {
		p.drawTransit(canvas)
		return
	}
	for _, sh := range p.wm.ships {
		if t := sh.transit(); t != nil {
			p.drawJourney(canvas, t, sh == p.ship())
		}
	}
	taken := p.worldLabelRects()
	for _, sh := range p.wm.ships {
		sel := sh == p.ship()
		sx, sy, ok := p.shipPoint(sh)
		if !ok {
			continue
		}
		col := color.RGBA{150, 170, 200, 200}
		if sel {
			col = color.RGBA{120, 220, 255, 255}
		}
		vector.DrawFilledRect(canvas, sx-3, sy-3, 6, 6, col, true)
		if sel {
			vector.StrokeCircle(canvas, sx, sy, 7, 1.5, col, true)
		}
		lx, ly, w := p.labelSpot(sh.title(), sx, sy, &taken)
		mlge_text.Draw(canvas, sh.title(), shipLabelSize, lx, ly, col)
		if ly < int(sy)-16 {
			// Stacked up from its marker: a faint line back to it.
			vector.StrokeLine(canvas, float32(lx+w/2), float32(ly+12), sx, sy-4, 1, color.RGBA{col.R, col.G, col.B, 90}, true)
		}
	}
}

// shipLabelSize is a ship's name on the map.
const shipLabelSize = 10

// labelRect is a label's box on screen.
type labelRect struct{ x, y, w, h int }

func (a labelRect) overlaps(b labelRect) bool {
	return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
}

// worldLabelRects is the box of every world's name drawn on the map (as
// Draw lays it: right of the world).
func (p *starMapPanel) worldLabelRects() []labelRect {
	var out []labelRect
	for _, id := range p.locIDs {
		loc := p.campaign.Locations[id]
		if loc == nil || !loc.Identified {
			continue
		}
		sx, sy := p.worldToScreen(loc.X, loc.Y)
		w, _ := mlge_text.Measure(loc.Name, 11)
		out = append(out, labelRect{int(sx) + int(siteRadius(loc)) + 4, int(sy) - 7, int(w), 13})
	}
	return out
}

// labelSpot is where a ship's name goes: centred above its marker at
// (sx, sy), moved up a line at a time while it would cover a name already
// placed (taken), which it joins. It returns its x, y and width.
func (p *starMapPanel) labelSpot(name string, sx, sy float32, taken *[]labelRect) (int, int, int) {
	w, _ := mlge_text.Measure(name, shipLabelSize)
	r := labelRect{int(sx) - int(w)/2, int(sy) - 18, int(w), 12}
	for tries := 0; tries < 12; tries++ {
		clear := true
		for _, t := range *taken {
			if r.overlaps(t) {
				clear = false
				break
			}
		}
		if clear {
			break
		}
		r.y -= 12
	}
	*taken = append(*taken, r)
	return r.x, r.y, r.w
}

// drawJourney is drawTransit for one journey: brighter for the selected
// ship's.
func (p *starMapPanel) drawJourney(canvas *ebiten.Image, t *campaign.Transit, sel bool) {
	a, b := p.campaign.Locations[t.From], p.campaign.Locations[t.To]
	if a == nil || b == nil {
		return
	}
	ax, ay := p.worldToScreen(a.X, a.Y)
	bx, by := p.worldToScreen(b.X, b.Y)
	col := color.RGBA{120, 220, 255, 220}
	if t.Mode == campaign.ModeFTL {
		col = color.RGBA{200, 150, 255, 220}
	}
	alpha := uint8(120)
	if !sel {
		alpha = 60
	}
	drawDashedLine(canvas, ax, ay, bx, by, 2, 4, 1, color.RGBA{col.R, col.G, col.B, alpha})
}

// shipNameMax is the longest name a ship may be given.
const shipNameMax = 32

// RenameShip gives ship id the player's name for it (its Title; never its
// settlement's Name, the key of its task queue and hold). The name is
// trimmed; an empty one, one too long, or one another ship of the player's
// has is refused. DRAFT rules.
func (wm *WorldManager) RenameShip(id, name string) error {
	sh := wm.shipByID(id)
	if sh == nil {
		return errNoShip
	}
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return fmt.Errorf("a ship needs a name") // DRAFT
	case len([]rune(name)) > shipNameMax:
		return fmt.Errorf("at most %d letters", shipNameMax) // DRAFT
	}
	for _, o := range wm.ships {
		if o != sh && strings.EqualFold(o.title(), name) {
			return fmt.Errorf("%s already has that name", "another of your ships") // DRAFT
		}
	}
	sh.rec.Title = name
	return nil
}
