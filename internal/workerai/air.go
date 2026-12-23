package workerai

import (
	"github.com/mechanical-lich/landing_party/internal/chatter"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Air aboard the player's ships (ship_stations_plan.md, stage 2b, decisions
// 23 to 26; the map is world.Level.Air, set by the game). One who breathes
// and is not protected against vacuum (a space suit, the enviro outfit, a
// body made for it) never steps into a room without air (the route,
// path.go, and the step, canMoveTo), takes work there only suited (the
// suit rule, TaskInVacuum), and when caught in one drops what they do,
// wakes if asleep, and walks out to the nearest tile with air. The downed
// cannot; the harm is systems.AirSystem's.

// AirProtected reports whether e is safe without air: it does not breathe,
// or it resists vacuum.
func AirProtected(e *ecs.Entity) bool {
	return !components.Breathes(e) || ResistsVacuum(e)
}

// airStepOK reports whether e may step onto (x, y, z) for the air: always,
// unless it is without air, e is not protected, and e stands where there
// is air (one caught without air may walk on, to get out).
func airStepOK(level *world.Level, e *ecs.Entity, x, y, z int) bool {
	if level == nil || level.Air == nil || !level.Air.None(x, y, z) || AirProtected(e) {
		return true
	}
	fx, fy, fz, ok := posOf(e)
	return ok && level.Air.None(fx, fy, fz)
}

// CaughtWithoutAir reports whether e stands without air, unprotected.
func CaughtWithoutAir(level *world.Level, e *ecs.Entity) bool {
	if level == nil || level.Air == nil || AirProtected(e) {
		return false
	}
	x, y, z, ok := posOf(e)
	return ok && level.Air.None(x, y, z)
}

// FleeAir is a worker's turn when caught without air: their task put
// back (a sleep ended), and a step toward the nearest tile with air. It
// reports whether the turn was spent on it. The downed and the player's
// direct control are left alone.
func FleeAir(level *world.Level, entity *ecs.Entity) bool {
	if !CaughtWithoutAir(level, entity) || IsDown(entity) {
		return false
	}
	wc, ok := entity.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok || wc.RogueControlled {
		return false
	}
	aiMemory, ok := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	if !ok {
		return false
	}
	if t := wc.CurrentTask; t != nil && !t.Completed {
		if t.Action == task_requests.SleepAction || t.Action == task_requests.PassoutAction {
			WakeFromRest(level, entity, wc)
			chatter.Post(personName(entity), "Woken: no air!") // DRAFT
		} else {
			t.ReQueue()
			wc.CurrentTask = nil
		}
	}
	if aiMemory.State == "dropoff" {
		AbandonDropOff(wc, aiMemory)
	}
	aiMemory.State = "idle"
	emotes.Set(entity, emotes.Exclamation, 3, 3)
	x, y, z, _ := posOf(entity)
	tx, ty, tz, found := nearestAir(level, entity, x, y, z)
	if !found {
		return true
	}
	MoveTowardsTarget(level, entity, tx, ty, tz)
	return true
}

// nearestAirReach is how many tiles the search for air walks at most.
const nearestAirReach = 2000

// nearestAir is the nearest tile with air a person could stand on, by
// steps entity can take (round furniture, through doors that open and an
// airlock's they can work), from (x, y, z).
func nearestAir(level *world.Level, entity *ecs.Entity, x, y, z int) (int, int, int, bool) {
	type p struct{ x, y, z int }
	seen := map[p]bool{{x, y, z}: true}
	queue := []p{{x, y, z}}
	for len(queue) > 0 && len(seen) < nearestAirReach {
		c := queue[0]
		queue = queue[1:]
		if !level.Airless(c.x, c.y, c.z) && level.GetSolidEntityAt(c.x, c.y, c.z) == nil {
			return c.x, c.y, c.z, true
		}
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := p{c.x + d[0], c.y + d[1], c.z}
			if seen[n] || !standable(level, n.x, n.y, n.z) || blockedAt(level, n.x, n.y, n.z) && !airlockTile(level, entity, n.x, n.y, n.z) {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	return 0, 0, 0, false
}

// blockedAt reports a solid thing at (x, y, z) a walker cannot pass: not a
// person (they step aside), not a door that opens (a sealed door into a
// dark room does not).
func blockedAt(level *world.Level, x, y, z int) bool {
	e := level.GetSolidEntityAt(x, y, z)
	if e == nil || e.HasComponent(components.Worker) {
		return false
	}
	d, ok := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
	return !ok || d.Locked
}

// standable reports floor a walker could stand on, whatever stands there.
func standable(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil || t.Floor.IsEmpty() {
		return false
	}
	if !t.Middle.IsEmpty() {
		def := world.TileDefinitions[t.Middle.Type]
		if def.Solid || def.Water || def.Space {
			return false
		}
	}
	return true
}
