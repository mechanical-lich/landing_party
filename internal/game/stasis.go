package game

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// Reusable pods (docs/brainstorm/ftl_travel_plan.md, stage 1;
// docs/developer/lives.md, "Reusable pods"). Anyone aboard can go back into
// an empty pod and be woken again later. They walk there (a StasisAction
// task); beside it they leave the level and the pod holds the whole of them
// (StasisPodComponent.Body) with the star tick they went under, so waking
// gives back the same person with their clocks moved on by the time asleep.
// A sleeper costs nothing: they are not on any level.

// stasisNow is the campaign clock for the pods (0 with none).
func stasisNow() int {
	if lives.Now == nil {
		return 0
	}
	return lives.Now()
}

// podEntry is a person beside their pod, taken in at the end of the step
// (a system loop may still be walking the level's entities).
type podEntry struct {
	e   *ecs.Entity
	pod *ecs.Entity
}

// podAt is the ship's pod standing at (x, y, z), or nil.
func (sh *playerShip) podAt(x, y, z int) *ecs.Entity {
	for _, p := range sh.pods() {
		if pc, ok := entityPos(p); ok && pc.GetX() == x && pc.GetY() == y && pc.GetZ() == z {
			return p
		}
	}
	return nil
}

// podClaimed reports whether someone aboard is walking to pod, one of the
// ship's, or waits by it to be taken in.
func (sh *playerShip) podClaimed(pod *ecs.Entity, except *ecs.Entity) bool {
	for _, q := range sh.wm.podQueue {
		if q.pod == pod && q.e != except {
			return true
		}
	}
	pc, ok := entityPos(pod)
	if !ok || sh.level() == nil {
		return false
	}
	for _, e := range sh.level().Entities {
		if e == except {
			continue
		}
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || wc.CurrentTask == nil || wc.CurrentTask.Completed || wc.CurrentTask.Action != task_requests.StasisAction {
			continue
		}
		if r, ok := wc.CurrentTask.Data.(task_requests.StasisRequest); ok && r.X == pc.GetX() && r.Y == pc.GetY() && r.Z == pc.GetZ() {
			return true
		}
	}
	return false
}

// FreePods is how many pods aboard the ship in view are empty and nobody is
// bound for.
func (wm *WorldManager) FreePods() int { return wm.viewedShip().freePods() }

// freePods is how many of the ship's pods are empty and nobody is bound for.
func (sh *playerShip) freePods() int {
	n := 0
	for _, p := range sh.pods() {
		if sp := components.StasisPodOf(p); sp.Sleeper == nil && !sp.Unpowered && !sh.podClaimed(p, nil) {
			n++
		}
	}
	return n
}

// reachTiles is every tile a walker on level can reach from (x, y, z) on
// that deck, by its distance in steps: floors that are not solid, water or
// space, past no solid structure. The ship is small enough to flood.
func reachTiles(level *world.Level, x, y, z int) map[[2]int]int {
	open := func(x, y int) bool {
		t := level.GetTilePtr(x, y, z)
		if t == nil || t.IsSolid() || t.IsWater() || world.IsSpaceTile(t) || t.Floor.IsEmpty() {
			return false
		}
		var at []*ecs.Entity
		level.GetEntitiesAt(x, y, z, &at)
		for _, e := range at {
			if e.HasComponent(rlcomponents.Solid) && e.HasComponent(rlcomponents.Inanimate) {
				return false
			}
		}
		return true
	}
	dist := map[[2]int]int{{x, y}: 0}
	queue := [][2]int{{x, y}}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if _, seen := dist[n]; seen || !open(n[0], n[1]) {
				continue
			}
			dist[n] = dist[c] + 1
			queue = append(queue, n)
		}
	}
	return dist
}

// podFor is the nearest free pod aboard e's ship e can walk to (by steps),
// or nil.
func (wm *WorldManager) podFor(e *ecs.Entity) *ecs.Entity {
	p, _, _ := wm.shipOfEntity(e).podApproach(e, nil)
	return p
}

// podApproach is the nearest free pod aboard the ship e can walk to (only
// want, when it is given) and the reachable open tile beside it nearest to
// e. A pod in a room without air takes nobody, so it is passed over.
func (sh *playerShip) podApproach(e, want *ecs.Entity) (*ecs.Entity, int, int) {
	return sh.podApproachBut(e, want, nil)
}

