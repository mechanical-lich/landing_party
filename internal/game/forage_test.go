package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Materials stage 1: a tree is foraged, not mined; the forage order takes
// it down and its wood goes to storage.
func TestForageTreeGivesWood(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	chest := c.addChest(t, 20, 2, nil)
	tree, err := factory.Create("pointed_tree", 10, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	c.ms.level.AddEntity(tree)
	st := c.ms.MainSettlement
	if orderMine(st, c.ms.level, 10, 2, 0) {
		t.Fatal("a mine order on a tree")
	}
	if !orderForage(st, c.ms.level, 10, 2, 0) {
		t.Fatal("no forage order on a tree")
	}
	if orderForage(st, c.ms.level, 12, 2, 0) {
		t.Error("a forage order on bare floor")
	}
	c.tickUntil(t, "wood stored", func() bool { return chest.CountResource("wood") >= 1 })
	if chest.CountResource("biomass") != 0 {
		t.Error("a tree still gave biomass")
	}
	// The tree leaves its stump, which is not foraged again.
	var here []*ecs.Entity
	c.ms.level.GetEntitiesAt(10, 2, 0, &here)
	stump := false
	for _, e := range here {
		if e.Blueprint == "pointed_tree_stump" && components.GatheredOf(e) != nil && !components.IsForageable(e) {
			stump = true
		}
	}
	if !stump {
		t.Fatalf("no stump where the tree stood: %v", blueprintsOf(here))
	}
	if orderForage(st, c.ms.level, 10, 2, 0) {
		t.Error("a forage order on a stump")
	}
}

func blueprintsOf(es []*ecs.Entity) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Blueprint)
	}
	return out
}

// A picked fruit tree grows its fruit back RegrowDays after it was picked,
// by the clock (a level's tick with no campaign), and is a fruit tree again.
func TestForageFruitTreeRegrows(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	tree, _ := factory.Create("fruit_tree", 6, 2, 0)
	c.ms.level.AddEntity(tree)
	prevNow := lives.Now
	lives.Now = nil
	t.Cleanup(func() { lives.Now = prevNow })
	leaveGathered(c.ms.level, tree)
	c.ms.level.RemoveEntity(tree)
	var picked *ecs.Entity
	for _, e := range c.ms.level.StaticEntities {
		if e.Blueprint == "fruit_tree_picked" {
			picked = e
		}
	}
	g := components.GatheredOf(picked)
	if g == nil || g.RegrowInto != "fruit_tree" || g.ReadyAt != int(c.ms.level.Tick)+g.RegrowDays*lives.TicksPerDay {
		t.Fatalf("picked tree %v, regrowth %+v", picked, g)
	}
	count := func(bp string) int {
		n := 0
		for _, list := range [][]*ecs.Entity{c.ms.level.StaticEntities, c.ms.level.Entities} {
			for _, e := range list {
				if e.Blueprint == bp {
					n++
				}
			}
		}
		return n
	}
	c.ms.tick = regrowEvery
	c.ms.stepRegrowth()
	if count("fruit_tree") != 0 {
		t.Fatal("regrew before its time")
	}
	c.ms.level.Tick = uint64(g.ReadyAt)
	c.ms.stepRegrowth()
	if count("fruit_tree") != 1 || count("fruit_tree_picked") != 0 {
		t.Errorf("after its days: %d fruit trees, %d picked", count("fruit_tree"), count("fruit_tree_picked"))
	}
}

// The Dig sweep forages a plant in its box rather than digging round it,
// and the Forage cursor orders only plants.
func TestForageCursorAndDigSweep(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	tree, _ := factory.Create("fruit_tree", 5, 2, 0)
	c.ms.level.AddEntity(tree)
	c.ms.CursorMode = gui.CursorModeDig
	c.ms.marqueeStartX, c.ms.marqueeStartY, c.ms.marqueeEndX, c.ms.marqueeEndY = 5, 2, 5, 2
	c.ms.commitMarquee()
	actions := func() map[string]int {
		m := map[string]int{}
		for _, tk := range c.ms.MainSettlement.Tasks.GetTasks() {
			m[string(tk.Action)]++
		}
		return m
	}
	if a := actions(); a["forage"] != 1 || a["mine"] != 0 || a["dig"] != 0 {
		t.Errorf("dig sweep over a fruit tree queued %v, want one forage", a)
	}
	c.ms.CursorMode = gui.CursorModeForage
	c.ms.marqueeStartX, c.ms.marqueeStartY, c.ms.marqueeEndX, c.ms.marqueeEndY = 0, 0, 8, 4
	c.ms.commitMarquee()
	if a := actions(); a["forage"] != 1 || len(a) != 1 {
		t.Errorf("forage sweep queued %v, want the one forage only", a)
	}
}

