package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Posts (ship_stations_plan.md, stage 2a): a ship's job stands at a station
// on shift, the Pilot at the helm, the Navigator at the navigation table,
// the Sensors officer at the sensor console, the Engineer in the engine
// room. A job with posts (lives.Job.Posts) is a post job. It opens where
// one of its workplaces stands, as any job does; people
// take it only while the game says the post wants someone (PostWanted:
// a journey for the helm, a worn drive for the engine room) and they can
// reach one of its posts. On shift with no queue work of theirs they walk
// to a post and stand there; while they stand beside it the post is
// staffed (PostStaff). Bridge officers cover for each other (a job's
// Cover group): with their own post staffed by another of their job, they
// stand at a post of the group nobody staffs, for half its worth. The
// Engineer and Life support cover more freely (a job's CoverIdle, stage 2b,
// decision 29): whenever their own posts have nothing to do. A
// player's choice of a post job holds on the ground, where the person
// does general labour (decision 11), and comes back aboard.

// PostWanted is the game's say whether job's post on level wants someone
// now (nil: never). It reads the ship, not the person; holding asks for
// one who has the job already (to keep it), else for a newcomer.
var PostWanted func(level *world.Level, job string, holding bool) bool

// PostHasWork is the game's say whether job's posts on level have something
// to do now (nil: always); at: someone stands at one of them already. Asked
// before anyone stands in at another job's post, and for the own posts of
// jobs that cover when idle (CoverIdle).
var PostHasWork func(level *world.Level, job string, at bool) bool

// postHasWork is PostHasWork, true when the game says nothing.
func postHasWork(level *world.Level, job string, at bool) bool {
	return PostHasWork == nil || PostHasWork(level, job, at)
}

// postJob reports a job with posts.
func postJob(j *lives.Job) bool { return j != nil && len(j.Posts) > 0 }

// effectiveJob is the job whose work a person takes on level: their own,
// or the default job's for a post job whose posts are not on the level
// (the player's Pilot beamed down labours).
func effectiveJob(level *world.Level, l *components.LifeComponent) *lives.Job {
	d := lives.Get()
	j := d.Job(l.WorkingJob())
	if postJob(j) && level != nil && !jobOpen(level, j) {
		return d.Job(d.DefaultJob())
	}
	return j
}

// jobHeld reports whether a person may keep their job on level: it is
// open there, or it is a post job the player set (kept off the ship).
func jobHeld(level *world.Level, l *components.LifeComponent) bool {
	j := lives.Get().Job(l.Job)
	if j == nil {
		return false
	}
	return jobOpen(level, j) || postJob(j) && l.JobSetBy != ""
}

// postWanted reports whether entity would take post job j now: the game
// wants the post filled and one of its posts is within their reach.
func postWanted(level *world.Level, entity *ecs.Entity, j *lives.Job) bool {
	holding := false
	if l := components.LifeOf(entity); l != nil {
		holding = l.Job == j.ID
	}
	if PostWanted == nil || !PostWanted(level, j.ID, holding) {
		return false
	}
	return reachablePost(level, entity, j.Posts)
}

// otherShiftEmpty reports a post job with a day and a night shift that
// another of sname's people holds on entity's shift, and nobody on the
// other: a second of the job is wanted there, not here. The shift is the
// person's own (lives.NightGuard).
func otherShiftEmpty(level *world.Level, sname string, j *lives.Job, entity *ecs.Entity) bool {
	if !postJob(j) || j.NightShift == nil {
		return false
	}
	night := func(e *ecs.Entity) bool { return lives.NightGuard(personName(e), lifeOf(e).Age) }
	mine, other := 0, 0
	for _, e := range level.Entities {
		if e == entity || !components.IsColonyWorker(e, sname) || e.HasComponent(rlcomponents.Dead) {
			continue
		}
		if l := lifeOf(e); l == nil || l.Job != j.ID {
			continue
		}
		if night(e) == night(entity) {
			mine++
		} else {
			other++
		}
	}
	return mine > 0 && other == 0
}

