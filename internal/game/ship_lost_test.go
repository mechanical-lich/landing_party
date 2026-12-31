package game

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Losing the player's own ship, and reclaiming her (ship_combat_plan.md,
// stage 3, piece 3).

// apartScene is the player's ship just beaten in a fight, coming apart, with
// awake people up besides the scene's six, over a world.
func apartScene(t *testing.T, awake int) (*WorldManager, *playerShip) {
	t.Helper()
	saveInTempDir(t)
	wm, sh := fightScene(t, 12, "scout", awake)
	clearDoorways(sh)
	mustFight(t, wm)
	sh.rec.HullLost = sh.rec.FullHull() - 1
	wm.Campaign.Fight.Load[0] = 1e6
	if got := fightOver(t, wm, 60); got != campaign.FightBeaten {
		t.Fatalf("ended %q", got)
	}
	if sh.rec.Apart != fightCfg().ApartTicks || len(wm.notices) != 1 {
		t.Fatalf("her clock is at %d, %d notices", sh.rec.Apart, len(wm.notices))
	}
	wm.notices = nil // the player carries on
	return wm, sh
}

// loseHer runs sh's clock to its end with nobody holding her.
func loseHer(t *testing.T, wm *WorldManager, sh *playerShip) *campaign.Ship {
	t.Helper()
	sh.cancelRepairHull()
	sh.rec.Apart = min(sh.rec.Apart, fightCfg().PodTicks+20)
	for i := 0; i < fightCfg().ApartTicks+10 && !sh.rec.Lost; i++ {
		wm.incidents = nil // the player ignores them
		shipTicks(wm, 1)
	}
	if !sh.rec.Lost {
		t.Fatalf("not lost: %d left on her clock", sh.rec.Apart)
	}
	return sh.rec
}

// namesAboard is who is on level, awake or in a pod, in order.
func namesAsleep(ents []*ecs.Entity) []string {
	var out []string
	for _, e := range ents {
		if p := components.StasisPodOf(e); p != nil && p.Sleeper != nil {
			out = append(out, p.Sleeper.Name)
		}
	}
	slices.Sort(out)
	return out
}

func blueprintsOn(ents []*ecs.Entity) map[string]int {
	out := map[string]int{}
	for _, e := range ents {
		if isFixture(e) {
			out[e.Blueprint]++
		}
	}
	return out
}

// With people up and metal aboard the crew mend the first of her hull by
// themselves and she is not lost; the clock is gone, and nobody was sent to
// a pod for good.
func TestCrewHoldHerTogether(t *testing.T) {
	wm, sh := apartScene(t, 0)
	if sh.repairTask() == nil || sh.holdCalled == nil {
		t.Fatal("nobody was put to mending her")
	}
	people := len(sh.colonists())
	for i := 0; i < fightCfg().ApartTicks && sh.rec.Apart > 0; i++ {
		shipTicks(wm, 1)
	}
	if sh.rec.Lost || sh.rec.HullLeft() != fightCfg().RepairHull {
		t.Fatalf("lost %v, hull %d", sh.rec.Lost, sh.rec.HullLeft())
	}
	shipTicks(wm, fightCfg().ApartTicks)
	if sh.rec.Lost || sh.holdCalled != nil || wm.stayReason(sh) != "" {
		t.Errorf("after: lost %v, still called %v, held for %q", sh.rec.Lost, sh.holdCalled != nil, wm.stayReason(sh))
	}
	if got := len(sh.colonists()); got != people {
		t.Errorf("%d awake, %d before", got, people)
	}
}

// An order to mend her taken back stays so.
func TestHoldingHerCanBeStopped(t *testing.T) {
	wm, sh := apartScene(t, 0)
	sh.cancelRepairHull()
	shipTicks(wm, 200)
	if sh.repairTask() != nil || sh.holdCalled != nil {
		t.Error("ordered again by itself")
	}
}

// The clock stands still while the world is paused, and is saved.
func TestApartClockPausedAndSaved(t *testing.T) {
	wm, sh := apartScene(t, 0)
	shipTicks(wm, 100)
	was := sh.rec.Apart
	wm.SetPaused(true)
	for i := 0; i < 50; i++ {
		wm.TickBackground(nil)
	}
	if sh.rec.Apart != was {
		t.Fatalf("%d left, %d before the pause", sh.rec.Apart, was)
	}
	wm.SetPaused(false)
	loaded := reloadCampaign(t, wm)
	lsh := soleShip(loaded)
	if lsh.rec.Apart != was {
		t.Fatalf("%d left after a load, %d before", lsh.rec.Apart, was)
	}
	loseHer(t, loaded, lsh)
}

