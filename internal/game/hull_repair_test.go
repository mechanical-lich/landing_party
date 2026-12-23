package game

import (
	"slices"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
)

// hurtShip is the player's ship after a meeting let go, short of lost hull,
// with everyone awake a Labourer.
func hurtShip(t *testing.T, lost int) (*WorldManager, *playerShip) {
	t.Helper()
	wm, sh := fightScene(t, 12, "scout", 0)
	wm.Campaign.Encounter = nil
	sh.rec.HullLost = lost
	for _, e := range sh.colonists() {
		workerai.SetJob(e, "labourer")
	}
	return wm, sh
}

func takeMetal(sh *playerShip) {
	storage.Deduct(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, map[string]int{"metal": sh.aboard("metal")})
}

func orderKind(sh *playerShip) string {
	if t := sh.repairTask(); t != nil {
		return t.Data.(task_requests.BuildRequest).Type
	}
	return ""
}

// With no hull left and no metal, one slow order takes none and has her
// able to travel; the next waits for metal.
func TestBeatenShipMendsWithoutMetal(t *testing.T) {
	wm, sh := hurtShip(t, 100)
	takeMetal(sh)
	if n := sh.aboard("metal"); n != 0 {
		t.Fatalf("%d metal still aboard", n)
	}
	if why := wm.orderRepairHull(sh); why != "" || orderKind(sh) != bareBuild {
		t.Fatalf("order %q (%s)", orderKind(sh), why)
	}
	shipTicks(wm, 1000)
	if sh.rec.HullLeft() != 0 {
		t.Error("mended without metal as fast as with it")
	}
	for i := 0; i < 20000 && sh.rec.HullLeft() == 0; i++ {
		shipTicks(wm, 1)
	}
	if got := sh.rec.HullLeft(); got != fightCfg().RepairHull || wm.stayReason(sh) != "" {
		t.Fatalf("hull %d, held for %q", got, wm.stayReason(sh))
	}
	if orderKind(sh) != repairBuild {
		t.Errorf("the next order is %q", orderKind(sh))
	}
	shipTicks(wm, 12000)
	if got := sh.rec.HullLeft(); got != fightCfg().RepairHull {
		t.Errorf("hull %d: mended again without metal", got)
	}
}

// Nothing is mended free with metal aboard: not at the order, not when metal
// comes while the slow order is open, and not with some hull left.
func TestMetalAboardIsUsed(t *testing.T) {
	wm, sh := hurtShip(t, 100)
	cost := construction.GetBuildable(repairBuild).Cost["metal"]
	if sh.aboard("metal") < cost || sh.repairKind() != repairBuild {
		t.Fatalf("%d metal aboard, order %q", sh.aboard("metal"), sh.repairKind())
	}
	takeMetal(sh)
	wm.orderRepairHull(sh)
	shipTicks(wm, 500)
	if orderKind(sh) != bareBuild {
		t.Fatalf("order %q without metal", orderKind(sh))
	}
	sh.addToHold("metal", cost)
	shipTicks(wm, 20)
	if orderKind(sh) != repairBuild {
		t.Fatalf("order %q with metal aboard again", orderKind(sh))
	}
	for i := 0; i < 20000 && sh.rec.HullLeft() == 0; i++ {
		shipTicks(wm, 1)
	}
	if n := sh.aboard("metal"); n != 0 || sh.rec.HullLeft() == 0 {
		t.Errorf("hull %d, %d metal left of %d", sh.rec.HullLeft(), n, cost)
	}
	if sh.repairKind() != repairBuild {
		t.Error("with some hull left it is mended free")
	}
}

// Metal brought to an order taken back stays aboard.
func TestCancelledRepairKeepsItsMetal(t *testing.T) {
	wm, sh := hurtShip(t, 50)
	was := sh.aboard("metal")
	wm.orderRepairHull(sh)
	brought := func() int {
		if t := sh.repairTask(); t != nil {
			return t.Data.(task_requests.BuildRequest).Delivered["metal"]
		}
		return 0
	}
	for i := 0; i < 5000 && brought() == 0; i++ {
		shipTicks(wm, 1)
	}
	if brought() == 0 || sh.rec.HullLost != 50 {
		t.Fatalf("%d metal brought, hull lost %d", brought(), sh.rec.HullLost)
	}
	sh.cancelRepairHull()
	if got := sh.aboard("metal"); got != was {
		t.Errorf("%d metal aboard, %d before", got, was)
	}
}

// The scorches go with the hull lost: some with each order, none left on a
// whole hull; nothing else on the deck goes.
func TestRepairHullCleansScorches(t *testing.T) {
	wm, sh := hurtShip(t, 3*fightCfg().RepairHull)
	x, y, z := sh.hull().Center()
	for i := 0; i < 6; i++ {
		addAt(sh.level(), gunsCfg().Marks[i%len(gunsCfg().Marks)], [3]int{x, y, z})
	}
	count := func() (marks, others int) {
		for _, e := range allEntities(sh.level()) {
			if slices.Contains(gunsCfg().Marks, e.Blueprint) {
				marks++
			} else {
				others++
			}
		}
		return
	}
	_, others := count()
	for want := 4; want >= 0; want -= 2 {
		wm.hullMended(sh.level())
		if marks, now := count(); marks != want || now != others {
			t.Errorf("hull lost %d: %d scorches, want %d; %d other things, were %d", sh.rec.HullLost, marks, want, now, others)
		}
	}
	if sh.rec.HullLost != 0 || sh.repairTask() != nil {
		t.Error("not whole, or still ordered")
	}
}
