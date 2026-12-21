package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// Multiple ships, stage 4 (docs/brainstorm/multiple_ships_plan.md): people,
// sleepers and cargo move between two of the player's ships at the same
// place, never between ships apart; the greys' lines name their ship and
// their ships have grey names.

// A person awake moves across: off one level onto the other, a worker of
// the other's settlement, counted against its awake limit; past the limit
// it is refused.
func TestTransferPerson(t *testing.T) {
	_, first, second := twoShips(t, 42, "")
	wm := first.wm
	e := first.colonists()[0]
	n1, n2 := len(first.colonists()), len(second.colonists())
	if err := wm.TransferPerson(e, second.rec.ID); err != nil {
		t.Fatal(err)
	}
	if wm.shipOfEntity(e) != second || !components.IsColonyWorker(e, second.name()) || first.has(e) {
		t.Fatal("the person is not aboard the second ship, its own")
	}
	if len(first.colonists()) != n1-1 || len(second.colonists()) != n2+1 {
		t.Errorf("awake %d/%d, was %d/%d", len(first.colonists()), len(second.colonists()), n1, n2)
	}
	if wc := e.GetComponent(components.Worker).(*components.WorkerComponent); wc.CurrentTask != nil {
		t.Error("the person kept a task of the other ship's")
	}
	// The awake limit: its floor at those awake, and no beds to raise it
	// (the beds aboard set it: ship stations, stage 2a).
	second.rec.RosterCap = len(second.colonists())
	for _, list := range [][]*ecs.Entity{second.level().Entities, second.level().StaticEntities} {
		for _, b := range list {
			b.RemoveComponent(components.Bed)
		}
	}
	if second.awakeLimit() != len(second.colonists()) {
		t.Fatalf("awake limit %d, want %d", second.awakeLimit(), len(second.colonists()))
	}
	if err := wm.TransferPerson(first.colonists()[0], second.rec.ID); err == nil || !strings.Contains(err.Error(), "awake") {
		t.Errorf("moved past the awake limit: %v", err)
	}
}

// A sleeper moves across into a free powered pod, asleep, with their body.
func TestTransferSleeper(t *testing.T) {
	_, first, second := twoShips(t, 42, "")
	wm := first.wm
	pods := first.sleepersAboard()
	if len(pods) == 0 || second.freePods() == 0 {
		t.Fatal("setup: no sleeper, or no free pod across")
	}
	name := components.StasisPodOf(pods[0]).Sleeper.Name
	s1, s2, free := first.sleepersLeft(), second.sleepersLeft(), second.freePods()
	if err := wm.TransferSleeper(pods[0], second.rec.ID); err != nil {
		t.Fatal(err)
	}
	if first.sleepersLeft() != s1-1 || second.sleepersLeft() != s2+1 || second.freePods() != free-1 {
		t.Errorf("sleepers %d/%d, was %d/%d", first.sleepersLeft(), second.sleepersLeft(), s1, s2)
	}
	found := false
	for _, p := range second.sleepersAboard() {
		if components.StasisPodOf(p).Sleeper.Name == name {
			found = true
		}
	}
	if !found {
		t.Errorf("%s is not asleep aboard the second ship", name)
	}
}

// Cargo moves across: what leaves is what lands; nothing more than there
// is; the total kept.
func TestTransferCargo(t *testing.T) {
	_, first, second := twoShips(t, 42, "")
	wm := first.wm
	f1, f2 := fuelOf(first), fuelOf(second)
	n, err := wm.TransferCargo(first.rec.ID, second.rec.ID, "fuel", 7)
	if err != nil || n != 7 || fuelOf(first) != f1-7 || fuelOf(second) != f2+7 {
		t.Fatalf("sent %d (%v): fuel %d/%d, was %d/%d", n, err, fuelOf(first), fuelOf(second), f1, f2)
	}
	n, err = wm.TransferCargo(second.rec.ID, first.rec.ID, "fuel", 1000)
	if err != nil || n != f2+7 || fuelOf(second) != 0 || fuelOf(first) != f1+f2 {
		t.Errorf("all back: sent %d (%v): fuel %d/%d", n, err, fuelOf(first), fuelOf(second))
	}
	if _, err := wm.TransferCargo(second.rec.ID, first.rec.ID, "fuel", 1); err == nil {
		t.Error("sent fuel from an empty hold")
	}
	if _, err := wm.TransferCargo(first.rec.ID, first.rec.ID, "fuel", 1); err == nil {
		t.Error("sent fuel to the same ship")
	}
}

