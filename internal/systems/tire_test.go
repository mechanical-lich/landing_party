package systems

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// tireBody is a worker digging without end, with a life when lived.
func tireBody(lived bool) (*ecs.Entity, *components.NeedsComponent, *components.WorkerComponent) {
	e := &ecs.Entity{}
	nc := &components.NeedsComponent{MaxExhaustion: 300}
	tk := &task.Task{Action: task_requests.DigAction, Interruptible: true}
	tk.Start()
	wc := &components.WorkerComponent{CurrentTask: tk}
	e.AddComponent(&rlcomponents.PositionComponent{})
	e.AddComponent(wc)
	e.AddComponent(nc)
	e.AddComponent(&rlcomponents.AIMemoryComponent{State: "task"})
	if lived {
		e.AddComponent(&components.LifeComponent{Job: "miner"})
	}
	return e, nc, wc
}

// The day length plan, stage 2: a person who lives by the day works a whole
// 12-hour shift of exhausting work (900 turns at a turn every 10 ticks of
// the 750-tick hour) without collapsing, ending it under the idle nap
// roll's threshold for any trait (60% of the lowest max, 240); a body
// without a day tires every turn and stops at 300 as before.
func TestTiredBodyLastsAShift(t *testing.T) {
	prev := lives.Now
	lives.Now = func() int { return 0 }
	t.Cleanup(func() { lives.Now = prev })
	lvl := world.NewLevel(1, 1, 1)
	sys := &NeedsSystem{}

	e, nc, wc := tireBody(true)
	for i := 0; i < 900; i++ {
		if err := sys.UpdateEntity(lvl, e); err != nil {
			t.Fatal(err)
		}
	}
	if wc.CurrentTask == nil || nc.Exhaustion != 900/dayTireTurns {
		t.Errorf("after a 12-hour shift: exhaustion %d (want %d), task %v", nc.Exhaustion, 900/dayTireTurns, wc.CurrentTask)
	}
	// The lowest max a trait gives is 0.8 of 300 (fears_the_dark).
	if nap := 240 * sleepRollMinPct / 100; nc.Exhaustion >= nap {
		t.Errorf("a shift's tiredness %d reaches the nap roll's %d for the lowest max", nc.Exhaustion, nap)
	}

	e, nc, wc = tireBody(false)
	dug := func() bool { return wc.CurrentTask != nil && wc.CurrentTask.Action == task_requests.DigAction }
	for i := 0; i < 300 && dug(); i++ {
		_ = sys.UpdateEntity(lvl, e)
	}
	if dug() || nc.Exhaustion != 300 {
		t.Errorf("a body without a day: exhaustion %d after 300 turns, still digging %v (want 300 and the work put down)", nc.Exhaustion, dug())
	}
}
