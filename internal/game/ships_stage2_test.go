package game

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/eventsystem"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/mlge/ecs"
)

// Multiple ships, stage 2 (docs/brainstorm/multiple_ships_plan.md): a
// second ship of the player's, made by the debug command, is its own place;
// both step at once; the view switches between them; both are saved with
// the view.

// twoShips is newRemoteWorld (a colony on a, the first ship over b) with a
// second ship of make made at b. a and b are the first and second ship.
func twoShips(t *testing.T, seed int64, mk string) (*remoteWorld, *playerShip, *playerShip) {
	t.Helper()
	w := newRemoteWorld(t, seed)
	first := soleShip(w.wm)
	second, err := w.wm.AddPlayerShip(mk)
	if err != nil {
		t.Fatal(err)
	}
	if len(w.wm.ships) != 2 || w.wm.viewedShip() != first {
		t.Fatalf("setup: %d ships, in view %v", len(w.wm.ships), w.wm.viewedShip())
	}
	return w, first, second
}

// shipState is everything of one ship another ship's doings must not move.
type shipState struct {
	Record    string
	Hold      map[string]int
	Fuel      int
	Shield    int
	Asleep    int
	FreePods  int
	Awake     []string
	Tasks     int
	Breaches  int
	Entities  int
	Ambient   int
	Orbit     string
	Place     string
	Beds      int
	Settled   string
	Incidents int
}

func stateOf(t *testing.T, wm *WorldManager, sh *playerShip) shipState {
	t.Helper()
	raw, err := json.Marshal(sh.rec)
	if err != nil {
		t.Fatal(err)
	}
	s := shipState{Record: string(raw), Shield: sh.shieldCondition(), Asleep: sh.sleepersLeft(), FreePods: sh.freePods(),
		Breaches: len(sh.breaches()), Entities: len(sh.level().Entities), Ambient: sh.level().FixedAmbient,
		Orbit: sh.orbitID, Place: sh.rec.LocationID}
	p := storage.ShipProvider{Level: sh.level()}
	s.Hold = storage.Summarize(p, []string{sh.name()})
	s.Fuel = storage.CountResource(p, []string{sh.name()}, "fuel")
	for _, e := range sh.colonists() {
		s.Awake = append(s.Awake, colonistName(e))
		if st := e.GetComponent(components.Settlement); st != nil {
			if n := st.(*components.SettlementComponent).Name; n != sh.name() {
				s.Settled += n + ";"
			}
		}
	}
	sort.Strings(s.Awake)
	if st := sh.ms.MainSettlement; st != nil {
		s.Tasks = len(st.Tasks.GetTasks())
	}
	for _, e := range sh.level().Entities {
		if e.Blueprint == "bed" {
			s.Beds++
		}
	}
	for _, inc := range wm.incidents {
		if inc.ShipID == sh.rec.ID {
			s.Incidents++
		}
	}
	return s
}

func sameShip(t *testing.T, what string, before, after shipState) {
	t.Helper()
	b, _ := json.Marshal(before)
	a, _ := json.Marshal(after)
	if string(a) != string(b) {
		t.Errorf("%s moved the other ship:\nbefore %s\nafter  %s", what, b, a)
	}
}

