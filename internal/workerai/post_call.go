package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Calling someone to a post (ship_combat_plan.md, stage 1, piece 1): the
// order to fire wants a Gunner now, not when somebody next thinks about
// their job. The one called (LifeComponent.Called) works at the post's job
// whatever their own job and hours until the call ends; their own job is
// never touched, so they go back to it, to their free time or to bed.

// CallToPost calls one of sname's people on level to job's posts and
// returns them; nil when nobody can come: nobody free, or none who can walk to one. Those whose job it is
// are called first; then those who chose their own job before those the
// player gave one; then those on shift; then the most apt.
func CallToPost(level *world.Level, sname, job string) *ecs.Entity {
	j := lives.Get().Job(job)
	if level == nil || !postJob(j) || lives.Now == nil {
		return nil
	}
	var best *ecs.Entity
	bestRank := -1.0
	for _, e := range level.Entities {
		if !components.IsColonyWorker(e, sname) || !free(e) {
			continue
		}
		l := lifeOf(e)
		rank := 100 + aptitude(e, j.Stat)
		for _, t := range l.Traits {
			if hasStr(j.Traits, t) {
				rank += 3
			}
		}
		if PhaseOf(e) == lives.PhaseWork {
			rank += 1000
		}
		if l.JobSetBy == "" {
			rank += 2000
		}
		if l.Job == job {
			rank += 4000
		}
		if rank > bestRank && reachablePost(level, e, j.Posts) {
			best, bestRank = e, rank
		}
	}
	if best == nil {
		return nil
	}
	lifeOf(best).Called = job
	leavePost(best)
	return best
}

// EndCall lets someone called go back to their own job and hours.
func EndCall(e *ecs.Entity) {
	if l := components.LifeOf(e); l != nil && l.Called != "" {
		l.Called = ""
		leavePost(e)
	}
}

// AtWorkAs reports one of sname's people on level working as job now, called
// or on their own shift, who is at one of its posts or can reach one.
func AtWorkAs(level *world.Level, sname, job string) bool {
	j := lives.Get().Job(job)
	if level == nil || !postJob(j) {
		return false
	}
	for _, e := range level.Entities {
		if !components.IsColonyWorker(e, sname) {
			continue
		}
		l := lifeOf(e)
		if l == nil || l.WorkingJob() != job || PhaseOf(e) != lives.PhaseWork || !upAndAbout(e) {
			continue
		}
		if _, st := manning(level, e); st != nil && hasStr(j.Posts, st.Blueprint) || reachablePost(level, e, j.Posts) {
			return true
		}
	}
	return false
}

// upAndAbout reports a grown person awake, on their feet, not drafted and
// not keeping to themselves.
func upAndAbout(e *ecs.Entity) bool {
	l := lifeOf(e)
	if l == nil || l.Drafted || isTeen(l) || l.Withdrawn > lives.Now() || IsDown(e) || e.HasComponent(rlcomponents.Dead) {
		return false
	}
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok {
		return false
	}
	t := wc.CurrentTask
	return t == nil || t.Completed || t.Action != task_requests.SleepAction && t.Action != task_requests.PassoutAction
}

// free is upAndAbout with nothing in hand that cannot be put down: not
// somewhere the player sent them, not in the middle of a fight.
func free(e *ecs.Entity) bool {
	if !upAndAbout(e) {
		return false
	}
	t := e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask
	return t == nil || t.Completed || t.Interruptible && !task_requests.PlayerSent(t.Action)
}

// leavePost puts down what e was at for a change of work: the task goes
// back to the queue, and every post is tried again.
func leavePost(e *ecs.Entity) {
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok {
		return
	}
	wc.Post, wc.PostsOut = "", nil
	if t := wc.CurrentTask; t != nil && !t.Completed && t.Interruptible {
		t.ReQueue()
		wc.CurrentTask = nil
	}
}
