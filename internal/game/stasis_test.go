package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// freePod is the first empty pod aboard.
func freePod(t *testing.T, wm *WorldManager) *ecs.Entity {
	t.Helper()
	for _, p := range soleShip(wm).pods() {
		if components.StasisPodOf(p).Sleeper == nil {
			return p
		}
	}
	t.Fatal("no free pod")
	return nil
}

// A person put back into a pod leaves the level and comes back the same:
// name, stable id, job, ties, kin, stats and gear kept, and their clocks
// moved on by the time asleep (a mood reason keeps the time it had left).
func TestStasisKeepsThePerson(t *testing.T) {
	c, wm := livesExpedition(t, 21)
	e := soleShip(wm).colonists()[0]
	other := soleShip(wm).colonists()[1]
	l := components.LifeOf(e)
	l.Job, l.JobSetBy = "miner", "player"
	lives.Event(components.LifeOf(e), components.EnsureStableID(e), colonistName(e),
		components.LifeOf(other), components.EnsureStableID(other), colonistName(other), lives.TieTalk)
	now := lives.Now()
	lives.AddMoodLabelled(l, "debug", "A hard day", -7, lives.TicksPerDay, now)
	sc := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
	sc.Str = 17
	id := components.EnsureStableID(e)
	name := colonistName(e)
	ties := len(l.Ties)
	until := l.Moods[len(l.Moods)-1].Until

	pod := freePod(t, wm)
	if err := wm.PutInPod(e, pod); err != nil {
		t.Fatal(err)
	}
	if wm.IsShipEntity(e) {
		t.Fatal("still on the ship's level")
	}
	sp := components.StasisPodOf(pod)
	if sp.Sleeper == nil || sp.Sleeper.Name != name || len(sp.Body) == 0 {
		t.Fatalf("pod holds %+v", sp.Sleeper)
	}
	if ac := pod.GetComponent(components.Appearance).(*components.AppearanceComponent); ac.SpriteX != podFullSpriteX {
		t.Errorf("full pod drawn at %d", ac.SpriteX)
	}
	// Two days asleep.
	c.StarDate += 2
	slept := 2 * lives.TicksPerDay
	back, err := wm.WakeSleeper(pod)
	if err != nil {
		t.Fatal(err)
	}
	bl := components.LifeOf(back)
	switch {
	case colonistName(back) != name || components.EnsureStableID(back) != id:
		t.Errorf("woke %q (%s), slept %q (%s)", colonistName(back), components.EnsureStableID(back), name, id)
	case bl.Job != "miner" || bl.JobSetBy != "player":
		t.Errorf("job %q set by %q", bl.Job, bl.JobSetBy)
	case len(bl.Ties) != ties:
		t.Errorf("%d ties, want %d", len(bl.Ties), ties)
	case back.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent).Str != 17:
		t.Error("stats not kept")
	case !wm.IsShipEntity(back) || !components.IsColonyWorker(back, soleShip(wm).name()):
		t.Error("not aboard as crew")
	}
	got := -1
	for _, m := range bl.Moods {
		if m.ID == "debug" {
			got = m.Until
		}
	}
	if got != until+slept {
		t.Errorf("mood lasts until %d, want %d (%d + %d asleep)", got, until+slept, until, slept)
	}
	if sp.Sleeper != nil || len(sp.Body) != 0 {
		t.Error("the pod still holds them")
	}
}

// The crew's own pods stand in the room above the start room, whose door
// is open: someone sent to stasis walks there and goes in. All to pods
// sends everyone and names who is left over when the pods run out.
func TestStasisWalkAndAllToPods(t *testing.T) {
	_, wm := livesExpedition(t, 22)
	lvl := soleShip(wm).level()
	hx, hy, hz := ship.HullCenter()
	reach := reachTiles(lvl, hx, hy, hz)
	first := ship.PodSpots(1)[0]
	if _, ok := reach[[2]int{first[0], first[1] + 1}]; !ok {
		t.Fatal("the first pod cannot be reached from the start room")
	}
	shipTicks(wm, 200) // the woken crew step apart
	e := soleShip(wm).colonists()[0]
	if r := wm.stasisReason(e); r != "" {
		t.Fatalf("cannot go: %s", r)
	}
	if err := wm.SendToStasis(e); err != nil {
		t.Fatal(err)
	}
	if !wm.goingToPod(e) {
		t.Fatal("not on the way")
	}
	for i := 0; i < 3000 && wm.IsShipEntity(e); i++ {
		shipTicks(wm, 1)
	}
	if wm.IsShipEntity(e) {
		pc, _ := entityPos(e)
		t.Fatalf("never reached a pod (at %d,%d)", pc.GetX(), pc.GetY())
	}

	// All to pods with one free pod reachable: one goes, the rest are named.
	free := 0
	for _, p := range soleShip(wm).pods() {
		if components.StasisPodOf(p).Sleeper == nil {
			free++
		}
	}
	if free != lives.Get().ExpeditionSleepers-1 {
		t.Fatalf("%d free pods, want %d", free, lives.Get().ExpeditionSleepers-1)
	}
	awake := len(soleShip(wm).colonists())
	sent, left := wm.AllToPods()
	if sent != awake || len(left) != 0 {
		t.Errorf("sent %d, left %v; %d awake, %d free", sent, left, awake, free)
	}
	if wm.FreePods() != free-sent {
		t.Errorf("%d pods unclaimed, want %d", wm.FreePods(), free-sent)
	}
	// Nobody else can claim a pod already claimed.
	for _, q := range soleShip(wm).colonists() {
		if !wm.goingToPod(q) {
			t.Errorf("%s not going", colonistName(q))
		}
	}
}

// With every pod taken, All to pods names everyone it could not send.
func TestStasisAllToPodsReportsLeftOver(t *testing.T) {
	_, wm := livesExpedition(t, 23)
	for _, p := range soleShip(wm).pods() {
		sp := components.StasisPodOf(p)
		if sp.Sleeper == nil {
			sp.Sleeper = &components.Person{Name: "Filler"}
		}
	}
	sent, left := wm.AllToPods()
	if sent != 0 || len(left) != len(soleShip(wm).colonists()) {
		t.Errorf("sent %d, left %v", sent, left)
	}
	if r := wm.stasisReason(soleShip(wm).colonists()[0]); r != "every pod is taken" {
		t.Errorf("reason %q", r)
	}
}

// A built pod is empty and drawn empty, and is a pod like any other.
func TestStasisBuiltPodIsEmpty(t *testing.T) {
	_, wm := livesExpedition(t, 24)
	before := len(soleShip(wm).pods())
	hx, hy, hz := ship.HullCenter()
	x, y, z := freeLandingTile(soleShip(wm).level(), hx+2, hy, hz)
	pod, err := factory.Create(stasisPodBlueprint, x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	soleShip(wm).level().AddEntity(pod)
	if len(soleShip(wm).pods()) != before+1 || components.StasisPodOf(pod).Sleeper != nil {
		t.Fatal("built pod not an empty pod aboard")
	}
	if ac := pod.GetComponent(components.Appearance).(*components.AppearanceComponent); ac.SpriteX != podEmptySpriteX {
		t.Errorf("built pod drawn at %d", ac.SpriteX)
	}
}
