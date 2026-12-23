package workerai

import (
	"log"

	"github.com/mechanical-lich/landing_party/internal/components"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlentity"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// MoveTowardsTarget advances entity one step along a path to (targetX,targetY,targetZ).
// Returns true if the entity moved, false if it has arrived or is blocked.
// MoveTowardsTarget advances the worker one step toward the target.
// moved reports whether it moved/swapped this tick. pathFound reports whether a
// route to the target exists; it is false ONLY when the pathfinder found no
// path (or the target tile is out of bounds) — i.e. the target is genuinely
// unreachable right now, as opposed to merely blocked by another colonist this
// tick. This lets task handlers cool an unreachable task down (Stop) instead of
// re-queueing it, so a lone worker doesn't spin on it forever. Callers that
// don't care why a move failed can ignore pathFound with `moved, _ := …`.
// footstepLoudness keeps footsteps quiet — audible near the camera but only a
// tile or two out for AI hearing.
const footstepLoudness float32 = 2

// EmitFootstep plays a footstep sound for a ground step onto (x,y,z), chosen by
// the destination floor's material. Shared by colonist, scripted-mob (zombies,
// critters) and faction-mob movement. No-op for flying/spacefaring entities —
// they don't touch the ground. The positional bridge gates it to the on-screen
// view and coalescing caps a crowd of walkers.
func EmitFootstep(level *world.Level, entity *ecs.Entity, x, y, z int) {
	if isFlying(entity) {
		return
	}
	key := components.FootstepClipKey(level.FloorMaterialAt(x, y, z))
	level.EmitSoundClip(x, y, z, footstepLoudness, world.SoundTagFootstep, key, entity)
}

// TryStep moves entity by (dx,dy,dz) via rlentity.Move and, when the step
// actually lands on a new tile, emits a footstep; it returns whether it moved.
// Centralizes the move + did-it-move check + footstep shared by the worker,
// scripted, and faction movement paths — rlentity.Move's own return reports
// entity-blocked, not "did it move", so success is read from the position.
func TryStep(level *world.Level, entity *ecs.Entity, dx, dy, dz int) bool {
	if IsRooted(entity) {
		return false
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	destX, destY, destZ := pc.GetX()+dx, pc.GetY()+dy, pc.GetZ()+dz
	rlentity.Move(entity, level, dx, dy, dz)
	if pc.GetX() == destX && pc.GetY() == destY && pc.GetZ() == destZ {
		EmitFootstep(level, entity, destX, destY, destZ)
		return true
	}
	return false
}

func MoveTowardsTarget(level *world.Level, entity *ecs.Entity, targetX, targetY, targetZ int) (moved bool, pathFound bool) {
	if level.Airlocks == nil {
		return moveTowards(level, entity, targetX, targetY, targetZ)
	}
	x, y, z, _ := posOf(entity)
	moved, pathFound = moveTowards(level, entity, targetX, targetY, targetZ)
	shutBehind(level, entity, [3]int{x, y, z})
	return moved, pathFound
}

// moveTowards is MoveTowardsTarget, less the door shut behind them on the way
// out of an airlock.
func moveTowards(level *world.Level, entity *ecs.Entity, targetX, targetY, targetZ int) (moved bool, pathFound bool) {
	if IsRooted(entity) {
		return false, false // a rooted body has no path anywhere
	}
	if WalkSlowed(entity) {
		return true, true // a break: this step is lost to the limp (wounds stage 1)
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	aiMemory := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)

	needNewPath := len(aiMemory.CurrentSteps) < 2 ||
		aiMemory.TargetX != targetX || aiMemory.TargetY != targetY || aiMemory.TargetZ != targetZ

	if !needNewPath {
		// A path kept from another level (someone beamed between levels
		// with the same target coordinates) can name tiles this level has
		// not got: plan again.
		if firstStep := level.Level.GetTilePtrIndex(aiMemory.CurrentSteps[1]); firstStep == nil {
			needNewPath = true
		} else if fsX, fsY, fsZ := firstStep.Coords(); pc.GetX() != fsX || pc.GetY() != fsY || pc.GetZ() != fsZ {
			needNewPath = true
		}
	}

	if needNewPath {
		from := level.GetTileAt(pc.GetX(), pc.GetY(), pc.GetZ())
		to := level.GetTileAt(targetX, targetY, targetZ)
		if from == nil || to == nil {
			return false, false
		}
		aiMemory.CurrentSteps = fspath.GetPossiblePathForEntity(level, entity, from.(*world.Tile), to.(*world.Tile), aiMemory.CurrentSteps)
		aiMemory.TargetX = targetX
		aiMemory.TargetY = targetY
		aiMemory.TargetZ = targetZ
		if len(aiMemory.CurrentSteps) == 0 {
			log.Printf("[PATH] %s no path from (%d,%d,%d) to (%d,%d,%d)", rlentity.GetName(entity), pc.GetX(), pc.GetY(), pc.GetZ(), targetX, targetY, targetZ)
			return false, false
		}
	}

	// At an airlock: its doors, and its air (airlock_use.go).
	if level.Airlocks != nil {
		if spent, gaveUp := airlockTurn(level, entity, aiMemory); spent {
			return true, true
		} else if gaveUp {
			return false, false
		}
	}

	for len(aiMemory.CurrentSteps) > 1 {
		next := level.Level.GetTilePtrIndex(aiMemory.CurrentSteps[1])
		if next == nil {
			aiMemory.CurrentSteps = aiMemory.CurrentSteps[:0]
			return false, false
		}
		ntX, ntY, ntZ := next.Coords()
		if pc.GetX() == ntX && pc.GetY() == ntY && pc.GetZ() == ntZ {
			aiMemory.CurrentSteps = aiMemory.CurrentSteps[1:]
			continue
		}
		if canMoveTo(level, entity, next) {
			dx, dy, dz := rlai.TrackTarget(pc.GetX(), pc.GetY(), pc.GetZ(), ntX, ntY, ntZ)
			if isFlying(entity) {
				flyMove(entity, level, dx, dy, dz)
			} else {
				TryStep(level, entity, dx, dy, dz)
			}
			rlentity.Face(entity, dx, dy)
			return true, true
		}
		if tryStepAside(level, entity, aiMemory.CurrentSteps, ntX, ntY, ntZ) && canMoveTo(level, entity, next) {
			dx, dy, dz := rlai.TrackTarget(pc.GetX(), pc.GetY(), pc.GetZ(), ntX, ntY, ntZ)
			TryStep(level, entity, dx, dy, dz)
			rlentity.Face(entity, dx, dy)
			return true, true
		}
		if tryColonistSwap(level, entity, pc, ntX, ntY, ntZ) {
			aiMemory.CurrentSteps = aiMemory.CurrentSteps[1:]
			return true, true
		}
		aiMemory.CurrentSteps = nil
		break
	}
	// A path exists (or existed) but the worker couldn't advance this tick —
	// a transient block, not a dead end.
	return false, true
}

// releaseTaskAfterFailedMove hands the worker's current task back to the queue
// after it couldn't advance toward the target. When the target was genuinely
// unreachable (pathFound == false), the task is Stop()ped so the scheduler skips
// it for a short cooldown and the worker picks other work instead of re-selecting
// the same closest-but-unreachable task every tick; a transient block
// (pathFound == true) is ReQueue()d for immediate retry.
func releaseTaskAfterFailedMove(wc *components.WorkerComponent, pathFound bool) {
	if wc.CurrentTask == nil {
		return
	}
	if pathFound {
		wc.CurrentTask.ReQueue()
	} else {
		StopTask(wc.CurrentTask)
	}
	wc.CurrentTask = nil
}

func init() {
	base := world.PersonPathCost
	world.PersonPathCost = func(e *ecs.Entity, faction string) (float64, bool) {
		c, person := base(e, faction)
		if person && c == fspath.OwnPersonCost && idleInTheWay(e) {
			return fspath.IdlePersonCost, true
		}
		return c, person
	}
}

// idleInTheWay reports whether a person standing on someone's route may be
// told to step aside: no task, not asleep (sleep is a task), not rooted,
// down or steered by the player. Someone working at a station holds a task.
func idleInTheWay(e *ecs.Entity) bool {
	if e == nil || e.HasComponent(rlcomponents.Dead) {
		return false
	}
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok || wc.CurrentTask != nil || wc.Rooted || wc.RogueControlled {
		return false
	}
	if am, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); !ok || am.State != "idle" {
		return false
	}
	return !IsDown(e)
}

// stepAsideOffsets are the tiles an idle person steps to: the four sides,
// never a diagonal, which can cross the corner of a bed into a pocket they
// cannot walk out of (routes are planned on the four sides).
var stepAsideOffsets = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// tryStepAside tells an idle person of the mover's settlement standing on
// the mover's next tile (ntX,ntY,ntZ) to step to a free tile beside them
// that is not on the mover's route (route: the mover's remaining steps);
// it reports whether they moved. With no such tile (a one-wide corridor)
// the caller swaps them, as before (day length plan, after the owner's
// review).
func tryStepAside(level *world.Level, mover *ecs.Entity, route []int, ntX, ntY, ntZ int) bool {
	blocker := level.GetSolidEntityAt(ntX, ntY, ntZ)
	if blocker == nil || blocker == mover || !fellowSettler(mover, blocker) || !idleInTheWay(blocker) || leisureKeeps(level, mover, blocker) || justDisplaced(mover) {
		return false
	}
	mpc := mover.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	for _, o := range stepAsideOffsets {
		x, y := ntX+o[0], ntY+o[1]
		if x == mpc.GetX() && y == mpc.GetY() {
			continue
		}
		tile, _ := level.GetTileAt(x, y, ntZ).(*world.Tile)
		if tile == nil || onRoute(route, tile.Idx) || !canMoveTo(level, blocker, tile) {
			continue
		}
		level.PlaceEntity(x, y, ntZ, blocker)
		if am, ok := blocker.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
			am.CurrentSteps = nil
		}
		if wc, ok := blocker.GetComponent(components.Worker).(*components.WorkerComponent); ok {
			wc.Displaced = displacedTurns
		}
		rlentity.Face(blocker, o[0], o[1])
		EmitFootstep(level, blocker, x, y, ntZ)
		return true
	}
	return false
}

