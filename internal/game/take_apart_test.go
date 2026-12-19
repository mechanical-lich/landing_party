package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/objective"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/takeapart"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/tutorial"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Taking things apart, stage 1 (docs/brainstorm/dismantling_plan.md;
// docs/developer/take_apart.md).

// freeSpot is a free floor tile on lvl's deck z where a w x h fixture
// centred on it stands clear of walls, entities and the tiles in used.
func freeSpot(lvl *world.Level, z, w, h int, used map[[2]int]bool) (int, int, bool) {
	for y := 2; y < lvl.GetHeight()-2; y++ {
		for x := 2; x < lvl.GetWidth()-2; x++ {
			ok := true
			for dx := -1; dx <= w && ok; dx++ { // a ring round it too, so fixtures never touch
				for dy := -1; dy <= h && ok; dy++ {
					tx, ty := x-w/2+dx, y-h/2+dy
					t := lvl.GetTilePtr(tx, ty, z)
					if t == nil || t.Floor.IsEmpty() || used[[2]int{tx, ty}] || lvl.GetEntityAt(tx, ty, z) != nil ||
						workerai.InVacuum(lvl, tx, ty, z) {
						ok = false
						break
					}
					if !t.Middle.IsEmpty() && world.TileDefinitions[t.Middle.Type].Solid {
						ok = false
					}
				}
			}
			if ok {
				for dx := -1; dx <= w; dx++ {
					for dy := -1; dy <= h; dy++ {
						used[[2]int{x - w/2 + dx, y - h/2 + dy}] = true
					}
				}
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// placeFixture puts a fixture of bp at (x, y, z) on lvl, built by owner.
func placeFixture(t *testing.T, lvl *world.Level, bp string, x, y, z int, owner string) *ecs.Entity {
	t.Helper()
	e, err := factory.Create(bp, x, y, z)
	if err != nil {
		t.Fatalf("create %s: %v", bp, err)
	}
	if owner != "" {
		components.MarkBuilt(e, owner)
		if e.HasComponent(components.Storage) {
			e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = owner
		}
	}
	lvl.AddEntity(e)
	return e
}

// fixtureOnLevel reports whether e is in either of lvl's lists or its index.
func fixtureOnLevel(lvl *world.Level, e *ecs.Entity) bool {
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, o := range list {
			if o == e {
				return true
			}
		}
	}
	for _, tl := range workerai.Footprint(e) {
		var buf []*ecs.Entity
		lvl.GetEntitiesAt(tl[0], tl[1], tl[2], &buf)
		for _, o := range buf {
			if o == e {
				return true
			}
		}
	}
	return false
}

// looseAt counts the loose things of bp on (x, y, z).
func looseAt(lvl *world.Level, bp string, x, y, z int) int {
	var buf []*ecs.Entity
	lvl.GetEntitiesAt(x, y, z, &buf)
	n := 0
	for _, e := range buf {
		if e.Blueprint != bp {
			continue
		}
		if e.HasComponent(components.Material) {
			n += e.GetComponent(components.Material).(*components.MaterialComponent).Quantity
		} else {
			n++
		}
	}
	return n
}

// buildEntities is every fixture entry of build.json, in name order.
func buildEntities(t *testing.T) map[string]construction.Buildable {
	t.Helper()
	raw, err := os.ReadFile("data/build.json")
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]construction.Buildable{}
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	out := map[string]construction.Buildable{}
	for k, b := range all {
		if b.IsEntity && (b.Type == "" || b.Type == k) {
			out[k] = b // an entry placing another's blueprint (the new FTL drive) is walked under that one
		}
	}
	return out
}

// shipProtectedWant is what the walk expects refused aboard, and why.
var shipProtectedWant = map[string]string{
	"ftl_drive":         "flies",
	"transit_shield":    "shields",
	"teleporter":        "hold",
	"fuel_tank":         "fuel",
	"gate_controls":     "gate",
	"station_generator": "powers",
	"relay_pylon":       "never built", // deploy only: no build order, no cost
	"ftl_drive_down":    "flies",
}

// Every fixture build.json lists, placed aboard and taken apart: the
// protected ones refused with their reason; every other goes from the
// level and its index, what was stored in it and what was delivered to an
// order at it lies on its tile, the orders at it and the hauls to it are
// ended, a bed's owner and a person's known bed point at nothing, a room
// it named is named by what is left, a trough's pen is gone, and what came
// back is never more than its cost. A fixture added to build.json later is
// walked too.
func TestTakeApartEveryBuildable(t *testing.T) {
	useRealCosts(t)
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	ms, lvl := sh.ms, sh.level()
	owner := sh.name()
	st := settlement.Settlements[owner]
	z := ship.HullDeck
	person := sh.colonists()[0]
	pwc := person.GetComponent(components.Worker).(*components.WorkerComponent)
	builds := buildEntities(t)
	names := make([]string, 0, len(builds))
	for k := range builds {
		names = append(names, k)
	}
	sort.Strings(names)
	taken := 0
	for _, bp := range names {
		t.Run(bp, func(t *testing.T) {
			probe, err := factory.Create(bp, 0, 0, 0)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			w, h := 1, 1
			if probe.HasComponent(rlcomponents.Size) {
				sc := probe.GetComponent(rlcomponents.Size).(*rlcomponents.SizeComponent)
				w, h = max(1, sc.Width), max(1, sc.Height)
			}
			x, y, ok := freeSpot(lvl, z, w, h, map[[2]int]bool{})
			if !ok {
				t.Fatal("no free spot aboard")
			}
			e := placeFixture(t, lvl, bp, x, y, z, owner)
			defer func() {
				if fixtureOnLevel(lvl, e) {
					lvl.RemoveEntity(e)
				}
				for _, it := range append([]*ecs.Entity(nil), lvl.Entities...) {
					if it != nil && (it.HasComponent(rlcomponents.Item) || it.HasComponent(components.Material)) {
						if px, py, pz, ok := entityXYZ(it); ok && px == x && py == y && pz == z {
							lvl.RemoveEntity(it)
						}
					}
				}
			}()
			if want, ok := shipProtectedWant[bp]; ok {
				why := ms.takeApartWhy(e)
				if !strings.Contains(why, want) {
					t.Fatalf("refused %q, want a reason with %q", why, want)
				}
				return
			}
			if why := ms.takeApartWhy(e); why != "" {
				t.Fatalf("refused aboard: %s", why)
			}
			// What points at it.
			if e.HasComponent(components.Storage) {
				sc := e.GetComponent(components.Storage).(*components.StorageComponent)
				it, _ := factory.Create("metal", 0, 0, 0)
				it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 3
				sc.Items = append(sc.Items, it)
				st.Tasks.AddTask(&task.Task{Action: task_requests.RetrieveAction, X: 1, Y: 1, Z: z,
					Data: task_requests.RetrieveRequest{Dest: e}})
				pwc.DropOffDestEntity = e
			}
			if b := e.HasComponent(components.Bed); b {
				bc := e.GetComponent(components.Bed).(*components.BedComponent)
				bc.Owner, bc.OwnerName = components.EnsureStableID(person), "Someone"
				nc := person.GetComponent(components.Needs).(*components.NeedsComponent)
				nc.LastBedX, nc.LastBedY, nc.LastBedZ, nc.HasKnownBed = x, y, z, true
			}
			queued := &task.Task{Action: task_requests.CraftAction, X: x, Y: y, Z: z,
				Data: task_requests.CraftRequest{WorkbenchX: x, WorkbenchY: y, WorkbenchZ: z, Required: 5,
					Delivered: map[string]int{"crystal": 2}}}
			st.Tasks.AddTask(queued)
			if !orderTakeApart(st, e) || !orderTakeApart(st, e) {
				t.Fatal("not ordered")
			}
			if n := countTakeApart(st); n != 1 {
				t.Fatalf("%d take-aparts open, want one", n)
			}
			var dept string
			var room ship.Room
			if ss := components.ShipStationOf(e); ss != nil && ss.Department != "" {
				if r, ok := sh.hull().RoomOf(x, y); ok {
					room, dept = r, ss.Department
				}
			}
			deptBefore := 0
			if dept != "" {
				deptBefore = departmentCount(lvl, room, z, dept)
			}
			cost := builds[bp].Cost
			got := workerai.TakeApart(lvl, e, owner, workerai.OwnShare(owner))
			taken++
			if fixtureOnLevel(lvl, e) {
				t.Fatal("still on the level")
			}
			for k, n := range got {
				if n > cost[k] {
					t.Errorf("gave %d %s of a cost of %d", n, k, cost[k])
				}
				if have := looseAt(lvl, k, x, y, z); have < n {
					t.Errorf("%d %s on the tile, %d came back", have, k, n)
				}
			}
			if looseAt(lvl, "crystal", x, y, z) < 2 {
				t.Error("what was delivered to the bench's order is not on the tile")
			}
			for _, tk := range st.Tasks.GetTasks() {
				if tk.Completed {
					continue
				}
				if tk.X == x && tk.Y == y && tk.Z == z {
					t.Errorf("a %s order is still queued at it", tk.Action)
				}
				if r, ok := tk.Data.(task_requests.RetrieveRequest); ok && r.Dest == e {
					t.Error("a haul to it is still queued")
				}
			}
			if !queued.Completed {
				t.Error("the order at it was not ended")
			}
			if e.HasComponent(components.Storage) {
				if looseAt(lvl, "metal", x, y, z) < 3 {
					t.Error("what was stored in it is not on the tile")
				}
				if pwc.DropOffDestEntity == e {
					t.Error("a haul still heads for it")
				}
			}
			if e.HasComponent(components.Bed) && bedOwnedBy(lvl, components.EnsureStableID(person)) {
				t.Error("a bed is still owned by its sleeper")
			}
			if dept != "" && departmentCount(lvl, room, z, dept) != deptBefore-1 {
				t.Errorf("the room still counts it in %s", dept)
			}
			if components.TroughOf(e) != nil {
				for _, p := range levelPens(lvl) {
					if p.trough == e {
						t.Error("its pen is still found")
					}
				}
			}
		})
	}
	if taken < 150 {
		t.Errorf("only %d fixtures taken apart of %d", taken, len(names))
	}
	pwc.DropOffDestEntity = nil
}

func countTakeApart(st *settlement.Settlement) int {
	n := 0
	for _, tk := range st.Tasks.GetTasks() {
		if !tk.Completed && tk.Action == task_requests.TakeApartAction {
			n++
		}
	}
	return n
}

// departmentCount counts the stations of dept standing in r.
func departmentCount(lvl *world.Level, r ship.Room, z int, dept string) int {
	n := 0
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if ss := components.ShipStationOf(e); ss != nil && ss.Department == dept {
				if x, y, ez, ok := entityXYZ(e); ok && ez == z && r.In(x, y) {
					n++
				}
			}
		}
	}
	return n
}

