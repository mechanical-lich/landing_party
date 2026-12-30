package campaign

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/history"
)

func TestInterceptionCrossingAndOrbit(t *testing.T) {
	c, f := interceptCampaign(t, 1, 0)
	e := c.DetectInterception("p1", "p2", 0, 8)
	if e == nil || e.FleetID != f.ID || e.At != "crossing" {
		t.Fatalf("the jump across the ship's path met %+v", e)
	}
	if !f.Known {
		t.Error("a ship met face to face is not known")
	}
	if c.DetectInterception("p1", "n", 0, 8) != nil {
		t.Error("a jump away from the ship's path met it")
	}
	// A mothership in orbit of the destination is met on arrival.
	d := greyDoctrine(t)
	ms := parkMothership(c, "greyish", d, map[string]bool{"p1": true, "n": true, "s": true})
	if ms == nil {
		t.Fatal("no mothership")
	}
	e = c.DetectInterception("p1", ms.ToID, 0, 1)
	if e == nil || !e.Mothership || e.At != "orbit" {
		t.Errorf("arriving under the mothership met %+v", e)
	}
}

// Every answer is drawn from the fleet's seed and the day: the same
// campaign answers the same way, and over seeds an evasion at a warship's
// catch chance both succeeds and fails. An evasion costs its tier's fuel; a
// failed one is a boarding.
func TestInterceptionDeterministicPerSeed(t *testing.T) {
	useRepoData(t) // before the first look at the data
	evaded, caught := 0, 0
	r := LoadFactionData().Intercept
	for seed := int64(1); seed <= 40; seed++ {
		var outcomes [2]string
		for k := 0; k < 2; k++ {
			c, _ := interceptCampaign(t, seed, 2)
			c.Encounter = c.DetectInterception("p1", "p2", 0, 8)
			e, err := c.AnswerEncounter(AnswerEvade)
			if err != nil {
				t.Fatal(err)
			}
			if e.FuelCost != r.EvadeFuel[2] {
				t.Errorf("a warship's evasion cost %d fuel, want %d", e.FuelCost, r.EvadeFuel[2])
			}
			if e.Outcome == "caught" && e.BoardingID == "" {
				t.Error("caught, but no boarding")
			}
			outcomes[k] = e.Outcome
		}
		if outcomes[0] != outcomes[1] {
			t.Fatalf("seed %d: %s then %s", seed, outcomes[0], outcomes[1])
		}
		if outcomes[0] == "evaded" {
			evaded++
		} else {
			caught++
		}
	}
	if evaded == 0 || caught == 0 {
		t.Errorf("over 40 seeds: %d evaded, %d caught; want both", evaded, caught)
	}
	t.Logf("warship evasions: %d evaded, %d caught", evaded, caught)
}