// PostCall reports a post on level that wants someone and has nobody of
// its job (people rethink their job for it once a day, as for a Medic).
func PostCall(level *world.Level, sname string) bool {
	if PostWanted == nil {
		return false
	}
	d := lives.Get()
	for i := range d.Jobs {
		j := &d.Jobs[i]
		if postJob(j) && PostWanted(level, j.ID, false) && jobOpen(level, j) && JobHolders(level, sname, j.ID, nil) == 0 {
			return true
		}
	}
	return false
}

// postStations is the stations on level whose blueprint is one of posts.
func postStations(level *world.Level, posts []string) []*ecs.Entity {
	if len(posts) == 0 {
		return nil
	}
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if e != nil && !e.HasComponent(rlcomponents.Dead) && e.HasComponent(rlcomponents.Position) && hasStr(posts, e.Blueprint) {
				out = append(out, e)
			}
		}
	}
	return out
}

func hasStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// reachablePost reports one of posts on level that entity can walk to
// without digging (not behind rubble or a sealed door).
func reachablePost(level *world.Level, entity *ecs.Entity, posts []string) bool {
	pc, ok := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !ok {
		return false
	}
	for _, st := range postStations(level, posts) {
		x, y, z, _ := posOf(st)
		if z != pc.GetZ() {
			continue
		}
		if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), x, y, z, 1, 1, 0) {
			return true
		}
		if steps := pathTo(level, entity, x, y, z); len(steps) > 0 && !fspath.CrossesSolid(level, steps) {
			return true
		}
	}
	return false
}

// manning reports whether e stands at its post now: a post set, no task
// in hand, beside the station still standing there, on shift and not
// drafted or down. at is the post's station.
func manning(level *world.Level, e *ecs.Entity) (wc *components.WorkerComponent, at *ecs.Entity) {
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok || wc.Post == "" || wc.CurrentTask != nil && !wc.CurrentTask.Completed {
		return nil, nil
	}
	l := lifeOf(e)
	if l == nil || l.Drafted || IsDown(e) || lives.PhaseAt(personName(e), l, lives.HourNow()) != lives.PhaseWork {
		return nil, nil
	}
	pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !ok || !rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), wc.PostX, wc.PostY, wc.PostZ, 1, 1, 0) {
		return nil, nil
	}
	for _, st := range postStations(level, []string{wc.Post}) {
		if x, y, z, _ := posOf(st); x == wc.PostX && y == wc.PostY && z == wc.PostZ {
			return wc, st
		}
	}
	return nil, nil
}

// PostStaff is how well each post job's posts on level are staffed now by
// sname's people: 1 while one of the job stands at one of its posts, the
// cover share while only another of its cover group does, 0 with nobody.
// Each person stands at one post, so counts for one job at most.
func PostStaff(level *world.Level, sname string, cover float64) map[string]float64 {
	out := map[string]float64{}
	if level == nil {
		return out
	}
	d := lives.Get()
	for _, e := range level.Entities {
		if !components.IsColonyWorker(e, sname) {
			continue
		}
		_, st := manning(level, e)
		if st == nil {
			continue
		}
		l := components.LifeOf(e)
		mine := d.Job(l.WorkingJob())
		for i := range d.Jobs {
			j := &d.Jobs[i]
			if !hasStr(j.Posts, st.Blueprint) {
				continue
			}
			v := 0.0
			switch {
			case mine != nil && mine.ID == j.ID:
				v = 1
			case mine != nil && mine.Cover != "" && mine.Cover == j.Cover:
				v = cover
			}
			if v > out[j.ID] {
				out[j.ID] = v
			}
		}
	}
	return out
}

