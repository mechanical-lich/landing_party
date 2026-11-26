package director

import (
	"fmt"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The reforge rung (autonz_materials_plan.md, "Reforging"): as the network
// finds ore, its flesh and mixed bodies are reforged toward metal, one at a
// time, from ore beyond the print_materials reserve.

// forgetReforges drops reforge orders that are done or dead.
func (d *Director) forgetReforges() {
	out := d.reforges[:0]
	for _, t := range d.reforges {
		if !t.Completed && t.InProgress {
			out = append(out, t)
		}
	}
	d.reforges = out
}

// siteDoctrine is the doctrine with materials whose units the site prints,
// nil for none.
func siteDoctrine(s *Site) *campaign.Doctrine {
	for _, key := range s.Doctrine.Units {
		if dc := campaign.MaterialDoctrineOfRecipe(key); dc != nil {
			return dc
		}
	}
	return nil
}

// reforgeable reports whether a body's current task may give way to a
// reforge: none, a queued job, or a walk or post (a bound deploy, attack,
// reforge or a print it is working is kept).
func reforgeable(t *task.Task) bool {
	if t == nil {
		return true
	}
	switch t.Action {
	case task_requests.ReforgeAction, task_requests.DeployAction, task_requests.AttackAction, task_requests.CraftAction:
		return false
	case task_requests.MoveAction:
		return true
	}
	return !t.Escalated
}

// reforge is the reforge rung: with no reforge out, the fleshiest body whose
// next step the free stock covers with the reserve left is sent. It reports
// whether it gave an order.
func (d *Director) reforge(s *Site, snap *snapshot, tick int) bool {
	d.forgetReforges()
	dc := siteDoctrine(s)
	if dc == nil || len(d.reforges) > 0 {
		return false
	}
	var reserve map[string]int
	if cfg := s.config(); cfg != nil && cfg.PrintMaterials != nil {
		reserve = cfg.PrintMaterials.Reserve
	}
	index := map[string]int{}
	for i, k := range dc.Materials.Kinds {
		index[k.ID] = i
	}
	type cand struct {
		e    *ecs.Entity
		rank int
	}
	var cands []cand
	for _, e := range snap.colonists {
		k := components.KinOf(e)
		if k == nil || k.Type == "" || dc.NextMaterial(k.Material) == "" || !reforgeable(busy(e)) {
			continue
		}
		m := k.Material
		if m == "" {
			m = dc.BaseMaterial()
		}
		cands = append(cands, cand{e, index[m]})
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].rank > cands[j].rank })
	for _, c := range cands {
		k := components.KinOf(c.e)
		to := dc.NextMaterial(k.Material)
		cost, _, _, station, ok := dc.Reforge(k.Type, k.Material, to)
		if !ok || snap.stations[station] == nil {
			continue
		}
		fits := true
		for r, n := range cost {
			fits = fits && snap.free[r] >= n+reserve[r]
		}
		if !fits || !snap.afford(cost) {
			continue
		}
		t := s.Orders.Reforge(c.e)
		if t == nil {
			for r, n := range cost {
				snap.free[r] += n // not given: the promise back
			}
			continue
		}
		d.reforges = append(d.reforges, t)
		d.note("reforge:"+to, fmt.Sprintf("reforge %s to %s", k.Type, to), tick)
		return true
	}
	return false
}
