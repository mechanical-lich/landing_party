package campaign

import (
	"strings"
	"testing"
)

// A ship finished and the wreck she leaves (ship_combat_plan.md, stage 3,
// piece 2).

// heldShip is a grey scout held beside the player's ship at p2, her deck
// made, as a boarding holds her.
func heldShip(t *testing.T) (*Campaign, *Ship, *Fleet) {
	t.Helper()
	c, f := interceptCampaign(t, 3, 0)
	placeShip(c, "p2")
	c.Encounter = c.DetectInterception("p1", "p2", 0, 8)
	if _, err := c.AnswerEncounter(AnswerBoard); err != nil {
		t.Fatal(err)
	}
	s := c.ShipOfFleet(f)
	if s == nil || c.DeckOf(s) == nil {
		t.Fatal("no deck")
	}
	return c, s, f
}

// The hit that takes the last of her hull counts nothing past it, however
// big; each after it counts whole, and at finish_hull she breaks up.
func TestHullPastNothing(t *testing.T) {
	useRepoData(t)
	s := &Ship{HullMax: 60, HullLost: 59}
	need := TravelCfg().Stations.Guns.Fight.FinishHull
	if s.TakeHit(need+100, [3]int{}); s.HullLeft() != 0 || s.HullPast != 0 || s.BreaksUp() {
		t.Fatalf("one great hit: %d left, %d past, breaks up %v", s.HullLeft(), s.HullPast, s.BreaksUp())
	}
	if s.TakeHit(need-1, [3]int{}); s.BreaksUp() {
		t.Errorf("she breaks up at %d of %d", s.HullPast, need)
	}
	if s.TakeHit(1, [3]int{}); !s.BreaksUp() || s.HullLost != s.HullMax {
		t.Errorf("not at %d of %d", s.HullPast, need)
	}
}

// Broken up, she leaves her faction, keeps her deck where she was held, and
// is there after a season of the factions' days; claimed, she is a ship with
// no hull that needs a drive.
func TestBrokenUpShipIsAWreck(t *testing.T) {
	c, s, f := heldShip(t)
	place, was := c.ShipPlace(s), c.DeckOf(s).Name
	s.HullLost, s.HullPast = s.FullHull(), 1000
	if err := c.BreakUp(s); err != nil {
		t.Fatal(err)
	}
	if c.FleetByID(f.ID) != nil || s.Owner != OwnerNone || !s.Wreck || s.LocationID != place {
		t.Fatalf("the wreck: %+v", s)
	}
	if !hasEventType(c, "faction_ship_destroyed") || hasEventType(c, "faction_ship_taken") {
		t.Error("not one Legends line of her end")
	}
	if err := c.BreakUp(s); err == nil {
		t.Error("a wreck broke up again")
	}
	c.AdvanceDays(60)
	c.StepFactions(nil)
	deck := c.DeckOf(s)
	if c.ShipByID(s.ID) != s || !s.Wreck || s.LocationID != place || deck == nil || !c.DeckShown(deck) {
		t.Fatalf("after 60 days: %+v", s)
	}
	if deck.Name == was {
		t.Errorf("still called %q", deck.Name)
	}
	if err := c.checkShips(); err != nil {
		t.Error(err)
	}
	if _, err := c.ClaimShip(s, "Patient Heron"); err != nil {
		t.Fatal(err)
	}
	if s.Wreck || s.HullPast != 0 || s.HullLeft() != 0 || !s.NeedsDrive {
		t.Errorf("claimed: %+v", s)
	}
}

// A human rival whose ship the player took or destroyed is told as lost, not
// as bound for somewhere still.
func TestRivalMissionLostWithItsShip(t *testing.T) {
	c, f := firstVessel(t, "military")
	r := c.RivalExpeditionOf(f.Presence.Faction)
	r.ReachedDay, r.GaveUpDay = 0, 0
	if got := c.RivalMissionState(f.Presence.Faction); !strings.Contains(got, "bound for") {
		t.Fatalf("before: %q", got)
	}
	key := f.Presence.Faction
	c.dropFleet(f)
	if got := c.RivalMissionState(key); strings.Contains(got, "bound for") || !strings.Contains(got, "lost") {
		t.Errorf("after: %q", got)
	}
	r.ReachedDay = 3
	if got := c.RivalMissionState(key); !strings.Contains(got, "reached") || !strings.Contains(got, "lost") {
		t.Errorf("reached and then lost: %q", got)
	}
}
