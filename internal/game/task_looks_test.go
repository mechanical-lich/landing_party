package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/tasklook"
	"github.com/mechanical-lich/mlge/task"
)

// A Patch and the ground click have looks of their own; a build is named
// with what it builds.
func TestTaskLookIDsAndLabels(t *testing.T) {
	patch := &task.Task{Action: task_requests.BuildAction, Data: task_requests.BuildRequest{Type: patchBuild}}
	bed := &task.Task{Action: task_requests.BuildAction, Data: task_requests.BuildRequest{Type: "bed"}}
	move := &task.Task{}
	mine := &task.Task{Action: task_requests.MineAction}
	for _, c := range []struct {
		t         *task.Task
		id, label string
	}{
		{patch, "patch", "Patch"},
		{bed, "build", "Build: Bed"},
		{move, "move_here", "Move"},
		{mine, "mine", "Mine"},
	} {
		if got := taskLookID(c.t); got != c.id {
			t.Errorf("look id %q, want %q", got, c.id)
		}
		if got := taskLabel(c.t); got != c.label {
			t.Errorf("label %q, want %q", got, c.label)
		}
	}
	if taskLook(patch).Color == taskLook(bed).Color {
		t.Error("a Patch square is the colour of a Build")
	}
}

// The cursor's label names its mode and, building, the structure; the
// default cursor has none.
func TestCursorLookLabel(t *testing.T) {
	s := &MainState{}
	if _, _, ok := s.cursorLook(); ok {
		t.Error("the zero mode has a look")
	}
	s.CursorMode = gui.CursorModeDefault
	if _, _, ok := s.cursorLook(); ok {
		t.Error("the default cursor has a look")
	}
	s.CursorMode, s.buildMode = gui.CursorModeBuild, "bed"
	l, label, ok := s.cursorLook()
	if !ok || label != "Build: Bed" {
		t.Errorf("build label %q (%v)", label, ok)
	}
	if want := tasklook.Get().Task("build").Color; l.Color != want {
		t.Errorf("build cursor colour %v, its squares %v", l.Color, want)
	}
	s.CursorMode = gui.CursorModeCancel
	if _, label, _ := s.cursorLook(); label != "Cancel" {
		t.Errorf("cancel label %q", label)
	}
	s.CursorMode = gui.CursorModeMine
	if l, label, _ := s.cursorLook(); label != "Mine" || l.Color != tasklook.Get().Task("mine").Color {
		t.Errorf("mine: %q %v", label, l.Color)
	}
}

// The build ghost's placement check agrees with the click: placeable where
// queueBuild posts, blocked once a build is there, and blocked for a
// ship-only structure on a site.
func TestCanPlaceBuildMatchesTheClick(t *testing.T) {
	wm := shipTestWorld(t)
	if err := wm.EnterStartingOrbit(); err != nil {
		t.Fatalf("thaw planet: %v", err)
	}
	s := wm.Current()
	if s.MainSettlement == nil || !s.ordersHere() {
		t.Skip("the site gives no player orders")
	}
	x, y := 4, 4
	if !s.canPlaceBuild("hull_wall", x, y) {
		t.Fatal("hull wall not placeable on an open site tile")
	}
	if !s.queueBuild("hull_wall", x, y, s.camera.Z) {
		t.Fatal("the click refused what the ghost allowed")
	}
	if s.canPlaceBuild("hull_wall", x, y) {
		t.Error("placeable over a build already ordered")
	}
	if names := s.taskNamesAt(x, y, s.camera.Z); names != "Build: Hull Wall" {
		t.Errorf("hover names %q", names)
	}
	if s.taskNamesAt(x+1, y, s.camera.Z) != "" {
		t.Error("an empty tile names a task")
	}
	if s.canPlaceBuild("stasis_pod", x+3, y+3) {
		t.Error("a ship-only structure is placeable on a site")
	}
	if s.queueBuild("stasis_pod", x+3, y+3, s.camera.Z) {
		t.Error("the click placed a ship-only structure on a site")
	}
}

// A bed's order is named on either tile of its footprint.
func TestTaskCoversFootprint(t *testing.T) {
	// A bed is 1 by 2; addBuildTask centres it, so a click on (5, 5)
	// orders it at (5, 6) and it covers (5, 5) and (5, 6).
	bed := &task.Task{Action: task_requests.BuildAction, X: 5, Y: 6, Data: task_requests.BuildRequest{Type: "bed"}}
	for _, at := range [][2]int{{5, 5}, {5, 6}} {
		if !taskCovers(bed, at[0], at[1]) {
			t.Errorf("the bed does not cover %v", at)
		}
	}
	for _, at := range [][2]int{{5, 4}, {5, 7}, {6, 6}} {
		if taskCovers(bed, at[0], at[1]) {
			t.Errorf("the bed covers %v", at)
		}
	}
	if taskCovers(&task.Task{Action: task_requests.MineAction, X: 1, Y: 1}, 1, 2) {
		t.Error("a mine covers its neighbour")
	}
}
