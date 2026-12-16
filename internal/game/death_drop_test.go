package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The owner's rule (2026-11-30): someone of the player's who dies drops
// everything they carried, where they fell, for others to gather.

// loadUp gives e a bag of 5 metal ore and a ration pack and a knife in hand.
func loadUp(t *testing.T, e *ecs.Entity) {
	t.Helper()
	inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	ore, err := factory.Create("metal_ore", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	ore.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 5
	ration, err := factory.Create("ration_pack", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	knife, err := factory.Create("knife", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	inv.Bag = append(inv.Bag, ore, ration)
	inv.RightHand = knife
}

// loose counts the items of bp lying on the level at (x, y, z) (units for a
// material).
func loose(ms *MainState, bp string, x, y, z int) int {
	var at []*ecs.Entity
	ms.level.GetEntitiesAt(x, y, z, &at)
	n := 0
	for _, e := range at {
		if e.Blueprint != bp {
			continue
		}
		if mc, ok := e.GetComponent(components.Material).(*components.MaterialComponent); ok {
			n += mc.Quantity
		} else {
			n++
		}
	}
	return n
}

func retrieveOrders(name string) int {
	st, ok := settlement.Settlements[name]
	if !ok {
		return 0
	}
	n := 0
	for _, tk := range st.Tasks.GetTasks() {
		if tk.Action == task_requests.RetrieveAction && !tk.Completed {
			n++
		}
	}
	return n
}

// deathDrop kills a loaded colonist on a hand-built site and checks what
// they carried lies where they fell, nobody sent for it, then that another
// colonist gathers it into the colony's locker when the player clicks it. background steps
// the level as a level away from the player (stepBackground).
func deathDrop(t *testing.T, background bool) {
	useRealCosts(t)
	c := newE2EColony(t)
	c.ms.campaign = c.wm.Campaign
	c.addChest(t, 8, 2, nil)
	carrier := c.addColonist(t, 4, 2)
	loadUp(t, carrier)
	pc := carrier.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	carrier.AddComponent(&rlcomponents.DeadComponent{})
	step := func() {
		fspath.ResetFrameCounter()
		if background {
			c.ms.stepBackground()
		} else {
			c.ms.stepWorld()
		}
	}
	step()
	if loose(c.ms, "metal_ore", x, y, z) != 5 || loose(c.ms, "ration_pack", x, y, z) != 1 || loose(c.ms, "knife", x, y, z) != 1 {
		t.Fatalf("on the ground where they fell: ore %d, ration %d, knife %d", loose(c.ms, "metal_ore", x, y, z), loose(c.ms, "ration_pack", x, y, z), loose(c.ms, "knife", x, y, z))
	}
	if n := retrieveOrders(c.name); n != 0 {
		t.Fatalf("%d gather orders: nobody is sent to a body by itself", n)
	}
	// The player gathers it: a click on the ore (queueRetrieve).
	var ore *ecs.Entity
	var at []*ecs.Entity
	c.ms.level.GetEntitiesAt(x, y, z, &at)
	for _, e := range at {
		if e.Blueprint == "metal_ore" {
			ore = e
		}
	}
	c.ms.MainSettlement = settlement.Settlements[c.name]
	c.ms.queueRetrieve(ore, x, y, z)
	for i := 0; i < e2eTicks && c.stock()["metal_ore"] < 5; i++ {
		step()
	}
	if c.stock()["metal_ore"] != 5 {
		t.Fatalf("the ore was not gathered: stock %v", c.stock())
	}
}

func TestDeathDropsCarried(t *testing.T)           { deathDrop(t, false) }
func TestDeathDropsCarriedBackground(t *testing.T) { deathDrop(t, true) }

// A body that is not the player's (a rival's worker) keeps the rule of
// before: what it carried goes with it.
func TestDeathDropsOnlyOwn(t *testing.T) {
	c := newE2EColony(t)
	c.ms.campaign = c.wm.Campaign
	other := c.addColonist(t, 4, 2)
	other.GetComponent(components.Settlement).(*components.SettlementComponent).Name = "rival:x"
	loadUp(t, other)
	other.AddComponent(&rlcomponents.DeadComponent{})
	c.ms.cleanUpSystem.Update(c.ms.level)
	if loose(c.ms, "metal_ore", 4, 2, 0) != 0 {
		t.Fatal("a rival's bag was dropped")
	}
}

// The drive's part changes hands: its carrier dies on the landfall system,
// another picks it up from where they fell, carries it home (no container
// there), and a Labourer aboard fits it.
func TestOpeningPartChangesHands(t *testing.T) {
	useRealCosts(t)
	c, wm := newOpeningRun(t, 6)
	wakeCrew(t, wm, 2)
	if err := wm.Travel(c.StartID); err != nil {
		t.Fatal(err)
	}
	site := wm.Current()
	crew := soleShip(wm).colonists()
	for _, e := range crew {
		if err := wm.BeamDown(e); err != nil {
			t.Fatal(err)
		}
	}
	carrier, other := crew[0], crew[1]
	part, err := factory.Create(campaign.DrivePartItem, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	inv := carrier.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	inv.Bag = append(inv.Bag, part)
	pc := carrier.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	carrier.AddComponent(&rlcomponents.DeadComponent{})
	site.cleanUpSystem.Update(site.level)
	if loose(site, campaign.DrivePartItem, x, y, z) != 1 {
		t.Fatal("the part did not stay where its carrier fell")
	}
	// The player orders it gathered (a click on it: queueRetrieve).
	var at []*ecs.Entity
	site.level.GetEntitiesAt(x, y, z, &at)
	for _, e := range at {
		if e.Blueprint == campaign.DrivePartItem {
			site.queueRetrieve(e, x, y, z)
		}
	}
	workerai.SetJob(other, "labourer")
	tick := tickClock(t)
	for i := 0; i < 20000 && !carries(other, campaign.DrivePartItem); i++ {
		tick()
		fspath.ResetFrameCounter()
		site.stepWorld()
		wm.TickBackground(site)
	}
	if !carries(other, campaign.DrivePartItem) {
		t.Fatal("nobody picked the part up")
	}
	if err := wm.BeamUp(other); err != nil {
		t.Fatal(err)
	}
	if !soleShip(wm).partAboard() {
		t.Fatal("the part did not come aboard with its new carrier")
	}
	ship, err := wm.EnterShip()
	if err != nil {
		t.Fatal(err)
	}
	ship.addRepairTask(soleShip(wm).drive())
	for i := 0; i < 20000 && runShip(c).DriveDown(); i++ {
		tick()
		wm.TickBackground(nil)
	}
	if runShip(c).DriveDown() {
		t.Fatal("the drive was not repaired with the part brought home")
	}
}