// doAboard does everything the player and the simulation do to the ship in
// view that has a "the ship" in it: fuel and cargo into its hold, a beam
// down and up, a sleeper woken and one put back in a pod, its shield worn,
// a build order aboard, a breach, an incident aboard. Each is checked to
// have changed this ship, so the other's staying put means something.
func doAboard(t *testing.T, w *remoteWorld, sh *playerShip) {
	t.Helper()
	wm := w.wm
	if wm.viewedShip() != sh {
		t.Fatal("doAboard: not the ship in view")
	}
	fuel := storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, "fuel")
	wm.applyQuestReward(&campaign.Quest{Reward: campaign.QuestReward{Fuel: 7, Resources: map[string]int{"metal": 3}}}, nil)
	if got := storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, "fuel"); got != fuel+7 {
		t.Errorf("quest fuel went to %d, want %d aboard %s", got, fuel+7, sh.name())
	}
	// Cargo down and a person down and up again, at the world it is over.
	if err := wm.BeamResourceDown("fuel", 1); err != nil && !strings.Contains(err.Error(), "locker") {
		t.Errorf("beam fuel down: %v", err)
	}
	crew := sh.colonists()
	if len(crew) == 0 {
		t.Fatal("doAboard: nobody awake")
	}
	if err := wm.BeamDown(crew[0]); err != nil {
		t.Fatal(err)
	}
	if err := wm.BeamUp(crew[0]); err != nil {
		t.Fatal(err)
	}
	if wm.shipOfEntity(crew[0]) != sh {
		t.Error("beamed back up to another ship")
	}
	// A sleeper woken, and someone put in a pod.
	woke := false
	for _, p := range sh.pods() {
		if components.StasisPodOf(p).Sleeper != nil {
			if _, err := wm.WakeSleeper(p); err == nil {
				woke = true
				break
			}
		}
	}
	if !woke && sh.sleepersLeft() > 0 {
		t.Error("no sleeper woken aboard")
	}
	for _, p := range sh.pods() {
		if components.StasisPodOf(p).Sleeper == nil && !components.StasisPodOf(p).Unpowered {
			if err := wm.PutInPod(sh.colonists()[0], p); err != nil {
				t.Errorf("put in pod: %v", err)
			}
			break
		}
	}
	// The ship's shield, a build order aboard, a breach.
	shield := sh.shieldCondition()
	sh.wearShield(30)
	if sh.hasShieldRun() && sh.shieldCondition() >= shield {
		t.Error("the shield was not worn")
	}
	breach(sh.level(), nil, sh.hull().EngineRoom(), 1)
	if tiles := sh.breaches(); len(tiles) == 0 {
		t.Error("no breach aboard")
	} else if !orderPatch(sh.ms.MainSettlement, sh.level(), tiles[0][0], tiles[0][1], tiles[0][2], sh.rec) {
		t.Error("no Patch ordered aboard")
	}
	// An incident aboard while it is in the background.
	victim := sh.colonists()[0]
	sh.ms.level.Background = true
	wm.noteAwayDamage(sh.ms, eventsystem.EntityDamagedEvent{Victim: victim})
	sh.ms.level.Background = false
}

// Fuel, hold, shield, pods, crew, power, orders, food, beds, jobs, alerts
// and settlement aboard one ship never read or change the other's: done
// aboard the first, then aboard the second, the other is as it was.
func TestTwoShipsKeptApart(t *testing.T) {
	w, first, second := twoShips(t, 42, "science")
	wm := w.wm
	if second.level() == second.level() && second.level() == first.level() {
		t.Fatal("one level for two ships")
	}
	if second.name() == first.name() || second.rec.Make != "science" || first.rec.Make == "science" {
		t.Fatalf("names %q %q, makes %q %q", first.name(), second.name(), first.rec.Make, second.rec.Make)
	}
	if first.rec.Title == "" || second.rec.Title == "" || first.title() == second.title() || len(strings.Fields(second.title())) != 2 {
		t.Errorf("ship names %q and %q", first.title(), second.title())
	}
	if second.rec.LocationID != first.rec.LocationID || second.orbitID != first.orbitID {
		t.Errorf("the second ship is at %q (orbit %q), not where the first is", second.rec.LocationID, second.orbitID)
	}
	if len(second.colonists()) != secondShipAwake || second.sleepersLeft() != secondShipAsleep {
		t.Errorf("second crew: %d awake, %d asleep", len(second.colonists()), second.sleepersLeft())
	}
	if second.shield() == nil || second.drive() == nil || second.locker() == nil || len(second.pods()) == 0 {
		t.Error("the second ship lacks its shield, drive, hold or pods")
	}

	before := stateOf(t, wm, second)
	doAboard(t, w, first)
	sameShip(t, "doing things aboard the first ship", before, stateOf(t, wm, second))

	if err := wm.ViewShip(second.rec.ID); err != nil {
		t.Fatal(err)
	}
	before = stateOf(t, wm, first)
	doAboard(t, w, second)
	sameShip(t, "doing things aboard the second ship", before, stateOf(t, wm, first))

	// A ship's people stay its own as both step: nobody aboard one turns up
	// on the other, and neither's fuel or sleepers move.
	a, b := stateOf(t, wm, first), stateOf(t, wm, second)
	for i := 0; i < 600; i++ {
		wm.TickBackground(nil)
	}
	for _, c := range []struct {
		sh   *playerShip
		was  shipState
		name string
	}{{first, a, "first"}, {second, b, "second"}} {
		now := stateOf(t, wm, c.sh)
		if now.Fuel != c.was.Fuel || now.Asleep != c.was.Asleep || now.Settled != "" || len(now.Awake) > len(c.was.Awake) {
			t.Errorf("%s ship after stepping: %+v, was %+v", c.name, now, c.was)
		}
	}
	// The encounter answers from the ship it met.
	fuelA, fuelB := stateOf(t, wm, first).Fuel, stateOf(t, wm, second).Fuel
	wm.Campaign.Encounter = &campaign.Encounter{ShipID: first.rec.ID, Answer: campaign.AnswerEvade, FuelCost: 3}
	if s := wm.encounterShip(wm.Campaign.Encounter); s != first {
		t.Errorf("encounter ship %v", s)
	}
	if !strings.HasPrefix(wm.encounterLine(&campaign.Encounter{ShipID: first.rec.ID}), first.title()+": ") {
		t.Error("the encounter line does not name its ship")
	}
	_ = fuelA
	_ = fuelB
}