// bedOwnedBy reports whether any bed on lvl is id's.
func bedOwnedBy(lvl *world.Level, id string) bool {
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e != nil && e.HasComponent(components.Bed) && e.GetComponent(components.Bed).(*components.BedComponent).Owner == id {
				return true
			}
		}
	}
	return false
}

// Each unit comes back on its own roll at the share: never more than the
// cost, about the share of it over many fixtures, the same every time for
// one fixture (a reload cannot roll it again), and no draw of the game's
// own random source.
func TestTakeApartShare(t *testing.T) {
	cost := map[string]int{"metal": 6, "crystal": 2, "machine_parts": 1, "circuits": 1}
	total, back := 0, 0
	for i := 0; i < 2000; i++ {
		id := fmt.Sprintf("%016x", i*7919)
		got := takeapart.Roll(id, cost, 0.75)
		for k, n := range got {
			if n > cost[k] {
				t.Fatalf("%s gave %d %s of %d", id, n, k, cost[k])
			}
			back += n
		}
		for _, n := range cost {
			total += n
		}
		if again := takeapart.Roll(id, cost, 0.75); fmt.Sprint(again) != fmt.Sprint(got) {
			t.Fatalf("%s rolled %v then %v", id, got, again)
		}
	}
	if share := float64(back) / float64(total); share < 0.72 || share > 0.78 {
		t.Errorf("share %.3f over 2000 fixtures, want about 0.75", share)
	}
	half, units, zeros := 0, 0, 0
	for i := 0; i < 2000; i++ {
		got := takeapart.Roll(fmt.Sprintf("h%d", i), map[string]int{"circuits": 1, "metal": 4}, 0.5)
		half += got["circuits"] + got["metal"]
		units += 5
		if got["circuits"] == 0 {
			zeros++
		}
	}
	if share := float64(half) / float64(units); share < 0.47 || share > 0.53 {
		t.Errorf("share %.3f at half, want about 0.5", share)
	}
	if zeros == 0 || zeros == 2000 {
		t.Errorf("a cost of one circuit came back as none %d times of 2000", zeros)
	}
	if got := takeapart.Roll("x", cost, 1); fmt.Sprint(got) != fmt.Sprint(cost) {
		t.Errorf("share 1 gave %v", got)
	}
	if got := takeapart.Roll("x", cost, 0); len(got) != 0 {
		t.Errorf("share 0 gave %v", got)
	}
	seedGlobalRand(t, 42)
	before := rand.Int63()
	seedGlobalRand(t, 42)
	takeapart.Roll("y", cost, 0.75)
	if after := rand.Int63(); after != before {
		t.Error("the roll drew from the game's random source")
	}
	if w := takeapart.Work(20); w != 10 {
		t.Errorf("work for a build of 20: %d, want 10", w)
	}
	if w := takeapart.Work(1); w < 1 {
		t.Errorf("work for a build of 1: %d", w)
	}
}

