package game

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Hull breach stage 1 (docs/brainstorm/hull_breach_plan.md): the Patch
// order, the suit rack and its suits, suiting up for vacuum work.

// breachRun is a new human run of vessel, the opening on, its engine room
// breached at n corners (whatever the seed rolled is cleared first), and
// one person awake aboard as a Labourer, out of their enviro gear (which
// resists vacuum and so needs no suit) so the suit rule is what is tried.
func breachRun(t *testing.T, vessel string, n int) (*campaign.Campaign, *WorldManager, *MainState, *ecs.Entity) {
	t.Helper()
	useRealCosts(t)
	openingOn(t)
	c, wm := newSetupRun(t, 21, expedition.Picks{Vessel: vessel, Crew: "standard"})
	lvl := soleShip(wm).level()
	for _, at := range soleShip(wm).breaches() {
		lvl.ClearMiddle(at[0], at[1], at[2])
	}
	breach(lvl, nil, soleShip(wm).hull().EngineRoom(), n)
	if got := len(soleShip(wm).breaches()); got != n {
		t.Fatalf("%d breach tiles, want %d", got, n)
	}
	ms, err := wm.EnterShip()
	if err != nil {
		t.Fatal(err)
	}
	wakeCrew(t, wm, 1)
	e := soleShip(wm).colonists()[0]
	workerai.SetJob(e, "labourer")
	stripVacuumGear(e)
	return c, wm, ms, e
}

// rackSuits counts the suits on the ship's racks.
func rackSuits(wm *WorldManager) int {
	n := 0
	for _, e := range soleShip(wm).level().Entities {
		if e != nil && e.Blueprint == suitRackBlueprint {
			n += e.GetComponent(components.Storage).(*components.StorageComponent).OwnCount(workerai.SuitBlueprint)
		}
	}
	return n
}

// orderAllPatches orders a Patch on every breach aboard.
func orderAllPatches(t *testing.T, wm *WorldManager, ms *MainState) {
	t.Helper()
	for _, at := range soleShip(wm).breaches() {
		if !orderPatch(ms.MainSettlement, ms.level, at[0], at[1], at[2], runShip(wm.Campaign)) {
			t.Fatalf("no Patch ordered at %v", at)
		}
	}
	if !soleShip(wm).breachesPatchOrdered() {
		t.Fatal("a breach without its Patch")
	}
}

// Every vessel starts with a suit rack holding its suits (decision 4: more
// on a military or exploration ship), and a new run's breach is patched on
// day one: the Labourer suits up at the rack, patches each tile for its
// metal and hangs the suit back. The patched tile is floor again.
func TestBreachPatchedDayOneEveryVessel(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		t.Run(v.ID, func(t *testing.T) {
			_, wm, ms, e := breachRun(t, v.ID, 2)
			want := v.Stowed[suitRackBlueprint][workerai.SuitBlueprint]
			if want < 1 || rackSuits(wm) != want {
				t.Fatalf("%d suits on the rack, want %d (at least one)", rackSuits(wm), want)
			}
			metal := holdCount(wm, "metal")
			orderAllPatches(t, wm, ms)
			tick := tickClock(t)
			suited := false
			for i := 0; i < 20000 && (len(soleShip(wm).breaches()) > 0 || components.WornSuit(e) != nil); i++ {
				tick()
				wm.TickBackground(nil)
				if components.WornSuit(e) != nil {
					suited = true
					if rackSuits(wm) != want-1 {
						t.Fatalf("suited with %d suits left on the rack, want %d", rackSuits(wm), want-1)
					}
				}
			}
			if len(soleShip(wm).breaches()) > 0 {
				t.Fatalf("%d breach tiles left", len(soleShip(wm).breaches()))
			}
			if !suited {
				t.Fatal("patched without suiting up")
			}
			if components.WornSuit(e) != nil || rackSuits(wm) != want {
				t.Fatalf("the suit was not hung back: worn %v, %d on the rack", components.WornSuit(e) != nil, rackSuits(wm))
			}
			if got := holdCount(wm, "metal"); got > metal-4 {
				t.Fatalf("hold metal %d after two patches from %d", got, metal)
			}
			r := soleShip(wm).hull().EngineRoom()
			for _, c := range roomCorners(r) {
				tl := soleShip(wm).level().GetTilePtr(c[0], c[1], ship.HullDeck)
				if world.IsSpaceTile(tl) || tl.IsSolid() && soleShip(wm).level().GetEntityAt(c[0], c[1], ship.HullDeck) == nil {
					t.Fatalf("corner %v is not floor after the patch", c)
				}
			}
		})
	}
}

