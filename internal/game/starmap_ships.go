package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/mlge/resource"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// The player's ships on the Star Map (docs/brainstorm/multiple_ships_plan.md,
// stage 3; docs/developer/the_ship.md): every ship drawn with its label and
// journey, and a ship selected there (it comes into view, and the map plans
// for it). With one ship nothing here shows or changes anything. Several
// journeys at once are in ships_travel.go.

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
	p.buildRouteControls() // stage 6
}

// updateShipControls runs the Next ship button with more than one ship.
func (p *starMapPanel) updateShipControls() {
	if p.wm.manyShips() {
		p.nextShipBtn.Update()
	}
	p.updateRouteControls()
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

// worldLabelRects is the box of every world's name drawn on the map, as
// Draw lays them (worldLabelSpots).
func (p *starMapPanel) worldLabelRects() []labelRect {
	spots := p.worldLabelSpots()
	out := make([]labelRect, 0, len(spots))
	for _, id := range p.locIDs {
		if r, ok := spots[id]; ok {
			out = append(out, r)
		}
	}
	return out
}

// worldNameSize is a world's name on the map.
const worldNameSize = 11

// worldLabelSpots is where each identified world's name goes, by id:
// right of the world, or, where that would cover a name placed before it
// (in the map's order of worlds) or another world, the first clear of
// right a line lower, right a line higher, centred below and centred
// above; with none clear of both, the first clear of the names; with none
// of those, right as before. The same every frame.
func (p *starMapPanel) worldLabelSpots() map[string]labelRect {
	var icons []labelRect // every world's marker, not to be covered
	type named struct {
		id     string
		sx, sy int
		r, w   int
	}
	var names []named
	for _, id := range p.locIDs {
		loc := p.campaign.Locations[id]
		if loc == nil || loc.Boarding != nil {
			continue
		}
		fx, fy := p.worldToScreen(loc.X, loc.Y)
		sx, sy, r := int(fx), int(fy), int(siteRadius(loc))
		icons = append(icons, labelRect{sx - r, sy - r, 2 * r, 2 * r})
		if !loc.Identified {
			continue
		}
		w, _ := mlge_text.Measure(loc.Name, worldNameSize)
		names = append(names, named{id, sx, sy, r, int(w)})
	}
	out := make(map[string]labelRect, len(names))
	var placed []labelRect
	clear := func(c labelRect, own labelRect, ofIcons bool) bool {
		for _, t := range placed {
			if c.overlaps(t) {
				return false
			}
		}
		for _, t := range icons {
			if ofIcons && t != own && c.overlaps(t) {
				return false
			}
		}
		return true
	}
	for _, n := range names {
		own := labelRect{n.sx - n.r, n.sy - n.r, 2 * n.r, 2 * n.r}
		right := labelRect{n.sx + n.r + 4, n.sy - 7, n.w, 13}
		spot := right
		tries := []labelRect{
			right,
			{right.x, right.y + 13, n.w, 13},
			{right.x, right.y - 13, n.w, 13},
			{n.sx - n.w/2, n.sy + n.r + 2, n.w, 13},
			{n.sx - n.w/2, n.sy - n.r - 15, n.w, 13},
		}
	pick:
		for _, ofIcons := range []bool{true, false} {
			for _, c := range tries {
				if clear(c, own, ofIcons) {
					spot = c
					break pick
				}
			}
		}
		placed = append(placed, spot)
		out[n.id] = spot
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

// A ship held by a boarding, or taken and left with no owner, is drawn
// beside the place it is at, down and right of its icon
// (multiple_ships_plan.md, decisions 14 and 16).
const heldDX, heldDY = 22, 16

// deckPoint is where the ship whose deck loc is is drawn.
func (p *starMapPanel) deckPoint(loc *campaign.Location) (float32, float32) {
	x, y := loc.X, loc.Y
	s := p.campaign.DeckShip(loc)
	if s != nil {
		if at := p.campaign.Locations[p.campaign.ShipPlace(s)]; at != nil {
			x, y = at.X, at.Y
		}
	}
	sx, sy := p.worldToScreen(x, y)
	if s != nil && s.Derelict != nil {
		return sx, sy // a derelict is drawn at its own place
	}
	return sx + heldDX, sy + heldDY
}

// drawOwnerless draws each ship with no owner at a place the player has
// seen: grey, its saucer or dart by its make.
func (p *starMapPanel) drawOwnerless(canvas *ebiten.Image) {
	col := color.RGBA{140, 140, 140, 220}
	for _, s := range p.campaign.ShipsOf(campaign.OwnerNone) {
		if s.Derelict != nil {
			continue // a derelict adrift is its place's icon (drawDerelictIcon)
		}
		at := p.campaign.Locations[p.campaign.ShipPlace(s)]
		if at == nil || !p.campaign.IsSeen(at) {
			continue
		}
		sx, sy := p.worldToScreen(at.X, at.Y)
		switch s.Make {
		case "mothership":
			drawSaucerMarker(canvas, sx+heldDX, sy+heldDY, 1.8, col, true)
		case "saucer":
			drawFleetShip(canvas, "saucer", sx+heldDX, sy+heldDY, 1, 0, col)
		default:
			drawFleetShip(canvas, "", sx+heldDX, sy+heldDY, 1, 0, col)
		}
	}
}

// The derelict adrift icon on the interface sheet (getting_a_ship_plan.md,
// "Art for stages 3 and 4"): 16x16 at (192, 48) on icons.png.
const derelictIconX, derelictIconY = 192, 48

// derelictIconSize is the icon's size on the map, in screen pixels.
const derelictIconSize = 16

// drawDerelictIcon draws a derelict adrift's icon centred on (sx, sy); with
// no sheet loaded (a headless test), a grey dart.
func drawDerelictIcon(canvas *ebiten.Image, sx, sy float32) {
	tex := resource.Textures["icons"]
	if tex == nil {
		drawFleetShip(canvas, "", sx, sy, 1, 0, color.RGBA{150, 150, 150, 230})
		return
	}
	icon := tex.SubImage(image.Rect(derelictIconX, derelictIconY, derelictIconX+16, derelictIconY+16)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(derelictIconSize/16.0, derelictIconSize/16.0)
	op.GeoM.Translate(float64(sx)-derelictIconSize/2, float64(sy)-derelictIconSize/2)
	canvas.DrawImage(icon, op)
}
