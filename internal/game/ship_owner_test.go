package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
)

// Rivals' ships are entries of the campaign's one list of ships
// (multiple_ships_plan.md, "Every ship in the one list"); the game's ships,
// the Ships tab, the dashboard's lists and the colonies list are the
// player's alone.

// addRivalShip puts a mirror ship of crew landed on locID (in orbit of it,
// with landed false), as the campaign's own ships are made.
func addRivalShip(c *campaign.Campaign, locID string, landed bool) *campaign.Fleet {
	loc := c.Locations[locID]
	c.FactionSeq++
	c.FleetSeq++
	f := campaign.Fleet{
		ID: fmt.Sprintf("fl%d", c.FleetSeq), Kind: campaign.FleetShip,
		FromID: locID, ToID: locID, FromX: loc.X, FromY: loc.Y, ToX: loc.X, ToY: loc.Y,
		LaunchDay: c.FactionDay, ArriveDay: c.FactionDay,
		Presence: campaign.FactionPresence{ID: fmt.Sprintf("fp%d", c.FactionSeq), Faction: "mirror",
			Doctrine: campaign.RivalColonyDoctrine, Population: 3, LastShotDay: campaign.NeverFired},
	}
	if landed {
		f.LandedID, f.LandedDay = locID, c.FactionDay
	}
	return c.AddFleet(f)
}

// A rival's ship over the world the player's ship orbits, and another
// landed on the player's colony with no ship of the player's there: the
// player still has one ship, listed alone, with no other to move people
// to; the colony has no ship of the player's over it. A save keeps both
// rivals' entries and the game still holds one ship.
func TestRivalShipsAreNotThePlayers(t *testing.T) {
	w := newRemoteWorld(t, 42)
	wm, c := w.wm, w.c
	sh := soleShip(wm)
	over := addRivalShip(c, w.b, false)
	onColony := addRivalShip(c, w.a, true)
	if got := c.ShipsAt(w.b); len(got) != 2 {
		t.Fatalf("ships at the player's place: %d", len(got))
	}
	check := func(wm *WorldManager, when string) {
		t.Helper()
		if len(wm.ships) != 1 || wm.manyShips() || vmPlayerShips(wm) != nil || len(wm.shipsWith(soleShip(wm))) != 0 {
			t.Errorf("%s: the game holds %d ships", when, len(wm.ships))
		}
		if !wm.Campaign.ShipAt(campaign.OwnerPlayer, w.b) || wm.Campaign.ShipAt(campaign.OwnerPlayer, w.a) {
			t.Errorf("%s: ShipAt at b %v, at a %v", when, wm.Campaign.ShipAt(campaign.OwnerPlayer, w.b), wm.Campaign.ShipAt(campaign.OwnerPlayer, w.a))
		}
		d := NewDashboardState(wm.Campaign, wm)
		d.selectTabByID("ships")
		if sp, ok := d.tabs[d.active].panel.(*shipsPanel); !ok || len(sp.ids) != 1 || sp.ids[0] != soleShip(wm).rec.ID {
			t.Errorf("%s: the Ships tab lists %v", when, sp.ids)
		}
		for _, r := range newColoniesPanel(wm.Campaign, wm).rows {
			if r.ID == w.a && r.ShipHere {
				t.Errorf("%s: the colony is listed with a ship of the player's over it", when)
			}
		}
		for _, s := range newGlobalInventoryData(wm).collectSites() {
			if s.key == w.a && strings.Contains(s.label, "(") {
				t.Errorf("%s: the colony's inventory row reads %q", when, s.label)
			}
		}
		p := d.starMapPanel()
		p.refreshCrew()
		if len(p.shipEnts) != len(soleShip(wm).colonists()) {
			t.Errorf("%s: the Star Map lists %d aboard, the ship has %d", when, len(p.shipEnts), len(soleShip(wm).colonists()))
		}
	}
	check(wm, "in play")
	if sh.rec.Fleet != nil || c.ShipOfFleet(over).Owner != "mirror" {
		t.Fatal("owners mixed up")
	}
	loaded := saveAndLoad(t, wm)
	lc := loaded.Campaign
	if s := lc.ShipByID(over.ID); s == nil || s.Fleet == nil || lc.ShipPlace(s) != w.b || s.Owner != "mirror" {
		t.Fatalf("the rival over the player's world after a load: %+v", s)
	}
	if s := lc.ShipByID(onColony.ID); s == nil || s.Fleet == nil || !s.Fleet.Landed() || lc.ShipPlace(s) != w.a {
		t.Fatalf("the rival on the colony after a load: %+v", s)
	}
	check(loaded, "after a load")
}
