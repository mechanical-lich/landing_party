package path_test

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── radiation (radiation_avoidance_plan.md, section 1) ─────────────────────
//
// A walker with no protection from radiation routes round radiated ground,
// and crosses it by the least radiated tiles where it must; one holding
// radiation_resist or radiation_heal routes as before.

// openField is a w×h level of open floor on z 0.
func openField(w, h int) *world.Level {
	lvl := newLevel(w, h, 1)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			setWalkable(lvl, x, y, 0)
		}
	}
	return lvl
}

// irradiate sets the radiation of the column x from y0 to y1.
func irradiate(lvl *world.Level, x, y0, y1 int, r uint8) {
	for y := y0; y <= y1; y++ {
		tileAt(lvl, x, y, 0).Radiation = r
	}
}

// radiatedSteps is the route's radiated steps between its ends, as (x, y).
func radiatedSteps(lvl *world.Level, steps []int) [][2]int {
	var out [][2]int
	for i := 1; i < len(steps)-1; i++ {
		t := lvl.GetTilePtrIndex(steps[i])
		if t.Radiation > 0 {
			x, y, _ := t.Coords()
			out = append(out, [2]int{x, y})
		}
	}
	return out
}

func route(t *testing.T, lvl *world.Level, e *ecs.Entity, fx, fy, tx, ty int) []int {
	t.Helper()
	fspath.ResetFrameCounter()
	steps := fspath.GetPossiblePathForEntity(lvl, e, tileAt(lvl, fx, fy, 0), tileAt(lvl, tx, ty, 0), nil)
	require.NotNil(t, steps, "a route from %d,%d to %d,%d", fx, fy, tx, ty)
	return steps
}

// stripWithGap is a 21×11 field with a radiated wall of a strip at x 10,
// open only at y 10: the clean way round is twice as long as the straight.
func stripWithGap() *world.Level {
	lvl := openField(21, 11)
	irradiate(lvl, 10, 0, 9, 60)
	return lvl
}

func TestRadiationUnprotectedRoutesRound(t *testing.T) {
	lvl := stripWithGap()
	steps := route(t, lvl, &ecs.Entity{}, 2, 2, 18, 2)
	assert.Empty(t, radiatedSteps(lvl, steps), "the unprotected walker goes round by the gap")
}

func TestRadiationProtectedRoutesStraight(t *testing.T) {
	for _, skill := range []string{skills.RadiationResist, skills.RadiationHeal} {
		t.Run(skill, func(t *testing.T) {
			lvl := stripWithGap()
			steps := route(t, lvl, entityWithSkills(skill), 2, 2, 18, 2)
			assert.NotEmpty(t, radiatedSteps(lvl, steps), "a protected walker walks straight across")
			assert.Less(t, len(steps), 25, "and takes the short way")
		})
	}
}

// With no clean way, the unprotected walker crosses where the strip is
// weakest; a protected one crosses straight.
func TestRadiationUnprotectedCrossesWeakest(t *testing.T) {
	lvl := openField(21, 11)
	irradiate(lvl, 10, 0, 10, 200)
	tileAt(lvl, 10, 7, 0).Radiation = 20
	steps := route(t, lvl, &ecs.Entity{}, 2, 2, 18, 2)
	assert.Equal(t, [][2]int{{10, 7}}, radiatedSteps(lvl, steps), "crossed by the least radiated tile")

	steps = route(t, lvl, entityWithSkills(skills.RadiationResist), 2, 2, 18, 2)
	assert.Equal(t, [][2]int{{10, 2}}, radiatedSteps(lvl, steps), "the protected walker crosses straight")
}

// A long walk: the level's squared-distance heuristic would outweigh the
// strip's cost, so the route is searched again for the true least cost.
func TestRadiationUnprotectedRoundOnALongWalk(t *testing.T) {
	lvl := openField(130, 21)
	for x := 60; x <= 65; x++ {
		irradiate(lvl, x, 0, 17, 40)
	}
	steps := route(t, lvl, &ecs.Entity{}, 2, 5, 127, 5)
	assert.Empty(t, radiatedSteps(lvl, steps), "round the patch on a long walk too")
}

