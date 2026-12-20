package settlement

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Whether the player ordered a task survives a save, for a plain task and an
// entity-bound one (radiation_avoidance_plan.md, section 3).
func TestOrderedRoundTrips(t *testing.T) {
	item := &ecs.Entity{Blueprint: "metal_ore"}
	id := components.EnsureStableID(item)
	s := &Settlement{Name: "s"}
	mine := &task.Task{X: 1, Y: 2, Action: task_requests.MineAction, Data: task_requests.MineRequest{X: 1, Y: 2, Required: 50}}
	fetch := &task.Task{X: 3, Y: 4, Action: task_requests.RetrieveAction, Data: task_requests.RetrieveRequest{Item: item}}
	game := &task.Task{X: 5, Y: 6, Action: task_requests.MineAction, Data: task_requests.MineRequest{X: 5, Y: 6, Required: 50}}
	for _, tk := range []*task.Task{mine, fetch, game} {
		s.Tasks.AddTask(tk)
	}
	s.MarkOrdered(mine)
	s.MarkOrdered(fetch)

	out := roundTrip(t, s)
	out.RelinkTasks(func(got string) *ecs.Entity {
		if got == id {
			return item
		}
		return nil
	})
	byX := map[int]*task.Task{}
	for _, tk := range out.Tasks.GetTasks() {
		byX[tk.X] = tk
	}
	if len(byX) != 3 {
		t.Fatalf("%d tasks after the round trip, want 3", len(byX))
	}
	for x, want := range map[int]bool{1: true, 3: true, 5: false} {
		if got := out.Ordered(byX[x]); got != want {
			t.Errorf("task at x %d: ordered %v, want %v", x, got, want)
		}
	}
}
