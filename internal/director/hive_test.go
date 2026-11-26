package director

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

const hiveColony = "hive:test"

// hiveDirSite is a 41x41 floor of lichen with its centre at (20, 20), a
// pool of biomass, pods maturing into a Viner beside the centre, and the
// given workers (type "viner", "hive_guard", ...); its table is the hive's
// with only rungs (by id), or the whole of it with none.
func hiveDirSite(t *testing.T, workers []string, pods int, biomass int, rungs ...string) (*Site, *fakeOrders) {
	t.Helper()
	d := campaign.LoadFactionData().Doctrine("hive")
	if d == nil || d.Settlement == nil {
		t.Fatal("no hive settlement block")
	}
	lvl := world.NewLevel(41, 41, 1)
	lvl.AllocTerrain()
	for x := 0; x < 41; x++ {
		for y := 0; y < 41; y++ {
			lvl.SetFloor(x, y, 0, "hive_resin", 0)
		}
	}
	for i, typ := range workers {
		ht := d.Types[typ]
		bp := map[string]string{"crawler": "xeno_crew", "flier": "troid_crew"}[ht.Morph]
		e, err := factory.Create(bp, 16+i, 23, 0)
		if err != nil {
			t.Fatal(err)
		}
		e.AddComponent(&components.SettlementComponent{Name: hiveColony})
		e.AddComponent(&components.WorkerComponent{Role: ht.Role})
		k := components.KinOf(e)
		k.Type, k.Settlement = typ, hiveColony
		lvl.AddEntity(e)
	}
	for i := 0; i < pods; i++ {
		e, _ := factory.Create("hive_pod", 18+i, 19, 0)
		components.KinOf(e).Settlement = hiveColony
		components.KinOf(e).Type = "viner"
		components.PodOf(e).From, components.PodOf(e).Into = "crawler", "viner"
		lvl.AddEntity(e)
	}
	pool, _ := factory.Create("biomass_pool", 2, 2, 0)
	sc := pool.GetComponent(components.Storage).(*components.StorageComponent)
	sc.OwnedBy = hiveColony
	if biomass > 0 {
		it, _ := factory.Create("biomass", 0, 0, 0)
		it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = biomass
		sc.AddItem(it)
	}
	lvl.AddEntity(pool)
	ds := *d.Settlement
	dir := *ds.Director
	if len(rungs) > 0 {
		dir.Priorities = nil
		for _, p := range d.Settlement.Director.Priorities {
			for _, r := range rungs {
				if p.ID == r {
					dir.Priorities = append(dir.Priorities, p)
				}
			}
		}
	}
	ds.Director = &dir
	s := &Site{Level: lvl, Colony: hiveColony, CX: 20, CY: 20, CZ: 0, Tasks: &task.TaskScheduler{},
		Doctrine: &ds, CrewCap: 20, Hostile: true, Enemy: colony, Aggression: d.Aggression,
		TypeMix: d.TypeMix(1, nil, nil), Structures: d.Stages[1].Structures, Stage: 1,
		Launcher: d.Level.Launcher, ShotPop: d.Mobility.ShotPop, Economy: d.EconomyTypes(),
		Types: d.Types, PodFloor: d.Settlement.Pod.Floor}
	s.MatureOK = func(from, into string) bool { return d.CanMature(from, into, s.Known, 0) }
	o := &fakeOrders{s: s}
	s.Orders = o
	return s, o
}

func logHas(o *fakeOrders, prefix string) int {
	n := 0
	for _, l := range o.log {
		if strings.HasPrefix(l, prefix) {
			n++
		}
	}
	return n
}

