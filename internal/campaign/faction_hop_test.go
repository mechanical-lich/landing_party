package campaign

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/history"
)

// A rival ship's long straight flight comes out wrong: on arrival it is
// lost with its crew, a Legends line records it, and its derelict waits at
// the destination (a crashed_ship fixture, crew dead). A flight through the
// gates, a ship bound home and a mothership never go wrong; the roll is the
// flight's own, the same twice.
func TestRivalHopGoesWrong(t *testing.T) {
	c, d, f, _ := greyTestCampaign(t)
	to := c.Locations["b"]
	c.setOut(d, f, c.Locations["ore"], to, 1)
	if f.Landed() {
		t.Fatal("not in flight")
	}
	// A flight long enough that the roll cannot miss.
	f.ArriveDay = f.LaunchDay + history.StarDate(int(1/TravelCfg().RivalWrongPerDay)+1)
	if !c.hopGoesWrong(f) || !c.hopGoesWrong(f) {
		t.Fatal("a certain hop did not go wrong")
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
	var der *QuestFixture
	for i := range to.Fixtures {
		if to.Fixtures[i].Kind == DerelictKind {
			der = &to.Fixtures[i]
		}
	}
	if der == nil || der.Structure != "crashed_ship" || der.Params["crew"] != "dead" || der.Params["class"] != "saucer" {
		t.Fatalf("derelict %+v", der)
	}
	if o := der.Params["occupants"]; o != "none" && o != "cryo" {
		t.Errorf("occupants %q", o)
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

// noRivalHops switches hop risk off for a test that pins an off-screen
// history and is not about it (stage 6 would lose a ship in its run).
func noRivalHops(t *testing.T) {
	rivalHopRisk = false
	t.Cleanup(func() { rivalHopRisk = true })
}
