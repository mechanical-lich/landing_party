package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

const gutRot = "gut_rot"

// rawChance gives the test sickness data in which every raw food that can
// sicken does so by p.
func rawChance(t *testing.T, p float64) {
	t.Helper()
	d := *sickness.Get()
	d.Raw = map[string]sickness.Source{}
	for id, r := range sickness.Get().Raw {
		d.Raw[id] = sickness.Source{Kind: r.Kind, Chance: p}
	}
	t.Cleanup(sickness.Set(&d))
}

// Raw algae, beans and lichen can give Gut rot; other raw food and anything
// cooked cannot, whoever eats it; and a child, or someone with no life, never
// falls sick of any.
func TestGutRotFromRawFood(t *testing.T) {
	rawChance(t, 1)
	_, lvl, crew := sickShip(t, 10)
	e, child, rival := crew[0], crew[1], crew[2]
	child.Blueprint = "youngster"
	rival.RemoveComponent(components.Life)
	for bp, want := range map[string]bool{"algae": true, "bean": true, "lichen": true,
		"fruit": false, "grain": false, "tuber": false, "gourd": false, "milk": false, "bloompod": false,
		"algae_mash": false, "meal": false, "hearty_meal": false, "ration_pack": false} {
		e.RemoveComponent(components.Sickness)
		dressed(t, e) // an outfit does not help
		for _, p := range []*ecs.Entity{e, child, rival} {
			workerai.NoteAte(lvl, p, makeItem(t, bp), 10)
		}
		turnsOf(lvl, 1, nil, e, child, rival)
		if has(e, gutRot) != want {
			t.Errorf("%s: sick %v, want %v", bp, sickOf(e), want)
		}
		if want && sickOf(e)[0].Cause != "raw "+strings.ToLower(wounds.CauseName(makeItem(t, bp))) {
			t.Errorf("%s: cause %q", bp, sickOf(e)[0].Cause)
		}
		if workerai.Sick(child) || workerai.Sick(rival) {
			t.Fatalf("%s sickened a child or a rival's", bp)
		}
	}
}

// A hungry crew with only raw algae eats it and one falls sick of it: the news.
func TestGutRotInPlay(t *testing.T) {
	rawChance(t, 1)
	wm, _, crew := sickShip(t, 10)
	noFoodAboard(soleShip(wm).level())
	addToStorage(holdOf(t, wm), "algae", 60)
	needsOf(crew[0]).Hunger = 80
	for i := 0; i < 600 && !has(crew[0], gutRot); i++ {
		shipTicks(wm, 1)
	}
	if !newsHas(colonistName(crew[0]) + " has Gut rot from raw algae.") {
		t.Errorf("no news; sick %v, hunger %d", sickOf(crew[0]), needsOf(crew[0]).Hunger)
	}
}

// What being underfed does, step by step, and that it goes with food alone.
func TestUnderfedEffects(t *testing.T) {
	wm, _, crew := sickShip(t, 10)
	e := crew[0]
	l, nc, day := components.LifeOf(e), needsOf(e), wounds.Get().TurnsPerDay
	l.Age, nc.Exhaustion = 30, 0 // neither old nor tired: only hunger to raise the odds
	mood := func() int {
		for _, m := range l.Moods {
			if m.ID == workerai.MoodUnderfed {
				return m.Value
			}
		}
		return 0
	}
	for _, tc := range []struct {
		unfed, mood int
		work        float64
		tag         string
		badly       bool
	}{{day/2 - 10, 0, 1, "", false}, {day/2 + 10, -5, 0.9, " [underfed]", false}, {day + 10, -10, 0.75, " [underfed]", true}} {
		nc.Hunger, nc.Unfed = 20, tc.unfed
		shipTicks(wm, 25)
		if got := mood(); got != tc.mood {
			t.Errorf("%d: mood %d, want %d", tc.unfed, got, tc.mood)
		}
		if got := workerai.UnderfedWorkMult(e); got != tc.work {
			t.Errorf("%d: work %v, want %v", tc.unfed, got, tc.work)
		}
		if got := underfedTag(e); got != tc.tag {
			t.Errorf("%d: tag %q, want %q", tc.unfed, got, tc.tag)
		}
		if got := workerai.SleepHeals(e); got == tc.badly {
			t.Errorf("%d: sleep heals %v", tc.unfed, got)
		}
		if got, want := workerai.TurnOdds(e) > 1, tc.badly; got != want {
			t.Errorf("%d: worsens as the hungry %v, want %v", tc.unfed, got, want)
		}
	}
	if workerai.Sick(e) || sickness.Untreated(components.SicknessOf(e)) {
		t.Error("the Medic has something to treat")
	}
	nc.Unfed = 1
	shipTicks(wm, 60)
	if nc.Unfed != 0 || mood() != 0 {
		t.Errorf("fed: count %d, mood %d", nc.Unfed, mood())
	}
}

