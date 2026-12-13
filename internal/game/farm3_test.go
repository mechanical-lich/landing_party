package game

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Farming, stage 3 (docs/developer/farming.md, "Stage 3"): animals, pens,
// feed, breeding, produce and slaughter.

// fencedPen lays a pen on lvl: a ring of pen fence round the w x h ground
// at (x0, y0) (its corner inside), a pen gate in the ring's top middle and
// a trough in the ground's middle. It returns the trough.
func fencedPen(t *testing.T, lvl *world.Level, x0, y0, w, h int) *ecs.Entity {
	t.Helper()
	for x := x0 - 1; x <= x0+w; x++ {
		for _, y := range []int{y0 - 1, y0 + h} {
			lvl.SetMiddle(x, y, 0, "pen_fence", 0)
		}
	}
	for y := y0; y < y0+h; y++ {
		for _, x := range []int{x0 - 1, x0 + w} {
			lvl.SetMiddle(x, y, 0, "pen_fence", 0)
		}
	}
	gx := x0 + w/2
	lvl.ClearMiddle(gx, y0-1, 0)
	gate, err := factory.Create("pen_gate", gx, y0-1, 0)
	if err != nil {
		t.Fatal(err)
	}
	gate.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).OwnedBy = "colony" // as a built gate is
	lvl.AddEntity(gate)
	trough, err := factory.Create("trough", x0+w/2, y0+h/2, 0)
	if err != nil {
		t.Fatal(err)
	}
	lvl.AddEntity(trough)
	forgetPens(lvl)
	return trough
}

// penOf is trough's pen on lvl.
func penOf(t *testing.T, lvl *world.Level, trough *ecs.Entity) *pen {
	t.Helper()
	forgetPens(lvl)
	for _, p := range levelPens(lvl) {
		if p.trough == trough {
			return p
		}
	}
	t.Fatal("no pen found for the trough")
	return nil
}

// A pen is the ground round a trough closed in by fence (or walls) with a
// gate in its edge, its room that ground; open to the map, or with no
// gate, it is none, and says why. A large animal needs it on open ground.
func TestPenRecognised(t *testing.T) {
	lvl := plainsLevel(t, 30, 20, 0)
	trough := fencedPen(t, lvl, 10, 5, 6, 5)
	p := penOf(t, lvl, trough)
	if p.why != "" {
		t.Fatalf("a fenced pen with a gate is not a pen: %s", p.why)
	}
	if p.room() != 6*5-1 || p.gates != 1 {
		t.Errorf("room %d gates %d, want %d and 1", p.room(), p.gates, 6*5-1)
	}
	f := lives.Get().Farm
	if why := p.takes(f.AnimalByID("yeti")); why != "" {
		t.Errorf("a yeti on open grass: %q", why)
	}
	// Built over, it is no longer open ground: small animals only.
	for _, c := range p.ground {
		lvl.SetFloor(c[0], c[1], 0, "hull_floor", 0)
	}
	p = penOf(t, lvl, trough)
	if why := p.takes(f.AnimalByID("yeti")); !strings.Contains(why, "open ground") {
		t.Errorf("a yeti on a built floor: %q", why)
	}
	if why := p.takes(f.AnimalByID("critter")); why != "" {
		t.Errorf("a critter on a built floor: %q", why)
	}
	// A gap in the fence opens it to the plain.
	lvl.ClearMiddle(9, 7, 0)
	if p = penOf(t, lvl, trough); !strings.Contains(p.why, "not closed in") {
		t.Errorf("an open fence: %q", p.why)
	}
	lvl.SetMiddle(9, 7, 0, "pen_fence", 0)
	// With the gate taken out (fenced over), it has no way in.
	for _, e := range append([]*ecs.Entity(nil), lvl.Entities...) {
		if e.Blueprint == "pen_gate" {
			lvl.RemoveEntity(e)
		}
	}
	lvl.SetMiddle(13, 4, 0, "pen_fence", 0)
	if p = penOf(t, lvl, trough); !strings.Contains(p.why, "gate") {
		t.Errorf("a pen with no gate: %q", p.why)
	}
}

