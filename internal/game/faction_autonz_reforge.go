package game

import (
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// Reforging (autonz_materials_plan.md, "Reforging"): a body steps one
// material toward metal (flesh to mixed, mixed to metal) at the station that
// prints its type, paying the body ore its biomass gives way to and getting
// the biomass back. The player orders it with the Reforge order; the
// director's reforge rung does it with ore beyond its reserve.

// reforgePlan is what reforging e one step takes: the material it becomes,
// the cost and refund, the work and its station's id; ok false when e is not
// a typed body of a doctrine that reforges, or is already metal.
func reforgePlan(e *ecs.Entity) (to string, cost, refund map[string]int, work int, station string, ok bool) {
	if e == nil {
		return "", nil, nil, 0, "", false
	}
	d := campaign.LoadFactionData().Doctrine(bodyDoctrine(e))
	k := components.KinOf(e)
	if d == nil || k == nil || k.Type == "" {
		return "", nil, nil, 0, "", false
	}
	to = d.NextMaterial(k.Material)
	if to == "" {
		return "", nil, nil, 0, "", false
	}
	cost, refund, work, station, ok = d.Reforge(k.Type, k.Material, to)
	return to, cost, refund, work, station, ok
}

// nearestStation is the crafting station with id nearest e on level, nil
// for none.
func nearestStation(level *world.Level, id string, e *ecs.Entity) *ecs.Entity {
	pc, ok := entityPos(e)
	if level == nil || !ok {
		return nil
	}
	var best *ecs.Entity
	bestD := -1
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, s := range list {
			if s == nil || !s.HasComponent(components.CraftingStation) ||
				s.GetComponent(components.CraftingStation).(*components.CraftingStationComponent).StationID != id {
				continue
			}
			sp, ok := entityPos(s)
			if !ok || sp.GetZ() != pc.GetZ() {
				continue
			}
			if d := max(absI(sp.GetX()-pc.GetX()), absI(sp.GetY()-pc.GetY())); bestD < 0 || d < bestD {
				best, bestD = s, d
			}
		}
	}
	return best
}

// orderReforge sets worker to reforge itself one step now, dropping what it
// was doing (the task re-queued); nil when it cannot (already metal, no
// station standing).
func orderReforge(level *world.Level, worker *ecs.Entity) *task.Task {
	if worker == nil || !worker.HasComponent(components.Worker) {
		return nil
	}
	to, cost, refund, work, stationID, ok := reforgePlan(worker)
	if !ok {
		return nil
	}
	st := nearestStation(level, stationID, worker)
	if st == nil {
		return nil
	}
	sp, _ := entityPos(st)
	wc := worker.GetComponent(components.Worker).(*components.WorkerComponent)
	if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
		wc.CurrentTask.ReQueue()
	}
	t := &task.Task{Action: task_requests.ReforgeAction, X: sp.GetX(), Y: sp.GetY(), Z: sp.GetZ(), Escalated: true,
		Data: task_requests.ReforgeRequest{StationX: sp.GetX(), StationY: sp.GetY(), StationZ: sp.GetZ(),
			To: to, Cost: cost, Refund: refund, Delivered: map[string]int{}, Required: work}}
	t.Start()
	wc.CurrentTask = t
	wc.LastTaskAction = t.Action
	return t
}

func (o settlementOrders) Reforge(worker *ecs.Entity) *task.Task {
	return orderReforge(o.level, worker)
}

// reforgeAt is the Reforge order: the player's unit on the clicked tile is
// sent to reforge one step toward metal.
func (s *MainState) reforgeAt(x, y, z int) bool {
	if s.level == nil {
		return false
	}
	var unit *ecs.Entity
	for _, e := range settlementWorkers(s.level, s.colonyName()) {
		if pc, ok := entityPos(e); ok && pc.GetX() == x && pc.GetY() == y && pc.GetZ() == z {
			unit = e
			break
		}
	}
	if unit == nil {
		message.PostMessage("Orders", "Click one of your units to reforge it.") // DRAFT
		return false
	}
	if _, _, _, _, _, ok := reforgePlan(unit); !ok {
		message.PostMessage("Orders", "That unit is already all metal.") // DRAFT
		return false
	}
	if orderReforge(s.level, unit) == nil {
		message.PostMessage("Orders", "There is no station here to reforge it at.") // DRAFT
		return false
	}
	message.PostMessage("Orders", "Sent to be reforged.") // DRAFT
	return true
}
