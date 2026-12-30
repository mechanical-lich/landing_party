package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/research"
)

// Interception (phase D; the plan's Tier 3, "Interception";
// docs/developer/factions.md, "Interception"). A jump whose line passes
// within range of a faction ship in flight, or that arrives where a
// mothership (or a ship docked at it) is in orbit, meets that ship. The
// player answers: evade (fuel, and it may fail), board (a fight on the
// ship's own deck: an encounter location built from crashed-ship sections),
// or parley (a neutral faction only). Every outcome is drawn from the
// fleet's seed and the day, so the same campaign answers the same way.

// EncounterKind is an encounter location's Kind: a boarded ship.
const EncounterKind = "encounter"

// Encounter answers.
const (
	AnswerEvade  = "evade"
	AnswerBoard  = "board"
	AnswerParley = "parley"
)

// InterceptRules is factions.json's intercept block.
type InterceptRules struct {
	Range         float64   `json:"range"`
	SamplesPerDay int       `json:"samples_per_day"`
	EvadeFuel     []int     `json:"evade_fuel"`
	CatchChance   []float64 `json:"catch_chance"`
}

// Encounter is a faction ship met in space.
type Encounter struct {
	FleetID  string `json:"fleet_id"`
	Faction  string `json:"faction"`
	Doctrine string `json:"doctrine"`
	// At is "crossing" (met in flight) or "orbit" (waiting at the
	// destination); LocationID the jump's destination; X, Y where it was.
	At         string           `json:"at"`
	LocationID string           `json:"location_id"`
	X          float64          `json:"x"`
	Y          float64          `json:"y"`
	Day        history.StarDate `json:"day"`
	// Tier is the ship's tier, -1 a mothership's (the rules' last entry).
	Tier       int  `json:"tier"`
	Mothership bool `json:"mothership,omitempty"`
	// Answer and Outcome once answered: Outcome is "evaded", "caught" (an
	// evasion that failed: boarded), "boarded", "fought" or "parleyed".
	Answer  string `json:"answer,omitempty"`
	Outcome string `json:"outcome,omitempty"`
	// FuelCost is what the answer cost (an evasion's fuel).
	FuelCost int `json:"fuel_cost,omitempty"`
	// BoardingID is the encounter location the boarding party lands on.
	BoardingID string `json:"boarding_id,omitempty"`
	// ShipID is the player's ship that met it (multiple_ships_plan.md,
	// stage 2): the ship that answers, pays an evasion's fuel and is
	// boarded. "" for none recorded (the ship in view answers).
	ShipID string `json:"ship_id,omitempty"`
	// Sensed is how well the sensor console of the ship that met it was
	// staffed then (ship_stations_plan.md, stage 2a): 2 by a Sensors
	// officer (the Contact popup tells its crew and what it carries), 1 by
	// another bridge officer standing in (its crew), 0 nobody.
	Sensed int `json:"sensed,omitempty"`
}

// Pending reports an encounter awaiting an answer.
func (e *Encounter) Pending() bool { return e != nil && e.Answer == "" }

// ruleIndex is the encounter's index into the rules' per-tier lists.
func (e *Encounter) ruleIndex(n int) int {
	if n == 0 {
		return 0
	}
	if e.Mothership {
		return n - 1
	}
	return min(max(e.Tier, 0), n-1)
}

// EvadeFuel is the fuel an evasion costs.
func (e *Encounter) EvadeFuel() int {
	r := LoadFactionData().Intercept
	if len(r.EvadeFuel) == 0 {
		return 0
	}
	return r.EvadeFuel[e.ruleIndex(len(r.EvadeFuel))]
}

// FightTurns reports that fighting e would turn a neutral faction hostile
// for good: not one of the player's own group, which never turns.
func (c *Campaign) FightTurns(e *Encounter) bool {
	return e != nil && c.Stance(e.Faction) == StanceNeutral && !(c.Player != nil && c.SameGroup(e.Faction, c.Player.Faction))
}

// CanParley reports whether parley is offered: the faction is neutral.
func (c *Campaign) CanParley(e *Encounter) bool {
	return e != nil && c.Stance(e.Faction) == StanceNeutral
}

