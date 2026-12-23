package workerai

import (
	"slices"

	"github.com/mechanical-lich/landing_party/internal/airlock"
	"github.com/mechanical-lich/landing_party/internal/components"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlentity"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Working an airlock on the way through (docs/brainstorm/
// ship_stations_plan.md, "People work the airlock themselves"). A person
// whose route goes through one opens a door, goes in, shuts it behind them,
// waits for the air if they are coming in, and opens the next, all inside
// MoveTowardsTarget: whatever they are doing sees somebody still on their
// way. Nothing is remembered of how far they have got. Each turn it is read
// from the doors, the air and where they stand, so an order cancelled, a
// shift over or a save loaded halfway needs no mending.
//
// One rule keeps the ship's air: a person opens an airlock door only while
// its others are shut, and never the one onto space on somebody unprotected
// in the chamber. Only the player's orders (door_orders.go) break it. A door
// the player ordered open is left open.
//
// Only the player's people do this (path.AirlocksFor), and only on a level
// with an airlock.

// The words of an airlock's waits, after "Airlock: ". DRAFT.
const (
	waitAir     = "waiting for air"                    // DRAFT
	waitOuter   = "waiting, the outer door is open"    // DRAFT
	waitInner   = "waiting, the inner door is open"    // DRAFT
	waitUsed    = "waiting, someone is using it"       // DRAFT
	waitFull    = "waiting, there is no room in it"    // DRAFT
	waitAhead   = "waiting, someone is ahead"          // DRAFT
	waitDoorway = "waiting, someone is in the doorway" // DRAFT
	lockedOrder = "the airlock is locked: force it"    // DRAFT
)

// AirlockLine is what a person waits for at an airlock, "" for one who does
// not.
func AirlockLine(e *ecs.Entity) string {
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok || wc.AirlockWait == 0 {
		return ""
	}
	return "Airlock: " + wc.AirlockWhy // DRAFT
}

// AirlockTurn is called at the end of each of a worker's turns: a wait at an
// airlock that did not go on this turn is over.
func AirlockTurn(wc *components.WorkerComponent) {
	if !wc.Airlocked {
		wc.AirlockWait, wc.AirlockWhy = 0, ""
	}
	wc.Airlocked = false
}

// queueReach is how many steps from an airlock's door people wait behind one
// another for it.
const queueReach = 3

type airlockAct int

const (
	lockGo    airlockAct = iota // walk on
	lockWait                    // stand, and say why
	lockOpen                    // open door
	lockShut                    // shut door
	lockNear                    // walk to door, to shut it
	lockAside                   // step to `to`, for somebody in the doorway
)

type airlockMove struct {
	act  airlockAct
	door *ecs.Entity
	why  string
	to   [3]int
}

// airlockUser is one person's look at the airlocks on their level.
type airlockUser struct {
	level *world.Level
	locks *world.Airlocks
	e     *ecs.Entity
	here  [3]int
	steps []int
}

// airlockTurn is a person's turn at an airlock on their planned route. spent:
// the turn went on it. gaveUp: they have waited long enough.
func airlockTurn(level *world.Level, entity *ecs.Entity, aiMemory *rlcomponents.AIMemoryComponent) (spent, gaveUp bool) {
	locks := fspath.AirlocksFor(level, entity)
	if locks.Rooms() == 0 || len(aiMemory.CurrentSteps) < 2 {
		return false, false
	}
	x, y, z, ok := posOf(entity)
	wc := entity.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok {
		return false, false
	}
	u := &airlockUser{level: level, locks: locks, e: entity, here: [3]int{x, y, z}, steps: aiMemory.CurrentSteps}
	m := u.next()
	switch m.act {
	case lockGo:
		return false, false
	case lockWait:
		if wc.AirlockWhy != m.why {
			wc.AirlockWait, wc.AirlockWhy = 0, m.why // something moved: a new wait
		}
		wc.AirlockWait++
		wc.Airlocked = true
		if locks.GiveUp > 0 && wc.AirlockWait > locks.GiveUp {
			wc.AirlockWait, wc.AirlockWhy, wc.Airlocked = 0, "", false
			aiMemory.CurrentSteps = nil
			wc.ApproachFailTicks = max(wc.ApproachFailTicks, moveHereGiveUp) // enough: whatever it is, let it go
			return false, true
		}
	case lockOpen, lockShut:
		moveDoor(level, m.door, m.act == lockOpen)
		if dx, dy, dz, ok := posOf(m.door); ok && dz == z {
			rlentity.Face(entity, sign(dx-x), sign(dy-y))
		}
	case lockNear:
		pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		dx, dy, _, _ := posOf(m.door)
		floodStep(level, entity, pc, dx, dy)
		aiMemory.CurrentSteps = nil
	case lockAside:
		dx, dy := m.to[0]-x, m.to[1]-y
		TryStep(level, entity, dx, dy, 0)
		rlentity.Face(entity, dx, dy)
		aiMemory.CurrentSteps = nil
	}
	return true, false
}

func sign(n int) int {
	return max(min(n, 1), -1)
}

// moveDoor opens or shuts an airlock door and has the air looked at again at
// once: between two looks a door opened and shut would go unnoticed.
func moveDoor(level *world.Level, door *ecs.Entity, open bool) {
	if open {
		airlock.Open(door)
	} else {
		airlock.Shut(door)
	}
	if level.Airlocks != nil && level.Airlocks.Look != nil {
		level.Airlocks.Look()
	}
}

// shutBehind shuts an airlock's door behind entity, who stood in its doorway
// (before) and has stepped out of the airlock.
func shutBehind(level *world.Level, entity *ecs.Entity, before [3]int) {
	locks := fspath.AirlocksFor(level, entity)
	room := locks.RoomOf(before)
	x, y, z, ok := posOf(entity)
	here := [3]int{x, y, z}
	if room == nil || !ok || here == before || locks.RoomAt(here) == room {
		return
	}
	d := airlock.At(level, before[0], before[1], before[2])
	if d != nil && airlock.IsOpen(d) && !components.AirlockDoorOf(d).ByOrder && !airlock.Blocked(level, d) {
		moveDoor(level, d, false)
	}
}

// shutForOthers has entity, standing in an airlock's chamber with nothing to
// do, shut the door left open there once somebody waits outside another of its
// doors: the turn went on it. A door the player ordered open stays open.
func shutForOthers(level *world.Level, entity *ecs.Entity) bool {
	x, y, z, ok := posOf(entity)
	locks := fspath.AirlocksFor(level, entity)
	if !ok || locks == nil {
		return false
	}
	u := &airlockUser{level: level, locks: locks, e: entity, here: [3]int{x, y, z}}
	room := locks.RoomAt(u.here)
	if room == nil {
		return false
	}
	for _, d := range room.Doors {
		if !airlock.IsOpen(d) || d.HasComponent(rlcomponents.Dead) || components.AirlockDoorOf(d).ByOrder ||
			airlock.Blocked(level, d) || u.headedFor(room, d) || !u.othersWait(room, d) {
			continue
		}
		dx, dy, _, _ := posOf(d)
		if u.beside(d) {
			moveDoor(level, d, false)
			rlentity.Face(entity, sign(dx-x), sign(dy-y))
			return true
		}
		return floodStep(level, entity, entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent), dx, dy)
	}
	return false
}

