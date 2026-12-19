package campaign

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/history"
)

// Rival factions: a campaign with a faction seeded, each doctrine, and the
// grey mothership, hops and interception.

// factionTestCampaign is a hand-built map: the Wreck Site at the origin and
// one site per scenario at x (all far beyond the first-jump radius).
func factionTestCampaign(t *testing.T, sites map[string]string) *Campaign {
	t.Helper()
	useRepoData(t)
	c := &Campaign{Version: CampaignVersion, Seed: 5, Locations: map[string]*Location{}, History: history.New(5), FactionCount: 1}
	c.Locations[AdriftLocationID] = &Location{ID: AdriftLocationID, Kind: AdriftKind, Identified: true, Visited: true}
	placeShip(c, AdriftLocationID)
	x := 100.0
	for id, sc := range sites {
		c.Locations[id] = &Location{ID: id, Name: id, Kind: "planet", ScenarioID: sc, Tags: []string{"biomass", "ore"}, X: x, Y: 1000, Identified: true}
		x += 1000 // out of each other's launcher range
	}
	return c
}

func hiveDoctrine(t *testing.T) *Doctrine {
	t.Helper()
	d := LoadFactionData().Doctrine("hive")
	if d == nil {
		t.Fatal("no hive doctrine in data/factions.json")
	}
	return d
}

func greyDoctrine(t *testing.T) *Doctrine {
	t.Helper()
	d := LoadFactionData().Doctrine("greyish")
	if d == nil || d.Settlement == nil || d.Ships == nil || d.Ships.Mothership == nil {
		t.Fatal("no greyish doctrine with a settlement, ships and a mothership")
	}
	return d
}

func autonzDoctrine(t *testing.T) *Doctrine {
	t.Helper()
	d := LoadFactionData().Doctrine("autonz")
	if d == nil {
		t.Fatal("no autonz doctrine in data/factions.json")
	}
	return d
}

func mirrorDoctrine(t *testing.T) *Doctrine {
	t.Helper()
	d := LoadFactionData().Doctrine("mirror")
	if d == nil || d.Settlement == nil {
		t.Fatal("no mirror doctrine with the colony's settlement")
	}
	return d
}

// greyTestCampaign: a greyish scout landed on "ore" (an ore site), its
// mothership in orbit of "mother", free sites "a" and "b" in range.
func greyTestCampaign(t *testing.T) (*Campaign, *Doctrine, *Fleet, *Fleet) {
	t.Helper()
	c := factionTestCampaign(t, map[string]string{"ore": "earth_like", "mother": "earth_like", "a": "earth_like", "b": "earth_like"})
	d := greyDoctrine(t)
	base := c.Locations["ore"]
	for i, id := range []string{"mother", "a", "b"} {
		c.Locations[id].X, c.Locations[id].Y = base.X+float64(10*(i+1)), base.Y
	}
	ms := c.newShip("greyish", d, c.Locations["mother"], d.Ships.Mothership.Crew, false)
	ms.LandedID, ms.Mothership, ms.ShipTier = "", true, len(d.ShipTiers())-1
	ms.Presence.Stockpile = map[string]int{}
	f := c.newShip("greyish", d, base, 3, true)
	f.Presence.Stockpile = nil
	return c, d, c.Flights()[1], c.Flights()[0]
}

// parkMothership parks key's mothership over the first site (by ID) a
// faction may be on that is not taken, for tests on hand-built maps.
func parkMothership(c *Campaign, key string, d *Doctrine, taken map[string]bool) *Fleet {
	for _, l := range c.sortedLocations() {
		if !taken[l.ID] && c.FactionSiteOK(l, true) {
			return c.newMothership(key, d, l)
		}
	}
	return nil
}

// noRivalHops switches hop risk off for a test that pins an off-screen
// history and is not about it (stage 6 would lose a ship in its run).
func noRivalHops(t *testing.T) {
	rivalHopRisk = false
	t.Cleanup(func() { rivalHopRisk = true })
}

// shipTestCampaign is a mirror ship landed on "home" with a free site
// "near" 20 units away (5 days at speed 4) and one "far" out of range.
func shipTestCampaign(t *testing.T) (*Campaign, *Doctrine, *Fleet) {
	t.Helper()
	c := factionTestCampaign(t, map[string]string{"home": "earth_like", "near": "earth_like", "far": "earth_like"})
	home := c.Locations["home"]
	c.Locations["near"].X, c.Locations["near"].Y = home.X+20, home.Y
	d := mirrorDoctrine(t)
	f := c.newShip("mirror", d, home, 4, true)
	return c, d, f
}

// interceptCampaign: the player at "p1" (0,0) bound for "p2" (40,0), a jump
// of 8 days; a greyish ship of tier flying across the line, from (20,-20)
// to (20,20) over the same 8 days, so they meet at (20,0) on day 4.
func interceptCampaign(t *testing.T, seed int64, tier int) (*Campaign, *Fleet) {
	t.Helper()
	c := factionTestCampaign(t, map[string]string{"p1": "earth_like", "p2": "earth_like", "n": "earth_like", "s": "earth_like"})
	c.Seed = seed
	set := func(id string, x, y float64) { c.Locations[id].X, c.Locations[id].Y = x, y }
	set("p1", 0, 0)
	set("p2", 40, 0)
	set("n", 20, -20)
	set("s", 20, 20)
	placeShip(c, "p1")
	d := greyDoctrine(t)
	f := c.newShip("greyish", d, c.Locations["n"], 3, false)
	f.Presence.Seed = seed*977 + 13
	f.ShipTier = tier
	c.liftOff(d, f, c.Locations["s"], 0)
	f.ArriveDay = 8
	return c, c.Flights()[len(c.Flights())-1]
}
