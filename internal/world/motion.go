package world

import (
	"math"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Draw-time movement animation: entities stay on one tile in the simulation;
// only where their sprite is drawn changes. A step slides the sprite from the
// tile it left into the one it holds, with a small hop; work and attacks lean
// toward the target and back once per turn. The technique follows KeeperRL's
// map renderer.
//
// Everything here is presentation: the records below are keyed by entity,
// never saved and never read by the simulation. Time is the level's tick
// (Level.Tick), so the animation keeps pace with the game speed and freezes
// when the clock stops.

// Tunables.
const (
	// HopHeight is the peak of a hop, as a fraction of a tile; HopsPerStep is
	// how many hops a one-tile step makes (KeeperRL makes two).
	HopHeight   = 0.09
	HopsPerStep = 1
	// LungeAttack and LungeWork are how far an attack or a work action leans
	// toward its target; the peak is half of this, as a fraction of a tile.
	LungeAttack = 0.8
	LungeWork   = 0.5
	// LungeTurns is how many of the entity's turns one lean in and back takes
	// while it works or fights.
	LungeTurns = 2
	// MoveStop and ActStop are the share of a turn the sprite rests (KeeperRL's
	// stop time). Each entity's rest is split before and after the motion by
	// its desync seed, so a crowd does not move in unison.
	MoveStop = 0.15
	ActStop  = 0.3
	// DefaultStepTicks is the turn length assumed for an entity without an
	// Initiative component; MaxStepTicks caps a slow creature's slide.
	DefaultStepTicks = 12
	MaxStepTicks     = 30
	// SpritesFaceLeft: entity sprites are drawn facing left, so one that last
	// moved or leaned right is mirrored.
	SpritesFaceLeft = true
	// MinAnimFrames: a turn shown in fewer frames than this (at high game
	// speed) is not animated; the sprite stays on its tile.
	MinAnimFrames = 3
)

type motionRecord struct {
	level    *Level
	x, y, z  int
	seen     uint64 // tick the entity was last drawn
	moveTick uint64 // tick of the last one-tile step
	moveDur  uint64 // that step's length in ticks; 0 when there is none
	dx, dy   int    // direction of the last step
	seed     int    // desync, 0..99
	frame    uint64 // drawFrame the offsets below were computed on
	ox, oy   float64
	sy       float64 // oy without the hop, for draw order
	right    bool    // last moved or leaned right
}

var (
	motion       = map[*ecs.Entity]*motionRecord{}
	motionSeq    int
	drawFrame    uint64
	animNow      uint64
	animLevel    *Level
	lastDrawTick uint64
	ticksPerDraw uint64 = 1
	// animEnabled is the player's smoothMovement setting this frame. Off, the
	// records still track facing, so sprites keep turning the way they go.
	animEnabled = true
)

// beginMotionFrame is called once per DrawLevel. It notes the level's tick,
// how many ticks a frame currently spans (for skipping animations too fast to
// show) and prunes records of entities not drawn for a while. enabled is the
// player's smoothMovement setting.
func beginMotionFrame(level *Level, enabled bool) {
	drawFrame++
	animEnabled = enabled
	now := level.Tick
	if animLevel == level && now > lastDrawTick {
		ticksPerDraw = now - lastDrawTick
	}
	animLevel = level
	lastDrawTick = now
	animNow = now
	if drawFrame%600 == 0 {
		for e, r := range motion {
			if r.level != level || r.seen+600 < now || now < r.seen {
				delete(motion, e)
			}
		}
	}
}

// isActor reports whether the entity can move or act, and so animates.
func isActor(entity *ecs.Entity) bool {
	return entity.HasComponent(rlcomponents.Initiative) && entity.HasComponent(rlcomponents.Position) &&
		!entity.HasComponent(rlcomponents.Inanimate) && !entity.HasComponent(rlcomponents.Dead)
}

// motionOffset is the entity's draw offset in pixels this frame, its
// vertical offset without the hop (where it stands, for draw order), and
// whether its sprite is mirrored to face the way it last went.
func motionOffset(entity *ecs.Entity, tileW, tileH float64) (ox, oy, sy float64, flip bool) {
	if !isActor(entity) {
		return 0, 0, 0, false
	}
	r := motion[entity]
	if r != nil && r.frame == drawFrame {
		return r.ox, r.oy, r.sy, r.flipped() // a multi-tile sprite drawn slice by slice
	}
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	now := animNow
	ic := entity.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent)
	period := turnTicks(ic)

	if r == nil {
		motionSeq++
		r = &motionRecord{level: animLevel, x: x, y: y, z: z, seen: now, seed: (motionSeq * 37) % 100}
		motion[entity] = r
	}
	if r.level != animLevel || now < r.seen {
		// Another level, or a level reloaded behind us: start over.
		*r = motionRecord{level: animLevel, x: x, y: y, z: z, seen: now, seed: r.seed}
	}
	if x != r.x || y != r.y || z != r.z {
		dx, dy := x-r.x, y-r.y
		if dx != 0 && z == r.z {
			r.right = dx > 0
		}
		if z == r.z && dx >= -1 && dx <= 1 && dy >= -1 && dy <= 1 && now-r.seen <= uint64(period) {
			// One step. It happened on the entity's turn: the countdown has
			// run (period - Ticks) since, but no earlier than the last frame.
			elapsed := uint64(max(0, period-ic.Ticks))
			start := now - min(elapsed, now)
			if start < r.seen {
				start = min(r.seen+1, now)
			}
			r.moveTick, r.moveDur, r.dx, r.dy = start, uint64(period), dx, dy
		} else {
			r.moveDur = 0 // a jump, a beam, a z change or a step long unseen: no slide
		}
		r.x, r.y, r.z = x, y, z
	}
	r.seen = now
	r.frame = drawFrame
	ox, sy, hop := computeOffset(entity, r, period, now)
	r.ox, r.oy, r.sy = ox*tileW, (sy-hop)*tileH, sy*tileH
	return r.ox, r.oy, r.sy, r.flipped()
}

