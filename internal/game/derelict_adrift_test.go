package game

import (
	"fmt"
	"slices"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Derelicts adrift on the game side (getting_a_ship_plan.md, stage 3).

// adriftDeck builds derelict d's deck on a level of open space, as the
// boarding map makes one.
func adriftDeck(t *testing.T, d *campaign.Derelict) *world.Level {
	t.Helper()
	sitescripttest.LoadData(t)
	seedGlobalRand(t, d.Seed)
	level := world.NewLevel(64, 48, 3)
	if err := (generation.VoidPrimer{}).Prime(level, map[string]any{"deck_w": 0.0, "deck_h": 0.0}, 1); err != nil {
		t.Fatal(err)
	}
	buildDerelictDeck(level, d)
	return level
}

// adriftStarts is where the party beams in.
func adriftStarts(level *world.Level) []reachCell {
	var out []reachCell
	for _, p := range level.Regions["starting_floor"] {
		out = append(out, reachCell{p[0], p[1], p[2]})
	}
	return out
}

// adriftAirlock is the airlock beside the gantry (the hull's door nearest
// the way in), nil for none.
func adriftAirlock(level *world.Level) (*rlcomponents.DoorComponent, bool) {
	starts := adriftStarts(level)
	var best *ecs.Entity
	bestD := 0
	for _, e := range allEntities(level) {
		if !e.HasComponent(rlcomponents.Door) {
			continue
		}
		x, y, z := derelictPos(e)
		for _, s := range starts {
			if d := absI(s.x-x) + absI(s.y-y); s.z == z && d <= gantryLen && (best == nil || d < bestD) {
				best, bestD = e, d
			}
		}
	}
	if best == nil {
		return nil, false
	}
	return best.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent), derelict.IsDeadDoor(best)
}

// adriftBreaches counts the hull breaches on the deck.
func adriftBreaches(level *world.Level, z int) int {
	n := 0
	for y := 0; y < level.GetHeight(); y++ {
		for x := 0; x < level.GetWidth(); x++ {
			if workerAtBreach(level, x, y, z) {
				n++
			}
		}
	}
	return n
}

// Every derelict hull can be entered and its helm reached
// (getting_a_ship_plan.md, stage 3; as derelicts stage 2 did for wrecks): at
// every class, make and decay, on several seeds, a colonist with no suit
// beamed onto the gantry reaches the helm (a dead door counts as passable:
// it can be forced), and on a hull with no breach only through the airlock,
// which is sealed. A scrap hull and one decayed past no_helm_decay have no
// helm; their bridge is reached, where the player may build one. A grey
// saucer lost to a hop keeps its own hull and is entered the same way.
func TestDerelictAdriftReachable(t *testing.T) {
	if testing.Short() {
		t.Skip("builds 580 hulls")
	}
	const seeds = 5
	makes := derelict.Get().ShipMakes
	if len(makes) != 7 {
		t.Fatalf("%d ship makes, want the seven", len(makes))
	}
	built, sealed, noHelm := 0, 0, 0
	for _, class := range []string{"scout", "freighter", "colony", "warship", "saucer"} {
		classMakes := makes
		if class == "saucer" {
			classMakes = []string{""} // a grey ship lost to a hop keeps its own hull
		}
		for _, mk := range classMakes {
			for decay := derelict.Clean; decay <= derelict.Derelict; decay++ {
				for s := int64(1); s <= seeds; s++ {
					d := &campaign.Derelict{Class: class, Make: mk, Decay: decay, Corruption: int(s) % 4,
						Seed: s*104729 + int64(decay)*31 + int64(len(mk)), Occupants: "none"}
					if class == "colony" && s%2 == 0 {
						d.Occupants = "cryo"
					}
					level := adriftDeck(t, d)
					built++
					what := fmt.Sprintf("%s %s decay %d seed %d", class, mk, decay, d.Seed)
					if problem := adriftReachProblem(level, d); problem != "" {
						t.Errorf("%s: %s", what, problem)
					}
					door, dead := adriftAirlock(level)
					breached := adriftBreaches(level, level.SurfaceZ) > 0
					if !breached && (door == nil || !dead) {
						t.Errorf("%s: a hull with no breach has no sealed airlock (door %v)", what, door != nil)
					}
					if dead {
						sealed++
					}
					if !d.HasHelm() {
						noHelm++
					}
				}
			}
		}
	}
	t.Logf("%d hulls built: %d entered by a sealed airlock, %d with no helm", built, sealed, noHelm)
}