// PostShares is how well each station of job's posts on level is worked now
// by sname's people, by its place. At the job's lead post one of the job
// works every station of it (1), another of its cover group at the cover
// share; at any other, one of the job works that one. A station nobody
// works is left out.
func PostShares(level *world.Level, sname, job string, cover float64) map[[3]int]float64 {
	out := map[[3]int]float64{}
	j := lives.Get().Job(job)
	if level == nil || !postJob(j) {
		return out
	}
	lead := 0.0
	for _, e := range level.Entities {
		if !components.IsColonyWorker(e, sname) {
			continue
		}
		wc, st := manning(level, e)
		if st == nil || !hasStr(j.Posts, st.Blueprint) {
			continue
		}
		v := 0.0
		if mine := lives.Get().Job(components.LifeOf(e).WorkingJob()); mine != nil && mine.ID == j.ID {
			v = 1
		} else if mine != nil && mine.Cover != "" && mine.Cover == j.Cover && (j.LeadPost == "" || st.Blueprint == j.LeadPost) {
			v = cover
		}
		if st.Blueprint == j.LeadPost {
			lead = max(lead, v)
		}
		if at := [3]int{wc.PostX, wc.PostY, wc.PostZ}; v > out[at] {
			out[at] = v
		}
	}
	if lead > 0 {
		for _, st := range postStations(level, j.Posts) {
			x, y, z, _ := posOf(st)
			at := [3]int{x, y, z}
			out[at] = max(out[at], lead)
		}
	}
	return out
}

// manPost sends a post job's person on shift, with no queue work of
// theirs, to a post and keeps them standing there. false when they have
// no post to go to (none of theirs reachable, every one staffed): they
// idle as anyone with nothing to do.
func manPost(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent) bool {
	l := lifeOf(entity)
	if l == nil || l.Drafted || IsDown(entity) {
		return false
	}
	j := lives.Get().Job(l.WorkingJob())
	if !postJob(j) || !jobOpen(level, j) || lives.PhaseAt(personName(entity), l, lives.HourNow()) != lives.PhaseWork {
		return false
	}
	_, at := manning(level, entity)
	if at != nil && !j.CoverIdle {
		return true // at their post: stay
	}
	var st *ecs.Entity
	if j.CoverIdle {
		if st = chooseIdlePost(level, entity, wc, j, at); st != nil && st == at {
			return true // still the post for them: stay
		}
		wc.Post = ""
	} else {
		wc.Post = ""
		st = choosePost(level, entity, wc, l, j)
	}
	if st == nil {
		return false
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	x, y, z, _ := posOf(st)
	if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), x, y, z, 1, 1, 0) {
		wc.Post, wc.PostX, wc.PostY, wc.PostZ = st.Blueprint, x, y, z
		return true
	}
	moved, found := MoveTowardsTarget(level, entity, x, y, z)
	aiMemory := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	steps := aiMemory.CurrentSteps
	if found && !moved && len(steps) == 0 {
		steps = pathTo(level, entity, x, y, z)
	}
	if !found || fspath.CrossesSolid(level, steps) {
		wc.PostsOut = append(wc.PostsOut, [3]int{x, y, z}) // behind rubble: passed over until bedtime
		return true
	}
	return true
}

// choosePost is the post a person of job j goes to: their own job's
// nearest while no other of their job staffs one; else, for a bridge
// officer, the nearest post of a cover group's job nobody staffs and that
// has work; else their own job's nearest unstaffed. nil when none is left
// to try. A job with a lead post tries that first, and until someone stands
// there each of the job takes a post of their own.
func choosePost(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, l *components.LifeComponent, j *lives.Job) *ecs.Entity {
	sname := ""
	if sc, ok := entity.GetComponent(components.Settlement).(*components.SettlementComponent); ok {
		sname = sc.Name
	}
	taken := map[[3]int]bool{} // stations someone else stands at
	staffedJob := map[string]bool{}
	led := false // someone stands at j's lead post
	d := lives.Get()
	for _, o := range level.Entities {
		if o == entity || !components.IsColonyWorker(o, sname) {
			continue
		}
		ow, st := manning(level, o)
		if st == nil {
			continue
		}
		taken[[3]int{ow.PostX, ow.PostY, ow.PostZ}] = true
		led = led || st.Blueprint == j.LeadPost
		for i := range d.Jobs {
			if hasStr(d.Jobs[i].Posts, st.Blueprint) {
				staffedJob[d.Jobs[i].ID] = true
			}
		}
	}
	nearest := func(posts []string) *ecs.Entity { return nearestPost(level, entity, wc, posts, taken) }
	if j.LeadPost != "" && !led {
		if st := nearest([]string{j.LeadPost}); st != nil {
			return st
		}
	}
	if !staffedJob[j.ID] || j.LeadPost != "" && !led {
		if st := nearest(j.Posts); st != nil {
			return st
		}
	}
	if j.Cover != "" {
		for i := range d.Jobs {
			o := &d.Jobs[i]
			if o.ID == j.ID || o.Cover != j.Cover || staffedJob[o.ID] || !postHasWork(level, o.ID, false) {
				continue
			}
			posts := o.Posts
			if o.LeadPost != "" {
				posts = []string{o.LeadPost}
			}
			if st := nearest(posts); st != nil {
				return st
			}
		}
	}
	return nearest(j.Posts)
}

