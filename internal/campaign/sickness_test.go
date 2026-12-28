package campaign

import (
	"encoding/json"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/sickness"
)

// sickData points the sickness data at the repository's.
func sickData(t *testing.T) {
	t.Helper()
	useRepoData(t)
	d, err := sickness.Load("../../data/sickness.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(sickness.Set(d))
}

// Over many galaxies: about one site in six is sick, only of the map types
// that can be, always with the bloom, never at a first landing; and a saved
// campaign has the same ones.
func TestSickWorlds(t *testing.T) {
	sickData(t)
	sites, sick, blooms := 0, 0, 0
	for seed := int64(1); seed <= 12; seed++ {
		c := genCampaign(t, seed)
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		var back Campaign
		if err := json.Unmarshal(raw, &back); err != nil {
			t.Fatal(err)
		}
		if got := c.AirSickness(c.Locations[c.StartID]); got != "" {
			t.Errorf("seed %d: the first landing has %s", seed, got)
		}
		for _, loc := range c.Systems() {
			kind := c.AirSickness(loc)
			if got := back.AirSickness(back.Locations[loc.ID]); got != kind {
				t.Errorf("seed %d %s: %q, and %q from a save", seed, loc.ID, kind, got)
			}
			sites++
			near := c.nearLandfall(loc.X, loc.Y, safeRadius(genConfig()))
			if kind != "" {
				sick++
				if near {
					t.Errorf("seed %d: %s, by a landfall, is sick", seed, loc.ID)
				}
			}
			if _, ok := sickness.Get().Worlds[loc.MapID]; !ok && kind != "" {
				t.Errorf("seed %d: %s, a %s, is sick", seed, loc.ID, loc.MapID)
			}
			if site := c.SiteHistory(loc); site != nil && site.Chapter != "" && c.History.Event(site.Chapter).Type == "toxic_bloom" && !near {
				blooms++
				if kind != "spore_lung" {
					t.Errorf("seed %d: %s has the bloom, and %q", seed, loc.ID, kind)
				}
			}
		}
	}
	t.Logf("%d of %d sites sick (%.0f%%), %d blooms", sick, sites, 100*float64(sick)/float64(sites), blooms)
	if p := float64(sick) / float64(sites); p < 0.1 || p > 0.25 {
		t.Errorf("%.2f of sites are sick, the design note says about one in six", p)
	}
	if blooms == 0 {
		t.Error("no bloom in any galaxy: the rule was not tried")
	}
}

// The Training Ground and a mission's own world never are, whatever their
// seed; and the first case names the world's sickness, once.
func TestSickWorldsSparedAndNamed(t *testing.T) {
	sickData(t)
	c := genCampaign(t, 3)
	var loc *Location
	for _, l := range c.Systems() {
		if c.AirSickness(l) != "" {
			loc = l
			break
		}
	}
	if loc == nil {
		t.Fatal("no sick world")
	}
	for name, spare := range map[string]func(*Location){
		"the Training Ground":  func(l *Location) { l.Tutorial = true },
		"a mission's world":    func(l *Location) { l.Mission = true },
		"one beside a landing": func(l *Location) { l.X, l.Y = c.Galaxy.Landfalls[0].X, c.Galaxy.Landfalls[0].Y },
	} {
		l := *loc
		spare(&l)
		if got := c.AirSickness(&l); got != "" {
			t.Errorf("%s has %s", name, got)
		}
	}
	if (*Campaign)(nil).AirSickness(loc) != "" || c.AirSickness(nil) != "" {
		t.Error("nothing to look at, and a sickness")
	}
	if c.AirSicknessKnown(loc) {
		t.Fatal("known before anyone had it")
	}
	if !c.NoteAirSickness(loc, "Ryn", c.AirSickness(loc)) || !c.AirSicknessKnown(loc) || c.NoteAirSickness(loc, "Dax", c.AirSickness(loc)) {
		t.Error("the first case: noted once, and known after")
	}
}
