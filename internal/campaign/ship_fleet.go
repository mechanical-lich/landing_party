package campaign

import (
	"fmt"
	"strings"
)

// A faction's ship in the one list (multiple_ships_plan.md, "Every ship in
// the one list: design"). A ship a faction flies is an entry of
// Campaign.Ships whose Owner is its presence's faction and whose Fleet is
// its faction part: the presence it carries and its day-based flight, a
// Fleet of kind "ship" as before. Campaign.Fleets keeps what is flown by
// days and is not a ship: the eggs a launcher fires.
//
// Every fleet, egg or ship, is numbered by FleetSeq when it is made ("fl12"
// is 12) and nothing reorders either list, so walking the eggs and the
// ships' fleets merged by number (Flights) is the order the one Fleets
// list had: the daily step, interception and the Star Map keep it.

// Flights is every fleet, the eggs and the ships' fleets, in fleet order.
func (c *Campaign) Flights() []*Fleet {
	if c == nil {
		return nil
	}
	ships := c.FactionShips()
	out := make([]*Fleet, 0, len(c.Fleets)+len(ships))
	i, j := 0, 0
	for i < len(c.Fleets) || j < len(ships) {
		if j >= len(ships) || i < len(c.Fleets) && fleetNum(&c.Fleets[i]) < fleetNum(ships[j]) {
			out = append(out, &c.Fleets[i])
			i++
			continue
		}
		out = append(out, ships[j])
		j++
	}
	return out
}

// FactionShips is the faction parts of the ships a faction flies, in list
// order (which is fleet order).
func (c *Campaign) FactionShips() []*Fleet {
	if c == nil {
		return nil
	}
	var out []*Fleet
	for _, s := range c.Ships {
		if s.Fleet != nil {
			out = append(out, s.Fleet)
		}
	}
	return out
}

// AddFleet adds f, numbered by the caller (its ID from FleetSeq): a ship
// (Kind "ship") becomes an entry of the ship list owned by its presence's
// faction, anything else goes to Fleets. It returns the fleet as held.
func (c *Campaign) AddFleet(f Fleet) *Fleet {
	if f.Kind != FleetShip {
		c.Fleets = append(c.Fleets, f)
		return &c.Fleets[len(c.Fleets)-1]
	}
	fl := &f
	s := &Ship{ID: f.ID, Owner: f.Presence.Faction, Fleet: fl}
	c.Ships = append(c.Ships, s)
	c.RefreshShipMake(fl)
	return fl
}

// FleetByID is fleet id, egg or ship, nil when there is none.
func (c *Campaign) FleetByID(id string) *Fleet {
	if s := c.ShipByID(id); s != nil && s.Fleet != nil {
		return s.Fleet
	}
	if c == nil {
		return nil
	}
	for i := range c.Fleets {
		if c.Fleets[i].ID == id {
			return &c.Fleets[i]
		}
	}
	return nil
}

func (c *Campaign) fleetByID(id string) *Fleet { return c.FleetByID(id) }

// ShipOfFleet is the entry whose faction part f is, nil for an egg.
func (c *Campaign) ShipOfFleet(f *Fleet) *Ship {
	if c == nil || f == nil || f.Kind != FleetShip {
		return nil
	}
	for _, s := range c.Ships {
		if s.Fleet == f {
			return s
		}
	}
	return nil
}

// RemoveFleet drops fleet id: an egg from Fleets, a ship from the list.
func (c *Campaign) RemoveFleet(id string) {
	c.removeFleets(func(f *Fleet) bool { return f.ID == id })
}

// removeFleets drops every fleet gone reports, keeping the order of both
// lists. A ship's entry goes with its fleet.
func (c *Campaign) removeFleets(gone func(f *Fleet) bool) {
	kept := c.Fleets[:0]
	for i := range c.Fleets {
		if !gone(&c.Fleets[i]) {
			kept = append(kept, c.Fleets[i])
		}
	}
	c.Fleets = kept
	if len(c.Fleets) == 0 {
		c.Fleets = nil // as a save reads it back
	}
	ships := c.Ships[:0]
	for _, s := range c.Ships {
		if s.Fleet == nil || !gone(s.Fleet) {
			ships = append(ships, s)
		} else if loc := c.DeckOf(s); loc != nil {
			delete(c.Locations, loc.ID) // its deck goes with it
		}
	}
	for i := len(ships); i < len(c.Ships); i++ {
		c.Ships[i] = nil
	}
	c.Ships = ships
}

