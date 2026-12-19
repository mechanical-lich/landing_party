package campaign

import (
	"math"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/history"
)

// A rival ship's long straight flight comes out wrong: on arrival it is
// lost with its crew, a Legends line records it, and the ship is left
// adrift a little short of the destination (getting_a_ship_plan.md, stage
// 3): an entry with no owner, its faction's make, crew dead, unseen, and
// no wreck on the destination's world. A flight through the
// gates, a ship bound home and a mothership never go wrong. The roll is the
// flight's own: asked twice it answers the same, and flights launched on
// different days roll apart.
func TestRivalHopGoesWrong(t *testing.T) {
	c, d, f, _ := greyTestCampaign(t)
	to := c.Locations["b"]
	c.setOut(d, f, c.Locations["ore"], to, 1)
	if f.Landed() {
		t.Fatal("not in flight")
	}
	// A flight long enough that the roll cannot miss.
	f.ArriveDay = f.LaunchDay + history.StarDate(int(1/TravelCfg().RivalWrongPerDay)+1)
	if !c.hopGoesWrong(f) {
		t.Fatal("a certain hop did not go wrong")
	}
	// Flights at about an even chance, one for each of twenty launch days:
	// each answers the same when asked again, and they do not all agree.
	if half := int(0.5 / TravelCfg().RivalWrongPerDay); half > 0 {
		wrong := 0
		for i := 0; i < 20; i++ {
			g := *f
			g.LaunchDay += history.StarDate(i)
			g.ArriveDay = g.LaunchDay + history.StarDate(half)
			first := c.hopGoesWrong(&g)
			if again := c.hopGoesWrong(&g); again != first {
				t.Fatalf("launch day %d: the roll changed when asked again (%v, then %v)", g.LaunchDay, first, again)
			}
			if first {
				wrong++
			}
		}
		if wrong == 0 || wrong == 20 {
			t.Errorf("twenty even-chance flights all rolled alike (%d wrong): the roll is not the flight's own", wrong)
		}
	}
	for _, safe := range []func(*Fleet){
		func(g *Fleet) { g.ViaA = "gate" },
		func(g *Fleet) { g.Returning = true },
		func(g *Fleet) { g.Mothership = true },
	} {
		g := *f
		safe(&g)
		if c.hopGoesWrong(&g) {
			t.Errorf("a safe flight went wrong: %+v", g)
		}
	}
	events := len(c.History.Events)
	c.StarDate = f.ArriveDay
	if c.stepShip(nil, LoadFactionData(), f, f.ArriveDay, func(string) bool { return false }) {
		t.Fatal("the lost ship survived")
	}
	if len(c.History.Events) != events+1 || c.History.Events[events].Type != "faction_ship_lost" {
		t.Fatalf("no faction_ship_lost line (%d events, was %d)", len(c.History.Events), events)
	}
	for i := range to.Fixtures {
		if to.Fixtures[i].Kind == DerelictKind {
			t.Errorf("a wreck was left on %s: %+v", to.ID, to.Fixtures[i])
		}
	}
	greys := len(c.ShipsOf(f.Presence.Faction))
	c.settleAdrift() // the day's walk ends
	s := c.ShipByID(f.ID)
	if s == nil || s.Owner != OwnerNone || s.Fleet != nil || s.Derelict == nil || !s.Deck {
		t.Fatalf("the lost ship is not adrift with no owner: %+v", s)
	}
	if got := len(c.ShipsOf(f.Presence.Faction)); got != greys-1 {
		t.Errorf("the greys fly %d ships, want %d", got, greys-1)
	}
	dl := s.Derelict
	if dl.Class != "saucer" || s.Make != "saucer" || dl.Faction != f.Presence.Faction {
		t.Errorf("derelict %+v (make %q)", dl, s.Make)
	}
	if dl.Occupants != "none" && dl.Occupants != "cryo" {
		t.Errorf("occupants %q", dl.Occupants)
	}
	place := c.Locations[s.LocationID]
	if place == nil || place.Kind != DriftKind || c.IsSeen(place) || c.DerelictAt(place.ID) != s {
		t.Fatalf("its place %+v", place)
	}
	if dist := math.Hypot(place.X-to.X, place.Y-to.Y); dist > derelict.AdriftData().HopBack+1e-6 || dist <= 0 {
		t.Errorf("left %.1f from %s, want within %v", dist, to.ID, derelict.AdriftData().HopBack)
	}
	if err := c.checkShips(); err != nil {
		t.Error(err)
	}
}

// With no ship flying long, nothing goes wrong: a short hop's chance is
// small, and over many short flights most land.
func TestRivalShortHopsMostlyLand(t *testing.T) {
	c, d, f, _ := greyTestCampaign(t)
	wrong := 0
	for day := 1; day <= 200; day++ {
		c.setOut(d, f, c.Locations["ore"], c.Locations["a"], history.StarDate(day))
		if c.hopGoesWrong(f) {
			wrong++
		}
	}
	if wrong > 40 {
		t.Errorf("%d of 200 short hops went wrong", wrong)
	}
}
