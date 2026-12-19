package campaign

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/objective"
)

// Every ship is an entry of the one list, with its owner
// (multiple_ships_plan.md, "Every ship in the one list"). A faction's ship
// carries its fleet; what reads the player's ships goes by owner, so a
// rival's ship at the player's place is never taken for the player's.

// A faction's ship is an entry owned by its faction, with its fleet, its
// make and its place from its flight; the eggs stay in Fleets.
func TestFactionShipIsAnEntry(t *testing.T) {
	c, _, f := shipTestCampaign(t)
	s := c.ShipOfFleet(f)
	if s == nil || s.ID != f.ID || s.Owner != "mirror" || s.Fleet != f || s.Make == "" {
		t.Fatalf("entry %+v for fleet %s", s, f.ID)
	}
	if c.ShipByID(f.ID) != s || c.FleetByID(f.ID) != f || len(c.Fleets) != 0 {
		t.Fatalf("lookups: ship %v fleet %v, eggs %d", c.ShipByID(f.ID), c.FleetByID(f.ID), len(c.Fleets))
	}
	if got := c.ShipPlace(s); got != "home" {
		t.Errorf("landed at home, place %q", got)
	}
	if len(c.ShipsOf(OwnerPlayer)) != 1 || c.ShipsOf(OwnerPlayer)[0] == s {
		t.Error("the faction's ship is listed as the player's")
	}
	// Lifted off and under way: at no place; arrived over a loaded site
	// (not landed): at its target.
	home, far := c.Locations["home"], c.Locations["far"]
	f.LandedID, f.FromID, f.ToID, f.LaunchDay, f.ArriveDay = "", "home", "far", 0, 5
	f.FromX, f.FromY, f.ToX, f.ToY = home.X, home.Y, far.X, far.Y
	c.StarDate = 2
	if got := c.ShipPlace(s); got != "" {
		t.Errorf("under way, place %q", got)
	}
	// The test campaign places its worlds in map order, so far may lie on
	// either side of home.
	if x, _, ok := c.ShipXY(s); !ok || x <= min(home.X, far.X) || x >= max(home.X, far.X) {
		t.Errorf("under way at x %v (ok %v), not along its flight from %v to %v", x, ok, home.X, far.X)
	}
	c.StarDate = 5
	if got := c.ShipPlace(s); got != "far" {
		t.Errorf("arrived, place %q", got)
	}
	// Held by a boarding: where it is held.
	f.BoardedAt = "enc1"
	if got := c.ShipPlace(s); got != "enc1" {
		t.Errorf("boarded, place %q", got)
	}
	// Removing the fleet removes the entry.
	c.RemoveFleet(f.ID)
	if c.ShipByID(f.ID) != nil || len(c.ShipsOf(OwnerPlayer)) != 1 {
		t.Errorf("after removal: %+v", c.Ships)
	}
}

// A rival's ship at the same place as the player's, and one alone at
// another place: only the player's counts for the player.
func TestRivalShipAtThePlayersPlace(t *testing.T) {
	c, d, f := shipTestCampaign(t)
	placeShip(c, "home") // the rival is landed at home too
	other := c.newShip("mirror", d, c.Locations["far"], 3, false)
	if !c.ShipAt(OwnerPlayer, "home") || !c.ShipAt("mirror", "home") || len(c.ShipsAt("home")) != 2 {
		t.Fatalf("home: player %v, mirror %v, ships %d", c.ShipAt(OwnerPlayer, "home"), c.ShipAt("mirror", "home"), len(c.ShipsAt("home")))
	}
	if c.ShipAt(OwnerPlayer, "far") || !c.ShipAt("mirror", "far") {
		t.Fatal("a rival's ship alone at far counts as the player's")
	}
	// Seen landing: only under the player's ship.
	other.Known, f.Known = false, false
	c.MakeFleetKnown(other, c.Locations["far"])
	c.MakeFleetKnown(f, c.Locations["home"])
	if other.Known || !f.Known {
		t.Errorf("seen landing: at far (rival only) %v, at home (the player's) %v", other.Known, f.Known)
	}
	// A brood landing where only a rival's ship is goes unseen.
	_ = hiveDoctrine(t)
	c.landFleet(LoadFactionData(), Fleet{ID: "fl99", Kind: FleetProjectile, ToID: "far", Presence: FactionPresence{Faction: "hive", Doctrine: "hive", Population: 2}})
	if p := c.Locations["far"].Presence("hive"); p == nil || p.Known {
		t.Errorf("a brood landed under a rival's ship is known: %+v", p)
	}
	// The scanner watches from the player's ships only: an egg near the
	// rival's ship at far, far from the player's at home, stays unseen.
	c.UnlockTech("ship_scanner_1")
	far := c.Locations["far"]
	c.AddFleet(Fleet{ID: "fl98", Kind: FleetProjectile, FromID: "far", ToID: "home", FromX: far.X + 1, FromY: far.Y, ToX: far.X + 2, ToY: far.Y, ArriveDay: 999,
		Presence: FactionPresence{Faction: "hive", Doctrine: "hive", Population: 1}})
	c.spotFleets()
	if c.FleetByID("fl98").Known {
		t.Error("an egg was seen from a rival's ship")
	}
	placeShip(c, "far")
	c.spotFleets()
	if !c.FleetByID("fl98").Known {
		t.Error("an egg beside the player's ship was not seen")
	}
}

