package game

import (
	"sort"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Maturing (docs/brainstorm/hive_rework_plan.md, b). A mature order walks a
// unit onto a tile, where it becomes a pod (a deploy whose request names the
// type it matures into: workerai.handleDeployTask). Workers feed the pod its
// target's cost (a feed_station craft, hive_pod_<type>, ordered by the
// director's pods rung); fed, it ripens for the target's mature_ticks and the
// unit emerges on the pod's tile as the new type, with its stable id. A pod
// killed loses the unit; a pod cancelled gives it back as it was, with what
// was fed dropped on the tile.

func init() { workerai.OnStationFed = onStationFed } // the shield's repair too (shield.go)

// settlementDoctrine is the doctrine of settlement name's people, nil for
// the player's colony or an unknown one.
func settlementDoctrine(name string) *campaign.Doctrine {
	key := doctrineOfSettlement(name)
	if key == "" {
		return nil
	}
	return campaign.LoadFactionData().Doctrine(key)
}

// settlementKnows is the doctrine's research entries settlement name knows
// (its own techs, or the campaign's for a player's race settlement).
func settlementKnows(d *campaign.Doctrine, name string) []string {
	var out []string
	if st := settlement.Settlements[name]; st != nil {
		out = append(out, st.KnownTechs...)
	}
	if workerai.KnowsTech != nil {
		for _, r := range d.Research {
			if workerai.KnowsTech(name, r.ID) && !containsStr(out, r.ID) {
				out = append(out, r.ID)
			}
		}
	}
	return out
}

// typeCount is how many bodies of type typ settlement name has on level:
// its workers of the type, its pods maturing into it and its units walking
// to a pod for it.
func typeCount(level *world.Level, name, typ string) int {
	n := 0
	for _, e := range settlementWorkers(level, name) {
		k := components.KinOf(e)
		if k == nil {
			continue
		}
		if into := maturingInto(e); into != "" {
			if into == typ {
				n++
			}
			continue
		}
		if k.Type == typ {
			n++
		}
	}
	for _, e := range hivePods(level, name) {
		if components.PodOf(e).Into == typ {
			n++
		}
	}
	return n
}

// maturingInto is the type a worker is walking to a pod to mature into, ""
// for none.
func maturingInto(e *ecs.Entity) string {
	if e == nil || !e.HasComponent(components.Worker) {
		return ""
	}
	t := e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask
	if t == nil || t.Completed {
		return ""
	}
	if r, ok := t.Data.(task_requests.DeployRequest); ok {
		return r.Into
	}
	return ""
}

// canMatureHere reports why worker may not mature into into at (x, y, z),
// "" when it may.
func canMatureHere(level *world.Level, worker *ecs.Entity, into string, x, y, z int) string {
	if worker == nil || !worker.HasComponent(components.Worker) || !worker.HasComponent(components.Settlement) {
		return "not a unit"
	}
	if workerai.IsRooted(worker) {
		return "rooted"
	}
	k := components.KinOf(worker)
	name := worker.GetComponent(components.Settlement).(*components.SettlementComponent).Name
	d := settlementDoctrine(name)
	if k == nil || d == nil || d.Settlement == nil || d.Settlement.Pod == nil {
		return "does not mature"
	}
	if !d.CanMature(k.Type, into, settlementKnows(d, name), typeCount(level, name, into)) {
		return "cannot mature into that yet"
	}
	if level != nil && !workerai.DeployFloorOK(level, x, y, z, d.Settlement.Pod.Floor) {
		return "needs lichen" // DRAFT
	}
	return ""
}

// orderMature sets worker to walk onto (x, y, z) and go into a pod there,
// to emerge as into (hive_rework_plan.md, b): refused when its type has no
// such edge, the target's research is unknown, or the tile is off the pod's
// floor. The task, or nil.
func orderMature(level *world.Level, worker *ecs.Entity, into string, x, y, z int) *task.Task {
	if canMatureHere(level, worker, into, x, y, z) != "" {
		return nil
	}
	name := worker.GetComponent(components.Settlement).(*components.SettlementComponent).Name
	pod := settlementDoctrine(name).Settlement.Pod
	t := orderDeploy(level, worker, x, y, z, pod.Blueprint, pod.Floor, pod.Ticks)
	if t == nil {
		return nil
	}
	r := t.Data.(task_requests.DeployRequest)
	r.Into = into
	t.Data = r
	return t
}

// hivePods is settlement name's standing pods on level, in place order.
func hivePods(level *world.Level, name string) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || e.HasComponent(rlcomponents.Dead) || components.PodOf(e) == nil {
				continue
			}
			if k := components.KinOf(e); k != nil && k.Settlement == name {
				out = append(out, e)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return lessPos(out[i], out[j]) })
	return out
}