// displacedTurns is how long one moved aside or swapped back displaces
// nobody in turn.
const displacedTurns = 3

// justDisplaced reports whether e was moved aside or swapped back in the
// last few turns (its Displaced count). One just displaced displaces nobody in
// turn: two people walking one way in single file, the one behind taking its
// turn first, once moved each other aside (or swapped) every turn and
// neither got anywhere (farmers by choice, 2026-12-13). The one ahead goes
// on and they follow.
func justDisplaced(e *ecs.Entity) bool {
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	return ok && wc.Displaced > 0
}

func onRoute(route []int, idx int) bool {
	for _, r := range route {
		if r == idx {
			return true
		}
	}
	return false
}

// fellowSettler reports whether a and b are people of one settlement.
func fellowSettler(a, b *ecs.Entity) bool {
	if !b.HasComponent(components.Worker) {
		return false
	}
	as, ok1 := a.GetComponent(components.Settlement).(*components.SettlementComponent)
	bs, ok2 := b.GetComponent(components.Settlement).(*components.SettlementComponent)
	return ok1 && ok2 && as.Name == bs.Name
}

func tryColonistSwap(level *world.Level, entity *ecs.Entity, pc *rlcomponents.PositionComponent, ntX, ntY, ntZ int) bool {
	blocker := level.GetSolidEntityAt(ntX, ntY, ntZ)
	if blocker == nil || blocker == entity {
		return false
	}
	if !blocker.HasComponent(components.Worker) || !blocker.HasComponent(components.Settlement) || !entity.HasComponent(components.Settlement) {
		return false
	}
	entitySC := entity.GetComponent(components.Settlement).(*components.SettlementComponent)
	blockerSC := blocker.GetComponent(components.Settlement).(*components.SettlementComponent)
	if entitySC.Name != blockerSC.Name {
		return false
	}
	blockerWC := blocker.GetComponent(components.Worker).(*components.WorkerComponent)
	if blockerWC.SwapCooldown > 0 || blockerWC.Rooted || leisureKeeps(level, entity, blocker) {
		return false
	}
	if justDisplaced(entity) {
		return false
	}
	myX, myY, myZ := pc.GetX(), pc.GetY(), pc.GetZ()
	if !airStepOK(level, blocker, myX, myY, myZ) {
		// The swap would put them where there is no air: they go on ahead
		// instead. With nowhere to go, only one without air themselves
		// still changes places with them.
		if moveOnAhead(level, blocker, ntX, ntY, ntZ) {
			level.PlaceEntity(ntX, ntY, ntZ, entity)
			rlentity.Face(entity, ntX-myX, ntY-myY)
			return true
		}
		if !CaughtWithoutAir(level, entity) {
			return false
		}
	}
	level.PlaceEntity(ntX, ntY, ntZ, entity)
	level.PlaceEntity(myX, myY, myZ, blocker)
	blockerWC.SwapCooldown = 3
	blockerWC.Displaced = displacedTurns
	if blocker.HasComponent(rlcomponents.AIMemory) {
		blockerAI := blocker.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
		blockerAI.CurrentSteps = nil
	}
	rlentity.Face(entity, ntX-myX, ntY-myY)
	return true
}