// Whose hungry turns count: the player's grown people. Not a child's, a
// prisoner's, nor those of someone with no life (a rival's, an observer run's,
// a robot, the other races).
func TestWhoIsUnderfed(t *testing.T) {
	_, _, crew := sickShip(t, 10)
	crew[1].Blueprint = "youngster"
	crew[2].RemoveComponent(components.Life)
	crew[3].RemoveComponent(components.Life)
	crew[3].AddComponent(&components.PrisonerComponent{})
	for i, e := range crew[:4] {
		nc := needsOf(e)
		nc.Hunger = 80
		workerai.TickUnderfed(e, nc)
		if want := map[bool]int{true: 1, false: 0}[i == 0]; nc.Unfed != want {
			t.Errorf("person %d: count %d, want %d", i, nc.Unfed, want)
		}
	}
}

// The count comes through a save, and a save from before it loads with none.
func TestUnderfedSaveRoundTrip(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	needsOf(crew[0]).Unfed = 950
	name := colonistName(crew[0])
	if got := needsOf(personNamed(t, saveLoadLevel(t, lvl, nil), name)).Unfed; got != 950 {
		t.Errorf("loaded %d", got)
	}
	old := func(b []byte) []byte { return []byte(strings.ReplaceAll(string(b), `"Unfed":950`, `"_":0`)) }
	if got := needsOf(personNamed(t, saveLoadLevel(t, lvl, old), name)).Unfed; got != 0 {
		t.Errorf("an older save loads with %d", got)
	}
}

// A crew living on raw algae, none of whom falls sick of it, lives its day
// exactly as it did before either: the count and the rolls touch nothing.
func TestRawFoodCrewRunsTheSame(t *testing.T) {
	run := func(t *testing.T, on bool) string {
		d := *sickness.Get()
		if on {
			d.Raw = map[string]sickness.Source{"algae": {Kind: gutRot, Chance: 1e-9}}
		} else {
			d.Raw, d.Underfed = nil, sickness.Underfed{}
		}
		defer sickness.Set(&d)()
		wm, _, crew := sickShip(t, 10)
		noFoodAboard(soleShip(wm).level())
		addToStorage(holdOf(t, wm), "algae", 200)
		seedGlobalRand(t, 1)
		for i, e := range crew {
			needsOf(e).Hunger = 60 + 4*i
		}
		var b strings.Builder
		for i := 0; i < 40; i++ {
			shipTicks(wm, 150)
			for _, e := range crew {
				pc, _ := entityPos(e)
				ai := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
				fmt.Fprintln(&b, i, colonistName(e), pc.GetX(), pc.GetY(), ai.State, needsOf(e).Hunger, needsOf(e).Exhaustion, hpOf(e).Health, components.LifeOf(e).Mood)
			}
		}
		for _, e := range crew {
			if workerai.Sick(e) {
				t.Fatalf("%s fell sick: the runs cannot be compared", colonistName(e))
			}
		}
		return b.String()
	}
	var with, without string
	t.Run("with", func(t *testing.T) { with = run(t, true) })
	t.Run("without", func(t *testing.T) { without = run(t, false) })
	if with == "" || with != without {
		t.Fatal("the runs differ")
	}
}
