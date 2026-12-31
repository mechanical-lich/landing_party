package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// Ship fights (ship_combat_plan.md, stage 1, piece 2a).

// fightOver runs the fight to its end, most ticks at most.
func fightOver(t *testing.T, wm *WorldManager, most int) string {
	t.Helper()
	f := wm.Campaign.Fight
	for i := 0; i < most && f.On(); i++ {
		shipTicks(wm, 1)
	}
	if f.On() {
		t.Fatalf("still fighting after %d ticks", most)
	}
	return f.Ended
}

// enemyOf is the other ship's record, and her deck.
func enemyOf(wm *WorldManager) (*campaign.Ship, *MainState) {
	id := wm.Campaign.Fight.EnemyID
	return wm.Campaign.ShipByID(id), wm.loaded[id]
}

// nobodyAwake takes everyone awake off sh, those in the pods aside.
func nobodyAwake(sh *playerShip) {
	for _, e := range slices.Clone(sh.colonists()) {
		sh.level().RemoveEntity(e)
	}
}

// Fight wakes one for the guns and one to patch, dresses everyone awake,
// calls them to their work and orders the guns to fire, all from the one
// answer; and holds the ship there with nobody going across.
func TestFightWakesAndReadiesTheCrew(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	nobodyAwake(sh)
	offer := wm.fightOffer(wm.Campaign.Encounter)
	if offer.why != "" || len(offer.wake) != 2 {
		t.Fatalf("with everyone asleep Fight wakes %d, shut for %q", len(offer.wake), offer.why)
	}
	mustFight(t, wm)
	people := sh.colonists()
	if len(people) != 2 || !sh.firing() {
		t.Fatalf("%d awake, firing %v", len(people), sh.firing())
	}
	if sh.gunCalled == nil || sh.patchCalled == nil || sh.gunCalled == sh.patchCalled {
		t.Error("not one called to the guns and another to patch")
	}
	shipTicks(wm, 900)
	for _, e := range people {
		if workerai.WornEnviro(e) != 4 {
			t.Errorf("%s has %d of the outfit's pieces on", colonistName(e), workerai.WornEnviro(e))
		}
	}
	enemy, _ := enemyOf(wm)
	if enemy.Hits == 0 {
		t.Error("the guns have not hit her")
	}
	if wm.journeyReason(sh, wm.Campaign.StartID) == "" {
		t.Error("the ship may travel in the middle of a fight")
	}
	if err := wm.BeamDown(people[0]); err == nil {
		t.Error("someone went aboard in the middle of a fight")
	}
	fightOver(t, wm, 20000)
	shipTicks(wm, 6000)
	for _, e := range sh.colonists() {
		if workerai.WornEnviro(e) != 0 || components.LifeOf(e).FightSuit || components.LifeOf(e).Called != "" {
			t.Errorf("%s after the fight: %d pieces on, called %q", colonistName(e), workerai.WornEnviro(e), components.LifeOf(e).Called)
		}
	}
	if len(sh.colonists()) != 2 {
		t.Error("those woken went back to their pods by themselves")
	}
}

// However many are awake, everyone who can walk to the suit locker gets
// their outfit on in a fight: a crowd before it once kept swapping places,
// and those behind were given up on. The military ship's locker has one tile
// to stand at.
func TestEveryoneSuitsUp(t *testing.T) {
	useContentTables(t)
	for _, c := range []struct {
		vessel string
		seed   int64
		awake  int
	}{{"military", 101, 6}, {"military", 104, 6}, {"colony", 100, 12}} {
		_, wm := newSetupRun(t, c.seed, expedition.Picks{Vessel: c.vessel, Crew: "standard"})
		sh := soleShip(wm)
		wakeCrew(t, wm, c.awake)
		shipTicks(wm, 100)
		without := func() (n int) {
			for _, e := range sh.colonists() {
				if workerai.WornEnviro(e) != 4 {
					n++
				}
			}
			return n
		}
		for i := 0; i < 1000 && without() > 0; i += 10 {
			wm.lookAfterCrew(sh)
			shipTicks(wm, 10)
		}
		if n := without(); n > 0 {
			t.Errorf("%s, seed %d: %d of %d without an outfit after 1000 ticks", c.vessel, c.seed, n, c.awake)
		}
	}
}