// DetectInterception is the ship a jump from fromID to toID starting on
// day and lasting days meets, nil for none: a ship already waiting in orbit
// of the destination (a mothership, or a ship docked at it) first, else the
// first ship in fleet order whose path comes within range of the jump's
// line at any sample (samples_per_day a day, positions by star time). Eggs
// are never met; landed ships are on the ground.
func (c *Campaign) DetectInterception(fromID, toID string, day history.StarDate, days int) *Encounter {
	from, to := c.Locations[fromID], c.Locations[toID]
	if from == nil || to == nil || fromID == toID {
		return nil
	}
	r := LoadFactionData().Intercept
	if r.Range <= 0 {
		return nil
	}
	ships := c.FactionShips()
	for _, f := range ships {
		if f.Kind == FleetShip && !f.Landed() && f.ToID == toID && (f.Mothership || f.FromID == toID) {
			return c.encounterWith(f, "orbit", toID, to.X, to.Y, day)
		}
	}
	samples := max(days, 1) * max(r.SamplesPerDay, 1)
	for _, f := range ships {
		if f.Kind != FleetShip || f.Landed() || f.Mothership || f.FromID == f.ToID {
			continue
		}
		for k := 0; k <= samples; k++ {
			share := float64(k) / float64(samples)
			t := float64(day) + share*float64(max(days, 1))
			px, py := from.X+(to.X-from.X)*share, from.Y+(to.Y-from.Y)*share
			fx, fy := f.Pos(t)
			if math.Hypot(fx-px, fy-py) <= max(r.Range+interceptRange(f.Presence.KnownTechs), 0) {
				return c.encounterWith(f, "crossing", toID, fx, fy, day)
			}
		}
	}
	return nil
}

func (c *Campaign) encounterWith(f *Fleet, at, toID string, x, y float64, day history.StarDate) *Encounter {
	f.Known = true // met face to face
	return &Encounter{
		FleetID: f.ID, Faction: f.Presence.Faction, Doctrine: f.Presence.Doctrine,
		At: at, LocationID: toID, X: x, Y: y, Day: day,
		Tier: c.EncounterTier(f), Mothership: f.Mothership,
	}
}

// EncounterTier is the intercept rules' entry for meeting f: a human
// rival's vessel's evade_index (stage 4), else its tier.
func (c *Campaign) EncounterTier(f *Fleet) int {
	if v := c.rivalVessel(f); v != nil {
		return v.Rival.EvadeIndex
	}
	return f.ShipTier
}

// encounterRNG is the draw for an encounter: the fleet's seed and the day.
func (c *Campaign) encounterRNG(e *Encounter) *rand.Rand {
	seed := c.Seed*7919 + int64(e.Day)*104729
	if f := c.fleetByID(e.FleetID); f != nil {
		seed += f.Presence.Seed * 1000003
	}
	return rand.New(rand.NewSource(seed))
}

// AnswerEncounter resolves the pending encounter with answer: an evasion
// costs EvadeFuel and is caught with the tier's catch_chance (then the ship
// is boarded anyway); a boarding builds the encounter location (the caller
// travels there); a parley (neutral only) lets both pass. It records a
// Legends line and returns the encounter. Deterministic for a campaign,
// fleet and day.
func (c *Campaign) AnswerEncounter(answer string) (*Encounter, error) {
	e := c.Encounter
	if !e.Pending() {
		return nil, fmt.Errorf("no encounter awaits an answer")
	}
	f := c.fleetByID(e.FleetID)
	d := LoadFactionData().Doctrine(e.Doctrine)
	if f == nil || d == nil {
		c.Encounter = nil
		return nil, fmt.Errorf("the ship is gone")
	}
	loc := c.Locations[e.LocationID]
	rng := c.encounterRNG(e)
	r := LoadFactionData().Intercept
	switch answer {
	case AnswerEvade:
		e.Answer, e.FuelCost = answer, e.EvadeFuel()
		chance := 0.0
		if len(r.CatchChance) > 0 {
			chance = r.CatchChance[e.ruleIndex(len(r.CatchChance))]
		}
		chance += interceptCatch(f.Presence.KnownTechs) // the greys' tractor lock
		if rng.Float64() >= chance {
			e.Outcome = "evaded"
			c.recordFaction("faction_evaded", loc, nil, d, nil)
			return e, nil
		}
		e.Outcome = "caught"
	case AnswerBoard:
		e.Answer, e.Outcome = answer, "boarded"
	case AnswerParley:
		if !c.CanParley(e) {
			return nil, fmt.Errorf("the %s will not talk", d.MorphAt(nil).Name)
		}
		e.Answer, e.Outcome = answer, "parleyed"
		c.recordFaction("faction_parley", loc, nil, d, nil)
		return e, nil
	case AnswerFight:
		class, ok := c.FightWith(e)
		if !ok || c.Fight.On() {
			return nil, fmt.Errorf("she cannot be fought") // DRAFT
		}
		e.Answer, e.Outcome = answer, "fought"
		e.BoardingID = c.newBoarding(e, f, d).ID // her deck, for the hits to land on
		c.beginFight(e, f, class)
		c.TurnedByFight(e.Faction, loc) // fired on, a neutral people is one no more
		return e, nil
	default:
		return nil, fmt.Errorf("unknown answer %q", answer)
	}
	// Boarded (or caught): the ship's deck becomes a location.
	b := c.newBoarding(e, f, d)
	e.BoardingID = b.ID
	c.recordFaction("faction_boarded", loc, nil, d, map[string]string{"ship": b.Name})
	return e, nil
}

