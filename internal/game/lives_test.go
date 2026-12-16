package game

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// livesExpedition is a human (colony) New Expedition, its crew and pods
// aboard.
func livesExpedition(t *testing.T, seed int64) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	noWakeOnSeed(t)
	useContentTables(t)
	isolateSettlements(t)
	c, wm, err := newExpedition("Lives", seed, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(soleShip(wm).colonists()) != 0 {
		t.Fatalf("%d awake at the start, want none", len(soleShip(wm).colonists()))
	}
	wakeCrew(t, wm, lives.Get().ExpeditionSleepers) // the ship's crew, as the lives tests were written
	return c, wm
}

// shipPeople is the ship's colonists' Persons and its pods' sleepers, in
// level order.
func shipPeople(wm *WorldManager) (crew, sleepers []components.Person) {
	for _, e := range soleShip(wm).colonists() {
		crew = append(crew, lives.PersonOf(e))
	}
	for _, p := range soleShip(wm).pods() {
		if s := components.StasisPodOf(p).Sleeper; s != nil {
			sleepers = append(sleepers, *s)
		}
	}
	return
}

// A human run's ship: every starting colonist has a life of this
// expedition; the data's count of pods stand in the hull, each with a
// whole person asleep in it, none in the start room; the same seed gives
// the same people, another seed others.
func TestLivesShipSeeded(t *testing.T) {
	_, wm := livesExpedition(t, 11)
	crew, sleepers := shipPeople(wm)
	if len(crew) == 0 {
		t.Fatal("no crew aboard")
	}
	for _, p := range crew {
		if p.Life.Origin != lives.OriginExpedition || p.Life.Age == 0 || len(p.Life.Traits) < 2 || len(p.Life.Past) == 0 {
			t.Errorf("crew member %+v", p)
		}
	}
	want := lives.Get().Sleepers - lives.Get().ExpeditionSleepers // the crew are woken (livesExpedition)
	if len(sleepers) != want || wm.SleepersLeft() != want || want != 24 {
		t.Fatalf("%d sleepers (%d left), want %d", len(sleepers), wm.SleepersLeft(), want)
	}
	for _, p := range sleepers {
		if p.Name == "" || p.Life.Age == 0 || len(p.Life.Traits) < 2 || p.Build == "" {
			t.Errorf("sleeper %+v", p)
		}
	}
	// The crew's names on the entities are the rolled ones, not the
	// factory's throwaway roll.
	for i, e := range soleShip(wm).colonists() {
		if colonistName(e) != crew[i].Name {
			t.Errorf("colonist %d named %q, life says %q", i, colonistName(e), crew[i].Name)
		}
	}

	_, wm2 := livesExpedition(t, 11)
	crew2, sleepers2 := shipPeople(wm2)
	if !reflect.DeepEqual(crew, crew2) || !reflect.DeepEqual(sleepers, sleepers2) {
		t.Error("seed 11 twice gave different people")
	}
	_, wm3 := livesExpedition(t, 12)
	_, sleepers3 := shipPeople(wm3)
	if reflect.DeepEqual(sleepers, sleepers3) {
		t.Error("seeds 11 and 12 gave the same sleepers")
	}
}