// Short of Viners, the viner rung matures the idle Crawler nearest the
// centre into one where it stands; with the Viners at min + share, it does
// not; a pod maturing into a Viner counts as one; with no Crawler, nothing.
func TestHiveVinersFirst(t *testing.T) {
	s, o := hiveDirSite(t, []string{"crawler", "hive_guard", "hive_guard"}, 0, 20, "viners")
	New(1).Plan(s, 0)
	if logHas(o, "mature:viner:16,23") != 1 {
		t.Fatalf("orders %v, want the crawler matured where it stands", o.log)
	}
	s, o = hiveDirSite(t, []string{"crawler", "viner", "viner", "viner", "viner"}, 0, 20, "viners")
	New(1).Plan(s, 0)
	if len(o.log) != 0 {
		t.Errorf("viners enough (4 of want 2 + 0.35 x 5): %v", o.log)
	}
	s, o = hiveDirSite(t, []string{"crawler", "viner"}, 3, 20, "viners")
	New(1).Plan(s, 0)
	if len(o.log) != 0 {
		t.Errorf("three pods maturing into viners count: %v", o.log)
	}
	s, o = hiveDirSite(t, []string{"hive_guard"}, 0, 20, "viners")
	New(1).Plan(s, 0)
	if len(o.log) != 0 {
		t.Errorf("no crawler, still ordered: %v", o.log)
	}
	s, o = hiveDirSite(t, []string{"crawler", "hive_guard", "hive_guard"}, 0, 1, "viners")
	New(1).Plan(s, 0)
	if len(o.log) != 0 {
		t.Errorf("a pod's feed (2) not covered by the stock (1): %v", o.log)
	}
}

// The brood rung matures toward the stage's mix, among what may be matured
// now: with the guard graft known, a Slasher into a Hive Guard; the ranged
// line's rung puts its pods on the ring.
func TestHiveBroodFollowsTheMix(t *testing.T) {
	d := campaign.LoadFactionData().Doctrine("hive")
	s, o := hiveDirSite(t, []string{"viner", "viner", "viner", "slasher", "slasher", "crawler", "crawler"}, 0, 40, "brood")
	s.Known = []string{"hive_guard_graft"}
	s.TypeMix = d.TypeMix(1, nil, s.Known)
	New(1).Plan(s, 0)
	if logHas(o, "mature:hive_guard:") != 1 {
		t.Fatalf("orders %v, want a slasher matured into a guard", o.log)
	}
	s, o = hiveDirSite(t, []string{"viner", "viner", "viner", "viner", "crawler", "crawler", "crawler"}, 0, 40, "line")
	s.Known = []string{"hive_spitter_graft"}
	s.TypeMix = d.TypeMix(1, nil, s.Known)
	New(1).Plan(s, 0)
	if len(o.log) != 1 || !strings.HasPrefix(o.log[0], "mature:spitter:") {
		t.Fatalf("orders %v, want a crawler matured into a spitter", o.log)
	}
	var x, y int
	if _, err := fmt.Sscanf(o.log[0], "mature:spitter:%d,%d", &x, &y); err != nil || max(absI(x-20), absI(y-20)) != 5 {
		t.Errorf("spitter pod at %d,%d: want the ring 5 out", x, y)
	}
}

// With the Mother Plant gone, a Lobber matures into a new one at the centre
// without its research; with one standing, not.
func TestHiveReplacesItsMother(t *testing.T) {
	s, o := hiveDirSite(t, []string{"lobber", "viner"}, 0, 40, "mother")
	New(1).Plan(s, 0)
	if logHas(o, "mature:mother_plant:20,20") != 1 {
		t.Fatalf("orders %v, want the lobber rooted at the centre", o.log)
	}
	s, o = hiveDirSite(t, []string{"lobber", "mother_plant"}, 0, 40, "mother")
	New(1).Plan(s, 0)
	if len(o.log) != 0 {
		t.Errorf("a Mother Plant stands: %v", o.log)
	}
}

