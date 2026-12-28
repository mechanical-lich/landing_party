package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/mlge/ecs"
)

// look has the ships looked over n times.
func look(wm *WorldManager, n int) {
	for i := 0; i < n; i++ {
		wm.Campaign.StarTick = (wm.Campaign.StarTick/shipWatchEvery + 1) * shipWatchEvery
		wm.watchShips()
	}
}

// warnings counts the ship's reports that hold text.
func warnings(wm *WorldManager, text string) int {
	n := 0
	for _, r := range soleShip(wm).rec.Reports {
		if strings.Contains(r.Text, text) {
			n++
		}
	}
	return n
}

// With nothing left to eat a person aboard is warned of at hunger 80, once a
// bout, and it stops a fast forward; with food in reach they are not.
func TestWarnedBeforeStarvingWithNoFood(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	e := crew[0]
	nc, text := needsOf(e), colonistName(e)+" is very hungry and will starve: there is nothing left to eat."
	nc.Hunger = 85
	look(wm, 20)
	if n := warnings(wm, "very hungry"); n != 0 {
		t.Fatalf("%d warnings with food in the hold", n)
	}
	noFoodAboard(lvl)
	nc.Hunger = 79
	look(wm, 3)
	if n := warnings(wm, "very hungry"); n != 0 {
		t.Fatalf("%d warnings at hunger 79", n)
	}
	nc.Hunger, wm.fastForward = 80, true
	look(wm, 1)
	if warnings(wm, text) != 1 || wm.fastForward {
		t.Fatalf("at 80: %d warnings, fast forward %v", warnings(wm, text), wm.fastForward)
	}
	wm.fastForward = true
	nc.Hunger = 88
	look(wm, 10)
	if warnings(wm, text) != 1 || !wm.fastForward {
		t.Errorf("the same bout: %d warnings, fast forward %v", warnings(wm, text), wm.fastForward)
	}
	nc.Hunger = 91
	look(wm, 5)
	if n := warnings(wm, colonistName(e)+" is starving"); n != 1 || warnings(wm, text) != 1 {
		t.Errorf("starving: %d alerts, %d warnings", n, warnings(wm, text))
	}
	nc.Hunger = 30
	look(wm, 1)
	nc.Hunger = 82
	look(wm, 1)
	if warnings(wm, text) != 2 {
		t.Errorf("a new bout: %d warnings, want 2", warnings(wm, text))
	}
}

// Raw algae is food to them; someone down has a warning of their own; and one
// whose food runs out while they are that hungry is warned of then.
func TestNotWarnedOfWhoCanEat(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	noFoodAboard(lvl)
	addToStorage(holdOf(t, wm), "algae", 5)
	needsOf(crew[0]).Hunger = 85
	look(wm, 10)
	if n := warnings(wm, "very hungry"); n != 0 {
		t.Fatalf("%d warnings with algae in the hold", n)
	}
	woundPerson(t, crew[1], "cut", "grave")
	needsOf(crew[1]).Hunger = 85
	noFoodAboard(lvl)
	look(wm, 1)
	if warnings(wm, colonistName(crew[0])+" is very hungry") != 1 || warnings(wm, colonistName(crew[1])) != 0 {
		t.Errorf("reports: %+v", soleShip(wm).rec.Reports)
	}
}

// Food behind walls is no food: warned of after a few looks, not at the first.
func TestWarnedWithNoWayToFood(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	e := crew[0]
	bagOf(e).Bag = nil
	x, y, z := openRow(t, wm, lvl)
	for _, o := range append([]*ecs.Entity(nil), crew[1:]...) {
		needsOf(o).Hunger = 0
	}
	put(lvl, e, x+1, y, z)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx != 0 || dy != 0 {
				lvl.PaintTile(x+1+dx, y+dy, z, "hull_wall", 0)
			}
		}
	}
	needsOf(e).Hunger = 85
	look(wm, noWayLooks-1)
	if n := warnings(wm, "very hungry"); n != 0 {
		t.Fatalf("%d warnings before it is sure", n)
	}
	look(wm, 1)
	if warnings(wm, colonistName(e)+" is very hungry and will starve: there is no way to any food.") != 1 {
		t.Errorf("reports: %+v", soleShip(wm).rec.Reports)
	}
}

// A save loaded with someone already warned of does not warn again.
func TestUnfedAtLoadNotWarnedAgain(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	noFoodAboard(lvl)
	needsOf(crew[0]).Hunger = 85
	wm.resumedFromSave()
	look(wm, 5)
	if n := warnings(wm, "very hungry"); n != 0 {
		t.Errorf("%d warnings after the load", n)
	}
	needsOf(crew[1]).Hunger = 85
	look(wm, 1)
	if warnings(wm, colonistName(crew[1])+" is very hungry") != 1 {
		t.Error("someone hungry since the load was not warned of")
	}
}
