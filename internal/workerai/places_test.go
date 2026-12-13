package workerai

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The ship's living fixtures (ship stations stage 1, places.go).

// placesLevel is an open level with blueprints loaded and the lives clock
// running (restored after).
func placesLevel(t *testing.T) *world.Level {
	t.Helper()
	lvl := physicalLevel(t, 30, 30)
	old := lives.Now
	lives.Now = func() int { return 1000 }
	t.Cleanup(func() { lives.Now = old })
	return lvl
}

func placeFixture(t *testing.T, lvl *world.Level, bp string, x, y int) *ecs.Entity {
	t.Helper()
	e, err := factory.Create(bp, x, y, 0)
	require.NoError(t, err)
	lvl.AddEntity(e)
	return e
}

func person(lvl *world.Level, name string, x, y int) (*ecs.Entity, *components.LifeComponent) {
	e := workerEntity(lvl, x, y, 0)
	l := &components.LifeComponent{}
	e.AddComponent(l)
	e.AddComponent(&rlcomponents.DescriptionComponent{Name: name})
	components.EnsureStableID(e)
	return e, l
}

func TestBedOwnership(t *testing.T) {
	lvl := placesLevel(t)
	bed := placeFixture(t, lvl, "crew_bed", 5, 5)
	other := placeFixture(t, lvl, "bunk", 9, 5)
	a, _ := person(lvl, "Ana", 5, 6)
	b, _ := person(lvl, "Bo", 6, 6)
	bc := bed.GetComponent(components.Bed).(*components.BedComponent)

	assert.Equal(t, BedFree, BedClass(lvl, a, bed))
	ClaimBed(lvl, a, 5, 5, 0)
	assert.Equal(t, components.EnsureStableID(a), bc.Owner)
	assert.Equal(t, "Ana", bc.OwnerName)
	assert.Equal(t, BedOwn, BedClass(lvl, a, bed))
	assert.Equal(t, BedTheirs, BedClass(lvl, b, bed))

	// One bed each on a level: Ana sleeping in the bunk does not take it.
	ClaimBed(lvl, a, 9, 5, 0)
	assert.Empty(t, other.GetComponent(components.Bed).(*components.BedComponent).Owner)

	// Bo cannot take Ana's while she is on the level; once she is gone he can.
	ClaimBed(lvl, b, 5, 5, 0)
	assert.Equal(t, components.EnsureStableID(a), bc.Owner)
	lvl.RemoveEntity(a)
	assert.Equal(t, BedFree, BedClass(lvl, b, bed))
	ClaimBed(lvl, b, 5, 5, 0)
	assert.Equal(t, "Bo", bc.OwnerName)

	// Someone without a life finds every bed free and owns none.
	robot := workerEntity(lvl, 7, 7, 0)
	assert.Equal(t, BedFree, BedClass(lvl, robot, bed))
	ClaimBed(lvl, robot, 9, 5, 0)
	assert.Empty(t, other.GetComponent(components.Bed).(*components.BedComponent).Owner)

	// A treatment bed is nobody's.
	placeFixture(t, lvl, "treatment_bed", 12, 5)
	c, _ := person(lvl, "Cy", 12, 6)
	ClaimBed(lvl, c, 12, 5, 0)
	assert.Empty(t, bedAt(lvl, 12, 5, 0).GetComponent(components.Bed).(*components.BedComponent).Owner)
}

func TestOwnQuartersMood(t *testing.T) {
	lvl := placesLevel(t)
	placeFixture(t, lvl, "crew_bed", 5, 5)
	a, al := person(lvl, "Ana", 5, 6)
	b, bl := person(lvl, "Bo", 8, 8)
	ClaimBed(lvl, a, 5, 5, 0)

	// A bed of their own with nothing by it: no place of their own.
	noteQuarters(lvl, a, 5, 5, 0)
	assert.False(t, lives.HasMood(al, lives.MoodOwnQuarters))

	placeFixture(t, lvl, "clothes_locker", 6, 5)
	noteQuarters(lvl, a, 5, 5, 0)
	assert.False(t, lives.HasMood(al, lives.MoodOwnQuarters), "a locker and no keepsake shelf")
	placeFixture(t, lvl, "keepsake_shelf", 4, 4)
	noteQuarters(lvl, a, 5, 5, 0)
	assert.True(t, lives.HasMood(al, lives.MoodOwnQuarters))
	assert.False(t, lives.HasMood(al, lives.MoodComforts))

	// Someone else waking in it has no place of their own there.
	noteQuarters(lvl, b, 5, 5, 0)
	assert.False(t, lives.HasMood(bl, lives.MoodOwnQuarters))

	// A wash unit by the bed is a small comfort, whoever's bed it is.
	placeFixture(t, lvl, "wash_unit", 8, 5)
	noteQuarters(lvl, b, 5, 5, 0)
	assert.True(t, lives.HasMood(bl, lives.MoodComforts))
}