// Nothing moves between ships apart, or with one under way.
func TestTransferRefusedApart(t *testing.T) {
	playedJourneys(t)
	w, first, second := twoShips(t, 42, "")
	wm := w.wm
	_ = wm.setViewShip(second.rec.ID)
	if err := wm.BeginJourney(w.empty, campaign.ModeRegular); err != nil {
		t.Fatal(err)
	}
	check := func(when string) {
		t.Helper()
		if err := wm.TransferPerson(first.colonists()[0], second.rec.ID); err == nil {
			t.Errorf("%s: a person moved", when)
		}
		if err := wm.TransferSleeper(first.sleepersAboard()[0], second.rec.ID); err == nil {
			t.Errorf("%s: a sleeper moved", when)
		}
		if _, err := wm.TransferCargo(first.rec.ID, second.rec.ID, "fuel", 1); err == nil {
			t.Errorf("%s: cargo moved", when)
		}
		if len(wm.shipsWith(first)) != 0 {
			t.Errorf("%s: ships with the first %d", when, len(wm.shipsWith(first)))
		}
	}
	check("under way")
	runOut(t, wm)
	if second.rec.LocationID != w.empty {
		t.Fatalf("setup: the second ship at %q", second.rec.LocationID)
	}
	check("apart")
}

// The Ships tab moves people and cargo to the other ship at the place, and
// shows nothing of it with one ship.
func TestShipsTabTransfers(t *testing.T) {
	w, _, second := twoShips(t, 42, "")
	wm := w.wm
	sp := newShipsPanel(w.c, wm)
	x := sp.xfer
	if !x.shown() || x.to() != second {
		t.Fatalf("transfer section: shown %v, to %v", x.shown(), x.to())
	}
	n2 := len(second.colonists())
	x.people.SelectedIndex = 0
	x.sendPerson()
	if len(second.colonists()) != n2+1 {
		t.Errorf("Send across: %s", sp.status)
	}
	f2 := fuelOf(second)
	for i, bp := range x.stocks {
		if bp == "fuel" {
			x.cargo.SelectedIndex = i
		}
	}
	x.amount.SetText("5")
	x.sendCargo()
	if fuelOf(second) != f2+5 {
		t.Errorf("Send cargo: %s", sp.status)
	}
	one := newRemoteWorld(t, 41)
	if newShipsPanel(one.c, one.wm).xfer.shown() {
		t.Error("a transfer section with one ship")
	}
}

// The greys: their ships take grey names, a hull line and a shield
// repaired name their ship with two, and two saucers move cargo.
func TestGreyShipsTransfer(t *testing.T) {
	c, wm := greyRun(t, 7, 0)
	first := soleShip(wm)
	if shipNameType(c) != "greyish_ship" {
		t.Fatalf("name type %q", shipNameType(c))
	}
	if first.ms.hullWho() != "" || shipWordOfLevel(first.level()) != "Ship" {
		t.Error("a one-saucer run names its saucer")
	}
	second, err := wm.AddPlayerShip("")
	if err != nil {
		t.Fatal(err)
	}
	if len(strings.Fields(second.title())) != 2 {
		t.Errorf("grey ship name %q", second.title())
	}
	if second.ms.hullWho() != second.title()+": " || shipWordOfLevel(second.level()) != second.title() || shipWordOfLevel(&world.Level{}) != "Ship" {
		t.Errorf("hull line %q, shield line %q", second.ms.hullWho(), shipWordOfLevel(second.level()))
	}
	stock := storage.Summarize(storage.ShipProvider{Level: first.level()}, []string{first.name()})
	moved := false
	for bp, n := range stock {
		if n <= 0 {
			continue
		}
		before := storage.CountResource(storage.ShipProvider{Level: second.level()}, []string{second.name()}, bp)
		got, err := wm.TransferCargo(first.rec.ID, second.rec.ID, bp, 1)
		after := storage.CountResource(storage.ShipProvider{Level: second.level()}, []string{second.name()}, bp)
		if err != nil || got != 1 || after != before+1 {
			t.Errorf("%s across: %d (%v), %d -> %d", bp, got, err, before, after)
		}
		moved = true
		break
	}
	if !moved {
		t.Error("the first saucer's hold has nothing to move")
	}
}