// orderPodFeed posts pod's feed into st's queue unless one is open there
// (orderCraft takes one order a station).
func orderPodFeed(d *campaign.Doctrine, st *settlement.Settlement, podE *ecs.Entity) bool {
	pod := components.PodOf(podE)
	for _, key := range d.Settlement.Units {
		r, ok := crafting.GetRecipe(key)
		if !ok || !r.FeedStation || r.KinType != pod.Into {
			continue
		}
		known := func(k string) bool { return workerai.KnowsTech == nil || workerai.KnowsTech(st.Name, k) }
		return orderCraft(st, d.Settlement, known, key, podE)
	}
	return false
}

// onPodFed ripens a pod its feed craft finished at: fed, its ripening set to
// its target's maturing time, its sprite the fed one.
func onPodFed(level *world.Level, station *ecs.Entity, recipe crafting.Recipe) {
	pod := components.PodOf(station)
	k := components.KinOf(station)
	if pod == nil || k == nil || pod.Fed {
		return
	}
	d := settlementDoctrine(k.Settlement)
	if d == nil || d.Types[pod.Into] == nil {
		return
	}
	pod.Fed = true
	pod.Ripen = max(d.Types[pod.Into].MatureTicks, 1)
	pod.Cost = map[string]int{}
	for r, n := range recipe.Cost {
		pod.Cost[r] = n
	}
	if dp := d.Settlement.Pod; dp != nil && dp.FedDX != 0 && station.HasComponent(components.Appearance) {
		station.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteX += dp.FedDX
	}
}

// podFeedEvery is how often (ticks) an unfed pod with no feed order posts
// one.
const podFeedEvery = 30

// stepHivePods ripens settlement st's fed pods one tick (a ripe one opens
// and its unit emerges as the type it matured into); every podFeedEvery
// ticks an unfed pod with no feed order in the settlement's queue posts its
// own (its feed_station recipe at the pod), so a pod ripens whoever ordered
// it and whatever the player has taken over: "workers take the biomass to
// it".
func stepHivePods(level *world.Level, d *campaign.Doctrine, st *settlement.Settlement, tick int) {
	for _, e := range hivePods(level, st.Name) {
		pod := components.PodOf(e)
		if !pod.Fed {
			if tick%podFeedEvery == 0 {
				orderPodFeed(d, st, e)
			}
			continue
		}
		pod.Ripen--
		if pod.Ripen <= 0 {
			emergeFromPod(level, e, pod.Into)
		}
	}
}

// emergeFromPod opens pod: its unit comes out on the pod's tile as typ, a
// worker of the pod's settlement and presence with the unit's stable id.
// The new body, or nil.
func emergeFromPod(level *world.Level, podE *ecs.Entity, typ string) *ecs.Entity {
	pod, k := components.PodOf(podE), components.KinOf(podE)
	pc, ok := entityPos(podE)
	if pod == nil || k == nil || !ok {
		return nil
	}
	d := settlementDoctrine(k.Settlement)
	if d == nil {
		return nil
	}
	bp := crewBlueprint(d, typ)
	if bp == "" {
		return nil
	}
	faction := ""
	if podE.HasComponent(rlcomponents.Description) {
		faction = podE.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction
	}
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	level.RemoveEntity(podE)
	e, err := spawnFactionWorker(level, bp, k.Settlement, faction, x, y, z)
	if err != nil {
		return nil
	}
	enrolHiveWorker(e, k.Settlement)
	if faction != "" && e.HasComponent(rlcomponents.Description) {
		e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction = faction
	}
	factory.ApplyType(e, typ, k.Presence)
	seedHostility(e, d, false)
	if pod.ID != "" {
		e.AddComponent(&components.StableIDComponent{ID: pod.ID})
	}
	return e
}

// cancelPod gives a pod's unit back as it was (the type it went in as) on
// the pod's tile; what a fed pod was fed is dropped there. The unit, or nil.
func cancelPod(level *world.Level, podE *ecs.Entity) *ecs.Entity {
	pod := components.PodOf(podE)
	pc, ok := entityPos(podE)
	if pod == nil || !ok {
		return nil
	}
	x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
	var drop map[string]int
	if pod.Fed {
		drop = pod.Cost
	}
	e := emergeFromPod(level, podE, pod.From)
	keys := make([]string, 0, len(drop))
	for r := range drop {
		keys = append(keys, r)
	}
	sort.Strings(keys)
	for _, r := range keys {
		it, err := factory.Create(r, x, y, z)
		if err != nil {
			continue
		}
		if it.HasComponent(components.Material) {
			it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = drop[r]
		}
		level.AddEntity(it)
	}
	return e
}
