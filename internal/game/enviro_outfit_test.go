package game

import (
	"math/rand"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The enviro outfit stowed (docs/brainstorm/enviro_outfit_plan.md): the
// suit locker, Suit up and Stow outfit, the full set.

// enviroPieces is the four pieces of the outfit, by blueprint.
var enviroPieces = []string{"enviro_helmet", "enviro_suit", "enviro_legs", "enviro_boots"}

// lockerEntity is the ship's one suit locker (fails with none or more).
func lockerEntity(t *testing.T, wm *WorldManager) *ecs.Entity {
	t.Helper()
	var found []*ecs.Entity
	for _, e := range soleShip(wm).level().Entities {
		if e != nil && e.Blueprint == workerai.EnviroLockerBlueprint {
			found = append(found, e)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d suit lockers aboard, want 1", len(found))
	}
	return found[0]
}

// lockerPieces counts the enviro pieces in the ship's suit locker.
func lockerPieces(t *testing.T, wm *WorldManager) int {
	t.Helper()
	return len(lockerEntity(t, wm).GetComponent(components.Storage).(*components.StorageComponent).Items)
}

// makeItem makes one item of bp.
func makeItem(t *testing.T, bp string) *ecs.Entity {
	t.Helper()
	e, err := factory.Create(bp, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// Every vessel starts with one suit locker beside its suit rack, owned by
// the ship, on floor in the rack's room. It takes the four enviro pieces,
// as many as are put in, and nothing else.
func TestSuitLockerEveryVessel(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		t.Run(v.ID, func(t *testing.T) {
			_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
			sh := soleShip(wm)
			locker := lockerEntity(t, wm)
			sc := locker.GetComponent(components.Storage).(*components.StorageComponent)
			if sc.OwnedBy != sh.name() || sh.enviroLocker() != sc {
				t.Fatalf("locker owned by %q, want the ship %q", sc.OwnedBy, sh.name())
			}
			lp, _ := entityPos(locker)
			rack, _ := sh.hull().SuitRackSpot()
			if dx, dy := lp.GetX()-rack[0], lp.GetY()-rack[1]; dx < -1 || dx > 1 || dy < -1 || dy > 1 || lp.GetZ() != rack[2] {
				t.Fatalf("locker at %d,%d, not beside the rack at %v", lp.GetX(), lp.GetY(), rack)
			}
			if r, ok := sh.hull().RoomOf(rack[0], rack[1]); ok && !r.In(lp.GetX(), lp.GetY()) {
				t.Fatalf("locker at %d,%d outside the rack's room", lp.GetX(), lp.GetY())
			}
			for _, bp := range []string{"space_suit", "radiation_head", "laser_pistol"} {
				if sc.Accepts(makeItem(t, bp)) {
					t.Fatalf("the locker takes %s", bp)
				}
			}
			for i := 0; i < 8; i++ {
				for _, bp := range enviroPieces {
					if !sc.AddItem(makeItem(t, bp)) {
						t.Fatalf("the locker refused %s number %d", bp, i+1)
					}
				}
			}
		})
	}
}

// Stow outfit walks to the locker and hangs up all four pieces, putting
// back on what Suit up had displaced; Suit up puts all four on again.
func TestSuitUpAndStowOutfit(t *testing.T) {
	_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: "colony", Crew: "standard"})
	ms, err := wm.EnterShip()
	if err != nil {
		t.Fatal(err)
	}
	wakeCrew(t, wm, 1)
	e := soleShip(wm).colonists()[0]
	inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	for _, slot := range []rlcomponents.ItemSlot{rlcomponents.HeadSlot, rlcomponents.TorsoSlot, rlcomponents.LegsSlot, rlcomponents.FeetSlot} {
		inv.Unequip(slot)
	}
	lockerSC := soleShip(wm).enviroLocker()
	for _, it := range append([]*ecs.Entity{}, inv.Bag...) {
		if workerai.IsEnviroPiece(it) {
			inv.RemoveItem(it)
			lockerSC.AddItem(it)
		}
	}
	hat := makeItem(t, "radiation_head")
	inv.Equip(hat)
	tick := tickClock(t)
	run := func(on bool) {
		t.Helper()
		ms.addOutfitTask(e, on)
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.CurrentTask == nil {
			t.Fatal("no outfit task given")
		}
		for i := 0; i < 3000 && wc.CurrentTask != nil && !wc.CurrentTask.Completed; i++ {
			tick()
			wm.TickBackground(nil)
		}
	}
	run(true)
	if got := workerai.WornEnviro(e); got != 4 || lockerPieces(t, wm) != 0 {
		t.Fatalf("suited up: %d worn, %d in the locker; want 4 and 0", got, lockerPieces(t, wm))
	}
	if !skills.FullSet(e, "vacuum_seal") {
		t.Fatal("four enviro pieces are not a full set")
	}
	inBag := false
	for _, it := range inv.Bag {
		inBag = inBag || it == hat
	}
	if !inBag {
		t.Fatal("the radiation helmet Suit up displaced is not in the bag")
	}
	run(false)
	if got := workerai.WornEnviro(e); got != 0 || lockerPieces(t, wm) != 4 {
		t.Fatalf("stowed: %d worn, %d in the locker; want 0 and 4", got, lockerPieces(t, wm))
	}
	if inv.Head != hat {
		t.Fatal("the radiation helmet did not go back on")
	}
	if skills.FullSet(e, "vacuum_seal") {
		t.Fatal("a full set with nothing worn")
	}
}

// The full set wants all four: three pieces are not one.
func TestFullSetWantsFour(t *testing.T) {
	e := makeItem(t, "colonist")
	inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	if !skills.FullSet(e, "vacuum_seal") {
		t.Fatal("a colonist made in the outfit is not in a full set")
	}
	inv.Unequip(rlcomponents.FeetSlot)
	if skills.FullSet(e, "vacuum_seal") {
		t.Fatal("three pieces count as a full set")
	}
}

// Woken aboard, people wake in uniform (decision 5): the four pieces they
// were made in are in the suit locker, and they keep their pistol and
// ration. The pieces are made as before, so waking draws the same random
// numbers with or without the locker.
func TestWokenAboardInUniform(t *testing.T) {
	wake := func(withLocker bool) (int, int, int64) {
		_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: "colony", Crew: "standard"})
		if !withLocker {
			soleShip(wm).level().RemoveEntity(lockerEntity(t, wm))
		}
		seedGlobalRand(t, 5)
		wakeCrew(t, wm, 3)
		next := rand.Int63()
		worn, stowed := 0, 0
		for _, e := range soleShip(wm).colonists() {
			worn += workerai.WornEnviro(e)
			inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
			if inv.RightHand == nil || inv.RightHand.Blueprint != "laser_pistol" {
				t.Fatalf("%s woke without their pistol in hand", colonistName(e))
			}
		}
		if sc := soleShip(wm).enviroLocker(); sc != nil {
			stowed = len(sc.Items)
		}
		return worn, stowed, next
	}
	worn, stowed, withNext := wake(true)
	if worn != 0 || stowed != 12 {
		t.Fatalf("with a locker: %d pieces worn, %d stowed; want 0 and 12", worn, stowed)
	}
	worn, _, withoutNext := wake(false)
	if worn != 12 {
		t.Fatalf("with no locker (an older ship): %d pieces worn, want 12", worn)
	}
	if withNext != withoutNext {
		t.Fatal("stowing the outfit moved the global random source")
	}
}

