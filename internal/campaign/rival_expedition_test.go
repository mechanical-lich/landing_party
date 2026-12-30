package campaign

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/expedition"
)

func rivalExpCampaign(t *testing.T, seed int64, opts GenOptions) *Campaign {
	t.Helper()
	useRepoData(t)
	c, err := GenerateCampaignOpts("Test", seed, opts)
	if err != nil {
		t.Fatalf("GenerateCampaignOpts: %v", err)
	}
	return c
}

// A human rival rolls a vessel, a mission and a target when it is seeded,
// by the count and by the rival boxes; the roll is the same every time.
func TestRivalExpeditionRolled(t *testing.T) {
	d := expedition.Get()
	vessels, missions := map[string]bool{}, map[string]bool{}
	for seed := int64(1); seed <= 30; seed++ {
		c := rivalExpCampaign(t, seed, GenOptions{Factions: 2})
		r := c.RivalExpeditionOf("mirror")
		if r == nil {
			t.Fatalf("seed %d: the human rival has no vessel or mission", seed)
		}
		if d.Vessel(r.Vessel) == nil || d.Mission(r.Mission) == nil {
			t.Fatalf("seed %d: unknown vessel or mission %+v", seed, r)
		}
		vessels[r.Vessel], missions[r.Mission] = true, true
		if !r.Open() {
			t.Fatalf("seed %d: no open target %+v", seed, r)
		}
		target := c.Locations[r.TargetID]
		if !c.FactionSiteOK(target, false) || target.Mission {
			t.Errorf("seed %d: target %s is no place a rival may land", seed, r.TargetID)
		}
		if g := c.Galaxy; g != nil && target.ID == g.Landfalls[c.Landfall].System {
			t.Errorf("seed %d: target is the player's landfall", seed)
		}
		ship := c.FactionShips()
		var at *Location
		for _, f := range ship {
			if f.Presence.Faction == "mirror" {
				at = c.Locations[f.LandedID]
			}
		}
		if at == nil || at.ID == target.ID {
			t.Fatalf("seed %d: target %s, arrival %v", seed, target.ID, at)
		}
		if dd := math.Hypot(target.X-at.X, target.Y-at.Y); !d.Mission(r.Mission).Gate && dd < d.Rival.Target.DistanceMin {
			t.Errorf("seed %d: target %.0f from arrival, under the band", seed, dd)
		}
		again := rivalExpCampaign(t, seed, GenOptions{Factions: 2})
		if !reflect.DeepEqual(again.RivalExpeditionOf("mirror"), r) {
			t.Errorf("seed %d: rolled differently the second time", seed)
		}
		for _, f := range c.Factions() {
			if f.Key != "mirror" && f.Expedition != nil {
				t.Errorf("seed %d: %s (%s) has a vessel", seed, f.Key, f.Doctrine)
			}
		}
	}
	if len(vessels) != len(d.Vessels) || len(missions) != len(d.Missions) {
		t.Errorf("over 30 seeds: vessels %v, missions %v", vessels, missions)
	}

	// Two human rivals from the boxes: each its own roll and stream.
	c := rivalExpCampaign(t, 7, GenOptions{Rivals: []RivalPick{{Doctrine: "mirror"}, {Doctrine: "mirror"}}})
	n := 0
	for _, f := range c.Factions() {
		if HumanRival(f.Doctrine) {
			n++
			if f.Expedition == nil {
				t.Errorf("box rival %s has no vessel", f.Key)
			}
		}
	}
	if n != 2 {
		t.Fatalf("want two human rivals, got %d", n)
	}
}

// No human rival, no roll: a run of a hive alone has no vessel anywhere.
func TestRivalExpeditionOnlyHumans(t *testing.T) {
	c := rivalExpCampaign(t, 3, GenOptions{Factions: 1})
	for _, f := range c.Factions() {
		if f.Expedition != nil {
			t.Errorf("%s has a vessel", f.Key)
		}
	}
}

// The vessel and mission go through a save.
func TestRivalExpeditionSaved(t *testing.T) {
	c := rivalExpCampaign(t, 5, GenOptions{Factions: 2})
	r := c.RivalExpeditionOf("mirror")
	r.ReachedDay, r.Known = 12, true
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back Campaign
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if got := back.RivalExpeditionOf("mirror"); !reflect.DeepEqual(got, r) {
		t.Errorf("after a save %+v, want %+v", got, r)
	}
}

// firstVessel generates count-seeded campaigns until the human rival rolls
// vessel, and returns it with its ship.
func firstVessel(t *testing.T, vessel string) (*Campaign, *Fleet) {
	t.Helper()
	for seed := int64(1); seed <= 60; seed++ {
		c := rivalExpCampaign(t, seed, GenOptions{Factions: 2})
		if r := c.RivalExpeditionOf("mirror"); r != nil && r.Vessel == vessel {
			for _, f := range c.FactionShips() {
				if f.Presence.Faction == "mirror" {
					return c, f
				}
			}
		}
	}
	t.Fatalf("no seed in 60 rolls a %s", vessel)
	return nil, nil
}