// PatchBreach: floor where it was floor; a wall where the breach was the
// hull's edge (beside open space).
func TestPatchBreachFloorOrWall(t *testing.T) {
	lvl := world.NewLevel(8, 8, 1)
	for y := 0; y < 8; y++ {
		for x := 1; x < 8; x++ {
			lvl.SetFloor(x, y, 0, "hull_floor", 0)
		}
	}
	lvl.SetMiddle(4, 4, 0, workerai.BreachTile, 0)
	lvl.SetMiddle(1, 4, 0, workerai.BreachTile, 0) // beside column 0: nothing to stand on
	workerai.PatchBreach(lvl, 4, 4, 0)
	workerai.PatchBreach(lvl, 1, 4, 0)
	if mid := lvl.GetTilePtr(4, 4, 0).Middle; !mid.IsEmpty() {
		t.Fatalf("inside the hull the patch left %s", world.TileDefinitions[mid.Type].Name)
	}
	if mid := lvl.GetTilePtr(1, 4, 0).Middle; mid.IsEmpty() || world.TileDefinitions[mid.Type].Name != "hull_wall" {
		t.Fatal("at the hull's edge the patch is not a wall")
	}
	if workerai.IsBreach(lvl, 4, 4, 0) || workerai.IsBreach(lvl, 1, 4, 0) {
		t.Fatal("still a breach")
	}
}

// Nobody unsuited takes vacuum work, and the order says why it waits: no
// Labourer, no suit on the racks, no rack and no suit.
func TestPatchWaitsAndSaysWhy(t *testing.T) {
	_, wm, ms, e := breachRun(t, "colony", 1)
	lvl := soleShip(wm).level()
	owner := soleShip(wm).name()
	orderAllPatches(t, wm, ms)
	at := soleShip(wm).breaches()[0]
	task := ms.MainSettlement.Tasks.GetTasks()[len(ms.MainSettlement.Tasks.GetTasks())-1]
	if !isPatchTask(task) {
		t.Fatal("the last order is not the Patch")
	}

	workerai.SetJob(e, "farmer")
	if why := vacuumTaskWaiting(lvl, owner, task); !strings.Contains(why, "Labourer") {
		t.Fatalf("no Labourer: %q", why)
	}
	workerai.SetJob(e, "labourer")
	holdWorkHour(t, e) // on shift: the hover also names off-shift hours
	if why := vacuumTaskWaiting(lvl, owner, task); why != "" {
		t.Fatalf("a Labourer and a free suit: %q", why)
	}
	if ms.taskWaitingAt(at[0], at[1], at[2]) != "" {
		t.Fatal("the hover says it waits")
	}

	// The rack emptied: nobody takes it, and it says so.
	var rack *ecs.Entity
	for _, r := range lvl.Entities {
		if r != nil && r.Blueprint == suitRackBlueprint {
			rack = r
		}
	}
	sc := rack.GetComponent(components.Storage).(*components.StorageComponent)
	sc.Items = nil
	if why := vacuumTaskWaiting(lvl, owner, task); why != "no suit on the racks" {
		t.Fatalf("an empty rack: %q", why)
	}
	tick := tickClock(t)
	for i := 0; i < 600; i++ {
		tick()
		wm.TickBackground(nil)
		if components.WornSuit(e) != nil || len(soleShip(wm).breaches()) == 0 {
			t.Fatal("worked in vacuum with no suit")
		}
	}
	lvl.RemoveEntity(rack)
	if why := vacuumTaskWaiting(lvl, owner, task); !strings.Contains(why, "no suit rack") {
		t.Fatalf("no rack: %q", why)
	}
}

// The number of suits limits how many work in vacuum at once: two
// Labourers, two breach tiles, one suit.
func TestSuitsLimitVacuumWork(t *testing.T) {
	_, wm, ms, _ := breachRun(t, "colony", 2)
	wakeCrew(t, wm, 1)
	for _, p := range soleShip(wm).colonists() {
		workerai.SetJob(p, "labourer")
		stripVacuumGear(p)
	}
	for _, r := range soleShip(wm).level().Entities {
		if r != nil && r.Blueprint == suitRackBlueprint {
			sc := r.GetComponent(components.Storage).(*components.StorageComponent)
			sc.Items = sc.Items[:1]
		}
	}
	orderAllPatches(t, wm, ms)
	tick := tickClock(t)
	for i := 0; i < 20000 && len(soleShip(wm).breaches()) > 0; i++ {
		tick()
		wm.TickBackground(nil)
		if n := workerai.SuitsWorn(soleShip(wm).level(), soleShip(wm).name()); n > 1 {
			t.Fatalf("%d suited with one suit", n)
		}
	}
	if len(soleShip(wm).breaches()) > 0 {
		t.Fatal("the breaches were not patched one after the other")
	}
}

