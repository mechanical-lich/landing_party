package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Several planets live at once (the background simulation): hand-built
// planets with their own settlements, and stepping or travelling between them.

const (
	multiWidth  = 16
	multiHeight = 8
)

// multiFloorLevel is an open hull_floor level, walkable and matchable by spawn rules.
func multiFloorLevel() *world.Level {
	lvl := world.NewLevel(multiWidth, multiHeight, 1)
	lvl.AllocTerrain()
	for x := 0; x < multiWidth; x++ {
		for y := 0; y < multiHeight; y++ {
			lvl.SetFloor(x, y, 0, "hull_floor", 0)
		}
	}
	return lvl
}

// multiPlanet runs a hand-built level under a real MainState with its own settlement.
func multiPlanet(t *testing.T, name string) *MainState {
	t.Helper()
	s := &settlement.Settlement{Name: name, CenterX: 1, CenterY: 1}
	settlement.Settlements[name] = s
	ms, err := newMainStateFromLevel(multiFloorLevel(), SettlementConfig{Name: name, ColonyName: name, CampaignMode: true})
	if err != nil {
		t.Fatalf("main state %s: %v", name, err)
	}
	if ms.MainSettlement != s {
		t.Fatalf("main state %s did not adopt its settlement", name)
	}
	t.Cleanup(ms.teardown)
	return ms
}

// multiCampaign is a campaign on an isolated settlement map and temp save dir.
func multiCampaign(t *testing.T, locIDs ...string) *campaign.Campaign {
	t.Helper()
	t.Chdir(t.TempDir())
	prev := settlement.Settlements
	settlement.Settlements = make(map[string]*settlement.Settlement)
	t.Cleanup(func() { settlement.Settlements = prev })
	c := &campaign.Campaign{Version: campaign.CampaignVersion, Name: "Multi", Locations: map[string]*campaign.Location{}}
	for _, id := range locIDs {
		c.Locations[id] = &campaign.Location{ID: id, Name: id}
	}
	placeShip(c, locIDs[0])
	return c
}

// multiWorker adds a real colonist tagged for the level's settlement.
func multiWorker(t *testing.T, ms *MainState, x, y int) *ecs.Entity {
	t.Helper()
	e, err := factory.Create("colonist", x, y, 0)
	if err != nil {
		t.Fatalf("create colonist: %v", err)
	}
	tagColonistSettlement(e, ms.MainSettlement.Name)
	ms.level.AddEntity(e)
	return e
}

func multiCurrentTask(e *ecs.Entity) *task.Task {
	return e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask
}

// multiStock places a locker of metal owned by the level's settlement, so build
// tasks are affordable there.
func multiStock(t *testing.T, ms *MainState, x, y int) {
	t.Helper()
	locker, err := factory.Create("storage_locker", x, y, 0)
	if err != nil {
		t.Fatalf("create locker: %v", err)
	}
	sc := locker.GetComponent(components.Storage).(*components.StorageComponent)
	sc.OwnedBy = ms.MainSettlement.Name
	ore, err := factory.Create("metal", 0, 0, 0)
	if err != nil {
		t.Fatalf("create ore: %v", err)
	}
	ore.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 50
	if !sc.AddItem(ore) {
		t.Fatal("locker refused ore")
	}
	ms.level.AddEntity(locker)
}

// multiAdd creates a blueprint on the level, a Worker under the given settlement.
func multiAdd(t *testing.T, ms *MainState, blueprint, settlementName string, x, y int) *ecs.Entity {
	t.Helper()
	e, err := factory.Create(blueprint, x, y, 0)
	if err != nil {
		t.Fatalf("create %s: %v", blueprint, err)
	}
	tagColonistSettlement(e, settlementName)
	ms.level.AddEntity(e)
	return e
}

func multiQueueBuild(ms *MainState, x, y int) *task.Task {
	tk := &task.Task{
		X: x, Y: y, Action: task_requests.BuildAction,
		Data: task_requests.BuildRequest{Type: "hull_wall", X: x, Y: y, Required: 5},
	}
	ms.MainSettlement.Tasks.AddTask(tk)
	return tk
}

func multiSpawnScenario(id, blueprint string) *scenario.Scenario {
	return &scenario.Scenario{
		ID:         id,
		HostileMax: 3,
		SpawnRules: map[string]scenario.SpawnRule{blueprint: {SpawnRate: 1, Tiles: []string{"hull_floor"}}},
	}
}

func multiSpawned(ms *MainState) map[string]int {
	out := map[string]int{}
	for _, e := range ms.level.Entities {
		out[e.Blueprint]++
	}
	return out
}

// bgWorld is a campaign whose locations are all frozen on disk, so Travel thaws
// hand-built levels instead of generating maps. Each ID in staffed gets a worker.
func bgWorld(t *testing.T, staffed []string, unstaffed ...string) *WorldManager {
	t.Helper()
	c := multiCampaign(t, append(append([]string{}, staffed...), unstaffed...)...)
	wm := NewWorldManager(c)
	freeze := func(id string, worker bool) {
		ms := multiPlanet(t, locationColonyName(c, c.Locations[id]))
		if worker {
			multiWorker(t, ms, 1, 1)
		}
		if err := wm.Freeze(c.Locations[id], ms); err != nil {
			t.Fatalf("freeze %s: %v", id, err)
		}
	}
	for _, id := range staffed {
		freeze(id, true)
	}
	for _, id := range unstaffed {
		freeze(id, false)
	}
	placeShip(c, "")
	return wm
}

func bgTravel(t *testing.T, wm *WorldManager, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if err := wm.Travel(id); err != nil {
			t.Fatalf("travel %s: %v", id, err)
		}
	}
}

// bgAway puts the player in orbit of "live" with staffed planets away.
func bgAway(t *testing.T, away ...string) (*WorldManager, *MainState) {
	t.Helper()
	wm := bgWorld(t, append([]string{"live"}, away...))
	bgTravel(t, wm, away...)
	bgTravel(t, wm, "live")
	return wm, wm.Current()
}