// Vacuum wants the whole outfit; radiation any one piece (decision 3). One
// piece short, a person must suit up from the rack to patch a breach.
func TestVacuumWantsTheWholeOutfit(t *testing.T) {
	_, wm, ms, e := breachRun(t, "colony", 1)
	inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	inv.Equip(makeItem(t, "enviro_helmet"))
	if workerai.VacuumReady(e) || skills.Has(e, "vacuum_resist") {
		t.Fatal("the helmet alone resists vacuum")
	}
	if !skills.RadiationProtected(e) {
		t.Fatal("the helmet alone does not keep off radiation")
	}
	for _, bp := range []string{"enviro_suit", "enviro_legs"} {
		inv.Equip(makeItem(t, bp))
	}
	if workerai.VacuumReady(e) {
		t.Fatal("three pieces resist vacuum")
	}
	orderAllPatches(t, wm, ms)
	tick := tickClock(t)
	suited := false
	for i := 0; i < 20000 && len(soleShip(wm).breaches()) > 0; i++ {
		tick()
		wm.TickBackground(nil)
		suited = suited || components.WornSuit(e) != nil
	}
	if len(soleShip(wm).breaches()) > 0 || !suited {
		t.Fatalf("breaches left %d, suited %v: three pieces should patch in a suit", len(soleShip(wm).breaches()), suited)
	}
	inv.Equip(makeItem(t, "enviro_boots"))
	if !workerai.VacuumReady(e) || !skills.Has(e, "vacuum_resist") {
		t.Fatal("the whole outfit does not resist vacuum")
	}
}