// The last hull going starts it once: with some mended and no fight on,
// nothing runs; a ship with no hull and no clock (a wreck reclaimed) stays.
func TestNoHullWithoutAFightIsNoClock(t *testing.T) {
	wm, sh := hurtShip(t, 100)
	shipTicks(wm, fightCfg().ApartTicks+100)
	if sh.rec.Lost || sh.rec.Apart != 0 || !sh.rec.Crippled() {
		t.Errorf("lost %v, clock %d, hull %d", sh.rec.Lost, sh.rec.Apart, sh.rec.HullLeft())
	}
}

// At the last everyone who can goes to a pod, and lives; whoever is down is
// carried there; one with no pod dies with her, in the ordinary way.
func TestThoseAwakeRunForPods(t *testing.T) {
	wm, sh := apartScene(t, 0)
	people := slices.Clone(sh.colonists())
	free := sh.freePods()
	if free < len(people) {
		t.Fatalf("%d free pods for %d", free, len(people))
	}
	hurt := people[0]
	wounds.Inflict(hurt, "cut", "grave", "a test", 1)
	if !workerai.IsDown(hurt) {
		t.Fatal("not down")
	}
	// One pod too few, and nobody else's to take.
	left := len(people) - 1
	for _, p := range sh.pods() {
		if sp := components.StasisPodOf(p); sp.Sleeper == nil {
			if left > 0 {
				left--
				continue
			}
			sh.level().RemoveEntity(p)
		}
	}
	sh.findPodless()
	if len(sh.podless) != 1 {
		t.Fatalf("without a pod: %v", sh.podless)
	}
	if e, ok := podlessEmergency(sh.ms); !ok || !strings.Contains(e.Text, "NO POD FOR 1") {
		t.Errorf("the alert: %v %q", ok, e.Text)
	}
	was := namesAsleep(sh.level().StaticEntities)
	lvl := sh.level()
	rec := loseHer(t, wm, sh)
	now := namesAsleep(lvl.StaticEntities)
	if len(now) != len(was)+len(people)-1 || rec.Asleep != len(now) {
		t.Fatalf("%d asleep, %d before, %d were awake; the wreck counts %d", len(now), len(was), len(people), rec.Asleep)
	}
	if !slices.Contains(now, colonistName(hurt)) {
		t.Error("the one who was down was left")
	}
	graves := 0
	for _, e := range allEntities(lvl) {
		if g := components.GraveOf(e); g != nil {
			graves++
			if !strings.Contains(g.Cause, brokenUp) {
				t.Errorf("died %q", g.Cause)
			}
		}
	}
	if graves != 1 || eventsOf(wm.Campaign, "person_died") != 1 || eventsOf(wm.Campaign, "ship_lost") != 1 {
		t.Errorf("%d graves, %d deaths and %d ships lost in Legends", graves, eventsOf(wm.Campaign, "person_died"), eventsOf(wm.Campaign, "ship_lost"))
	}
}

// A room without air does not keep them from the pods of another.
func TestPodsInRoomsWithoutAirArePassedOver(t *testing.T) {
	wm, sh := apartScene(t, 0)
	e := sh.colonists()[0]
	first := wm.podFor(e)
	if first == nil {
		t.Fatal("no pod at all")
	}
	p := placeOf(first)
	sh.level().Air.SetNone(p[0], p[1], p[2], true)
	if second := wm.podFor(e); second == first {
		t.Error("sent to a pod in a room without air")
	} else if second == nil {
		t.Error("no other pod")
	}
	if got, _, _ := sh.podApproach(e, first); got != first {
		t.Error("the pod asked for by name is not looked at")
	}
}

