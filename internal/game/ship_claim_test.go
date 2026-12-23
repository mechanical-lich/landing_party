package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Claiming a ship (getting_a_ship_plan.md, stage 1): on a boarded ship's
// deck, the player's people take its helm when they outnumber its crew able
// to fight, and the ship is the player's.

// claimDeckScene boards the greys' ship of interceptTrip (three crew aboard)
// with a party of n beamed aboard, the saves in a folder of the test's own. It returns the deck's location,
// its level's state, the party and the helm.
func claimDeckScene(t *testing.T, n int) (*campaign.Campaign, *WorldManager, *campaign.Location, *MainState, []*ecs.Entity, *ecs.Entity) {
	t.Helper()
	c, wm, loc, ms, party, helm := gantryScene(t, n)
	at := ms.level.Regions["boarding_ship"][0]
	for _, e := range party { // through the airlock already
		x, y, z := freeLandingTile(ms.level, at[0]-4, at[1], at[2])
		ms.level.PlaceEntity(x, y, z, e)
	}
	return c, wm, loc, ms, party, helm
}

// gantryScene is claimDeckScene with the party where it lands: on the
// gantry outside the ship's airlock.
func gantryScene(t *testing.T, n int) (*campaign.Campaign, *WorldManager, *campaign.Location, *MainState, []*ecs.Entity, *ecs.Entity) {
	t.Helper()
	saveInTempDir(t)
	c, wm, to := interceptTrip(t, 12, 0)
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	ms, err := wm.AnswerEncounter(campaign.AnswerBoard)
	if err != nil || ms == nil {
		t.Fatalf("board: %v", err)
	}
	loc := c.Locations[soleShip(wm).orbitID]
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
	helms := helmsOn(ms.level)
	if len(helms) != 1 {
		t.Fatalf("%d helms aboard the boarded deck, want 1", len(helms))
	}
	return c, wm, loc, ms, party, helms[0]
}

// saveInTempDir runs the test in a folder of its own, so its saves go
// there, with the game's data and assets reached from it as from the
// package's folder.
func saveInTempDir(t *testing.T) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, d := range []string{"data", "assets"} {
		if err := os.Symlink(filepath.Join(wd, d), filepath.Join(dir, d)); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
}

func downed(e *ecs.Entity) {
	if w := components.WoundsOf(e); w != nil {
		w.Down = true
		return
	}
	e.AddComponent(&components.WoundsComponent{Down: true})
}

// The claim needs the player's people able to fight aboard to outnumber
// the crew able to fight there; the downed and those asleep in a bed count
// on neither side (decision 11).
func TestClaimNeedsToOutnumberTheCrew(t *testing.T) {
	c, wm, loc, ms, party, _ := claimDeckScene(t, 3)
	crew := presenceBodies(ms.level, "fp777")
	if len(crew) != 3 {
		t.Fatalf("%d crew aboard", len(crew))
	}
	if ours, theirs := claimOdds(c, loc, ms); ours != 3 || theirs != 3 {
		t.Fatalf("odds %d to %d, want 3 to 3", ours, theirs)
	}
	if why := wm.claimWhy(loc, ms); why == "" {
		t.Fatal("three against three: claimed")
	}
	downed(crew[0])
	if why := wm.claimWhy(loc, ms); why != "" {
		t.Fatalf("three against two (one downed): %s", why)
	}
	downed(party[0])
	if ours, theirs := claimOdds(c, loc, ms); ours != 2 || theirs != 2 || wm.claimWhy(loc, ms) == "" {
		t.Fatalf("two against two, one downed on each side: %d to %d, %q", ours, theirs, wm.claimWhy(loc, ms))
	}
	// One of ours asleep in a bed does not count either.
	wc := party[1].GetComponent(components.Worker).(*components.WorkerComponent)
	wc.CurrentTask = sleepingTask()
	if ours, _ := claimOdds(c, loc, ms); ours != 1 {
		t.Errorf("%d of ours able to fight with one asleep", ours)
	}
	// A helm reached while outnumbered: not the player's, and said why.
	if msg := wm.takeHelm(ms.level, party[2], 0, 0, 0); msg == "" || len(wm.claims) != 0 {
		t.Errorf("a claim while outnumbered: %q, %v", msg, wm.claims)
	}
	wm.settleClaims(ms)
	if s := c.ShipByID(loc.ID); s.Owner == campaign.OwnerPlayer || len(wm.ships) != 1 {
		t.Error("the ship is the player's while outnumbered")
	}
}

