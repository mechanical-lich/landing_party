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
//
// Those already working at it are not called again, and those last names are
// called only with nobody else who can come.
func CallToPost(level *world.Level, sname, job string, last ...func(*ecs.Entity) bool) *ecs.Entity {
	j := lives.Get().Job(job)
	if level == nil || !postJob(j) || lives.Now == nil {
		return nil
	}
	var best *ecs.Entity
	bestRank := noRank
	for _, e := range level.Entities {
		if !components.IsColonyWorker(e, sname) || !free(e) || lifeOf(e).Called != "" {
			continue
		}
		l := lifeOf(e)
		if l.Job == job && PhaseOf(e) == lives.PhaseWork && workingAt(level, e, j) {
			continue
		}
		rank := 100 + aptitude(e, j.Stat) + lastRank(e, last)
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

// noRank is below every rank a call can give.
const noRank = -1e9

// lastRank is what puts e behind everyone last does not name.
func lastRank(e *ecs.Entity, last []func(*ecs.Entity) bool) float64 {
	for _, f := range last {
		if f != nil && f(e) {
			return -1e6
		}
	}
	return 0
}

// CallHolder calls one of sname's people whose own job is job to its posts,
// whatever the hour; nil when someone is at work there already, or none of
// them is free and can walk to one. Nobody of another job is called.
func CallHolder(level *world.Level, sname, job string) *ecs.Entity {
	j := lives.Get().Job(job)
	if level == nil || !postJob(j) || lives.Now == nil || AtWorkAs(level, sname, job) {
		return nil
	}
	for _, e := range level.Entities {
		if components.IsColonyWorker(e, sname) && free(e) && lifeOf(e).Job == job && lifeOf(e).Called == "" && reachablePost(level, e, j.Posts) {
			lifeOf(e).Called = job
			leavePost(e)
			return e
		}
	}
	return nil
}

// WorkingAs is how many of sname's people on level work as job now, called
// or on their own shift, at one of its posts or able to reach one.
func WorkingAs(level *world.Level, sname, job string) int {
	j, n := lives.Get().Job(job), 0
	if level == nil || !postJob(j) {
		return 0
	}
	for _, e := range level.Entities {
		if components.IsColonyWorker(e, sname) && workingAt(level, e, j) {
			n++
		}
	}
	return n
}

// workingAt reports e working as j now, at one of its posts or able to
// reach one.
func workingAt(level *world.Level, e *ecs.Entity, j *lives.Job) bool {
	l := lifeOf(e)
	if l == nil || l.WorkingJob() != j.ID || PhaseOf(e) != lives.PhaseWork || !upAndAbout(e) {
		return false
	}
	_, st := manning(level, e)
	return st != nil && hasStr(j.Posts, st.Blueprint) || reachablePost(level, e, j.Posts)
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
		if components.IsColonyWorker(e, sname) && workingAt(level, e, j) {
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

// CanAnswer reports whether e could be called to job on level now, asleep in
// a bed or not: grown, on their feet, not drafted or keeping to themselves,
// and with a way to one of its posts if it has any.
func CanAnswer(level *world.Level, e *ecs.Entity, job string) bool {
	l, j := lifeOf(e), lives.Get().Job(job)
	if j == nil || l == nil || l.Drafted || isTeen(l) || lives.Now == nil || l.Withdrawn > lives.Now() || IsDown(e) || e.HasComponent(rlcomponents.Dead) {
		return false
	}
	// Walked, not routed: routes are rationed by the frame, and a ship's
	// whole crew may be asked about in one.
	x, y, z, ok := posOf(e)
	return !postJob(j) || ok && PostWalkable(level, x, y, z, job)
}

// CallToWork calls one of sname's people on level to job, one with no post,
// whatever their own job and hours, as CallToPost does to a post: those
// whose job it is first, then those who chose their own, then the most apt.
// nil when nobody is free. Nobody already called is; last as CallToPost's.
func CallToWork(level *world.Level, sname, job string, last ...func(*ecs.Entity) bool) *ecs.Entity {
	j := lives.Get().Job(job)
	if level == nil || j == nil || lives.Now == nil {
		return nil
	}
	var best *ecs.Entity
	bestRank := noRank
	for _, e := range level.Entities {
		if !components.IsColonyWorker(e, sname) || !free(e) || lifeOf(e).Called != "" {
			continue
		}
		l := lifeOf(e)
		rank := 100 + aptitude(e, j.Stat) + lastRank(e, last)
		if l.JobSetBy == "" {
			rank += 2000
		}
		if l.Job == job {
			rank += 4000
		}
		if rank > bestRank {
			best, bestRank = e, rank
		}
	}
	if best != nil {
		lifeOf(best).Called = job
		leavePost(best)
	}
	return best
}

// GetUp ends e's sleep, in a bed or on the floor.
func GetUp(level *world.Level, e *ecs.Entity) {
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok || wc.CurrentTask == nil || wc.CurrentTask.Completed {
		return
	}
	if a := wc.CurrentTask.Action; a != task_requests.SleepAction && a != task_requests.PassoutAction {
		return
	}
	WakeFromRest(level, e, wc)
	if m, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
		m.State = "idle"
	}
}

// PostWalkable reports one of job's posts on level that someone standing at
// (x, y, z) could walk to: round rubble and furniture, through doors that
// open.
func PostWalkable(level *world.Level, x, y, z int, job string) bool {
	j := lives.Get().Job(job)
	if level == nil || !postJob(j) {
		return false
	}
	beside := map[[3]int]bool{}
	for _, st := range postStations(level, j.Posts) {
		sx, sy, sz, _ := posOf(st)
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				beside[[3]int{sx + dx, sy + dy, sz}] = true
			}
		}
	}
	for t := range Walkable(level, x, y, z, nil) {
		if beside[t] {
			return true
		}
	}
	return false
}

// Walkable is every tile of (x, y, z)'s deck someone standing there could
// walk to, round furniture and through doors that open; and through the
// tiles open says are to be cleared (nil: none).
func Walkable(level *world.Level, x, y, z int, open func(x, y, z int) bool) map[[3]int]bool {
	seen := map[[3]int]bool{{x, y, z}: true}
	queue := [][3]int{{x, y, z}}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [3]int{c[0] + d[0], c[1] + d[1], c[2]}
			if seen[n] || !(standable(level, n[0], n[1], n[2]) || open != nil && open(n[0], n[1], n[2])) || blockedAt(level, n[0], n[1], n[2]) {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	return seen
}

// OutfitToHand reports a store of sname's on level with a piece of the
// enviro outfit e lacks.
func OutfitToHand(level *world.Level, sname string, e *ecs.Entity) bool {
	x, y, z, ok := posOf(e)
	return ok && closestOutfitStore(level, sname, e, x, y, z) != nil
}

// DropDelivered puts what was brought to an order given up on the floor at
// (x, y, z).
func DropDelivered(level *world.Level, delivered map[string]int, x, y, z int) {
	dropDelivered(level, delivered, x, y, z)
}

// HullMended is told a Repair Hull order on level was finished (nil:
// nobody is). Set by the game.
var HullMended func(level *world.Level)
