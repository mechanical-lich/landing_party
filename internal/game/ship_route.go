package game

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/campaign"
)

// A ship's route (docs/brainstorm/multiple_ships_plan.md, stage 6, decision
// 18): a list of stops a ship of the player's flies leg after leg, each in
// its own mode, with nobody looking. At each stop it arrives as any journey
// does (sees, learns, may roll contracts) and goes straight on. The route
// stops short, with a report that stops a fast forward, when a leg cannot
// begin (fuel, the drive, a refusal) or when something is put to the player
// about that ship (an encounter it met, an attack aboard); the ship then
// waits where it is. The route is the ship's and is saved with it. The Star
// Map gives the orders for the ship in view (Add stop, Return, Clear route)
// with two or more ships.

// AddStop adds toID, flown in mode, to the route of the ship in view: after
// the last stop, or after the journey under way. A ship waiting at a place
// with no route sets off for it at once, and its route begins there.
func (wm *WorldManager) AddStop(toID, mode string) error {
	sh := wm.viewedShip()
	if sh == nil {
		return errNoShip
	}
	c := wm.Campaign
	if c.Locations[toID] == nil {
		return fmt.Errorf("unknown destination")
	}
	if !sh.rec.InTransit() {
		from := sh.rec.LocationID
		if err := wm.BeginJourney(toID, mode); err != nil {
			return err
		}
		sh.rec.Route, sh.rec.RouteFrom = nil, from
		return nil
	}
	if toID == wm.routeEnd(sh) {
		return fmt.Errorf("the route already ends there") // DRAFT
	}
	if sh.rec.RouteFrom == "" {
		sh.rec.RouteFrom = sh.rec.Transit.From
	}
	sh.rec.Route = append(sh.rec.Route, campaign.RouteStop{To: toID, Mode: mode})
	return nil
}

// ReturnStop adds the place the route of the ship in view began to its
// route, in mode: the way home.
func (wm *WorldManager) ReturnStop(mode string) error {
	sh := wm.viewedShip()
	if sh == nil {
		return errNoShip
	}
	if !sh.rec.InTransit() {
		return fmt.Errorf("not under way: no route to return from") // DRAFT
	}
	home := sh.rec.RouteFrom
	if home == "" {
		home = sh.rec.Transit.From
	}
	return wm.AddStop(home, mode)
}

// ClearRoute drops the route of the ship in view; a journey under way flies
// on to its destination.
func (wm *WorldManager) ClearRoute() {
	if sh := wm.viewedShip(); sh != nil {
		sh.rec.Route, sh.rec.RouteFrom = nil, ""
	}
}

// routeEnd is where sh will be when its orders are done: the last stop, the
// journey's destination, or its place.
func (wm *WorldManager) routeEnd(sh *playerShip) string {
	if n := len(sh.rec.Route); n > 0 {
		return sh.rec.Route[n-1].To
	}
	if t := sh.rec.Transit; t != nil {
		return t.To
	}
	return sh.rec.LocationID
}

// routeHeld is why sh's route cannot go on now ("" when it can): something
// about that ship is waiting for the player.
func (wm *WorldManager) routeHeld(sh *playerShip) string {
	c := wm.Campaign
	if c.Encounter.Pending() && wm.encounterShip(c.Encounter) == sh {
		return "a ship met on the way" // DRAFT
	}
	for _, e := range c.EncounterQueue {
		if wm.encounterShip(e) == sh {
			return "a ship met on the way" // DRAFT
		}
	}
	if why := wm.stayReason(sh); why != "" {
		return why
	}
	for _, inc := range wm.incidents {
		if inc.ShipID == sh.rec.ID && inc.LocationID == "" {
			return "trouble aboard" // DRAFT
		}
	}
	return ""
}

// nextLeg sets sh off on the next leg of its route once it has arrived:
// true when it is under way again. A leg that cannot begin, or a ship held,
// stops the route short with a report.
func (wm *WorldManager) nextLeg(sh *playerShip) bool {
	if len(sh.rec.Route) == 0 {
		sh.rec.RouteFrom = ""
		return false
	}
	c := wm.Campaign
	here := c.KnownName(c.Locations[sh.rec.LocationID])
	if why := wm.routeHeld(sh); why != "" {
		wm.stopRoute(sh, fmt.Sprintf("%s's route stopped at %s: %s.", sh.title(), here, why)) // DRAFT
		return false
	}
	// A leg with no days (a gate jump) is made at once: on to the next.
	for len(sh.rec.Route) > 0 {
		stop := sh.rec.Route[0]
		sh.rec.Route = sh.rec.Route[1:]
		if err := wm.beginJourney(sh, stop.To, stop.Mode); err != nil {
			here = c.KnownName(c.Locations[sh.rec.LocationID])
			wm.stopRoute(sh, fmt.Sprintf("%s's route stopped at %s: %s.", sh.title(), here, err.Error())) // DRAFT
			return false
		}
		if sh.rec.InTransit() {
			return true
		}
	}
	sh.rec.RouteFrom = ""
	return false
}

// stopRoute drops sh's route and reports why: it waits where it is.
func (wm *WorldManager) stopRoute(sh *playerShip, line string) {
	sh.rec.Route, sh.rec.RouteFrom = nil, ""
	wm.report(sh, "Star Map", line, true)
}

// routeLine is sh's route for the Star Map: "then Far Ridge (FTL), Cold
// Harbour (regular speed)", "" with none.
func (wm *WorldManager) routeLine(sh *playerShip) string {
	if sh == nil || len(sh.rec.Route) == 0 {
		return ""
	}
	c := wm.Campaign
	line := "then " // DRAFT
	for i, st := range sh.rec.Route {
		if i > 0 {
			line += ", "
		}
		line += fmt.Sprintf("%s (%s)", c.KnownName(c.Locations[st.To]), modeName(st.Mode))
	}
	return line
}

// vmRoute is a ship's stops for the vmtest state: "sys_4 ftl", in order.
func vmRoute(sh *playerShip) []any {
	out := []any{}
	for _, st := range sh.rec.Route {
		out = append(out, st.To+" "+st.Mode)
	}
	return out
}
