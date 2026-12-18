package game

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
)

// A site's condition from orbit (derelicts stage 2; the owner, 2026-12-15:
// the Star Map hints at it). Read from the same rolls the place is built
// with, from seeds known before it is built: a station's (the site's seed
// and its plan), a history wreck's (its stamp's place_seed) and a fixture's
// (fixturePlaceSeed). Not known, so not said: a wreck a scenario stamps
// (its seed comes from where it lands), a station's docked wreck (the line
// speaks of the station), the saucer and a rival's living ship (no decay).

// siteCondition is what a site's main place will be found as.
type siteCondition struct {
	Look derelict.Look
	// Live: a station whose grid is still live.
	Live bool
	// Seed is the place's own seed (tests match it to what is built).
	Seed int64
}

// wreckParamsLook is a crashed_ship's look from its params and seed, ok
// false for one with no decay (the saucer, looks none).
func wreckParamsLook(params map[string]any, seed int64) (derelict.Look, bool) {
	class, _ := params["class"].(string)
	if class == "saucer" {
		return derelict.Look{}, false
	}
	if v, _ := params["looks"].(string); v == "none" {
		return derelict.Look{}, false
	}
	return derelict.Override(derelict.RollShip(class, seed), params), true
}

// siteConditionOf is a site's main place as it will be found: a mission's
// or a lost rival's wreck first, else its station, else the first wreck its
// history left. ok false when it has none the game can know before landing.
func siteConditionOf(c *campaign.Campaign, loc *campaign.Location) (siteCondition, bool) {
	if c == nil || loc == nil {
		return siteCondition{}, false
	}
	for i := range loc.Fixtures {
		f := &loc.Fixtures[i]
		if f.Structure != "crashed_ship" {
			continue
		}
		seed := int64(fixturePlaceSeed(loc, f, i))
		params := make(map[string]any, len(f.Params))
		for k, v := range f.Params {
			params[k] = v
		}
		if look, ok := wreckParamsLook(params, seed); ok {
			return siteCondition{Look: look, Seed: seed}, true
		}
	}
	site := c.SiteHistory(loc)
	if c.History == nil || site == nil {
		return siteCondition{}, false
	}
	lib, err := history.DefaultLibrary()
	if err != nil {
		return siteCondition{}, false
	}
	ev := c.History.Evidence(lib, site)
	if ev.Station != nil {
		params := map[string]any{}
		if md := mapdef.ByID(loc.MapID); md != nil {
			for k, v := range md.TerrainParams {
				params[k] = v
			}
		}
		look := generation.StationLook(params, ev.Station, loc.Seed)
		return siteCondition{Look: look, Live: generation.StationGridLive(ev.Station, look, loc.Seed), Seed: loc.Seed}, true
	}
	for _, fb := range ev.Features {
		if s, _ := fb.Params["script"].(string); s != "crashed_ship" {
			continue
		}
		seed, ok := sitescript.ParamInt64(fb.Params, "place_seed")
		if !ok {
			continue
		}
		if look, ok := wreckParamsLook(fb.Params, seed); ok {
			return siteCondition{Look: look, Seed: seed}, true
		}
	}
	return siteCondition{}, false
}

// Line is what a crew sees of the place from orbit (DRAFT): its age and,
// for a station, whether its lights are on. Never its growth.
func (sc siteCondition) Line() string {
	if sc.Look.Kind == derelict.Station {
		switch {
		case sc.Live:
			return "From orbit: the station's lights are still on." // DRAFT
		case sc.Look.Decay == derelict.Clean:
			return "From orbit: the station is dark, its hull whole and bright." // DRAFT
		case sc.Look.Decay == derelict.Stained:
			return "From orbit: the station is dark and weathered, but whole." // DRAFT
		case sc.Look.Decay == derelict.Failing:
			return "From orbit: the station is dark, its hull holed in places." // DRAFT
		default:
			return "From orbit: the station is long dead, open to space." // DRAFT
		}
	}
	switch sc.Look.Decay {
	case derelict.Clean:
		return "From orbit: a wreck, lately down, its lights still burning." // DRAFT
	case derelict.Stained:
		return "From orbit: a wreck, some years down." // DRAFT
	case derelict.Failing:
		return "From orbit: a wreck, decades down, its hull torn." // DRAFT
	}
	return "From orbit: a wreck, long dead, half fallen in." // DRAFT
}

// conditionLine is the Star Map's condition line for a site ("" for none),
// cached by the site and its fixtures.
func (p *starMapPanel) conditionLine(loc *campaign.Location) string {
	if loc == nil {
		return ""
	}
	key := fmt.Sprintf("%s/%d", loc.ID, len(loc.Fixtures))
	if p.conditions == nil {
		p.conditions = map[string]string{}
	}
	if line, ok := p.conditions[key]; ok {
		return line
	}
	line := ""
	if sc, ok := siteConditionOf(p.campaign, loc); ok {
		line = sc.Line()
	}
	p.conditions[key] = line
	return line
}
