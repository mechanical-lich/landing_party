package settlement

import (
	"image/color"

	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/mlge/task"
)

var Settlements map[string]*Settlement = make(map[string]*Settlement)

type Settlement struct {
	Name    string
	Color   color.Color
	CenterX int
	CenterY int
	CenterZ int
	Tasks   task.TaskScheduler
	// pendingBound holds loaded entity-bound tasks until RelinkTasks runs.
	pendingBound []boundTask
	KnownTechs   []string
	// ordered is the queued tasks the player gave by hand (saved with each
	// task): the game's own choice of work keeps the unprotected off
	// radiated ground, a player's order never (radiation_avoidance_plan.md,
	// section 3).
	ordered map[*task.Task]bool
}

// MarkOrdered records that the player gave t by hand.
func (s *Settlement) MarkOrdered(t *task.Task) {
	if t == nil {
		return
	}
	if s.ordered == nil {
		s.ordered = map[*task.Task]bool{}
	}
	if len(s.ordered) >= 64 {
		for o := range s.ordered {
			if o.Completed {
				delete(s.ordered, o) // done with: nothing reads it again
			}
		}
	}
	s.ordered[t] = true
}

// Ordered reports whether the player gave t by hand (false for one the
// game chose: a director's, a worker's own follow-up).
func (s *Settlement) Ordered(t *task.Task) bool {
	return s != nil && t != nil && s.ordered[t]
}

func NewSettlement(centerX, centerY, centerZ int) *Settlement {
	name := ""
	for _, ok := Settlements[name]; ok || name == ""; {
		name = lore.RandomSettlementName()
		_, ok = Settlements[name]
	}
	s := &Settlement{
		Name:    name,
		CenterX: centerX,
		CenterY: centerY,
		CenterZ: centerZ,
	}
	Settlements[name] = s
	return s
}

func (s *Settlement) HasTech(key string) bool {
	for _, t := range s.KnownTechs {
		if t == key {
			return true
		}
	}
	return false
}

func (s *Settlement) UnlockTech(key string) {
	if !s.HasTech(key) {
		s.KnownTechs = append(s.KnownTechs, key)
	}
}

func (s *Settlement) KnownTechSet() map[string]bool {
	set := make(map[string]bool, len(s.KnownTechs))
	for _, k := range s.KnownTechs {
		set[k] = true
	}
	return set
}