// Why Fight is shut, said at Contact.
func TestFightShut(t *testing.T) {
	why := func(change func(wm *WorldManager, sh *playerShip)) string {
		wm, sh := fightScene(t, 12, "scout", 0)
		change(wm, sh)
		return wm.fightOffer(wm.Campaign.Encounter).why
	}
	for want, change := range map[string]func(wm *WorldManager, sh *playerShip){
		"no guns aboard": func(_ *WorldManager, sh *playerShip) { sh.level().RemoveEntity(sh.guns()[0]) },
		"no power":       func(_ *WorldManager, sh *playerShip) { sh.rec.Opening = &campaign.Opening{DriveDown: true} },
		"no hull left":   func(_ *WorldManager, sh *playerShip) { sh.rec.HullLost = sh.rec.FullHull() },
		"no munitions": func(_ *WorldManager, sh *playerShip) {
			storage.Deduct(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, map[string]int{"munitions": sh.munitions()})
		},
		"behind rubble": func(_ *WorldManager, sh *playerShip) {
			sh.level().RemoveEntity(sh.guns()[0])
			placeEntity(t, sh.ms, "autocannon", 0, 0, ship.HullDeck) // out in space
		},
	} {
		if got := why(change); !strings.Contains(got, want) {
			t.Errorf("Fight is shut for %q, want %q", got, want)
		}
	}
	if got := why(func(*WorldManager, *playerShip) {}); got != "" {
		t.Errorf("Fight is shut for %q with nothing in the way", got)
	}
}

// Crippled, she stays beside the ship and can be boarded: her crew, their
// ship holed, meet the party in whole outfits. Leaving lets her go.
func TestCrippledShipIsBoarded(t *testing.T) {
	wm, sh := fightScene(t, 12, "military", 0)
	mustFight(t, wm)
	enemy, ms := enemyOf(wm)
	kind := gunsCfg().Kinds["autocannon"]
	for enemy.HullLeft() > 0 {
		wm.strike(enemy, ms, kind, "")
		if crew, _ := deckCrew(wm.Campaign, wm.Campaign.Locations[enemy.ID], ms); len(crew) == 0 {
			t.Skip("nobody of hers lived")
		}
	}
	enemy.Holes = max(enemy.Holes, 1)
	if got := fightOver(t, wm, 20); got != campaign.FightCrippled {
		t.Fatalf("ended %q", got)
	}
	if sh.firing() || sh.orbitID != enemy.ID || wm.heldBeside(sh) != enemy.ID {
		t.Fatalf("firing %v, beside %q", sh.firing(), sh.orbitID)
	}
	loaded := reloadCampaign(t, wm)
	if got := soleShip(loaded).orbitID; got != enemy.ID {
		t.Errorf("after a load the ship is beside %q", got)
	}
	wm, sh = loaded, soleShip(loaded)
	enemy, ms = enemyOf(wm)
	if err := wm.BeamDown(sh.colonists()[0]); err != nil {
		t.Fatalf("board her: %v", err)
	}
	crew, _ := deckCrew(wm.Campaign, wm.Campaign.Locations[enemy.ID], ms)
	if len(crew) == 0 {
		t.Fatal("none of her crew aboard")
	}
	for _, e := range crew {
		inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		if components.WornSuit(e) == nil || inv.Torso != nil && inv.Torso.Blueprint == "marine_torso" {
			t.Errorf("%s of hers: in a space suit %v, torso %v", colonistName(e), components.WornSuit(e) != nil, inv.Torso)
		}
	}
}

// Someone of hers put down by the guns is not taken prisoner across space,
// and is once one of the player's is aboard.
func TestShotDownIsNoPrisonerYet(t *testing.T) {
	wm, sh := fightScene(t, 12, "military", 0)
	mustFight(t, wm)
	enemy, ms := enemyOf(wm)
	crew, _ := deckCrew(wm.Campaign, wm.Campaign.Locations[enemy.ID], ms)
	wounds.Inflict(crew[0], "cut", "grave", "a test", 1)
	if !workerai.IsDown(crew[0]) {
		t.Fatal("not down")
	}
	shipTicks(wm, 30)
	if len(prisonersOn(ms.level)) != 0 {
		t.Fatal("taken prisoner with nobody aboard")
	}
	enemy.HullLost = enemy.FullHull()
	if got := fightOver(t, wm, 20); got != campaign.FightCrippled {
		t.Fatalf("ended %q", got)
	}
	if err := wm.BeamDown(sh.colonists()[0]); err != nil {
		t.Fatal(err)
	}
	shipTicks(wm, 5)
	if len(prisonersOn(ms.level)) != 1 {
		t.Error("not taken prisoner by the party aboard")
	}
}