// stage_min gates the chamber and the spire; the Hive Node waits for the
// cap.
func TestHiveStageMin(t *testing.T) {
	s, o := hiveDirSite(t, []string{"viner", "viner"}, 0, 100, "chamber", "spire")
	o.instant = true
	s.Stage = 0
	New(1).Plan(s, 0)
	if len(o.log) != 0 {
		t.Errorf("a brood built %v", o.log)
	}
	s.Stage = 1
	New(1).Plan(s, 0)
	if logHas(o, "build:evolution_chamber") != 1 || logHas(o, "build:egg_launcher") != 0 {
		t.Errorf("a nest built %v: want the chamber, not the spire", o.log)
	}
	s.Stage = 2
	New(1).Plan(s, 100)
	if logHas(o, "build:egg_launcher") != 1 {
		t.Errorf("a hive built %v: want the spire", o.log)
	}
	workers := make([]string, 40)
	for i := range workers {
		workers[i] = "viner"
	}
	// A Hive Node only while the bodies stand at the spawn cap, below the
	// site's capacity.
	s, o = hiveDirSite(t, workers, 0, 200, "nodes")
	o.instant = true
	s.SpawnCap, s.Bodies, s.CrewCap = 10, 9, 30
	New(1).Plan(s, 0)
	if logHas(o, "build:hive_node") != 0 {
		t.Errorf("a node below the cap: %v", o.log)
	}
	s.Bodies = 10
	New(1).Plan(s, 100)
	if logHas(o, "build:hive_node") != 1 {
		t.Errorf("no node at the cap: %v", o.log)
	}
	s.SpawnCap, s.CrewCap = 30, 30
	o.log = nil
	New(1).Plan(s, 200)
	if logHas(o, "build:hive_node") != 0 {
		t.Errorf("a node past the site's capacity: %v", o.log)
	}
}

// The guard rung keeps warriors at the share and sets every guard on a
// hostile inside the radius; with none, idle guards walk to their posts.
func TestHiveGuard(t *testing.T) {
	s, o := hiveDirSite(t, []string{"viner", "hive_guard", "hive_guard"}, 0, 0, "guard")
	New(1).Plan(s, 0)
	if logHas(o, "move:") != 2 {
		t.Errorf("orders %v: want both guards to their posts", o.log)
	}
	s, o = hiveDirSite(t, []string{"viner", "hive_guard", "hive_guard"}, 0, 0, "guard")
	c, _ := factory.Create("colonist", 26, 20, 0)
	c.AddComponent(&components.SettlementComponent{Name: colony})
	c.AddComponent(&components.WorkerComponent{})
	s.Level.AddEntity(c)
	New(1).Plan(s, 0)
	if logHas(o, "send:colonist") != 2 {
		t.Errorf("orders %v: want both guards on the colonist inside the radius", o.log)
	}
	s.Level.PlaceEntity(39, 39, 0, c)
	o.log = nil
	New(1).Plan(s, 30)
	if logHas(o, "send:") != 0 {
		t.Errorf("a colonist beyond the radius drew %v", o.log)
	}
}

// The launch rung sends the shot's bodies, drones first, to the spire only
// on a day the launcher would fire.
func TestHiveLaunchWalksToTheSpire(t *testing.T) {
	s, o := hiveDirSite(t, []string{"hive_guard", "viner", "scythe", "viner", "viner"}, 0, 0, "launch")
	spire, _ := factory.Create("egg_launcher", 24, 24, 0)
	s.Level.AddEntity(spire)
	New(1).Plan(s, 0)
	if len(o.log) != 0 {
		t.Errorf("not ready, still walked: %v", o.log)
	}
	s.LaunchReady = true
	New(1).Plan(s, 30)
	if logHas(o, "move:") != s.ShotPop {
		t.Fatalf("orders %v: want %d to the spire", o.log, s.ShotPop)
	}
	for _, l := range o.log {
		var x, y int
		if _, err := fmtSscanf(l, &x, &y); err == nil && (absI(x-24) > 3 || absI(y-24) > 3) {
			t.Errorf("%s: not within 3 of the spire", l)
		}
	}
}

// A patrolling scout that sees the player's colonist records contact; the
// raid waits for it.
func TestHivePatrolContactAndRaid(t *testing.T) {
	s, o := hiveDirSite(t, []string{"scythe", "hive_guard", "hive_guard", "hive_guard", "hive_guard", "hive_guard", "viner", "viner"}, 0, 0, "scythes", "raid")
	c, _ := factory.Create("colonist", 36, 36, 0)
	c.AddComponent(&components.SettlementComponent{Name: colony})
	c.AddComponent(&components.WorkerComponent{})
	s.Level.AddEntity(c)
	d := New(1)
	d.Plan(s, 0)
	if Contact(s.Level, hiveColony) || logHas(o, "send:") > 0 {
		t.Fatalf("contact %v, raid %v before a scout saw anything", Contact(s.Level, hiveColony), o.log)
	}
	if logHas(o, "move:") == 0 {
		t.Error("the scout was not sent on patrol")
	}
	var scout *ecs.Entity
	for _, e := range s.Level.Entities {
		if components.KinOf(e) != nil && components.KinOf(e).Type == "scythe" {
			scout = e
		}
	}
	s.Level.PlaceEntity(32, 34, 0, scout)
	d.Plan(s, 6000)
	if !Contact(s.Level, hiveColony) {
		t.Fatal("a scout 4 tiles from the colonist saw nothing")
	}
	if logHas(o, "send:colonist") == 0 {
		t.Errorf("orders %v: no raid after contact", o.log)
	}
}