// An incident on a ship not in view names it and goes to it; a line from
// its level names it; its hold is its own on the Global Inventory and on
// the beam.
func TestTwoShipsReportsAndHolds(t *testing.T) {
	w, first, second := twoShips(t, 42, "military")
	wm := w.wm
	second.ms.level.Background = true
	wm.noteAwayDamage(second.ms, eventsystem.EntityDamagedEvent{Victim: second.colonists()[0]})
	second.ms.present("a line aboard")
	inc := wm.ActiveIncident()
	if inc == nil || inc.ShipID != second.rec.ID || inc.Where != second.title() {
		t.Fatalf("incident %+v", inc)
	}
	if n := wm.RecentNotifications(1); len(n) != 1 || !strings.HasPrefix(notificationLine(n[0]), second.title()+": ") {
		t.Errorf("notification %+v", n)
	}
	ms, err := wm.TravelToIncident()
	if err != nil || ms != second.ms || wm.viewedShip() != second {
		t.Fatalf("to the incident: %v, in view %s", err, wm.viewedShip().name())
	}
	// The Global Inventory: each ship's own hold.
	g := newGlobalInventoryData(wm)
	keys := map[string]bool{}
	for _, s := range g.collectSites() {
		keys[s.key] = true
	}
	if !keys["ship"] || !keys[shipStop(first.rec.ID)] || !keys[shipStop(second.rec.ID)] {
		t.Errorf("inventory rows %v", keys)
	}
	if g.siteSummary(shipStop(second.rec.ID))["fuel"] != secondShipFuel {
		t.Errorf("second hold %v", g.siteSummary(shipStop(second.rec.ID)))
	}
	// A container aboard the other ship does not beam from this one's hold,
	// nor up into it.
	if err := wm.beamDownFrom(first.beamHoldEntity(), "fuel", 1); err == nil {
		t.Error("beamed down from the ship in view's hold through another ship's container")
	}
	if err := wm.BeamResourceUpFrom(first.beamHoldEntity(), "fuel", 1); err == nil {
		t.Error("beamed from one ship's hold into another's")
	}
	// Two ships over different worlds: each has its landing zone.
	if err := wm.Travel(w.empty); err != nil {
		t.Fatal(err)
	}
	if second.orbitID != w.empty || first.orbitID != w.b || !wm.IsLoaded(w.b) {
		t.Fatalf("orbits %q %q, b loaded %v", first.orbitID, second.orbitID, wm.IsLoaded(w.b))
	}
	x, y, z := wm.landingZone()
	if p, ok := wm.land[w.empty]; !ok || p != [3]int{x, y, z} {
		t.Errorf("landing zone not kept for the second ship's world: %v", wm.land)
	}
	if _, ok := wm.land[w.b]; ok {
		t.Error("the second ship's landing zone kept for the first's world")
	}
	// A quest's reward comes aboard a ship at its world, not the ship in
	// view; met where no ship is, the ship in view's.
	_ = wm.setViewShip(first.rec.ID)
	fuel := func(sh *playerShip) int {
		return storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, "fuel")
	}
	f1, f2 := fuel(first), fuel(second)
	wm.applyQuestReward(&campaign.Quest{Location: w.empty, Reward: campaign.QuestReward{Fuel: 5}}, nil)
	if fuel(second) != f2+5 || fuel(first) != f1 {
		t.Errorf("reward at the second ship's world: fuel %d/%d, was %d/%d", fuel(first), fuel(second), f1, f2)
	}
	wm.applyQuestReward(&campaign.Quest{Reward: campaign.QuestReward{Fuel: 4}}, wm.loaded[w.a])
	if fuel(first) != f1+4 || fuel(second) != f2+5 {
		t.Errorf("reward met where no ship is: fuel %d/%d", fuel(first), fuel(second))
	}
	wm.applyQuestReward(&campaign.Quest{Reward: campaign.QuestReward{Fuel: 3}}, second.ms)
	if fuel(second) != f2+8 {
		t.Errorf("reward met aboard the second ship: fuel %d", fuel(second))
	}
}

