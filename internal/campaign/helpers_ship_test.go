package campaign

// The player's ship on the galaxy map: the one ship, placing it, what it can
// see, and the first gate.

// soleShip is the run's one ship in a test (stage 1: a run has exactly
// one); nil for a campaign built by hand with none.
func soleShip(c *Campaign) *Ship {
	mine := c.ShipsOf(OwnerPlayer)
	if len(mine) == 0 {
		return nil
	}
	if len(mine) > 1 {
		panic("soleShip: the player has more than one ship")
	}
	return mine[0]
}

// shipPlace is where the run's one ship is ("" with none).
func shipPlace(c *Campaign) string {
	if s := soleShip(c); s != nil {
		return s.LocationID
	}
	return ""
}

// placeShip puts the run's one ship at locID, adding it to a campaign built
// by hand that has none.
func placeShip(c *Campaign, locID string) *Ship {
	s := soleShip(c)
	if s == nil {
		s = c.AddShip(OwnerPlayer, locID)
		s.Deck = true
	}
	s.LocationID = locID
	return s
}

// revealNear is the star-chart reward of n systems near the run's one
// ship.
func revealNear(c *Campaign, n int) []*Location {
	x, y, _ := c.ShipXY(soleShip(c))
	return c.RevealCharts(x, y, n)
}

// firstGate is the galaxy's first gate and its controls world.
func firstGate(c *Campaign) (gate, ctl *Location) {
	g := c.Gates()[0]
	return c.GateLocationOf(g), c.ControlsOf(g)
}
