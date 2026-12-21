package workerai

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/stretchr/testify/assert"
)

// A post job (ship stations, stage 2a) opens where one of its posts
// stands. Off the ship a Pilot the player set keeps the job and labours;
// one who chose it gives it up.
func TestPostJobOffTheShip(t *testing.T) {
	ground := newLevel(10, 10, 1)
	aboard := newLevel(10, 10, 1)
	helm := &ecs.Entity{Blueprint: "helm"}
	helm.AddComponent(&rlcomponents.PositionComponent{X: 5, Y: 5})
	aboard.AddEntity(helm)
	d := lives.Get()
	pilot := d.Job("pilot")
	if !assert.NotNil(t, pilot) || !assert.True(t, postJob(pilot)) {
		return
	}
	assert.True(t, jobOpen(aboard, pilot))
	assert.False(t, jobOpen(ground, pilot))

	set := &components.LifeComponent{Job: "pilot", JobSetBy: "player"}
	chose := &components.LifeComponent{Job: "pilot"}
	assert.True(t, jobHeld(ground, set), "the player's Pilot keeps the job on the ground")
	assert.False(t, jobHeld(ground, chose), "a Pilot by choice gives it up on the ground")
	assert.Equal(t, d.DefaultJob(), effectiveJob(ground, set).ID, "on the ground the Pilot labours")
	assert.Equal(t, "pilot", effectiveJob(aboard, set).ID)
}

// A person stands at one post: they staff one job, wholly as its own,
// half as cover.
func TestPostStaffCountsOnePost(t *testing.T) {
	old, oldHeld := lives.Now, lives.HeldHour
	lives.Now = func() int { return 1000 }
	t.Cleanup(func() { lives.Now, lives.HeldHour = old, oldHeld })
	lvl := newLevel(10, 10, 1)
	for x := 0; x < 10; x++ {
		for y := 0; y < 10; y++ {
			setWalkable(lvl, x, y, 0)
		}
	}
	for _, s := range []struct {
		bp   string
		x, y int
	}{{"helm", 4, 4}, {"navigation_table", 5, 4}, {"sensor_console", 6, 4}} {
		e := &ecs.Entity{Blueprint: s.bp}
		e.AddComponent(&rlcomponents.PositionComponent{X: s.x, Y: s.y})
		lvl.AddEntity(e)
	}
	nav := workerEntity(lvl, 5, 5, 0)
	nav.AddComponent(&rlcomponents.DescriptionComponent{Name: "Nav"})
	nav.AddComponent(&components.SettlementComponent{Name: "Ship"})
	l := &components.LifeComponent{Job: "navigator"}
	nav.AddComponent(l)
	wc := &components.WorkerComponent{Post: "helm", PostX: 4, PostY: 4}
	nav.AddComponent(wc)
	h := -1
	for i := 0; i < 24; i++ {
		if lives.PhaseAt("Nav", l, i) == lives.PhaseWork {
			h = i
			break
		}
	}
	lives.HeldHour = func() (int, bool) { return h, true }
	got := PostStaff(lvl, "Ship", 0.5)
	assert.Equal(t, 0.5, got["pilot"], "a Navigator at the helm covers it at half")
	assert.Equal(t, 0.0, got["navigator"], "and staffs nothing else, though beside the table")
	wc.Post, wc.PostX = "navigation_table", 5
	got = PostStaff(lvl, "Ship", 0.5)
	assert.Equal(t, 1.0, got["navigator"])
	assert.Equal(t, 0.0, got["pilot"])
}