// Gear is read when the route is found: a radiation helmet put on gives a
// straight route, taken off a route round again.
func TestRadiationGearChangesNextRoute(t *testing.T) {
	lvl := stripWithGap()
	helmet := &ecs.Entity{Blueprint: "radiation_head"}
	helmet.AddComponent(&components.SkillsComponent{Skills: []string{skills.RadiationResist}})
	inv := &rlcomponents.InventoryComponent{}
	walker := &ecs.Entity{}
	walker.AddComponent(inv)

	assert.Empty(t, radiatedSteps(lvl, route(t, lvl, walker, 2, 2, 18, 2)), "unsuited: round")
	inv.Head = helmet
	assert.NotEmpty(t, radiatedSteps(lvl, route(t, lvl, walker, 2, 2, 18, 2)), "helmet on: straight")
	inv.Head = nil
	assert.Empty(t, radiatedSteps(lvl, route(t, lvl, walker, 2, 2, 18, 2)), "helmet off: round again")
}

// A face worked from beside it is reached from a clean side where it has one.
func TestRadiationUnprotectedWorksFromCleanSide(t *testing.T) {
	lvl := openField(21, 11)
	setWall(lvl, 10, 5, 0)
	tileAt(lvl, 9, 5, 0).Radiation = 60 // the side tried first
	steps := route(t, lvl, &ecs.Entity{}, 2, 5, 10, 5)
	assert.Empty(t, radiatedSteps(lvl, steps))
	x, y, _ := lvl.GetTilePtrIndex(steps[len(steps)-1]).Coords()
	assert.NotEqual(t, [2]int{9, 5}, [2]int{x, y}, "ends on a clean side of the face")
}

// Fliers, climbers and burrowers have their own graphs, with the same cost.
func TestRadiationOtherGraphs(t *testing.T) {
	for _, mode := range []string{fspath.FlyingSkill, fspath.SpacefaringSkill, fspath.ClimbingSkill} {
		t.Run(mode, func(t *testing.T) {
			lvl := stripWithGap()
			steps := route(t, lvl, entityWithSkills(mode), 2, 2, 18, 2)
			assert.Empty(t, radiatedSteps(lvl, steps), "unprotected: round")
			steps = route(t, lvl, entityWithSkills(mode, skills.RadiationHeal), 2, 2, 18, 2)
			assert.NotEmpty(t, radiatedSteps(lvl, steps), "protected: straight")
		})
	}
	t.Run(fspath.BurrowingSkill, func(t *testing.T) {
		lvl := newBurrowLevel(21, 11, 1, world.TKUnderground)
		irradiate(lvl, 10, 0, 9, 60)
		steps := route(t, lvl, entityWithSkills(fspath.BurrowingSkill), 2, 2, 18, 2)
		assert.Empty(t, radiatedSteps(lvl, steps), "unprotected: round")
		steps = route(t, lvl, entityWithSkills(fspath.BurrowingSkill, skills.RadiationResist), 2, 2, 18, 2)
		assert.NotEmpty(t, radiatedSteps(lvl, steps), "protected: straight")
	})
}

// A route for no one in particular (GetPossiblePath) does not shun it.
func TestRadiationPlainRouteUnchanged(t *testing.T) {
	lvl := stripWithGap()
	fspath.ResetFrameCounter()
	steps := fspath.GetPossiblePath(lvl, tileAt(lvl, 2, 2, 0), tileAt(lvl, 18, 2, 0), nil)
	require.NotNil(t, steps)
	assert.NotEmpty(t, radiatedSteps(lvl, steps))
}

func TestRadiationStepCostRises(t *testing.T) {
	assert.Zero(t, world.RadiationStepCost(0))
	assert.Less(t, world.RadiationStepCost(1), world.RadiationStepCost(40))
	assert.Less(t, world.RadiationStepCost(40), world.RadiationStepCost(255))
}