// sleepingTask is a worker's rest in a bed.
func sleepingTask() *task.Task {
	return &task.Task{Action: task_requests.SleepAction, Data: &task_requests.SleepRequest{OnBed: true}}
}

// A ship with none of its crew left needs only someone at its helm; a ship
// with no helm aboard cannot be claimed.
func TestClaimCrewlessNeedsOnlyTheHelm(t *testing.T) {
	c, wm, loc, ms, _, helm := claimDeckScene(t, 1)
	for _, e := range presenceBodies(ms.level, "fp777") {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	wm.stepBoardings()
	if s := c.ShipByID(loc.ID); s == nil || s.Owner != campaign.OwnerNone {
		t.Fatalf("not taken: %+v", s)
	}
	if why := wm.claimWhy(loc, ms); why != "" {
		t.Fatalf("a crewless ship with one of ours aboard: %s", why)
	}
	ms.level.RemoveEntity(helm)
	if why := wm.claimWhy(loc, ms); why != "there is no helm aboard" {
		t.Errorf("no helm aboard: %q", why)
	}
	// A hull whose helm is gone may have one built: the helm alone of
	// what is built only aboard a ship.
	if !ms.shipOnlyHere(helmBlueprint) || ms.shipOnlyHere("captains_chair") {
		t.Errorf("on a deck not the player's: helm %v, captain's chair %v", ms.shipOnlyHere(helmBlueprint), ms.shipOnlyHere("captains_chair"))
	}
	if _, ok := helmMenu(ms.doctrineSettlement()); !ok {
		t.Error("no build menu category for the helm")
	}
}

// Every boarded deck's helm stands in its command room: the keel's bridge,
// the saucer's cockpit.
func TestBoardedDeckHasAHelmOnItsBridge(t *testing.T) {
	_, _, _, ms, _, helm := claimDeckScene(t, 1)
	x, y, z, _ := entityXYZ(helm)
	if r := ms.level.RoomAt(x, y, z); r != "Bridge" && r != "Cockpit" {
		t.Errorf("the helm stands in %q at %d,%d,%d", r, x, y, z)
	}
}

// Ordered to the helm, one of the party walks there and takes it: the ship
// is the player's, the same entry and the same level, its faction's ship no
// more. The party is its crew and its hold the loot aboard; it is a second
// ship of the player's for every reader the one-list piece checks, before
// and after a load, and the level is not rebuilt.
func TestClaimedShipIsThePlayers(t *testing.T) {
	c, wm, loc, ms, party, helm := claimDeckScene(t, 4)
	setHour(wm, 10)
	// Two of the crew dead and the third down: none able to fight, so the
	// walk to the helm is not a fight.
	crew := presenceBodies(ms.level, "fp777")
	crew[0].AddComponent(&rlcomponents.DeadComponent{})
	crew[1].AddComponent(&rlcomponents.DeadComponent{})
	downed(crew[2])
	// Fixtures aboard: one of a kind the crew use, one particular to the
	// greys, by the helm (on the deck: the player's own hull's middle is off
	// a boarding level's 64 by 48).
	cx, cy, cz, _ := entityXYZ(helm)
	lab := placeEntity(t, ms, "research_lab", cx-2, cy-2, cz)
	armory := placeEntity(t, ms, "grey_armory", cx+2, cy-2, cz)
	before := len(c.FactionShips())
	hp, _ := entityPos(helm)
	if why := ms.orderHelm(hp.GetX(), hp.GetY(), hp.GetZ()); why != "" {
		t.Fatalf("order: %s", why)
	}
	if why := ms.orderHelm(hp.GetX(), hp.GetY(), hp.GetZ()); why == "" {
		t.Error("ordered twice")
	}
	id, to := loc.ID, runShip(c).LocationID
	for tick := 0; tick < 3000 && len(wm.ships) == 1; tick++ {
		fspath.ResetFrameCounter()
		ms.stepWorld()
		ms.advanceClock()
		wm.settleClaims(ms)
	}
	if len(wm.ships) != 2 {
		for _, e := range party {
			wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
			pc, _ := entityPos(e)
			var act any
			if wc.CurrentTask != nil {
				act = wc.CurrentTask.Action
			}
			l := components.LifeOf(e)
			t.Logf("party at %d,%d,%d task %v state %v life %+v", pc.GetX(), pc.GetY(), pc.GetZ(), act, e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).State, l != nil)
		}
		for _, q := range ms.MainSettlement.Tasks.GetTasks() {
			t.Logf("queued %v at %d,%d done %v inprog %v", q.Action, q.X, q.Y, q.Completed, q.InProgress)
		}
		t.Logf("helm at %d,%d,%d settlement %s colony %s", hp.GetX(), hp.GetY(), hp.GetZ(), ms.MainSettlement.Name, ms.colonyName())
		t.Fatal("nobody took the helm in 3,000 ticks")
	}
	s := c.ShipByID(id)
	sh := wm.shipByID(id)
	// Its deck enlarged (decision 16): a state of its own, on a level of the
	// standard size.
	if s == nil || sh == nil || s.Owner != campaign.OwnerPlayer || s.Fleet != nil || s.LocationID != to || sh.ms == ms || sh.level().GetWidth() != ship.LevelWidth || sh.title() == "" {
		t.Fatalf("the claimed ship: %+v", s)
	}
	if c.Locations[id] != nil || wm.loaded[id] != nil || len(c.FactionShips()) != before-1 || c.FleetByPresence("fp777") != nil {
		t.Error("the deck or the faction's ship is still there")
	}
	if eventsOf(c, "faction_ship_claimed") != 1 {
		t.Error("no faction_ship_claimed event")
	}
	if wm.viewedShip() != sh {
		t.Error("claimed under the player, the ship is not the one in view")
	}
	if n := len(sh.colonists()); n != len(party) {
		t.Errorf("%d aboard as its crew, the party was %d", n, len(party))
	}
	loot := storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, "metal_ore")
	if loot < 25 {
		t.Errorf("the claimed ship's hold has %d metal ore, want the ship's 25", loot)
	}
	at := func(e *ecs.Entity) (int, int, int) { x, y, z, _ := entityXYZ(e); return x, y, z }
	if x, y, z := at(lab); wm.unusableWork(sh.level(), x, y, z) {
		t.Error("the crew do no work at a research lab aboard")
	}
	if x, y, z := at(armory); !wm.unusableWork(sh.level(), x, y, z) {
		t.Error("the crew work at the greys' armory")
	}
	other := wm.ships[0]
	if other.orbitID != to || sh.orbitID != to {
		t.Errorf("orbits after the claim: %q and %q, want %s", other.orbitID, sh.orbitID, to)
	}
	check := func(wm *WorldManager, when string) {
		t.Helper()
		lc := wm.Campaign
		if len(wm.ships) != 2 || !wm.manyShips() || len(wm.shipsWith(wm.ships[0])) != 1 {
			t.Errorf("%s: the game holds %d ships", when, len(wm.ships))
		}
		if len(lc.ShipsOf(campaign.OwnerPlayer)) != 2 || !lc.ShipAt(campaign.OwnerPlayer, to) {
			t.Errorf("%s: the campaign's ships of the player's", when)
		}
		ps, ok := vmPlayerShips(wm).([]any)
		if !ok || len(ps) != 2 {
			t.Errorf("%s: the vmtest's ships %v", when, vmPlayerShips(wm))
		}
		d := NewDashboardState(lc, wm)
		d.selectTabByID("ships")
		if sp, ok := d.tabs[d.active].panel.(*shipsPanel); !ok || len(sp.ids) != 2 || sp.ids[1] != id {
			t.Errorf("%s: the Ships tab lists %v", when, sp.ids)
		}
		claimed := wm.shipByID(id)
		if claimed == nil || claimed.hull().ID != "saucer" || len(claimed.colonists()) != len(party) {
			t.Fatalf("%s: the claimed ship in the game: %+v hull %s, %d aboard", when, claimed, claimed.hull().ID, len(claimed.colonists()))
		}
		hx, hy, hz := claimed.hull().Center()
		if p := claimed.level().Regions["boarding_ship"]; len(p) == 0 || p[0] != [3]int{hx, hy, hz} {
			t.Errorf("%s: its middle at %d,%d,%d", when, hx, hy, hz)
		}
		// A rival's hull flies under its own drive (decision 22).
		if claimed.rec.NeedsDrive || ftlRefuses(claimed, campaign.ModeFTL) != "" {
			t.Errorf("%s: the claimed rival is refused FTL: %q", when, ftlRefuses(claimed, campaign.ModeFTL))
		}
	}
	check(wm, "in play")
	loaded := reloadCampaign(t, wm)
	check(loaded, "after a load")
	if loaded.Campaign.Locations[id] != nil {
		t.Error("a deck location after a load")
	}
}