// Her wreck lies where she was: nobody's, hers by name, no hull, holed, a
// dead drive, her hold and helm and pods as they were. The people sent down
// go on, with no ship.
func TestLostShipIsAWreck(t *testing.T) {
	wm, sh := apartScene(t, 0)
	c, place, name, title := wm.Campaign, sh.rec.LocationID, sh.name(), sh.title()
	down := sh.colonists()[0]
	if err := wm.BeamDown(down); err != nil {
		t.Fatal(err)
	}
	lvl := sh.level()
	metal, asleep := sh.aboard("metal"), sh.sleepersLeft()
	guns, holes := len(sh.guns()), sh.rec.Holes
	for _, e := range slices.Clone(sh.colonists()) {
		lvl.RemoveEntity(e) // nobody else is up
	}
	rec := loseHer(t, wm, sh)
	if rec.Owner != campaign.OwnerNone || !rec.Wreck || rec.HullLeft() != 0 || !rec.NeedsDrive || rec.LocationID != place || rec.Name != name || rec.Title != title {
		t.Errorf("the wreck: %+v", rec)
	}
	if rec.Asleep != asleep || rec.Holes < holes+fightCfg().WreckHoles {
		t.Errorf("%d asleep of %d; %d holes, %d before", rec.Asleep, asleep, rec.Holes, holes)
	}
	if sh.drive() != nil || len(helmsOn(lvl)) != 1 || len(sh.guns()) > guns {
		t.Errorf("drive %v, %d helms, %d guns", sh.drive() != nil, len(helmsOn(lvl)), len(sh.guns()))
	}
	if metal == 0 || sh.aboard("metal") != metal {
		t.Errorf("%d metal of %d", sh.aboard("metal"), metal)
	}
	if !wm.noShipLeft() || c.Lost || wm.TotalColonists() != 1 {
		t.Errorf("no ship %v, run over %v, %d people", wm.noShipLeft(), c.Lost, wm.TotalColonists())
	}
	if len(wm.notices) != 1 || !strings.Contains(wm.notices[0].title, title) {
		t.Errorf("told %+v", wm.notices)
	}
	wm.notices = nil
	loc := c.Locations[rec.ID]
	if loc == nil || !c.DeckShown(loc) || wm.loaded[rec.ID] != nil {
		t.Fatal("her deck is not on the map, or in play with nobody aboard")
	}
	if _, isRow := (&globalInventoryData{wm: wm}).aggregateAllSummaries()["autocannon"]; isRow {
		t.Error("her hold is counted")
	}
	// The factions' days do nothing to her, and a load has her there.
	c.AdvanceDays(60)
	c.StepFactions(nil)
	loaded := reloadCampaign(t, wm)
	lrec := loaded.Campaign.ShipByID(rec.ID)
	if lrec == nil || !lrec.Lost || lrec.Asleep != asleep || !loaded.noShipLeft() || !loaded.Campaign.DeckShown(loaded.Campaign.Locations[rec.ID]) {
		t.Errorf("after 60 days and a load: %+v", lrec)
	}
}

// Lost and not saved: the save before it still has her whole.
func TestLossUnsavedLeavesTheSave(t *testing.T) {
	wm, sh := apartScene(t, 0)
	if err := wm.BeamDown(sh.colonists()[0]); err != nil {
		t.Fatal(err)
	}
	if err := wm.SaveCampaign(nil); err != nil {
		t.Fatal(err)
	}
	pods, awake := sh.sleepersLeft(), len(sh.colonists())
	loseHer(t, wm, sh)
	c, err := LoadCampaign(wm.Campaign.Name)
	if err != nil {
		t.Fatal(err)
	}
	old := NewWorldManager(c)
	osh := soleShip(old)
	if osh.rec.Lost || osh.sleepersLeft() != pods || len(osh.colonists()) != awake || osh.drive() == nil {
		t.Errorf("the save before: lost %v, %d asleep of %d, %d awake of %d, a drive %v", osh.rec.Lost, osh.sleepersLeft(), pods, len(osh.colonists()), awake, osh.drive() != nil)
	}
	// Saved after it, the file of the ship as she was goes.
	if err := wm.SaveCampaign(nil); err != nil {
		t.Fatal(err)
	}
	root := campaignRoot(wm.Campaign.Name)
	if _, err := os.Stat(filepath.Join(root, "ship_"+sh.rec.ID+".json.gz")); err == nil {
		t.Error("her old level's file is still there")
	}
	if _, err := os.Stat(filepath.Join(root, wreckFilePrefix+sh.rec.ID+".json.gz")); err != nil {
		t.Error("the wreck's file is not")
	}
}

// boardWreck has the player's ship by beside the wreck rec, with n of her
// people aboard the wreck, each in what it takes to live there.
func boardWreck(t *testing.T, wm *WorldManager, by *playerShip, rec *campaign.Ship, n int) (*MainState, []*ecs.Entity) {
	t.Helper()
	if err := wm.setViewShip(by.rec.ID); err != nil {
		t.Fatal(err)
	}
	if err := wm.Travel(rec.ID); err != nil {
		t.Fatalf("to the wreck: %v", err)
	}
	party := slices.Clone(by.colonists())[:n]
	for _, e := range party {
		if err := wm.BeamDown(e); err != nil {
			t.Fatalf("aboard the wreck: %v", err)
		}
	}
	return wm.loaded[rec.ID], party
}

