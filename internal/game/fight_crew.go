package game

import (
	"fmt"
	"slices"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/mlge/ecs"
)

// Who else comes to a fight (docs/brainstorm/ship_combat_plan.md, stage 1,
// piece 3a), after the first Gunner, the one who patches and the one who
// mends: whoever has the Pilot's or the Sensors job, whatever the hour; then
// one person for every gun nobody works, unless one can reach the tactical
// console, where one works them all. Only those awake; nobody is woken, and
// nobody without the job stands in for the bridge. All of it is called from
// a fight's own look (lookAfterCrew) and ends with the fight.

// bridgeJobs is the jobs a fight calls to their own posts.
var bridgeJobs = []string{jobPilot, jobSensors}

// bridgeLast reports, in a fight, those whose own job is one of bridgeJobs:
// the other calls take them only with nobody else. nil outside one.
func (wm *WorldManager) bridgeLast(sh *playerShip) func(*ecs.Entity) bool {
	if !wm.fighting(sh) {
		return nil
	}
	return func(e *ecs.Entity) bool {
		l := components.LifeOf(e)
		return l != nil && slices.Contains(bridgeJobs, l.Job)
	}
}

// callTheRest calls the bridge and the rest of the guns, every gunCallLooks
// looks.
func (wm *WorldManager) callTheRest(sh *playerShip) {
	sh.dropGone()
	if sh.fightCallWait > 0 {
		sh.fightCallWait--
		return
	}
	sh.fightCallWait = gunCallLooks - 1
	sh.tryPostsAgain()
	lvl := sh.level()
	for _, job := range bridgeJobs {
		if e := workerai.CallHolder(lvl, sh.name(), job); e != nil {
			sh.bridgeCalled = append(sh.bridgeCalled, e)
			wm.report(sh, wm.shipWord(sh), fmt.Sprintf("%s is called to the bridge.", colonistName(e)), false) // DRAFT
		}
	}
	if !sh.firing() || sh.rec.DriveDown() || sh.gunsDry {
		sh.endMoreGunners()
		return
	}
	if sh.patchCalled == nil || sh.damaged() && sh.mendCalled == nil && !workerai.AtWorkAs(lvl, sh.name(), jobEngineer) {
		return // someone to patch and someone to mend come first
	}
	at := workerai.WorkingAs(lvl, sh.name(), jobGunner)
	if at == 0 {
		return // the first is callGunner's
	}
	want := sh.gunnersNeeded()
	for ; at < want; at++ {
		e := workerai.CallToPost(lvl, sh.name(), jobGunner, wm.bridgeLast(sh))
		if e == nil {
			return
		}
		sh.moreGunners = append(sh.moreGunners, e)
		wm.report(sh, wm.shipWord(sh), fmt.Sprintf("%s is called to another gun.", colonistName(e)), false) // DRAFT
	}
}

// tryPostsAgain has those who came to a fight's posts and stand at none try
// every one of them again. A post somebody found no way to is passed over
// until bedtime (workerai), and in the crush as a fight begins the way may be
// blocked for a moment only.
func (sh *playerShip) tryPostsAgain() {
	for _, e := range sh.colonists() {
		l := components.LifeOf(e)
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || l == nil || wc.Post != "" || l.WorkingJob() != jobGunner && !slices.Contains(bridgeJobs, l.WorkingJob()) {
			continue
		}
		wc.PostsOut = nil
	}
}

// gunnersNeeded is how many it takes to work every gun aboard sh that can be
// walked to: one, with a way to the tactical console.
func (sh *playerShip) gunnersNeeded() int {
	people := sh.colonists()
	if len(people) == 0 {
		return 0
	}
	at := placeOf(people[0])
	can := workerai.Walkable(sh.level(), at[0], at[1], at[2], nil)
	beside := func(e *ecs.Entity) bool {
		p := placeOf(e)
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				if can[[3]int{p[0] + dx, p[1] + dy, p[2]}] {
					return true
				}
			}
		}
		return false
	}
	for _, list := range [][]*ecs.Entity{sh.level().Entities, sh.level().StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == gunConsole && !unusableAboard(sh, e) && beside(e) {
				return 1
			}
		}
	}
	n := 0
	for _, g := range sh.guns() {
		if beside(g) {
			n++
		}
	}
	return n
}

// dropGone lets go of those called who can no longer answer.
func (sh *playerShip) dropGone() {
	gone := func(jobs ...string) func(*ecs.Entity) bool {
		return func(e *ecs.Entity) bool {
			for _, j := range jobs {
				if sh.answers(e, j) {
					return false
				}
			}
			workerai.EndCall(e)
			return true
		}
	}
	sh.moreGunners = slices.DeleteFunc(sh.moreGunners, gone(jobGunner))
	sh.bridgeCalled = slices.DeleteFunc(sh.bridgeCalled, gone(bridgeJobs...))
}

// spareGunner sends the last of the other Gunners back, for work that comes
// first; false with none.
func (sh *playerShip) spareGunner() bool {
	n := len(sh.moreGunners)
	if n == 0 {
		return false
	}
	workerai.EndCall(sh.moreGunners[n-1])
	sh.moreGunners = sh.moreGunners[:n-1]
	return true
}

// endMoreGunners sends the Gunners but the first back to their own work.
func (sh *playerShip) endMoreGunners() {
	for sh.spareGunner() {
	}
}

// endBridgeCalls sends those called to the bridge back to their own hours.
func (sh *playerShip) endBridgeCalls() {
	for _, e := range sh.bridgeCalled {
		workerai.EndCall(e)
	}
	sh.bridgeCalled, sh.fightCallWait = nil, 0
}
