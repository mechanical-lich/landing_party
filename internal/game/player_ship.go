package game

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// The player's ships as the game holds them (docs/brainstorm/
// multiple_ships_plan.md, stage 1; docs/developer/the_ship.md). Each ship
// of the player's in the campaign's list (campaign.Ship, Owner
// OwnerPlayer) with a deck has a level of its own, always in memory and
// parked, stepped in the background every frame; what the ship carries
// (the hold and its fuel, the shield, the drive, pods and sleepers, the
// vat, the people awake) are entities on it. A run has one ship today. A
// ship of another owner, or one with no deck, has no level here.
//
// Which ship a piece of code means is said where it is used:
//
//   - the ship in view (WorldManager.viewedShip): what the player's panels
//     show and act on, the Star Map's travel, the crew list, beaming, the
//     hold. A run opens on its first ship; nothing switches it yet (stage 2).
//   - the ship a level or a person belongs to (shipOfLevel, shipOfEntity):
//     the hooks the workers and the simulation call on a level.
//   - the ship on a journey (each ship's own Transit), and every ship
//     (wm.ships) for stepping, saving and counting.
//
// Where a ship is (campaign.Ship.LocationID) is apart from what the player
// is looking at (WorldManager.view).

// playerShip is one of the player's ships: the campaign's record of it and
// its level.
type playerShip struct {
	rec *campaign.Ship
	wm  *WorldManager
	ms  *MainState
	// orbitID is the loaded location the ship is in orbit of, "" while it
	// is adrift, in transit or not yet over a loaded level.
	orbitID string
	// staff is how well each post job's posts aboard were staffed at the
	// last look, stationTicks the ticks counted toward the next
	// (ship_posts.go). Not saved: looked at again within sample_ticks.
	staff        map[string]float64
	stationTicks int
	// air is what is kept of the ship's air between looks (air.go).
	air deckAir
	// gunLoad is how far each gun aboard has loaded, in ticks, by its
	// place; gunsDry that the crew were told the munitions ran out
	// (ship_guns.go). Not saved: a gun loads again after a load.
	gunLoad map[[3]int]float64
	gunsDry bool
	// firstLoad is the guns still loaded from before the fight
	// (GunKind.Loaded), by their place. Not saved.
	firstLoad map[[3]int]bool
	// gunCalled is who the order to fire called to the guns (nil: nobody);
	// gunCallWait counts the looks until somebody is looked for again.
	gunCalled   *ecs.Entity
	gunCallWait int
	// moreGunners is who a fight called to the guns the first cannot work;
	// bridgeCalled the Pilot and the Sensors officer called to their posts;
	// fightCallWait as gunCallWait for both (fight_crew.go). Not saved.
	moreGunners   []*ecs.Entity
	bridgeCalled  []*ecs.Entity
	fightCallWait int
	// patchCalled is who a fight called to patch, patchCallWait as
	// gunCallWait; suitWait is the looks before each is sent for their
	// outfit, or to stow it, again (ship_fight.go). Not saved.
	patchCalled   *ecs.Entity
	patchCallWait int
	suitWait      map[*ecs.Entity]int
	// emergencies is what was wrong aboard at a fight's last look, by kind
	// (emergencies.go); nil before the first. Not saved.
	emergencies map[string]emergency
	// mendCalled is who a fight called to mend its damage, mendCallWait as
	// gunCallWait.
	mendCalled   *ecs.Entity
	mendCallWait int
	// holdCalled is who was put to holding her together while she comes
	// apart, podRun that everyone was sent to the pods, and podless who awake
	// aboard has none to go to, at the last look (ship_lost.go). Not saved.
	holdCalled *ecs.Entity
	// holdSeen is who they are and how far the work was, holdSince the
	// clock then; holdTried who got nowhere with it.
	holdSeen  string
	holdSince int
	holdTried map[*ecs.Entity]bool
	podRun    bool
	podless   []string
}

// shipView is what the player is looking at, which is not where any ship
// is: the ship in view, whose panels and orders the player has (the
// ship's own deck, or its hold, crew and travel from the dashboard and the
// Star Map), and the world viewed, if any (the planet the ship in view is
// over, or one reached by remote command). Not saved: a run opens on its
// first ship and no world.
type shipView struct {
	// ship is the ID of the ship in view.
	ship string
	// world is the planet the viewer is on ("" on a ship or the
	// dashboard): kept loaded while viewed (view.go).
	world string
}

// level is the ship's level, nil before it is built.
func (sh *playerShip) level() *world.Level {
	if sh == nil || sh.ms == nil {
		return nil
	}
	return sh.ms.level
}

// record is the campaign's record of the ship, nil for no ship.
func (sh *playerShip) record() *campaign.Ship {
	if sh == nil {
		return nil
	}
	return sh.rec
}

// transit is the ship's journey under way, nil while it is at a place.
func (sh *playerShip) transit() *campaign.Transit {
	if r := sh.record(); r != nil {
		return r.Transit
	}
	return nil
}