// othersWait reports somebody outside room waiting at a door of it other than
// open, and nobody about to come in by open: shut on whoever had just opened
// it, it would be opened again and the chamber never fill.
func (u *airlockUser) othersWait(room *world.AirlockRoom, open *ecs.Entity) (waits bool) {
	ox, oy, oz, _ := posOf(open)
	for _, e := range u.level.Entities {
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || e.HasComponent(rlcomponents.Dead) {
			continue
		}
		x, y, z, ok := posOf(e)
		if !ok || u.locks.RoomAt([3]int{x, y, z}) == room {
			continue
		}
		_, door, _ := u.headingOf(e)
		switch {
		case door == nil:
		case door == open:
			if wc.AirlockWait == 0 && z == oz && abs(x-ox)+abs(y-oy) <= queueReach {
				return false
			}
		case wc.AirlockWait > 0 && slices.Contains(room.Doors, door):
			waits = true
		}
	}
	return waits
}

func (u *airlockUser) step(i int) [3]int { return stepTile(u.level, u.steps, i) }

func stepTile(level *world.Level, steps []int, i int) [3]int {
	t := level.Level.GetTilePtrIndex(steps[i])
	if t == nil {
		return [3]int{-1, -1, -1}
	}
	x, y, z := t.Coords()
	return [3]int{x, y, z}
}

func (u *airlockUser) doorAt(t [3]int) *ecs.Entity {
	if u.locks.RoomOf(t) == nil {
		return nil
	}
	return airlock.At(u.level, t[0], t[1], t[2])
}

