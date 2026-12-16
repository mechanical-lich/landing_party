package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"

	"github.com/mechanical-lich/landing_party/internal/lives"
)

// photoClock sets the campaign clock to a value the test moves.
func photoClock(t *testing.T) *int {
	t.Helper()
	clock := 1000
	prev := lives.Now
	lives.Now = func() int { return clock }
	t.Cleanup(func() { lives.Now = prev })
	return &clock
}

// collectOrder is the open collect order at (x, y, z) on st's queue.
func collectOrder(st *settlement.Settlement, x, y, z int) *task.Task {
	for _, tk := range st.Tasks.GetTasks() {
		if !tk.Completed && tk.Action == task_requests.CollectAction && tk.X == x && tk.Y == y && tk.Z == z {
			return tk
		}
	}
	return nil
}

// A photosynthesis pool gathers by the campaign clock up to its cap; once
// it holds enough, a collect order goes on its owner's queue. A Pool
// Tender takes it (a Viner's tasks do not include it), collects what has
// gathered and stores it in a Biomass Pool, where the hive eats.
func TestPhotoPoolTenderStoresTheBiomass(t *testing.T) {
	lvl := podsTestLevel(t)
	st := settlement.Settlements["hive:site"]
	clock := photoClock(t)
	ms := &MainState{level: lvl, tick: farmEvery}

	pool, err := factory.Create("photosynthesis_pool", 3, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	lvl.AddEntity(pool)
	p := components.PhotoPoolOf(pool)
	if p == nil || p.PerDay <= 0 || p.Cap <= 0 || p.CollectAt <= 0 {
		t.Fatalf("pool %+v", p)
	}
	p.Owner = st.Name // as its build sets it
	store, err := factory.Create("biomass_pool", 1, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	store.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = st.Name
	lvl.AddEntity(store)

	ms.stepPhotoPools() // starts its clock
	*clock += lives.TicksPerDay / 10
	ms.stepPhotoPools()
	if collectOrder(st, 3, 5, 1) != nil {
		t.Fatalf("collect ordered at %.1f gathered, under %d", p.Stored, p.CollectAt)
	}
	*clock += 2 * lives.TicksPerDay
	ms.stepPhotoPools()
	if int(p.Stored) != p.Cap {
		t.Errorf("after two days %.1f gathered, want the cap %d", p.Stored, p.Cap)
	}
	tk := collectOrder(st, 3, 5, 1)
	if tk == nil {
		t.Fatal("no collect order with the pool full")
	}
	ms.stepPhotoPools()
	n := 0
	for _, o := range st.Tasks.GetTasks() {
		if o.Action == task_requests.CollectAction && !o.Completed {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d collect orders, want one", n)
	}

	viner := spawnHiveAdult(t, lvl, "xeno_crew", "viner", 6)
	tender := spawnHiveAdult(t, lvl, "xeno_crew", "pool_tender", 7)
	takes := func(e *ecs.Entity) bool {
		for _, a := range e.GetComponent(components.Worker).(*components.WorkerComponent).AllowedTasks {
			if a == task_requests.CollectAction {
				return true
			}
		}
		return false
	}
	if takes(viner) || !takes(tender) {
		t.Fatalf("collect taken by a viner %v, by a pool tender %v", takes(viner), takes(tender))
	}

	before := p.Stored
	wc := tender.GetComponent(components.Worker).(*components.WorkerComponent)
	mem := tender.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	tk.Start()
	wc.CurrentTask, mem.State = tk, "task"
	stored := func() int {
		return store.GetComponent(components.Storage).(*components.StorageComponent).CountResource("biomass")
	}
	t.Cleanup(fspath.ResetFrameCounter)
	for i := 0; i < 400 && stored() == 0; i++ {
		fspath.ResetFrameCounter()
		switch mem.State {
		case "task":
			workerai.HandleTaskState(lvl, tender)
		case "dropoff":
			workerai.HandleDropOffState(lvl, tender)
		default:
			workerai.HandleWorkerIdleState(lvl, tender)
		}
	}
	got := int(before - p.Stored)
	if got <= 0 || !tk.Completed {
		t.Fatalf("collected %d (task done %v)", got, tk.Completed)
	}
	for i := 0; i < 400 && stored() < got; i++ {
		fspath.ResetFrameCounter()
		switch mem.State {
		case "dropoff":
			workerai.HandleDropOffState(lvl, tender)
		default:
			workerai.HandleWorkerIdleState(lvl, tender)
		}
	}
	if stored() != got {
		t.Errorf("%d biomass in the Biomass Pool, want the %d collected", stored(), got)
	}
}

// A pool and its open collect order survive a save and a load.
func TestPhotoPoolSurvivesSaveAndLoad(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	cx, cy, cz := ship.HullCenter()
	pool, err := factory.Create("photosynthesis_pool", cx+2, cy, cz)
	if err != nil {
		t.Fatal(err)
	}
	soleShip(wm).level().AddEntity(pool)
	p := components.PhotoPoolOf(pool)
	p.Stored, p.Last, p.Owner = 17.5, 1234, soleShip(wm).ms.MainSettlement.Name
	want := *p
	soleShip(wm).ms.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.CollectAction, X: cx + 2, Y: cy, Z: cz,
		Data: task_requests.CollectRequest{Required: collectWork, Progress: 2}})
	loaded := reloadCampaign(t, wm)
	var got *components.PhotoPoolComponent
	for _, list := range [][]*ecs.Entity{soleShip(loaded).level().StaticEntities, soleShip(loaded).level().Entities} {
		for _, e := range list {
			if g := components.PhotoPoolOf(e); g != nil {
				got = g
			}
		}
	}
	if got == nil || *got != want {
		t.Errorf("pool after load %+v, want %+v", got, want)
	}
	var tk *task.Task
	for _, o := range soleShip(loaded).ms.MainSettlement.Tasks.GetTasks() {
		if o.Action == task_requests.CollectAction {
			tk = o
		}
	}
	if tk == nil {
		t.Fatal("the collect order was not saved")
	}
	if cr, ok := tk.Data.(task_requests.CollectRequest); !ok || cr.Progress != 2 || cr.Required != collectWork {
		t.Errorf("collect order after load %+v", tk.Data)
	}
}