// Boarding gives the ship its own deck (decision 12; reached through a
// location of kind encounter with the ship's ID, its class from the tier)
// and holds the ship beside the player's, at the jump's destination
// (decision 14), while the deck is loaded; a crew of none left is the ship
// taken: the faction's fleet is gone, the ship stays there with no owner and
// its deck (decision 16), and Legends records it. Some left when the player
// leaves (the deck freezes), it goes on with them and its deck; boarded
// again, it is the same deck.
func TestInterceptionBoardAndTake(t *testing.T) {
	c, f := interceptCampaign(t, 3, 1)
	c.Encounter = c.DetectInterception("p1", "p2", 0, 8)
	e, err := c.AnswerEncounter(AnswerBoard)
	if err != nil || e.Outcome != "boarded" {
		t.Fatalf("board: %+v, %v", e, err)
	}
	b := c.Locations[e.BoardingID]
	if b == nil || b.ID != e.FleetID || b.Kind != EncounterKind || b.Boarding == nil || b.Boarding.Class != "freighter" || b.MapID != "boarding" {
		t.Fatalf("boarding location %+v", b)
	}
	if s := c.ShipOfFleet(f); s == nil || !s.Deck || c.DeckOf(s) != b || c.ShipPlace(s) != "p2" || b.X != c.Locations["p2"].X || b.Y != c.Locations["p2"].Y {
		t.Fatalf("the boarded ship is not held at p2 with its deck: %+v", s)
	}
	if c.FactionSiteOK(b, false) {
		t.Error("a boarded deck is a site factions may hold")
	}
	pos := f.ArriveDay
	c.StarDate += 3
	c.StepFactions(nil)
	if f = c.fleetByID(e.FleetID); f == nil || f.BoardedAt != "p2" || f.Landed() || f.ArriveDay != pos {
		t.Fatalf("the boarded ship moved on: %+v", f)
	}
	if c.ReconcileBoarding(b, 2) {
		t.Fatal("taken with two crew alive (before its deck was even built)")
	}
	b.Boarding.Built = true
	if c.ReconcileBoarding(b, 2) || c.fleetByID(e.FleetID).BoardedAt != "p2" || c.fleetByID(e.FleetID).Presence.Population != 2 {
		t.Fatal("two alive aboard: the ship should be held with two crew")
	}
	b.Colonists = 1
	if c.ReleaseBoarding(b) || c.fleetByID(e.FleetID).BoardedAt != "p2" {
		t.Fatal("released with the player's people aboard")
	}
	b.Colonists = 0
	if !c.ReleaseBoarding(b) || c.fleetByID(e.FleetID).BoardedAt != "" || c.DeckShown(b) || c.Locations[b.ID] != b {
		t.Fatal("left with two alive: the ship should go on with them, and its deck")
	}
	if c.ShipPlace(c.ShipOfFleet(f)) == "p2" {
		t.Error("a released ship still at the place it was held")
	}
	// Met and boarded again: the same deck, held where it is met now.
	c.Encounter = &Encounter{FleetID: f.ID, Faction: f.Presence.Faction, Doctrine: f.Presence.Doctrine, LocationID: "p1", Day: c.StarDate}
	e2, err := c.AnswerEncounter(AnswerBoard)
	if err != nil || e2.BoardingID != b.ID || c.Locations[b.ID] != b || !b.Boarding.Built || f.BoardedAt != "p1" || b.X != c.Locations["p1"].X {
		t.Fatalf("boarded again: %+v, %v; deck %+v", e2, err, b)
	}
	if !c.ReconcileBoarding(b, 0) {
		t.Fatal("not taken with its crew dead")
	}
	if c.fleetByID(e.FleetID) != nil {
		t.Error("a taken ship is still a fleet")
	}
	if s := c.ShipByID(e.FleetID); s == nil || s.Owner != OwnerNone || s.Fleet != nil || s.LocationID != "p1" || c.DeckOf(s) != b || !c.DeckShown(b) {
		t.Errorf("the taken ship did not stay with no owner and its deck: %+v", s)
	}
	if !hasEventType(c, "faction_ship_taken") || !hasEventType(c, "faction_boarded") {
		t.Error("no faction_boarded / faction_ship_taken Legends events")
	}
}

// Parley is offered to a neutral faction only.
func TestInterceptionParleyOnlyWhenNeutral(t *testing.T) {
	c, _ := interceptCampaign(t, 5, 0)
	c.Encounter = c.DetectInterception("p1", "p2", 0, 8)
	if c.CanParley(c.Encounter) {
		t.Fatal("the hostile greyish offer parley")
	}
	if _, err := c.AnswerEncounter(AnswerParley); err == nil {
		t.Fatal("parleyed with the hostile greyish")
	}
	c.SetStance("greyish", StanceNeutral, nil)
	e, err := c.AnswerEncounter(AnswerParley)
	if err != nil || e.Outcome != "parleyed" {
		t.Fatalf("parley when neutral: %+v, %v", e, err)
	}
	if !hasEventType(c, "faction_parley") {
		t.Error("no faction_parley event")
	}
	_ = history.StarDate(0)
}

// Taking a mothership is DestroyMothership.
func TestBoardingTheMothership(t *testing.T) {
	c, _ := interceptCampaign(t, 7, 0)
	d := greyDoctrine(t)
	ms := parkMothership(c, "greyish", d, map[string]bool{"p1": true, "n": true, "s": true})
	ms.Presence.Stockpile = map[string]int{"metal": 80}
	c.Encounter = c.DetectInterception("p1", ms.ToID, 0, 1)
	e, err := c.AnswerEncounter(AnswerBoard)
	if err != nil {
		t.Fatal(err)
	}
	b := c.Locations[e.BoardingID]
	if b.Boarding.Class != "mothership" {
		t.Errorf("class %q", b.Boarding.Class)
	}
	b.Boarding.Built = true
	if !c.ReconcileBoarding(b, 0) || c.Mothership("greyish") != nil {
		t.Fatal("the mothership survived its crew")
	}
	if s := c.ShipByID(b.ID); s == nil || s.Owner != OwnerNone || s.Make != "mothership" || c.ShipPlace(s) != e.LocationID {
		t.Errorf("the taken mothership did not stay with no owner: %+v", s)
	}
	if !hasEventType(c, "faction_mothership_lost") {
		t.Error("no faction_mothership_lost event")
	}
}