// A store full to its capacity sets everything down on its tile.
func TestTakeApartFullStore(t *testing.T) {
	useRealCosts(t)
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	lvl := sh.level()
	x, y, _ := freeSpot(lvl, ship.HullDeck, 1, 1, map[[2]int]bool{})
	e := placeFixture(t, lvl, "storage_locker", x, y, ship.HullDeck, sh.name())
	sc := e.GetComponent(components.Storage).(*components.StorageComponent)
	sc.Capacity = 3 // full at three stacks
	want := map[string]int{}
	for i := 0; sc.HasRoom() && i < 100; i++ {
		bp := []string{"metal", "crystal", "stone", "metal_ore"}[i%4]
		it, _ := factory.Create(bp, 0, 0, 0)
		it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 5
		if !sc.AddItem(it) {
			break
		}
		want[bp] += 5
	}
	if sc.HasRoom() {
		t.Fatal("the locker never filled")
	}
	got := workerai.TakeApart(lvl, e, sh.name(), 0)
	if len(got) != 0 {
		t.Errorf("share 0 gave %v", got)
	}
	for bp, n := range want {
		if have := looseAt(lvl, bp, x, y, ship.HullDeck); have != n {
			t.Errorf("%d %s on the tile, %d were stored", have, bp, n)
		}
	}
}

