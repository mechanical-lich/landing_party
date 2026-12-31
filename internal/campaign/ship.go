package campaign

import "fmt"

// The campaign's ships (docs/brainstorm/multiple_ships_plan.md, stage 1
// and the owner's decision 9): one list for every ship in the game, each
// with an owner. It holds the player's ships (the human ship, a grey
// player's saucer) and, since the follow-up "every ship in the one list",
// every faction's ship (rival expeditions' ships, the greys' scouts,
// warships and motherships, an observer run's expedition), each carrying
// its faction part as Fleet (ship_fleet.go), and the derelicts adrift,
// entries with no owner carrying a Derelict part (derelict_adrift.go;
// getting_a_ship_plan.md, stage 3).
//
// What is common to every ship is here: who owns it, what make it is,
// where it is and its journey. A ship may have a deck of its own (Deck): a
// level the game builds and keeps, where what it carries lives as entities
// (the hold, fuel, the shield, pods and sleepers, the vat, the people
// awake), and the parts that only a ship with a deck has (its awake limit,
// its damage from the crossing, its Patch kits). A ship with no deck is a
// record with a place and a journey, as a rival's ship is today. What the
// expedition knows and owes (research, the Encyclopedia, Legends, quests,
// the clock) stays on the Campaign.
//
// Where a ship is (Ship.LocationID) is not what the player is looking at:
// the game keeps its own view (internal/game, WorldManager.view).

// Ship owners.
const (
	// OwnerPlayer is the player's expedition (PlayerFaction's key).
	OwnerPlayer = PlayerFaction
	// OwnerNone is nobody: a ship adrift, there to be claimed.
	OwnerNone = ""
)

