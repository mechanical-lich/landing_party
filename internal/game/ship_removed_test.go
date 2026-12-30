package game

import (
	"os"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/settlement"
)

// A ship of the player's taken out of the game (ship_removed.go).

// Everything that waited on the ship goes with her, and nothing of the
// other ship's moves.
func TestRemoveShipDropsWhatWaitedOnHer(t *testing.T) {
	saveInTempDir(t)
	w, first, second := twoShips(t, 42, "")
	wm, c := w.wm, w.c
	name := second.name()
	mine := &campaign.Encounter{ShipID: first.rec.ID}
	c.Encounter = &campaign.Encounter{ShipID: second.rec.ID}
	c.EncounterQueue = []*campaign.Encounter{{ShipID: second.rec.ID}, mine}
	wm.incidents = []Incident{
		{ShipID: second.rec.ID, Victim: "hers"},
		{ShipID: first.rec.ID, Victim: "ours"},
		{LocationID: w.a, Victim: "a colonist"},
	}
	second.rec.Route = []campaign.RouteStop{{To: w.a}}
	wm.starving = nil
	if err := wm.SaveCampaign(nil); err != nil {
		t.Fatal(err)
	}
	file := wm.shipSaveFile(second)
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("setup: %v", err)
	}
	before := stateOf(t, wm, first)
	awake, asleep := len(second.awakeAboard()), second.sleepersLeft()

	gone, err := wm.RemoveShip(second.rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gone.Awake != awake || gone.Asleep != asleep || gone.Title == "" || asleep == 0 {
		t.Errorf("gone: %+v, want %d awake and %d asleep", gone, awake, asleep)
	}
	sameShip(t, "removing one ship", before, stateOf(t, wm, first))
	if len(wm.ships) != 1 || wm.viewedShip() != first || c.ShipByID(second.rec.ID) != nil {
		t.Errorf("%d ships left, in view %v", len(wm.ships), wm.viewedShip())
	}
	if c.Encounter != nil || len(c.EncounterQueue) != 1 || c.EncounterQueue[0] != mine {
		t.Errorf("meetings left: %v, %v", c.Encounter, c.EncounterQueue)
	}
	if len(wm.incidents) != 2 || wm.incidents[0].Victim != "ours" || wm.incidents[1].Victim != "a colonist" {
		t.Errorf("incidents left: %+v", wm.incidents)
	}
	if settlement.Settlements[name] != nil {
		t.Error("her settlement is still there")
	}
	if err := wm.SaveCampaign(nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("her level's file is still there after a save (%v)", err)
	}
	// A ship made after her takes neither her number nor a name in use.
	third, err := wm.AddPlayerShip("")
	if err != nil {
		t.Fatal(err)
	}
	if third.rec.ID == second.rec.ID || third.name() == first.name() {
		t.Errorf("the next ship is %s, %q", third.rec.ID, third.name())
	}
}

// The ship in view gone, the next one is in view; her deck, on screen, goes
// to the dashboard, and a dashboard that was up is made again.
func TestRemoveShipInView(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	ms, err := wm.EnterShip()
	if err != nil || ms != first.ms {
		t.Fatalf("setup: aboard %v", err)
	}
	t.Cleanup(ms.teardown)
	d := NewDashboardState(w.c, wm)
	if _, err := wm.RemoveShip(first.rec.ID); err != nil {
		t.Fatal(err)
	}
	if wm.viewedShip() != second {
		t.Error("the other ship is not in view")
	}
	if _, ok := ms.Update().(*DashboardState); !ok || !ms.done {
		t.Errorf("her deck went to %T", ms.next)
	}
	if got, ok := d.Update().(*DashboardState); !ok || got == d {
		t.Error("the dashboard was not made again")
	}
	if wm.lastPlace != "" {
		t.Errorf("a save would open on %q", wm.lastPlace)
	}
}

