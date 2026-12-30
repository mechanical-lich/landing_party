package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Finishing a crippled ship, and the wreck (ship_combat_plan.md, stage 3,
// piece 2).

// crippledScene is a ship with a gun and two awake beside a grey scout she
// has crippled: no hull left, her crew of three alive.
func crippledScene(t *testing.T) (*WorldManager, *playerShip, *campaign.Ship, *MainState) {
	t.Helper()
	_, wm, to := interceptTrip(t, 12, 0)
	sh := soleShip(wm)
	x, y, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "autocannon", x+2, y+3, ship.HullDeck)
	wakeCrew(t, wm, 2)
	clearDoorways(sh)
	if sh.addToHold("munitions", 40) != 40 {
		t.Fatal("no room for munitions")
	}
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	mustFight(t, wm)
	rec, ms := enemyOf(wm)
	rec.HullLost = rec.FullHull()
	if got := fightOver(t, wm, 20); got != campaign.FightCrippled {
		t.Fatalf("ended %q", got)
	}
	return wm, sh, rec, ms
}

// finish orders rec finished and runs until she breaks up.
func finish(t *testing.T, wm *WorldManager, sh *playerShip, rec *campaign.Ship) {
	t.Helper()
	mustFire(t, wm, sh)
	for i := 0; i < 6000 && !rec.Wreck; i++ {
		shipTicks(wm, 1)
	}
	if !rec.Wreck {
		t.Fatalf("not broken up: %d past nothing, firing %v", rec.HullPast, sh.firing())
	}
}

// aliveOn is everyone living on ms's level, whoever they are.
func aliveOn(ms *MainState) (n int) {
	for _, e := range ms.level.Entities {
		if e.HasComponent(rlcomponents.Health) && !e.HasComponent(rlcomponents.Dead) && (components.IsPerson(e) || components.KinOf(e) != nil) {
			n++
		}
	}
	return n
}

// Crippled, she lies there until the player chooses; finished, she breaks up
// after finish_hull more, all aboard die, and a holed, airless wreck with a
// helm and her hold is left with no owner.
func TestFinishedShipBreaksUp(t *testing.T) {
	wm, sh, rec, ms := crippledScene(t)
	c, place := wm.Campaign, sh.rec.LocationID
	shipTicks(wm, 1500)
	if rec.Hits != 0 || rec.Wreck || aliveOn(ms) == 0 {
		t.Fatalf("shot at unasked: %d hits, wreck %v, %d alive", rec.Hits, rec.Wreck, aliveOn(ms))
	}
	was := c.Locations[rec.ID].Name
	finish(t, wm, sh, rec)
	gun := gunsCfg().Kinds["autocannon"].Hull
	if want := (fightCfg().FinishHull + gun - 1) / gun; rec.Hits != want {
		t.Errorf("%d hits to finish her, want %d", rec.Hits, want)
	}
	if n := aliveOn(ms); n != 0 {
		t.Errorf("%d alive in the wreck", n)
	}
	if rec.Owner != campaign.OwnerNone || rec.Fleet != nil || rec.LocationID != place || rec.HullLeft() != 0 || !rec.NeedsDrive {
		t.Errorf("the wreck: owner %q, fleet %v, at %q, hull %d, needs a drive %v", rec.Owner, rec.Fleet, rec.LocationID, rec.HullLeft(), rec.NeedsDrive)
	}
	if got := breachesOn(ms.level); got < fightCfg().WreckHoles {
		t.Errorf("%d holes, want %d or more", got, fightCfg().WreckHoles)
	}
	if len(helmsOn(ms.level)) != 1 {
		t.Error("no helm left")
	}
	held := 0
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok {
				held += len(sc.Items)
			}
		}
	}
	if held == 0 {
		t.Error("nothing of her hold is left")
	}
	for _, at := range hullDeck(ms.level) {
		if ms.level.RoomAt(at[0], at[1], at[2]) != "Airlock" && !ms.level.Airless(at[0], at[1], at[2]) { // its sealed chamber holds its own
			t.Fatalf("air at %v", at)
		}
	}
	loc := c.Locations[rec.ID]
	if loc.Name == was || !strings.Contains(loc.Name, "wreck") || !c.DeckShown(loc) {
		t.Errorf("the wreck is %q, shown %v", loc.Name, c.DeckShown(loc))
	}
	if eventsOf(c, "faction_ship_destroyed") != 1 || eventsOf(c, "faction_ship_taken") != 0 {
		t.Error("not one Legends line of her end")
	}
	if c.Fight.Ended != campaign.FightFinished || sh.firing() || wm.orderFire(sh) == "" {
		t.Errorf("after it: %q, firing %v", c.Fight.Ended, sh.firing())
	}
}

// Held fire, she is as she was; with someone of the player's aboard the guns
// are silent; what was shot off her counts when they go on.
func TestFinishingCanBeHeld(t *testing.T) {
	wm, sh, rec, ms := crippledScene(t)
	mustFire(t, wm, sh)
	for i := 0; i < 3000 && rec.Hits == 0; i++ {
		shipTicks(wm, 1)
	}
	wm.holdFire(sh, "Holding fire.")
	past := rec.HullPast
	shipTicks(wm, 900)
	if past == 0 || rec.HullPast != past || rec.Wreck {
		t.Fatalf("held: %d past, then %d, wreck %v", past, rec.HullPast, rec.Wreck)
	}
	who := sh.colonists()[0]
	if err := wm.BeamDown(who); err != nil {
		t.Fatal(err)
	}
	if why := wm.orderFire(sh); !strings.Contains(why, "your people are aboard") {
		t.Errorf("fired on with one of the player's aboard: %q", why)
	}
	ms.level.RemoveEntity(who)
	finish(t, wm, sh, rec)
}