// A fixture in use waits: a bed someone sleeps in, a pod with a sleeper, a
// bench someone works at, a store someone hauls to. The order is not taken
// while it is, and the hover's waiting line says why; free again, it is
// taken.
func TestTakeApartWaitsWhileInUse(t *testing.T) {
	useRealCosts(t)
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	ms, lvl := sh.ms, sh.level()
	z := ship.HullDeck
	st := ms.MainSettlement
	person := sh.colonists()[0]
	wc := person.GetComponent(components.Worker).(*components.WorkerComponent)
	used := map[[2]int]bool{}

	// A pod with someone asleep in it: one of the ship's.
	var pod *ecs.Entity
	for _, p := range sh.pods() {
		if components.StasisPodOf(p).Sleeper != nil {
			pod = p
		}
	}
	if pod == nil {
		t.Fatal("no sleeper aboard")
	}
	orderTakeApart(st, pod)
	if why := taskWaiting(lvl, st.Name, "aboard", takeApartTask(st, pod)); !strings.Contains(why, "asleep") {
		t.Errorf("pod: waiting %q", why)
	}

	cases := []struct {
		bp, want string
		use      func(e *ecs.Entity, x, y int) func()
	}{
		{"bed", "resting", func(e *ecs.Entity, x, y int) func() {
			wc.CurrentTask = &task.Task{Action: task_requests.SleepAction, X: x, Y: y, Z: z,
				Data: &task_requests.SleepRequest{X: x, Y: y, Z: z, Required: 10}}
			return func() { wc.CurrentTask = nil }
		}},
		{"basic_workbench", "working", func(e *ecs.Entity, x, y int) func() {
			wc.CurrentTask = &task.Task{Action: task_requests.CraftAction, X: x, Y: y, Z: z,
				Data: task_requests.CraftRequest{WorkbenchX: x, WorkbenchY: y, WorkbenchZ: z, Required: 10}}
			return func() { wc.CurrentTask = nil }
		}},
		{"storage_locker", "hauling", func(e *ecs.Entity, x, y int) func() {
			wc.DropOffDestEntity = e
			return func() { wc.DropOffDestEntity = nil }
		}},
		{"treatment_bed", "on it", func(e *ecs.Entity, x, y int) func() {
			px, py, pz, _ := entityXYZ(person)
			lvl.PlaceEntity(x, y, z, person)
			return func() { lvl.PlaceEntity(px, py, pz, person) }
		}},
	}
	for _, c := range cases {
		x, y, ok := freeSpot(lvl, z, 1, 2, used)
		if !ok {
			t.Fatal("no free spot")
		}
		e := placeFixture(t, lvl, c.bp, x, y, z, sh.name())
		orderTakeApart(st, e)
		tk := takeApartTask(st, e)
		free := c.use(e, x, y)
		if why := workerai.TakeApartWaiting(lvl, tk); !strings.Contains(why, c.want) {
			t.Errorf("%s: waiting %q, want %q", c.bp, why, c.want)
		}
		if why := taskWaiting(lvl, st.Name, "aboard", tk); !strings.Contains(why, c.want) {
			t.Errorf("%s: hover waiting %q, want %q", c.bp, why, c.want)
		}
		free()
		if why := workerai.TakeApartWaiting(lvl, tk); why != "" {
			t.Errorf("%s: still waits when free: %q", c.bp, why)
		}
	}
}

// A vat or plot with something growing in it, and a trough or gate whose
// pen holds animals, warn on the first click and are ordered on the
// second; a drag box skips them. Empty, they are ordered at once.
func TestTakeApartWarnsOfWhatIsLost(t *testing.T) {
	useRealCosts(t)
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	ms, lvl := sh.ms, sh.level()
	st := ms.MainSettlement
	z := ship.HullDeck
	tool := ms.cursorTools[gui.CursorModeTakeApart].(*takeApartTool)
	used := map[[2]int]bool{}

	x, y, _ := freeSpot(lvl, z, 1, 1, used)
	vat := placeFixture(t, lvl, "algae_vat", x, y, z, sh.name())
	if w := takeApartWarning(lvl, vat); w != "" {
		t.Errorf("an empty vat warns %q", w)
	}
	components.VatOf(vat).Grown = 100
	if w := takeApartWarning(lvl, vat); !strings.Contains(w, "algae") {
		t.Errorf("a growing vat warns %q", w)
	}
	tool.Hover(x, y, z)
	if !strings.Contains(ms.contextBody, "Click twice") {
		t.Errorf("a growing vat's hover: %q", ms.contextBody)
	}
	tool.Click(x, y, z)
	if takeApartOrdered(st, vat) {
		t.Fatal("ordered on the first click")
	}
	if !strings.HasPrefix(ms.contextTitle, "Click again to take apart") {
		t.Errorf("after the first click the hover reads %q", ms.contextTitle)
	}
	tool.box(x-1, x+1, y-1, y+1, z)
	if takeApartOrdered(st, vat) {
		t.Fatal("a drag box ordered a growing vat")
	}
	tool.Click(x, y, z)
	tool.Click(x, y, z)
	if !takeApartOrdered(st, vat) {
		t.Fatal("not ordered on the second click")
	}

	px, py, _ := freeSpot(lvl, z, 1, 1, used)
	plot := placeFixture(t, lvl, "grow_tray", px, py, z, sh.name())
	v := components.VatOf(plot)
	v.Crop, v.Sown = "fruit_vine", true
	if w := takeApartWarning(lvl, plot); !strings.Contains(w, "fruit vine") {
		t.Errorf("a sown tray warns %q", w)
	}

	trough, gate := shipPen(t, wm)
	if w := takeApartWarning(lvl, trough); w != "" {
		t.Errorf("an empty pen's trough warns %q", w)
	}
	sp := lives.Get().Farm.AnimalByID("critter")
	tx, ty, _, _ := entityXYZ(trough)
	var animal *ecs.Entity
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if lvl.GetEntityAt(tx+d[0], ty+d[1], z) == nil {
			animal, _ = factory.Create("critter", tx+d[0], ty+d[1], z)
			workerai.KeepAnimal(animal, sp, "")
			lvl.AddEntity(animal)
			break
		}
	}
	forgetPens(lvl)
	if w := takeApartWarning(lvl, trough); !strings.Contains(w, "loose") {
		t.Errorf("a pen's trough warns %q", w)
	}
	g := lvl.GetEntityAt(gate[0], gate[1], z)
	if w := takeApartWarning(lvl, g); !strings.Contains(w, "loose") {
		t.Errorf("a pen's gate warns %q", w)
	}
	components.MarkBuilt(trough, sh.name())
	workerai.TakeApart(lvl, trough, sh.name(), 1)
	if n := len(levelPens(lvl)); n != 0 {
		t.Errorf("%d pens after the trough went", n)
	}
}