// The pen's account: the trough is eaten from by the clock; fed pairs
// breed up to the room; fed adults give produce up to the cap; an unfed pen
// loses one animal each starve period.
func TestPenAccount(t *testing.T) {
	useContentTables(t)
	f := &lives.Get().Farm
	critter := f.AnimalByID("critter")
	day := lives.TicksPerDay
	pair := []lives.PenAnimal{{Species: critter}, {Species: critter}}
	tr := &components.TroughComponent{Feed: 10}
	lives.PenStep(tr, pair, 40, 1000) // starts counting
	out := lives.PenStep(tr, pair, 40, 1000+day)
	if want := 10 - 2*critter.FeedPerDay; tr.Feed < want-0.01 || tr.Feed > want+0.01 {
		t.Errorf("feed after a day %.2f, want %.2f", tr.Feed, want)
	}
	if got := out.Produced[critter.Produce]; got < 2*critter.ProducePerDay-0.01 {
		t.Errorf("produce in a day %.2f, want %.2f", got, 2*critter.ProducePerDay)
	}
	// Breeding: a pair has a young one in breed_days.
	tr = &components.TroughComponent{Feed: 100}
	lives.PenStep(tr, pair, 40, 1000)
	out = lives.PenStep(tr, pair, 40, 1000+critter.BreedTicks())
	if out.Born["critter"] != 1 {
		t.Errorf("born after breed days: %v, want one", out.Born)
	}
	// No room for another: no young.
	tr = &components.TroughComponent{Feed: 100}
	lives.PenStep(tr, pair, 2*critter.Room, 1000)
	if out = lives.PenStep(tr, pair, 2*critter.Room, 1000+3*critter.BreedTicks()); len(out.Born) != 0 {
		t.Errorf("born in a full pen: %v", out.Born)
	}
	// Unfed: nothing for starve_days, then one dies, and another as long again.
	tr = &components.TroughComponent{}
	lives.PenStep(tr, pair, 40, 1000)
	if out = lives.PenStep(tr, pair, 40, 1000+critter.StarveTicks()-10); out.Starved != 0 {
		t.Errorf("starved %d before starve days", out.Starved)
	}
	if out = lives.PenStep(tr, pair, 40, 1000+critter.StarveTicks()+10); out.Starved != 1 {
		t.Errorf("starved %d after starve days, want 1", out.Starved)
	}
	if out = lives.PenStep(tr, pair[:1], 40, 1000+2*critter.StarveTicks()+10); out.Starved != 1 {
		t.Errorf("starved %d after twice the starve days, want 1 more", out.Starved)
	}
	// A fill is up to fill_days of eating.
	tr = &components.TroughComponent{}
	if n := lives.FillWanted(tr, pair); n != int(2*critter.FeedPerDay*f.Pens.FillDays) {
		t.Errorf("fill %d", n)
	}
}

// shipPen makes the engine room aboard a pen: a pen gate in its open
// doorway, a trough inside. It returns the trough and the gate's tile.
func shipPen(t *testing.T, wm *WorldManager) (*ecs.Entity, [2]int) {
	t.Helper()
	h := wm.hull()
	room := h.EngineRoom()
	lvl := wm.shipLevel.level
	var gate [2]int
	for _, dw := range h.Doorways() {
		if dw.Joins(room) && dw.Open {
			gate = [2]int{dw.X, dw.Y}
			g, err := factory.Create("pen_gate", dw.X, dw.Y, ship.HullDeck)
			if err != nil {
				t.Fatal(err)
			}
			g.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).OwnedBy = "colony" // as a built gate is
			lvl.AddEntity(g)
		}
	}
	if gate == [2]int{} {
		t.Fatal("the engine room has no open doorway")
	}
	// The trough: a free tile in the room away from the doorway.
	for y := room.Y + room.H - 1; y >= room.Y; y-- {
		for x := room.X; x < room.X+room.W; x++ {
			if lvl.GetEntityAt(x, y, ship.HullDeck) != nil || abs(x-gate[0])+abs(y-gate[1]) < 3 {
				continue
			}
			tr, err := factory.Create("trough", x, y, ship.HullDeck)
			if err != nil {
				t.Fatal(err)
			}
			lvl.AddEntity(tr)
			forgetPens(lvl)
			return tr, gate
		}
	}
	t.Fatal("no free tile in the engine room")
	return nil, gate
}