// A human rival's first ship is its vessel: crew, kit, fuel, the knowledge
// in its walk, and its make.
func TestRivalVesselFitted(t *testing.T) {
	useRepoData(t) // before the first look at the data
	kit := LoadFactionData().Doctrine("mirror").Kit
	for _, v := range expedition.Get().Vessels {
		c, f := firstVessel(t, v.ID)
		p := f.Presence
		if p.Population != v.Rival.Crew {
			t.Errorf("%s: crew %d, want %d", v.ID, p.Population, v.Rival.Crew)
		}
		for k, n := range v.Rival.Kit {
			if p.Stockpile[k] != kit[k]+n {
				t.Errorf("%s: %s %d, want %d", v.ID, k, p.Stockpile[k], kit[k]+n)
			}
		}
		if v.Rival.Fuel > 0 && p.Fuel != v.Rival.Fuel {
			t.Errorf("%s: fuel %d, want %d", v.ID, p.Fuel, v.Rival.Fuel)
		}
		for _, k := range v.Rival.Knowledge {
			if !hasStr(p.KnownTechs, k) {
				t.Errorf("%s: does not know %s", v.ID, k)
			}
		}
		if s := c.ShipOfFleet(f); s == nil || s.Make != v.Rival.Make {
			t.Errorf("%s: make %+v, want %q", v.ID, s, v.Rival.Make)
		}
		if got := c.shipClass(LoadFactionData().Doctrine(p.Doctrine), f); got != v.Rival.Class {
			t.Errorf("%s: class %q", v.ID, got)
		}
	}
}

// Off screen, a human rival works its way to its mission's target and
// lands there (a Legends line), or gives up on the give-up day; any other
// ship feels no pull.
func TestRivalMissionReachedOrGivenUp(t *testing.T) {
	giveUp := expedition.Get().Rival.Target.GiveUpDays
	reached := 0
	for seed := int64(1); seed <= 12; seed++ {
		c := rivalExpCampaign(t, seed, GenOptions{Factions: 2})
		r := c.RivalExpeditionOf("mirror")
		for day := 1; day <= giveUp+10; day++ {
			c.StarDate = c.StarDate + 1
			c.StepFactions(nil)
		}
		switch {
		case r.ReachedDay > 0:
			reached++
			if !hasEventType(c, "faction_mission_reached") {
				t.Errorf("seed %d: reached with no Legends line", seed)
			}
		case r.GaveUpDay > 0:
			if r.GaveUpDay != r.Since+giveUp+1 {
				t.Errorf("seed %d: gave up on day %d, want %d", seed, r.GaveUpDay-1, r.Since+giveUp)
			}
			if !hasEventType(c, "faction_mission_given_up") {
				t.Errorf("seed %d: gave up with no Legends line", seed)
			}
		default:
			for _, f := range c.FactionShips() {
				if f.Presence.Faction == "mirror" {
					t.Errorf("seed %d: past the give-up day and still open: %+v", seed, r)
				}
			}
		}
		for _, f := range c.FactionShips() {
			if f.Presence.Faction != "mirror" && c.missionPull(f, c.Locations[f.LandedID], c.Locations[r.TargetID]) != 0 {
				t.Errorf("seed %d: %s feels the mission's pull", seed, f.Presence.Faction)
			}
		}
	}
	if reached == 0 {
		t.Error("no human rival reached its target in twelve seeds")
	}
	t.Logf("%d of 12 reached their target", reached)
}

// A leg toward an open mission's target rolls hop_risk times the hop risk;
// a leg away from it, or any leg once the mission is reached or given up,
// the ordinary rate; any other faction's ship, the ordinary rate.
func TestRivalMissionHopFactor(t *testing.T) {
	c, f := firstVessel(t, "military")
	r := c.RivalExpeditionOf("mirror")
	target := c.Locations[r.TargetID]
	from := c.Locations[f.LandedID]
	f.FromX, f.FromY = from.X, from.Y
	f.ToX, f.ToY = (from.X+target.X)/2, (from.Y+target.Y)/2
	want := expedition.Get().Rival.Target.HopRisk
	if got := c.missionHopFactor(f); got != want {
		t.Errorf("toward the target: %v, want %v", got, want)
	}
	f.ToX, f.ToY = from.X+(from.X-target.X), from.Y+(from.Y-target.Y)
	if got := c.missionHopFactor(f); got != 1 {
		t.Errorf("away from it: %v", got)
	}
	f.ToX, f.ToY = target.X, target.Y
	r.ReachedDay = 5
	if got := c.missionHopFactor(f); got != 1 {
		t.Errorf("reached: %v", got)
	}
	r.ReachedDay, r.GaveUpDay = 0, 5
	if got := c.missionHopFactor(f); got != 1 {
		t.Errorf("given up: %v", got)
	}
	f.Presence.Faction = "greyish"
	if got := c.missionHopFactor(f); got != 1 {
		t.Errorf("another faction: %v", got)
	}
}