// Lost with another ship of the player's there, the run goes on from that
// one; her people take the wreck's helm and she is the ship she was: her
// names, her hold and racks, what her crew built aboard, her damage, no hull
// and no drive. Mended she moves, and her people are woken once there is air.
func TestLostShipReclaimedIsHerself(t *testing.T) {
	wm, sh := apartScene(t, 0)
	other, err := wm.AddPlayerShip("")
	if err != nil {
		t.Fatal(err)
	}
	if err := wm.setViewShip(sh.rec.ID); err != nil {
		t.Fatal(err)
	}
	gun := sh.guns()[0]
	sh.rec.GunHurt = map[string]float64{gunKey(placeOf(gun)): 60}
	sh.rec.AirHurt = 25
	name, title, limit := sh.name(), sh.title(), sh.rec.RosterCap
	metal := sh.aboard("metal")
	suits := workerai.SuitRacks(sh.level(), name)
	log := len(sh.rec.Reports)
	rec := loseHer(t, wm, sh)
	if wm.viewedShip() != other || wm.Campaign.Lost {
		t.Fatal("the run does not go on from the other ship")
	}
	fixtures := blueprintsOn(allEntities(sh.level()))
	asleep := rec.Asleep
	wm.notices = nil

	ms, party := boardWreck(t, wm, other, rec, 2)
	if len(helmsOn(ms.level)) != 1 {
		t.Fatal("no helm aboard the wreck")
	}
	if got := wm.newTitle(); got == title {
		t.Errorf("a new ship would be the %s too", got)
	}
	x, y, z, _ := entityXYZ(helmsOn(ms.level)[0])
	if line := wm.takeHelm(ms.level, party[0], x, y, z); line != "" {
		t.Fatalf("the helm: %s", line)
	}
	wm.settleClaims(nil)
	back := wm.shipByID(rec.ID)
	if back == nil {
		t.Fatal("she is not the player's")
	}
	if back.name() != name || back.title() != title || rec.RosterCap != limit || rec.Lost || rec.Wreck || rec.HullLeft() != 0 || !noDriveAboard(back) {
		t.Errorf("back as %q, %q: %+v", back.name(), back.title(), rec)
	}
	if rec.GunHurt[gunKey(placeOf(gun))] != 60 && back.hasGunAt(placeOf(gun)) || rec.AirHurt != 25 {
		t.Errorf("her damage: guns %v, life support %v", rec.GunHurt, rec.AirHurt)
	}
	if got := back.aboard("metal"); got != metal {
		t.Errorf("%d metal, %d before", got, metal)
	}
	if got := workerai.SuitRacks(back.level(), name); got > suits || fixtures["suit_rack"] != got {
		t.Errorf("%d suit racks of hers, %d stand there", got, fixtures["suit_rack"])
	}
	if got := blueprintsOn(allEntities(back.level())); !mapsEqual(got, fixtures) {
		t.Errorf("fixtures %v, %v in the wreck", got, fixtures)
	}
	if back.sleepersLeft() != asleep || len(rec.Reports) < log || len(back.colonists()) != 2 {
		t.Errorf("%d asleep of %d, %d in the log of %d, %d aboard", back.sleepersLeft(), asleep, len(rec.Reports), log, len(back.colonists()))
	}
	if eventsOf(wm.Campaign, "ship_reclaimed") != 1 || eventsOf(wm.Campaign, "faction_ship_claimed") != 0 {
		t.Error("not one Legends line of her coming back")
	}

	// Mended and patched, she moves and her people wake.
	if wm.stayReason(back) == "" {
		t.Error("she travels with no hull")
	}
	for _, b := range back.breaches() {
		workerai.PatchBreach(back.level(), b[0], b[1], b[2])
	}
	rec.HullLost -= fightCfg().RepairHull
	shipTicks(wm, airCfg().RefillTicks+100)
	if wm.stayReason(back) != "" {
		t.Errorf("held for %q with some hull", wm.stayReason(back))
	}
	woken := 0
	for _, p := range back.pods() {
		if components.StasisPodOf(p).Sleeper == nil {
			continue
		}
		if e, err := wm.WakeSleeper(p); err != nil {
			t.Errorf("wake: %v", err)
		} else if woken++; e.GetComponent(components.Settlement).(*components.SettlementComponent).Name != name {
			t.Error("woken into another crew")
		}
		break
	}
	if woken != 1 {
		t.Error("nobody woken")
	}
	loaded := reloadCampaign(t, wm)
	if len(loaded.ships) != 2 || loaded.shipByID(rec.ID).title() != title || loaded.shipByID(rec.ID).name() != name {
		t.Error("after a load she is not the ship she was")
	}
}