// Waking a sleeper empties the pod and puts that same person aboard as a
// ship colonist beside it, their traits applied; an empty pod cannot be
// woken; the pod is never a thing that can be hurt.
func TestLivesWakeSleeper(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	pod := firstSleeperPod(t, wm)
	sp := components.StasisPodOf(pod)
	who := *sp.Sleeper
	// Nothing can destroy a pod: it has no health to lose, nothing attacks
	// it, and it is a static entity (the clean-up's death pass walks only
	// the moving ones).
	if components.IsAttackTarget(pod) || pod.HasComponent(rlcomponents.Health) || !pod.HasComponent(rlcomponents.Inanimate) {
		t.Fatal("a pod can be destroyed")
	}
	if wm.wakeReason(pod) != "" {
		t.Fatalf("cannot wake: %s", wm.wakeReason(pod))
	}
	before := len(soleShip(wm).colonists())
	e, err := wm.WakeSleeper(pod)
	if err != nil {
		t.Fatal(err)
	}
	if len(soleShip(wm).colonists()) != before+1 || !wm.IsShipEntity(e) || !components.IsColonyWorker(e, soleShip(wm).name()) {
		t.Fatalf("woken colonist not aboard: %d -> %d", before, len(soleShip(wm).colonists()))
	}
	got := lives.PersonOf(e)
	if !reflect.DeepEqual(got, who) {
		t.Errorf("woke %+v, slept %+v", got, who)
	}
	if sp.Sleeper != nil || wm.SleepersLeft() != lives.Get().Sleepers-lives.Get().ExpeditionSleepers-1 {
		t.Error("the pod still holds them")
	}
	if ac := pod.GetComponent(components.Appearance).(*components.AppearanceComponent); ac.SpriteX != podEmptySpriteX {
		t.Errorf("empty pod drawn at %d", ac.SpriteX)
	}
	if _, err := wm.WakeSleeper(pod); err == nil {
		t.Error("woke an empty pod")
	}
	// They step out into the start room (by the hold and the bunks).
	hx, hy, hz := ship.HullCenter()
	ec := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if d := absI(hx-ec.GetX()) + absI(hy-ec.GetY()); d > 4 || ec.GetZ() != hz {
		t.Errorf("woke at %d,%d, the start room's centre is %d,%d", ec.GetX(), ec.GetY(), hx, hy)
	}
	// The ship's roster cap holds for waking as for beaming up.
	runShip(wm.Campaign).RosterCap = len(soleShip(wm).colonists())
	if r := wm.wakeReason(firstSleeperPod(t, wm)); !strings.Contains(r, "beam someone down") {
		t.Errorf("full ship: reason %q", r)
	}
}

// A person who dies leaves a grave marker holding who they were where they
// fell, and a Legends line naming them with their age and origin; a robot
// leaves neither marker nor person line.
func TestLivesDeathLeavesGrave(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	c.History = history.New(1)
	c.StarDate = 42
	ms := soleShip(wm).ms
	e := soleShip(wm).colonists()[0]
	l := *components.LifeOf(e)
	name := colonistName(e)
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	e.AddComponent(&rlcomponents.DeadComponent{})
	ms.cleanUpSystem.Update(ms.level)

	var grave *ecs.Entity
	for _, g := range ms.level.StaticEntities {
		if components.GraveOf(g) != nil {
			grave = g
		}
	}
	if grave == nil {
		t.Fatal("no grave marker")
	}
	gpc := grave.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if gpc.GetX() != x || gpc.GetY() != y || gpc.GetZ() != z {
		t.Errorf("grave at %d,%d,%d, died at %d,%d,%d", gpc.GetX(), gpc.GetY(), gpc.GetZ(), x, y, z)
	}
	g := components.GraveOf(grave)
	if g.Person.Name != name || !reflect.DeepEqual(g.Person.Life, l) || g.Place != "the ship" || g.Died == "" {
		t.Errorf("grave holds %+v", g)
	}
	text := strings.Join(lifeLines(grave), "\n")
	if !strings.Contains(text, name) || !strings.Contains(text, "Age:") {
		t.Errorf("grave reads %q", text)
	}
	died := loreLive(c.History, "person_died")
	if len(died) != 1 {
		t.Fatalf("%d person deaths recorded", len(died))
	}
	lib, _ := history.DefaultLibrary()
	line := c.History.Render(lib, &died[0], "")
	if !strings.Contains(line, name) || !strings.Contains(line, ", of this expedition,") {
		t.Errorf("Legends line %q", line)
	}
}