// Excavate digs only when the resin rung has no floor left to lay on.
func TestHiveExcavate(t *testing.T) {
	s, o := hiveDirSite(t, []string{"viner", "slasher"}, 0, 0, "lichen", "excavate")
	New(1).Plan(s, 0)
	if logHas(o, "dig") != 0 {
		t.Errorf("dug with resin to spread: %v", o.log)
	}
	// Every floor already resin, and rock round a small hollow.
	s, o = hiveDirSite(t, []string{"viner", "slasher"}, 0, 0, "lichen", "excavate")
	for x := 0; x < 41; x++ {
		for y := 0; y < 41; y++ {
			if absI(x-20) > 3 || absI(y-20) > 3 {
				s.Level.SetMiddle(x, y, 0, "dungeon_wall", 0)
			}
		}
	}
	for _, e := range s.Level.Entities {
		if e.HasComponent(components.Worker) {
			s.Level.PlaceEntity(20, 21, 0, e)
		}
	}
	New(1).Plan(s, 0)
	if logHas(o, "dig") == 0 {
		t.Errorf("orders %v: no dig with nothing left to lay resin on", o.log)
	}
}

// The hive hunts any creature not of its own faction, by its biomass
// stock; its own wild kin are never prey.
func TestHiveHuntsForBiomass(t *testing.T) {
	s, o := hiveDirSite(t, []string{"scythe", "viner"}, 0, 0, "hunt")
	critter, err := factory.Create("xeno_stage2", 25, 20, 0) // wild kin: same faction
	if err != nil {
		t.Fatal(err)
	}
	s.Level.AddEntity(critter)
	New(1).Plan(s, 0)
	if logHas(o, "attack:") != 0 {
		t.Fatalf("hunted its own kind: %v", o.log)
	}
	yeti, err := factory.Create("yeti", 26, 20, 0)
	if err != nil {
		t.Skip("no yeti blueprint")
	}
	s.Level.AddEntity(yeti)
	New(1).Plan(s, 30)
	if logHas(o, "attack:yeti") != 1 {
		t.Errorf("orders %v: want the yeti hunted", o.log)
	}
}

// keep the task_requests and rlcomponents imports honest for helpers.
var _ = task_requests.MoveAction
var _ = rlcomponents.Dead

func absI(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// fmtSscanf reads a "move:x,y" log line.
func fmtSscanf(l string, x, y *int) (int, error) {
	return fmt.Sscanf(l, "move:%d,%d", x, y)
}

// The walls rung builds plant walls on the ring 7 out from the centre, once
// their research is known, up to the stage's count.
func TestHiveWallsRing(t *testing.T) {
	s, o := hiveDirSite(t, []string{"slasher", "viner"}, 0, 100, "walls")
	o.instant = true
	New(1).Plan(s, 0)
	if logHas(o, "build:plant_wall") != 0 {
		t.Fatalf("walls before their research: %v", o.log)
	}
	s.Known = []string{"hive_plant_walls"}
	for tick := 0; tick < 20; tick++ {
		New(1).Plan(s, tick*30)
	}
	if n := logHas(o, "build:plant_wall"); n != s.Structures["plant_wall"] {
		t.Errorf("%d walls, the nest's count is %d", n, s.Structures["plant_wall"])
	}
	for _, e := range s.Level.StaticEntities {
		if e.Blueprint == "plant_wall" {
			x, y, _, _ := pos(e)
			if cheb(x-20, y-20) != 7 {
				t.Errorf("a wall at %d,%d, off the ring", x, y)
			}
		}
	}
}
