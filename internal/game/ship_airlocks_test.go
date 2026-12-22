package game

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// A ship's airlock, a boarded ship's holes, and the air aboard once it is
// claimed (ship_stations_plan.md, decision 34).

// boardedHull is a boarded ship's hull of a class alone in open space, as
// materialiseBoarding stamps it.
func boardedHull(t *testing.T, class string, w, h int, seed int64) *world.Level {
	t.Helper()
	lvl := world.NewLevel(80, 60, 4)
	if err := (generation.VoidPrimer{}).Prime(lvl, map[string]any{"deck_w": 0, "deck_h": 0}, seed); err != nil {
		t.Fatal(err)
	}
	at := lvl.Regions["boarding_ship"][0]
	for y := at[1] - h/2; y < at[1]-h/2+h; y++ {
		for x := at[0] - w/2; x < at[0]-w/2+w; x++ {
			lvl.SetSurfaceZ(x, y, at[2])
		}
	}
	stampAt(lvl, "crashed_ship", at[0], at[1], w, h, map[string]any{"class": class, "damage": "1", "crew": "dead",
		"frame": "station", "z": at[2], "looks": "none"}, seed)
	return lvl
}

// insideVented counts the compartments within the hull open to space, and
// all those within it.
func insideVented(lvl *world.Level) (vented, all int) {
	doors := doorPlaces(lvl)
	list := findCompartments(lvl, nil).list
	for i := range list {
		if list[i].inside(lvl, doors) {
			all++
			if list[i].vented {
				vented++
			}
		}
	}
	return vented, all
}

// lockedAirlocks counts the sealed airlocks on lvl.
func lockedAirlocks(lvl *world.Level) int {
	n := 0
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == "airlock" && e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).Locked {
				n++
			}
		}
	}
	return n
}

// patchAll patches every breach on lvl, a ship of the player's.
func patchAll(t *testing.T, lvl *world.Level) {
	t.Helper()
	old := workerai.OutsideHull
	workerai.OutsideHull = onGantryDeck
	defer func() { workerai.OutsideHull = old }()
	if lvl.Air == nil {
		lvl.Air = world.NewAirMap(lvl.Width, lvl.Height, lvl.GetDepth())
	}
	for z := 0; z < lvl.GetDepth(); z++ {
		for y := 0; y < lvl.Height; y++ {
			for x := 0; x < lvl.Width; x++ {
				workerai.PatchBreach(lvl, x, y, z)
			}
		}
	}
}

// boardedClasses is the hulls a boarding stamps, at their sizes.
var boardedClasses = []struct {
	class string
	w, h  int
}{{"scout", 15, 11}, {"freighter", 29, 17}, {"warship", 29, 17}, {"warship", 31, 21}, {"colony", 31, 17}, {"saucer", 17, 17}}

// Every class of boarded hull, over many seeds: one sealed airlock, its
// holes breaches the player can patch, and patched, closed. The shared
// random source is where it was.
func TestBoardedHullsBreachesAndAirlock(t *testing.T) {
	useContentTables(t)
	most := 0
	for _, k := range boardedClasses {
		for seed := int64(1); seed <= 40; seed++ {
			lvl := boardedHull(t, k.class, k.w, k.h, seed)
			at := lvl.Regions["boarding_ship"][0]
			what := fmt.Sprintf("%s seed %d", k.class, seed)
			seedGlobalRand(t, 5)
			want := rand.Int63()
			seedGlobalRand(t, 5)
			finishBoardedHull(lvl, at[0]-k.w/2, at[1]-k.h/2, k.w, k.h, at[2])
			if rand.Int63() != want {
				t.Fatalf("%s: drew from the shared random source", what)
			}
			if n := lockedAirlocks(lvl); n != 1 {
				t.Errorf("%s: %d sealed airlocks, want 1", what, n)
			}
			if g := hullGaps(lvl); len(g) != 0 {
				t.Errorf("%s: %d gaps that are no breach", what, len(g))
			}
			most = max(most, adriftBreaches(lvl, at[2]))
			patchAll(t, lvl)
			if v, all := insideVented(lvl); v != 0 || all == 0 {
				t.Errorf("%s: patched, %d of %d compartments open to space", what, v, all)
			}
		}
	}
	t.Logf("at most %d breach tiles in a hull", most)
}

// Each of the five hulls stands with its one sealed airlock, reached from
// inside, and holds its air.
func TestHullsHaveAnAirlock(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
		sh := soleShip(wm)
		lvl := sh.level()
		if n := lockedAirlocks(lvl); n != 1 {
			t.Errorf("%s: %d sealed airlocks, want 1", v.ID, n)
		}
		at, _ := sh.hull().AirlockSpot()
		if !doorAt(lvl, at[0], at[1], at[2]) {
			t.Errorf("%s: no airlock at %v", v.ID, at)
		}
		sh.updateAir(lvl, 10)
		if lvl.Air.Any() {
			t.Errorf("%s: tiles without air with its airlock shut", v.ID)
		}
	}
}

