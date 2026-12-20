package workerai

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
	"github.com/stretchr/testify/assert"
)

// A worker picking its own work leaves the game's choice on radiated ground
// to someone protected, and always takes the player's order
// (radiation_avoidance_plan.md, sections 2 and 3).

func radiatedTargetTask(action task.TaskAction, x, y int) *task.Task {
	switch action {
	case task_requests.RetrieveAction:
		return &task.Task{Action: action, X: x, Y: y, Data: task_requests.RetrieveRequest{}}
	default:
		return &task.Task{Action: action, X: x, Y: y, Data: task_requests.MineRequest{X: x, Y: y, Required: 10}}
	}
}

func TestRadiationClaim(t *testing.T) {
	for _, action := range []task.TaskAction{task_requests.ForageAction, task_requests.MineAction, task_requests.RetrieveAction} {
		for _, tc := range []struct {
			name           string
			skill, ordered bool
			heal           bool
			want           bool
		}{
			{name: "unprotected, game's choice", want: false},
			{name: "resist, game's choice", skill: true, want: true},
			{name: "heal, game's choice", heal: true, want: true},
			{name: "unprotected, player's order", ordered: true, want: true},
		} {
			t.Run(string(action)+"/"+tc.name, func(t *testing.T) {
				lvl := physicalLevel(t, 12, 3)
				lvl.GetTilePtr(8, 1, 0).Radiation = 50
				st := colony(t)
				e, wc, _ := physicalWorker(lvl, 2, 1)
				switch {
				case tc.skill:
					e.AddComponent(&components.SkillsComponent{Skills: []string{skills.RadiationResist}})
				case tc.heal:
					e.AddComponent(&components.SkillsComponent{Skills: []string{skills.RadiationHeal}})
				}
				wc.AllowedTasks = nil
				tk := radiatedTargetTask(action, 8, 1)
				st.Tasks.AddTask(tk)
				if tc.ordered {
					st.MarkOrdered(tk)
				}
				got := pickAffordableTask(lvl, e, &st.Tasks, testColony)
				assert.Equal(t, tc.want, got == tk, "taken")
			})
		}
	}
}

// The same work on clean ground is taken by anyone; on clean ground reached
// only across radiation too (the route goes round or across).
func TestRadiationClaimCleanTarget(t *testing.T) {
	lvl := physicalLevel(t, 12, 3)
	for y := 0; y < 3; y++ {
		lvl.GetTilePtr(5, y, 0).Radiation = 50 // a strip between worker and target
	}
	st := colony(t)
	e, _, _ := physicalWorker(lvl, 2, 1)
	tk := radiatedTargetTask(task_requests.ForageAction, 8, 1)
	st.Tasks.AddTask(tk)
	assert.Same(t, tk, pickAffordableTask(lvl, e, &st.Tasks, testColony))
}

// A protected worker takes the game's radiated work while an unprotected
// one standing nearer leaves it (where a faction has both, the protected one
// goes).
func TestRadiationClaimProtectedTakes(t *testing.T) {
	lvl := physicalLevel(t, 12, 3)
	lvl.GetTilePtr(8, 1, 0).Radiation = 50
	st := colony(t)
	near, _, _ := physicalWorker(lvl, 7, 1)
	far, _, _ := physicalWorker(lvl, 1, 1)
	far.AddComponent(&components.SkillsComponent{Skills: []string{skills.RadiationResist}})
	tk := radiatedTargetTask(task_requests.MineAction, 8, 1)
	st.Tasks.AddTask(tk)
	assert.Nil(t, pickAffordableTask(lvl, near, &st.Tasks, testColony), "the unprotected one leaves it")
	assert.False(t, tk.InProgress, "and it stays open")
	assert.Same(t, tk, pickAffordableTask(lvl, far, &st.Tasks, testColony), "the protected one takes it")
}

// The fetch of what a player's mine order brought out is the player's order
// too; of a game's mine, the game's.
func TestRadiationMinedDropInheritsOrder(t *testing.T) {
	for _, ordered := range []bool{false, true} {
		lvl := physicalLevel(t, 12, 3)
		st := colony(t)
		e, _, _ := physicalWorker(lvl, 2, 1)
		e.AddComponent(&components.SettlementComponent{Name: testColony})
		mine := radiatedTargetTask(task_requests.MineAction, 8, 1)
		if ordered {
			st.MarkOrdered(mine)
		}
		ore := &ecs.Entity{Blueprint: "metal_ore"}
		ore.AddComponent(&rlcomponents.ItemComponent{})
		queueRetrieveTask(e, ore, 7, 1, 0, mine)
		fetch := st.Tasks.GetTasks()[len(st.Tasks.GetTasks())-1]
		assert.Equal(t, ordered, st.Ordered(fetch), "ordered %v", ordered)
	}
}
