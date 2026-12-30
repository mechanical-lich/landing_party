package campaign

import "fmt"

// Claiming a ship (getting_a_ship_plan.md, section 2 and stage 1; the
// change of owner of multiple_ships_plan.md, "7. Changing an entry's
// owner"). A ship that is not the player's, whose deck the player's people
// are on (held by a boarding, or taken and left with no owner), is the
// player's once one of them takes its helm while the player's people able
// to fight on the deck outnumber its crew able to fight there (the owner:
// "Our crew onboard out numbers theirs and we take the helm. It does not
// need power or to be fully repaired."). The game counts and takes the
// helm; this is the change of owner on the entry.

// CanClaim reports why s cannot change hands to the player now ("" when it
// can): it must be a ship with a deck that is not the player's already.
func (c *Campaign) CanClaim(s *Ship) string {
	switch {
	case s == nil:
		return "there is no ship"
	case s.Owner == OwnerPlayer:
		return "it is yours already"
	case !s.Deck || c.DeckOf(s) == nil:
		return "nobody of yours is aboard"
	}
	return ""
}

// ClaimShip makes s the player's, keeping its ID, deck and hold: its Fleet
// is dropped (its faction's counts follow by themselves, being read off the
// list by owner; a mothership is lost to its faction by DestroyMothership's
// rule), its place is stored where it was held, it takes title as its own
// name, and one Legends line records it. The deck's location goes: the
// game holds a ship of the player's by the ship, not by a location. It
// returns the deck location as it was, for the game to move its level to
// the ship.
func (c *Campaign) ClaimShip(s *Ship, title string) (*Location, error) {
	if why := c.CanClaim(s); why != "" {
		return nil, fmt.Errorf("%s", why)
	}
	deck := c.DeckOf(s)
	var d *Doctrine
	if b := deck.Boarding; b != nil {
		d = LoadFactionData().Doctrine(b.Doctrine)
	}
	if f := s.Fleet; f != nil {
		if f.Mothership {
			c.DestroyMothership(f.Presence.Faction, deck) // its tiers freeze and its ships scatter
		} else {
			c.dropFleet(f)
		}
	}
	if s.Fleet != nil { // a mothership not found as its faction's (never expected)
		s.LocationID = c.ShipPlace(s)
		s.Fleet = nil
	}
	if deck.Boarding != nil {
		deck.Boarding.Taken = true
	}
	s.Owner, s.Title = OwnerPlayer, title
	s.DriveHurt, s.GunHurt = 0, nil // her own engines and guns were numbers: nothing aboard to mend them at
	s.HullPast, s.Wreck = 0, false  // a wreck is a ship again: no hull, and NeedsDrive stays (ship_wreck.go)
	s.HitAt = nil                   // where she was hit is of the deck as it was; the game may move it
	if s.Derelict != nil {
		// A derelict claimed is a ship of the player's, no longer adrift;
		// its place is empty space where she was found. Its drive is dead:
		// no FTL until one is built aboard (decision 22).
		s.Derelict = nil
		s.NeedsDrive = true
		if place := c.Locations[s.LocationID]; place != nil && place.Kind == DriftKind {
			place.Summary = "Empty space where the " + title + " was found adrift. Nothing to orbit, nothing to land on." // DRAFT
		}
	}
	if d != nil {
		c.recordFaction("faction_ship_claimed", deck, nil, d, map[string]string{"ship": title})
	}
	delete(c.Locations, deck.ID)
	return deck, nil
}