// Where someone dies on a tile that cannot hold a marker, it goes on the
// nearest that can; with none in reach, there is none.
func TestLivesGraveSpot(t *testing.T) {
	useContentTables(t)
	lvl := world.NewLevel(20, 20, 1)
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			lvl.SetFloor(x, y, 0, "hull_floor", 0)
		}
	}
	lvl.SetMiddle(5, 5, 0, "hull_wall", 0)
	if x, y, ok := graveSpot(lvl, 5, 5, 0); !ok || absI(x-5) > 1 || absI(y-5) > 1 || (x == 5 && y == 5) {
		t.Errorf("wall tile: grave at %d,%d (%v)", x, y, ok)
	}
	if x, y, ok := graveSpot(lvl, 8, 8, 0); !ok || x != 8 || y != 8 {
		t.Errorf("open floor: grave at %d,%d (%v)", x, y, ok)
	}
	empty := world.NewLevel(30, 30, 1) // no floor anywhere: open space
	if _, _, ok := graveSpot(empty, 10, 10, 0); ok {
		t.Error("a grave in the void")
	}
}

// Printing is gone for humans: no bio-printer in the build data or the
// colony's menu, no print_colonist recipe or unit; the other races' prints
// stay.
func TestLivesNoHumanPrinting(t *testing.T) {
	useContentTables(t)
	useRealCosts(t)
	if b := construction.GetBuildable("bio_printer"); b.Name != "" {
		t.Errorf("bio_printer still buildable: %+v", b)
	}
	for _, c := range buildMenuOf(colonySettlement(t), false) {
		for _, k := range c.Types {
			if k == "bio_printer" {
				t.Error("bio_printer in the colony's build menu")
			}
		}
	}
	if _, ok := crafting.GetRecipe("print_colonist"); ok {
		t.Error("print_colonist still a recipe")
	}
	for _, u := range colonySettlement(t).Units {
		if u == "print_colonist" {
			t.Error("print_colonist still a colony unit")
		}
	}
	for _, k := range []string{"print_greyish", "print_enforcer"} {
		if _, ok := crafting.GetRecipe(k); !ok {
			t.Errorf("other race's %s gone", k)
		}
	}
}

// A grey run has no pods and its crew no lives (lives are for humans).
func TestLivesNotForGreys(t *testing.T) {
	_, wm := greyRun(t, 3, 0)
	if n := len(soleShip(wm).pods()); n != 0 {
		t.Errorf("%d pods aboard a saucer", n)
	}
	for _, e := range soleShip(wm).colonists() {
		if components.LifeOf(e) != nil {
			t.Errorf("grey %s has a life", e.Blueprint)
		}
	}
}

// With every awake colonist gone the run goes on while a sleeper is left,
// and ends once the pods are empty too.
func TestLivesWipeWaitsForSleepers(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	for _, e := range soleShip(wm).colonists() {
		ms.level.RemoveEntity(e)
	}
	if wm.TotalColonists() != 0 {
		t.Fatalf("%d colonists left", wm.TotalColonists())
	}
	ms.checkTotalWipe()
	if c.Lost {
		t.Fatal("lost with sleepers aboard")
	}
	for _, p := range soleShip(wm).pods() {
		components.StasisPodOf(p).Sleeper = nil
	}
	ms.checkTotalWipe()
	if !c.Lost {
		t.Error("not lost with no one left")
	}
}

// A save keeps everything: the crew's lives, the pods' sleepers, an empty
// pod, a grave's dead.
func TestLivesSaveRoundTrip(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	if _, err := wm.WakeSleeper(firstSleeperPod(t, wm)); err != nil {
		t.Fatal(err)
	}
	e := soleShip(wm).colonists()[0]
	g := ms.leaveGrave(ms.level, e, "the ship", "")
	if g == nil {
		t.Fatal("no grave")
	}
	type snap struct {
		lives    []components.LifeComponent
		sleepers []*components.Person
		graves   []components.GraveComponent
	}
	take := func(lvl *world.Level) snap {
		var s snap
		for _, x := range lvl.Entities {
			if l := components.LifeOf(x); l != nil {
				s.lives = append(s.lives, *l)
			}
		}
		for _, x := range lvl.StaticEntities {
			if p := components.StasisPodOf(x); p != nil {
				s.sleepers = append(s.sleepers, p.Sleeper)
			}
			if gr := components.GraveOf(x); gr != nil {
				s.graves = append(s.graves, *gr)
			}
		}
		return s
	}
	before := take(ms.level)
	raw, err := json.Marshal(world.SaveLevel(ms.level))
	if err != nil {
		t.Fatal(err)
	}
	var data world.SaveData
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	after := take(world.LoadSaveData(data))
	if len(before.lives) == 0 || len(before.graves) != 1 || before.sleepers[0] != nil {
		t.Fatalf("before: %+v", before)
	}
	if !reflect.DeepEqual(before, after) {
		t.Errorf("save lost something:\nbefore %+v\nafter  %+v", before, after)
	}
}

