package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Why an order waits (task_waiting.go): one reason for the hover, read from
// the game without changing it.

// holdHour holds everyone's day at hour h for the test.
func holdHour(t *testing.T, h int) {
	t.Helper()
	prev := lives.HeldHour
	lives.HeldHour = func() (int, bool) { return h, true }
	t.Cleanup(func() { lives.HeldHour = prev })
}

// hourIn is the first hour of the day e is in phase p, or -1.
func hourIn(e *ecs.Entity, p lives.Phase) int {
	name := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
	for h := 0; h < 24; h++ {
		if lives.PhaseAt(name, components.LifeOf(e), h) == p {
			return h
		}
	}
	return -1
}

// holdWorkHour holds the day at an hour e works.
func holdWorkHour(t *testing.T, e *ecs.Entity) {
	t.Helper()
	h := hourIn(e, lives.PhaseWork)
	if h < 0 {
		t.Fatal("no working hour")
	}
	holdHour(t, h)
}

func TestTaskWaitingReasons(t *testing.T) {
	_, wm, ms, e := breachRun(t, "colony", 1)
	orderAllPatches(t, wm, ms)
	at := soleShip(wm).breaches()[0]
	why := func() string { return ms.taskWaitingAt(at[0], at[1], at[2]) }

	holdWorkHour(t, e)
	if w := why(); w != "" {
		t.Fatalf("a Labourer on shift and a suit free: %q", w)
	}

	// Nobody's job: named, with the ship's word.
	workerai.SetJob(e, "farmer")
	if w := why(); w != "nobody aboard is a Labourer" {
		t.Fatalf("no Labourer: %q", w)
	}
	workerai.SetJob(e, "labourer")

	// A Labourer whose filter leaves building out.
	wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
	prev := wc.AllowedTasks
	wc.AllowedTasks = []task.TaskAction{task_requests.MineAction}
	if w := why(); !strings.Contains(w, "no Labourer aboard will take it") {
		t.Fatalf("filtered out: %q", w)
	}
	wc.AllowedTasks = prev

	// Off shift, then in their sleeping hours: the hour they are back.
	if h := hourIn(e, lives.PhaseFree); h >= 0 {
		holdHour(t, h)
		if w := why(); !strings.Contains(w, "off shift until") {
			t.Fatalf("free time: %q", w)
		}
	}
	if h := hourIn(e, lives.PhaseSleep); h >= 0 {
		holdHour(t, h)
		if w := why(); !strings.Contains(w, "sleeping hours until") {
			t.Fatalf("sleeping hours: %q", w)
		}
	}
	holdWorkHour(t, e)

	// Reading changes nothing: the order is still open, untaken.
	for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
		if isPatchTask(tk) && (tk.Completed || tk.InProgress) {
			t.Fatal("asking why changed the order")
		}
	}
}

// Nobody of the colony on the level, and a material none of the stores
// hold (other than metal and the made parts, which keep their own words).
func TestTaskWaitingNobodyAndMaterial(t *testing.T) {
	_, wm, ms, _ := breachRun(t, "colony", 1)
	lvl, owner := soleShip(wm).level(), soleShip(wm).name()
	tk := &task.Task{Action: task_requests.BuildAction, X: 1, Y: 1, Z: 0,
		Data: task_requests.BuildRequest{X: 1, Y: 1, Z: 0, Type: patchBuild, Required: 1}}
	if w := taskWaiting(lvl, "nobody's colony", "here", tk); w != "nobody here to do it" {
		t.Fatalf("no colony here: %q", w)
	}
	_ = ms
	// A material none of the stores hold.
	if w := materialWaiting(lvl, owner, &task.Task{Action: task_requests.BuildAction,
		Data: task_requests.BuildRequest{Type: patchBuild, Required: 1, Delivered: map[string]int{}}}); w != "" {
		// The hold has metal: the patch's cost is in store.
		t.Fatalf("metal in store: %q", w)
	}
	if w := materialWaiting(lvl, "nobody's colony", &task.Task{Action: task_requests.BuildAction,
		Data: task_requests.BuildRequest{Type: patchBuild, Required: 1, Delivered: map[string]int{}}}); w != "no metal in store" {
		t.Fatalf("no stores: %q", w)
	}
}

// The tutorial's status line names jobs as the hover does.
func TestNobodyIsWording(t *testing.T) {
	for job, want := range map[string]string{
		"miner":      "nobody is a Miner",
		"crafter":    "nobody is the Crafter",
		"researcher": "nobody is the Researcher",
		"refiner":    "nobody is the Refiner",
	} {
		if got := nobodyIs("", job); got != want {
			t.Errorf("%s: %q, want %q", job, got, want)
		}
	}
	if got := nobodyIs("aboard", "labourer"); got != "nobody aboard is a Labourer" {
		t.Errorf("labourer aboard: %q", got)
	}
}
