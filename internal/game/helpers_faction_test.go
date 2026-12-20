package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
)

// Faction sites: stepping a level, travel without stepping, the mirror
// settlement, and the autonz doctrine.

// stepLevel steps ms n ticks as the game's Update does.
func stepLevel(ms *MainState, n int, each func(tick int)) {
	for tick := 1; tick <= n; tick++ {
		fspath.ResetFrameCounter()
		ms.stepWorld()
		if ms.wm != nil {
			ms.wm.TickBackground(ms)
		}
		if ms.tick%30 == 0 {
			ms.purgeCompletedTasks()
		}
		ms.advanceClock()
		if each != nil {
			each(tick)
		}
	}
}

// travelUnstepped jumps the ship to id with the trip's days of Tier 1
// skipped, for a test that set up a presence there as it wants it on the
// level: since the day length plan's stage 3 a day is 24 work steps, which
// would grow a camp or fill a landed ship's hold (and send it off) on the
// way.
func travelUnstepped(t *testing.T, wm *WorldManager, id string) {
	t.Helper()
	c := wm.Campaign
	c.FactionDay = c.StarDate + history.StarDate(c.TravelDays(runShip(c), id))
	if err := wm.Travel(id); err != nil {
		t.Fatal(err)
	}
}

// siteTicksPerDay is the site play stepDays runs after each day turns.
const siteTicksPerDay = 750

// mirrorOnStart puts a planet-carried mirror presence of pop on the start
// system of a fresh expedition, enters it with the party and returns the
// level, the location and the presence.
func mirrorOnStart(t *testing.T, seed int64, pop int) (*WorldManager, *MainState, *campaign.Location) {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("Mirror", seed, false)
	if err != nil {
		t.Fatal(err)
	}
	loc := c.Locations[c.StartID]
	d := campaign.LoadFactionData().Doctrine("mirror")
	if d == nil || d.Settlement == nil {
		t.Fatal("no mirror doctrine with a settlement")
	}
	loc.Factions = append(loc.Factions, campaign.FactionPresence{
		ID: "fpm", Faction: "mirror", Doctrine: campaign.RivalColonyDoctrine, Population: pop,
		Stockpile: map[string]int{"metal": 30, "crystal": 15, "wood": 12}, Seed: seed*31 + 7,
		LastShotDay: campaign.NeverFired,
	})
	travelUnstepped(t, wm, c.StartID)
	crew := soleShip(wm).colonists()
	if err := wm.BeamDown(crew[0]); err != nil {
		t.Fatal(err)
	}
	ms, err := wm.EnterCurrent()
	if err != nil {
		t.Fatal(err)
	}
	return wm, ms, loc
}

// neutralMirror undoes the contact a beam-down onto the mirror's site made,
// for tests of its building rather than its fighting (phase D: a hostile
// mirror raids).
func neutralMirror(t *testing.T, ms *MainState, loc *campaign.Location) {
	t.Helper()
	ms.campaign.SetStance("mirror", campaign.StanceNeutral, loc)
	components.SetFactionHostile("mirror", false)
	t.Cleanup(components.ResetFactionHostility)
}

func autonzDoc(t *testing.T) *campaign.Doctrine {
	t.Helper()
	d := campaign.LoadFactionData().Doctrine("autonz")
	if d == nil {
		t.Fatal("no autonz doctrine")
	}
	return d
}