func mapsEqual(a, b map[string]int) bool {
	for k, n := range a {
		if b[k] != n {
			return false
		}
	}
	return len(a) == len(b)
}

func (sh *playerShip) hasGunAt(at [3]int) bool {
	return slices.ContainsFunc(sh.guns(), func(g *ecs.Entity) bool { return placeOf(g) == at })
}

// newTitle is the name the player's next ship would have.
func (wm *WorldManager) newTitle() string {
	return shipTitleFor(wm.Campaign, newShipIndex(wm.Campaign))
}

// A claimed ship lost and reclaimed: what her crew built aboard is still
// theirs to use, and her own people's particular fixtures are not.
func TestClaimedShipLostAndReclaimed(t *testing.T) {
	saveInTempDir(t)
	_, wm, loc, ms, party, _ := claimDeckScene(t, 6)
	x, y, z, _ := entityXYZ(helmsOn(ms.level)[0])
	for _, e := range presenceBodies(ms.level, loc.Boarding.FleetID) {
		ms.level.RemoveEntity(e)
	}
	wm.takeHelm(ms.level, party[0], x, y, z)
	wm.settleClaims(nil)
	sh := wm.ships[len(wm.ships)-1]
	cx, cy, cz := sh.hull().Center()
	built := placeEntity(t, sh.ms, "life_support_unit", cx+1, cy, cz)
	built.AddComponent(&components.BuiltComponent{By: sh.name()})
	if unusableAboard(sh, built) {
		t.Fatal("not theirs before")
	}
	name := sh.name()
	other := wm.ships[0]
	sh.rec.HullLost = sh.rec.FullHull()
	wm.comeApart(sh)
	wm.notices = nil
	rec := loseHer(t, wm, sh)
	wm.notices = nil
	deck, two := boardWreck(t, wm, other, rec, 1)
	x, y, z, _ = entityXYZ(helmsOn(deck.level)[0])
	wm.takeHelm(deck.level, two[0], x, y, z)
	wm.settleClaims(nil)
	back := wm.shipByID(rec.ID)
	if back == nil || back.name() != name || !claimedShip(rec) {
		t.Fatalf("back: %v", back)
	}
	for _, e := range allEntities(back.level()) {
		if e.Blueprint == "life_support_unit" && components.BuiltBy(e) == name && unusableAboard(back, e) {
			t.Error("what they built is not theirs any more")
		}
	}
	if bx, by, bz := back.hull().Center(); bx != cx || by != cy || bz != cz {
		t.Errorf("her middle is at %d,%d,%d, was %d,%d,%d", bx, by, bz, cx, cy, cz)
	}
}

// With everyone awake dead and only sleepers in the wreck the run ends, and
// the last screen says who sleeps there.
func TestLostWithEveryoneEndsTheRun(t *testing.T) {
	wm, sh := apartScene(t, 0)
	for _, e := range slices.Clone(sh.colonists()) {
		sh.level().RemoveEntity(e)
	}
	asleep, title := sh.sleepersLeft(), sh.title()
	loseHer(t, wm, sh)
	if !wm.Campaign.Lost || wm.end == nil || len(wm.notices) != 0 {
		t.Fatalf("over %v, screen %v, %d notices", wm.Campaign.Lost, wm.end != nil, len(wm.notices))
	}
	if d := wm.end.detail; !strings.Contains(d, strconv.Itoa(asleep)) || !strings.Contains(d, title) {
		t.Errorf("the last screen: %q", d)
	}
}

// Nobody is woken into a start room without air while somebody up can patch
// it; with nobody up they still can be.
func TestWakingNeedsAirInTheStartRoom(t *testing.T) {
	useContentTables(t)
	wm, sh := fightScene(t, 12, "scout", 0)
	wm.Campaign.Encounter = nil
	shipTicks(wm, 20)
	var pod *ecs.Entity
	for _, p := range sh.pods() {
		if wm.wakeReason(p) == "" {
			pod = p
			break
		}
	}
	if pod == nil {
		t.Fatal("nobody to wake")
	}
	x, y, _ := ship.HullCenter()
	for dy := -6; dy <= 6; dy++ {
		for dx := -6; dx <= 6; dx++ {
			sh.level().Air.SetNone(x+dx, y+dy, ship.HullDeck, true)
		}
	}
	at := placeOf(pod)
	sh.level().Air.SetNone(at[0], at[1], at[2], false)
	if got := wm.wakeReason(pod); got != noAirStart {
		t.Errorf("woken into vacuum: %q", got)
	}
	nobodyAwake(sh)
	if got := wm.wakeReason(pod); got != "" {
		t.Errorf("with nobody up: %q", got)
	}
}