// state is the ship's MainState, nil before it is built.
func (sh *playerShip) state() *MainState {
	if sh == nil {
		return nil
	}
	return sh.ms
}

// orbit is the loaded location the ship is in orbit of ("" none).
func (sh *playerShip) orbit() string {
	if sh == nil {
		return ""
	}
	return sh.orbitID
}

// name is the ship's own settlement: its task queue and the owner of its
// hold.
func (sh *playerShip) name() string {
	if sh == nil {
		return ""
	}
	return sh.rec.Name
}

// hull is the make the ship's level was built to (a claimed ship's, its
// people's hull as it stands: ship_claim.go).
func (sh *playerShip) hull() *ship.Hull {
	if sh == nil {
		return ship.Colony()
	}
	return sh.hullOn(sh.level())
}

// colonists are the colony workers aboard the ship: the people awake.
func (sh *playerShip) colonists() []*ecs.Entity {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	colony := sh.name()
	var out []*ecs.Entity
	for _, e := range lvl.Entities {
		if components.IsColonyWorker(e, colony) {
			out = append(out, e)
		}
	}
	return out
}

// has reports whether e lives on the ship's level.
func (sh *playerShip) has(e *ecs.Entity) bool {
	lvl := sh.level()
	if lvl == nil || e == nil {
		return false
	}
	for _, se := range lvl.Entities {
		if se == e {
			return true
		}
	}
	return false
}

// errNoShip is the answer to a ship's order in a run with no ship.
var errNoShip = fmt.Errorf("there is no ship") // DRAFT

// viewedShip is the ship in view (shipView.ship); nil in a run with none.
func (wm *WorldManager) viewedShip() *playerShip {
	if wm == nil {
		return nil
	}
	return wm.shipByID(wm.view.ship)
}

// shipByID is the player's ship id, nil when there is none.
func (wm *WorldManager) shipByID(id string) *playerShip {
	for _, sh := range wm.ships {
		if sh.rec.ID == id {
			return sh
		}
	}
	return nil
}

// shipOfLevel is the ship whose level lvl is, nil when lvl is no ship's.
func (wm *WorldManager) shipOfLevel(lvl *world.Level) *playerShip {
	if wm == nil || lvl == nil {
		return nil
	}
	for _, sh := range wm.ships {
		if sh.level() == lvl {
			return sh
		}
	}
	return nil
}

// shipOfState is the ship whose MainState ms is, nil when it is no ship's.
func (wm *WorldManager) shipOfState(ms *MainState) *playerShip {
	if wm == nil || ms == nil {
		return nil
	}
	for _, sh := range wm.ships {
		if sh.ms == ms {
			return sh
		}
	}
	return nil
}

// isShipState reports whether ms is one of the player's ships.
func (wm *WorldManager) isShipState(ms *MainState) bool { return wm.shipOfState(ms) != nil }

// shipOfEntity is the ship e is aboard, nil when it is on none.
func (wm *WorldManager) shipOfEntity(e *ecs.Entity) *playerShip {
	if wm == nil {
		return nil
	}
	for _, sh := range wm.ships {
		if sh.has(e) {
			return sh
		}
	}
	return nil
}

// shipOrbiting is the ship in orbit of the loaded location id, nil when
// none is.
func (wm *WorldManager) shipOrbiting(id string) *playerShip {
	if wm == nil || id == "" {
		return nil
	}
	for _, sh := range wm.ships {
		if sh.orbitID == id {
			return sh
		}
	}
	return nil
}

// ensureShips gives a campaign built by hand the one ship of the player's a
// run that flies one has (a generated one has it from GenerateCampaignOpts;
// a run with no ship, shiplessRun, gets none, nor does one that had a ship
// and lost it: its ship counter has counted) and names any ship of the
// player's that has no name yet.
func ensureShips(c *campaign.Campaign) {
	if c == nil {
		return
	}
	if len(c.ShipsOf(campaign.OwnerPlayer)) == 0 && c.ShipSeq == 0 && !shiplessRun() {
		s := c.AddShip(campaign.OwnerPlayer, "")
		s.Deck = true // no awake limit: as a campaign built by hand always had
	}
	for i, s := range c.ShipsOf(campaign.OwnerPlayer) {
		if s.Name == "" {
			s.Name = shipNameFor(c, i)
		}
		if s.Title == "" {
			s.Title = shipTitleFor(c, i) // its own name (stage 2)
		}
	}
}

// shipNameFor is the i'th ship's settlement name: the colony's, " Ship",
// and its number from the second on, so each ship's task queue and hold
// are its own in the global, name-keyed settlement lookup.
func shipNameFor(c *campaign.Campaign, i int) string {
	name := campaignColonyName(c) + " Ship"
	if i > 0 {
		name += fmt.Sprintf(" %d", i+1)
	}
	return name
}