// Boarding is what an encounter location holds: the boarded fleet.
type Boarding struct {
	FleetID  string `json:"fleet_id"`
	Faction  string `json:"faction"`
	Doctrine string `json:"doctrine"`
	Class    string `json:"class"` // crashed_ship's: scout, freighter, warship, mothership
	Crew     int    `json:"crew"`
	Built    bool   `json:"built,omitempty"`
	Taken    bool   `json:"taken,omitempty"` // every crew member dead
	// Derelict marks a derelict adrift's deck (derelict_adrift.go): no
	// crew, built from its ship's Derelict part.
	Derelict bool `json:"derelict,omitempty"`
}

// newBoarding gives the boarded ship its deck (multiple_ships_plan.md,
// decisions 12 to 17): the ship's own level, built once from its class
// with its crew and hold aboard, kept with the ship while it lives and
// walked onto again if it is boarded again. The game reaches a level
// through a Location, so the deck has one: Kind encounter, its ID the
// ship's, at the place where the ship is held; it is never a place of
// its own (DeckShown). The ship is held (Fleet.BoardedAt) at the place of
// the player's ship that met it, drawn beside it.
func (c *Campaign) newBoarding(e *Encounter, f *Fleet, d *Doctrine) *Location {
	c.EncounterSeq++
	place := e.LocationID
	if sh := c.ShipByID(e.ShipID); sh != nil && sh.Fleet == nil && c.ShipPlace(sh) != "" {
		place = c.ShipPlace(sh)
	}
	f.BoardedAt = place
	if s := c.ShipOfFleet(f); s != nil {
		s.Deck = true
		if s.HullMax == 0 {
			s.HullMax = TravelCfg().Stations.Guns.Rivals[c.shipClass(d, f)].Hull
		}
	}
	at := c.Locations[place]
	if loc := c.Locations[f.ID]; loc != nil && loc.Boarding != nil {
		if at != nil {
			loc.X, loc.Y = at.X, at.Y
		}
		return loc // boarded again: the same deck, as it was left
	}
	class := c.shipClass(d, f)
	word := class
	if v := c.rivalVessel(f); v != nil {
		word = v.Rival.Make // "Human expedition colony ship"
	}
	name := fmt.Sprintf("%s %s", d.MorphAt(nil).Singular, word)
	name = strings.ToUpper(name[:1]) + name[1:]
	loc := &Location{
		ID: f.ID, Name: name, Kind: EncounterKind, MapID: "boarding", ScenarioID: "boarding",
		Seed: f.Presence.Seed*31 + int64(c.EncounterSeq), X: e.X, Y: e.Y,
		Identified: true, Visited: true,
		Boarding: &Boarding{FleetID: f.ID, Faction: f.Presence.Faction, Doctrine: f.Presence.Doctrine,
			Class: class, Crew: max(f.Presence.Population, 1)},
	}
	if at != nil {
		loc.X, loc.Y = at.X, at.Y
	}
	c.Locations[loc.ID] = loc
	return loc
}