// headingOf is the next tile and the next airlock door on e's route, where
// they are walking one: nil and false for somebody standing about.
func (u *airlockUser) headingOf(e *ecs.Entity) (next [3]int, door *ecs.Entity, walking bool) {
	am, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	wc, ok2 := e.GetComponent(components.Worker).(*components.WorkerComponent)
	x, y, z, ok3 := posOf(e)
	if !ok || !ok2 || !ok3 || wc.AirlockWait == 0 && idleInTheWay(e) || IsDown(e) || len(am.CurrentSteps) < 2 {
		return next, nil, false
	}
	at := 0
	if stepTile(u.level, am.CurrentSteps, 0) != [3]int{x, y, z} {
		if at = 1; stepTile(u.level, am.CurrentSteps, 1) != [3]int{x, y, z} || len(am.CurrentSteps) < 3 {
			return next, nil, false // a route left behind
		}
	}
	for i := at + 1; i < len(am.CurrentSteps) && door == nil; i++ {
		door = u.doorAt(stepTile(u.level, am.CurrentSteps, i))
	}
	return stepTile(u.level, am.CurrentSteps, at+1), door, true
}

// fellowAt is another of the player's people standing at t.
func (u *airlockUser) fellowAt(t [3]int) *ecs.Entity {
	b := u.level.GetSolidEntityAt(t[0], t[1], t[2])
	if b == nil || b == u.e || !fellowSettler(u.e, b) {
		return nil
	}
	return b
}

// behind reports somebody at t on their way to door too (nil: whatever
// their way), whom u waits behind: not one coming the other way (they change
// places) nor one with nothing to do (they step aside). Changing places with
// the one ahead instead, a crowd at an open door kept whoever was first from
// ever going through it. els is the wait where they are not waiting
// themselves.
func (u *airlockUser) behind(t [3]int, door *ecs.Entity, els string) (why string, ok bool) {
	b := u.fellowAt(t)
	if b == nil {
		return "", false
	}
	next, to, walking := u.headingOf(b)
	if !walking || next == u.here || door != nil && to != door {
		return "", false
	}
	wc := b.GetComponent(components.Worker).(*components.WorkerComponent)
	if wc.AirlockWait > 0 {
		return wc.AirlockWhy, true
	}
	return els, true
}

// next is what u does this turn.
func (u *airlockUser) next() airlockMove {
	next := u.step(1)
	if next == u.here && len(u.steps) > 2 {
		next = u.step(2)
	}
	if room := u.locks.RoomAt(u.here); room != nil {
		return u.inside(room, next)
	}
	if d := u.doorAt(next); d != nil && u.locks.RoomOf(u.here) == nil {
		return u.atDoor(u.locks.RoomOf(next), d, next)
	}
	// In a doorway, or on the way to one: behind somebody waiting there.
	if u.locks.RoomOf(u.here) != nil {
		if why, ok := u.behind(next, nil, waitAhead); ok && u.locks.RoomAt(next) != nil {
			return airlockMove{act: lockWait, why: why}
		}
		return airlockMove{}
	}
	for i := 2; i < len(u.steps) && i <= queueReach; i++ {
		if d := u.doorAt(u.step(i)); d != nil {
			if why, ok := u.behind(next, d, waitAhead); ok {
				return airlockMove{act: lockWait, why: why}
			}
			break
		}
	}
	return airlockMove{}
}

// atDoor is u outside room, its door d the next step.
func (u *airlockUser) atDoor(room *world.AirlockRoom, d *ecs.Entity, at [3]int) airlockMove {
	if !airlock.IsOpen(d) {
		if !fspath.AirlockDoorWorks(u.locks, d) {
			return airlockMove{}
		}
		for _, o := range room.Doors {
			if o != d && airlock.IsOpen(o) {
				return airlockMove{act: lockWait, why: u.openDoorWait(room, o)}
			}
		}
		if u.usedOtherwise(room, d) {
			return airlockMove{act: lockWait, why: waitUsed}
		}
		if u.free(room) == 0 {
			return airlockMove{act: lockWait, why: waitFull}
		}
		return u.open(room, d)
	}
	if b := u.fellowAt(at); b != nil {
		if why, ok := u.behind(at, nil, waitDoorway); ok {
			return airlockMove{act: lockWait, why: why}
		}
		return airlockMove{}
	}
	if u.free(room) == 0 {
		return airlockMove{act: lockWait, why: waitFull} // nobody stands in a doorway they cannot leave
	}
	return airlockMove{}
}