// podApproachBut is podApproach, but for the pods of not.
func (sh *playerShip) podApproachBut(e, want *ecs.Entity, not map[*ecs.Entity]bool) (*ecs.Entity, int, int) {
	pc, ok := entityPos(e)
	if !ok || sh.level() == nil {
		return nil, 0, 0
	}
	reach := reachTiles(sh.level(), pc.GetX(), pc.GetY(), pc.GetZ())
	var best *ecs.Entity
	bestD, ax, ay := -1, 0, 0
	for _, p := range sh.pods() {
		if (want != nil && p != want) || not[p] || components.StasisPodOf(p).Sleeper != nil || components.StasisPodOf(p).Unpowered || sh.podClaimed(p, e) {
			continue
		}
		ppc, _ := entityPos(p)
		if ppc.GetZ() != pc.GetZ() || want == nil && sh.level().Airless(ppc.GetX(), ppc.GetY(), ppc.GetZ()) {
			continue
		}
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				x, y := ppc.GetX()+dx, ppc.GetY()+dy
				d, ok := reach[[2]int{x, y}]
				if ok && (dx != 0 || dy != 0) && (bestD < 0 || d < bestD) {
					best, bestD, ax, ay = p, d, x, y
				}
			}
		}
	}
	return best, ax, ay
}

// canSleep reports whether e is someone a pod takes: a living person with a
// life aboard a ship.
func (wm *WorldManager) canSleep(e *ecs.Entity) bool {
	return e != nil && components.LifeOf(e) != nil && !e.HasComponent(rlcomponents.Dead) && !wm.dreadsPods(e) &&
		wm.IsShipEntity(e) && (wm.Campaign == nil || !wm.Campaign.Observer)
}

// stasisReason is why e cannot go to a pod now ("" when they can).
func (wm *WorldManager) stasisReason(e *ecs.Entity) string {
	switch {
	case wm.dreadsPods(e):
		return "they will not go into a pod" // DRAFT
	case !wm.canSleep(e):
		return "only someone aboard the ship can go into stasis" // DRAFT
	case wm.goingToPod(e):
		return "already on their way to a pod" // DRAFT
	case wm.podFor(e) == nil:
		if wm.shipOfEntity(e).freePods() == 0 {
			return "every pod is taken" // DRAFT
		}
		return "no free pod they can reach" // DRAFT
	}
	return ""
}

// goingToPod reports whether e is walking to a pod or waits to be taken in.
func (wm *WorldManager) goingToPod(e *ecs.Entity) bool {
	for _, q := range wm.podQueue {
		if q.e == e {
			return true
		}
	}
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	return ok && wc.CurrentTask != nil && !wc.CurrentTask.Completed && wc.CurrentTask.Action == task_requests.StasisAction
}

// SendToStasis sends e to the nearest free pod they can reach: they walk
// there and go in. One who cannot walk (a baby, a child) is carried: they
// go in at once.
func (wm *WorldManager) SendToStasis(e *ecs.Entity) error {
	if r := wm.stasisReason(e); r != "" {
		return fmt.Errorf("%s", r)
	}
	return wm.SendToPod(e, wm.podFor(e))
}

// SendToPod sends e to walk to pod and go in (one who cannot walk goes in
// at once). The pod must be aboard e's own ship.
func (wm *WorldManager) SendToPod(e, pod *ecs.Entity) error {
	sp := components.StasisPodOf(pod)
	sh := wm.shipOfEntity(e)
	switch {
	case !wm.canSleep(e):
		return fmt.Errorf("only someone aboard the ship can go into stasis") // DRAFT
	case wm.goingToPod(e):
		return fmt.Errorf("already on their way to a pod") // DRAFT
	case sp == nil || wm.shipOfPod(pod) != sh:
		return fmt.Errorf("not a pod aboard the ship") // DRAFT
	case sp.Sleeper != nil || sh.podClaimed(pod, e):
		return fmt.Errorf("the pod is taken") // DRAFT
	case sp.Unpowered:
		return fmt.Errorf("%s", noPowerPod) // DRAFT
	case wm.podAirless(pod):
		return fmt.Errorf("%s", noAirPod) // DRAFT
	}
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok || !e.HasComponent(rlcomponents.AIMemory) {
		return wm.PutInPod(e, pod)
	}
	if t := wc.CurrentTask; t != nil && !t.Completed {
		switch t.Action {
		case task_requests.SleepAction, task_requests.PassoutAction:
			workerai.WakeFromRest(sh.level(), e, wc)
		default:
			if t.Interruptible {
				t.ReQueue()
			} else {
				t.Stop()
			}
		}
	}
	if l := components.LifeOf(e); l != nil && l.Drafted {
		setDrafted(e, false)
	}
	ppc, _ := entityPos(pod)
	_, ax, ay := sh.podApproach(e, pod)
	if p, _, _ := sh.podApproach(e, pod); p == nil {
		return fmt.Errorf("they cannot reach that pod") // DRAFT
	}
	wc.CurrentTask = &task.Task{
		Action: task_requests.StasisAction, Escalated: true,
		X: ax, Y: ay, Z: ppc.GetZ(),
		Data: task_requests.StasisRequest{X: ppc.GetX(), Y: ppc.GetY(), Z: ppc.GetZ(), AX: ax, AY: ay},
	}
	wc.CurrentTask.Start()
	wc.ApproachFailTicks = 0
	e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).State = "task"
	return nil
}