// Every protected kind is refused, with its reason, before anything
// else: what the ship needs to fly and keep people alive, a gate's
// controls, a station's generator, what waits for repair, a mission's or
// quest's things, the tutorial's while it runs, somebody else's, what was
// found on a site, a door holding the air in.
func TestTakeApartProtected(t *testing.T) {
	useRealCosts(t)
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	ms, lvl := sh.ms, sh.level()
	z := ship.HullDeck
	var last *ecs.Entity // each placed fixture goes when the next is placed: the ship is small
	place := func(bp string) *ecs.Entity {
		if last != nil {
			lvl.RemoveEntity(last)
		}
		x, y, ok := freeSpot(lvl, z, 1, 1, map[[2]int]bool{})
		if !ok {
			t.Fatal("no free spot")
		}
		last = placeFixture(t, lvl, bp, x, y, z, sh.name())
		return last
	}
	refused := func(e *ecs.Entity, want string) {
		t.Helper()
		if why := ms.takeApartWhy(e); !strings.Contains(why, want) {
			t.Errorf("%s: %q, want a reason with %q", e.Blueprint, why, want)
		}
	}
	if d := sh.drive(); d != nil {
		refused(d, "flies")
	} else {
		t.Error("no drive aboard")
	}
	if s := sh.shield(); s != nil {
		refused(s, "shields")
	}
	if h := sh.beamHoldEntity(); h != nil && h.Blueprint == "teleporter" {
		refused(h, "hold")
	}
	refused(place("fuel_tank"), "fuel store")
	locker := place("storage_locker")
	if why := ms.takeApartWhy(locker); why != "" {
		t.Errorf("an empty locker aboard: %q", why)
	}
	fuel, _ := factory.Create("fuel", 0, 0, 0)
	locker.GetComponent(components.Storage).(*components.StorageComponent).AddItem(fuel)
	refused(locker, "fuel is in it")
	refused(place("gate_controls"), "gate")
	refused(place("gate_controls_dormant"), "gate")
	refused(place("station_generator"), "powers")
	refused(place("station_generator_broken"), "repaired")
	q := place("bench")
	q.AddComponent(&components.QuestTargetComponent{QuestID: "q"})
	refused(q, "quest")
	dp := place("bench")
	dp.AddComponent(&components.DatapadComponent{QuestID: "q"})
	refused(dp, "quest")
	other := place("bench")
	components.MarkBuilt(other, "Someone Else")
	if why := ms.takeApartWhy(other); why != "" {
		t.Errorf("a bench of a settlement with nobody left (a ruin's): %q", why)
	}
	livingSettlement(t, lvl, "Someone Else")
	refused(other, "belongs to")
	never := place("grave_marker")
	refused(never, "never built")

	// The tutorial's objects while it runs.
	bench := place("basic_workbench")
	if why := ms.takeApartWhy(bench); why != "" {
		t.Errorf("a workbench with no tutorial: %q", why)
	}
	prevTut := ms.campaign.Tutorial
	prevActive := activeTutorial
	t.Cleanup(func() { ms.campaign.Tutorial, activeTutorial = prevTut, prevActive })
	ms.campaign.Tutorial = &campaign.TutorialProgress{}
	activeTutorial = &tutorialBridge{def: tutorial.Definition{Steps: []tutorial.Step{
		{ID: "bench", Done: objective.Rule{Trigger: objective.TriggerStructureBuilt, Structure: "basic_workbench"}}}}}
	refused(bench, "tutorial")
	ms.campaign.Tutorial = &campaign.TutorialProgress{Done: true}
	if why := ms.takeApartWhy(bench); why != "" {
		t.Errorf("a workbench after the tutorial: %q", why)
	}

	// A door with space beside it (a breach), aboard: the player's call.
	door := place("airlock")
	dx, dy, _, _ := entityXYZ(door)
	if why := ms.takeApartWhy(door); why != "" {
		t.Errorf("an airlock between rooms: %q", why)
	}
	lvl.SetMiddle(dx+1, dy, z, workerai.BreachTile, 0)
	if why := ms.takeApartWhy(door); why != "" {
		t.Errorf("a door holding the air in (the player's choice, decision 6): %q", why)
	}
}

