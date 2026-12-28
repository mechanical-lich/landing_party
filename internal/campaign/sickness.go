package campaign

import (
	"github.com/mechanical-lich/landing_party/internal/sickness"
)

// Sick worlds (wounds_sickness_plan.md, stage 3, piece 4; docs/developer/wounds.md,
// "Sickness"). Which they are is worked out from the site each time, and never
// saved.

// firstSickness is the live event that records the first case a world's air
// gave: the Legends tell it, and the Star Map names the sickness from then on.
const firstSickness = "first_sickness"

// AirSickness is the kind of sickness loc's air carries, "" for none: by its
// map type, its story and its seed. Never on a first landing (within the safe
// start radius of a landfall), the Training Ground or a mission's own world.
func (c *Campaign) AirSickness(loc *Location) string {
	if c == nil || !loc.HasSite() || loc.Tutorial || loc.Mission || c.firstLanding(loc) {
		return ""
	}
	story := ""
	if site := c.SiteHistory(loc); site != nil && site.Chapter != "" {
		if ev := c.History.Event(site.Chapter); ev != nil {
			story = ev.Type
		}
	}
	return sickness.WorldAir(loc.MapID, story, loc.Seed)
}

// AirSicknessKnown reports that someone has fallen sick from loc's air, so the
// player knows what it carries.
func (c *Campaign) AirSicknessKnown(loc *Location) bool {
	site := c.SiteHistory(loc)
	if site == nil {
		return false
	}
	for _, id := range site.Events {
		if ev := c.History.Event(id); ev != nil && ev.Type == firstSickness {
			return true
		}
	}
	return false
}

// NoteAirSickness records that colonist fell sick with kind from loc's air. It
// reports whether they are the first there.
func (c *Campaign) NoteAirSickness(loc *Location, colonist, kind string) bool {
	if c == nil || loc == nil || c.AirSicknessKnown(loc) {
		return false
	}
	return c.RecordLive(firstSickness, loc, map[string]string{"colonist": colonist, "sickness": sickness.Name(kind)}) != ""
}