// Breaking off costs fuel and time, and leaves her behind as holed as she
// is; caught, the fight goes on.
func TestBreakOff(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	mustFight(t, wm)
	f := wm.Campaign.Fight
	shipTicks(wm, 100)
	f.Catch = 1
	if why := wm.orderBreakOff(sh); why != "" {
		t.Fatal(why)
	}
	if wm.orderBreakOff(sh) == "" {
		t.Error("a second try begun during the first")
	}
	shipTicks(wm, fightCfg().BreakTicks+20)
	if !f.On() || f.Breaking != 0 {
		t.Fatalf("caught: ended %q, breaking %d", f.Ended, f.Breaking)
	}
	f.Catch = 0
	if why := wm.orderBreakOff(sh); why != "" {
		t.Fatal(why)
	}
	shipTicks(wm, fightCfg().BreakTicks+20)
	if f.Ended != campaign.FightBrokeOff || sh.orbitID != sh.rec.LocationID || sh.firing() {
		t.Errorf("ended %q, beside %q, firing %v", f.Ended, sh.orbitID, sh.firing())
	}
	if why := wm.stayReason(sh); why != "" {
		t.Errorf("held after breaking off: %s", why)
	}
}

// With no hull left her guns are still and she cannot leave, and Repair Hull,
// ordered by itself, has her on her way.
func TestBeatenShipIsMended(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	mustFight(t, wm)
	sh.rec.HullLost = sh.rec.FullHull() - 1
	wm.Campaign.Fight.Load[0] = 1e6
	if got := fightOver(t, wm, 60); got != campaign.FightBeaten {
		t.Fatalf("ended %q", got)
	}
	if sh.firing() || wm.journeyReason(sh, wm.Campaign.StartID) == "" || sh.orbitID == wm.Campaign.Fight.EnemyID {
		t.Error("beaten: firing, free to travel, or still beside her")
	}
	if a, ok := hullEmergency(sh.ms); !ok || a.Text == "" {
		t.Error("no alert")
	}
	people := sh.colonists()
	for _, e := range people {
		workerai.SetJob(e, "labourer")
	}
	if sh.repairTask() == nil {
		t.Fatal("not ordered by itself")
	}
	if wm.orderRepairHull(sh) == "" {
		t.Error("ordered twice")
	}
	wm.notices = nil // told, and carried on
	for i := 0; i < 20000 && sh.rec.HullLeft() < 2*fightCfg().RepairHull; i++ {
		shipTicks(wm, 1)
	}
	if got := sh.rec.HullLeft(); got != 2*fightCfg().RepairHull {
		t.Fatalf("hull %d after two repairs", got)
	}
	if wm.stayReason(sh) != "" {
		t.Error("cannot travel with some hull mended")
	}
	sh.cancelRepairHull()
	shipTicks(wm, 3000)
	if got := sh.rec.HullLeft(); got != 2*fightCfg().RepairHull || sh.repairTask() != nil {
		t.Errorf("hull %d after the order was taken back", got)
	}
}