// wakeCrew wakes the first n sleepers aboard (colonist lives, after play: a
// human run starts with nobody awake), for tests written when six started
// awake.
func wakeCrew(t *testing.T, wm *WorldManager, n int) {
	t.Helper()
	for _, p := range soleShip(wm).pods() {
		if n == 0 {
			return
		}
		if components.StasisPodOf(p).Sleeper == nil {
			continue
		}
		if _, err := wm.WakeSleeper(p); err != nil {
			t.Fatalf("wake: %v", err)
		}
		n--
	}
	if n > 0 {
		t.Fatalf("%d short of sleepers to wake", n)
	}
}

// noWakeOnSeed: a new expedition in this test starts as the game does, with
// everyone asleep.
func noWakeOnSeed(t *testing.T) {
	testWakeOnSeed = false
	t.Cleanup(func() { testWakeOnSeed = true })
}

// firstSleeperPod is the first pod aboard with someone in it.
func firstSleeperPod(t *testing.T, wm *WorldManager) *ecs.Entity {
	t.Helper()
	for _, p := range soleShip(wm).pods() {
		if components.StasisPodOf(p).Sleeper != nil {
			return p
		}
	}
	t.Fatal("no sleeper aboard")
	return nil
}

// TestTutorialHeldHourInEveryDayShift: the hour the tutorial holds the day
// at is a working hour for every job's day shift, whether the person is an
// early riser, a late riser or neither. Outside it a person woken in the
// tutorial is in their sleeping hours and goes straight to bed.
func TestTutorialHeldHourInEveryDayShift(t *testing.T) {
	// A name whose guard works the day shift (the night shift is the one
	// exception the held hour cannot cover).
	name := ""
	for i := 0; i < 100 && name == ""; i++ {
		if n := fmt.Sprintf("Day %d", i); !lives.NightGuard(n, 30) {
			name = n
		}
	}
	if name == "" {
		t.Fatal("no day-shift name found")
	}
	for _, j := range lives.Get().Jobs {
		for _, chrono := range []int{-1, 0, 1} {
			l := &components.LifeComponent{Job: j.ID, Age: 30, Chrono: chrono}
			if p := lives.PhaseAt(name, l, tutorialHeldHour); p != lives.PhaseWork {
				sh, _ := lives.ShiftOf(name, l)
				t.Errorf("job %s chrono %d: hour %d is %s, shift %d to %d", j.ID, chrono, tutorialHeldHour, p, sh.Start, sh.End)
			}
		}
	}
}

// TestTitleClockIsTheCampaigns: in a campaign the window title's date and
// hour are the campaign clock's, whatever the level in view holds (a
// fixed-light level's own hour never moves while its day counter climbs).
func TestTitleClockIsTheCampaigns(t *testing.T) {
	c := &campaign.Campaign{StarDate: 7, StarTick: lives.TickOfHour(15)}
	lvl := world.NewLevel(4, 4, 1)
	lvl.Hour, lvl.Day = 10, 99
	s := &MainState{campaign: c, level: lvl}
	if got, want := s.titleClock(), "Star Date:7 Hour:15 Speed:x1"; got != want {
		t.Errorf("title clock %q, want %q", got, want)
	}
	s.campaign = nil
	if got, want := s.titleClock(), "Day:99 Hour:10 Speed:x1"; got != want {
		t.Errorf("title clock with no campaign %q, want %q", got, want)
	}
}