// Ship is one ship in the campaign's list. Saved in Campaign.Ships.
type Ship struct {
	// ID names the ship for the game and the save; ShipSeq numbers them.
	ID string `json:"id"`
	// Owner is who the ship is: OwnerPlayer, a faction's key, or OwnerNone.
	Owner string `json:"owner"`
	// Make is what the ship was built as: the ship package's hull id for a
	// hull ("" the colony's hull; a saucer race's ship is laid by its
	// doctrine, not by make).
	Make string `json:"make,omitempty"`
	// Name names the ship. For a ship with a deck it is also the ship's
	// own settlement aboard (its task queue and the owner of its hold); the
	// game names a ship that has none when it first builds its level.
	Name string `json:"name,omitempty"`
	// Title is the ship's own name for the player ("Patient Heron"), apart
	// from Name, its settlement's (multiple_ships_plan.md, stage 2). The
	// game gives a ship of the player's one from lore's ship names, seeded
	// by the campaign and the ship.
	Title string `json:"title,omitempty"`
	// LocationID is where the ship is; "" while it is under way (Transit,
	// whose From is the place it left): a ship travelling is at neither end
	// (owner, 2026-12-13). ShipXY is where it is along the way. A ship with
	// a Fleet leaves it "": its place comes from its flight (ShipPlace).
	LocationID string `json:"location_id"`
	// Transit is the ship between two locations, nil while it is at one
	// (transit.go, ftl_travel_plan.md).
	Transit *Transit `json:"transit,omitempty"`
	// Fleet is a ship a faction flies (ship_fleet.go): its presence (crew,
	// hold, techs) and its day-based flight, stepped by the daily step. A
	// ship has a Fleet or a Transit, never both; the player's ships have no
	// Fleet. Its ID is the ship's.
	Fleet *Fleet `json:"fleet,omitempty"`

	// Deck reports a ship with a level of its own, which the game builds,
	// steps and saves beside the campaign. The fields below are a decked
	// ship's.
	Deck bool `json:"deck,omitempty"`
	// RosterCap is the most people that may be awake aboard (the awake
	// limit); 0 has none.
	RosterCap int `json:"roster_cap,omitempty"`
	// Opening is the ship's damage from the crossing (opening.go,
	// expedition_setup_plan.md stage 0); nil on a ship that is sound.
	Opening *Opening `json:"opening,omitempty"`
	// PatchKits is how many Patch orders aboard still come with their own
	// material: the guided first landing's breach (day length plan, after
	// the owner's review). Such an order starts with its cost delivered,
	// so it never takes the metal the player packs.
	PatchKits int `json:"patch_kits,omitempty"`

	// Derelict is a derelict adrift's own part (derelict_adrift.go): what
	// its deck is built from. Only a ship with no owner and no fleet has
	// one; claimed, it goes.
	Derelict *Derelict `json:"derelict,omitempty"`

	// NeedsDrive: the ship jumps by FTL only with a running FTL drive
	// aboard (getting a ship, decisions 21 and 22): a hull launched from a
	// shipyard, a derelict claimed (its own drive is dead; a failed
	// hop's derelict's is what failed), and a wreck, from when she breaks
	// up. A claimed rival's hull flew under its own drive and has none of
	// this.
	NeedsDrive bool `json:"needs_drive,omitempty"`

	// Route is the stops a ship of the player's flies after the journey
	// under way, leg after leg (ship_orders.go; multiple_ships_plan.md,
	// decision 18); RouteFrom is where the route began, for Return.
	Route     []RouteStop `json:"route,omitempty"`
	RouteFrom string      `json:"route_from,omitempty"`
	// Reports is the ship's log, oldest first (decision 20).
	Reports []ShipReport `json:"reports,omitempty"`

	// DriveWear is how far the drive's condition has drifted down from 100
	// with days under way (ship_stations_plan.md, stage 2a: upkeep): an
	// Engineer at the engine room holds it up; with none it settles at the
	// tuning's floor. 0 is a drive in full condition.
	DriveWear float64 `json:"drive_wear,omitempty"`
	// AirWear is how far life support's condition has worn down from 100 with
	// the people awake aboard (ship_stations_plan.md, stage 2b): Life support
	// at the unit holds it up; with none it settles at the tuning's floor. 0
	// is life support in full condition.
	AirWear float64 `json:"air_wear,omitempty"`
	// DriveHurt, AirHurt and ShieldHurt are what hits in a fight have taken
	// off the drive's, life support's and the shield's condition and nobody
	// has mended (ship_combat_plan.md, stage 1, piece 2b): the first two
	// beside their wear, the last a part of what the shield is short of.
	// GunHurt is the guns', by their place ("x,y,z"). A ship that is not the
	// player's has DriveHurt for her engines and GunHurt by number (HerGun),
	// from shots aimed at them; claiming her wipes both.
	DriveHurt  float64            `json:"drive_hurt,omitempty"`
	AirHurt    float64            `json:"air_hurt,omitempty"`
	ShieldHurt float64            `json:"shield_hurt,omitempty"`
	GunHurt    map[string]float64 `json:"gun_hurt,omitempty"`
	// ShieldMend is the part of a point of the shield's condition an
	// Engineer has restored and not yet added to it.
	ShieldMend float64 `json:"shield_mend,omitempty"`
	// NavPlot is how well the navigation table was staffed when last
	// looked at (1 a Navigator, the cover share another), NavPlotAt when
	// (the lives clock): an FTL hop leaving within nav_plot_days of it is
	// plotted, so the crew may sleep through it. Spent by the hop.
	NavPlot   float64 `json:"nav_plot,omitempty"`
	NavPlotAt int     `json:"nav_plot_at,omitempty"`
	// FireOn is the ID of the ship this one's guns are ordered to fire on
	// ("" hold fire: ship_combat_plan.md, stage 1).
	FireOn string `json:"fire_on,omitempty"`
	// HullLost is how much of the hull (FullHull) hits
	// have taken, Hits how many landed and Holes how many hull tiles they
	// opened. Hits seeds the next hit's rolls.
	HullLost int `json:"hull_lost,omitempty"`
	Hits     int `json:"hits,omitempty"`
	Holes    int `json:"holes,omitempty"`
	// HullMax is the ship's whole hull when it is not the tuning's: her
	// class's, given with her deck (ship_fight.go). HitAt is where the last
	// hits landed on her deck.
	HullMax int      `json:"hull_max,omitempty"`
	HitAt   [][3]int `json:"hit_at,omitempty"`
	// HullPast is what hits have taken past the last of the hull, Wreck a
	// ship that broke up of it, until she is claimed (ship_wreck.go).
	HullPast int  `json:"hull_past,omitempty"`
	Wreck    bool `json:"wreck,omitempty"`
	// Apart is the ticks left before a ship of the player's, shot to no hull,
	// comes apart (0: she is not); any hull mended stops it. Lost is a wreck
	// that was the player's, until she is reclaimed, and Asleep how many
	// sleep in her pods (ship_lost.go).
	Apart  int  `json:"apart,omitempty"`
	Lost   bool `json:"lost,omitempty"`
	Asleep int  `json:"asleep,omitempty"`
}