// adriftReachProblem is why a party on d's gantry cannot get to its helm
// (or, with none, its bridge), "" when it can; and why a hull with no
// breach can be entered without the airlock.
func adriftReachProblem(level *world.Level, d *campaign.Derelict) string {
	z := level.SurfaceZ
	starts := adriftStarts(level)
	if len(starts) == 0 {
		return "nowhere to beam in"
	}
	seen := derelictReach(level, starts, false, false)
	helms := helmsOn(level)
	if d.HasHelm() {
		if len(helms) == 0 {
			return "no helm"
		}
		for _, h := range helms {
			x, y, hz := derelictPos(h)
			if !reachedNear(seen, x, y, hz) {
				return fmt.Sprintf("the helm at %d,%d is out of reach", x, y)
			}
		}
	} else {
		if len(helms) > 0 {
			return "a helm on a hull that should have lost it"
		}
		for _, r := range level.Rooms {
			if r.Z == z && slices.Contains(bridgeRooms, r.Name) && !rectReached(seen, r.X+1, r.Y+1, z, r.W-2, r.H-2) {
				return "its bridge is out of reach (to build a helm)"
			}
		}
	}
	if adriftBreaches(level, z) == 0 {
		// Sealed: nothing inside is reached without forcing a door.
		shut := derelictReachForce(level, starts, false, false, false)
		for c := range shut {
			if t := level.GetTilePtr(c.x, c.y, c.z); t != nil && !t.Floor.IsEmpty() &&
				world.TileBase(world.TileDefinitions[t.Floor.Type].Name) == derelict.HullFloor && !onGantry(level, c) {
				return fmt.Sprintf("inside reached at %d,%d without forcing the airlock", c.x, c.y)
			}
		}
	}
	return ""
}

// onGantry reports whether c is on the gantry outside the airlock: within
// its half-length and half-width of where the party beams in.
func onGantry(level *world.Level, c reachCell) bool {
	for _, s := range adriftStarts(level) {
		if absI(s.x-c.x) <= gantryHalf && absI(s.y-c.y) <= gantryHalf {
			return true
		}
	}
	return false
}

// derelictScene is a New Expedition (seed 9) whose first derelict adrift is
// found and made a clean standard hull (a helm on its bridge), the ship
// gone there (into orbit of its deck) and n of its crew beamed aboard,
// the saves in a folder of the test's own.
func derelictScene(t *testing.T, n int) (*campaign.Campaign, *WorldManager, *campaign.Ship, *campaign.Location, *MainState, []*ecs.Entity) {
	t.Helper()
	saveInTempDir(t)
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("Drift", 9, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Derelicts()) == 0 {
		t.Fatal("seed 9 has no derelicts adrift")
	}
	s := c.Derelicts()[0]
	s.Derelict.Make, s.Derelict.Decay, s.Derelict.Corruption = "standard", derelict.Clean, derelict.None
	c.FindDerelict(s)
	if err := wm.Travel(s.LocationID); err != nil {
		t.Fatal(err)
	}
	sh := soleShip(wm)
	loc := c.Locations[s.ID]
	ms := wm.loaded[s.ID]
	if sh.rec.LocationID != s.LocationID || sh.orbitID != s.ID || ms == nil || loc == nil || !loc.Boarding.Built {
		t.Fatalf("arrived at %s, in orbit of %q, deck loaded %v", sh.rec.LocationID, sh.orbitID, ms != nil)
	}
	wakeCrew(t, wm, n)
	var party []*ecs.Entity
	for _, e := range sh.colonists() {
		if len(party) == n {
			break
		}
		if err := wm.BeamDown(e); err != nil {
			t.Fatal(err)
		}
		party = append(party, e)
	}
	return c, wm, s, loc, ms, party
}

// Travel to a derelict's place takes the ship into orbit of its deck, built
// the first time: the party beams onto the gantry outside its sealed
// airlock, whose force order is the repair click's; nobody is aboard, so
// one of the party at the helm claims it. Claimed, it is a second ship of
// the player's where it was found, and stays so after a load.
func TestDerelictAdriftBoardedAndClaimed(t *testing.T) {
	c, wm, s, loc, ms, party := derelictScene(t, 1)
	id, place := s.ID, s.LocationID
	if len(helmsOn(ms.level)) != 1 {
		t.Fatalf("%d helms aboard", len(helmsOn(ms.level)))
	}
	door, dead := adriftAirlock(ms.level)
	if door == nil || !dead {
		t.Fatal("no sealed airlock by the gantry on a clean hull")
	}
	x, y, z, _ := entityXYZ(party[0])
	if z != ms.level.SurfaceZ || !onGantry(ms.level, reachCell{x, y, z}) {
		t.Errorf("the party landed at %d,%d,%d, off the gantry", x, y, z)
	}
	if why := wm.claimWhy(loc, ms); why != "" {
		t.Fatalf("one of ours aboard a derelict: %s", why)
	}
	if _, err := wm.claimDeck(loc, ms); err != nil {
		t.Fatal(err)
	}
	check := func(wm *WorldManager, when string) {
		t.Helper()
		lc := wm.Campaign
		got := lc.ShipByID(id)
		if got == nil || got.Owner != campaign.OwnerPlayer || got.Derelict != nil || got.LocationID != place || lc.Locations[id] != nil {
			t.Fatalf("%s: the claimed derelict %+v", when, got)
		}
		if len(wm.ships) != 2 || lc.DerelictAt(place) != nil || !lc.ShipAdrift(got) {
			t.Errorf("%s: %d ships held, a derelict still at its place, or not adrift", when, len(wm.ships))
		}
		d := NewDashboardState(lc, wm)
		d.selectTabByID("ships")
		if sp, ok := d.tabs[d.active].panel.(*shipsPanel); !ok || len(sp.ids) != 2 || sp.ids[1] != id {
			t.Errorf("%s: the Ships tab lists %v", when, sp.ids)
		}
		// Its drive is dead (decision 22): no FTL until one is built
		// aboard, regular speed as before.
		sh := wm.shipByID(id)
		if !got.NeedsDrive || ftlRefuses(sh, campaign.ModeFTL) != noDriveReason || ftlRefuses(sh, campaign.ModeRegular) != "" {
			t.Errorf("%s: the claimed derelict's FTL: %q, regular %q", when, ftlRefuses(sh, campaign.ModeFTL), ftlRefuses(sh, campaign.ModeRegular))
		}
	}
	check(wm, "in play")
	check(reloadCampaign(t, wm), "after a load")
	// A drive built aboard: it jumps, before and after a load.
	sh := wm.shipByID(id)
	hx, hy, hz := sh.hull().Center()
	standAt(t, sh.level(), driveBlueprint, hx+1, hy, hz, sh.name())
	if r := ftlRefuses(sh, campaign.ModeFTL); r != "" {
		t.Errorf("with a drive aboard: %q", r)
	}
	if r := ftlRefuses(reloadCampaign(t, wm).shipByID(id), campaign.ModeFTL); r != "" {
		t.Errorf("with a drive aboard, after a load: %q", r)
	}
	_ = c
}