// inside is u in room.
func (u *airlockUser) inside(room *world.AirlockRoom, next [3]int) airlockMove {
	if u.locks.RoomAt(u.step(len(u.steps)-1)) == room {
		return airlockMove{} // going nowhere else: the doors stay as they are
	}
	var ahead *ecs.Entity
	for i := 1; i < len(u.steps) && ahead == nil; i++ {
		ahead = u.doorAt(u.step(i))
	}
	if ahead == nil {
		return airlockMove{}
	}
	var held *ecs.Entity // a door behind that stays open for now
	var far *ecs.Entity
	busy := false
	for _, d := range room.Doors {
		if d == ahead || !airlock.IsOpen(d) || d.HasComponent(rlcomponents.Dead) {
			continue
		}
		switch {
		case components.AirlockDoorOf(d).ByOrder:
			held = d
		case airlock.Blocked(u.level, d) || u.headedFor(room, d):
			busy = true
		case u.beside(d):
			return airlockMove{act: lockShut, door: d}
		default:
			far = d
		}
	}
	if u.doorAt(next) == ahead {
		if airlock.IsOpen(ahead) {
			if why, ok := u.behind(next, nil, waitDoorway); ok {
				return u.wait(room, why)
			}
			return airlockMove{}
		}
		switch {
		case !fspath.AirlockDoorWorks(u.locks, ahead):
			return airlockMove{}
		case held != nil:
			return u.wait(room, u.openDoorWait(room, held))
		case busy:
			return u.wait(room, waitDoorway)
		case far != nil:
			return airlockMove{act: lockNear, door: far}
		}
		m := u.open(room, ahead)
		if m.act == lockWait {
			return u.wait(room, m.why)
		}
		return m
	}
	if why, ok := u.behind(next, ahead, waitAhead); ok {
		return u.wait(room, why)
	}
	return airlockMove{}
}

// wait is u waiting in room for why: out of the way of somebody in a doorway
// beside them who is coming in, where there is a free tile.
func (u *airlockUser) wait(room *world.AirlockRoom, why string) airlockMove {
	for _, s := range airlock.Sides {
		t := [3]int{u.here[0] + s[0], u.here[1] + s[1], u.here[2]}
		if u.locks.RoomOf(t) != room {
			continue
		}
		b := u.fellowAt(t)
		if b == nil {
			continue
		}
		if next, _, walking := u.headingOf(b); !walking || next != u.here {
			continue
		}
		for _, f := range airlock.Sides {
			to := [3]int{u.here[0] + f[0], u.here[1] + f[1], u.here[2]}
			if u.locks.RoomAt(to) == room && u.level.GetSolidEntityAt(to[0], to[1], to[2]) == nil {
				return airlockMove{act: lockAside, to: to}
			}
		}
	}
	return airlockMove{act: lockWait, why: why}
}

// open is u opening room's shut door d, its others shut: once the chamber
// has air, on the side that has it, and with nobody in the chamber to lose
// theirs, on the side that has none.
func (u *airlockUser) open(room *world.AirlockRoom, d *ecs.Entity) airlockMove {
	chamber, beyond := u.hasAir(room), u.airBeyond(room, d)
	switch {
	case !chamber && beyond:
		if !CaughtWithoutAir(u.level, u.e) { // with none of their own they do not wait: the ship's air fills it
			return airlockMove{act: lockWait, why: waitAir}
		}
	case chamber && !beyond:
		if !AirProtected(u.e) && !CaughtWithoutAir(u.level, u.e) {
			return airlockMove{} // not a way for them
		}
		if b := u.bareIn(room); b != nil {
			return airlockMove{act: lockWait, why: bareWait(b)}
		}
	}
	return airlockMove{act: lockOpen, door: d}
}

func bareWait(e *ecs.Entity) string {
	name := personName(e)
	if name == "" {
		name = "someone" // DRAFT
	}
	return "waiting for " + name + ", who has no suit" // DRAFT
}

func (u *airlockUser) hasAir(room *world.AirlockRoom) bool {
	t := room.Tiles[0]
	return !u.level.Airless(t[0], t[1], t[2])
}

// airBeyond reports air on d's side away from room: none with nothing there
// to stand on.
func (u *airlockUser) airBeyond(room *world.AirlockRoom, d *ecs.Entity) bool {
	x, y, z, _ := posOf(d)
	for _, s := range airlock.Sides {
		t := [3]int{x + s[0], y + s[1], z}
		if u.locks.RoomAt(t) != room && standable(u.level, t[0], t[1], t[2]) && !u.level.Airless(t[0], t[1], t[2]) {
			return true
		}
	}
	return false
}

func (u *airlockUser) openDoorWait(room *world.AirlockRoom, d *ecs.Entity) string {
	if u.airBeyond(room, d) {
		return waitInner
	}
	return waitOuter
}

