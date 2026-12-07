package game

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The hive's photosynthesis pools (the hive's food; owner, 2026-12-06): a
// pool grown on lichen gathers biomass by the campaign clock, PerDay a day
// up to Cap; once CollectAt or more has gathered, a collect order goes on
// its owner's queue, which only a Pool Tender takes (its type's tasks): it
// walks to the pool, takes what has gathered and stores it in a Biomass
// Pool (workerai.handleCollectTask). Both live and in the background, as
// the vats.

// collectWork is the work steps a collecting takes.
const collectWork = 5

// stepPhotoPools brings the level's photosynthesis pools up to date and
// orders their collecting.
func (s *MainState) stepPhotoPools() {
	if s.level == nil || s.tick%farmEvery != 0 {
		return
	}
	now := gatherNow(s.level)
	for _, list := range [][]*ecs.Entity{s.level.StaticEntities, s.level.Entities} {
		for _, e := range list {
			p := components.PhotoPoolOf(e)
			if p == nil || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			growPhotoPool(p, now)
			if p.Owner == "" || p.Stored < float64(max(1, p.CollectAt)) {
				continue
			}
			if st := settlement.Settlements[p.Owner]; st != nil {
				queueCollect(st, e)
			}
		}
	}
}

// growPhotoPool adds what pool p has gathered since it was last brought up
// to date (now on the campaign clock), up to its cap.
func growPhotoPool(p *components.PhotoPoolComponent, now int) {
	if p.Last == 0 || now < p.Last {
		p.Last = now // grown, loaded or the clock set back: it gathers from now
		return
	}
	p.Stored += p.PerDay * float64(now-p.Last) / float64(lives.TicksPerDay)
	p.Last = now
	if p.Cap > 0 && p.Stored > float64(p.Cap) {
		p.Stored = float64(p.Cap)
	}
}

// queueCollect puts a collect order for pool on st's queue unless one is
// open there.
func queueCollect(st *settlement.Settlement, pool *ecs.Entity) {
	x, y, z, ok := entityXYZ(pool)
	if !ok {
		return
	}
	for _, t := range st.Tasks.GetTasks() {
		if !t.Completed && t.Action == task_requests.CollectAction && t.X == x && t.Y == y && t.Z == z {
			return
		}
	}
	st.Tasks.AddTask(&task.Task{Action: task_requests.CollectAction, X: x, Y: y, Z: z,
		Data: task_requests.CollectRequest{Required: collectWork}})
}
