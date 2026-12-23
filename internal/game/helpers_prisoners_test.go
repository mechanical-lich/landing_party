package game

import (
	"math"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/mlge/ecs"
)

// Surrender and the brig (getting_a_ship_plan.md, stage 2): a rival
// colony's ship boarded, its crew people who can surrender.

// colonyDeckScene boards a rival colony's ship with crew people aboard, a
// party of n beamed aboard and the crew made passive (no fight before the
// claim), the saves in a folder of the test's own. It returns the deck's
// location, its level's state and the party.
func colonyDeckScene(t *testing.T, crew, n int) (*campaign.Campaign, *WorldManager, *campaign.Location, *MainState, []*ecs.Entity) {
	t.Helper()
	saveInTempDir(t)
	seedGlobalRand(t, 7)
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("Prisoners", 12, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	from := c.Locations[c.StartID]
	var to *campaign.Location
	for _, l := range c.Locations {
		if l.ID != from.ID && c.FactionSiteOK(l, false) && c.FuelCost(runShip(c), l.ID) >= 6 && (to == nil || l.ID < to.ID) {
			to = l
		}
	}
	days := campaign.JumpDays(c.FuelCost(runShip(c), to.ID))
	mx, my := (from.X+to.X)/2, (from.Y+to.Y)/2
	dx, dy := to.X-from.X, to.Y-from.Y
	l := math.Hypot(dx, dy)
	px, py := -dy/l*30, dx/l*30
	day := c.StarDate
	c.FleetSeq++
	c.FactionSeq++
	c.AddFleet(campaign.Fleet{
		ID: "fl778", Kind: campaign.FleetShip,
		FromID: "", ToID: to.ID, FromX: mx - px, FromY: my - py, ToX: mx + px, ToY: my + py,
		LaunchDay: day, ArriveDay: day + history.StarDate(days),
		Presence: campaign.FactionPresence{ID: "fp778", Faction: "mirror", Doctrine: "colony", Population: crew,
			Stockpile: map[string]int{"metal_ore": 10}, Seed: 12*101 + 9, LastShotDay: campaign.NeverFired},
	})
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	ms, err := wm.AnswerEncounter(campaign.AnswerBoard)
	if err != nil || ms == nil {
		t.Fatalf("board: %v", err)
	}
	loc := c.Locations[soleShip(wm).orbitID]
	if got := len(presenceBodies(ms.level, "fp778")); got != crew {
		t.Fatalf("%d crew aboard, want %d", got, crew)
	}
	for _, e := range presenceBodies(ms.level, "fp778") {
		if !crewAboard(e) {
			t.Fatalf("a crew member %s that cannot be held", e.Blueprint)
		}
		e.GetComponent(components.ScriptedAI).(*components.ScriptedAIComponent).Vars["hostility"] = float64(1)
	}
	wakeCrew(t, wm, n)
	var party []*ecs.Entity
	for _, e := range soleShip(wm).colonists() {
		if len(party) == n {
			break
		}
		if err := wm.BeamDown(e); err != nil {
			t.Fatal(err)
		}
		party = append(party, e)
	}
	if len(party) != n {
		t.Fatalf("a party of %d, want %d", len(party), n)
	}
	at := ms.level.Regions["boarding_ship"][0]
	for _, e := range party { // through the airlock already
		x, y, z := freeLandingTile(ms.level, at[0]-4, at[1], at[2])
		ms.level.PlaceEntity(x, y, z, e)
	}
	t.Cleanup(func() { wm.forceSurrender, wm.forceRefuse, wm.forceBreakOut = "", "", "" })
	return c, wm, loc, ms, party
}

// claimNow has walker take the deck's helm and the claim settle, as the
// end of the step does. It returns the claimed ship.
func claimNow(t *testing.T, wm *WorldManager, loc *campaign.Location, ms *MainState, walker *ecs.Entity) *playerShip {
	t.Helper()
	if msg := wm.takeHelm(ms.level, walker, 0, 0, 0); msg != "" {
		t.Fatalf("the helm: %s (%s)", msg, wm.claimWhy(loc, ms))
	}
	wm.settleClaims(nil)
	sh := wm.shipByID(loc.ID)
	if sh == nil {
		t.Fatal("not claimed")
	}
	return sh
}

// gravelyWounded puts e down with a grave wound, as a hit would.
func gravelyWounded(t *testing.T, e *ecs.Entity) {
	t.Helper()
	if wounds.Inflict(e, "cut", wounds.Grave(), "a test", 0) == nil || !components.WoundsOf(e).Down {
		t.Fatalf("%s takes no grave wound", e.Blueprint)
	}
}

// brigOn builds a brig field and n cell cots by the middle of sh. It
// returns the cots.
func brigOn(t *testing.T, sh *playerShip, n int) []*ecs.Entity {
	t.Helper()
	cx, cy, cz := sh.hull().Center()
	fx, fy := openBlock(t, sh.level(), cx, cy, cz)
	placeEntity(t, sh.ms, "brig_field", fx, fy, cz)
	var cots []*ecs.Entity
	for i := range n {
		cots = append(cots, placeEntity(t, sh.ms, "cell_cot", fx-1+2*(i%2), fy, cz))
	}
	if got := len(sh.wm.cells(sh.level())); got != n {
		t.Fatalf("%d cells, want %d", got, n)
	}
	return cots
}

// openBlock is the middle of the 3 by 3 block of open floor on level at z
// nearest (cx, cy): room for a brig no doorway is blocked by.
func openBlock(t *testing.T, level *world.Level, cx, cy, z int) (int, int) {
	t.Helper()
	open := func(x0, y0 int) bool {
		for y := y0 - 1; y <= y0+1; y++ {
			for x := x0 - 1; x <= x0+1; x++ {
				if !isStandable(level, x, y, z) || level.GetTilePtr(x, y, z).Floor.IsEmpty() {
					return false
				}
			}
		}
		return true
	}
	for r := 0; r < 40; r++ {
		for y := cy - r; y <= cy+r; y++ {
			for x := cx - r; x <= cx+r; x++ {
				if max(absI(x-cx), absI(y-cy)) == r && open(x, y) {
					return x, y
				}
			}
		}
	}
	t.Fatal("no open block for a brig")
	return 0, 0
}

// onHour sets the clock to the start of an hour, when the break-out rolls.
func onHour(wm *WorldManager) {
	wm.Campaign.StarTick = (wm.Campaign.StarTick/prisonerHour + 1) * prisonerHour
}