// Both ships step at once: the one off screen steps in the background as a
// staffed world does, whichever is live.
func TestTwoShipsStepTogether(t *testing.T) {
	_, first, second := twoShips(t, 42, "")
	wm := first.wm
	t1, t2 := first.ms.tick, second.ms.tick
	for i := 0; i < 50; i++ {
		wm.TickBackground(nil)
	}
	if first.ms.tick-t1 != 50 || second.ms.tick-t2 != 50 {
		t.Fatalf("from the dashboard: stepped %d and %d of 50", first.ms.tick-t1, second.ms.tick-t2)
	}
	// Aboard the second: it steps itself, the first in the background.
	live, err := wm.enterShipByID(second.rec.ID)
	if err != nil || live != second.ms {
		t.Fatal(err)
	}
	t1, t2 = first.ms.tick, second.ms.tick
	for i := 0; i < 50; i++ {
		live.stepWorld()
		wm.TickBackground(live)
	}
	if first.ms.tick-t1 != 50 || second.ms.tick-t2 < 50 {
		t.Errorf("aboard the second: first stepped %d, second %d", first.ms.tick-t1, second.ms.tick-t2)
	}
}

// The cycle key, the colonies list and the dashboard switch between ships.
func TestTwoShipsSwitching(t *testing.T) {
	w, first, second := twoShips(t, 42, "")
	wm, c := w.wm, w.c
	want := []string{shipStop(second.rec.ID), w.a, shipStop(first.rec.ID)}
	cur, err := wm.EnterShip()
	if err != nil || cur != first.ms {
		t.Fatal(err)
	}
	for i, stop := range want {
		id, ok := wm.nextColony(cur)
		if !ok || id != stop {
			t.Fatalf("stop %d: %q, want %q", i, id, stop)
		}
		cur.leaveLevel()
		if cur, err = wm.openColony(id); err != nil {
			t.Fatal(err)
		}
		if sid, ok := shipOfStop(id); ok && (wm.viewedShip().rec.ID != sid || cur != wm.viewedShip().ms) {
			t.Errorf("stop %q: aboard %v, in view %s", id, cur == wm.viewedShip().ms, wm.viewedShip().name())
		}
	}
	// On the colony with the second ship in view: its name on the label and
	// the away reason.
	if wm.viewedShip() != first {
		t.Fatal("the cycle did not come back to the first ship")
	}
	if err := wm.setViewShip(second.rec.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := wm.ViewLocation(w.a); err != nil {
		t.Fatal(err)
	}
	if l := wm.viewLabel(wm.loaded[w.a]); !strings.Contains(l, strings.ToUpper(second.title())+" AT ") {
		t.Errorf("view label %q", l)
	}
	if r := wm.shipAwayReason(); !strings.HasPrefix(r, second.title()+" is at") {
		t.Errorf("away reason %q", r)
	}
	wm.EndView()
	// The dashboard: the header names the ship in view; the Ships tab lists
	// both ships, a row going aboard its ship; the Colonies tab lists the
	// colonies only; To Ship goes to the ship in view.
	d := NewDashboardState(c, wm)
	d.selectTabByID("colonies")
	for _, r := range d.tabs[d.active].panel.(*coloniesPanel).rows {
		if strings.HasPrefix(r.ID, shipStopPrefix) {
			t.Errorf("a ship on the Colonies tab: %+v", r)
		}
	}
	d.selectTabByID("ships")
	sp := d.tabs[d.active].panel.(*shipsPanel)
	if len(sp.ids) != 2 || sp.ids[0] != first.rec.ID || sp.ids[1] != second.rec.ID {
		t.Fatalf("ships rows %v", sp.ids)
	}
	line := wm.shipLine(second)
	for _, part := range []string{"> " + second.title(), second.hull().Name, "fuel", "/" + fmt.Sprint(second.rec.RosterCap) + " awake", "asleep"} {
		if !strings.Contains(line, part) {
			t.Errorf("ship row %q lacks %q", line, part)
		}
	}
	sp.open(0)
	if sp.pending != first.ms || wm.viewedShip() != first {
		t.Error("the first ship's row did not go aboard it")
	}
	first.ms.leaveLevel()
	_ = wm.setViewShip(second.rec.ID)
	d.returnToShip()
	if d.next != second.ms {
		t.Error("To Ship did not go to the ship in view")
	}
}

// Saved with two ships and the view, over one world and over two, with the
// view on each ship and on a world: every ship comes back whole, in orbit
// where it was, and the run opens on the view.
func TestTwoShipsSave(t *testing.T) {
	// last is the last place the player was on before saving: "first" or
	// "second" aboard, "world" on the colony with the second ship in view,
	// "second, first viewed" aboard the second and then the first put in
	// view from the dashboard without going aboard. A load opens on the
	// last place (owner, 2026-12-16).
	cases := []struct {
		name  string
		apart bool // the second ship travels on to the empty world
		last  string
	}{
		{"same world, aboard the first", false, "first"},
		{"same world, aboard the second", false, "second"},
		{"same world, on a world", false, "world"},
		{"same world, aboard the second, the first viewed", false, "second, first viewed"},
		{"apart, aboard the first", true, "first"},
		{"apart, aboard the second", true, "second"},
		{"apart, on a world", true, "world"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, first, second := twoShips(t, 42, "transport")
			wm := w.wm
			if tc.apart {
				_ = wm.setViewShip(second.rec.ID)
				if err := wm.Travel(w.empty); err != nil {
					t.Fatal(err)
				}
			}
			want := second
			switch tc.last {
			case "first":
				want = first
				if _, err := wm.enterShipByID(first.rec.ID); err != nil {
					t.Fatal(err)
				}
			case "second":
				if _, err := wm.enterShipByID(second.rec.ID); err != nil {
					t.Fatal(err)
				}
			case "second, first viewed":
				if _, err := wm.enterShipByID(second.rec.ID); err != nil {
					t.Fatal(err)
				}
				second.ms.leaveLevel()
				if err := wm.ViewShip(first.rec.ID); err != nil {
					t.Fatal(err)
				}
			case "world":
				_ = wm.setViewShip(second.rec.ID)
				if _, err := wm.ViewLocation(w.a); err != nil {
					t.Fatal(err)
				}
			}
			before := snapShips(t, wm)
			loaded := saveAndLoad(t, wm)
			after := snapShips(t, loaded)
			if len(after) != 2 {
				t.Fatalf("%d ships after loading", len(after))
			}
			for i := range before {
				b, a := before[i], after[i]
				if b.Record != a.Record || strings.Join(b.Awake, ",") != strings.Join(a.Awake, ",") || b.Asleep != a.Asleep ||
					b.Fuel != a.Fuel || b.Shield != a.Shield || b.Orbit != a.Orbit {
					t.Errorf("ship %d came back different:\nbefore %+v\nafter  %+v", i, b, a)
				}
			}
			if loaded.viewedShip().rec.ID != want.rec.ID {
				t.Errorf("in view after loading: %s, want %s", loaded.viewedShip().rec.ID, want.rec.ID)
			}
			ms := loaded.ResumeView()
			if tc.last == "world" {
				if ms == nil || loaded.Viewing() != w.a || ms != loaded.loaded[w.a] {
					t.Errorf("the run did not open on the world it was on: %v %q", ms, loaded.Viewing())
				}
			} else if ms == nil || ms != loaded.viewedShip().ms || loaded.Viewing() != "" {
				t.Errorf("the run did not open aboard %s: viewing %q", want.rec.ID, loaded.Viewing())
			}
			if loaded.Campaign.ShipSeq != 2 || !isShipName(campaignColonyName(loaded.Campaign), loaded.ships[1].name()) {
				t.Errorf("ship seq %d, name %q", loaded.Campaign.ShipSeq, loaded.ships[1].name())
			}
			for i := 0; i < 30; i++ {
				loaded.TickBackground(nil)
			}
			for _, sh := range loaded.ships {
				if settlement.Settlements[sh.name()] != sh.ms.MainSettlement {
					t.Errorf("%s's settlement diverged from the global map", sh.name())
				}
			}
		})
	}
}

