package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// The Star Map's route orders for the ship in view, with two or more ships
// (multiple_ships_plan.md, stage 6, decision 18; ship_route.go): Add stop
// adds the selected destination after the last stop, choosing the mode in
// the travel window (planned from where the ship will be); Return adds the
// place the route began, in the mode of its last leg; Clear route drops
// the stops. The route ahead is drawn as a faint dashed line. With one ship
// none of it shows.

// buildRouteControls makes the three buttons under Next ship.
func (p *starMapPanel) buildRouteControls() {
	x, y := p.canvasX+p.canvasW-124, p.canvasY+32
	mk := func(id, text string, dy int, f func()) *minui.Button {
		b := minui.NewButton(id, text)
		b.SetPosition(x, y+dy)
		b.SetSize(116, 22)
		b.OnClick = f
		return b
	}
	p.addStopBtn = mk("sm_add_stop", "Add stop", 0, p.addStop)              // DRAFT
	p.returnBtn = mk("sm_return", "Return", 26, p.returnStop)               // DRAFT
	p.clearRouteBtn = mk("sm_clear_route", "Clear route", 52, p.clearRoute) // DRAFT
}

// updateRouteControls runs the route buttons with more than one ship.
func (p *starMapPanel) updateRouteControls() {
	if !p.wm.manyShips() {
		return
	}
	sh := p.ship()
	sel := p.selectedLocation()
	p.addStopBtn.SetEnabled(sel != nil && sel.ID != p.wm.routeEnd(sh) && p.travelBlockReason(sel) == "" && sel.Boarding == nil)
	p.returnBtn.SetEnabled(sh.rec.InTransit())
	p.clearRouteBtn.SetEnabled(len(sh.rec.Route) > 0)
	p.addStopBtn.Update()
	p.returnBtn.Update()
	p.clearRouteBtn.Update()
}

// drawRouteControls draws them, with more than one ship.
func (p *starMapPanel) drawRouteControls(screen *ebiten.Image) {
	if !p.wm.manyShips() {
		return
	}
	p.addStopBtn.Draw(screen)
	p.returnBtn.Draw(screen)
	p.clearRouteBtn.Draw(screen)
}

// legShip is the ship in view as the travel window plans from: where it
// will be when its orders so far are done, while a stop is being added.
func (p *starMapPanel) legShip() *campaign.Ship {
	rec := p.ship().record()
	if p.addingStop && rec.InTransit() {
		return rec.LegFrom(p.wm.routeEnd(p.ship()))
	}
	return rec
}

// addStop is Add stop: a leg with no choice of mode (a gate, no distance,
// or the vmtest's instant travel) is added at once; else the travel window
// opens for the mode.
func (p *starMapPanel) addStop() {
	loc := p.selectedLocation()
	if loc == nil {
		return
	}
	p.addingStop = true
	leg := p.legShip()
	if instantJourneys || p.campaign.GateJump(leg, loc.ID) || p.campaign.Plan(leg, loc.ID, campaign.ModeFTL).MaxTicks == 0 {
		p.finishStop(loc.ID, campaign.ModeFTL)
		return
	}
	p.openTravelModal(loc)
	p.travelModal.Title = "Add stop: " + p.campaign.KnownName(loc) // DRAFT
}

// finishStop adds the stop and says so.
func (p *starMapPanel) finishStop(to, mode string) {
	p.addingStop = false
	if err := p.wm.AddStop(to, mode); err != nil {
		p.status = "Add stop failed: " + err.Error() // DRAFT
		return
	}
	p.status = p.routeStatus()
	p.refreshLocations()
	p.refreshCrew()
}

// returnStop is Return: home, in the mode of the route's last leg.
func (p *starMapPanel) returnStop() {
	sh := p.ship()
	mode := campaign.ModeFTL
	if n := len(sh.rec.Route); n > 0 {
		mode = sh.rec.Route[n-1].Mode
	} else if t := sh.rec.Transit; t != nil {
		mode = t.Mode
	}
	if err := p.wm.ReturnStop(mode); err != nil {
		p.status = "Return failed: " + err.Error() // DRAFT
		return
	}
	p.status = p.routeStatus()
}

// clearRoute is Clear route.
func (p *starMapPanel) clearRoute() {
	p.wm.ClearRoute()
	p.status = "Route cleared." // DRAFT
}

// routeStatus is the status line after an order: the journey and the
// stops after it.
func (p *starMapPanel) routeStatus() string {
	line := p.wm.transitLine()
	if r := p.wm.routeLine(p.ship()); r != "" {
		line += "; " + r
	}
	return line + "." // DRAFT
}

// drawRoutes draws each ship's stops after its journey: a faint dashed line
// from the destination on, brighter for the ship in view's.
func (p *starMapPanel) drawRoutes(canvas *ebiten.Image) {
	for _, sh := range p.wm.ships {
		t := sh.transit()
		if t == nil || len(sh.rec.Route) == 0 {
			continue
		}
		prev := p.campaign.Locations[t.To]
		alpha := uint8(50)
		if sh == p.ship() {
			alpha = 110
		}
		for _, st := range sh.rec.Route {
			next := p.campaign.Locations[st.To]
			if prev == nil || next == nil {
				break
			}
			ax, ay := p.worldToScreen(prev.X, prev.Y)
			bx, by := p.worldToScreen(next.X, next.Y)
			drawDashedLine(canvas, ax, ay, bx, by, 1, 6, 1, color.RGBA{230, 220, 160, alpha})
			prev = next
		}
	}
}

// drawFleetRings draws, with two or more ships, the sight ring around every
// ship at a place (the ship in view's brighter) and, once a scanner is
// researched, the scanner's ring around every ship, under way too
// (decision 24): what the fleet has looked at, and where it watches.
func (p *starMapPanel) drawFleetRings(canvas *ebiten.Image) {
	sight := p.campaign.SightRange()
	scan := campaign.ScanRange(p.scanLevel)
	for _, sh := range p.wm.ships {
		x, y, ok := p.campaign.ShipXY(sh.rec)
		if !ok {
			continue
		}
		cx, cy := p.worldToScreen(x, y)
		sel := sh == p.ship()
		if sight > 0 && !sh.rec.InTransit() {
			col := color.RGBA{42, 54, 70, 70}
			if sel {
				col = color.RGBA{42, 54, 70, 95}
			}
			vector.StrokeCircle(canvas, cx, cy, float32(sight*p.zoom), 1, col, true)
		}
		if scan > 0 {
			col := color.RGBA{60, 110, 150, 45}
			if sel {
				col = color.RGBA{60, 110, 150, 80}
			}
			vector.StrokeCircle(canvas, cx, cy, float32(scan*p.zoom), 1, col, true)
		}
	}
}

// routeShown is the route line under the journey at the map's foot, for
// the ship in view.
func (p *starMapPanel) routeShown() string {
	if !p.wm.manyShips() {
		return ""
	}
	if r := p.wm.routeLine(p.ship()); r != "" {
		return fmt.Sprintf("Route: %s", r) // DRAFT
	}
	return ""
}

// overShipButtons reports (x, y) on Next ship or a route button, drawn over
// the canvas with two or more ships: a click there is the button's, not
// the map's.
func (p *starMapPanel) overShipButtons(x, y int) bool {
	if !p.wm.manyShips() {
		return false
	}
	bx, by := p.canvasX+p.canvasW-124, p.canvasY+6
	return x >= bx && x < bx+116 && y >= by && y < by+26+22+26+26
}
