package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The e2e colony: a small hand-built level under a real MainState, for
// end-to-end checks of hauling, crafting and building.

// e2eColony is a small hand-built level running under a real MainState: a floor,
// one colonist with an empty bag at the west end, and whatever containers the test
// places.
type e2eColony struct {
	wm       *WorldManager
	ms       *MainState
	colonist *ecs.Entity
	name     string
}

const (
	e2eWidth  = 30
	e2eHeight = 5
	e2eTicks  = 5000
)

func newE2EColony(t *testing.T) *e2eColony {
	t.Helper()
	wm := shipTestWorld(t)
	name := wm.currentColonyName()
	settlement.Settlements[name] = &settlement.Settlement{Name: name} // shipTestWorld's freeze took it out

	lvl := world.NewLevel(e2eWidth, e2eHeight, 2)
	lvl.AllocTerrain()
	for x := 0; x < e2eWidth; x++ {
		for y := 0; y < e2eHeight; y++ {
			lvl.SetFloor(x, y, 0, "hull_floor", 0)
		}
	}
	ms, err := newMainStateFromLevel(lvl, SettlementConfig{Name: name, ColonyName: name, CampaignMode: true})
	if err != nil {
		t.Fatalf("main state: %v", err)
	}
	ms.gm.suppressSpawns = true
	t.Cleanup(func() { ms.teardown() })
	c := &e2eColony{wm: wm, ms: ms, name: name}
	c.colonist = c.addColonist(t, 1, 2)
	return c
}

func (c *e2eColony) addColonist(t *testing.T, x, y int) *ecs.Entity {
	t.Helper()
	e, err := factory.Create("colonist", x, y, 0)
	if err != nil {
		t.Fatalf("create colonist: %v", err)
	}
	if e.HasComponent(components.Settlement) {
		e.GetComponent(components.Settlement).(*components.SettlementComponent).Name = c.name
	} else {
		e.AddComponent(&components.SettlementComponent{Name: c.name})
	}
	e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag = nil
	c.ms.level.AddEntity(e)
	return e
}

// addChest places a real storage locker holding the given material stacks.
func (c *e2eColony) addChest(t *testing.T, x, y int, stock map[string]int) *components.StorageComponent {
	t.Helper()
	e, err := factory.Create("storage_locker", x, y, 0)
	if err != nil {
		t.Fatalf("create locker: %v", err)
	}
	sc := e.GetComponent(components.Storage).(*components.StorageComponent)
	sc.OwnedBy = c.name
	for name, qty := range stock {
		item, err := factory.Create(name, 0, 0, 0)
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		item.GetComponent(components.Material).(*components.MaterialComponent).Quantity = qty
		if !sc.AddItem(item) {
			t.Fatalf("locker refused %s", name)
		}
	}
	c.ms.level.AddEntity(e)
	return sc
}

// queueCraft queues a task shaped like addCraftTask's, at a real bench entity.
func (c *e2eColony) queueCraft(t *testing.T, recipeID string, recipe crafting.Recipe, x, y int) *task.Task {
	t.Helper()
	bench, err := factory.Create("basic_workbench", x, y, 0)
	if err != nil {
		t.Fatalf("create bench: %v", err)
	}
	c.ms.level.AddEntity(bench)
	tk := &task.Task{
		Action: task_requests.CraftAction,
		X:      x, Y: y, Z: 0,
		Data: task_requests.CraftRequest{
			RecipeID: recipeID, WorkbenchX: x, WorkbenchY: y, WorkbenchZ: 0, Required: recipe.BuildTime,
		},
	}
	c.ms.MainSettlement.Tasks.AddTask(tk)
	return tk
}

func (c *e2eColony) worker() *components.WorkerComponent {
	return c.colonist.GetComponent(components.Worker).(*components.WorkerComponent)
}

func (c *e2eColony) bag() []*ecs.Entity {
	return c.colonist.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Bag
}

func (c *e2eColony) bagUnits(blueprint string) int {
	n := 0
	for _, item := range c.bag() {
		if item.Blueprint != blueprint {
			continue
		}
		if item.HasComponent(components.Material) {
			n += item.GetComponent(components.Material).(*components.MaterialComponent).Quantity
		} else {
			n++
		}
	}
	return n
}

