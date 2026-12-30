package campaign

import "fmt"

// A ship finished, and the wreck she leaves (docs/brainstorm/
// ship_combat_plan.md, stage 3, piece 2). A ship crippled in a fight is
// never lost by it. If the player goes on firing, what hits take past the
// last of her hull is counted (Ship.HullPast), and at finish_hull she breaks
// up: her crew die with her, her faction has her no more, and she is a wreck
// (Ship.Wreck) where she was held, with no owner. Nothing in the daily step
// walks a ship with no fleet, so she waits there for as long as it takes.
// She is claimed as any ship with no owner is (ClaimShip); her own drive is
// dead, as a derelict's (NeedsDrive). What happens to her deck and to those
// aboard is the game's (internal/game, ship_finish.go).

// BreaksUp reports s shot far enough past the last of her hull to come apart.
func (s *Ship) BreaksUp() bool {
	return s.Crippled() && s.HullPast >= max(TravelCfg().Stations.Guns.Fight.FinishHull, 1)
}

// BreakUp makes s, a ship a faction flies, held where the player's ship met
// her, a wreck there: the end of her fleet as when she is taken (dropFleet),
// with a Legends line of its own. Her crew are dead by the game's hand.
func (c *Campaign) BreakUp(s *Ship) error {
	deck := c.DeckOf(s)
	switch {
	case deck == nil || s.Fleet == nil || s.Fleet.BoardedAt == "":
		return fmt.Errorf("she is not held anywhere")
	case s.Fleet.Mothership:
		return fmt.Errorf("a mothership is past this")
	}
	was, d := deck.Name, LoadFactionData().Doctrine(deck.Boarding.Doctrine)
	c.dropFleet(s.Fleet)
	deck.Boarding.Taken = true                                                                                                              // nobody left to count
	deck.Name = was + " wreck"                                                                                                              // DRAFT
	deck.Summary = "What is left of a ship you finished: no hull, no air, a dead FTL drive, nobody aboard. Whoever takes her helm has her." // DRAFT
	s.Wreck, s.NeedsDrive = true, true
	if f := c.Fight; f != nil && f.EnemyID == s.ID && !f.On() {
		f.Ended = FightFinished
	}
	if d != nil {
		c.recordFaction("faction_ship_destroyed", c.ShipLocation(s), nil, d, map[string]string{"ship": was})
	}
	return nil
}
