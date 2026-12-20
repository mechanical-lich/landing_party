package game

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/task"
)

// The player's orders and radiation (radiation_avoidance_plan.md, section
// 3): the game's own choice of work keeps the unprotected off radiated
// ground (internal/director, workerai.radiationKeepsOff), but an order the
// player gives by hand is carried out whatever the ground and whoever takes
// it. A task records that the player gave it (settlement.MarkOrdered): every
// task the player's input queues, by a click, a drag, a key, is marked as
// it is queued. The director's orders, though they go through the same
// queue functions, are given outside the input and stay unmarked.

// asPlayerOrder runs f, the handling of one piece of the player's input, and
// marks every task it queued on the settlement as the player's order. A
// handler that ran the simulation (the clock moved) marks nothing: what
// was queued then may be the game's.
func (s *MainState) asPlayerOrder(f func()) {
	st := s.MainSettlement
	if st == nil || !s.ordersHere() {
		f()
		return
	}
	before := make(map[*task.Task]bool, len(st.Tasks.GetTasks()))
	for _, t := range st.Tasks.GetTasks() {
		before[t] = true
	}
	tick := s.tick
	f()
	if s.tick != tick || s.MainSettlement != st {
		return
	}
	for _, t := range st.Tasks.GetTasks() {
		if !before[t] {
			st.MarkOrdered(t)
		}
	}
}

// radiationHoverNote is what an order's hover adds on radiated ground: how
// strong the radiation is, and whether the player's people who would take
// the order are protected. "" on clean ground, or where the player gives no
// orders. DRAFT text.
func (s *MainState) radiationHoverNote(x, y, z int) string {
	if s.level == nil || !s.ordersHere() {
		return ""
	}
	r := world.RadiatedTarget(s.level, x, y, z)
	if r == 0 {
		return ""
	}
	total, safe := 0, 0
	for _, e := range s.level.Entities {
		if !components.IsColonyWorker(e, s.colonyName()) {
			continue
		}
		total++
		if skills.RadiationProtected(e) {
			safe++
		}
	}
	who := s.unitsWord()
	switch {
	case total > 0 && safe == total:
		return fmt.Sprintf("DRAFT. Radiated ground (%d). All your %s are protected.", r, who)
	case safe > 0:
		return fmt.Sprintf("DRAFT. Radiated ground (%d). %d of %d %s are protected; an unprotected one may still go, and be hurt.", r, safe, total, who)
	default:
		return fmt.Sprintf("DRAFT. Radiated ground (%d). None of your %s is protected: whoever goes will be hurt.", r, who)
	}
}
