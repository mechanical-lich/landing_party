package game

import "github.com/mechanical-lich/landing_party/internal/campaign"

// A world under a ship out of sight may be frozen (multiple_ships_plan.md,
// stage 6, decision 23). A ship arriving at a world holds that world's level
// for as long as it stays in orbit, and a world costs 12 to 281 MB against a
// ship's 3.3; with several ships over several worlds the loaded-planet cap
// was never met. Now, past the cap, a world that only ships out of sight are
// over, with none of the player's people on it and nobody viewing it, is
// frozen like any other: the ship stays at the place with no level in orbit
// (orbitID ""), and the world is built again when that ship comes into view
// (orbitAgain), with a short load.

// freezableUnderShip reports whether the loaded world id may be frozen past
// the cap although a ship of the player's is over it: a world (no ship's
// deck, no derelict's), nobody of the player's on it (a worker, a robot, one
// of the young: anyone with a life), not viewed, and not under the ship in
// view.
func (wm *WorldManager) freezableUnderShip(id string) bool {
	c := wm.Campaign
	ms := wm.loaded[id]
	loc := c.Locations[id]
	if ms == nil || loc == nil || id == wm.view.world || !loc.HasSite() {
		return false
	}
	if loc.Kind == campaign.EncounterKind || loc.Boarding != nil || c.DeckShip(loc) != nil {
		return false
	}
	if vs := wm.viewedShip(); vs != nil && vs.orbitID == id {
		return false
	}
	if ms.level == nil || isStaffed(ms) || len(ms.people()) > 0 {
		return false
	}
	return true
}

// underShipVictim is the least recently visited world freezableUnderShip
// allows, "" with none.
func (wm *WorldManager) underShipVictim() string {
	victim := ""
	for id := range wm.loaded {
		if wm.inOrbit(id) && wm.freezableUnderShip(id) && (victim == "" || wm.lastVisit[id] < wm.lastVisit[victim]) {
			victim = id
		}
	}
	return victim
}

// orbitAgain puts sh back in orbit of the world at its place when that
// world was frozen while sh was out of sight: built from its file (or
// already loaded again), the landing cache forgotten, then the cap kept.
// Nothing for a ship already in orbit, under way, or at a place with no
// site.
func (wm *WorldManager) orbitAgain(sh *playerShip) error {
	if sh == nil || sh.orbitID != "" || sh.rec.InTransit() || sh.rec.LocationID == "" {
		return nil
	}
	id := sh.rec.LocationID
	loc := wm.Campaign.Locations[id]
	if !loc.HasSite() {
		return nil
	}
	ms := wm.loaded[id]
	if ms == nil {
		var err error
		if ms, err = wm.buildParked(id); err != nil {
			return err
		}
	}
	wm.setOrbit(sh, id, ms)
	orbit(ms)
	wm.forgetLanding(id)
	return wm.enforceLoadedCap()
}