// farmerNearest makes the person aboard nearest (x, y) the Farmer.
func farmerNearest(wm *WorldManager, x, y int) *ecs.Entity {
	var farmer *ecs.Entity
	for _, e := range wm.ShipColonists() {
		ex, ey, _, _ := posOf(e)
		if fx, fy, _, _ := posOf(farmer); farmer == nil || abs(ex-x)+abs(ey-y) < abs(fx-x)+abs(fy-y) {
			farmer = e
		}
	}
	workerai.SetJob(farmer, "farmer")
	return farmer
}

// holdAdd puts n of bp in the ship's hold.
func holdAdd(t *testing.T, wm *WorldManager, bp string, n int) {
	t.Helper()
	it, err := factory.Create(bp, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = n
	hold := wm.ShipHoldEntity().GetComponent(components.Storage).(*components.StorageComponent)
	hold.Items = append(hold.Items, it)
}

// runUntil steps the ship until done, up to a day; false if it never was.
func runUntil(t *testing.T, wm *WorldManager, done func() bool) bool {
	t.Helper()
	tick := tickClock(t)
	for i := 0; i < lives.TicksPerDay; i++ {
		if done() {
			return true
		}
		shipTicks(wm, 1)
		tick()
	}
	return done()
}

// The whole of a pen aboard: a critter caught alive and carried into the
// pen room, the trough filled from the hold, the produce collected, a
// slaughter on order giving meat (and the soft-hearted upset), meat cooked
// into a meal; the kept mood for the people of a level with animals.
func TestPenAboard(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := wm.shipLevel
	lvl := ms.level
	s := settlement.Settlements[wm.shipSettlementName()]
	trough, gate := shipPen(t, wm)
	tr := components.TroughOf(trough)
	farmer := farmerNearest(wm, gate[0], gate[1])
	setHour(wm, 9)
	// A critter in the start room, outside the pen.
	sr := wm.hull().StartRoom()
	var critter *ecs.Entity
	for y := sr.Y; y < sr.Y+sr.H && critter == nil; y++ {
		for x := sr.X; x < sr.X+sr.W; x++ {
			if lvl.GetEntityAt(x, y, ship.HullDeck) == nil && lvl.GetTilePtr(x, y, ship.HullDeck).Middle.IsEmpty() {
				critter, _ = factory.Create("critter", x, y, ship.HullDeck)
				lvl.AddEntity(critter)
				break
			}
		}
	}
	if why := catchWhy(lvl, critter); why != "" {
		t.Fatalf("the critter cannot be caught: %s", why)
	}
	yeti, _ := factory.Create("yeti", 1, 1, ship.HullDeck)
	if why := catchWhy(lvl, yeti); !strings.Contains(why, "open ground") {
		t.Errorf("a yeti aboard: %q, want the open ground refusal", why)
	}
	if why := orderCatch(s, lvl, critter); why != "" {
		t.Fatalf("catch refused: %s", why)
	}
	p := penOf(t, lvl, trough)
	inPen := func() bool {
		x, y, z, _ := posOf(critter)
		k := components.KeptOf(critter)
		return k != nil && !k.Led && p.holds(x, y, z)
	}
	if !runUntil(t, wm, inPen) {
		x, y, _, _ := posOf(critter)
		fx, fy, _, _ := posOf(farmer)
		t.Fatalf("the critter was not penned: at %d,%d kept %+v, farmer at %d,%d job %s", x, y, components.KeptOf(critter), fx, fy, components.LifeOf(farmer).Job)
	}
	if critter.HasComponent(components.FactionAI) || critter.HasComponent(rlcomponents.Solid) || components.IsAttackTarget(critter) {
		t.Error("a kept critter keeps its wild AI, is solid or is an enemy")
	}
	// The kept mood: people of a level with animals penned.
	shipTicks(wm, 20)
	if l := components.LifeOf(farmer); !hasMood(l, lives.Get().Farm.Pens.KeptMood) {
		t.Errorf("no kept mood: %+v", l.Moods)
	}
	// Feed: the empty trough is filled from the hold's biomass.
	holdAdd(t, wm, "biomass", 20)
	if !runUntil(t, wm, func() bool { return tr.Feed > 0 }) {
		t.Fatalf("the trough was not filled: %+v", *tr)
	}
	// Produce: eggs waiting are collected to the stores.
	tr.Produce = map[string]float64{"egg": 5}
	if !runUntil(t, wm, func() bool { return shipStock(wm, "egg") >= 5 }) {
		t.Fatalf("eggs not collected: trough %+v, stock %d", tr.Produce, shipStock(wm, "egg"))
	}
	// Slaughter on order: meat and hide, the critter gone, the
	// soft-hearted Farmer upset.
	components.LifeOf(farmer).Traits = append(components.LifeOf(farmer).Traits, "soft_hearted")
	meat0 := shipStock(wm, "meat")
	if why := orderSlaughter(s, critter); why != "" {
		t.Fatalf("slaughter refused: %s", why)
	}
	if !runUntil(t, wm, func() bool { return animalGone(lvl, critter) }) {
		t.Fatal("the critter was not slaughtered")
	}
	sp := lives.Get().Farm.AnimalByID("critter")
	if got := shipStock(wm, "meat") - meat0; got != sp.Slaughter["meat"] {
		t.Errorf("slaughter gave %d meat, want %d", got, sp.Slaughter["meat"])
	}
	if !hasMood(components.LifeOf(farmer), lives.Get().Farm.Pens.SlaughterMood) {
		t.Error("the soft-hearted Farmer was not upset by the slaughter")
	}
	// Meat into a meal: with meat and nothing earlier in the order, the
	// Cook cooks meat.
	stove, _ := factory.Create("stove", sr.X, sr.Y, ship.HullDeck)
	lvl.AddEntity(stove)
	hold := wm.ShipHoldEntity().GetComponent(components.Storage).(*components.StorageComponent)
	hold.DeductResource("fruit", hold.CountResource("fruit"))
	holdAdd(t, wm, "meat", 4)
	for _, tk := range s.Tasks.GetTasks() {
		if _, ok := tk.Data.(task_requests.CraftRequest); ok {
			s.Tasks.RemoveTask(tk)
		}
	}
	workerai.StockMealsForTest(lvl, s)
	got := ""
	for _, tk := range s.Tasks.GetTasks() {
		if cr, ok := tk.Data.(task_requests.CraftRequest); ok && !tk.Completed {
			got = cr.RecipeID
		}
	}
	if got != "cook_meat" {
		t.Errorf("with meat and no fruit the cook queued %q, want cook_meat", got)
	}
}

// animalGone is workerai's check, for the tests.
func animalGone(lvl *world.Level, e *ecs.Entity) bool {
	for _, o := range lvl.Entities {
		if o == e {
			return false
		}
	}
	return true
}

// A penned pair, fed, breeds a young one that wears the young sheet and
// grows up into its parents' look; an unfed pen dies off; the food line
// counts the produce and says when a pen is hungry.
func TestPenBreedsAndStarves(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	lvl := wm.shipLevel.level
	trough, _ := shipPen(t, wm)
	tr := components.TroughOf(trough)
	p := penOf(t, lvl, trough)
	sp := lives.Get().Farm.AnimalByID("critter")
	var pair []*ecs.Entity
	for i := 0; i < 2; i++ {
		c := p.ground[len(p.ground)-1-i]
		e, _ := factory.Create("critter", c[0], c[1], p.z)
		workerai.KeepAnimal(e, sp, "")
		lvl.AddEntity(e)
		pair = append(pair, e)
	}
	tr.Feed = 50
	now := 18000 * 3
	wm.Campaign.StarTick = now
	wm.shipLevel.stepPensAt(now)
	wm.Campaign.StarTick = now + sp.BreedTicks() + 10
	wm.shipLevel.stepPensAt(now + sp.BreedTicks() + 10)
	var young *ecs.Entity
	for _, e := range keptAnimals(lvl) {
		if components.KeptOf(e).Young {
			young = e
		}
	}
	if young == nil {
		t.Fatalf("no young after breed days: %d kept, trough %+v", len(keptAnimals(lvl)), *tr)
	}
	ac := young.GetComponent(components.Appearance).(*components.AppearanceComponent)
	if ac.Resource != sp.YoungSheet {
		t.Errorf("the young wear %q, want %q", ac.Resource, sp.YoungSheet)
	}
	if line := foodLine("Ship", lvl); !strings.Contains(line, "meals grown") {
		t.Errorf("food line %q", line)
	}
	if lvl.Food.Grown <= 0 {
		t.Errorf("the food line counts no produce: %+v", lvl.Food)
	}
	later := now + sp.BreedTicks() + 10 + sp.GrowTicks() + 10
	wm.Campaign.StarTick = later
	wm.shipLevel.stepPensAt(later)
	if components.KeptOf(young).Young || ac.Resource == sp.YoungSheet {
		t.Errorf("the young did not grow up: %+v, %s", *components.KeptOf(young), ac.Resource)
	}
	// Unfed: the trough empties, the line says so, and they die off.
	n := len(keptAnimals(lvl))
	tr.Feed = 0
	tr.UnfedSince = 0
	wm.Campaign.StarTick = later + 100
	wm.shipLevel.stepPensAt(later + 100)
	if why := penTrouble(lvl); !strings.Contains(why, "pen") {
		t.Errorf("pen trouble %q", why)
	}
	end := later + 100 + 3*sp.StarveTicks() + 10
	wm.Campaign.StarTick = end
	wm.shipLevel.stepPensAt(end)
	if got := len(keptAnimals(lvl)); got != n-3 {
		t.Errorf("%d kept after three starve periods, want %d", got, n-3)
	}
}

// The Farmer's job opens once a trough stands on a level with nothing
// else of theirs.
func TestPenOpensTheFarmer(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	lvl := wm.Current().level
	open := func() bool {
		for _, j := range workerai.OpenJobs(lvl) {
			if j.ID == "farmer" {
				return true
			}
		}
		return false
	}
	if open() {
		t.Fatal("the Farmer is open on a bare site")
	}
	tr, _ := factory.Create("trough", 4, 4, 0)
	lvl.AddEntity(tr)
	if !open() {
		t.Error("a trough did not open the Farmer's job")
	}
	for _, a := range []string{"catch", "feed", "collect_produce", "slaughter"} {
		if !lives.Get().Job("farmer").Takes(a, false, "") {
			t.Errorf("the Farmer does not take %s", a)
		}
	}
}

// A pen with animals, young, feed, produce and a queued catch survives a
// save and a load.
func TestPenSurvivesSaveAndLoad(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	cx, cy, cz := ship.HullCenter()
	lvl := wm.shipLevel.level
	trough, _ := factory.Create("trough", cx+2, cy, cz)
	lvl.AddEntity(trough)
	tr := components.TroughOf(trough)
	tr.Feed, tr.Last, tr.UnfedSince = 7.5, 1000, 0
	tr.Breed = map[string]int{"critter": 1234}
	tr.Produce = map[string]float64{"egg": 2.5}
	sp := lives.Get().Farm.AnimalByID("critter")
	adult, _ := factory.Create("critter", cx+3, cy, cz)
	workerai.KeepAnimal(adult, sp, "")
	lvl.AddEntity(adult)
	young, _ := factory.Create("critter", cx+3, cy+1, cz)
	k := workerai.KeepAnimal(young, sp, "")
	k.Young, k.GrowsAt = true, 99999
	young.GetComponent(components.Appearance).(*components.AppearanceComponent).Resource = sp.YoungSheet
	lvl.AddEntity(young)
	wild, _ := factory.Create("critter", cx-3, cy, cz)
	lvl.AddEntity(wild)
	wm.shipLevel.MainSettlement.Tasks.AddTask(&task.Task{Action: task_requests.CatchAction, X: cx - 3, Y: cy, Z: cz,
		Data: &task_requests.AnimalRequest{Animal: wild, Progress: 3, Required: 8}})
	loaded := reloadCampaign(t, wm)
	ll := loaded.shipLevel.level
	troughs := workerai.Troughs(ll)
	if len(troughs) != 1 {
		t.Fatalf("%d troughs after load", len(troughs))
	}
	got := components.TroughOf(troughs[0])
	if got.Feed != 7.5 || got.Last != 1000 || got.Breed["critter"] != 1234 || got.Produce["egg"] != 2.5 {
		t.Errorf("trough after load %+v", *got)
	}
	var adults, youngs int
	for _, e := range keptAnimals(ll) {
		kk := components.KeptOf(e)
		if kk.Young {
			youngs++
			if kk.GrowsAt != 99999 || e.GetComponent(components.Appearance).(*components.AppearanceComponent).Resource != sp.YoungSheet {
				t.Errorf("young after load %+v", *kk)
			}
		} else {
			adults++
		}
		if e.HasComponent(components.FactionAI) || e.HasComponent(rlcomponents.Solid) {
			t.Error("a kept animal came back wild or solid")
		}
	}
	if adults != 1 || youngs != 1 {
		t.Errorf("kept after load: %d adults, %d young", adults, youngs)
	}
	var catch *task.Task
	for _, tk := range loaded.shipLevel.MainSettlement.Tasks.GetTasks() {
		if tk.Action == task_requests.CatchAction {
			catch = tk
		}
	}
	if catch == nil {
		t.Fatal("the catch was not saved")
	}
	if r, ok := catch.Data.(*task_requests.AnimalRequest); !ok || r.Animal == nil || r.Progress != 3 || r.Required != 8 || r.Animal.Blueprint != "critter" {
		t.Errorf("catch after load %+v", catch.Data)
	}
}

// A version 21 save has none of stage 3's fields; each reads as zero and
// means nothing kept: a trough or kept animal with an empty block, a task
// queue with no pen work. The save's version is unchanged.
func TestPenOldSaveShape(t *testing.T) {
	var tr components.TroughComponent
	if err := json.Unmarshal([]byte(`{}`), &tr); err != nil || tr.Feed != 0 || tr.Breed != nil || tr.Produce != nil || tr.UnfedSince != 0 {
		t.Errorf("an empty trough block: %+v %v", tr, err)
	}
	var k components.KeptComponent
	if err := json.Unmarshal([]byte(`{"species":"critter"}`), &k); err != nil || k.Young || k.Led || k.Owner != "" {
		t.Errorf("a bare kept block: %+v %v", k, err)
	}
	// A person saved before the vat's weariness has eaten no vat meals in a
	// row: it starts counting at the next.
	var l components.LifeComponent
	if err := json.Unmarshal([]byte(`{"age":30,"origin":"expedition","mood":50}`), &l); err != nil || l.VatMeals != 0 {
		t.Errorf("an old life block: %+v %v", l.VatMeals, err)
	}
	// A run saved with no pens (as every version 21 save is) loads and
	// steps with nothing kept, and its save holds none of the new keys.
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	if err := wm.SaveCampaign(wm.Current()); err != nil {
		t.Fatal(err)
	}
	loaded := reloadCampaign(t, wm)
	shipTicks(loaded, 30)
	if n := len(keptAnimals(loaded.shipLevel.level)) + len(workerai.Troughs(loaded.shipLevel.level)); n != 0 {
		t.Errorf("%d pens or kept animals in a run that had none", n)
	}
}

// stepPensAt runs the pen step once at the campaign clock now (tests).
func (s *MainState) stepPensAt(now int) {
	prev := lives.Now
	lives.Now = func() int { return now }
	defer func() { lives.Now = prev }()
	s.tick = (s.tick/farmEvery + 1) * farmEvery
	s.level.Tick = uint64(s.tick)
	s.stepPens()
}

// The Catch cursor: its label and look are the catch task's; the hover
// says what a click would do, or why it cannot (no pen; a large animal on a
// floor that is not open ground); a click queues the catch.
func TestPenCatchCursor(t *testing.T) {
	c := newE2EColony(t)
	ms := c.ms
	ms.CursorMode = gui.CursorModeCatch
	if l, label, ok := ms.cursorLook(); !ok || label != "Catch" || l.Family != "gathering" {
		t.Errorf("catch cursor look %+v %q %v", l, label, ok)
	}
	critter, _ := factory.Create("critter", 2, 2, 0)
	ms.level.AddEntity(critter)
	ms.catchTool.Hover(2, 2, 0)
	if !strings.HasPrefix(ms.contextTitle, "Cannot catch") || !strings.Contains(ms.contextBody, "no pen") {
		t.Errorf("hover with no pen: %q / %q", ms.contextTitle, ms.contextBody)
	}
	fencedPen(t, ms.level, 10, 1, 4, 3)
	ms.catchTool.Hover(2, 2, 0)
	if !strings.HasPrefix(ms.contextTitle, "Catch:") {
		t.Errorf("hover with a pen: %q / %q", ms.contextTitle, ms.contextBody)
	}
	yeti, _ := factory.Create("yeti", 4, 2, 0)
	ms.level.AddEntity(yeti)
	ms.catchTool.Hover(4, 2, 0)
	if !strings.Contains(ms.contextBody, "open ground") {
		t.Errorf("hover over a yeti by a pen on a floor: %q / %q", ms.contextTitle, ms.contextBody)
	}
	ms.catchTool.Click(2, 2, 0)
	if animalTask(ms.MainSettlement, task_requests.CatchAction, critter) == nil {
		t.Fatal("the click queued no catch")
	}
	if got := ms.taskNamesAt(2, 2, 0); got != "Catch" {
		t.Errorf("the tile hover names %q, want Catch", got)
	}
}

// A kept animal left "carried" with no carry queued (the order cancelled)
// is set down, and a carry back to the pen is queued for it.
func TestPenCarryCalledOff(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	lvl := wm.shipLevel.level
	shipPen(t, wm)
	sr := wm.hull().StartRoom()
	e, _ := factory.Create("critter", sr.X+1, sr.Y+1, ship.HullDeck)
	k := workerai.KeepAnimal(e, lives.Get().Farm.AnimalByID("critter"), "")
	k.Led = true
	lvl.AddEntity(e)
	wm.shipLevel.stepPensAt(18000 * 2)
	wm.shipLevel.stepPensAt(18000*2 + 10)
	if k.Led {
		t.Error("an animal with no carry queued is still carried")
	}
	if animalTask(wm.shipLevel.MainSettlement, task_requests.CatchAction, e) == nil {
		t.Error("no carry back to the pen was queued")
	}
}

// Vat food wears on mood: past the grace each more meal of it in a row
// worsens "Sick of vat food" down to its floor; a meal of something better
// clears it; someone not fussy minds none of it. A hearty meal lifts the
// mood and clears it too.
func TestVatFoodWears(t *testing.T) {
	useContentTables(t)
	w := lives.Get().Farm.VatWeariness
	prev := lives.Now
	lives.Now = func() int { return 18000 * 3 }
	t.Cleanup(func() { lives.Now = prev })
	lvl := world.NewLevel(4, 4, 1)
	eat := func(e *ecs.Entity, bp string) {
		it, err := factory.Create(bp, 0, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		workerai.NoteAte(lvl, e, it, 40)
	}
	person := func(traits ...string) (*ecs.Entity, *components.LifeComponent) {
		e, _ := factory.Create("colonist", 1, 1, 0)
		l := &components.LifeComponent{Traits: traits}
		e.AddComponent(l)
		return e, l
	}
	value := func(l *components.LifeComponent) int {
		for _, m := range l.Moods {
			if m.ID == w.Mood {
				return m.Value
			}
		}
		return 0
	}
	e, l := person()
	for i := 0; i < w.Grace; i++ {
		eat(e, "algae_mash")
	}
	if value(l) != 0 {
		t.Errorf("weary within the grace: %d", value(l))
	}
	eat(e, "algae")
	if value(l) != w.PerMeal {
		t.Errorf("one past the grace: %d, want %d", value(l), w.PerMeal)
	}
	for i := 0; i < 30; i++ {
		eat(e, "algae_mash")
	}
	if value(l) != w.Max {
		t.Errorf("a long run of vat food: %d, want the floor %d", value(l), w.Max)
	}
	eat(e, "ration_pack") // neither
	if value(l) != w.Max {
		t.Errorf("a ration cleared it: %d", value(l))
	}
	eat(e, "hearty_meal")
	if value(l) != 0 || l.VatMeals != 0 || !hasMood(l, "ate_hearty_meal") {
		t.Errorf("a hearty meal: weary %d, count %d, moods %+v", value(l), l.VatMeals, l.Moods)
	}
	e2, l2 := person("plain_eater")
	for i := 0; i < 20; i++ {
		eat(e2, "algae")
	}
	if value(l2) != 0 || hasMood(l2, "ate_raw_algae") {
		t.Errorf("someone not fussy minds vat food: %+v", l2.Moods)
	}
	if hm := factory.GetBlueprint("hearty_meal"); hm == nil || hm.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount <= 40 {
		t.Error("a hearty meal is no more filling than a meal")
	}
}

// The yeti turns up, rarely, on the tundra.
func TestYetiRareOnTundra(t *testing.T) {
	useContentTables(t)
	loadFarmWorlds(t)
	b := generation.GetBiome("tundra")
	for _, sp := range b.Spawnables {
		if sp.Blueprint == "yeti" {
			if sp.Max != 1 || sp.PerDay <= 0 || sp.PerDay > 0.5 {
				t.Errorf("tundra yeti %+v: want at most one, rarely", sp)
			}
			return
		}
	}
	t.Error("no yeti among the tundra's spawnables")
}