// Set LP_HOLD=2,4,6,12 to print how often a crew of so many awake saves a
// ship beaten by a warship: LP_VESSEL what beats her (military), LP_METAL=0
// with none aboard, LP_FROM and LP_TO the seeds, LP_CLEAR with the rubble
// out of the doorways.
func TestHoldTable(t *testing.T) {
	if os.Getenv("LP_HOLD") == "" {
		t.Skip("a measurement: LP_HOLD=2,6,12")
	}
	num := func(k string, or int) int {
		if n, err := strconv.Atoi(os.Getenv(k)); err == nil {
			return n
		}
		return or
	}
	vessel := os.Getenv("LP_VESSEL")
	if vessel == "" {
		vessel = "military"
	}
	saveInTempDir(t)
	for _, w := range strings.Split(os.Getenv("LP_HOLD"), ",") {
		awake, _ := strconv.Atoi(w)
		saved, met := 0, 0
		var ticks []int
		for seed := int64(num("LP_FROM", 12)); seed < int64(num("LP_TO", 24)); seed++ {
			wm, sh := fightScene(t, seed, vessel, max(awake-6, 0))
			if wm.Campaign.FleetByID("fl777") == nil {
				continue
			}
			people := sh.colonists()
			for len(people) > awake {
				sh.level().RemoveEntity(people[len(people)-1])
				people = people[:len(people)-1]
			}
			if os.Getenv("LP_CLEAR") != "" {
				clearDoorways(sh)
			}
			if num("LP_METAL", 1) == 0 {
				takeMetal(sh)
			}
			mustFight(t, wm)
			for i := 0; i < 30000 && wm.Campaign.Fight.On(); i++ {
				shipTicks(wm, 1)
			}
			if wm.Campaign.Fight.Ended != campaign.FightBeaten {
				continue
			}
			met++
			wm.notices = nil
			up, down := len(sh.colonists()), 0
			for _, e := range sh.colonists() {
				if workerai.IsDown(e) {
					down++
				}
			}
			n, podless := 0, 0
			for ; n <= fightCfg().ApartTicks && sh.rec.Apart > 0; n++ {
				if sh.rec.Apart == 1 {
					podless = 0
					for _, e := range sh.people() {
						if !e.HasComponent(rlcomponents.Dead) {
							podless++
						}
					}
				}
				shipTicks(wm, 1)
			}
			if sh.rec.Lost {
				t.Logf("seed %d: LOST, %d up and %d down as it began, %d not in a pod at the end", seed, up, down, podless)
				continue
			}
			saved++
			ticks = append(ticks, n)
		}
		slices.Sort(ticks)
		t.Logf("%s, %d awake, metal %d: saved %d of %d, after %v", vessel, awake, num("LP_METAL", 1), saved, met, ticks)
	}
}

// The popup says that the run hangs on her while nobody is off her.
func TestToldWhenTheRunHangsOnHer(t *testing.T) {
	wm, sh := apartScene(t, 0)
	said := func() bool { return strings.Contains(strings.Join(wm.apartLines(sh), " "), "expedition is over") }
	if !said() {
		t.Error("not told with everyone aboard")
	}
	if err := wm.BeamDown(sh.colonists()[0]); err != nil {
		t.Fatal(err)
	}
	if said() {
		t.Error("told with somebody on the world below")
	}
}

// With the way to the metal shut to whoever was put to holding her, another
// is tried.
func TestAnotherIsTriedAtHoldingHer(t *testing.T) {
	wm, sh := apartScene(t, 0)
	first := sh.holdCalled
	for i := 0; i < holdPatience+60 && sh.holdCalled == first; i++ {
		sh.repairTask().InProgress = true
		sh.holdSeen = "" // got nowhere
		sh.holdStuck(sh.repairTask())
		sh.holdSince = sh.rec.Apart + holdPatience
		wm.holdHer(sh)
	}
	if sh.holdCalled == nil || sh.holdCalled == first {
		t.Error("nobody else was tried")
	}
}
