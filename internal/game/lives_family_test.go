package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// partnerUp makes a and b close friends and runs the pairing past
// pair_days.
func partnerUp(t *testing.T, ms *MainState, a, b *ecs.Entity) {
	t.Helper()
	for i := 0; i < 80; i++ {
		workerai.TieEvent(a, components.LifeOf(a), b, components.LifeOf(b), lives.TieTalk)
	}
	now := lives.Now()
	ms.pairUp(now)
	ms.pairUp(now + lives.Get().Family.PairDays*lives.TicksPerDay + 1)
	if lives.Partner(components.LifeOf(a)) != components.EnsureStableID(b) {
		t.Fatal("close friends for pair_days did not pair")
	}
}

// Stage of life by thirds of a childhood; an adult arrived grown.
func TestLivesStages(t *testing.T) {
	l := &components.LifeComponent{Born: lives.BornAt(0), Childhood: 45}
	for days, want := range map[int]string{0: "baby", 14: "baby", 15: "child", 29: "child", 30: "teen", 44: "teen", 45: ""} {
		if got := lives.StageOf(l, days*lives.TicksPerDay); got != want {
			t.Errorf("day %d: %q, want %q", days, got, want)
		}
	}
	if lives.StageOf(&components.LifeComponent{Age: 30}, 99999) != lives.StageAdult {
		t.Error("an arrived adult is not an adult")
	}
	a := &components.LifeComponent{Traits: []string{"strong_back", "warm"}}
	b := &components.LifeComponent{Traits: []string{"sharp", "loner"}}
	tr := lives.Inherit(a, b, 12345)
	if len(tr) < 2 {
		t.Errorf("inherited %v", tr)
	}
}

// No adult rolls a child's or a teen's build.
func TestLivesAdultsNeverRollYoungBuilds(t *testing.T) {
	useContentTables(t)
	m := paperdoll.Get()
	if m == nil {
		t.Skip("no manifest")
	}
	for _, b := range m.AdultBuilds() {
		if b == "child" || b == "teen" {
			t.Fatalf("adult builds %v", m.AdultBuilds())
		}
	}
	if _, ok := m.Builds["child"]; !ok {
		t.Fatal("the child build is not wired")
	}
	for i := 0; i < 200; i++ {
		ea := components.EquipmentAppearanceComponent{Layers: true, Build: components.Random}
		ea.RollLook(func(n int) int { return i % n })
		if ea.Build == "child" || ea.Build == "teen" {
			t.Fatalf("rolled %s", ea.Build)
		}
	}
}

// Pairing, a birth by a crib (kin both ways, Legends), growing up to a
// child, a teen labourer, an adult; a partner's death is a kin grief that
// stops work.
func TestLivesFamily(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	c.History = history.New(1)
	ms := soleShip(wm).ms
	setHour(wm, 9)
	shipTicks(wm, 30)
	crew := soleShip(wm).colonists()
	a, b := crew[0], crew[1]
	partnerUp(t, ms, a, b)
	if len(loreLive(c.History, "partnered")) != 1 {
		t.Error("no Legends line for the pair")
	}
	cx, cy, cz := shipHullCenter()
	placeEntity(t, ms, "crib", cx-2, cy+2, cz)
	crib := ms.freeCrib()
	if crib == nil {
		t.Fatal("no free crib")
	}
	ms.bear(a, components.LifeOf(a), b, components.LifeOf(b), crib, personSettlement(a), lives.Now())
	if ms.freeCrib() != nil {
		t.Error("the crib is still free with a baby on it")
	}
	var baby *ecs.Entity
	for _, e := range ms.level.Entities {
		if e.Blueprint == "baby" {
			baby = e
		}
	}
	if baby == nil {
		t.Fatal("no baby")
	}
	bl := components.LifeOf(baby)
	id := components.EnsureStableID(baby)
	if k := lives.KinOf(components.LifeOf(a), id); k == nil || k.Rel != lives.RelChild {
		t.Errorf("parent's kin %+v", components.LifeOf(a).Kin)
	}
	if lives.StageOf(bl, lives.Now()) != lives.StageBaby || len(bl.Traits) < 2 || len(loreLive(c.History, "child_born")) != 1 {
		t.Errorf("baby %+v", bl)
	}
	// Minded by a parent nearby, fed when hungry.
	nc := baby.GetComponent(components.Needs).(*components.NeedsComponent)
	nc.Hunger = nc.HungerThreshold + 5
	apc := a.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	bpc := baby.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	ms.level.RemoveEntity(a)
	x, y, z := freeLandingTile(ms.level, bpc.GetX()+1, bpc.GetY(), bpc.GetZ())
	apc.SetPosition(x, y, z)
	ms.level.AddEntity(a)
	ms.tick = 10
	ms.tendYoung(lives.Now())
	if nc.IsHungry() {
		t.Error("a minded hungry baby was not fed (stock aboard?)")
	}
	// Growing up keeps who they are.
	bl.Born -= bl.Childhood * lives.TicksPerDay / 2 // halfway: a child
	ms.growUp(lives.Now())
	child := ms.personByID(id)
	if child == nil || child.Blueprint != "youngster" || colonistName(child) != colonistName(baby) {
		t.Fatalf("baby did not become a child: %v", child)
	}
	bl.Born -= bl.Childhood * lives.TicksPerDay / 3 // a teen
	ms.growUp(lives.Now())
	teen := ms.personByID(id)
	if teen == nil || teen.Blueprint != "colonist" || !teen.HasComponent(components.Worker) ||
		teen.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent).Build != "teen" {
		t.Fatalf("child did not become a teen worker: %+v", teen)
	}
	if n := workerai.WornEnviro(teen); n != 0 {
		t.Errorf("a teen grew into %d enviro pieces; want uniform, no outfit from nowhere", n)
	}
	tl := components.LifeOf(teen)
	if tl.Job != "labourer" {
		t.Errorf("teen job %q", tl.Job)
	}
	workerai.SetJob(teen, "miner")
	if tl.Job != "labourer" {
		t.Error("a teen took a job other than labourer")
	}
	bl.Born -= bl.Childhood * lives.TicksPerDay
	ms.growUp(lives.Now())
	if tl.Age != lives.Get().Family.AdultAge || len(loreLive(c.History, "came_of_age")) != 1 {
		t.Errorf("grown: age %d", tl.Age)
	}
	if ea := teen.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent); ea.Build == "teen" || ea.Build == "child" {
		t.Errorf("adult build %s", ea.Build)
	}
	// A partner's death: kin grief, keeping to themselves.
	b.AddComponent(&rlcomponents.DeadComponent{})
	ms.cleanUpSystem.Update(ms.level)
	al := components.LifeOf(a)
	if al.Withdrawn <= lives.Now() || lives.KinOf(al, components.EnsureStableID(b)) == nil || !lives.KinOf(al, components.EnsureStableID(b)).Dead {
		t.Errorf("partner's death: withdrawn %d kin %+v", al.Withdrawn, al.Kin)
	}
}
