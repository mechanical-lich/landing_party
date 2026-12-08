package gui

import "testing"

// A change of the task named on a tile rebuilds the hover panel.
func TestTileInfoEqualSeesTheTaskName(t *testing.T) {
	a := HoveredTileInfo{X: 1, Y: 2, TaskName: "Mine"}
	b := a
	if !tileInfoEqual(a, b) {
		t.Fatal("equal infos differ")
	}
	b.TaskName = "Build: Bed"
	if tileInfoEqual(a, b) {
		t.Error("a new task name is not seen")
	}
}
