package world

import (
	"math"
	"testing"

	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

func resetMotion(t *testing.T) {
	t.Helper()
	save := func() {
		motion = map[*ecs.Entity]*motionRecord{}
		motionSeq, drawFrame, animNow, animLevel, lastDrawTick, ticksPerDraw, animEnabled = 0, 0, 0, nil, 0, 1, true
	}
	save()
	t.Cleanup(save)
}

func walker(x, y, z int) (*ecs.Entity, *rlcomponents.PositionComponent, *rlcomponents.InitiativeComponent) {
	e := &ecs.Entity{}
	pc := &rlcomponents.PositionComponent{}
	pc.SetPosition(x, y, z)
	ic := &rlcomponents.InitiativeComponent{DefaultValue: 12, Ticks: 12}
	e.AddComponent(pc)
	e.AddComponent(ic)
	return e, pc, ic
}

// frame advances the level n ticks (counting the initiative down) and draws.
func frame(level *Level, ic *rlcomponents.InitiativeComponent, n int) {
	level.Tick += uint64(n)
	ic.Ticks -= n
	beginMotionFrame(level, true)
}

func TestMotionSlidesOneStepOverATurn(t *testing.T) {
	resetMotion(t)
	level := &Level{}
	e, pc, ic := walker(5, 5, 0)
	beginMotionFrame(level, true)
	if ox, oy, _, _ := motionOffset(e, 32, 32); ox != 0 || oy != 0 {
		t.Fatalf("first sight offset = %v,%v, want 0", ox, oy)
	}
	// The entity's turn: it steps east and its countdown refills.
	frame(level, ic, 1)
	pc.SetPosition(6, 5, 0)
	ic.Ticks = 12
	ox, _, _, _ := motionOffset(e, 32, 32)
	if ox > -28 {
		t.Fatalf("just stepped: ox = %v, want about a tile back (-32)", ox)
	}
	last := ox
	for i := 0; i < 11; i++ {
		frame(level, ic, 1)
		ox, oy, _, _ := motionOffset(e, 32, 32)
		if ox < last {
			t.Fatalf("tick %d: slide went backwards %v -> %v", i, last, ox)
		}
		if oy > 0 {
			t.Fatalf("tick %d: hop went down (%v)", i, oy)
		}
		last = ox
	}
	frame(level, ic, 1)
	if ox, oy, _, _ := motionOffset(e, 32, 32); ox != 0 || oy != 0 {
		t.Fatalf("after the turn offset = %v,%v, want 0", ox, oy)
	}
}

func TestMotionSnapsJumpsAndFastSpeeds(t *testing.T) {
	resetMotion(t)
	level := &Level{}
	e, pc, ic := walker(5, 5, 0)
	beginMotionFrame(level, true)
	motionOffset(e, 32, 32)

	frame(level, ic, 1)
	pc.SetPosition(9, 5, 0) // a beam
	ic.Ticks = 12
	if ox, oy, _, _ := motionOffset(e, 32, 32); ox != 0 || oy != 0 {
		t.Fatalf("beam offset = %v,%v, want 0", ox, oy)
	}

	frame(level, ic, 1)
	pc.SetPosition(9, 5, 1) // a z change
	ic.Ticks = 12
	if ox, oy, _, _ := motionOffset(e, 32, 32); ox != 0 || oy != 0 {
		t.Fatalf("z change offset = %v,%v, want 0", ox, oy)
	}

	// 12x: a whole turn in one frame is not animated.
	frame(level, ic, 12)
	pc.SetPosition(10, 5, 1)
	ic.Ticks = 6
	if ox, oy, _, _ := motionOffset(e, 32, 32); ox != 0 || oy != 0 {
		t.Fatalf("12x offset = %v,%v, want 0", ox, oy)
	}
}

func TestMotionFreezesWhenPaused(t *testing.T) {
	resetMotion(t)
	level := &Level{}
	e, pc, ic := walker(5, 5, 0)
	beginMotionFrame(level, true)
	motionOffset(e, 32, 32)
	frame(level, ic, 1)
	pc.SetPosition(5, 6, 0)
	ic.Ticks = 12
	frame(level, ic, 4)
	_, a, _, _ := motionOffset(e, 32, 32)
	beginMotionFrame(level, true) // paused: no ticks
	_, b, _, _ := motionOffset(e, 32, 32)
	if a != b || a == 0 {
		t.Fatalf("paused offsets %v then %v, want equal and mid-slide", a, b)
	}
}

func TestHopAndLungeShapes(t *testing.T) {
	if h := hopOffset(0.5, 1); math.Abs(h-HopHeight) > 1e-9 {
		t.Fatalf("one hop's peak = %v, want %v", h, HopHeight)
	}
	if h := hopOffset(0.25, 2); math.Abs(h-HopHeight) > 1e-9 {
		t.Fatalf("two hops' first peak = %v, want %v", h, HopHeight)
	}
	if h := hopOffset(0.5, 2); h != 0 {
		t.Fatalf("two hops at half = %v, want 0", h)
	}
	if x, _ := lungeOffset(0.5, LungeAttack, 1, 0); math.Abs(x-LungeAttack/2) > 1e-9 {
		t.Fatalf("lunge peak = %v, want %v", x, LungeAttack/2)
	}
	if x, _ := lungeOffset(1, LungeWork, 1, 0); x != 0 {
		t.Fatalf("lunge end = %v, want 0", x)
	}
	if p := phase(0, ActStop, 99); p != 0 {
		t.Fatalf("phase before the rest ends = %v", p)
	}
}

func TestMotionFacesTheWayItWent(t *testing.T) {
	resetMotion(t)
	level := &Level{}
	e, pc, ic := walker(5, 5, 0)
	beginMotionFrame(level, true)
	if _, _, _, flip := motionOffset(e, 32, 32); flip {
		t.Fatal("unmoved entity mirrored; want its sprite's own facing")
	}
	frame(level, ic, 1)
	pc.SetPosition(6, 5, 0)
	ic.Ticks = 12
	if _, _, _, flip := motionOffset(e, 32, 32); flip != SpritesFaceLeft {
		t.Fatalf("stepped right: flip = %v", flip)
	}
	frame(level, ic, 1)
	pc.SetPosition(6, 6, 0) // straight down keeps the facing
	ic.Ticks = 12
	if _, _, _, flip := motionOffset(e, 32, 32); flip != SpritesFaceLeft {
		t.Fatalf("stepped down: flip = %v, want unchanged", flip)
	}
	frame(level, ic, 1)
	pc.SetPosition(5, 6, 0)
	ic.Ticks = 12
	if _, _, _, flip := motionOffset(e, 32, 32); flip == SpritesFaceLeft {
		t.Fatalf("stepped left: flip = %v", flip)
	}
}

func TestMotionOffWhenDisabled(t *testing.T) {
	resetMotion(t)
	level := &Level{}
	e, pc, ic := walker(5, 5, 0)
	beginMotionFrame(level, false)
	motionOffset(e, 32, 32)
	level.Tick++
	ic.Ticks = 12
	pc.SetPosition(6, 5, 0)
	beginMotionFrame(level, false)
	ox, oy, _, flip := motionOffset(e, 32, 32)
	if ox != 0 || oy != 0 {
		t.Fatalf("disabled offset = %v,%v, want 0", ox, oy)
	}
	if flip != SpritesFaceLeft {
		t.Fatalf("disabled: flip = %v, want it still to face its step", flip)
	}
}
