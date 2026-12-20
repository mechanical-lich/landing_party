package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// rivalTrip is interceptTrip with a human rival's ship of vessel and
// mission across the jump.
func rivalTrip(t *testing.T, seed int64, vessel, mission string) (*campaign.Campaign, *WorldManager, *campaign.Location) {
	t.Helper()
	c, wm, to := interceptTrip(t, seed, 0)
	f := c.FleetByID("fl777")
	c.AddFactionRowFor("mirror", "colony!rival")
	c.FactionOf("mirror").Expedition = &campaign.RivalExpedition{Vessel: vessel, Mission: mission}
	f.Presence.Faction, f.Presence.Doctrine = "mirror", "colony!rival"
	if v := expedition.Get().Vessel(vessel); v != nil {
		for k, n := range v.Rival.Kit {
			f.Presence.Stockpile[k] += n
		}
	}
	c.ShipByID("fl777").Owner = "mirror"
	c.RefreshShipMake(f)
	return c, wm, to
}

// Met, a human rival names its vessel at Contact and evades by its
// vessel's rules; boarded, its deck is its class, its log tells its
// mission, its military crew is armed from the hold.
func TestRivalVesselMetAndBoarded(t *testing.T) {
	c, wm, to := rivalTrip(t, 12, "military", "deliver")
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	e := c.Encounter
	if !e.Pending() {
		t.Fatal("no encounter")
	}
	if line := encounterText(c, e); !strings.Contains(line, "military ship") {
		t.Errorf("Contact reads %q: no vessel", line)
	}
	if e.Tier != 2 || e.EvadeFuel() != campaign.LoadFactionData().Intercept.EvadeFuel[2] {
		t.Errorf("a military ship meets at tier %d (evade %d fuel)", e.Tier, e.EvadeFuel())
	}
	if c.ShipByID("fl777").Make != "warship" {
		t.Errorf("make %q", c.ShipByID("fl777").Make)
	}
	ms, err := wm.AnswerEncounter(campaign.AnswerBoard)
	if err != nil || ms == nil {
		t.Fatalf("board: %v", err)
	}
	loc := c.Locations[soleShip(wm).orbitID]
	if loc.Boarding.Class != "warship" || !strings.Contains(loc.Name, "warship") {
		t.Errorf("deck %q of class %q", loc.Name, loc.Boarding.Class)
	}
	pad, armoured := false, 0
	for _, en := range ms.level.Entities {
		if en == nil {
			continue
		}
		if dp, ok := en.GetComponent(components.Datapad).(*components.DatapadComponent); ok &&
			dp.EventID == campaign.RivalMissionPad+"mirror" && strings.Contains(dp.Text, "young colony") {
			pad = true
		}
		if inv, ok := en.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok && inv.Torso != nil && inv.Torso.Blueprint == "marine_torso" {
			armoured++
		}
	}
	if !pad {
		t.Error("no ship's log on the bridge telling the mission")
	}
	if f := c.FleetByID("fl777"); armoured != 1 || f == nil || f.Presence.Stockpile["marine_torso"] != 0 {
		t.Errorf("%d boarders wear the hold's one marine torso", armoured)
	}
	if c.RivalExpeditionOf("mirror").Known {
		t.Error("the mission is known before anyone read the log")
	}
}

// Parley with a human rival tells what it was sent to do.
func TestRivalParleyTellsTheMission(t *testing.T) {
	c, wm, to := rivalTrip(t, 12, "transport", "survey")
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	if line := encounterText(c, c.Encounter); !strings.Contains(line, "transport") {
		t.Errorf("Contact reads %q", line)
	}
	if _, err := wm.AnswerEncounter(campaign.AnswerParley); err != nil {
		t.Fatal(err)
	}
	if !c.RivalExpeditionOf("mirror").Known {
		t.Error("parley did not tell the mission")
	}
	if line := rivalMissionLine(c, "mirror"); !strings.Contains(line, "transport") || !strings.Contains(line, "bound for") {
		t.Errorf("the Factions tab's line reads %q", line)
	}
}

// A claimed rival ship is never taken for one of the player's own hulls,
// whatever its vessel: a make is never a hull id ("colony ship", not
// "colony").
func TestClaimedRivalShipIsNotAPlayerHull(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		rec := &campaign.Ship{ID: "x", Owner: campaign.OwnerPlayer, Make: v.Rival.Make}
		if !claimedShip(rec) {
			t.Errorf("a claimed rival %s (make %q) is taken for the player's hull %q", v.ID, v.Rival.Make, ship.HullFor(v.Rival.Make).ID)
		}
	}
}

// A human rival's crew surrenders by its vessel: a military crew less, a
// transport's more; any other crew as before.
func TestRivalSurrenderByVessel(t *testing.T) {
	c := &campaign.Campaign{}
	c.AddFactionRowFor("mirror", "colony!rival")
	if got := vesselFightBack(c, "mirror"); got != 1 {
		t.Errorf("no vessel: fight back %v", got)
	}
	for vessel, want := range map[string]float64{"military": 1.5, "transport": 0.75, "science": 1} {
		c.FactionOf("mirror").Expedition = &campaign.RivalExpedition{Vessel: vessel, Mission: "find"}
		if got := vesselFightBack(c, "mirror"); got != want {
			t.Errorf("%s: fight back %v, want %v", vessel, got, want)
		}
	}
}

// Every vessel's landing kit, with the rival block's, fits the camp's one
// locker as materialise packs it (a material one stack, any other item one
// each): an overflow lands on the ground, where the director does not count
// it (a military kit of 21 items once left the wood outside and no bed was
// ever built).
func TestRivalVesselKitFitsTheLocker(t *testing.T) {
	kit := campaign.LoadFactionData().Doctrine("mirror").Kit
	locker, err := factory.Create("storage_locker", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	room := locker.GetComponent(components.Storage).(*components.StorageComponent).Capacity
	for _, v := range expedition.Get().Vessels {
		all := map[string]int{}
		for k, n := range kit {
			all[k] += n
		}
		for k, n := range v.Rival.Kit {
			all[k] += n
		}
		items := 0
		for k, n := range all {
			it, err := factory.Create(k, 0, 0, 0)
			if err != nil {
				t.Fatalf("%s: %s: %v", v.ID, k, err)
			}
			if it.HasComponent(components.Material) {
				items++
			} else {
				items += n
			}
		}
		if items > room {
			t.Errorf("%s: %d items in a locker of %d", v.ID, items, room)
		}
	}
}