// A derelict boarded and left: its deck is saved as the ship's level and
// unloaded, its place stays found; after a load, going back walks onto the
// same deck, not a new one.
func TestDerelictAdriftLeftAndVisitedAgain(t *testing.T) {
	c, wm, s, _, ms, party := derelictScene(t, 1)
	for _, e := range party {
		if err := wm.BeamUp(e); err != nil {
			t.Fatal(err)
		}
	}
	marker := placeEntity(t, ms, "storage_locker", 0, 0, ms.level.SurfaceZ)
	mx, my, mz, _ := entityXYZ(marker)
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	if wm.loaded[s.ID] != nil {
		t.Error("the deck stayed loaded with nobody aboard")
	}
	deck := c.Locations[s.ID]
	if deck == nil || deck.SaveFile == "" || !deck.Boarding.Built {
		t.Fatalf("the deck left: %+v", deck)
	}
	loaded := reloadCampaign(t, wm)
	lc := loaded.Campaign
	back := lc.ShipByID(s.ID)
	if back == nil || back.Derelict == nil || !lc.DerelictFound(back) {
		t.Fatalf("the derelict after a load: %+v", back)
	}
	if err := loaded.Travel(back.LocationID); err != nil {
		t.Fatal(err)
	}
	again := loaded.loaded[s.ID]
	if again == nil || len(helmsOn(again.level)) != 1 {
		t.Fatal("no deck, or a new helm, going back")
	}
	found := false
	for _, e := range allEntities(again.level) {
		if x, y, z, _ := entityXYZ(e); e.Blueprint == "storage_locker" && x == mx && y == my && z == mz {
			found = true
		}
	}
	if !found {
		t.Error("going back built a new deck: the locker left there is gone")
	}
}

// With the player's ship at a derelict's place and in orbit of its deck,
// the readers of the player's ships see only the player's: one ship held,
// the Ships tab, the Star Map's crew; the place has both ships.
func TestDerelictAdriftIsNotThePlayers(t *testing.T) {
	c, wm, s, _, _, _ := derelictScene(t, 0)
	place := s.LocationID
	check := func(wm *WorldManager, when string) {
		t.Helper()
		lc := wm.Campaign
		if len(wm.ships) != 1 || wm.manyShips() || vmPlayerShips(wm) != nil {
			t.Errorf("%s: the game holds %d ships", when, len(wm.ships))
		}
		if !lc.ShipAt(campaign.OwnerPlayer, place) || len(lc.ShipsAt(place)) != 2 {
			t.Errorf("%s: at the derelict's place, %d ships, the player's %v", when, len(lc.ShipsAt(place)), lc.ShipAt(campaign.OwnerPlayer, place))
		}
		d := NewDashboardState(lc, wm)
		d.selectTabByID("ships")
		if sp, ok := d.tabs[d.active].panel.(*shipsPanel); !ok || len(sp.ids) != 1 {
			t.Errorf("%s: the Ships tab lists %v", when, sp.ids)
		}
		p := d.starMapPanel()
		p.refreshCrew()
		if len(p.shipEnts) != len(soleShip(wm).colonists()) {
			t.Errorf("%s: the Star Map lists %d aboard, the ship has %d", when, len(p.shipEnts), len(soleShip(wm).colonists()))
		}
		for _, r := range newColoniesPanel(lc, wm).rows {
			if r.ID == place {
				t.Errorf("%s: the derelict's place is listed as a colony", when)
			}
		}
	}
	check(wm, "in play")
	check(reloadCampaign(t, wm), "after a load")
	_ = c
}
