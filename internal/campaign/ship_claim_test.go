package campaign

import "testing"

// A held ship claimed is the player's on the same entry (getting a ship,
// stage 1): its ID, deck flag and make kept, its fleet dropped and its
// faction's ships one fewer, its place stored where it was held, its title
// the one given; its deck location goes, and Legends records it. A ship of
// the player's, or one with no deck aboard, cannot be claimed.
func TestClaimingAHeldShip(t *testing.T) {
	c, f := interceptCampaign(t, 3, 1)
	c.Encounter = c.DetectInterception("p1", "p2", 0, 8)
	e, err := c.AnswerEncounter(AnswerBoard)
	if err != nil {
		t.Fatal(err)
	}
	s := c.ShipOfFleet(f)
	mk, before := s.Make, len(c.FactionShips())
	if why := c.CanClaim(c.ShipsOf(OwnerPlayer)[0]); why == "" {
		t.Error("the player's own ship can be claimed")
	}
	s.DriveHurt, s.GunHurt = 100, map[string]float64{HerGun(0): 75}
	if _, err := c.ClaimShip(s, "Patient Heron"); err != nil {
		t.Fatal(err)
	}
	// A rival's hull flew under its own drive: no drive to build (decision 22).
	if s.ID != e.FleetID || s.Owner != OwnerPlayer || s.Fleet != nil || !s.Deck || s.Make != mk || s.Title != "Patient Heron" || s.LocationID != "p2" || s.NeedsDrive {
		t.Errorf("the claimed ship: %+v", s)
	}
	if s.DriveHurt != 0 || s.GunHurt != nil {
		t.Errorf("claimed with her engines at %.0f and guns %v", s.HerEngines(), s.GunHurt)
	}
	if c.FleetByID(s.ID) != nil || len(c.FactionShips()) != before-1 || c.FleetByPresence(f.Presence.ID) != nil {
		t.Errorf("the faction still has the ship: %d ships, was %d", len(c.FactionShips()), before)
	}
	if c.Locations[e.BoardingID] != nil || c.DeckOf(s) != nil {
		t.Error("the deck's location is still there")
	}
	if c.ShipPlace(s) != "p2" || !c.ShipAt(OwnerPlayer, "p2") {
		t.Error("the claimed ship is not the player's at p2")
	}
	if !hasEventType(c, "faction_ship_claimed") {
		t.Error("no faction_ship_claimed Legends event")
	}
	if err := c.checkShips(); err != nil {
		t.Errorf("the list after a claim: %v", err)
	}
	if _, err := c.ClaimShip(s, "Again"); err == nil {
		t.Error("claimed twice")
	}
}

// A taken ship (its crew dead, no owner) is claimed the same way, with no
// fleet to drop.
func TestClaimingATakenShip(t *testing.T) {
	c, f := interceptCampaign(t, 3, 1)
	c.Encounter = c.DetectInterception("p1", "p2", 0, 8)
	e, err := c.AnswerEncounter(AnswerBoard)
	if err != nil {
		t.Fatal(err)
	}
	b := c.Locations[e.BoardingID]
	b.Boarding.Built = true
	if !c.ReconcileBoarding(b, 0) {
		t.Fatal("not taken")
	}
	s := c.ShipByID(f.ID)
	if s.Owner != OwnerNone || c.CanClaim(s) != "" {
		t.Fatalf("a taken ship that cannot be claimed: %+v (%s)", s, c.CanClaim(s))
	}
	if _, err := c.ClaimShip(s, "Low Lantern"); err != nil {
		t.Fatal(err)
	}
	// Taken from a rival and left, it is a rival's hull: it flew under its
	// own drive (decision 22).
	if s.Owner != OwnerPlayer || s.LocationID != "p2" || c.Locations[b.ID] != nil || s.NeedsDrive {
		t.Errorf("the claimed taken ship: %+v", s)
	}
}

// A mothership claimed is lost to its faction by DestroyMothership's rule
// (its tiers freeze, its ships scatter) and is the player's.
func TestClaimingTheMothership(t *testing.T) {
	c, _ := interceptCampaign(t, 7, 0)
	d := greyDoctrine(t)
	ms := parkMothership(c, "greyish", d, map[string]bool{"p1": true, "n": true, "s": true})
	c.Encounter = c.DetectInterception("p1", ms.ToID, 0, 1)
	e, err := c.AnswerEncounter(AnswerBoard)
	if err != nil {
		t.Fatal(err)
	}
	s := c.ShipByID(e.BoardingID)
	if _, err := c.ClaimShip(s, "Grey Gift"); err != nil {
		t.Fatal(err)
	}
	if c.Mothership("greyish") != nil || !hasEventType(c, "faction_mothership_lost") {
		t.Error("the greys still have their mothership")
	}
	if s.Owner != OwnerPlayer || s.Make != "mothership" || s.LocationID != e.LocationID || s.Fleet != nil {
		t.Errorf("the claimed mothership: %+v", s)
	}
}