// moveOnReach is how many tiles moveOnAhead looks through at most.
const moveOnReach = 60

// moveOnAhead clears (x, y, z), where blocker stands, for someone coming
// out of a room without air: blocker moves to the tile beside them on the
// way to the nearest free one with air, and so does each person standing in
// between. It reports whether they moved.
func moveOnAhead(level *world.Level, blocker *ecs.Entity, x, y, z int) bool {
	type p struct{ x, y int }
	from := map[p]p{{x, y}: {x, y}}
	queue := []p{{x, y}}
	for len(queue) > 0 && len(from) < moveOnReach {
		c := queue[0]
		queue = queue[1:]
		for _, o := range stepAsideOffsets {
			n := p{c.x + o[0], c.y + o[1]}
			if _, seen := from[n]; seen || level.Airless(n.x, n.y, z) || !standable(level, n.x, n.y, z) {
				continue
			}
			tile, _ := level.GetTileAt(n.x, n.y, z).(*world.Tile)
			if tile == nil {
				continue
			}
			if there := level.GetSolidEntityAt(n.x, n.y, z); there != nil {
				if fellowSettler(blocker, there) && !IsRooted(there) && !IsDown(there) {
					from[n] = c
					queue = append(queue, n)
				}
				continue
			}
			if !canMoveTo(level, blocker, tile) {
				continue
			}
			from[n] = c
			for to := n; to != (p{x, y}); to = from[to] {
				moveOn(level, level.GetSolidEntityAt(from[to].x, from[to].y, z), to.x, to.y, z)
			}
			return true
		}
	}
	return false
}