// The world she was over is frozen when nobody is on it, and stays in play
// under the player's people.
func TestRemoveShipLeavesHerOrbit(t *testing.T) {
	saveInTempDir(t)
	w := newRemoteWorld(t, 42)
	if _, err := w.wm.RemoveShip(soleShip(w.wm).rec.ID); err != nil {
		t.Fatal(err)
	}
	if w.wm.IsLoaded(w.b) || !w.wm.IsLoaded(w.a) {
		t.Errorf("loaded: the empty world %v, the colony %v", w.wm.IsLoaded(w.b), w.wm.IsLoaded(w.a))
	}
}

// Removed in a fight, the fight is over and the other ship goes on her way.
func TestRemoveShipInAFight(t *testing.T) {
	wm, sh := fightScene(t, 12, "military", 2)
	mustFight(t, wm)
	c := wm.Campaign
	enemy := c.Fight.EnemyID
	if _, err := wm.RemoveShip(sh.rec.ID); err != nil {
		t.Fatal(err)
	}
	if c.Fight.On() || wm.IsLoaded(enemy) {
		t.Errorf("fight on %v, her deck loaded %v", c.Fight.On(), wm.IsLoaded(enemy))
	}
	if f := c.FleetByID(enemy); f == nil || f.BoardedAt != "" {
		t.Errorf("the other ship is still held: %+v", f)
	}
	wm.TickBackground(nil)
}

// A meeting whose ship is gone is put to nobody, and holds no ship.
func TestMeetingOfAGoneShipIsDropped(t *testing.T) {
	w, _, second := twoShips(t, 42, "")
	wm, c := w.wm, w.c
	fl, err := wm.meetColonyShip(3, false)
	if err != nil {
		t.Fatal(err)
	}
	e := c.Encounter
	e.ShipID, c.Encounter = second.rec.ID, nil
	if _, err := wm.RemoveShip(second.rec.ID); err != nil {
		t.Fatal(err)
	}
	c.EncounterQueue = []*campaign.Encounter{e}
	wm.nextQueuedEncounter()
	if c.Encounter.Pending() || len(c.EncounterQueue) != 0 {
		t.Error("the meeting is put to another ship")
	}
	c.Encounter = e
	if _, err := wm.AnswerEncounter(campaign.AnswerBoard); err == nil {
		t.Error("boarded for a ship that is gone")
	}
	if c.Encounter.Pending() || fl.BoardedAt != "" {
		t.Error("the other ship is held for good")
	}
}

// A party left aboard a derelict with no ship is a run that goes on: they
// take her helm and she is the ship in view.
func TestPartyWithNoShipTakesADerelict(t *testing.T) {
	saveInTempDir(t)
	c, wm, s, _, ms, party := derelictScene(t, 1)
	if _, err := wm.RemoveShip(soleShip(wm).rec.ID); err != nil {
		t.Fatal(err)
	}
	if wm.runOver() || wm.lastColony() != s.ID {
		t.Fatalf("over %v, last colony %q, want the derelict's deck", wm.runOver(), wm.lastColony())
	}
	h, _ := entityPos(helmsOn(ms.level)[0])
	wm.takeHelm(ms.level, party[0], h.GetX(), h.GetY(), h.GetZ())
	wm.settleClaims(nil)
	if v := wm.viewedShip(); v == nil || v.rec.ID != s.ID || c.ShipByID(s.ID).Owner != campaign.OwnerPlayer {
		t.Errorf("in view %v", v)
	}
	if _, err := wm.EnterShip(); err != nil {
		t.Error(err)
	}
}

func TestRemoveShipRefused(t *testing.T) {
	w := newRemoteWorld(t, 42)
	if _, err := w.wm.RemoveShip("ship99"); err == nil {
		t.Error("removed a ship that is not there")
	}
	w.c.Tutorial = &campaign.TutorialProgress{}
	if !w.c.TutorialActive() {
		t.Skip("the tutorial's state is not active by default")
	}
	if _, err := w.wm.RemoveShip(soleShip(w.wm).rec.ID); err == nil {
		t.Error("removed in the guided first landing")
	}
}