// ShipPlace is where s is: a ship flown by ticks, its LocationID; a ship a
// faction flies, from its flight: the encounter it is held at while
// boarded, the site it is landed on, the place it waits over once its
// flight is done (a mothership in orbit, a ship docked at it, a ship over
// a loaded site), and none while under way (decision 10).
func (c *Campaign) ShipPlace(s *Ship) string {
	if s == nil {
		return ""
	}
	f := s.Fleet
	if f == nil {
		return s.LocationID
	}
	switch {
	case f.BoardedAt != "":
		return f.BoardedAt
	case f.Landed():
		return f.LandedID
	case c != nil && c.StarTime() >= float64(f.ArriveDay):
		return f.ToID
	}
	return ""
}

// fleetClass is a faction ship's class, as a boarding names it: the tier's
// name, "mothership", or "scout".
func fleetClass(d *Doctrine, f *Fleet) string {
	class := "scout"
	if f.Mothership {
		class = "mothership"
	} else if d != nil {
		if n := strings.ToLower(d.TierName(f.ShipTier)); n != "" {
			class = n
		}
	}
	return class
}

// shipClass is f's class as its deck and wreck are stamped: a human
// rival's vessel's crashed_ship class (expedition_setup_plan.md, stage 4),
// else fleetClass.
func (c *Campaign) shipClass(d *Doctrine, f *Fleet) string {
	if v := c.rivalVessel(f); v != nil && !f.Mothership {
		return v.Rival.Class
	}
	return fleetClass(d, f)
}

// RefreshShipMake sets the make of f's entry from its class: a saucer for
// a doctrine that flies saucers (its mothership aside), else the class.
// Called where a ship is made and where its tier rises.
func (c *Campaign) RefreshShipMake(f *Fleet) {
	s := c.ShipOfFleet(f)
	if s == nil {
		return
	}
	d := LoadFactionData().Doctrine(f.Presence.Doctrine)
	mk := fleetClass(d, f)
	if v := c.rivalVessel(f); v != nil {
		mk = v.Rival.Make // a human rival's vessel (stage 4): "warship", "colony ship"
	}
	if d != nil && d.Ships != nil && d.Ships.Marker == "saucer" && !f.Mothership {
		mk = "saucer"
	}
	s.Make = mk
}

// checkShips holds the list's rules on a campaign read from disk: IDs
// unique, a ship with a Fleet a faction's (never the player's) and its
// fleet's ID its own, no ship flown both ways, and no ship in Fleets.
func (c *Campaign) checkShips() error {
	seen := map[string]bool{}
	for _, s := range c.Ships {
		if s == nil {
			return fmt.Errorf("ships: an empty entry")
		}
		if seen[s.ID] {
			return fmt.Errorf("ships: %s twice", s.ID)
		}
		seen[s.ID] = true
		if f := s.Fleet; f != nil {
			switch {
			case s.Owner == OwnerPlayer:
				return fmt.Errorf("ships: %s is the player's and has a fleet", s.ID)
			case f.ID != s.ID || f.Kind != FleetShip:
				return fmt.Errorf("ships: %s carries fleet %s (%s)", s.ID, f.ID, f.Kind)
			case s.Transit != nil:
				return fmt.Errorf("ships: %s has a fleet and a journey", s.ID)
			}
		}
		if s.Derelict != nil && (s.Owner != OwnerNone || s.Fleet != nil || s.Transit != nil) {
			return fmt.Errorf("ships: derelict %s has an owner, a fleet or a journey", s.ID)
		}
	}
	for i := range c.Fleets {
		if c.Fleets[i].Kind == FleetShip {
			return fmt.Errorf("fleets: %s is a ship outside the ship list", c.Fleets[i].ID)
		}
	}
	return nil
}