// people calls fn for everyone alive on room's floor but u.
func (u *airlockUser) people(room *world.AirlockRoom, fn func(e *ecs.Entity)) {
	var buf []*ecs.Entity
	for _, t := range room.Tiles {
		buf = buf[:0]
		u.level.GetEntitiesAt(t[0], t[1], t[2], &buf)
		for _, e := range buf {
			if e != u.e && e.HasComponents(rlcomponents.Health, rlcomponents.Initiative) && !e.HasComponent(rlcomponents.Dead) {
				fn(e)
			}
		}
	}
}

// bareIn is somebody of the player's in room (their own, or a prisoner) with
// nothing against no air, nil for none.
func (u *airlockUser) bareIn(room *world.AirlockRoom) (bare *ecs.Entity) {
	u.people(room, func(e *ecs.Entity) {
		if bare == nil && !AirProtected(e) && (fellowSettler(u.e, e) || components.PrisonerOf(e) != nil) {
			bare = e
		}
	})
	return bare
}

// usedOtherwise reports somebody in room on their way out by another door
// than d.
func (u *airlockUser) usedOtherwise(room *world.AirlockRoom, d *ecs.Entity) (used bool) {
	u.people(room, func(e *ecs.Entity) {
		if e.HasComponent(components.Worker) {
			_, door, _ := u.headingOf(e)
			used = used || door != nil && door != d
		}
	})
	return used
}

// headedFor reports somebody else in room on their way out by d.
func (u *airlockUser) headedFor(room *world.AirlockRoom, d *ecs.Entity) (found bool) {
	u.people(room, func(e *ecs.Entity) {
		if e.HasComponent(components.Worker) {
			_, door, _ := u.headingOf(e)
			found = found || door == d
		}
	})
	return found
}

// free is how many tiles of room nobody and nothing stands on.
func (u *airlockUser) free(room *world.AirlockRoom) int {
	n := 0
	for _, t := range room.Tiles {
		if u.level.GetSolidEntityAt(t[0], t[1], t[2]) == nil {
			n++
		}
	}
	return n
}

// beside reports d within u's reach.
func (u *airlockUser) beside(d *ecs.Entity) bool {
	x, y, z, ok := posOf(d)
	return ok && z == u.here[2] && abs(x-u.here[0]) <= 1 && abs(y-u.here[1]) <= 1
}

// airlockTile reports a tile with an airlock door entity can work.
func airlockTile(level *world.Level, entity *ecs.Entity, x, y, z int) bool {
	locks := fspath.AirlocksFor(level, entity)
	if locks == nil {
		return false
	}
	e := airlock.At(level, x, y, z)
	return e != nil && fspath.AirlockDoorWorks(locks, e)
}

// AirlockHolds is why nobody among workers can get to t's tile for an
// airlock's door locked against them; "" when somebody can, or when it is
// not the lock that keeps them out.
func AirlockHolds(level *world.Level, workers []*ecs.Entity, t *task.Task) string {
	if level == nil || level.Airlocks == nil || level.Airlocks.Own || t == nil || len(workers) == 0 {
		return ""
	}
	at := map[[3]int]bool{}
	for _, w := range workers {
		if x, y, z, ok := posOf(w); ok && !IsDown(w) {
			at[[3]int{x, y, z}] = true
		}
	}
	reached := func(locked bool) bool {
		start := [3]int{t.X, t.Y, t.Z}
		seen := map[[3]int]bool{start: true}
		queue := [][3]int{start}
		for len(queue) > 0 && len(seen) < doorReach {
			c := queue[0]
			queue = queue[1:]
			if at[c] {
				return true
			}
			next := make([][3]int, 0, 5)
			for _, s := range airlock.Sides {
				next = append(next, [3]int{c[0] + s[0], c[1] + s[1], c[2]})
			}
			if tile := level.GetTilePtr(c[0], c[1], c[2]); tile != nil && !tile.Middle.IsEmpty() {
				if def := world.TileDefinitions[tile.Middle.Type]; def.StairsUp {
					next = append(next, [3]int{c[0], c[1], c[2] + 1})
				} else if def.StairsDown {
					next = append(next, [3]int{c[0], c[1], c[2] - 1})
				}
			}
			for _, n := range next {
				if seen[n] || !standable(level, n[0], n[1], n[2]) {
					continue
				}
				if blockedAt(level, n[0], n[1], n[2]) {
					e := airlock.At(level, n[0], n[1], n[2])
					if e == nil || !locked && !fspath.AirlockDoorWorks(level.Airlocks, e) {
						continue
					}
				}
				seen[n] = true
				queue = append(queue, n)
			}
		}
		return false
	}
	if reached(false) || !reached(true) {
		return ""
	}
	return lockedOrder
}
