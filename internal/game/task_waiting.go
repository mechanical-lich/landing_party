package game

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Why an order waits, for the tile hover panel's "Waiting:" line and the
// tutorial's status line. Each reason reads the simulation and changes
// nothing. One reason is given, the most useful first: nobody here whose
// work it is, the station has no power, vacuum work with no suit, a
// material none of the stores hold, everyone whose work it is off shift.
// Whether the tile can be reached is not asked: that is a path search,
// too dear for every frame of a hover.

// jobArticle is "the" for a job bound to a workplace (the Crafter at the
// workbench, the Researcher at the lab) and "a" for one that is not (a
// Miner, a Labourer), as the tutorial has always said them.
func jobArticle(id string) string {
	if j := lives.Get().Job(id); j != nil && len(j.Workplaces) > 0 {
		return "the"
	}
	return "a"
}

// nobodyIs is "nobody is a Miner", or with where ("here", "aboard")
// "nobody aboard is a Labourer" (DRAFT).
func nobodyIs(where, job string) string {
	if where != "" {
		where += " "
	}
	return "nobody " + where + "is " + jobArticle(job) + " " + lives.JobName(job) // DRAFT
}

// waitWhere is the hover's word for this level: "aboard" on the ship,
// "here" on a site.
func (s *MainState) waitWhere() string {
	if s.aboardShip() {
		return "aboard"
	}
	return "here"
}

// colonyWorkersOn is owner's living workers on level, in its order.
func colonyWorkersOn(level *world.Level, owner string) []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range level.Entities {
		if e == nil || e.HasComponent(rlcomponents.Dead) || !e.HasComponents(components.Worker, components.Settlement) {
			continue
		}
		if e.GetComponent(components.Settlement).(*components.SettlementComponent).Name == owner {
			out = append(out, e)
		}
	}
	return out
}

// taskWaiting is why order t on level waits (DRAFT), or "" when nothing
// the hover can name holds it. where is "aboard" or "here". An order in
// progress is only asked about its materials: someone has it.
func taskWaiting(level *world.Level, owner, where string, t *task.Task) string {
	if level == nil || t == nil || t.Completed {
		return ""
	}
	if why := workerai.TakeApartWaiting(level, t); why != "" {
		return why // its fixture in use (take_apart.go)
	}
	if task_requests.IsDoorAction(t.Action) {
		return workerai.DoorWaiting(level, colonyWorkersOn(level, owner), t) // an airlock's door (door_orders.go)
	}
	var takers []*ecs.Entity
	if !t.InProgress {
		takers = takersOf(level, owner, t)
		if len(takers) == 0 {
			return nobodyTakes(level, owner, where, t)
		}
		if why := workerai.AirlockHolds(level, takers, t); why != "" {
			return why // behind a rival's locked door (airlock_use.go)
		}
		if workerai.Unpowered != nil && workerai.Unpowered(level, t) {
			return "the station has no power while the FTL drive is down" // DRAFT
		}
		if workerai.TaskInVacuum(level, t) {
			if why := vacuumTaskWaiting(level, owner, t); why != "" {
				return why
			}
		}
	}
	if why := metalWaiting(level, owner, t); why != "" {
		return why
	}
	if why := partWaiting(level, owner, t); why != "" {
		return why
	}
	if why := materialWaiting(level, owner, t); why != "" {
		return why
	}
	if !t.InProgress {
		return offShiftWaiting(takers)
	}
	return ""
}

// takersOf is owner's workers on level whose work t is.
func takersOf(level *world.Level, owner string, t *task.Task) []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range colonyWorkersOn(level, owner) {
		if workerai.WouldTake(level, e, t) {
			out = append(out, e)
		}
	}
	return out
}

// nobodyTakes is why nobody of owner's on level would take t (DRAFT):
// nobody here at all; nobody holds a job whose work it is (named); someone
// does but will not take it now (their task filter, a feud, a shunned room).
func nobodyTakes(level *world.Level, owner, where string, t *task.Task) string {
	workers := colonyWorkersOn(level, owner)
	if len(workers) == 0 {
		return "nobody " + where + " to do it" // DRAFT
	}
	jobs := workerai.JobsTaking(t)
	if len(jobs) == 0 {
		return "nobody " + where + " does this work" // DRAFT
	}
	for _, j := range jobs {
		if workerai.JobHolders(level, owner, j, nil) > 0 {
			return "no " + lives.JobName(j) + " " + where + " will take it now (task filters?)" // DRAFT
		}
	}
	return nobodyIs(where, jobs[0])
}

// materialWaiting is why order t waits for any material it still needs
// with none in owner's stores on level (DRAFT), naming the first such in
// its needs' order; "" when it needs none or each is in store. Metal and
// made parts have their longer reasons (metalWaiting, partWaiting).
func materialWaiting(level *world.Level, owner string, t *task.Task) string {
	needs := workerai.TaskNeeds(t)
	if len(needs) == 0 {
		return ""
	}
	stock := storage.Summarize(storage.LevelProvider{Level: level}, []string{owner})
	for _, n := range needs {
		if n.Delivered < n.Required && stock[n.Blueprint] == 0 {
			return "no " + strings.ReplaceAll(n.Blueprint, "_", " ") + " in store" // DRAFT
		}
	}
	return ""
}

// offShiftWaiting is why takers, each someone whose work the order is, are
// not at it (DRAFT): every one in their sleeping hours, or every one off
// shift, with the hour the first is back at work; "" when the day is not
// kept or one is working.
func offShiftWaiting(takers []*ecs.Entity) string {
	if !lives.Active() || len(takers) == 0 {
		return ""
	}
	asleep, back := true, -1
	for _, e := range takers {
		l := components.LifeOf(e)
		if l == nil || l.Drafted {
			return "" // a robot, or someone drafted: no day to keep
		}
		name := ""
		if dc, ok := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok {
			name = dc.Name
		}
		switch lives.PhaseAt(name, l, lives.HourNow()) {
		case lives.PhaseWork, lives.PhaseNone:
			return ""
		case lives.PhaseFree:
			asleep = false
		}
		if sh, ok := lives.ShiftOf(name, l); ok && (back < 0 || hoursUntil(sh.Start) < hoursUntil(back)) {
			back = sh.Start
		}
	}
	who := "everyone who would do it is"
	if len(takers) == 1 {
		who = "the one who would do it is"
	}
	when := ""
	if back >= 0 {
		when = fmt.Sprintf(" until %02d:00", back)
	}
	if asleep {
		return who + " in their sleeping hours" + when // DRAFT
	}
	return who + " off shift" + when // DRAFT
}

// hoursUntil is how many hours from now until hour h of the day.
func hoursUntil(h int) int {
	return ((h-lives.HourNow())%24 + 24) % 24
}