// nearestPost is the station of posts nearest entity on its deck, but one
// in taken or passed over (nil for none).
func nearestPost(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, posts []string, taken map[[3]int]bool) *ecs.Entity {
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	var best *ecs.Entity
	bestD := 1 << 30
	for _, st := range postStations(level, posts) {
		x, y, z, _ := posOf(st)
		if z != pc.GetZ() || taken[[3]int{x, y, z}] || postOut(wc, x, y, z) {
			continue
		}
		if dd := max(abs(x-pc.GetX()), abs(y-pc.GetY())); dd < bestD {
			best, bestD = st, dd
		}
	}
	return best
}

// chooseIdlePost is choosePost for a job that covers when idle (the Engineer
// and Life support, decision 29), asked every turn, for whoever stands at a
// post moves on when it has nothing more to do: their own job's nearest
// while it has work and no other of their job stands at one; else the
// nearest of a cover group's job that has work and nobody at it; else their
// own nearest. at is the station they stand at now (nil: none). Someone
// standing in gives way to one of the post's own job.
func chooseIdlePost(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, j *lives.Job, at *ecs.Entity) *ecs.Entity {
	sname := ""
	if sc, ok := entity.GetComponent(components.Settlement).(*components.SettlementComponent); ok {
		sname = sc.Name
	}
	mine := map[[3]int]bool{} // stations another of their job stands at
	held := map[string]bool{} // jobs with anyone else at a post of theirs
	ownHeld := false          // another of their job stands at one of their posts
	d := lives.Get()
	for _, o := range level.Entities {
		if o == entity || !components.IsColonyWorker(o, sname) {
			continue
		}
		ow, st := manning(level, o)
		if st == nil {
			continue
		}
		if ol := components.LifeOf(o); ol != nil && ol.WorkingJob() == j.ID {
			mine[[3]int{ow.PostX, ow.PostY, ow.PostZ}] = true
			ownHeld = ownHeld || hasStr(j.Posts, st.Blueprint)
		}
		for i := range d.Jobs {
			if hasStr(d.Jobs[i].Posts, st.Blueprint) {
				held[d.Jobs[i].ID] = true
			}
		}
	}
	// post is at while it is one of o's, else o's nearest free one.
	post := func(o *lives.Job) *ecs.Entity {
		if at != nil && hasStr(o.Posts, at.Blueprint) {
			return at
		}
		return nearestPost(level, entity, wc, o.Posts, mine)
	}
	works := func(o *lives.Job) bool {
		return postHasWork(level, o.ID, at != nil && hasStr(o.Posts, at.Blueprint))
	}
	if !ownHeld && works(j) {
		if st := post(j); st != nil {
			return st
		}
	}
	for i := range d.Jobs {
		o := &d.Jobs[i]
		if o.ID == j.ID || j.Cover == "" || o.Cover != j.Cover || held[o.ID] || !works(o) {
			continue
		}
		if st := post(o); st != nil {
			return st
		}
	}
	return post(j)
}

// postOut reports a post passed over until bedtime (no way there).
func postOut(wc *components.WorkerComponent, x, y, z int) bool {
	for _, p := range wc.PostsOut {
		if p == [3]int{x, y, z} {
			return true
		}
	}
	return false
}