// On a site, the player's own build is theirs to take apart (the build
// handler marks what it places); a fixture with no mark (a ruin's here:
// no recorded decay) is found, at the share times found_unknown's factor;
// a living settlement's is refused. End to end, a worker takes a locker
// apart: what it held and what came back lie on its tile.
func TestTakeApartOnASite(t *testing.T) {
	useRealCosts(t)
	deterministicTaskStops(t)
	c := newE2EColony(t)
	ms, lvl := c.ms, c.ms.level
	if ms.aboardShip() {
		t.Fatal("the colony is aboard")
	}
	found := placeFixture(t, lvl, "storage_locker", 20, 4, 0, "")
	if why := ms.takeApartWhy(found); why != "" {
		t.Errorf("a found locker: %q", why)
	}
	if f := ms.takeApartFound(found); !f.Found || f.Station || f.Decay != takeapart.Get().UnknownDecay() {
		t.Errorf("a found locker with no place (a ruin's: a wreck's factors, decision 12): %+v", f)
	}
	other := placeFixture(t, lvl, "storage_locker", 22, 4, 0, "Rivals")
	livingSettlement(t, lvl, "Rivals")
	if why := ms.takeApartWhy(other); !strings.Contains(why, "belongs to") {
		t.Errorf("another settlement's locker: %q", why)
	}
	// The real build path marks what it places.
	ms.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.BuildAction, X: 6, Y: 2, Z: 0,
		Data: task_requests.BuildRequest{Type: "bench", X: 6, Y: 2, Z: 0, Required: 1, Delivered: map[string]int{"wood": 1}}})
	c.tickUntil(t, "the bench built", func() bool { return lvl.GetEntityAt(6, 2, 0) != nil })
	built := lvl.GetEntityAt(6, 2, 0)
	if components.BuiltBy(built) != c.name {
		t.Fatalf("the built bench is marked %q, not the colony's", components.BuiltBy(built))
	}
	if why := ms.takeApartWhy(built); why != "" {
		t.Errorf("the colony's own bench: %q", why)
	}
	mine := placeFixture(t, lvl, "storage_locker", 12, 2, 0, c.name)
	it, _ := factory.Create("stone", 0, 0, 0)
	it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = 4
	mine.GetComponent(components.Storage).(*components.StorageComponent).AddItem(it)
	if !orderTakeApart(ms.MainSettlement, mine) {
		t.Fatal("not ordered")
	}
	// In use (someone hauls to it), nobody takes the order.
	hauler := c.addColonist(t, 28, 4)
	hw := hauler.GetComponent(components.Worker).(*components.WorkerComponent)
	hw.DropOffDestEntity = mine
	hauler.GetComponent(components.Worker).(*components.WorkerComponent).AllowedTasks = []task.TaskAction{task_requests.MoveAction}
	for i := 0; i < 300; i++ {
		fspath.ResetFrameCounter()
		ms.stepWorld()
		hw.DropOffDestEntity = mine // held there: the hauler is still on the way
	}
	if !fixtureOnLevel(lvl, mine) {
		t.Fatal("taken apart while in use")
	}
	if cur := c.worker().CurrentTask; cur != nil && cur.Action == task_requests.TakeApartAction {
		t.Error("a worker holds the order of a fixture in use")
	}
	hw.DropOffDestEntity = nil
	c.tickUntil(t, "the locker taken apart", func() bool { return !fixtureOnLevel(lvl, mine) })
	if n := looseAt(lvl, "stone", 12, 2, 0); n != 4 {
		t.Errorf("%d stone on the tile of the 4 stored", n)
	}
	if countTakeApart(ms.MainSettlement) != 0 {
		t.Error("the order is still open")
	}
	c.tickUntil(t, "the order's task gone from the worker", func() bool {
		return c.worker().CurrentTask == nil || c.worker().CurrentTask.Action != task_requests.TakeApartAction
	})
}