// beamRun is a new colony-ship run in orbit of its start, n woken in
// uniform, their outfits in the locker. It loads the maps and scenarios
// the start's site is built from (withSites): without them the test passed
// only after another test in its process had loaded them.
func beamRun(t *testing.T, n int) (*WorldManager, []*ecs.Entity) {
	t.Helper()
	withSites(t)
	c, wm := newSetupRun(t, 21, expedition.Picks{Vessel: "colony", Crew: "standard"})
	wakeCrew(t, wm, n)
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	return wm, soleShip(wm).colonists()
}

// A party beams down in enviro gear by default: the whole outfit from the
// locker; back aboard it goes into the locker by itself (decisions 2, 4).
func TestBeamDownInTheOutfitAndBack(t *testing.T) {
	wm, crew := beamRun(t, 2)
	e := crew[0]
	if err := wm.BeamDown(e); err != nil {
		t.Fatal(err)
	}
	if workerai.WornEnviro(e) != 4 || !workerai.VacuumReady(e) || lockerPieces(t, wm) != 4 {
		t.Fatalf("beamed down: %d pieces worn, %d left in the locker; want 4 and 4", workerai.WornEnviro(e), lockerPieces(t, wm))
	}
	if got := beamedDownLine(e); got != "Colonist beamed down in the enviro outfit." {
		t.Errorf("line %q", got)
	}
	if err := wm.BeamUp(e); err != nil {
		t.Fatal(err)
	}
	if workerai.WornEnviro(e) != 0 || lockerPieces(t, wm) != 8 {
		t.Fatalf("beamed up: %d worn, %d in the locker; want 0 and 8", workerai.WornEnviro(e), lockerPieces(t, wm))
	}
}

// With "Beam down in enviro gear" off, a person beams down in uniform.
func TestBeamDownBare(t *testing.T) {
	wm, crew := beamRun(t, 1)
	wm.beamBare = true
	if err := wm.BeamDown(crew[0]); err != nil {
		t.Fatal(err)
	}
	if workerai.WornEnviro(crew[0]) != 0 || lockerPieces(t, wm) != 4 {
		t.Fatalf("beamed down bare: %d worn, %d in the locker", workerai.WornEnviro(crew[0]), lockerPieces(t, wm))
	}
	if got := beamedDownLine(crew[0]); got != "Colonist beamed down without enviro gear." {
		t.Errorf("line %q", got)
	}
}