// A Take the helm order waiting when the game is saved is there after a
// load: it is the deck's settlement's task.
func TestClaimOrderSavedWithTheDeck(t *testing.T) {
	_, wm, loc, ms, _, helm := claimDeckScene(t, 1)
	hp, _ := entityPos(helm)
	if why := ms.orderHelm(hp.GetX(), hp.GetY(), hp.GetZ()); why != "" {
		t.Fatalf("order: %s", why)
	}
	loaded := reloadCampaign(t, wm)
	if err := loaded.Travel(loc.ID); err != nil {
		t.Fatal(err)
	}
	back := loaded.loaded[loc.ID]
	if back == nil || back.MainSettlement == nil {
		t.Fatal("the deck after a load")
	}
	for _, q := range back.MainSettlement.Tasks.GetTasks() {
		if q.Action == task_requests.HelmAction {
			if r, ok := q.Data.(task_requests.HelmRequest); ok && r.X == hp.GetX() && r.Y == hp.GetY() {
				return
			}
		}
	}
	t.Error("the order to take the helm was lost in the save")
}

// Every kind in data/hulls.json's claimed_usable is a blueprint.
func TestClaimedUsableKindsExist(t *testing.T) {
	for _, bp := range []string{"bed", "storage_locker", "research_lab", "helm", "airlock"} {
		if !ship.UsableAboardClaimed(bp) {
			t.Errorf("%s is not usable aboard a claimed ship", bp)
		}
	}
	f, err := os.ReadFile(ship.HullsPath)
	if err != nil {
		t.Fatal(err)
	}
	var hf ship.HullsFile
	if err := json.Unmarshal(f, &hf); err != nil {
		t.Fatal(err)
	}
	for _, bp := range hf.ClaimedUsable {
		e, err := factory.Create(bp, 0, 0, 0)
		if err != nil || e == nil {
			t.Errorf("claimed_usable %q: no blueprint (%v)", bp, err)
		}
	}
}