// Saved halfway, a take-apart comes back with its work done so far.
func TestTakeApartSaveAndLoad(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatal(err)
	}
	sh := soleShip(wm)
	lvl := sh.level()
	x, y, ok := freeSpot(lvl, ship.HullDeck, 1, 1, map[[2]int]bool{})
	if !ok {
		t.Fatal("no spot")
	}
	e := placeFixture(t, lvl, "storage_locker", x, y, ship.HullDeck, sh.name())
	orderTakeApart(sh.ms.MainSettlement, e)
	tk := takeApartTask(sh.ms.MainSettlement, e)
	r := tk.Data.(task_requests.TakeApartRequest)
	r.Progress = 2
	tk.Data = r
	id := components.EnsureStableID(e)
	loaded := reloadCampaign(t, wm)
	ls := soleShip(loaded)
	var got *task.Task
	for _, k := range ls.ms.MainSettlement.Tasks.GetTasks() {
		if k.Action == task_requests.TakeApartAction {
			got = k
		}
	}
	if got == nil {
		t.Fatal("the take-apart was not saved")
	}
	lr, ok := got.Data.(task_requests.TakeApartRequest)
	if !ok || lr.Progress != 2 || lr.Blueprint != "storage_locker" || lr.Required != r.Required || got.X != x || got.Y != y {
		t.Errorf("after load %+v at %d,%d", got.Data, got.X, got.Y)
	}
	f := workerai.FixtureAt(ls.level(), "storage_locker", x, y, ship.HullDeck)
	if f == nil || components.EnsureStableID(f) != id {
		t.Fatal("the locker or its id did not come back")
	}
	if components.BuiltBy(f) != sh.name() {
		t.Errorf("its mark after load: %q", components.BuiltBy(f))
	}
}

// A drag box orders only fixtures, never walls, floors, stairs or rubble
// (tiles), and skips the protected; each ordered fixture has its task
// square, and the Cancel order's rule (every order on the clicked tile)
// takes one back.
func TestTakeApartDragBox(t *testing.T) {
	useRealCosts(t)
	c := newE2EColony(t)
	ms, lvl := c.ms, c.ms.level
	st := ms.MainSettlement
	lvl.SetMiddle(4, 0, 0, "hull_wall", 0)
	a := placeFixture(t, lvl, "bench", 3, 1, 0, c.name)
	b := placeFixture(t, lvl, "storage_locker", 5, 1, 0, c.name)
	bed := placeFixture(t, lvl, "bed", 7, 2, 0, c.name)
	found := placeFixture(t, lvl, "dining_table", 9, 1, 0, "")
	tool := ms.cursorTools[gui.CursorModeTakeApart].(*takeApartTool)
	tool.box(2, 10, 0, 3, 0)
	for _, e := range []*ecs.Entity{a, b, bed} {
		if !takeApartOrdered(st, e) {
			t.Errorf("%s not ordered", e.Blueprint)
		}
	}
	if tk := takeApartTask(st, found); tk == nil || !tk.Data.(task_requests.TakeApartRequest).Found {
		t.Error("a found table was not ordered as found")
	}
	n := 0
	for _, tk := range st.Tasks.GetTasks() {
		if tk.Completed {
			continue
		}
		if tk.Action != task_requests.TakeApartAction {
			t.Errorf("the box left a %s order", tk.Action)
		}
		n++
		if ms.taskNamesAt(tk.X, tk.Y, tk.Z) != "Take apart" {
			t.Errorf("the square at %d,%d reads %q", tk.X, tk.Y, ms.taskNamesAt(tk.X, tk.Y, tk.Z))
		}
	}
	if n != 4 {
		t.Errorf("%d orders from the box, want 4 (the bed once)", n)
	}
	// Cancel: the Cancel cursor ends every order on the clicked tile.
	bx, by, bz, _ := entityXYZ(b)
	for _, tk := range st.Tasks.GetTasks() {
		if tk.X == bx && tk.Y == by && tk.Z == bz {
			tk.Complete()
			st.Tasks.RemoveTask(tk)
		}
	}
	if takeApartOrdered(st, b) || !takeApartOrdered(st, a) {
		t.Error("cancel did not take back just the locker's order")
	}
}

// Aboard, a Labourer takes a bench apart: it goes, and what came back lies
// by its tile (or is already hauled to the hold).
func TestTakeApartAboard(t *testing.T) {
	useRealCosts(t)
	deterministicTaskStops(t)
	_, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	lvl := sh.level()
	setHour(wm, 9)
	for _, e := range sh.colonists() {
		workerai.SetJob(e, "labourer")
	}
	// A free tile of the start room, where the crew are.
	r := sh.hull().StartRoom()
	x, y := -1, -1
	for ty := r.Y; ty < r.Y+r.H && x < 0; ty++ {
		for tx := r.X; tx < r.X+r.W; tx++ {
			if lvl.GetEntityAt(tx, ty, ship.HullDeck) == nil {
				x, y = tx, ty
				break
			}
		}
	}
	if x < 0 {
		t.Fatal("no spot in the start room")
	}
	bench := placeFixture(t, lvl, "basic_workbench", x, y, ship.HullDeck, "")
	if why := sh.ms.takeApartWhy(bench); why != "" {
		t.Fatalf("a bench aboard with no mark: %q (aboard, every fixture is the player's)", why)
	}
	orderTakeApart(sh.ms.MainSettlement, bench)
	if !runUntil(t, wm, func() bool { return !fixtureOnLevel(lvl, bench) }) {
		tk := takeApartTask(sh.ms.MainSettlement, bench)
		var states []string
		for _, e := range sh.colonists() {
			wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
			px, py, _, _ := entityXYZ(e)
			states = append(states, fmt.Sprintf("(%d,%d) %s %s %+v", px, py, e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).State, components.LifeOf(e).Job, wc.CurrentTask))
		}
		t.Fatalf("the bench was never taken apart aboard: waiting %q, task %+v, crew %v", taskWaiting(lvl, sh.name(), "aboard", tk), tk, states)
	}
}