// Beaming down in enviro gear fills only empty slots (the owner,
// 2026-12-20, decision 9): a radiation torso stays on, the other three
// pieces go on, the suit stays in the locker. Kept off radiation, not out
// of vacuum, and the line says so. Back aboard only the enviro pieces come
// off. With every slot full of other armour, nothing goes on.
func TestBeamDownFillsOnlyEmptySlots(t *testing.T) {
	wm, crew := beamRun(t, 2)
	e := crew[0]
	inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	torso := makeItem(t, "radiation_torso")
	inv.Equip(torso)
	if err := wm.BeamDown(e); err != nil {
		t.Fatal(err)
	}
	if inv.Torso != torso || workerai.WornEnviro(e) != 3 || len(inv.Bag) != 1 {
		t.Fatalf("torso %v, %d enviro worn, bag %d; want the radiation torso on, 3 pieces, the ration alone in the bag", inv.Torso.Blueprint, workerai.WornEnviro(e), len(inv.Bag))
	}
	if lockerPieces(t, wm) != 5 {
		t.Fatalf("%d left in the locker, want 5 (the other set and this suit)", lockerPieces(t, wm))
	}
	if workerai.VacuumReady(e) || !skills.RadiationProtected(e) {
		t.Fatal("three pieces and a radiation torso: want radiation kept off, vacuum not")
	}
	if got := beamedDownLine(e); got != "Colonist beamed down with 3 of 4 enviro pieces: kept off radiation, not out of vacuum." {
		t.Errorf("line %q", got)
	}
	if err := wm.BeamUp(e); err != nil {
		t.Fatal(err)
	}
	if inv.Torso != torso || workerai.WornEnviro(e) != 0 || lockerPieces(t, wm) != 8 {
		t.Fatalf("beamed up: torso %v, %d enviro worn, %d in the locker", inv.Torso, workerai.WornEnviro(e), lockerPieces(t, wm))
	}

	full := crew[1]
	finv := full.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	for _, bp := range []string{"radiation_head", "radiation_torso", "radiation_legs", "radiation_feet"} {
		finv.Equip(makeItem(t, bp))
	}
	if err := wm.BeamDown(full); err != nil {
		t.Fatal(err)
	}
	if workerai.WornEnviro(full) != 0 || lockerPieces(t, wm) != 8 {
		t.Fatalf("every slot full: %d enviro put on, %d in the locker", workerai.WornEnviro(full), lockerPieces(t, wm))
	}
}

// Someone going to a pod stows the outfit first, and wakes in uniform.
func TestPodStowsTheOutfit(t *testing.T) {
	_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: "colony", Crew: "standard"})
	wakeCrew(t, wm, 1)
	e := soleShip(wm).colonists()[0]
	workerai.SuitUpFrom(e, soleShip(wm).enviroLocker())
	if workerai.WornEnviro(e) != 4 {
		t.Fatal("not suited up")
	}
	pod := wm.podFor(e)
	if pod == nil {
		t.Fatal("no pod")
	}
	if err := wm.PutInPod(e, pod); err != nil {
		t.Fatal(err)
	}
	if lockerPieces(t, wm) != 4 {
		t.Fatalf("%d in the locker after going to a pod, want 4", lockerPieces(t, wm))
	}
	woke, err := wm.WakeSleeper(pod)
	if err != nil {
		t.Fatal(err)
	}
	if workerai.WornEnviro(woke) != 0 {
		t.Fatalf("woke from the pod in %d pieces", workerai.WornEnviro(woke))
	}
}

// No hull's suit locker stands in the engine room the opening breaches
// (decision 11: the colony ship's rack, and so its locker, in the crew's
// pod room).
func TestSuitLockerOutOfTheEngineRoom(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		t.Run(v.ID, func(t *testing.T) {
			_, wm := newSetupRun(t, 21, expedition.Picks{Vessel: v.ID, Crew: "standard"})
			lp, _ := entityPos(lockerEntity(t, wm))
			if soleShip(wm).hull().EngineRoom().In(lp.GetX(), lp.GetY()) {
				t.Fatalf("the suit locker at %d,%d is in the engine room", lp.GetX(), lp.GetY())
			}
		})
	}
}
