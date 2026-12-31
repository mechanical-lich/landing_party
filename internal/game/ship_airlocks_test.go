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

// A ship's airlock, a boarded ship's sealed hull, and the air aboard before
// and after it is claimed (ship_stations_plan.md, decisions 34 to 36).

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

// airlockDoors is the sealed airlock doors on lvl.
func airlockDoors(lvl *world.Level) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == "airlock" && e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).Locked {
				out = append(out, e)
			}
		}
	}
	return out
}

// airlessInside counts lvl's floor without air but for the gantry's.
func airlessInside(lvl *world.Level) int {
	gantry := gantryTiles(lvl, doorPlaces(lvl), findCompartments(lvl, nil))
	n := 0
	for z := 0; z < lvl.GetDepth(); z++ {
		for y := 0; y < lvl.Height; y++ {
			for x := 0; x < lvl.Width; x++ {
				if lvl.Airless(x, y, z) && classifyAir(lvl, x, y, z) == airFloor && !gantry[[3]int{x, y, z}] {
					n++
				}
			}
		}
	}
	return n
}

// checkChamber fails unless lvl has one airlock: two sealed doors, and
// between them a chamber named for it, a compartment of its own that holds
// air. With the outer door gone the chamber alone is open to space, and with
// the inner one gone too the ship is. The doors are put back.
func checkChamber(t *testing.T, what string, lvl *world.Level) {
	t.Helper()
	doors := airlockDoors(lvl)
	if len(doors) != 2 {
		t.Errorf("%s: %d sealed airlock doors, want 2", what, len(doors))
		return
	}
	var room *world.Room
	for i := range lvl.Rooms {
		if lvl.Rooms[i].Name == "Airlock" {
			room = &lvl.Rooms[i]
		}
	}
	if room == nil {
		t.Errorf("%s: no room named Airlock", what)
		return
	}
	vented := func() (chamber, ship bool) {
		c := findCompartments(lvl, nil)
		in := c.at(room.X, room.Y, room.Z)
		doors := doorPlaces(lvl)
		for i := range c.list {
			if i == in {
				chamber = c.list[i].vented
			} else {
				ship = ship || c.list[i].vented && c.list[i].inside(lvl, doors) // not the gantry
			}
		}
		if in < 0 || len(c.list[in].tiles) < room.W*room.H {
			t.Errorf("%s: the chamber's floor is not one compartment", what)
		}
		return chamber, ship
	}
	inner, outer := doors[0], doors[1] // built in that order
	if ch, sh := vented(); ch || sh {
		t.Errorf("%s: shut, the chamber open to space %v, the ship %v", what, ch, sh)
	}
	for _, e := range []*ecs.Entity{outer, inner} {
		e.AddComponent(&rlcomponents.DeadComponent{})
		ch, sh := vented()
		if !ch || e == outer && sh {
			t.Errorf("%s: outer door gone, inner gone %v: the chamber open to space %v, the ship %v", what, e == inner, ch, sh)
		}
		if c := findCompartments(lvl, nil); e == inner && !c.list[c.at(room.X, room.Y, room.Z)].vented {
			t.Errorf("%s: both doors gone and the ship holds its air", what)
		}
	}
	for _, e := range doors {
		e.RemoveComponent(rlcomponents.Dead)
	}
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

// holeHull tears n breaches in the outer wall of the hull on lvl, each with
// floor straight in from it: a deck built before decision 36.
func holeHull(t *testing.T, lvl *world.Level, n int) {
	t.Helper()
	z := lvl.Regions["boarding_ship"][0][2]
	var spots [][3]int
	for y := 1; y < lvl.Height-1; y++ {
		for x := 1; x < lvl.Width-1; x++ {
			if classifyAir(lvl, x, y, z) != airWall || doorAt(lvl, x, y, z) {
				continue
			}
			for _, d := range fourSides {
				if openVoid(lvl, x+d[0], y+d[1], z) && classifyAir(lvl, x-d[0], y-d[1], z) == airFloor && !doorAt(lvl, x-d[0], y-d[1], z) {
					spots = append(spots, [3]int{x, y, z})
					break
				}
			}
		}
	}
	if len(spots) < n {
		t.Fatalf("%d places to hole the hull, want %d", len(spots), n)
	}
	for i := 0; i < n; i++ {
		s := spots[i*len(spots)/n]
		lvl.SetMiddle(s[0], s[1], s[2], workerai.BreachTile, 0)
	}
}

// Every class of boarded hull, over many seeds: closed all round but for one
// sealed airlock, a chamber between two doors (no breach, no gap, no rubble in the outer wall), with air
// everywhere inside and every room reached from every other. The shared
// random source is where it was.
func TestBoardedHullsSealedWithAirlock(t *testing.T) {
	useContentTables(t)
	open, rubble := 0, 0
	for _, k := range boardedClasses {
		for seed := int64(1); seed <= 40; seed++ {
			lvl := boardedHull(t, k.class, k.w, k.h, seed)
			at := lvl.Regions["boarding_ship"][0]
			what := fmt.Sprintf("%s seed %d", k.class, seed)
			countRubble := func() int {
				n := 0
				for y := 0; y < lvl.Height; y++ {
					for x := 0; x < lvl.Width; x++ {
						if outerRubble(lvl, x, y, at[2]) {
							n++
						}
					}
				}
				return n
			}
			open += len(hullGaps(lvl))
			rubble += countRubble()
			seedGlobalRand(t, 5)
			want := rand.Int63()
			seedGlobalRand(t, 5)
			finishBoardedHull(lvl, at[0]-k.w/2, at[1]-k.h/2, k.w, k.h, at[2])
			if rand.Int63() != want {
				t.Fatalf("%s: drew from the shared random source", what)
			}
			checkChamber(t, what, lvl)
			if g, b, r := len(hullGaps(lvl)), adriftBreaches(lvl, at[2]), countRubble(); g != 0 || b != 0 || r != 0 {
				t.Errorf("%s: %d gaps, %d breaches, %d rubble in the outer wall", what, g, b, r)
			}
			if v, all := insideVented(lvl); all != 2 || v != 0 {
				t.Errorf("%s: %d compartments inside, %d open to space, want the ship and its airlock, shut", what, all, v)
			}
			for _, e := range lvl.Entities {
				if x, y, z, ok := entityXYZ(e); ok && e.Blueprint != "airlock" && classifyAir(lvl, x, y, z) == airWall {
					t.Errorf("%s: %s walled in at %d,%d", what, e.Blueprint, x, y)
				}
			}
		}
	}
	if open == 0 || rubble == 0 {
		t.Fatalf("%d gaps and %d rubble before: nothing was tried", open, rubble)
	}
}

// Each of the five hulls stands with its one sealed airlock, inner door,
// chamber and outer door, and holds its air.
func TestHullsHaveAnAirlock(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
		sh := soleShip(wm)
		lvl := sh.level()
		checkChamber(t, v.ID, lvl)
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

// A boarded rival ship has its air before the claim and after it (decision
// 36): no HULL BREACH or NO AIR alert, nothing of the air in the claim's
// line, and people move across in uniform, taking no suit.
func TestClaimedRivalShipHasAir(t *testing.T) {
	_, wm, loc, ms, party, _ := claimDeckScene(t, 2)
	wm.TickBackground(nil)
	if ms.level.Air == nil || airlessInside(ms.level) != 0 {
		t.Fatal("a boarded ship with no air map, or tiles without air")
	}
	for _, e := range presenceBodies(ms.level, "fp777") {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	home := wm.ships[0]
	wakeCrew(t, wm, 1)
	sh, err := wm.claimDeck(loc, ms)
	if err != nil {
		t.Fatal(err)
	}
	if l := sh.claimedAirLine(false); l != "" {
		t.Errorf("the claim's line tells of the air: %q", l)
	}
	stripVacuumGear(party[1])
	hc := party[1].GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	before := hc.Health
	tick := tickClock(t)
	for i := 0; i < 1000; i++ {
		tick()
		wm.TickBackground(nil)
	}
	if hc.Health < before {
		t.Errorf("lost %d health in uniform aboard a claimed ship", before-hc.Health)
	}
	if n := len(sh.breaches()); n != 0 || airlessInside(sh.level()) != 0 || len(airlockDoors(sh.level())) != 2 {
		t.Errorf("claimed: %d breaches, %d tiles without air, %d airlock doors", n, airlessInside(sh.level()), len(airlockDoors(sh.level())))
	}
	if a, ok := airAlert(sh.ms); ok {
		t.Errorf("air alert %q", a.Text)
	}
	if a, ok := breachAlert(sh.ms); ok {
		t.Errorf("breach alert %q", a.Text)
	}
	moved := 0
	suits := workerai.SuitsStored(home.level(), home.name())
	for _, e := range home.colonists() {
		if workerai.AirProtected(e) {
			continue
		}
		if err := wm.TransferPerson(e, sh.rec.ID); err != nil {
			t.Error(err)
			continue
		}
		moved++
		if components.WornSuit(e) != nil {
			t.Error("took a suit to a ship with air")
		}
	}
	if moved == 0 || workerai.SuitsStored(home.level(), home.name()) != suits {
		t.Errorf("%d moved across; %d suits on the racks, want %d", moved, workerai.SuitsStored(home.level(), home.name()), suits)
	}
}

// A ship claimed with holes in it (boarded in a save from before decision
// 36) has no air until its breaches are patched: they are listed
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
	holeHull(t, ms.level, 4)
	sh, err := wm.claimDeck(loc, ms)
	if err != nil {
		t.Fatal(err)
	}
	lvl := sh.level()
	holes := len(sh.breaches())
	if holes == 0 || len(airlockDoors(lvl)) != 2 {
		t.Fatalf("%d breaches and %d airlock doors aboard a claimed ship", holes, len(airlockDoors(lvl)))
	}
	if z := sh.breaches()[0][2]; z == ship.HullDeck {
		t.Fatal("the claimed deck is HullDeck: listing breaches on other decks is not tried")
	}
	if l := sh.claimedAirLine(false); !strings.Contains(l, fmt.Sprint(holes)) || strings.Contains(l, "No full outfit") {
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
	if l := sh.claimedAirLine(false); !strings.Contains(l, colonistName(party[1])) || strings.Contains(l, colonistName(party[0])) {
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

// A ship whose deck was built before airlocks (an older save's: gaps, no flag) gets
// airlocks in its gaps on its first tick, once.
func TestOldClaimedShipGetsAirlocks(t *testing.T) {
	_, wm, loc, ms, _, _ := claimDeckScene(t, 1)
	holeHull(t, ms.level, 4)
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

// A boarded ship open to space has no air from the first (decision 35): a party in the
// full outfit is safe, one with armour in place of a piece or bare takes a
// space suit from the rack, and with none left stays home and is told why.
// Idle aboard, nobody takes the suit off; the ship's crew are unharmed.
func TestBoardedShipWithHolesHasNoAir(t *testing.T) {
	_, wm, _, ms, party, _ := claimDeckScene(t, 1)
	lvl := ms.level
	holeHull(t, lvl, 4)
	ms.deckAir.update(lvl, nil, 0)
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

// Every human rival's ship has air from boarding, and nobody of its crew
// wears a space suit, a military one's in marine armour from the hold.
func TestRivalShipsHaveAir(t *testing.T) {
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
		if ms.level.Air == nil || airlessInside(ms.level) != 0 {
			t.Errorf("%s: a boarded ship with tiles without air", v.ID)
		}
		n, armoured := 0, 0
		for _, e := range ms.level.Entities {
			if e == nil || !components.Breathes(e) {
				continue
			}
			n++
			if components.WornSuit(e) != nil {
				t.Errorf("%s: a crew member in a space suit", v.ID)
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