// Doors meet derelicts stage 2's Force door: a door the player built can be
// taken apart; a dead door (found, waiting to be forced) is refused with
// its own reason; and a take-apart never works a door waiting for a force.
func TestTakeApartDoors(t *testing.T) {
	useRealCosts(t)
	deterministicTaskStops(t)
	c := newE2EColony(t)
	ms, lvl := c.ms, c.ms.level
	mine := placeFixture(t, lvl, "airlock", 8, 2, 0, c.name)
	if why := ms.takeApartWhy(mine); why != "" {
		t.Errorf("the colony's own airlock: %q", why)
	}
	dead := placeFixture(t, lvl, "airlock", 14, 2, 0, "")
	derelict.KillDoor(dead)
	if why := ms.takeApartWhy(dead); !strings.Contains(why, "dead") {
		t.Errorf("a dead door: %q", why)
	}
	// An order already on a door that came to wait for a force ends.
	orderTakeApart(ms.MainSettlement, mine)
	derelict.KillDoor(mine)
	c.tickUntil(t, "the order ended", func() bool { return countTakeApart(ms.MainSettlement) == 0 })
	if !fixtureOnLevel(lvl, mine) {
		t.Error("a door waiting for its force was taken apart")
	}
}

// What comes back rises with research (decision 3): half to start,
// three quarters with Careful Dismantling, all of it with Full Recovery;
// the hover says the share. At all of it, the whole cost comes back.
func TestTakeApartShareByResearch(t *testing.T) {
	useRealCosts(t)
	c, wm := livesExpedition(t, 5)
	sh := soleShip(wm)
	ms := sh.ms
	owner := sh.name()
	wireCampaignTechs(c)
	t.Cleanup(func() { wireCampaignTechs(nil) })
	check := func(want float64, text string) {
		t.Helper()
		if got := workerai.OwnShare(owner); got != want {
			t.Errorf("worker's share %v, want %v", got, want)
		}
		if got := ms.takeApartShare(); got != want {
			t.Errorf("hover's share %v, want %v", got, want)
		}
		if got := shareText(want); !strings.Contains(got, text) || strings.Contains(got, "Research") {
			t.Errorf("share text %q, want %q", got, text)
		}
	}
	check(0.5, "50% of the time.")
	c.UnlockTech("careful_dismantling")
	check(0.75, "75% of the time.")
	c.UnlockTech("full_recovery")
	check(1, "All of what it cost comes back.")
	x, y, ok := freeSpot(sh.level(), ship.HullDeck, 1, 1, map[[2]int]bool{})
	if !ok {
		t.Fatal("no spot")
	}
	e := placeFixture(t, sh.level(), "stasis_pod", x, y, ship.HullDeck, owner)
	got := workerai.TakeApart(sh.level(), e, owner, workerai.OwnShare(owner))
	if fmt.Sprint(got) != fmt.Sprint(construction.GetBuildable("stasis_pod").Cost) {
		t.Errorf("at all of it a pod gave %v, cost %v", got, construction.GetBuildable("stasis_pod").Cost)
	}
	// The techs are the colony's research.
	ds := colonySettlement(t)
	for _, k := range []string{"careful_dismantling", "full_recovery"} {
		found := false
		for _, r := range ds.Research {
			found = found || r == k
		}
		if !found {
			t.Errorf("%s is not in the colony's research", k)
		}
	}
}

// livingSettlement makes name a settlement with someone on lvl (a living
// faction's), gone again after the test.
func livingSettlement(t *testing.T, lvl *world.Level, name string) {
	t.Helper()
	prev, had := settlement.Settlements[name]
	settlement.Settlements[name] = &settlement.Settlement{Name: name}
	e, err := factory.Create("colonist", 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if e.HasComponent(components.Settlement) {
		e.GetComponent(components.Settlement).(*components.SettlementComponent).Name = name
	} else {
		e.AddComponent(&components.SettlementComponent{Name: name})
	}
	lvl.AddEntity(e)
	t.Cleanup(func() {
		lvl.RemoveEntity(e)
		if had {
			settlement.Settlements[name] = prev
		} else {
			delete(settlement.Settlements, name)
		}
	})
}

// Hovering what build.json does not place (a sealed door, a generator, a
// creature) is no mistake: the order says why not and logs nothing. It is
// asked every frame the cursor rests there.
func TestTakeApartHoverLogsNothing(t *testing.T) {
	useRealCosts(t)
	c := newE2EColony(t)
	lvl := c.ms.level
	var out bytes.Buffer
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	tool := c.ms.cursorTools[gui.CursorModeTakeApart].(*takeApartTool)
	for i, bp := range []string{"sealed_door", "aux_generator", "ship_debris", "critter"} {
		if _, ok := construction.FindBuildable(bp); ok {
			t.Fatalf("%s has a build entry: the test wants one without", bp)
		}
		x := 3 + 2*i
		placeFixture(t, lvl, bp, x, 1, 0, "")
		tool.Hover(x, 1, 0)
	}
	if strings.Contains(out.String(), "Buildable not found") {
		t.Errorf("hovering logged:\n%s", out.String())
	}
}