// AllToPods sends everyone aboard the ship in view who can go to a free pod.
// It returns how many went and the names of those left over (no pod free, or
// none they can reach).
func (wm *WorldManager) AllToPods() (int, []string) {
	var people []*ecs.Entity
	if lvl := wm.viewedShip().level(); lvl != nil {
		for _, e := range lvl.Entities {
			// One who dreads the pods is listed too, to be named left over.
			if (wm.canSleep(e) || wm.dreadsPods(e) && components.LifeOf(e) != nil && !e.HasComponent(rlcomponents.Dead)) && !wm.goingToPod(e) {
				people = append(people, e)
			}
		}
	}
	// Grown-ups first, by name, so a run sends the same people the same way.
	sort.SliceStable(people, func(i, j int) bool {
		wi, wj := people[i].HasComponent(components.Worker), people[j].HasComponent(components.Worker)
		if wi != wj {
			return wi
		}
		return colonistName(people[i]) < colonistName(people[j])
	})
	sent := 0
	var left []string
	for _, e := range people {
		if err := wm.SendToStasis(e); err != nil {
			left = append(left, colonistName(e))
			continue
		}
		sent++
	}
	return sent, left
}

// enterPodHook is workerai.EnterPod: a person beside the pod at (x, y, z) on
// a ship's level is queued to go in at the end of the step.
func (wm *WorldManager) enterPodHook(level *world.Level, e *ecs.Entity, x, y, z int) bool {
	sh := wm.shipOfLevel(level)
	if sh == nil {
		return false
	}
	pod := sh.podAt(x, y, z)
	if pod == nil || components.StasisPodOf(pod).Sleeper != nil || wm.podClaimedByQueue(pod, e) {
		return false
	}
	if wm.goingToPodQueued(e) {
		return true
	}
	wm.podQueue = append(wm.podQueue, podEntry{e: e, pod: pod})
	return true
}

func (wm *WorldManager) podClaimedByQueue(pod, except *ecs.Entity) bool {
	for _, q := range wm.podQueue {
		if q.pod == pod && q.e != except {
			return true
		}
	}
	return false
}

func (wm *WorldManager) goingToPodQueued(e *ecs.Entity) bool {
	for _, q := range wm.podQueue {
		if q.e == e {
			return true
		}
	}
	return false
}

// settlePods takes in everyone queued beside their pod.
func (wm *WorldManager) settlePods() {
	q := wm.podQueue
	wm.podQueue = nil
	for _, p := range q {
		if p.e.HasComponent(rlcomponents.Dead) || !wm.IsShipEntity(p.e) {
			continue
		}
		if err := wm.PutInPod(p.e, p.pod); err != nil {
			message.PostMessage(wm.shipWord(wm.shipOfEntity(p.e)), fmt.Sprintf("%s cannot go into stasis: %v", colonistName(p.e), err)) // DRAFT
		}
	}
}

