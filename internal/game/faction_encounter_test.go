package game

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// interceptTrip: a fresh expedition in orbit of its start system and a
// greyish ship of tier flying across the line to another site, timed to
// meet the jump halfway (it crosses the jump's midpoint, perpendicular,
// as the player passes). It returns the destination.
func interceptTrip(t *testing.T, seed int64, tier int) (*campaign.Campaign, *WorldManager, *campaign.Location) {
	t.Helper()
	useContentTables(t)
	useRealCosts(t)
	loadTutorialData(t)
	isolateSettlements(t)
	c, wm, err := newExpedition("Contact", seed, false)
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
	// Perpendicular to the jump through its midpoint.
	dx, dy := to.X-from.X, to.Y-from.Y
	l := math.Hypot(dx, dy)
	px, py := -dy/l*30, dx/l*30
	day := c.StarDate
	c.FleetSeq++
	c.FactionSeq++
	c.AddFleet(campaign.Fleet{
		ID: "fl777", Kind: campaign.FleetShip, ShipTier: tier,
		FromID: "", ToID: to.ID, FromX: mx - px, FromY: my - py, ToX: mx + px, ToY: my + py,
		LaunchDay: day, ArriveDay: day + history.StarDate(days),
		Presence: campaign.FactionPresence{ID: "fp777", Faction: "greyish", Doctrine: "greyish", Population: 3,
			Stockpile: map[string]int{"metal_ore": 25, "crystal": 6}, Seed: seed*101 + 7, LastShotDay: campaign.NeverFired},
	})
	return c, wm, to
}

// A jump across a greyish ship's path meets it: on arrival the encounter
// waits for an answer and the clock stands still. Evading takes the tier's
// fuel from the hold.
func TestInterceptionOnTravelAndEvade(t *testing.T) {
	c, wm, to := interceptTrip(t, 11, 0)
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	e := c.Encounter
	if !e.Pending() || e.FleetID != "fl777" {
		t.Fatalf("no encounter on the jump: %+v", e)
	}
	if !wm.ClockStopped() || !wm.PopupUp() {
		t.Error("the clock runs under the encounter")
	}
	hold := storage.ShipProvider{Level: soleShip(wm).level()}
	owners := []string{soleShip(wm).name()}
	before := storage.CountResource(hold, owners, "fuel")
	if _, err := wm.AnswerEncounter(campaign.AnswerEvade); err != nil {
		t.Fatal(err)
	}
	if c.Encounter.Pending() {
		t.Fatal("still pending after the answer")
	}
	paid := before - storage.CountResource(hold, owners, "fuel")
	if paid != min(before, c.Encounter.FuelCost) || c.Encounter.FuelCost != c.Encounter.EvadeFuel() {
		t.Errorf("evading paid %d fuel (had %d), cost %d", paid, before, c.Encounter.FuelCost)
	}
	t.Logf("evade: %s at %d fuel", c.Encounter.Outcome, paid)
}