// The hive's and the autonz' stores turn wood and fruit into biomass, unit
// for unit (decisions 4 and 8); the player's colony keeps them.
func TestConversionStoresMakeBiomass(t *testing.T) {
	useContentTables(t)
	c := newE2EColony(t)
	put := func(e *ecs.Entity, owner string, stock map[string]int) *components.StorageComponent {
		sc := e.GetComponent(components.Storage).(*components.StorageComponent)
		sc.OwnedBy = owner
		for bp, n := range stock {
			addToStorage(sc, bp, n)
		}
		c.ms.level.AddEntity(e)
		return sc
	}
	pool, _ := factory.Create("biomass_pool", 3, 1, 0)
	hive := put(pool, "hive:t", map[string]int{"wood": 5, "fruit": 3, "biomass": 2})
	locker, _ := factory.Create("storage_locker", 6, 1, 0)
	autonz := put(locker, "autonz:t", map[string]int{"wood": 4, "metal_ore": 2})
	mine := c.addChest(t, 9, 1, map[string]int{"wood": 4, "fruit": 2})
	c.ms.tick = convertEvery * 7
	c.ms.stepConversions()
	if hive.CountResource("biomass") != 10 || hive.CountResource("wood") != 0 || hive.CountResource("fruit") != 0 {
		t.Errorf("hive pool: biomass %d wood %d fruit %d, want 10 0 0",
			hive.CountResource("biomass"), hive.CountResource("wood"), hive.CountResource("fruit"))
	}
	// Materials stage 3: the autonz' ore is their metal.
	if autonz.CountResource("biomass") != 4 || autonz.CountResource("metal") != 2 || autonz.CountResource("metal_ore") != 0 {
		t.Errorf("autonz locker: biomass %d metal %d ore %d, want 4 2 0", autonz.CountResource("biomass"), autonz.CountResource("metal"), autonz.CountResource("metal_ore"))
	}
	if mine.CountResource("wood") != 4 || mine.CountResource("fruit") != 2 || mine.CountResource("biomass") != 0 {
		t.Error("the player's colony converted its wood or fruit")
	}
}

// The forage order is the Labourer's, not the Miner's (decision 2).
func TestForageIsTheLabourers(t *testing.T) {
	d := lives.Get()
	if !d.Job("labourer").Takes(string(task_requests.ForageAction), false, "") {
		t.Error("the Labourer does not forage")
	}
	for _, j := range d.Jobs {
		if j.ID != "labourer" && j.Takes(string(task_requests.ForageAction), false, "") {
			t.Errorf("%s forages", j.ID)
		}
	}
	if d.Job("miner").Takes(string(task_requests.ForageAction), false, "") {
		t.Error("the Miner forages")
	}
}

// With no food item in reach a person eats fruit, which costs no mood,
// before raw algae.
func TestForageFruitEatenBeforeAlgae(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	lvl := soleShip(wm).level()
	strip := func(items []*ecs.Entity) []*ecs.Entity {
		var keep []*ecs.Entity
		for _, it := range items {
			if !it.HasComponent(rlcomponents.Food) {
				keep = append(keep, it)
			}
		}
		return keep
	}
	for _, e := range lvl.Entities {
		if e.HasComponent(components.Storage) {
			st := e.GetComponent(components.Storage).(*components.StorageComponent)
			st.Items = strip(st.Items)
		}
		if e.HasComponent(rlcomponents.Inventory) {
			inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
			inv.Bag = strip(inv.Bag)
		}
	}
	sc := wm.ShipHoldEntity().GetComponent(components.Storage).(*components.StorageComponent)
	addToStorage(sc, "algae", 20)
	before := sc.CountResource("fruit")
	if before == 0 {
		t.Fatal("no fruit in the hold")
	}
	e := soleShip(wm).colonists()[0]
	nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
	nc.Hunger = nc.MaxHunger - 5
	setHour(wm, 9)
	l := components.LifeOf(e)
	for i := 0; i < 400 && sc.CountResource("fruit") == before; i++ {
		shipTicks(wm, 1)
	}
	if sc.CountResource("fruit") >= before {
		t.Fatalf("%s did not eat fruit (hunger %d)", colonistName(e), nc.Hunger)
	}
	if lives.HasMood(l, "ate_raw_algae") {
		t.Error("ate raw algae with fruit in the hold")
	}
}