func (c *e2eColony) stock() map[string]int {
	return storage.Summarize(storage.LevelProvider{Level: c.ms.level}, []string{c.name})
}

// tickUntil steps the real world until done holds, failing with the worker's state
// at the cap. It returns the ticks taken.
func (c *e2eColony) tickUntil(t *testing.T, what string, done func() bool) int {
	t.Helper()
	for i := 0; i < e2eTicks; i++ {
		if done() {
			return i
		}
		fspath.ResetFrameCounter() // the game's Update does this before each step
		c.ms.stepWorld()
	}
	mem := c.colonist.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	t.Fatalf("%s: not reached in %d ticks; state=%q task=%+v bag=%d stock=%v",
		what, e2eTicks, mem.State, c.worker().CurrentTask, len(c.bag()), c.stock())
	return 0
}

func craftDelivered(tk *task.Task) map[string]int {
	return tk.Data.(task_requests.CraftRequest).Delivered
}

func total(m map[string]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

// bulkRecipe is a test recipe costing more biomass (25) than one carry
// trip holds (20), deploying a robot at the bench: the gather planner's
// two-trip case. The bio-printer's print_colonist was this recipe until the
// humans' printing went (colonist lives, stage 0).
const bulkRecipe = "test_bulk_print"

func addBulkRecipe(recipes map[string]crafting.Recipe) {
	recipes[bulkRecipe] = crafting.Recipe{Name: "Bulk Print", Output: "hauler_robot", BuildTime: 150,
		Cost: map[string]int{"biomass": 25}, Station: "basic_workbench", DeployOnCraft: true}
}

// startPartialBuild runs a fuel_refiner build (5 metal + 4 crystal; the robot
// workbench it used costs machine parts since materials stage 4) with a bag
// nearly full of gear, so loads are small, until part is delivered and the colonist
// is carrying another load.
func startPartialBuild(t *testing.T, builds map[string]construction.Buildable) (*e2eColony, *task.Task, map[string]int) {
	t.Helper()
	c := newE2EColony(t)
	const kind = "fuel_refiner"
	inv := c.colonist.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	for i := 0; i < 15; i++ {
		knife, err := factory.Create("knife", 0, 0, 0)
		if err != nil {
			t.Fatalf("create knife: %v", err)
		}
		inv.AddItem(knife)
	}
	c.addChest(t, 2, 0, map[string]int{"metal": 20, "crystal": 10})
	before := c.stock()

	x, y := e2eWidth-3, 2
	tk := &task.Task{Action: task_requests.BuildAction, X: x, Y: y, Z: 0,
		Data: task_requests.BuildRequest{Type: kind, X: x, Y: y, Z: 0, Required: builds[kind].BuildTime}}
	c.ms.MainSettlement.Tasks.AddTask(tk)

	ticks := c.tickUntil(t, "partly delivered with a load in the bag", func() bool {
		d := total(tk.Data.(task_requests.BuildRequest).Delivered)
		return d > 0 && d < total(builds[kind].Cost) && c.bagUnits("metal")+c.bagUnits("crystal") > 0
	})
	t.Logf("partial after %d ticks: delivered %v", ticks, tk.Data.(task_requests.BuildRequest).Delivered)
	return c, tk, before
}

func assertMaterialsReturned(t *testing.T, c *e2eColony, tk *task.Task, before map[string]int) {
	t.Helper()
	delivered := tk.Data.(task_requests.BuildRequest).Delivered
	ticks := c.tickUntil(t, "carried materials back in storage", func() bool {
		return c.bagUnits("metal")+c.bagUnits("crystal") == 0
	})
	t.Logf("returned in %d ticks", ticks)
	stock := c.stock()
	for name, qty := range before {
		if want := qty - delivered[name]; stock[name] != want {
			t.Errorf("%s stock = %d, want %d (%d before, %d lost to the cancelled task)", name, stock[name], want, qty, delivered[name])
		}
	}
	if c.bagUnits("knife") != 15 {
		t.Errorf("gear went with the materials: %d knives left", c.bagUnits("knife"))
	}
}