// Someone in the whole enviro outfit (decision 7; the enviro outfit's
// decision 3: the full set) takes vacuum work as they are, with no suit
// from the rack.
func TestEnviroWearerNeedsNoSuit(t *testing.T) {
	_, wm, ms, e := breachRun(t, "colony", 1)
	for _, bp := range []string{"enviro_helmet", "enviro_suit", "enviro_legs", "enviro_boots"} {
		piece, err := factory.Create(bp, 0, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Equip(piece)
	}
	if !workerai.VacuumReady(e) {
		t.Fatal("enviro gear is not ready for vacuum work")
	}
	before := rackSuits(wm)
	orderAllPatches(t, wm, ms)
	tick := tickClock(t)
	for i := 0; i < 20000 && len(soleShip(wm).breaches()) > 0; i++ {
		tick()
		wm.TickBackground(nil)
		if components.WornSuit(e) != nil {
			t.Fatal("suited up in enviro gear")
		}
	}
	if len(soleShip(wm).breaches()) > 0 || rackSuits(wm) != before {
		t.Fatalf("breaches %d, rack %d of %d", len(soleShip(wm).breaches()), rackSuits(wm), before)
	}
}

// A worn suit: vacuum_resist, slower work, less to carry, drawn as its
// outfit; taken off it is an item again, and a death drops it.
func TestWornSuit(t *testing.T) {
	_, wm, _, e := breachRun(t, "colony", 1)
	item, err := factory.Create(workerai.SuitBlueprint, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	carry := workerai.CarryCapacity(e)
	if workerai.VacuumReady(e) {
		t.Fatal("ready for vacuum work unsuited")
	}
	if !workerai.PutOnSuit(e, item) || !workerai.VacuumReady(e) || !workerai.ResistsVacuum(e) {
		t.Fatal("the suit gives no vacuum_resist")
	}
	ws := components.WornSuit(e)
	if ws.WorkMult <= 0 || ws.WorkMult >= 1 || ws.CarryMult <= 0 || ws.CarryMult >= 1 {
		t.Fatalf("suit numbers %+v", ws)
	}
	if got := workerai.CarryCapacity(e); got >= carry {
		t.Fatalf("carries %d suited, %d without", got, carry)
	}
	if ea := e.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent); ea.Layers {
		if look, ok := ea.ResolveLook(e); ok && (look.Head != "space_suit" || look.Torso != "space_suit" || look.Feet != "space_suit") {
			t.Fatalf("suited look %+v", look)
		}
	}
	// Saved and rebuilt, the suit is still worn.
	re := world.RebuildEntity(roundTrip(t, world.EntityToSaveEntity(e)))
	if rs := components.WornSuit(re); rs == nil || rs.Blueprint != workerai.SuitBlueprint || !workerai.VacuumReady(re) {
		t.Fatalf("after a save the suit is %+v", rs)
	}
	// A death drops it with everything else.
	if n := dropCarried(soleShip(wm).level(), e); n == 0 || components.WornSuit(e) != nil {
		t.Fatalf("dropped %d, still suited %v", n, components.WornSuit(e) != nil)
	}
}

// roundTrip is se through JSON, as a save writes and reads it.
func roundTrip(t *testing.T, se *world.SaveEntity) *world.SaveEntity {
	t.Helper()
	b, err := json.Marshal(se)
	if err != nil {
		t.Fatal(err)
	}
	var out world.SaveEntity
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return &out
}

// The tutorial's breach brings its own metal (Campaign.PatchKits: day length
// plan, after the owner's review): its Patch starts with its cost delivered
// and, done, leaves the 2 metal packed in the hold for the land_cargo step
// and the last step's locker. The next Patch, with no kit left, takes the
// hold's.
func TestPatchKitLeavesThePackedMetal(t *testing.T) {
	_, wm, ms, e := breachRun(t, expedition.Get().Vessels[0].ID, 1)
	hold := storage.ShipProvider{Level: soleShip(wm).level()}
	owners := []string{soleShip(wm).name()}
	storage.Deduct(hold, owners, map[string]int{"metal": holdCount(wm, "metal") - 2})
	if got := holdCount(wm, "metal"); got != 2 {
		t.Fatalf("hold metal %d, want the 2 packed", got)
	}
	runShip(wm.Campaign).PatchKits = 1
	orderAllPatches(t, wm, ms)
	if runShip(wm.Campaign).PatchKits != 0 {
		t.Fatalf("%d patch kits left after the order, want 0", runShip(wm.Campaign).PatchKits)
	}
	tick := tickClock(t)
	for i := 0; i < 20000 && (len(soleShip(wm).breaches()) > 0 || components.WornSuit(e) != nil); i++ {
		tick()
		wm.TickBackground(nil)
	}
	if len(soleShip(wm).breaches()) > 0 {
		t.Fatal("the breach was not patched")
	}
	if got := holdCount(wm, "metal"); got != 2 {
		t.Errorf("hold metal %d after the Patch, want the 2 packed", got)
	}
	for _, it := range bagOf(e).Bag {
		if it.Blueprint == "metal" {
			t.Errorf("the Labourer carries %d metal", carriedUnits(it))
		}
	}

	// No kit left: a second breach's Patch is paid from the hold.
	breach(soleShip(wm).level(), nil, soleShip(wm).hull().EngineRoom(), 1)
	orderAllPatches(t, wm, ms)
	for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
		if br, ok := tk.Data.(task_requests.BuildRequest); ok && isPatchTask(tk) && !tk.Completed && br.Delivered["metal"] != 0 {
			t.Errorf("a Patch with no kit starts with %d metal delivered", br.Delivered["metal"])
		}
	}
}
