package campaign

import "testing"

// Every charted site carries its history's tier for the Star Map.
func TestContentLocationsCarryTier(t *testing.T) {
	useRepoData(t)
	seen := map[string]int{}
	for seed := int64(1); seed <= 20; seed++ {
		c := genCampaign(t, seed)
		for _, loc := range c.Locations {
			site := c.SiteHistory(loc)
			if site == nil {
				if loc.Tier != "" {
					t.Errorf("seed %d %s: tier %q without a history", seed, loc.ID, loc.Tier)
				}
				continue
			}
			if loc.Tier == "" || loc.Tier != site.Tier {
				t.Errorf("seed %d %s: location tier %q, site tier %q", seed, loc.ID, loc.Tier, site.Tier)
			}
			seen[loc.Tier]++
		}
	}
	for _, tier := range []string{"threat", "hazard", "quiet"} {
		if seen[tier] == 0 {
			t.Errorf("no charted site is %s", tier)
		}
	}
}
