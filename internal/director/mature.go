package director

import (
	"fmt"
	"math"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The hive rework's rungs (docs/brainstorm/hive_rework_plan.md, b and i): a
// body matures by walking onto a tile and going into a pod there
// (Orders.Mature); each unfed pod orders its own feed (its feed_station
// recipe at the pod: the game's pod step), a fed pod ripens and the body
// emerges as the new type. The bodies a rung counts are the
// settlement's workers by type, its pods by the type they will be, and its
// workers walking to a pod by the type they go for.

// podsOf is the settlement's standing pods.
func podsOf(s *Site) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{s.Level.Entities, s.Level.StaticEntities} {
		for _, e := range list {
			if e == nil || e.HasComponent(rlcomponents.Dead) || components.PodOf(e) == nil {
				continue
			}
			if k := components.KinOf(e); k != nil && k.Settlement == s.Colony {
				out = append(out, e)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

// goingInto is the type a worker walks to a pod for, "" for none.
func goingInto(e *ecs.Entity) string {
	if t := busy(e); t != nil {
		if r, ok := t.Data.(task_requests.DeployRequest); ok {
			return r.Into
		}
	}
	return ""
}

// feedRecipe is the doctrine's feed recipe for a pod maturing into typ.
func feedRecipe(s *Site, typ string) (crafting.Recipe, bool) {
	for _, key := range s.Doctrine.Units {
		if r, ok := crafting.GetRecipe(key); ok && r.FeedStation && r.KinType == typ {
			return r, true
		}
	}
	return crafting.Recipe{}, false
}

// matureCount is the settlement's bodies by type (workers, pods by their
// target, walkers by theirs) and their total.
func matureCount(s *Site, snap *snapshot) (map[string]int, int) {
	count := map[string]int{}
	total := 0
	for _, e := range snap.colonists {
		k := components.KinOf(e)
		if k == nil || k.Type == "" {
			continue
		}
		typ := k.Type
		if into := goingInto(e); into != "" {
			typ = into
		}
		count[typ]++
		total++
	}
	for _, e := range podsOf(s) {
		count[components.PodOf(e).Into]++
		total++
	}
	return count, total
}

// owed is the feed the settlement's unfed pods and its walkers to a pod
// still need, by resource: promised before a new mature order is.
func owed(s *Site, snap *snapshot) map[string]int {
	out := map[string]int{}
	add := func(typ string) {
		if r, ok := feedRecipe(s, typ); ok {
			for k, v := range r.Cost {
				out[k] += v
			}
		}
	}
	for _, e := range podsOf(s) {
		if pod := components.PodOf(e); !pod.Fed {
			x, y, z, _ := pos(e)
			if !snap.taskAt[[3]int{x, y, z}] {
				add(pod.Into) // an open feed order has promised it already
			}
		}
	}
	for _, e := range snap.colonists {
		if into := goingInto(e); into != "" {
			add(into)
		}
	}
	return out
}

// mature is the mature rung: one order a pass (see campaign.DirectorMature).
func (d *Director) mature(s *Site, cfg *campaign.DoctrineDirector, snap *snapshot, m *campaign.DirectorMature, tick int) bool {
	if s.MatureOK == nil || s.Types == nil {
		return false
	}
	count, bodies := matureCount(s, snap)
	target := m.Type
	if target != "" {
		want := m.Min + int(math.Ceil(m.Share*float64(bodies)))
		if m.None {
			want = 1
		}
		if count[target] >= want {
			return false
		}
		if d.source(s, snap, target) == nil {
			return false
		}
	} else {
		total := 0.0
		keys := make([]string, 0, len(s.TypeMix))
		for k, v := range s.TypeMix {
			if len(m.Only) > 0 && !has(m.Only, k) {
				continue
			}
			keys = append(keys, k)
			total += v
		}
		sort.Strings(keys)
		all := 0.0
		for _, v := range s.TypeMix {
			all += v
		}
		best := math.Inf(-1)
		for _, k := range keys {
			if all <= 0 || d.source(s, snap, k) == nil {
				continue
			}
			if def := s.TypeMix[k]/all*float64(bodies) - float64(count[k]); def > 0 && def > best {
				best, target = def, k
			}
		}
		if target == "" {
			return false
		}
	}
	unit := d.source(s, snap, target)
	r, ok := feedRecipe(s, target)
	if unit == nil || !ok {
		return false
	}
	if role := roleOf(s, unit); m.Keep > 0 && role != "" {
		free := 0
		for _, e := range snap.colonists {
			if e != unit && roleOf(s, e) == role && goingInto(e) == "" {
				free++
			}
		}
		if free < m.Keep {
			return false // the last of its role stay out to feed the pods
		}
	}
	// The feed is promised when the pod is ordered: the pods before it and
	// a body's Reserve of food come first.
	due := owed(s, snap)
	for k, v := range r.Cost {
		if float64(snap.free[k]-due[k]-v) < m.Reserve*float64(bodies) {
			return false
		}
	}
	x, y, ok := d.podSite(s, cfg, snap, m, unit)
	if !ok {
		return false
	}
	from := components.KinOf(unit).Type
	if t := s.Orders.Mature(unit, target, x, y, s.CZ); t == nil {
		return false
	}
	snap.taskAt[[3]int{x, y, s.CZ}] = true
	d.note("mature:"+target, fmt.Sprintf("mature a %s into a %s at %d,%d (%d bodies)", from, target, x, y, bodies), tick)
	return true
}

// source is the idle body nearest the centre of a type that may mature
// into target now, nil for none.
func (d *Director) source(s *Site, snap *snapshot, target string) *ecs.Entity {
	var best *ecs.Entity
	bestD := 1 << 30
	for _, e := range snap.colonists {
		k := components.KinOf(e)
		if k == nil || k.Type == "" || !s.MatureOK(k.Type, target) {
			continue
		}
		if t := busy(e); t != nil && !(t.Action == task_requests.MoveAction && t.Data != task_requests.HoldHere) {
			continue // at work, holding (a shot by the spire), or already maturing
		}
		x, y, z, ok := pos(e)
		if !ok || z != s.CZ {
			continue
		}
		if dd := cheb(x-s.CX, y-s.CY); dd < bestD || dd == bestD && best != nil && less(e, best) {
			best, bestD = e, dd
		}
	}
	return best
}

// podSite is where unit's pod goes for m (see campaign.DirectorMature).
func (d *Director) podSite(s *Site, cfg *campaign.DoctrineDirector, snap *snapshot, m *campaign.DirectorMature, unit *ecs.Entity) (int, int, bool) {
	ux, uy, _, _ := pos(unit)
	switch m.Site {
	case "ring":
		ring := max(m.Ring, 2)
		// Spread the posts: the free tile on the ring farthest from the
		// other ranged bodies and pods, ties by position.
		var posts [][2]int
		for _, e := range snap.colonists {
			k := components.KinOf(e)
			if k != nil && (has(m.Only, k.Type) || k.Type == m.Type || has(m.Only, goingInto(e))) {
				x, y, _, _ := pos(e)
				posts = append(posts, [2]int{x, y})
			}
		}
		for _, e := range podsOf(s) {
			x, y, _, _ := pos(e)
			posts = append(posts, [2]int{x, y})
		}
		bx, by, bestD, found := 0, 0, -1, false
		for dy := -ring; dy <= ring; dy++ {
			for dx := -ring; dx <= ring; dx++ {
				if max(abs(dx), abs(dy)) != ring {
					continue
				}
				x, y := s.CX+dx, s.CY+dy
				if !d.podFree(s, snap, x, y, unit) {
					continue
				}
				near := 1 << 30
				for _, p := range posts {
					near = min(near, cheb(x-p[0], y-p[1]))
				}
				if near > bestD || near == bestD && (y < by || y == by && x < bx) {
					bx, by, bestD, found = x, y, near, true
				}
			}
		}
		return bx, by, found
	case "centre":
		return d.nearestPodTile(s, snap, s.CX, s.CY, cfg.Radius, unit, true)
	}
	return d.nearestPodTile(s, snap, ux, uy, 6, unit, false)
}

// nearestPodTile is the free pod tile nearest (cx, cy) within r (the centre
// itself allowed when centre is set), ties by position.
func (d *Director) nearestPodTile(s *Site, snap *snapshot, cx, cy, r int, unit *ecs.Entity, centre bool) (int, int, bool) {
	for dist := 0; dist <= r; dist++ {
		for dy := -dist; dy <= dist; dy++ {
			for dx := -dist; dx <= dist; dx++ {
				if max(abs(dx), abs(dy)) != dist {
					continue
				}
				x, y := cx+dx, cy+dy
				if (x != s.CX || y != s.CY || centre) && d.podFree(s, snap, x, y, unit) {
					return x, y, true
				}
			}
		}
	}
	return 0, 0, false
}

// podFree reports a tile a pod may stand on: open, of the pod's floor,
// reachable, with no order on it and nothing on it but unit itself.
func (d *Director) podFree(s *Site, snap *snapshot, x, y int, unit *ecs.Entity) bool {
	z := s.CZ
	if !s.Level.InBounds(x, y, z) || !open(s.Level, x, y, z) || snap.taskAt[[3]int{x, y, z}] || d.avoid[[3]int{x, y, z}] {
		return false
	}
	if !snap.reach[[2]int{x, y}] {
		return false
	}
	if len(s.PodFloor) > 0 && !has(s.PodFloor, floorName(s.Level, x, y, z)) {
		return false
	}
	var buf []*ecs.Entity
	s.Level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if e != unit && components.GatheredOf(e) == nil { // a stump: the pod clears it
			return false
		}
	}
	return true
}