// moveOn puts e on (x, y, z), their route forgotten, to displace nobody for
// a few turns.
func moveOn(level *world.Level, e *ecs.Entity, x, y, z int) {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	dx, dy := x-pc.GetX(), y-pc.GetY()
	level.PlaceEntity(x, y, z, e)
	if am, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
		am.CurrentSteps = nil
	}
	if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok {
		wc.Displaced = displacedTurns
	}
	rlentity.Face(e, dx, dy)
}

// IsRooted reports whether entity is a rooted worker (it never walks).
func IsRooted(entity *ecs.Entity) bool {
	if entity == nil || !entity.HasComponent(components.Worker) {
		return false
	}
	return entity.GetComponent(components.Worker).(*components.WorkerComponent).Rooted
}

func isFlying(entity *ecs.Entity) bool {
	return skills.Has(entity, fspath.FlyingSkill) || skills.Has(entity, fspath.SpacefaringSkill) || skills.Has(entity, fspath.ClimbingSkill)
}

func canMoveTo(level *world.Level, entity *ecs.Entity, tile *world.Tile) bool {
	if tile == nil {
		return false
	}
	flying := isFlying(entity)
	// Layered walkability: need ground (Floor non-empty) unless flying.
	// Stair tiles are self-supporting so they don't require a floor slot,
	// mirroring the exemption in PathCostFunctionForEntity.
	if tile.Floor.IsEmpty() && !flying {
		isStair := !tile.Middle.IsEmpty() &&
			(world.TileDefinitions[tile.Middle.Type].StairsUp || world.TileDefinitions[tile.Middle.Type].StairsDown)
		if !isStair {
			return false
		}
	}
	if !tile.Middle.IsEmpty() {
		def := world.TileDefinitions[tile.Middle.Type]
		if def.Solid || def.Water {
			return false
		}
		if def.Space && !skills.Has(entity, fspath.VacuumResistSkill) && !skills.Has(entity, fspath.SpacefaringSkill) {
			return false
		}
	}
	tX, tY, tZ := tile.Coords()
	if !airStepOK(level, entity, tX, tY, tZ) {
		return false
	}
	solid := level.GetSolidEntityAt(tX, tY, tZ)
	return solid == nil || solid == entity
}

// flyMove moves a flying entity directly to a destination tile, bypassing
// the rlentity.Move floor/air checks which block movement through empty space.
func flyMove(entity *ecs.Entity, level *world.Level, dx, dy, dz int) {
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	destX := pc.GetX() + dx
	destY := pc.GetY() + dy
	destZ := pc.GetZ() + dz
	tile, _ := level.GetTileAt(destX, destY, destZ).(*world.Tile)
	if tile == nil {
		return
	}
	if !tile.Middle.IsEmpty() && world.TileDefinitions[tile.Middle.Type].Solid {
		return
	}
	solid := level.GetSolidEntityAt(destX, destY, destZ)
	if solid != nil && solid != entity {
		return
	}
	level.PlaceEntity(destX, destY, destZ, entity)
}

// StopTask puts a task the worker cannot finish back in its queue with
// mlge's restart delay (task.Stop: the scheduler refuses a stopped task for
// task.StopDelay, five seconds, on the task clock). The running game sets
// that clock to game time (NewGame), so the delay is the same number of
// updates every run. Tests that do not run the game loop are on the wall
// clock, so the soaks and determinism tests swap in ReQueue
// (deterministicTaskStops; docs/developer/factions.md, "Determinism").
var StopTask = (*task.Task).Stop