// DeckOf is ship s's deck location, nil when it has none.
func (c *Campaign) DeckOf(s *Ship) *Location {
	if c == nil || s == nil || !s.Deck || s.Owner == OwnerPlayer {
		return nil
	}
	if loc := c.Locations[s.ID]; loc != nil && loc.Boarding != nil {
		return loc
	}
	return nil
}

// DeckShip is the ship whose deck loc is, nil for any other location.
func (c *Campaign) DeckShip(loc *Location) *Ship {
	if loc == nil || loc.Boarding == nil {
		return nil
	}
	if s := c.ShipByID(loc.ID); s != nil && s.Deck {
		return s
	}
	return nil
}

// DeckShown reports whether deck location loc is reachable now: its ship
// is held by a boarding, or was taken and left with no owner, at a place,
// where the player's ship can go into orbit of the deck. A faction's ship
// going on with its deck is reached only by meeting it again.
func (c *Campaign) DeckShown(loc *Location) bool {
	s := c.DeckShip(loc)
	if s == nil || c.ShipPlace(s) == "" {
		return false
	}
	if s.Derelict != nil {
		// A derelict's deck is a row only while a ship of the player's is
		// at its place; its place is what the map shows.
		return c.DerelictFound(s) && c.ShipAt(OwnerPlayer, s.LocationID)
	}
	return s.Fleet == nil || s.Fleet.BoardedAt != ""
}

// ReconcileBoarding counts a boarded ship's crew back (alive on its deck):
// the fleet's crew is what is left, and none left is the ship taken: it is
// the faction's no more (a mothership by DestroyMothership's rule) and
// stays where it was held with no owner, its deck and hold as loot
// (decision 16). It reports whether the ship was taken now.
func (c *Campaign) ReconcileBoarding(loc *Location, alive int) bool {
	b := loc.Boarding
	if b == nil || b.Taken || !b.Built {
		return false
	}
	f := c.fleetByID(b.FleetID)
	if alive > 0 {
		if f != nil {
			f.Presence.Population = alive
		}
		return false
	}
	b.Taken = true
	d := LoadFactionData().Doctrine(b.Doctrine)
	if f != nil && f.Mothership {
		c.DestroyMothership(b.Faction, loc)
	} else if f != nil {
		c.dropFleet(f)
		if d != nil {
			c.recordFaction("faction_ship_taken", loc, nil, d, nil)
		}
	}
	return true
}

// dropFleet ends ship fleet f: a ship with a deck stays where it is held,
// with no owner and no fleet (decision 16); any other goes. It is the
// player's doing each time (taken, claimed, finished), so a human rival's
// mission is known to have ended with its ship.
func (c *Campaign) dropFleet(f *Fleet) {
	if r := c.RivalExpeditionOf(f.Presence.Faction); r != nil {
		r.LostDay = int(c.StarDate) + 1
	}
	s := c.ShipOfFleet(f)
	if s == nil || !s.Deck {
		c.RemoveFleet(f.ID)
		return
	}
	s.LocationID = c.ShipPlace(s)
	s.Owner, s.Fleet = OwnerNone, nil
}

// ReleaseBoarding lets a boarded ship go on with whoever is left, and its
// deck with it, when the player leaves the deck (the level freezes) with
// none of theirs aboard and without taking it. It reports whether it did.
func (c *Campaign) ReleaseBoarding(loc *Location) bool {
	if b := loc.Boarding; b != nil && !b.Taken && loc.Colonists == 0 {
		if f := c.fleetByID(b.FleetID); f != nil && f.BoardedAt != "" {
			f.BoardedAt = ""
			return true
		}
	}
	return false
}

// interceptCatch is what a ship's known develop entries add to the player's
// chance of being caught evading it (the greys' tractor lock; Tier 3 only).
func interceptCatch(techs []string) float64 {
	v := 0.0
	for _, k := range techs {
		if t, ok := research.GetTech(k); ok && t.Develop != nil && t.Develop.Intercept != nil {
			v += t.Develop.Intercept.CatchChance
		}
	}
	return v
}

// interceptRange is what a ship's known develop entries add to the range a
// jump meets it in flight at (the greys' cloak: negative; Tier 3 only).
func interceptRange(techs []string) float64 {
	v := 0.0
	for _, k := range techs {
		if t, ok := research.GetTech(k); ok && t.Develop != nil && t.Develop.Intercept != nil {
			v += t.Develop.Intercept.Range
		}
	}
	return v
}