func (r *motionRecord) flipped() bool { return r.right == SpritesFaceLeft }

// computeOffset is the offset in tiles and the hop's height in tiles.
func computeOffset(entity *ecs.Entity, r *motionRecord, period int, now uint64) (ox, oy, hop float64) {
	if !animEnabled {
		return 0, 0, 0 // the player turned it off: snap tile to tile
	}
	stepping := r.moveDur > 0 && now < r.moveTick+r.moveDur
	var dx, dy int
	var mult float64
	leaning := false
	if !stepping {
		// Work or an attack on an adjacent tile; it turns to face it even
		// when too fast to animate.
		dx, dy, mult, leaning = actionLean(entity, r.x, r.y, r.z)
		if leaning && dx != 0 {
			r.right = dx > 0
		}
	}
	if uint64(period) < MinAnimFrames*ticksPerDraw {
		return 0, 0, 0
	}
	hops := canHop(entity)

	// A step in progress.
	if stepping {
		s := phase(float64(now-r.moveTick)/float64(r.moveDur), MoveStop, r.seed)
		ox, oy = slideOffset(s, r.dx, r.dy)
		if hops {
			hop = hopOffset(s, HopsPerStep)
		}
		return ox, oy, hop
	}

	// Work or an attack on an adjacent tile: lean in and back every
	// LungeTurns turns, the cycle shifted by the entity's seed.
	if !leaning {
		return 0, 0, 0
	}
	cycle := uint64(period * LungeTurns)
	t := float64((now+uint64(r.seed)*cycle/100)%cycle) / float64(cycle)
	s := phase(t, ActStop, 50)
	ox, oy = lungeOffset(s, mult, dx, dy)
	if hops {
		hop = hopOffset(s, 1)
	}
	return ox, oy, hop
}

// turnTicks is the entity's turn length in ticks, capped at MaxStepTicks.
func turnTicks(ic *rlcomponents.InitiativeComponent) int {
	p := ic.DefaultValue
	if ic.OverrideValue > 0 {
		p = ic.OverrideValue
	}
	if p <= 0 {
		p = DefaultStepTicks
	}
	// A slow floor (resin) stretches the countdown past the base value.
	p = max(p, ic.Ticks)
	return min(p, MaxStepTicks)
}

// phase maps raw progress t (0..1 over a turn) to animation progress with a
// rest of share stop, split before and after by seed (0..99).
func phase(t, stop float64, seed int) float64 {
	if stop <= 0 {
		return clamp01(t)
	}
	before := float64(seed) * 0.01 * stop
	return clamp01((t - before) / (1 - stop))
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// slideOffset is a step's offset in tiles from the tile it ends on: a full
// tile back toward where it came from at s=0, none at s=1.
func slideOffset(s float64, dx, dy int) (float64, float64) {
	return (s - 1) * float64(dx), (s - 1) * float64(dy)
}

// hopOffset is the hop's height in tiles: n parabolas over s.
func hopOffset(s float64, n int) float64 {
	if s <= 0 || s >= 1 || n <= 0 {
		return 0
	}
	u := s * float64(n)
	u -= math.Floor(u)
	return HopHeight * (1 - (2*u-1)*(2*u-1))
}

// lungeOffset is out toward the target for the first half of s, back for the
// second, peaking at mult/2 of a tile.
func lungeOffset(s, mult float64, dx, dy int) (float64, float64) {
	a := s
	if s >= 0.5 {
		a = 1 - s
	}
	return mult * a * float64(dx), mult * a * float64(dy)
}

// canHop: things that fly, or that are structures, glide without bobbing.
func canHop(e *ecs.Entity) bool {
	if e.HasComponent(components.Skills) && e.GetComponent(components.Skills).(*components.SkillsComponent).Has("flying") {
		return false
	}
	if k := components.KinOf(e); k != nil && k.Morph == "structure" {
		return false
	}
	if e.HasComponent(rlcomponents.Size) {
		sc := e.GetComponent(rlcomponents.Size).(*rlcomponents.SizeComponent)
		if sc.Width > 1 || sc.Height > 1 {
			return false
		}
	}
	return true
}

// actionLean is the direction and depth of the lean for an entity working or
// fighting on an adjacent tile at (x, y, z).
func actionLean(entity *ecs.Entity, x, y, z int) (dx, dy int, mult float64, ok bool) {
	if !entity.HasComponent(components.Worker) &&
		!entity.HasComponent(rlcomponents.HostileAI) &&
		!entity.HasComponent(components.FactionAI) {
		return 0, 0, 0, false
	}
	tx, ty, tz, attack, ok := interactionTarget(entity)
	if !ok {
		return 0, 0, 0, false
	}
	dx, dy = tx-x, ty-y
	if tz != z || dx < -1 || dx > 1 || dy < -1 || dy > 1 || (dx == 0 && dy == 0) {
		return 0, 0, 0, false
	}
	mult = LungeWork
	if attack {
		mult = LungeAttack
	}
	return dx, dy, mult, true
}