// A hit takes hull and destroys nothing aboard; each hole can be reached
// and has one Patch order, and one the player cancels stays cancelled.
func TestHitsOnThePlayersShip(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	clearDoorways(sh)
	mustFight(t, wm)
	kinds := func() map[string]int {
		out := map[string]int{}
		for _, e := range allEntities(sh.level()) {
			out[e.Blueprint]++
		}
		return out
	}
	was := kinds()
	for i := 0; i < 12; i++ {
		wm.strikeOurs(sh, 8, nil)
	}
	now := kinds()
	for bp, n := range was {
		if now[bp] < n {
			t.Errorf("%s: %d before the hits, %d after", bp, n, now[bp])
		}
	}
	for _, e := range sh.colonists() {
		if e.HasComponent(rlcomponents.Dead) {
			t.Errorf("a hit killed %s", colonistName(e))
		}
	}
	holes := sh.breaches()
	if len(holes) == 0 {
		t.Skip("no hole in twelve hits")
	}
	orders := 0
	for _, tk := range slices.Clone(sh.ms.MainSettlement.Tasks.GetTasks()) {
		if isPatchTask(tk) && !tk.Completed {
			orders++
			tk.Complete()
			sh.ms.MainSettlement.Tasks.RemoveTask(tk)
		}
	}
	if orders != len(holes) {
		t.Errorf("%d Patch orders for %d holes", orders, len(holes))
	}
	wm.Campaign.Fight.Load[0] = -1e6
	shipTicks(wm, 300)
	if sh.patchesOpen() {
		t.Error("a Patch order taken back came again by itself")
	}
}

// A fight saved in the middle goes on after a load.
func TestFightSaved(t *testing.T) {
	wm, _ := fightScene(t, 12, "scout", 0)
	mustFight(t, wm)
	shipTicks(wm, 700)
	was := *wm.Campaign.Fight
	loaded := reloadCampaign(t, wm)
	f, sh := loaded.Campaign.Fight, soleShip(loaded)
	if !f.On() || f.Ticks != was.Ticks || f.Load[0] != was.Load[0] || sh.orbitID != f.EnemyID || !sh.firing() {
		t.Fatalf("after a load: %+v beside %q, firing %v", f, sh.orbitID, sh.firing())
	}
	if got := fightOver(t, loaded, 20000); got == "" {
		t.Error("no ending")
	}
}

// Where there is no fight nothing of it runs: after evading, nobody is
// called or suits up, no hull is lost and nothing is ordered.
func TestNoFightNothingHappens(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	wm.fightOffer(wm.Campaign.Encounter) // the popup looked
	if _, err := wm.AnswerEncounter(campaign.AnswerParley); err != nil {
		t.Fatal(err)
	}
	shipTicks(wm, 3000)
	if wm.Campaign.Fight != nil || sh.rec.HullLost != 0 || sh.firing() || sh.patchesOpen() || sh.repairTask() != nil || sh.suitWait != nil || len(sh.moreGunners)+len(sh.bridgeCalled) != 0 {
		t.Errorf("without a fight: %+v, hull lost %d", wm.Campaign.Fight, sh.rec.HullLost)
	}
	for _, e := range sh.colonists() {
		if l := components.LifeOf(e); l.Called != "" || l.FightSuit || workerai.WornEnviro(e) != 0 {
			t.Errorf("%s: called %q, %d pieces on", colonistName(e), l.Called, workerai.WornEnviro(e))
		}
	}
}

// The plan of the other ship: the outline and the holes with nobody at the
// sensors, more with a bridge officer, all of it with a Sensors officer.
func TestDeckPlanShowsWhatTheSensorsDo(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	mustFight(t, wm)
	enemy, ms := enemyOf(wm)
	for i := 0; i < 6; i++ {
		wm.strike(enemy, ms, gunsCfg().Kinds["autocannon"], "")
	}
	plan := func(share float64) *gui.DeckPlan {
		sh.staff = map[string]float64{jobSensors: share}
		return wm.deckPlan(sh, enemy, wm.Campaign.Locations[enemy.ID], ms)
	}
	none, some, all := plan(0), plan(0.5), plan(1)
	if n := none.Count(gui.PlanHole); n == 0 || n != some.Count(gui.PlanHole) || n != all.Count(gui.PlanHole) {
		t.Errorf("holes shown: %d, %d, %d of %d", n, some.Count(gui.PlanHole), all.Count(gui.PlanHole), enemy.Holes)
	}
	if none.Count(gui.PlanHit)+none.Count(gui.PlanCrew)+none.Count(gui.PlanWall) != 0 {
		t.Error("nobody at the sensors, and hits, crew or rooms are shown")
	}
	if some.Count(gui.PlanHit) == 0 || some.Count(gui.PlanWall) == 0 || some.Count(gui.PlanCrew) != 0 {
		t.Error("a bridge officer at the sensors shows hits and rooms, not crew")
	}
	if all.Count(gui.PlanCrew) == 0 {
		t.Error("a Sensors officer shows no crew")
	}
}