// A grey player with two saucers: each is a saucer of the greys' own with
// its crew, its storage pocket apart from the other's, and both save.
func TestGreyTwoSaucers(t *testing.T) {
	c, wm := greyRun(t, 7, 0)
	first := soleShip(wm)
	second, err := wm.AddPlayerShip("")
	if err != nil {
		t.Fatal(err)
	}
	if len(second.colonists()) == 0 || second.level() == first.level() {
		t.Fatalf("second saucer: %d crew", len(second.colonists()))
	}
	if !playerPocketOwner(second.name()) || !isPlayerSettlementName(c, second.name()) {
		t.Errorf("the second saucer %q is not the player's pocket", second.name())
	}
	if !playerPocketOwner(first.name()) || playerPocketOwner(first.name()+" x") {
		t.Error("ship names misread")
	}
	before, _ := json.Marshal(c.Ships)
	loaded := saveAndLoad(t, wm)
	after, _ := json.Marshal(loaded.Campaign.Ships)
	if string(before) != string(after) || len(loaded.ships) != 2 || loaded.ships[1].level() == nil || len(loaded.ships[1].colonists()) == 0 {
		t.Errorf("saucers came back %s, want %s", after, before)
	}
}

// A race with no ship of its own, and an observer run, make none.
func TestShiplessRunsMakeNoShip(t *testing.T) {
	for _, race := range []string{"hive", "autonz"} {
		t.Run(race, func(t *testing.T) {
			_, wm, _ := raceRun(t, race, 7, 0)
			if _, err := wm.AddPlayerShip(""); err != errNoShip || len(wm.ships) != 0 {
				t.Errorf("made a ship in a %s run: %v", race, err)
			}
		})
	}
	t.Run("observer", func(t *testing.T) {
		_, wm := observerRunWorld(t, 7, 0)
		if _, err := wm.AddPlayerShip(""); err != errNoShip {
			t.Errorf("made a ship in an observer run: %v", err)
		}
	})
}