// A save drops the level file of a ship no longer in the list (a boarded
// ship wiped for good) and keeps every other.
func TestSaveDropsGoneShipFiles(t *testing.T) {
	dir := t.TempDir()
	c := &campaign.Campaign{Ships: []*campaign.Ship{{ID: "ship1"}, {ID: "fl3", Deck: true}}}
	for _, n := range []string{"ship_ship1.json.gz", "ship_fl3.json.gz", "ship_fl9.json.gz", "loc_sys_2.json.gz", "campaign.json.gz"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dropGoneShipFiles(c, dir)
	for n, want := range map[string]bool{"ship_ship1.json.gz": true, "ship_fl3.json.gz": true, "ship_fl9.json.gz": false, "loc_sys_2.json.gz": true, "campaign.json.gz": true} {
		if _, err := os.Stat(filepath.Join(dir, n)); (err == nil) != want {
			t.Errorf("%s kept %v, want %v", n, err == nil, want)
		}
	}
}

// A keel hull (a rival colony's ship) has its helm on its bridge too.
func TestBoardedKeelHullHasAHelmOnItsBridge(t *testing.T) {
	saveInTempDir(t)
	c, wm, to := interceptTrip(t, 12, 0)
	f := c.FleetByPresence("fp777")
	f.Presence.Faction, f.Presence.Doctrine = "mirror", campaign.RivalColonyDoctrine
	c.RefreshShipMake(f)
	if err := wm.Travel(to.ID); err != nil {
		t.Fatal(err)
	}
	ms, err := wm.AnswerEncounter(campaign.AnswerBoard)
	if err != nil || ms == nil {
		t.Fatalf("board: %v", err)
	}
	helms := helmsOn(ms.level)
	if len(helms) != 1 {
		t.Fatalf("%d helms aboard (%s)", len(helms), c.ShipByID(f.ID).Make)
	}
	x, y, z, _ := entityXYZ(helms[0])
	if r := ms.level.RoomAt(x, y, z); r != "Bridge" {
		t.Errorf("the %s's helm stands in %q", c.ShipByID(f.ID).Make, r)
	}
}

// A claimed ship's deck is the standard size (decision 16): the boarding
// level's contents moved by one offset, every tile and entity where it was
// against the rest, its rooms and its middle with them, its helm reachable
// from its crew, and its crew's orders moved with them.
func TestClaimedDeckIsTheStandardSize(t *testing.T) {
	c, wm, loc, ms, party, helm := claimDeckScene(t, 2)
	for _, e := range presenceBodies(ms.level, "fp777") {
		e.AddComponent(&rlcomponents.DeadComponent{})
	}
	old := ms.level
	hx, hy, hz, _ := entityXYZ(helm)
	type spot struct {
		bp      string
		x, y, z int
	}
	snap := func(lv *world.Level, ox, oy, oz int) (map[string]int, []spot) {
		tiles := map[string]int{}
		for z := 0; z < lv.GetDepth(); z++ {
			for y := 0; y < lv.GetHeight(); y++ {
				for x := 0; x < lv.GetWidth(); x++ {
					if p := lv.GetTilePtr(x, y, z); !p.Floor.IsEmpty() || !p.Middle.IsEmpty() {
						tiles[tileKey(p)]++
					}
				}
			}
		}
		var at []spot
		for _, list := range [][]*ecs.Entity{lv.Entities, lv.StaticEntities} {
			for _, e := range list {
				if x, y, z, ok := entityXYZ(e); ok && x >= 0 && y >= 0 && x < lv.GetWidth() && y < lv.GetHeight() {
					at = append(at, spot{e.Blueprint, x - ox, y - oy, z - oz})
				}
			}
		}
		sort.Slice(at, func(i, j int) bool { return fmt.Sprint(at[i]) < fmt.Sprint(at[j]) })
		return tiles, at
	}
	tilesBefore, atBefore := snap(old, hx, hy, hz)
	rooms, mid := len(old.Rooms), old.Regions["boarding_ship"][0]
	st := ms.MainSettlement
	order := &task.Task{Action: task_requests.BuildAction, X: hx + 1, Y: hy, Z: hz,
		Data: task_requests.BuildRequest{Type: "work_light", X: hx + 1, Y: hy, Z: hz, Required: 5}}
	st.Tasks.AddTask(order)
	wm.claims = []string{loc.ID}
	wm.settleClaims(ms)
	sh := wm.shipByID(loc.ID)
	if sh == nil || c.ShipByID(loc.ID).Owner != campaign.OwnerPlayer {
		t.Fatal("not claimed")
	}
	lv := sh.level()
	if lv == old || lv.GetWidth() != ship.LevelWidth || lv.GetHeight() != ship.LevelHeight || lv.GetDepth() != ship.LevelDepth {
		t.Fatalf("the deck is %dx%dx%d", lv.GetWidth(), lv.GetHeight(), lv.GetDepth())
	}
	if ms.next != sh.ms || !ms.done {
		t.Error("claimed under the player, the game does not go on aboard the enlarged deck")
	}
	nx, ny, nz, _ := entityXYZ(helm)
	dx, dy := nx-hx, ny-hy
	tilesAfter, atAfter := snap(lv, nx, ny, nz)
	if fmt.Sprint(tilesBefore) != fmt.Sprint(tilesAfter) {
		t.Errorf("the tiles moved unlike:\n before %v\n after  %v", tilesBefore, tilesAfter)
	}
	if fmt.Sprint(atBefore) != fmt.Sprint(atAfter) {
		t.Errorf("the entities moved unlike:\n before %v\n after  %v", atBefore, atAfter)
	}
	if len(lv.Rooms) != rooms || lv.Regions["boarding_ship"][0] != [3]int{mid[0] + dx, mid[1] + dy, mid[2]} {
		t.Errorf("rooms %d (want %d), middle %v", len(lv.Rooms), rooms, lv.Regions["boarding_ship"])
	}
	if br := order.Data.(task_requests.BuildRequest); order.X != hx+1+dx || br.X != hx+1+dx || br.Y != hy+dy {
		t.Errorf("the order did not move with the deck: %d,%d", br.X, br.Y)
	}
	var starts []reachCell
	for _, e := range party {
		if x, y, z, ok := entityXYZ(e); ok {
			starts = append(starts, reachCell{x, y, z})
		}
	}
	reach := derelictReach(lv, starts, true, true)
	ok := false
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		ok = ok || reach[reachCell{nx + d[0], ny + d[1], nz}]
	}
	if !ok {
		t.Error("the helm is out of the crew's reach on the enlarged deck")
	}
	loaded := reloadCampaign(t, wm)
	if got := loaded.shipByID(loc.ID).level(); got.GetWidth() != ship.LevelWidth || len(helmsOn(got)) != 1 {
		t.Errorf("after a load the deck is %dx%d", got.GetWidth(), got.GetHeight())
	}
}