// A location-bound quest moves on only while one of the player's ships is
// at its place, never for a rival's ship there.
func TestRivalShipDoesNotMoveAQuest(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 3)
	var q *Quest
	for i := range c.QuestDefs {
		d := &c.QuestDefs[i]
		if d.Location != "" && d.Delivery != "datapad" && c.Quests[d.ID].Status == QuestAvailable && d.Objective.Resource != "" {
			q = d
			break
		}
	}
	if q == nil {
		t.Skip("no resource contract in this seed")
	}
	if !c.AcceptQuest(q.ID) {
		t.Fatal("AcceptQuest failed")
	}
	loc := c.Locations[q.Location]
	home := shipPlace(c)
	c.newShip("mirror", mirrorDoctrine(t), loc, 3, false)
	met := objective.EvalContext{EntityCounts: map[string]int{}, ResourceCounts: map[string]int{q.Objective.Resource: q.Objective.Threshold + 100}}
	c.EvaluateQuests(met)
	if c.Quests[q.ID].Status == QuestCompleted {
		t.Fatalf("a rival's ship at %s moved the quest on (the player's at %s)", loc.ID, home)
	}
	placeShip(c, loc.ID)
	c.EvaluateQuests(met)
	if c.Quests[q.ID].Status != QuestCompleted {
		t.Error("the player's ship at the quest's place did not move it on")
	}
}

// The merged walk of eggs and ships is fleet order, each fleet once, as the
// one fleet list was.
func TestFlightsKeepFleetOrder(t *testing.T) {
	useRepoData(t)
	c, err := GenerateCampaignOpts("F", 31, GenOptions{Factions: 4})
	if err != nil {
		t.Fatal(err)
	}
	eggs, ships := 0, 0
	for day := 1; day <= 120; day++ {
		c.StarDate++
		c.StepFactions(nil)
		fl := c.Flights()
		seen := map[string]bool{}
		for i, f := range fl {
			if seen[f.ID] {
				t.Fatalf("day %d: %s twice", day, f.ID)
			}
			seen[f.ID] = true
			if i > 0 && fleetNum(fl[i-1]) >= fleetNum(f) {
				t.Fatalf("day %d: %s before %s", day, fl[i-1].ID, f.ID)
			}
			if f.Kind == FleetShip {
				ships++
			} else {
				eggs++
			}
		}
		if len(fl) != len(c.Fleets)+len(c.FactionShips()) {
			t.Fatalf("day %d: %d flights, %d eggs and %d ships", day, len(fl), len(c.Fleets), len(c.FactionShips()))
		}
	}
	if eggs == 0 || ships == 0 {
		t.Skipf("seed flew %d eggs and %d ships: no mix to order", eggs, ships)
	}
}

// A save holds ships of every owner: the player's, factions' with their
// fleets, an observer's expedition and one with no owner; eggs stay eggs.
func TestShipListSaveRoundTrip(t *testing.T) {
	c, d, _ := shipTestCampaign(t)
	placeShip(c, "home")
	grey := greyDoctrine(t)
	c.newMothership("greyish", grey, c.Locations["far"])
	c.FleetSeq++
	c.AddFleet(Fleet{ID: fmt.Sprintf("fl%d", c.FleetSeq), Kind: FleetProjectile, FromID: "home", ToID: "far", ArriveDay: 9, Presence: FactionPresence{Faction: "hive", Doctrine: "hive", Population: 2}})
	c.newShip("mirror", d, c.Locations["near"], 2, false)
	c.AddShip(OwnerNone, "near").Make = "colony"
	owners := map[string]bool{}
	for _, s := range c.Ships {
		owners[s.Owner] = true
	}
	for _, o := range []string{OwnerPlayer, "mirror", "greyish", OwnerNone} {
		if !owners[o] {
			t.Fatalf("no ship of %q to save: %v", o, owners)
		}
	}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back Campaign
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if err := CheckLoadedCampaign(&back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back.Ships, c.Ships) || !reflect.DeepEqual(back.Fleets, c.Fleets) || !reflect.DeepEqual(back.Flights(), c.Flights()) {
		t.Fatalf("round trip:\n%s", b)
	}
	if back.Mothership("greyish") == nil || back.ShipOfFleet(back.Mothership("greyish")).Make != "mothership" {
		t.Error("the mothership did not come back as one")
	}
}

// A load refuses a list that breaks its rules.
func TestShipListChecksOnLoad(t *testing.T) {
	for name, bad := range map[string]func(c *Campaign){
		"the player's ship with a fleet": func(c *Campaign) { soleShip(c).Fleet = &Fleet{ID: soleShip(c).ID, Kind: FleetShip} },
		"a ship among the eggs":          func(c *Campaign) { c.Fleets = append(c.Fleets, Fleet{ID: "fl50", Kind: FleetShip}) },
		"a fleet under another ID":       func(c *Campaign) { c.FactionShips()[0].ID = "fl77" },
		"an ID twice":                    func(c *Campaign) { c.AddShip(OwnerNone, "near").ID = soleShip(c).ID },
		"a fleet and a journey":          func(c *Campaign) { c.ShipOfFleet(c.FactionShips()[0]).Transit = &Transit{} },
	} {
		c, _, _ := shipTestCampaign(t)
		bad(c)
		if err := CheckLoadedCampaign(c); err == nil {
			t.Errorf("%s: loaded (%v)", name, err)
		}
	}
}
