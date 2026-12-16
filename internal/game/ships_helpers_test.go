package game

import "github.com/mechanical-lich/landing_party/internal/campaign"

// soleShip is the run's one ship in a test (stage 1 of
// multiple_ships_plan.md: a run has exactly one); it panics on more.
func soleShip(wm *WorldManager) *playerShip {
	if wm == nil || len(wm.ships) == 0 {
		return nil
	}
	if len(wm.ships) > 1 {
		panic("soleShip: the run has more than one ship")
	}
	return wm.ships[0]
}

// runShip is the player's one ship in the campaign in a test; nil for a campaign built by
// hand with none.
func runShip(c *campaign.Campaign) *campaign.Ship {
	mine := c.ShipsOf(campaign.OwnerPlayer)
	if len(mine) == 0 {
		return nil
	}
	if len(mine) > 1 {
		panic("runShip: the player has more than one ship")
	}
	return mine[0]
}

// placeShip puts the player's one ship at locID, adding it to a campaign
// built by hand that has none.
func placeShip(c *campaign.Campaign, locID string) *campaign.Ship {
	s := runShip(c)
	if s == nil {
		s = c.AddShip(campaign.OwnerPlayer, locID)
		s.Deck = true
	}
	s.LocationID = locID
	return s
}

// cancelJourney drops s's journey as if it had never left: back at the
// place it left (a ship under way is at neither end).
func cancelJourney(s *campaign.Ship) {
	if s.Transit != nil {
		s.LocationID, s.Transit = s.Transit.From, nil
	}
}