// A deck built before boarded hulls had breaches (an older save's): closed
// by airlocks, no compartment inside is open to space, and a second fitting
// finds nothing.
func TestAirlocksCloseEveryHull(t *testing.T) {
	useContentTables(t)
	open, fitted := 0, 0
	for _, k := range boardedClasses {
		for seed := int64(1); seed <= 40; seed++ {
			lvl := boardedHull(t, k.class, k.w, k.h, seed)
			before, all := insideVented(lvl)
			if all == 0 {
				t.Fatalf("%s seed %d: no hull stamped", k.class, seed)
			}
			open += before
			n := fitAirlocks(lvl)
			fitted += n
			if v, _ := insideVented(lvl); v != 0 {
				t.Errorf("%s seed %d: %d compartments open to space after %d airlocks", k.class, seed, v, n)
			}
			if again := fitAirlocks(lvl); again != 0 {
				t.Errorf("%s seed %d: a second fitting found %d gaps", k.class, seed, again)
			}
		}
	}
	if open == 0 || fitted == 0 {
		t.Fatalf("%d compartments were open and %d airlocks fitted: nothing was tried", open, fitted)
	}
	t.Logf("%d compartments were open, %d airlocks fitted", open, fitted)
}

// A claimed ship has no air until its breaches are patched: they are listed
// on its own deck, NO AIR ABOARD, and the claim's line tells of them and of
// anyone unprotected. One in uniform moves across in a suit from the rack,
// or not at all. Patched and
// refilled it is safe, and the ship its party can live in.
func TestClaimedShipPatchedHasAir(t *testing.T) {
	_, wm, loc, ms, party, _ := claimDeckScene(t, 2)
	for _, e := range presenceBodies(ms.level, "fp777") {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	home := wm.ships[0]
	wakeCrew(t, wm, 1)
	sh, err := wm.claimDeck(loc, ms)
	if err != nil {
		t.Fatal(err)
	}
	lvl := sh.level()
	holes := len(sh.breaches())
	if holes == 0 || lockedAirlocks(lvl) != 1 {
		t.Fatalf("%d breaches and %d airlocks aboard a claimed ship", holes, lockedAirlocks(lvl))
	}
	if z := sh.breaches()[0][2]; z == ship.HullDeck {
		t.Fatal("the claimed deck is HullDeck: listing breaches on other decks is not tried")
	}
	if l := sh.claimedAirLine(); !strings.Contains(l, fmt.Sprint(holes)) || strings.Contains(l, "No full outfit") {
		t.Errorf("the claim's line with everyone suited: %q", l)
	}
	if a, ok := airAlert(sh.ms); !ok || a.Text != "NO AIR ABOARD" {
		t.Errorf("air alert %q %v, want NO AIR ABOARD", a.Text, ok)
	}
	if _, ok := breachAlert(sh.ms); !ok {
		t.Error("no HULL BREACH alert on a claimed deck")
	}
	if wm.shipOfEntity(party[0]) != sh || workerai.CaughtWithoutAir(lvl, party[0]) {
		t.Fatal("a party member in the full outfit is unprotected")
	}
	stripVacuumGear(party[1])
	if l := sh.claimedAirLine(); !strings.Contains(l, colonistName(party[1])) || strings.Contains(l, colonistName(party[0])) {
		t.Errorf("the claim's line with %s unprotected: %q", colonistName(party[1]), l)
	}
	if together(home, sh) {
		for _, e := range home.colonists() {
			if !workerai.AirProtected(e) {
				left := workerai.SuitsFree(home.level(), home.name())
				err := wm.TransferPerson(e, sh.rec.ID)
				if left > 0 && (err != nil || components.WornSuit(e) == nil) || left <= 0 && (err == nil || !strings.Contains(err.Error(), "no air")) {
					t.Errorf("moved in uniform to a ship without air, %d suits left: %v, suited %v", left, err, components.WornSuit(e) != nil)
				}
			}
		}
	} else {
		t.Error("the ships are not together: moving across is not tried")
	}

	patchAll(t, lvl)
	tick := tickClock(t)
	run := func(n int) {
		for i := 0; i < n; i++ {
			tick()
			wm.TickBackground(nil)
		}
	}
	for _, e := range party { // past the refill on their own feet: protected again meanwhile
		e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health = 1000
	}
	run(airCfg().RefillTicks + 40)
	if a, ok := airAlert(sh.ms); ok {
		t.Fatalf("patched and refilled, still %q", a.Text)
	}
	hc := party[1].GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	before := hc.Health
	run(1000)
	if hc.Health < before {
		t.Errorf("lost %d health aboard a patched ship", before-hc.Health)
	}
}

// A ship whose deck was built before (an older save's: gaps, no flag) gets
// airlocks in its gaps on its first tick, once.
func TestOldClaimedShipGetsAirlocks(t *testing.T) {
	_, wm, loc, ms, _, _ := claimDeckScene(t, 1)
	for _, e := range presenceBodies(ms.level, "fp777") {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	sh, err := wm.claimDeck(loc, ms)
	if err != nil {
		t.Fatal(err)
	}
	lvl := sh.level()
	for _, b := range sh.breaches() {
		lvl.ClearMiddle(b[0], b[1], b[2])
	}
	delete(lvl.Flags, airlocksFitted)
	n := len(doorPlaces(lvl))
	wm.TickBackground(nil)
	if v, all := insideVented(lvl); v != 0 || all == 0 || len(doorPlaces(lvl)) <= n {
		t.Fatalf("%d of %d compartments open, %d doors from %d", v, all, len(doorPlaces(lvl)), n)
	}
	n = len(doorPlaces(lvl))
	b := sh.air.box
	opened := false
	for y := b[1]; y <= b[4] && !opened; y++ {
		for x := b[0]; x <= b[3] && !opened; x++ {
			z := lvl.SurfaceZ
			if classifyAir(lvl, x, y, z) == airWall && openVoid(lvl, x, y-1, z) && classifyAir(lvl, x, y+1, z) == airFloor && !doorAt(lvl, x, y+1, z) {
				lvl.ClearMiddle(x, y, z)
				opened = true
			}
		}
	}
	if !opened {
		t.Fatal("no outer wall to open")
	}
	for i := 0; i < 20; i++ {
		wm.TickBackground(nil)
	}
	if got := len(doorPlaces(lvl)); got != n {
		t.Errorf("%d doors after the player opened a wall, want %d", got, n)
	}
}

// The greys' saucer: air by its own walls, not the colony hull's rooms. It
// has air whole; its crew need none, so an open hull alerts nobody until
// someone who breathes is aboard.
func TestSaucerAir(t *testing.T) {
	_, wm := greyRun(t, 7, 0)
	sh := soleShip(wm)
	lvl := sh.level()
	sh.updateAir(lvl, 10)
	if sh.mapHull(lvl) != nil {
		t.Fatal("a saucer read by a hull map")
	}
	if lvl.Air.Any() {
		t.Fatal("a whole saucer has tiles without air")
	}
	cx, cy, cz := ship.HullCenter()
	lvl.ClearMiddle(cx+8, cy, cz)
	sh.updateAir(lvl, 10)
	if !lvl.Airless(cx, cy, cz) {
		t.Fatal("a saucer open to space keeps its air")
	}
	if a, ok := airAlert(sh.ms); ok {
		t.Errorf("greys alone aboard are told %q", a.Text)
	}
	e := placeEntity(t, sh.ms, "colonist", cx, cy, cz)
	if !components.Breathes(e) {
		t.Fatal("a colonist does not breathe")
	}
	if a, ok := airAlert(sh.ms); !ok || a.Text != "NO AIR ABOARD" {
		t.Errorf("with a captive aboard: %q %v", a.Text, ok)
	}
}

// A derelict adrift: its gantry is outside the hull (no wall or airlock on
// it, no room without air), its hull breaches are left for the player to
// patch, and patched, the ship is closed.
func TestAirlocksOnDerelictsAdrift(t *testing.T) {
	useContentTables(t)
	old := workerai.OutsideHull
	workerai.OutsideHull = onGantryDeck
	t.Cleanup(func() { workerai.OutsideHull = old })
	breached := 0
	for _, class := range []string{"scout", "freighter", "colony", "warship", "saucer"} {
		for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
			for s := int64(1); s <= 21; s++ {
				d := &campaign.Derelict{Class: class, Decay: decay, Seed: s*104729 + int64(decay)*31, Occupants: "none"}
				if class != "saucer" {
					d.Make = derelict.Get().ShipMakes[int(s)%len(derelict.Get().ShipMakes)]
				}
				lvl := adriftDeck(t, d)
				what := fmt.Sprintf("%s %s decay %d seed %d", class, d.Make, decay, s)
				z := lvl.SurfaceZ
				n := adriftBreaches(lvl, z)
				fitAirlocks(lvl)
				if got := adriftBreaches(lvl, z); got != n {
					t.Errorf("%s: %d breaches after the airlocks, want %d", what, got, n)
				}
				for _, p := range lvl.Regions["starting_floor"] {
					if classifyAir(lvl, p[0], p[1], p[2]) != airFloor || doorAt(lvl, p[0], p[1], p[2]) {
						t.Errorf("%s: the gantry at %v was built on", what, p)
					}
				}
				breached += n
				lvl.Air = world.NewAirMap(lvl.Width, lvl.Height, lvl.GetDepth()) // a ship of the player's
				for y := 0; y < lvl.Height; y++ {
					for x := 0; x < lvl.Width; x++ {
						workerai.PatchBreach(lvl, x, y, z)
					}
				}
				if v, _ := insideVented(lvl); v != 0 {
					t.Errorf("%s: every breach patched, %d compartments still open to space", what, v)
				}
			}
		}
	}
	if breached == 0 {
		t.Error("no derelict had a breach: nothing was tried")
	}
}

// A boarded ship has no air from the first (decision 35): a party in the
// full outfit is safe, one with armour in place of a piece or bare takes a
// space suit from the rack, and with none left stays home and is told why.
// Idle aboard, nobody takes the suit off; the ship's crew are unharmed.
func TestBoardedShipHasNoAir(t *testing.T) {
	_, wm, _, ms, party, _ := claimDeckScene(t, 1)
	lvl := ms.level
	home := soleShip(wm)
	if lvl.Air == nil {
		t.Fatal("no air map on a boarded deck")
	}
	x, y, z, _ := entityXYZ(party[0])
	if !lvl.Airless(x, y, z) || !workerai.AirProtected(party[0]) {
		t.Fatalf("airless %v, the party in the outfit protected %v", lvl.Airless(x, y, z), workerai.AirProtected(party[0]))
	}
	wm.beamBare = true
	wakeCrew(t, wm, 4)
	suits := workerai.SuitsStored(home.level(), home.name())
	if suits == 0 {
		t.Fatal("no suits on the racks to try")
	}
	down, refused := 0, 0
	var suited []*ecs.Entity
	for _, e := range home.colonists() {
		if workerai.AirProtected(e) {
			t.Fatal("someone woken aboard is protected")
		}
		switch err := wm.BeamDown(e); {
		case err == nil:
			down++
			suited = append(suited, e)
			if components.WornSuit(e) == nil || !strings.Contains(beamedDownLine(e), "space suit") {
				t.Errorf("beamed bare to a ship without air: suit %v, %q", components.WornSuit(e) != nil, beamedDownLine(e))
			}
		case strings.Contains(err.Error(), "no air"):
			refused++
			if wm.shipOfEntity(e) != home {
				t.Error("refused, and not aboard")
			}
		default:
			t.Fatal(err)
		}
	}
	if down != suits || refused == 0 {
		t.Fatalf("%d down with %d suits, %d refused", down, suits, refused)
	}
	crew := presenceBodies(lvl, "fp777")
	for _, e := range crew { // no fight: what the air does is what is tried
		e.RemoveComponent(components.ScriptedAI)
	}
	people := append(append([]*ecs.Entity{party[0]}, suited...), crew...)
	health := map[*ecs.Entity]int{}
	for _, e := range people {
		health[e] = e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health
	}
	tick := tickClock(t)
	for i := 0; i < 1500; i++ {
		tick()
		wm.TickBackground(nil)
	}
	for _, e := range people {
		if got := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health; got < health[e] {
			t.Errorf("%s lost %d health aboard", e.Blueprint, health[e]-got)
		}
	}
	for _, e := range suited {
		if components.WornSuit(e) == nil {
			t.Error("a suit came off where there is no air")
		}
	}
}

// Every human rival's crew is safe aboard their own holed ship, a military
// one's too, in marine armour from the hold over the outfit.
func TestRivalCrewsSafeAboard(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		_, wm, to := rivalTrip(t, 12, v.ID, "deliver")
		if err := wm.Travel(to.ID); err != nil {
			t.Fatal(err)
		}
		ms, err := wm.AnswerEncounter(campaign.AnswerBoard)
		if err != nil || ms == nil {
			t.Fatalf("board: %v", err)
		}
		wm.TickBackground(nil)
		if ms.level.Air == nil || !ms.level.Air.Any() {
			t.Errorf("%s: a boarded ship with air everywhere", v.ID)
		}
		n, armoured := 0, 0
		for _, e := range ms.level.Entities {
			if e == nil || !components.Breathes(e) {
				continue
			}
			n++
			if !workerai.AirProtected(e) {
				t.Errorf("%s: a crew member has nothing against the vacuum", v.ID)
			}
			if inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); inv.Torso != nil && inv.Torso.Blueprint == "marine_torso" {
				armoured++
			}
		}
		if n == 0 || v.ID == "military" && armoured == 0 {
			t.Errorf("%s: %d crew, %d in marine armour: nothing tried", v.ID, n, armoured)
		}
	}
}