// Boarding puts the player's ship, where it is, in orbit of the ship's own
// deck (multiple_ships_plan.md, decisions 12 to 17): the hull alone in open
// space, its crew (fighting greys of the fleet) aboard and its hold in a
// locker; the party beams in. Killing the crew takes the ship: the faction
// has it no more, and it stays where it was held with no owner, its deck
// still there to loot.
func TestInterceptionBoardingLevel(t *testing.T) {
	c, wm, to := interceptTrip(t, 12, 0)
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	ms, err := wm.AnswerEncounter(campaign.AnswerBoard)
	if err != nil || ms == nil {
		t.Fatalf("board: %v", err)
	}
	if runShip(c).LocationID != to.ID {
		t.Fatalf("the ship moved to %q to board", runShip(c).LocationID)
	}
	loc := c.Locations[soleShip(wm).orbitID]
	if loc == nil || loc.Kind != campaign.EncounterKind || loc.Boarding == nil || !loc.Boarding.Built || wm.loaded[loc.ID] != ms {
		t.Fatalf("not in orbit of a deck: %+v", loc)
	}
	if ms.MainSettlement == nil || ms.MainSettlement.Name != ms.colonyName() {
		t.Error("the deck has no colony settlement for the boarding party")
	}
	held := c.ShipByID(loc.ID)
	if held == nil || held.Fleet == nil || !held.Deck || c.ShipPlace(held) != to.ID || c.DeckOf(held) != loc || !c.DeckShown(loc) {
		t.Fatalf("the boarded ship %+v is not held at %s with its deck", held, to.ID)
	}
	for _, s := range c.MapLocations() {
		if s.ID == loc.ID {
			goto listed
		}
	}
	t.Error("the held ship's deck is not on the Star Map's list")
listed:
	crew := presenceBodies(ms.level, "fp777")
	if len(crew) != 3 {
		t.Fatalf("%d crew aboard, want 3", len(crew))
	}
	for _, e := range crew {
		if !components.IsAttackTarget(e) {
			t.Errorf("crew %s is not a target", e.Blueprint)
		}
	}
	loot := 0
	// The hull alone: no docking deck around it.
	floors := 0
	for y := 0; y < ms.level.GetHeight(); y++ {
		for x := 0; x < ms.level.GetWidth(); x++ {
			if t := ms.level.GetTilePtr(x, y, ms.level.SurfaceZ); t != nil && !t.Floor.IsEmpty() && !world.IsSpaceTile(t) {
				floors++
			}
		}
	}
	if floors > 31*21 {
		t.Errorf("%d floor tiles: more than a hull", floors)
	}
	for _, e := range ms.level.Entities {
		if e != nil && e.HasComponent(components.Storage) {
			for _, it := range e.GetComponent(components.Storage).(*components.StorageComponent).Items {
				if it.Blueprint == "metal_ore" {
					loot += it.GetComponent(components.Material).(*components.MaterialComponent).Quantity
				}
			}
		}
	}
	if loot < 25 {
		t.Errorf("the hold aboard holds %d metal, want the ship's 25", loot)
	}
	hull := 0
	for y := 0; y < ms.level.GetHeight(); y++ {
		for x := 0; x < ms.level.GetWidth(); x++ {
			if tileMiddleIs(ms, x, y, ms.level.SurfaceZ, "hull_wall") {
				hull++
			}
		}
	}
	if hull < 30 {
		t.Errorf("%d hull wall tiles: no ship stamped", hull)
	}
	party := soleShip(wm).colonists()[0]
	if err := wm.BeamDown(party); err != nil {
		t.Fatal(err)
	}
	if pc, ok := entityPos(party); !ok || world.IsSpaceTile(ms.level.GetTilePtr(pc.GetX(), pc.GetY(), pc.GetZ())) ||
		ms.level.GetTilePtr(pc.GetX(), pc.GetY(), pc.GetZ()).Floor.IsEmpty() {
		t.Error("the boarding party did not land on the deck")
	}
	for _, e := range crew {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	wm.stepBoardings()
	if c.FleetByPresence("fp777") != nil {
		t.Error("the ship survived its crew")
	}
	if eventsOf(c, "faction_ship_taken") != 1 {
		t.Error("no faction_ship_taken event")
	}
	if s := c.ShipByID(loc.ID); s == nil || s.Owner != campaign.OwnerNone || s.Fleet != nil || s.LocationID != to.ID || c.DeckOf(s) != loc || !c.DeckShown(loc) {
		t.Errorf("the taken ship did not stay, with no owner, at %s: %+v", to.ID, s)
	}
	if c.ShipAt(campaign.OwnerPlayer, to.ID) != true || len(wm.ships) != 1 {
		t.Error("the taken ship counts as the player's")
	}
}

// A boarded mirror ship's crew (colonists, whose own AI is the worker's)
// fight back: each gets the humanoid fighting script under the mirror's
// faction, hostile, and goes for the boarding party (phase E, D's gap).
func TestBoardedMirrorCrewFightBack(t *testing.T) {
	c, wm, to := interceptTrip(t, 12, 0)
	f := c.FleetByPresence("fp777")
	f.Presence.Faction, f.Presence.Doctrine, f.Presence.Population = "mirror", campaign.RivalColonyDoctrine, 3
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	ms, err := wm.AnswerEncounter(campaign.AnswerBoard)
	if err != nil || ms == nil {
		t.Fatalf("board: %v", err)
	}
	crew := presenceBodies(ms.level, "fp777")
	if len(crew) != 3 {
		t.Fatalf("%d crew aboard, want 3", len(crew))
	}
	for _, e := range crew {
		if !e.HasComponent(components.ScriptedAI) {
			t.Fatalf("boarder %s has no AI", e.Blueprint)
		}
		if got := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction; got != "mirror" {
			t.Errorf("boarder faction %q", got)
		}
		if h := e.GetComponent(components.ScriptedAI).(*components.ScriptedAIComponent).Vars["hostility"]; h == nil || h.(float64) < 5 {
			t.Errorf("boarder hostility %v", h)
		}
	}
	party := soleShip(wm).colonists()[0]
	if err := wm.BeamDown(party); err != nil {
		t.Fatal(err)
	}
	// The party steps aboard beside one of them (the crew defend their ship:
	// they hunt within the script's range, 14, and sight, not across the
	// deck and through the hull).
	if bp, ok := entityPos(crew[0]); ok {
		x, y, z := freeLandingTile(ms.level, bp.GetX()+1, bp.GetY(), bp.GetZ())
		ms.level.PlaceEntity(x, y, z, party)
	}
	hp := party.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	start := hp.Health
	for tick := 0; tick < 3000 && hp.Health == start && !party.HasComponent(rlcomponents.Dead); tick++ {
		fspath.ResetFrameCounter()
		ms.stepWorld()
		ms.advanceClock()
	}
	if hp.Health == start && !party.HasComponent(rlcomponents.Dead) {
		pp, _ := entityPos(party)
		for _, e := range crew {
			ep, _ := entityPos(e)
			t.Logf("boarder at %d,%d,%d party %d,%d,%d vars %v faction %q party %q bag %d", ep.GetX(), ep.GetY(), ep.GetZ(), pp.GetX(), pp.GetY(), pp.GetZ(),
				e.GetComponent(components.ScriptedAI).(*components.ScriptedAIComponent).Vars,
				e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction,
				party.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction,
				len(e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag))
		}
		t.Error("the mirror's boarded crew never hurt the boarding party in 3,000 ticks")
	}
}

// A boarded ship the player leaves without taking flies on with its deck,
// saved as the ship's level (decision 12): back over the world (no jump),
// the deck freezes, the ship goes on, its deck no longer on the Star Map.
func TestReleasedBoardedShipKeepsItsDeck(t *testing.T) {
	c, wm, to := interceptTrip(t, 12, 0)
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := wm.AnswerEncounter(campaign.AnswerBoard); err != nil {
		t.Fatalf("board: %v", err)
	}
	deck := soleShip(wm).orbitID
	if loc := c.Locations[deck]; loc == nil || loc.Boarding == nil {
		t.Fatalf("not in orbit of a deck: %q", deck)
	}
	day := c.StarDate
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	if soleShip(wm).orbitID != to.ID || runShip(c).LocationID != to.ID || c.StarDate != day {
		t.Fatalf("back over the world: orbit %q, place %q, day %d (was %d)", soleShip(wm).orbitID, runShip(c).LocationID, c.StarDate, day)
	}
	if ms := wm.loaded[deck]; ms != nil { // the viewer left it: it freezes
		if err := wm.Freeze(c.Locations[deck], ms); err != nil {
			t.Fatal(err)
		}
	}
	loc := c.Locations[deck]
	if loc == nil || loc.SaveFile != "ship_"+deck+".json.gz" {
		t.Fatalf("the released ship's deck was not kept as its own: %+v", loc)
	}
	if _, err := os.Stat(filepath.Join(campaignRoot(c.Name), loc.SaveFile)); err != nil {
		t.Errorf("no deck file: %v", err)
	}
	if f := c.FleetByPresence("fp777"); f == nil || f.BoardedAt != "" || !c.ShipByID(f.ID).Deck {
		t.Errorf("the ship did not go on with its deck: %+v", f)
	}
	if c.DeckShown(loc) {
		t.Error("a deck shown with its ship gone on")
	}
	for _, s := range c.MapLocations() {
		if s.ID == deck {
			t.Error("the released ship's deck is still on the Star Map's list")
		}
	}
}

// A save while a ship is held keeps the boarding: after a load the player's
// ship is over the world (orbit is not saved), the held ship's deck is a
// row to go to, and going there opens the same deck from its own file.
func TestHeldShipDeckSaveAndLoad(t *testing.T) {
	c, wm, to := interceptTrip(t, 12, 0)
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	ms, err := wm.AnswerEncounter(campaign.AnswerBoard)
	if err != nil {
		t.Fatalf("board: %v", err)
	}
	deck := soleShip(wm).orbitID
	crew := len(presenceBodies(ms.level, "fp777"))
	// The saves go in a folder of the test's own, with the levels the trip
	// froze before it.
	src, err := filepath.Abs(campaignRoot(c.Name))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := os.CopyFS(campaignRoot(c.Name), os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	loaded := reloadCampaign(t, wm)
	lc := loaded.Campaign
	loc := lc.Locations[deck]
	if loc == nil || !lc.DeckShown(loc) || loc.SaveFile != "ship_"+deck+".json.gz" || lc.FleetByID(deck).BoardedAt != to.ID {
		t.Fatalf("the held ship's deck after a load: %+v", loc)
	}
	if err := loaded.Travel(deck); err != nil {
		t.Fatal(err)
	}
	back := loaded.loaded[deck]
	if soleShip(loaded).orbitID != deck || back == nil || runShip(lc).LocationID != to.ID {
		t.Fatalf("not over the deck after a load: orbit %q", soleShip(loaded).orbitID)
	}
	if n := len(presenceBodies(back.level, "fp777")); n != crew {
		t.Errorf("%d crew aboard after a load, %d before", n, crew)
	}
}
