package campaign

import "fmt"

// The player's own ship lost, and reclaimed (docs/brainstorm/
// ship_combat_plan.md, stage 3, piece 3). Shot to no hull she begins to come
// apart (Ship.Apart, the ticks left), and if no hull is mended in time she
// breaks up and is a wreck where she was: nobody's, with a deck there as any
// ship taken and left has, and marked Lost. What a wreck of a rival's is
// (ship_wreck.go) she is too, but that she keeps who she is: her names (the
// settlement's too, so her hold and what was built aboard are still hers),
// her awake limit, her log and the damage done to her. Reclaimed at the helm
// she is that ship again. What happens to her deck and to those aboard is
// the game's (internal/game, ship_lost.go).

// LoseShip makes s, a ship of the player's that broke up with asleep people
// in her pods, a wreck at her place, and returns her deck there. The game
// takes her off the player first, so she has no owner.
func (c *Campaign) LoseShip(s *Ship, asleep int) (*Location, error) {
	switch {
	case s == nil || !s.Deck || s.Owner != OwnerNone || s.Fleet != nil:
		return nil, fmt.Errorf("not a ship of the player's let go")
	case s.LocationID == "" || c.Locations[s.LocationID] == nil:
		return nil, fmt.Errorf("she is at no place")
	}
	at := c.Locations[s.LocationID]
	deck := &Location{
		ID: s.ID, Name: s.Title + " wreck", Kind: EncounterKind, MapID: "boarding", ScenarioID: "boarding", // DRAFT the name
		X: at.X, Y: at.Y, Identified: true, Visited: true,
		Summary:  "What is left of your ship: no hull, no drive." + asleepLine(asleep) + " Whoever takes her helm has her again.", // DRAFT
		Boarding: &Boarding{FleetID: s.ID, Built: true, Taken: true},
		// A party aboard is of her own settlement: her hold and racks are
		// theirs to use before they have her helm.
		SettlementName: s.Name,
	}
	c.Locations[deck.ID] = deck
	s.Apart, s.HullLost, s.HullPast = 0, s.FullHull(), 0
	s.Wreck, s.Lost, s.Asleep = true, true, asleep
	// Her drive is dead (decision 9), and what was wrong with it with it.
	s.NeedsDrive, s.DriveHurt, s.DriveWear = true, 0, 0
	return deck, nil
}

// asleepLine is who sleeps in a wreck, a sentence with a space before it
// ("" for nobody).
func asleepLine(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return " One still sleeps in her pods." // DRAFT
	}
	return fmt.Sprintf(" %d still sleep in her pods.", n) // DRAFT
}

// Reclaim makes the wreck s, which was the player's, theirs again, as she is:
// no hull, her drive dead, her names and her damage her own. It returns her
// deck as it was, for the game to move its level to the ship.
func (c *Campaign) Reclaim(s *Ship) (*Location, error) {
	if why := c.CanClaim(s); why != "" {
		return nil, fmt.Errorf("%s", why)
	}
	if !s.Lost {
		return nil, fmt.Errorf("she was never the player's")
	}
	deck := c.DeckOf(s)
	c.RecordLive("ship_reclaimed", c.ShipLocation(s), map[string]string{"ship": s.Title, "asleep": peopleAsleep(s.Asleep)})
	s.Owner = OwnerPlayer
	s.Wreck, s.Lost, s.Asleep = false, false, 0
	delete(c.Locations, deck.ID)
	return deck, nil
}

// RecordShipLost is the Legends line of s's end, with dead who went with her
// and asleep still in her pods.
func (c *Campaign) RecordShipLost(s *Ship, dead, asleep int) {
	c.RecordLive("ship_lost", c.ShipLocation(s), map[string]string{"ship": s.Title, "dead": peopleLost(dead), "asleep": peopleAsleep(asleep)})
}

func peopleLost(n int) string {
	switch n {
	case 0:
		return "Nobody was lost with her" // DRAFT
	case 1:
		return "One was lost with her" // DRAFT
	}
	return fmt.Sprintf("%d were lost with her", n) // DRAFT
}

func peopleAsleep(n int) string {
	switch n {
	case 0:
		return "nobody asleep in her pods" // DRAFT
	case 1:
		return "one asleep in her pods" // DRAFT
	}
	return fmt.Sprintf("%d asleep in her pods", n) // DRAFT
}

// LostShips is the wrecks that were the player's, in list order.
func (c *Campaign) LostShips() []*Ship {
	var out []*Ship
	for _, s := range c.ShipsOf(OwnerNone) {
		if s.Lost {
			out = append(out, s)
		}
	}
	return out
}