// A run with one ship is as before: the cycle's ship stop is "", lines say
// "Ship", the dashboard lists no ships and names none, the inventory has
// one hold row, the vmtest state has no ships.
func TestOneShipUnchanged(t *testing.T) {
	w := newRemoteWorld(t, 42)
	wm := w.wm
	sh := soleShip(wm)
	if wm.manyShips() || fmt.Sprint(wm.shipStops()) != "[]" && len(wm.shipStops()) != 1 || wm.shipStops()[0] != "" {
		t.Errorf("stops %q", wm.shipStops())
	}
	if wm.shipWord(sh) != "Ship" || wm.theShip(sh) != "the ship" || vmPlayerShips(wm) != nil {
		t.Error("a one-ship run names its ship")
	}
	if sites := newGlobalInventoryData(wm).collectSites(); sites[0].label != "Ship Hold" || strings.HasPrefix(sites[1].key, shipStopPrefix) {
		t.Errorf("inventory rows %+v", sites)
	}
	p := newColoniesPanel(w.c, wm)
	for _, r := range p.rows {
		if strings.HasPrefix(r.ID, shipStopPrefix) {
			t.Errorf("a ship row %+v with one ship", r)
		}
	}
	// The Ships tab is there with one ship: its one row, by its name.
	d := NewDashboardState(w.c, wm)
	d.selectTabByID("ships")
	if sp, ok := d.tabs[d.active].panel.(*shipsPanel); !ok || len(sp.ids) != 1 || !strings.Contains(sp.list.Items[0], sh.title()) {
		t.Error("no Ships tab with the one ship")
	}
	if r := wm.shipAwayReason(); r != "" {
		t.Errorf("away reason %q aboard", r)
	}
	if _, err := wm.ViewLocation(w.a); err != nil {
		t.Fatal(err)
	}
	if r := wm.shipAwayReason(); !strings.HasPrefix(r, "The ship is at ") {
		t.Errorf("away reason %q", r)
	}
	if l := wm.viewLabel(wm.loaded[w.a]); !strings.Contains(l, "· SHIP AT ") {
		t.Errorf("view label %q", l)
	}
}