func TestMessMood(t *testing.T) {
	lvl := placesLevel(t)
	placeFixture(t, lvl, "mess_table", 5, 5)
	placeFixture(t, lvl, "dining_table", 20, 5)
	a, al := person(lvl, "Ana", 5, 6)
	b, bl := person(lvl, "Bo", 20, 6)

	noteMess(lvl, a, al, lives.Now())
	assert.False(t, lives.HasMood(al, lives.MoodAteInMess), "no galley in reach")
	placeFixture(t, lvl, "galley_unit", 5+lives.Get().Places.GalleyReach, 5)
	placeFixture(t, lvl, "serving_counter", 20, 4)
	noteMess(lvl, a, al, lives.Now())
	assert.True(t, lives.HasMood(al, lives.MoodAteInMess))
	noteMess(lvl, b, bl, lives.Now())
	assert.False(t, lives.HasMood(bl, lives.MoodAteInMess), "a dining table is not the mess")
}

func TestRecRoomAndComforts(t *testing.T) {
	lvl := placesLevel(t)
	rec := placeFixture(t, lvl, "pool_table", 5, 5)
	bench := placeFixture(t, lvl, "bench", 15, 5)
	lounge := placeFixture(t, lvl, "lounge_chair", 25, 5)
	_, l := person(lvl, "Ana", 1, 1)

	noteSeat(lvl, bench, l, lives.Now())
	assert.False(t, lives.HasMood(l, lives.MoodRecRoom))
	assert.False(t, lives.HasMood(l, lives.MoodComforts))
	noteSeat(lvl, rec, l, lives.Now())
	assert.True(t, lives.HasMood(l, lives.MoodRecRoom))
	assert.False(t, lives.HasMood(l, lives.MoodComforts))
	noteSeat(lvl, lounge, l, lives.Now())
	assert.True(t, lives.HasMood(l, lives.MoodComforts))

	_, l2 := person(lvl, "Bo", 1, 2)
	placeFixture(t, lvl, "view_port", 15, 5+lives.Get().Places.ComfortReach)
	noteSeat(lvl, bench, l2, lives.Now())
	assert.True(t, lives.HasMood(l2, lives.MoodComforts), "free time by a view port")

	// The rec room's value adds to free time's, so a rec seat is better
	// than a bench.
	r := lives.Get().Mood.Reasons
	assert.Greater(t, r[lives.MoodRecRoom].Value, 0)
	assert.Greater(t, r[lives.MoodAteInMess].Value, 0)
}

// A free person goes to a rec seat before a nearer bench unless the rec
// seat is rec_prefer or more tiles further.
func TestNearestSeatPrefersRec(t *testing.T) {
	lvl := placesLevel(t)
	prefer := lives.Get().Places.RecPrefer
	e, l := person(lvl, "Ana", 1, 10)
	bench := placeFixture(t, lvl, "bench", 3, 10)
	rec := placeFixture(t, lvl, "card_table", 3+prefer-1, 10)
	assert.Equal(t, rec, nearestSeat(lvl, e, l, 1, 10, 0))
	lvl.RemoveEntity(rec)
	placeFixture(t, lvl, "card_table", 3+prefer, 10)
	assert.Equal(t, bench, nearestSeat(lvl, e, l, 1, 10, 0))
}

// Free time passes over a seat whose only route starts through a wall
// beside them (two walls thick, so they are never within reach of it): the
// route was dropped with its refused first step, before the check for a
// route through a solid tile saw it, and they stood the evening facing the
// wall (farmers by choice, 2026-12-13: a Farmer left beside the hull wall
// behind the start room's table). The bench they can walk to is had.
func TestFreeTimePassesOverSeatBehindAWall(t *testing.T) {
	lvl := placesLevel(t)
	for x := 1; x <= 5; x++ {
		for y := 3; y <= 7; y++ {
			if x != 3 || y != 5 {
				setWall(lvl, x, y, 0)
			}
		}
	}
	walled := placeFixture(t, lvl, "bench", 3, 5)
	open := placeFixture(t, lvl, "bench", 6, 12)
	e, l := person(lvl, "Ana", 6, 5)
	e.AddComponent(&components.WorkerComponent{})
	require.Equal(t, walled, nearestSeat(lvl, e, l, 6, 5, 0), "the walled bench is the nearer")
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	for i := 0; i < 20; i++ {
		fspath.ResetFrameCounter()
		spendFreeTime(lvl, e, l, lives.Now())
	}
	assert.Contains(t, l.SeatsOut, [3]int{3, 5, 0}, "the bench behind the wall is not passed over")
	opc := open.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	assert.LessOrEqual(t, max(abs(pc.GetX()-opc.GetX()), abs(pc.GetY()-opc.GetY())), 1, "not at the open bench: at %d,%d", pc.GetX(), pc.GetY())
	assert.Positive(t, l.FreeTicks, "no free time counted at the open bench")
}
