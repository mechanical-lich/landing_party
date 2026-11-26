package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// podsTestLevel is hiveTestLevel with the content tables loaded and the
// presence fp1 known to be settlement hive:site's.
func podsTestLevel(t *testing.T) *world.Level {
	t.Helper()
	useContentTables(t)
	lvl, st := hiveTestLevel(t)
	presenceSettlement["fp1"] = st.Name
	t.Cleanup(func() { delete(presenceSettlement, "fp1") })
	return lvl
}

// runTask steps worker's task until it completes (at most n turns).
func runTask(t *testing.T, lvl *world.Level, e *ecs.Entity, tk *task.Task, n int) {
	t.Helper()
	t.Cleanup(fspath.ResetFrameCounter)
	for i := 0; i < n && !tk.Completed; i++ {
		fspath.ResetFrameCounter()
		workerai.HandleTaskState(lvl, e)
	}
	if !tk.Completed {
		t.Fatalf("task %s not done in %d turns", tk.Action, n)
	}
}

// podAt is the pod standing at (x, y, z), nil for none.
func podAt(lvl *world.Level, x, y, z int) *ecs.Entity {
	for _, e := range hivePods(lvl, "hive:site") {
		if pc, _ := entityPos(e); pc.GetX() == x && pc.GetY() == y && pc.GetZ() == z {
			return e
		}
	}
	return nil
}

// matureIntoPod walks a fresh Crawler at (2, 2) to (5, 2) into a pod for a
// Viner; it returns the pod and the Crawler's stable id.
func matureIntoPod(t *testing.T, lvl *world.Level) (*ecs.Entity, string) {
	t.Helper()
	c := spawnHiveAdult(t, lvl, "xeno_crew", "crawler", 2)
	id := components.EnsureStableID(c)
	tk := orderMature(lvl, c, "viner", 5, 2, 1)
	if tk == nil {
		t.Fatal("a crawler refused to mature into a viner on lichen")
	}
	runTask(t, lvl, c, tk, 60)
	pod := podAt(lvl, 5, 2, 1)
	if pod == nil || hasEntity(lvl, c) {
		t.Fatalf("no pod at 5,2 (crawler still standing: %v)", hasEntity(lvl, c))
	}
	return pod, id
}

// A mature order: refused off lichen, for an edge the type lacks, for a
// target whose research is unknown and for a rooted body; on lichen the
// unit walks there and becomes a pod of the type it will be, of its
// presence and settlement, carrying its stable id; the pod counts as a body.
func TestMatureWalksIntoAPod(t *testing.T) {
	lvl := podsTestLevel(t)
	c := spawnHiveAdult(t, lvl, "xeno_crew", "crawler", 2)
	if orderMature(lvl, c, "viner", 10, 2, 1) != nil {
		t.Error("a pod ordered on bare ground")
	}
	if orderMature(lvl, c, "slasher", 5, 2, 1) != nil {
		t.Error("a crawler matured straight into a slasher")
	}
	if orderMature(lvl, c, "spitter", 5, 2, 1) != nil {
		t.Error("a spitter without its graft")
	}
	mp := spawnHiveAdult(t, lvl, "xeno_crew", "mother_plant", 6)
	if !workerai.IsRooted(mp) || mp.HasComponent(components.Needs) {
		t.Errorf("the Mother Plant: rooted %v, needs %v", workerai.IsRooted(mp), mp.HasComponent(components.Needs))
	}
	lvl.RemoveEntity(c)
	before := len(hiveBodies(lvl, "fp1", "hive:site"))
	pod, id := matureIntoPod(t, lvl)
	p, k := components.PodOf(pod), components.KinOf(pod)
	if p.From != "crawler" || p.Into != "viner" || p.ID != id || p.Fed || k.Type != "viner" || k.Presence != "fp1" || k.Settlement != "hive:site" {
		t.Errorf("pod %+v kin %+v", p, k)
	}
	if n := len(hiveBodies(lvl, "fp1", "hive:site")); n != before+1 {
		t.Errorf("bodies %d with the pod, want %d", n, before+1)
	}
	if typeCount(lvl, "hive:site", "viner") != 1 {
		t.Error("the pod does not count as a viner")
	}
}

