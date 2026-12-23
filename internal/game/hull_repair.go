package game

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Repair Hull (ship_combat_plan.md, stage 1, piece 2a): hull lost to hits is
// mended by order, on any ship of the player's, a claimed one's too. The
// order is a build (build.json hull_repair: its metal, its time) in the
// start room, a Labourer's work as every build; each mends repair_hull of
// the hull, and the next is put up until the hull is whole or the order is
// cancelled. Holes are Patch's, not this. Each also cleans its share of the
// scorches hits left on the deck, the last of them all.
//
// A ship with no hull left and not metal enough aboard for one order is
// mended without (build.json hull_repair_bare, ten times the work), once:
// with some hull she can travel, and the rest takes metal. The two are
// changed for one another as metal comes and goes (stepRepair).

// repairBuild is the build.json entry a Repair Hull order builds.
const repairBuild = "hull_repair"

// bareBuild is the entry of the order that takes no metal.
const bareBuild = "hull_repair_bare"

// repairTask is the Repair Hull order open aboard sh, nil for none.
func (sh *playerShip) repairTask() *task.Task {
	if sh == nil || sh.ms == nil || sh.ms.MainSettlement == nil {
		return nil
	}
	for _, t := range sh.ms.MainSettlement.Tasks.GetTasks() {
		if br, ok := t.Data.(task_requests.BuildRequest); ok && !t.Completed && (br.Type == repairBuild || br.Type == bareBuild) {
			return t
		}
	}
	return nil
}

// repairWhy is why sh's hull cannot be ordered mended ("" when it can).
func (wm *WorldManager) repairWhy(sh *playerShip) string {
	switch {
	case sh == nil || sh.ms == nil || sh.ms.MainSettlement == nil:
		return "there is no ship" // DRAFT
	case sh.rec.HullLost <= 0:
		return "the hull is whole" // DRAFT
	case wm.fighting(sh):
		return "not in the middle of a fight" // DRAFT
	case sh.repairTask() != nil:
		return "already ordered" // DRAFT
	}
	return ""
}

// orderRepairHull orders sh's hull mended; why not (DRAFT) when it cannot be.
func (wm *WorldManager) orderRepairHull(sh *playerShip) string {
	if why := wm.repairWhy(sh); why != "" {
		return why
	}
	x, y, z := sh.hull().Center()
	x, y, z = freeLandingTile(sh.level(), x, y, z)
	build := sh.repairKind()
	b := construction.GetBuildable(build)
	sh.ms.MainSettlement.Tasks.AddTask(&task.Task{
		Action: task_requests.BuildAction,
		Data:   task_requests.BuildRequest{X: x, Y: y, Z: z, Type: build, Required: b.BuildTime},
		X:      x, Y: y, Z: z,
	})
	return ""
}

// cancelRepairHull takes the order back; metal brought to it is left there.
func (sh *playerShip) cancelRepairHull() {
	if t := sh.repairTask(); t != nil {
		t.Complete()
		sh.ms.MainSettlement.Tasks.RemoveTask(t)
		br := t.Data.(task_requests.BuildRequest)
		workerai.DropDelivered(sh.level(), br.Delivered, br.X, br.Y, br.Z)
	}
}

// hullMended is workerai.HullMended: a Repair Hull order on level is done.
func (wm *WorldManager) hullMended(level *world.Level) {
	sh := wm.shipOfLevel(level)
	if sh == nil {
		return
	}
	if t := sh.repairTask(); t != nil {
		t.Complete() // this one, so the next can be put up
	}
	was := sh.rec.HullLost
	sh.rec.HullLost = max(sh.rec.HullLost-max(fightCfg().RepairHull, 1), 0)
	sh.cleanScorches(was)
	if sh.rec.HullLost == 0 {
		wm.report(sh, wm.shipWord(sh), "The hull is whole again.", false) // DRAFT
		return
	}
	wm.logShip(sh, "Hull mended: "+hullText(sh.rec)+".", false) // DRAFT
	wm.orderRepairHull(sh)
}

// repairKind is the order sh's hull is mended by now: the one that takes no
// metal only with no hull left and too little aboard for the other.
func (sh *playerShip) repairKind() string {
	if !sh.rec.Crippled() {
		return repairBuild
	}
	for bp, n := range construction.GetBuildable(repairBuild).Cost {
		if sh.aboard(bp) < n {
			return bareBuild
		}
	}
	return repairBuild
}

// aboard is how much of a material there is on sh: stored, carried, lying
// loose, or brought to the Repair Hull order already.
func (sh *playerShip) aboard(bp string) int {
	n := storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, bp)
	count := func(it *ecs.Entity) {
		if it == nil || it.Blueprint != bp {
			return
		}
		if m, ok := it.GetComponent(components.Material).(*components.MaterialComponent); ok {
			n += max(m.Quantity, 1)
		} else {
			n++
		}
	}
	for _, e := range sh.level().Entities {
		count(e)
		if e == nil {
			continue
		}
		if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok {
			for _, it := range inv.Bag {
				count(it)
			}
		}
	}
	if t := sh.repairTask(); t != nil {
		n += t.Data.(task_requests.BuildRequest).Delivered[bp]
	}
	return n
}

// stepRepair changes sh's open Repair Hull order for the other kind when
// metal has come aboard or run out: nothing is mended free with metal there.
func (wm *WorldManager) stepRepair(sh *playerShip) {
	if sh.rec == nil || sh.rec.HullLost <= 0 || sh.stationTicks%max(stationsCfg().SampleTicks, 1) != 0 {
		return
	}
	t := sh.repairTask()
	if t == nil || t.Data.(task_requests.BuildRequest).Type == sh.repairKind() {
		return
	}
	sh.cancelRepairHull()
	wm.orderRepairHull(sh)
}

// cleanScorches cleans the marks of hits off sh's deck in step with the
// hull mended: was hull lost before this order, none lost now leaves none.
func (sh *playerShip) cleanScorches(was int) {
	marks := map[string]bool{}
	for _, m := range gunsCfg().Marks {
		marks[m] = true
	}
	var on []*ecs.Entity
	for _, list := range [][]*ecs.Entity{sh.level().Entities, sh.level().StaticEntities} {
		for _, e := range list {
			if e != nil && marks[e.Blueprint] {
				on = append(on, e)
			}
		}
	}
	keep := 0
	if was > 0 {
		keep = (len(on)*sh.rec.HullLost + was - 1) / was
	}
	for _, e := range on[min(keep, len(on)):] {
		sh.level().RemoveEntity(e)
	}
}

// repairCostLine is what one order takes and gives (DRAFT).
func (sh *playerShip) repairCostLine() string {
	if sh.repairKind() == bareBuild {
		return fmt.Sprintf("Not metal enough aboard: slow work without mends %d", fightCfg().RepairHull) // DRAFT
	}
	return fmt.Sprintf("%s mends %d", repairCostText(construction.GetBuildable(repairBuild).Cost), fightCfg().RepairHull) // DRAFT
}

// hullText is a ship's hull, "84 of 100".
func hullText(s *campaign.Ship) string { return fmt.Sprintf("%d of %d", s.HullLeft(), s.FullHull()) }
