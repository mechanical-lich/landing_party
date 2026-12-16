package game

import (
	"math/rand"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
)

// A changed person sours on those near and draws them: over a day aboard
// their opinions of the others fall and the others' of them rise.
func TestStrangeChangedPerson(t *testing.T) {
	_, wm := livesExpedition(t, 64)
	people := soleShip(wm).colonists()
	a := people[0]
	if !wm.laterOutcome(soleShip(wm), a, outcomeChanged, rand.New(rand.NewSource(1))) || !components.LifeOf(a).Changed {
		t.Fatal("not changed")
	}
	if wm.laterOutcome(soleShip(wm), a, outcomeChanged, rand.New(rand.NewSource(1))) {
		t.Error("changed twice")
	}
	setHour(wm, 10)
	shipTicks(wm, 600)
	l := components.LifeOf(a)
	aid := components.EnsureStableID(a)
	sour, drawn := 0, 0
	for _, o := range people[1:] {
		if tie := lives.TieOf(l, components.EnsureStableID(o)); tie != nil && tie.Opinion < 0 {
			sour++
		}
		if tie := lives.TieOf(components.LifeOf(o), aid); tie != nil && tie.Opinion > 0 {
			drawn++
		}
	}
	if sour == 0 || drawn == 0 {
		t.Errorf("after a day: sour on %d, drawn %d", sour, drawn)
	}
}

// A robot awake through a hop is corrupted (half speed, darkened) or
// turned (takes no work), once.
func TestStrangeRobots(t *testing.T) {
	_, wm := livesExpedition(t, 62)
	hx, hy, hz := ship.HullCenter()
	add := func() *components.WorkerComponent {
		x, y, z := freeLandingTile(soleShip(wm).level(), hx, hy, hz)
		r, err := factory.Create("hauler_robot", x, y, z)
		if err != nil {
			t.Fatal(err)
		}
		tagColonistSettlement(r, soleShip(wm).name())
		soleShip(wm).level().AddEntity(r)
		return r.GetComponent(components.Worker).(*components.WorkerComponent)
	}
	add()
	add()
	robots := soleShip(wm).robotsAboard()
	if len(robots) != 2 {
		t.Fatalf("%d robots aboard", len(robots))
	}
	wm.robotOutcome(robots[0], outcomeCorrupt)
	wc := robots[0].GetComponent(components.Worker).(*components.WorkerComponent)
	if !robotCorrupt(robots[0]) || wc.WorkMult != 0.5 {
		t.Errorf("corrupt: look %v, work x%v", robotCorrupt(robots[0]), wc.WorkMult)
	}
	wm.robotOutcome(robots[0], outcomeCorrupt)
	if wc.WorkMult != 0.5 {
		t.Error("corrupted twice")
	}
	wm.robotOutcome(robots[1], outcomeTurned)
	wc2 := robots[1].GetComponent(components.Worker).(*components.WorkerComponent)
	if wc2.AllowedTasks == nil || len(wc2.AllowedTasks) != 0 {
		t.Errorf("turned robot still takes work: %v", wc2.AllowedTasks)
	}
	if len(soleShip(wm).awakeAboard()) != len(soleShip(wm).colonists()) {
		t.Error("robots not on the awake list")
	}
}

// A haunt leaves a found thing aboard: nobody works near it (its own tile
// excepted), everyone aboard takes the mood each day it remains, and with it
// gone both end. An incursion puts hostiles aboard.
func TestStrangeHauntAndIncursion(t *testing.T) {
	_, wm := livesExpedition(t, 63)
	rng := rand.New(rand.NewSource(5))
	wm.haunt(soleShip(wm), rng)
	found := soleShip(wm).foundAboard()
	if len(found) != 1 {
		t.Fatalf("%d found things aboard", len(found))
	}
	pc, _ := entityPos(found[0])
	lvl := soleShip(wm).level()
	if !wm.shunned(lvl, pc.GetX()+1, pc.GetY(), pc.GetZ()) || wm.shunned(lvl, pc.GetX(), pc.GetY(), pc.GetZ()) {
		t.Error("shunning wrong beside or on the thing")
	}
	if !found[0].HasComponent(components.Choppable) {
		t.Error("a found thing cannot be destroyed")
	}
	wm.hauntDaily()
	for _, e := range soleShip(wm).people() {
		if !lives.HasMood(components.LifeOf(e), lives.MoodShipWrong) {
			t.Errorf("%s unbothered by the thing aboard", colonistName(e))
		}
	}
	lvl.RemoveEntity(found[0])
	if len(soleShip(wm).foundAboard()) != 0 || wm.shunned(lvl, pc.GetX()+1, pc.GetY(), pc.GetZ()) {
		t.Error("the thing's weight outlived it")
	}

	before := 0
	for _, e := range lvl.Entities {
		if components.IsAttackTarget(e) {
			before++
		}
	}
	wm.incursion(soleShip(wm), rng)
	after := 0
	for _, e := range lvl.Entities {
		if components.IsAttackTarget(e) {
			after++
		}
	}
	if after <= before || after-before > 3 {
		t.Errorf("incursion: %d hostiles, was %d", after, before)
	}
}

// A derelict a rival's hop left (stage 6) is built where the player lands:
// the crashed_ship fixture with its params runs.
func TestDerelictFixtureBuilds(t *testing.T) {
	withSites(t)
	c, wm := livesExpedition(t, 64)
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	loc := c.Locations[c.StartID]
	loc.AddFixture(campaign.QuestFixture{Kind: campaign.DerelictKind, Structure: "crashed_ship", StructW: 29, StructH: 15, EventID: "evX",
		Params: map[string]string{"class": "freighter", "crew": "dead", "occupants": "cryo", "damage": "1"}})
	lvl := wm.Current().level
	walls := func() int {
		n := 0
		for i := range lvl.Data {
			if !lvl.Data[i].Middle.IsEmpty() {
				n++
			}
		}
		return n
	}
	before := walls()
	spawnLocationFixtures(c, loc, lvl)
	f := loc.Fixtures[len(loc.Fixtures)-1]
	if !f.Spawned || walls() == before {
		t.Errorf("derelict not built: spawned %v, walls %d -> %d", f.Spawned, before, walls())
	}
}