// HullLeft is what is left of the ship's hull, never below 0.
func (s *Ship) HullLeft() int {
	return max(s.FullHull()-s.HullLost, 0)
}

// AddShip adds a ship of owner's at locID to the list and returns it.
func (c *Campaign) AddShip(owner, locID string) *Ship {
	c.ShipSeq++
	s := &Ship{ID: fmt.Sprintf("ship%d", c.ShipSeq), Owner: owner, LocationID: locID}
	c.Ships = append(c.Ships, s)
	return s
}

// DropShip takes ship id out of the list, whoever owns it. Its number is not
// given again.
func (c *Campaign) DropShip(id string) {
	kept := make([]*Ship, 0, len(c.Ships))
	for _, s := range c.Ships {
		if s.ID != id {
			kept = append(kept, s)
		}
	}
	c.Ships = kept
}

// ShipByID is the ship id, nil when there is none.
func (c *Campaign) ShipByID(id string) *Ship {
	if c == nil {
		return nil
	}
	for _, s := range c.Ships {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// ShipsOf is owner's ships, in list order.
func (c *Campaign) ShipsOf(owner string) []*Ship {
	if c == nil {
		return nil
	}
	var out []*Ship
	for _, s := range c.Ships {
		if s.Owner == owner {
			out = append(out, s)
		}
	}
	return out
}

// ShipsAt is the ships whose place is locID, whoever owns them (a ship
// under way is at no place).
func (c *Campaign) ShipsAt(locID string) []*Ship {
	if c == nil || locID == "" {
		return nil
	}
	var out []*Ship
	for _, s := range c.Ships {
		if c.ShipPlace(s) == locID {
			out = append(out, s)
		}
	}
	return out
}

// ShipAt reports whether a ship of owner's has locID as its place: for
// the player, what the crew see from orbit, where a location-bound quest
// moves on.
func (c *Campaign) ShipAt(owner, locID string) bool {
	for _, s := range c.ShipsAt(locID) {
		if s.Owner == owner {
			return true
		}
	}
	return false
}

// ShipLocation is where s is (nil for no ship or no place).
func (c *Campaign) ShipLocation(s *Ship) *Location {
	if c == nil || s == nil {
		return nil
	}
	return c.Locations[c.ShipPlace(s)]
}

// ShipXY is where s is on the Star Map: its place, or while under way its
// point along the journey by the share of it done. ok is false with no
// place and no journey.
func (c *Campaign) ShipXY(s *Ship) (x, y float64, ok bool) {
	if s == nil || c == nil {
		return 0, 0, false
	}
	if s.Fleet != nil {
		if loc := c.Locations[s.Fleet.BoardedAt]; loc != nil {
			return loc.X, loc.Y, true // held beside the ship that boarded it
		}
		x, y = s.Fleet.Pos(c.StarTime())
		return x, y, true
	}
	if t := s.Transit; t != nil {
		a, b := c.Locations[t.From], c.Locations[t.To]
		if a == nil || b == nil {
			return 0, 0, false
		}
		k := 0.0
		if t.Ticks > 0 {
			k = min(1, float64(t.Done)/float64(t.Ticks))
		}
		return a.X + (b.X-a.X)*k, a.Y + (b.Y-a.Y)*k, true
	}
	if loc := c.ShipLocation(s); loc != nil {
		return loc.X, loc.Y, true
	}
	return 0, 0, false
}

// ShipAdrift reports whether s sits in empty space with nothing to orbit or
// land on: the Wreck Site, the gate, or a derelict's place.
func (c *Campaign) ShipAdrift(s *Ship) bool {
	loc := c.ShipLocation(s)
	return loc != nil && (loc.Kind == AdriftKind || loc.Kind == GateKind || loc.Kind == DriftKind)
}

// InTransit reports a ship between locations.
func (s *Ship) InTransit() bool { return s != nil && s.Transit != nil }

// InTransitOf reports whether any of owner's ships is under way.
func (c *Campaign) InTransitOf(owner string) bool {
	for _, s := range c.ShipsOf(owner) {
		if s.InTransit() {
			return true
		}
	}
	return false
}