// Workers haul the pod's feed to it (its feed recipe at the pod); fed, the
// pod ripens for its target's maturing time and the unit emerges on its
// tile as the new type, a worker of the settlement with its stable id.
func TestPodIsFedAndEmerges(t *testing.T) {
	lvl := podsTestLevel(t)
	pod, id := matureIntoPod(t, lvl)
	d := campaign.LoadFactionData().Doctrine("hive")
	r, ok := crafting.GetRecipe("hive_pod_viner")
	if !ok || !r.FeedStation || r.Cost["biomass"] != d.Types["viner"].MatureCost {
		t.Fatalf("feed recipe %+v", r)
	}
	feeder := spawnHiveAdult(t, lvl, "xeno_crew", "viner", 3)
	stack, _ := factory.Create("biomass", 0, 0, 0)
	stack.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 2
	feeder.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).AddItem(stack)
	tk := &task.Task{Action: task_requests.CraftAction, X: 5, Y: 2, Z: 1, InProgress: true,
		Data: task_requests.CraftRequest{RecipeID: "hive_pod_viner", WorkbenchX: 5, WorkbenchY: 2, WorkbenchZ: 1, Required: r.BuildTime}}
	feeder.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = tk
	runTask(t, lvl, feeder, tk, 200)
	p := components.PodOf(pod)
	if !p.Fed || p.Ripen != d.Types["viner"].MatureTicks || p.Cost["biomass"] != 2 {
		t.Fatalf("after the feed: %+v", p)
	}
	if x := pod.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteX; x != d.Settlement.Pod.FedDX {
		t.Errorf("fed pod drawn at x %d, want the cracked egg %d", x, d.Settlement.Pod.FedDX)
	}
	st := settlementOf(t, "hive:site")
	for i := 1; i < d.Types["viner"].MatureTicks; i++ {
		stepHivePods(lvl, d, st, 1)
	}
	if podAt(lvl, 5, 2, 1) == nil {
		t.Fatal("the pod opened early")
	}
	stepHivePods(lvl, d, st, 1)
	if podAt(lvl, 5, 2, 1) != nil {
		t.Fatal("the ripe pod did not open")
	}
	var v *ecs.Entity
	for _, e := range settlementWorkers(lvl, "hive:site") {
		if pc, _ := entityPos(e); pc.GetX() == 5 && pc.GetY() == 2 {
			v = e
		}
	}
	if v == nil {
		t.Fatal("nothing emerged at 5,2")
	}
	k := components.KinOf(v)
	sid := v.GetComponent(components.StableID).(*components.StableIDComponent).ID
	ap := v.GetComponent(components.Appearance).(*components.AppearanceComponent)
	if k.Type != "viner" || k.Presence != "fp1" || sid != id || ap.SpriteX != d.Types["viner"].SpriteDX {
		t.Errorf("emerged %s presence %s id %s (want %s) sprite %d", k.Type, k.Presence, sid, id, ap.SpriteX)
	}
}

// A pod killed loses its unit: nothing emerges and the body count falls.
func TestDestroyedPodLosesTheUnit(t *testing.T) {
	lvl := podsTestLevel(t)
	pod, _ := matureIntoPod(t, lvl)
	onPodFed(lvl, pod, crafting.Recipe{Cost: map[string]int{"biomass": 2}})
	before := len(hiveBodies(lvl, "fp1", "hive:site"))
	lvl.RemoveEntity(pod) // killed
	st := settlementOf(t, "hive:site")
	d := campaign.LoadFactionData().Doctrine("hive")
	for i := 0; i < 400; i++ {
		stepHivePods(lvl, d, st, 1)
	}
	if len(settlementWorkers(lvl, "hive:site")) != 0 {
		t.Error("a unit emerged from a destroyed pod")
	}
	if n := len(hiveBodies(lvl, "fp1", "hive:site")); n != before-1 {
		t.Errorf("bodies %d, want %d", n, before-1)
	}
}

// Cancelling a pod gives the unit back as it was; a fed pod's feed is
// dropped on its tile.
func TestCancelPod(t *testing.T) {
	lvl := podsTestLevel(t)
	pod, id := matureIntoPod(t, lvl)
	c := cancelPod(lvl, pod)
	if c == nil || components.KinOf(c).Type != "crawler" || c.GetComponent(components.StableID).(*components.StableIDComponent).ID != id {
		t.Fatalf("cancelled an unfed pod: %v", c)
	}
	if n := looseBiomass(lvl, 5, 2, 1); n != 0 {
		t.Errorf("an unfed pod dropped %d biomass", n)
	}
	lvl.RemoveEntity(c)
	pod, _ = matureIntoPod(t, lvl)
	onPodFed(lvl, pod, crafting.Recipe{Cost: map[string]int{"biomass": 2}})
	if c = cancelPod(lvl, pod); c == nil || components.KinOf(c).Type != "crawler" {
		t.Fatal("a fed pod's unit did not come back")
	}
	if n := looseBiomass(lvl, 5, 2, 1); n != 2 {
		t.Errorf("a fed pod dropped %d biomass, want its feed of 2", n)
	}
}

// looseBiomass is the biomass lying at (x, y, z).
func looseBiomass(lvl *world.Level, x, y, z int) int {
	n := 0
	var buf []*ecs.Entity
	lvl.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if e.Blueprint == "biomass" && e.HasComponent(components.Material) {
			n += e.GetComponent(components.Material).(*components.MaterialComponent).Quantity
		}
	}
	return n
}

// settlementOf is the registered settlement name.
func settlementOf(t *testing.T, name string) *settlement.Settlement {
	t.Helper()
	st := settlement.Settlements[name]
	if st == nil {
		t.Fatalf("no settlement %s", name)
	}
	return st
}

// An unfed pod posts its own feed into its settlement's queue, once.
func TestPodOrdersItsFeed(t *testing.T) {
	lvl := podsTestLevel(t)
	pod, _ := matureIntoPod(t, lvl)
	st := settlementOf(t, "hive:site")
	d := campaign.LoadFactionData().Doctrine("hive")
	feeds := func() int {
		n := 0
		for _, tk := range st.Tasks.GetTasks() {
			if cr, ok := tk.Data.(task_requests.CraftRequest); ok && !tk.Completed && cr.RecipeID == "hive_pod_viner" {
				n++
			}
		}
		return n
	}
	stepHivePods(lvl, d, st, 1)
	if feeds() != 0 {
		t.Fatal("ordered off its timer")
	}
	stepHivePods(lvl, d, st, podFeedEvery)
	stepHivePods(lvl, d, st, 2*podFeedEvery)
	if feeds() != 1 {
		t.Fatalf("%d feed orders, want one", feeds())
	}
	onPodFed(lvl, pod, crafting.Recipe{Cost: map[string]int{"biomass": 2}})
}