// A load opens on the last ship or site the player was on, saved from the
// dashboard too; with nowhere yet, aboard the first ship (owner,
// 2026-12-16). One ship.
func TestLoadOpensOnLastPlace(t *testing.T) {
	t.Run("site", func(t *testing.T) {
		w := newRemoteWorld(t, 42)
		ms, err := w.wm.EnterCurrent()
		if err != nil {
			t.Fatal(err)
		}
		ms.leaveLevel() // to the dashboard, which saves
		loaded := saveAndLoad(t, w.wm)
		if got := loaded.ResumeView(); got == nil || got != loaded.Current() || loaded.Viewing() != w.b {
			t.Errorf("did not open on the site b: viewing %q", loaded.Viewing())
		}
	})
	t.Run("ship", func(t *testing.T) {
		w := newRemoteWorld(t, 42)
		if _, err := w.wm.EnterCurrent(); err != nil {
			t.Fatal(err)
		}
		ms, err := w.wm.EnterShip()
		if err != nil {
			t.Fatal(err)
		}
		ms.leaveLevel()
		loaded := saveAndLoad(t, w.wm)
		if got := loaded.ResumeView(); got == nil || got != soleShip(loaded).ms {
			t.Error("did not open aboard the ship")
		}
	})
	t.Run("nowhere yet", func(t *testing.T) {
		w := newRemoteWorld(t, 42)
		w.wm.lastPlace = ""
		loaded := saveAndLoad(t, w.wm)
		if got := loaded.ResumeView(); got == nil || got != soleShip(loaded).ms {
			t.Error("did not open aboard the first ship")
		}
	})
}

// Take apart aboard a ship not in view: every fixture aboard is the
// player's own, its drive, shield, hold and fuel are protected, and an
// order lands on that ship's own settlement, not the ship in view's.
func TestTwoShipsTakeApartAboardOther(t *testing.T) {
	_, first, second := twoShips(t, 42, "science")
	wm := first.wm
	if wm.viewedShip() != first {
		t.Fatal("setup: the first ship is not in view")
	}
	s := second.ms
	if !s.takeApartAboard() {
		t.Fatal("the second ship's deck is not aboard")
	}
	for _, e := range []*ecs.Entity{second.drive(), second.shield(), second.beamHoldEntity()} {
		if e == nil {
			t.Fatal("setup: the second ship lacks its drive, shield or hold")
		}
		if why := s.takeApartWhy(e); why == "" {
			t.Errorf("%s aboard the second ship can be taken apart", e.Blueprint)
		}
	}
	// An ordinary fixture of its hull: its own, ordered on its settlement.
	var fx *ecs.Entity
	for _, list := range [][]*ecs.Entity{second.level().Entities, second.level().StaticEntities} {
		for _, e := range list {
			if fx == nil && isFixture(e) && s.takeApartWhy(e) == "" {
				fx = e
			}
		}
	}
	if fx == nil {
		t.Fatal("no fixture aboard the second ship to take apart")
	}
	if s.takeApartFound(fx).Found {
		t.Errorf("%s aboard the second ship counts as found", fx.Blueprint)
	}
	firstTasks := len(first.ms.MainSettlement.Tasks.GetTasks())
	if !s.orderTakeApartOf(fx) || !takeApartOrdered(second.ms.MainSettlement, fx) {
		t.Fatalf("no take apart of %s ordered aboard the second ship", fx.Blueprint)
	}
	if n := len(first.ms.MainSettlement.Tasks.GetTasks()); n != firstTasks {
		t.Errorf("the order went to the first ship's queue: %d tasks, was %d", n, firstTasks)
	}
}