// PutInPod puts e into the empty pod at once: e leaves the ship's level and
// the pod holds all of them. The pod must be aboard e's own ship.
func (wm *WorldManager) PutInPod(e *ecs.Entity, pod *ecs.Entity) error {
	sp := components.StasisPodOf(pod)
	sh := wm.shipOfEntity(e)
	switch {
	case !wm.canSleep(e):
		return fmt.Errorf("only someone aboard the ship can go into stasis") // DRAFT
	case sp == nil || wm.shipOfPod(pod) != sh:
		return fmt.Errorf("not a pod aboard the ship") // DRAFT
	case sp.Sleeper != nil:
		return fmt.Errorf("the pod is taken") // DRAFT
	case sp.Unpowered:
		return fmt.Errorf("%s", noPowerPod) // DRAFT
	case wm.podAirless(pod):
		return fmt.Errorf("%s", noAirPod) // DRAFT
	}
	if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok {
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed && wc.CurrentTask.Action != task_requests.StasisAction {
			if wc.CurrentTask.Interruptible {
				wc.CurrentTask.ReQueue()
			} else {
				wc.CurrentTask.Stop()
			}
		}
		wc.CurrentTask = nil
	}
	if am, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
		am.State = "idle"
	}
	// The outfit is stowed first: a sleeper sleeps in uniform (decision 2).
	if sc := sh.enviroLocker(); sc != nil {
		workerai.StowOutfit(e, sc)
	}
	body, err := json.Marshal(world.EntityToSaveEntity(e))
	if err != nil {
		return err
	}
	p := lives.PersonOf(e)
	sp.Sleeper, sp.Body, sp.Since = &p, body, stasisNow()
	setPodSprite(pod)
	sh.level().RemoveEntity(e)
	message.PostMessage(wm.shipWord(sh), fmt.Sprintf("%s goes into stasis.", colonistName(e))) // DRAFT
	return nil
}

// wakeBody makes the person slept in pod with Body: the entity as they went
// under, their clocks moved on by the time asleep. nil when Body does not
// rebuild.
func wakeBody(sp *components.StasisPodComponent) *ecs.Entity {
	var se world.SaveEntity
	if err := json.Unmarshal(sp.Body, &se); err != nil {
		return nil
	}
	e := world.RebuildEntity(&se)
	if e == nil {
		return nil
	}
	if now := stasisNow(); now > sp.Since {
		lives.Slept(components.LifeOf(e), now-sp.Since)
	}
	return e
}

// podCandidates is who aboard could go into the empty pod (the inspector's
// list): living people on the ship who can reach it and are not already on
// their way to one, by name.
func (s *MainState) podCandidates(pod *ecs.Entity) []*ecs.Entity {
	wm := s.wm
	if wm == nil || !s.ordersHere() {
		return nil
	}
	sh := wm.shipOfPod(pod)
	if sh == nil || sh.podClaimed(pod, nil) {
		return nil
	}
	ppc, ok := entityPos(pod)
	if !ok {
		return nil
	}
	var out []*ecs.Entity
	for _, e := range sh.level().Entities {
		if !wm.canSleep(e) || wm.goingToPod(e) {
			continue
		}
		if e.HasComponent(components.Worker) {
			pc, _ := entityPos(e)
			reach := reachTiles(sh.level(), pc.GetX(), pc.GetY(), pc.GetZ())
			near := false
			for dy := -1; dy <= 1 && !near; dy++ {
				for dx := -1; dx <= 1 && !near; dx++ {
					_, near = reach[[2]int{ppc.GetX() + dx, ppc.GetY() + dy}]
				}
			}
			if !near {
				continue
			}
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return colonistName(out[i]) < colonistName(out[j]) })
	return out
}

// sleepFromInspector sends person to the inspected pod (walking; one who
// cannot walk goes in at once).
func (s *MainState) sleepFromInspector(pod, person *ecs.Entity) {
	if s.wm == nil {
		return
	}
	if err := s.wm.SendToPod(person, pod); err != nil {
		message.PostMessage("Ship", "Cannot go into stasis: "+err.Error()) // DRAFT
	} else {
		message.PostMessage("Ship", colonistName(person)+" goes to a stasis pod.") // DRAFT
	}
	if s.inspector != nil && s.inspector.Visible {
		s.inspector.Refresh(s.campaign, s.level)
	}
}

// hasPods reports a ship with stasis pods (a human run's).
func (sh *playerShip) hasPods() bool { return len(sh.pods()) > 0 }

// dreadsPods reports a person marked by a hop so they will not go into a
// pod (ftl_travel_plan.md, stage 3).
func (wm *WorldManager) dreadsPods(e *ecs.Entity) bool {
	return lives.Behaves(components.LifeOf(e), lives.BehaviourNoPods)
}

// couldSleep is how many awake aboard sh could still go into a pod: people
// walking to one, or with a free pod they can reach. Those who will not
// (dreadsPods), with no pod to reach, or robots do not count (the
// tutorial's All to pods step waits only for these).
func (wm *WorldManager) couldSleep(sh *playerShip) int {
	n := 0
	for _, e := range sh.colonists() {
		if wm.canSleep(e) && (wm.goingToPod(e) || wm.podFor(e) != nil) {
			n++
		}
	}
	return n
}