// The order stands though the last of her crew dies before she breaks: she
// is a wreck, not a ship taken with her drive.
func TestFinishedThoughHerCrewDies(t *testing.T) {
	wm, sh, rec, ms := crippledScene(t)
	mustFire(t, wm, sh)
	crew, _ := deckCrew(wm.Campaign, wm.Campaign.Locations[rec.ID], ms)
	for _, e := range crew {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	finish(t, wm, sh, rec)
	if !rec.NeedsDrive {
		t.Error("her drive lives")
	}
}

// The panel offers it for a crippled ship, says how far she is, and stops
// offering for the wreck.
func TestFinishFromThePanel(t *testing.T) {
	wm, sh, rec, _ := crippledScene(t)
	words := func() string { return panelWords(sh.ms.gunPanelView()) }
	if w := words(); !strings.Contains(w, "Finish her") {
		t.Fatalf("not offered: %s", w)
	}
	mustFire(t, wm, sh)
	rec.HullPast = 8
	if w := words(); !strings.Contains(w, "Hold fire") || !strings.Contains(w, "coming apart: 8 of") {
		t.Errorf("while firing: %s", w)
	}
	finish(t, wm, sh, rec)
	if w := words(); strings.Contains(w, "Finish her") || !strings.Contains(w, "She is a wreck") {
		t.Errorf("of the wreck: %s", w)
	}
}

// Finishing goes on after a load, and the wreck is there after one.
func TestFinishingAndWreckSaved(t *testing.T) {
	wm, sh, rec, _ := crippledScene(t)
	mustFire(t, wm, sh)
	for i := 0; i < 3000 && rec.Hits < 2; i++ {
		shipTicks(wm, 1)
	}
	past := rec.HullPast
	wm = reloadCampaign(t, wm)
	sh = soleShip(wm)
	rec, _ = enemyOf(wm)
	if rec.HullPast != past || !sh.firing() || sh.orbitID != rec.ID {
		t.Fatalf("after a load: %d past, firing %v, beside %q", rec.HullPast, sh.firing(), sh.orbitID)
	}
	finish(t, wm, sh, rec)
	id, holes := rec.ID, rec.Holes
	wm = reloadCampaign(t, wm)
	rec = wm.Campaign.ShipByID(id)
	if rec == nil || !rec.Wreck || rec.Holes != holes || rec.Owner != campaign.OwnerNone {
		t.Fatalf("the wreck after a load: %+v", rec)
	}
	if err := wm.Travel(id); err != nil {
		t.Fatalf("back to her: %v", err)
	}
	if got := breachesOn(wm.loaded[id].level); got != holes {
		t.Errorf("%d holes after a load, want %d", got, holes)
	}
}

// One person at the helm of the wreck makes her the player's: no hull, a
// dead drive, and every hole one that can be patched. She stays until some
// hull is mended, and then goes at regular speed only.
func TestWreckIsClaimedAndMended(t *testing.T) {
	wm, sh, rec, ms := crippledScene(t)
	finish(t, wm, sh, rec)
	if err := wm.BeamDown(sh.colonists()[0]); err != nil {
		t.Fatal(err)
	}
	wm.claims = []string{rec.ID}
	wm.settleClaims(ms)
	her := wm.shipByID(rec.ID)
	if her == nil || rec.Owner != campaign.OwnerPlayer || rec.Wreck || rec.HullPast != 0 {
		t.Fatalf("not claimed clean: %+v", rec)
	}
	if rec.HullLeft() != 0 || !noDriveAboard(her) {
		t.Errorf("claimed with %d hull, no drive %v", rec.HullLeft(), noDriveAboard(her))
	}
	helm := helmsOn(her.level())[0]
	x, y, z, _ := entityXYZ(helm)
	can := workerai.Walkable(her.level(), x, y, z, func(x, y, z int) bool {
		return slices.Contains(her.breaches(), [3]int{x, y, z}) || rubbleAt(her.level(), x, y, z)
	})
	for _, b := range her.breaches() {
		if !can[b] {
			t.Errorf("nobody can come to the hole at %v", b)
		}
	}
	to := wm.Campaign.StartID
	if why := wm.journeyReason(her, to); !strings.Contains(why, "no hull left") {
		t.Errorf("she may travel with no hull: %q", why)
	}
	if why := wm.orderRepairHull(her); why != "" {
		t.Fatalf("mend her: %s", why)
	}
	wm.hullMended(her.level())
	if rec.HullLeft() != fightCfg().RepairHull || wm.stayReason(her) != "" {
		t.Errorf("mended to %d, held for %q", rec.HullLeft(), wm.stayReason(her))
	}
	if ftlRefuses(her, campaign.ModeRegular) != "" || ftlRefuses(her, campaign.ModeFTL) != noDriveReason {
		t.Error("she should go at regular speed and not by FTL")
	}
}

// Crippled with hull left (no guns and no engines), finishing her takes what
// is left of it first, and then as much more as any.
func TestFinishingTakesTheHullLeftFirst(t *testing.T) {
	wm, sh, rec, _ := crippledScene(t)
	gun := gunsCfg().Kinds["autocannon"].Hull
	rec.HullLost = rec.FullHull() - gun
	finish(t, wm, sh, rec)
	if want := 1 + (fightCfg().FinishHull+gun-1)/gun; rec.Hits != want {
		t.Errorf("%d hits, want %d: the last of her hull, then the rest", rec.Hits, want)
	}
}
