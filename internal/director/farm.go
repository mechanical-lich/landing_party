package director

import (
	"math"
	"math/rand"
	"sort"
	"strconv"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The farming rung (farming_plan.md, stage 4; docs/developer/farming.md,
// "The director farms"): a colony run by the director farms where its site
// lets it. Where a food crop grows at its centre and is found wild within
// reach (or its seed is held), it researches the crop tech, forages seed
// and builds plots; the plots pick their crop from the seed held, and its
// Farmers sow, tend and harvest them as the player's do. Where a kept
// species turns up wild within reach, it researches the animal tech, lays a
// fenced pen with a gate and a trough, and catches animals into it while
// the stores hold feed for them. Nothing here is drawn from a shared random
// source: every pick is the nearest, ties by place and blueprint.

// FarmSite is what the farming rung asks the game about the site (nil: the
// rung does nothing).
type FarmSite struct {
	// Grows reports whether crop grows in a plot at (x, y) on the centre's
	// level.
	Grows func(crop *lives.CropSpecies, x, y int) bool
	// Ground reports open natural ground at (x, y) on the centre's level
	// (a pen's, so a large animal's pen stands on it).
	Ground func(x, y int) bool
	// Pen is the pen round trough: the room left in it, and "" when it is
	// one, else why not.
	Pen func(trough *ecs.Entity) (roomLeft int, why string)
	// CatchWhy is why animal cannot be caught here ("" when it can);
	// Catch orders it caught.
	CatchWhy func(animal *ecs.Entity) string
	Catch    func(animal *ecs.Entity) bool
	// Slaughter orders a kept animal slaughtered (the owner, 2026-12-20: a
	// directed colony may slaughter its surplus).
	Slaughter func(animal *ecs.Entity) bool
}

// farm runs the farming rung; it spends from budget and reports whether it
// left a build open (as a build rung does, so the dig rung waits).
func (d *Director) farm(s *Site, cfg *campaign.DoctrineDirector, snap *snapshot, f *campaign.DirectorFarm, rng *rand.Rand, budget *int, tick int) {
	if s.Farm == nil || f == nil || !snap.people() {
		return
	}
	crops := d.farmCrops(s, snap, f)
	if len(crops) > 0 {
		if !has(s.Known, f.CropTech) {
			d.farmResearch(s, snap, f, f.CropTech, rng, budget, tick)
			return
		}
		d.forageSeed(s, snap, f, crops, tick)
		if d.buildPlots(s, cfg, snap, f, crops, rng, budget, tick) {
			return // the plots first: animals eat what they grow
		}
	}
	if f.AnimalTech == "" || f.Trough == "" {
		return
	}
	if len(d.wildAnimals(s, f, true)) == 0 {
		return // nothing here to keep
	}
	if !has(s.Known, f.AnimalTech) {
		if t, ok := research.GetTech(f.AnimalTech); ok && t.RequiresTech != "" && !has(s.Known, t.RequiresTech) {
			d.farmResearch(s, snap, f, t.RequiresTech, rng, budget, tick)
			return
		}
		d.farmResearch(s, snap, f, f.AnimalTech, rng, budget, tick)
		return
	}
	d.pen(s, snap, f, budget, tick)
}

// farmCrop is a food crop the site can farm: it grows at the centre, and
// its seed is held or its wild plant stands within reach.
type farmCrop struct {
	c    *lives.CropSpecies
	held int
	wild []*ecs.Entity // the wild plants within reach, nearest first
}

// farmCrops is the food crops the site can farm, in data order.
func (d *Director) farmCrops(s *Site, snap *snapshot, f *campaign.DirectorFarm) []farmCrop {
	var out []farmCrop
	for i := range lives.Get().Farm.Crops {
		c := &lives.Get().Farm.Crops[i]
		if c.PerMeal <= 0 || s.Farm.Grows == nil || !s.Farm.Grows(c, s.CX, s.CY) {
			continue // not food, or not here
		}
		fc := farmCrop{c: c, held: snap.stock[c.Seed] + snap.carried[c.Seed], wild: d.near(s, f.Reach, func(e *ecs.Entity) bool {
			return e.Blueprint == c.Wild && components.GatheredOf(e) == nil && !e.HasComponent(rlcomponents.Dead)
		})}
		if fc.held > 0 || len(fc.wild) > 0 {
			out = append(out, fc)
		}
	}
	return out
}

// near is the entities on the centre's level within r of the centre that
// match, nearest first (ties by place and blueprint).
func (d *Director) near(s *Site, r int, match func(*ecs.Entity) bool) []*ecs.Entity {
	type cand struct {
		e    *ecs.Entity
		dist int
	}
	var cands []cand
	for _, list := range [][]*ecs.Entity{s.Level.Entities, s.Level.StaticEntities} {
		for _, e := range list {
			if e == nil || !match(e) {
				continue
			}
			x, y, z, ok := pos(e)
			if !ok || z != s.CZ {
				continue
			}
			if dist := cheb(x-s.CX, y-s.CY); dist <= r {
				cands = append(cands, cand{e, dist})
			}
		}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].dist != cands[j].dist {
			return cands[i].dist < cands[j].dist
		}
		return less(cands[i].e, cands[j].e)
	})
	out := make([]*ecs.Entity, len(cands))
	for i, c := range cands {
		out[i] = c.e
	}
	return out
}

// farmResearch researches tech at the lab when nothing else is being
// researched; a cost the stores cannot cover is made (Make) first and held
// back from the other rungs meanwhile (the research walk keeps the lab, so
// a slow Refiner never stalls it; the rung sits above it, so the tech goes
// in when the lab is next free).
func (d *Director) farmResearch(s *Site, snap *snapshot, f *campaign.DirectorFarm, tech string, rng *rand.Rand, budget *int, tick int) {
	if has(s.Known, tech) || snap.research || snap.lab == nil {
		return
	}
	t, ok := research.GetTech(tech)
	if !ok || !s.Doctrine.CanResearch(tech) || t.RequiredInt > snap.maxInt {
		return
	}
	for k, v := range d.hold { // what this rung held back is its own
		snap.free[k] += min(v, snap.stock[k]+snap.carried[k])
	}
	d.hold = nil
	var short, make []string
	for _, item := range sortedKeys(t.Cost) {
		if snap.free[item] >= t.Cost[item] {
			continue
		}
		short = append(short, item)
		if _, ok := f.Make[item]; ok {
			make = append(make, item)
		}
	}
	if len(short) > 0 {
		// What this rung makes for the tech is held while it waits, so it is
		// not spent first (the food rung's protein bars). What nothing here
		// makes (metal) is held too, from the start, so the other rungs do
		// not spend the kit's last of it first; but only once the making can
		// go on (its station stands or is ordered): a colony that cannot build
		// the digester (short of metal for one) would otherwise keep metal
		// from its other rungs for nothing.
		making := true
		for _, item := range make {
			if r, ok := crafting.GetRecipe(f.Make[item]); ok && snap.stations[r.Station] == nil && snap.openBuild[r.Station] == 0 {
				making = false
			}
		}
		d.hold = map[string]int{}
		for k, v := range t.Cost {
			if _, ok := f.Make[k]; !ok && !making {
				continue
			}
			d.hold[k] = v
			snap.free[k] -= min(v, max(snap.free[k], 0))
		}
		if len(make) > 0 {
			d.farmMake(s, snap, f, make[0], t.Cost[make[0]], rng, budget, tick)
		}
		return
	}
	if *budget <= 0 || !snap.afford(t.Cost) {
		return
	}
	before := len(s.Tasks.GetTasks())
	if !s.Orders.Research(tech, snap.lab) {
		return
	}
	snap.research = true
	snap.consuming++
	*budget--
	d.watchNew(s, before, tick)
	d.note("research:"+tech, "farm research "+tech, tick)
}

// farmMake makes n of item by its Make recipe: its station built first,
// then one craft at a time while the stores cover the recipe.
func (d *Director) farmMake(s *Site, snap *snapshot, f *campaign.DirectorFarm, item string, _ int, rng *rand.Rand, budget *int, tick int) {
	key := f.Make[item]
	r, ok := crafting.GetRecipe(key)
	if !ok || !s.Doctrine.CanCraft(key) || *budget <= 0 || snap.openCraft[key] > 0 {
		return
	}
	station := snap.stations[r.Station]
	if station == nil {
		if snap.openBuild[r.Station] == 0 && d.build(s, d.cfg(s), snap, r.Station, rng, tick) {
			*budget--
		}
		return
	}
	if !snap.afford(r.Cost) {
		return
	}
	before := len(s.Tasks.GetTasks())
	if !s.Orders.Craft(key, station) {
		return
	}
	snap.consuming++
	*budget--
	d.watchNew(s, before, tick)
	d.note("craft:"+key, "farm make "+key+" for "+item, tick)
}

// forageSeed forages the nearest wild plants of the crops while the seed
// held is short of a sowing for every plot wanted (Forage open at once).
func (d *Director) forageSeed(s *Site, snap *snapshot, f *campaign.DirectorFarm, crops []farmCrop, tick int) {
	open := 0
	for _, t := range s.Tasks.GetTasks() {
		if !t.Completed && t.Action == task_requests.ForageAction && seedPlant(t) {
			open++
		}
	}
	want := d.plotsWanted(snap, f)
	held := 0
	for _, fc := range crops {
		held += fc.held
	}
	for _, fc := range crops {
		for _, e := range fc.wild {
			if open >= max(f.Forage, 1) || held+2*open >= want+2 {
				return
			}
			x, y, z, _ := pos(e)
			if snap.taskAt[[3]int{x, y, z}] || d.avoid[[3]int{x, y, z}] || snap.keepOff(s.Level, x, y, z) || !nearReach(snap, x, y) && cheb(x-s.CX, y-s.CY) <= d.cfg(s).Reach {
				continue
			}
			before := len(s.Tasks.GetTasks())
			if !s.Orders.Forage(x, y, z) {
				continue
			}
			snap.taskAt[[3]int{x, y, z}] = true
			open++
			d.watchNew(s, before, tick)
			d.note("forage:"+fc.c.Seed, "forage "+e.Blueprint+" for seed", tick)
		}
	}
}

// seedPlant reports a forage order on a wild crop plant.
func seedPlant(t *task.Task) bool {
	r, ok := t.Data.(task_requests.MineRequest)
	if !ok || r.Target == nil {
		return false
	}
	for _, c := range lives.Get().Farm.Crops {
		if r.Target.Blueprint == c.Wild {
			return true
		}
	}
	return false
}

// plotsWanted is how many plots the colony wants.
func (d *Director) plotsWanted(snap *snapshot, f *campaign.DirectorFarm) int {
	return max(f.MinPlots, int(math.Ceil(f.PlotsPerColonist*float64(len(snap.colonists)))))
}

// buildPlots orders a plot while fewer than wanted stand or are ordered and
// seed is held for one more; true when it left a plot order open.
func (d *Director) buildPlots(s *Site, cfg *campaign.DoctrineDirector, snap *snapshot, f *campaign.DirectorFarm, crops []farmCrop, rng *rand.Rand, budget *int, tick int) bool {
	if f.Plot == "" || !s.Doctrine.CanBuild(f.Plot) {
		return false
	}
	have := snap.built[f.Plot] + snap.openBuild[f.Plot]
	want := d.plotsWanted(snap, f)
	if have >= want {
		return snap.openBuild[f.Plot] > 0
	}
	held := 0
	for _, fc := range crops {
		held += fc.held
	}
	if held == 0 || *budget <= 0 {
		return snap.openBuild[f.Plot] > 0 || held == 0
	}
	x, y, ok := d.plotSite(s, cfg, snap, f, crops, rng)
	if !ok || !snap.afford(construction.GetBuildable(f.Plot).Cost) {
		return snap.openBuild[f.Plot] > 0
	}
	before := len(s.Tasks.GetTasks())
	if s.Orders.Build(f.Plot, x, y, s.CZ) {
		*budget--
		d.watchNew(s, before, tick)
		d.note("build:"+f.Plot, "build "+f.Plot+" at "+strconv.Itoa(x)+","+strconv.Itoa(y), tick)
		return true
	}
	return snap.openBuild[f.Plot] > 0
}

// plotSite is a site for a plot as a build rung finds one (siteFor), where
// a crop the colony holds seed of grows (a site's columns can be of more
// than one biome).
func (d *Director) plotSite(s *Site, cfg *campaign.DoctrineDirector, snap *snapshot, f *campaign.DirectorFarm, crops []farmCrop, rng *rand.Rand) (int, int, bool) {
	b := construction.GetBuildable(f.Plot)
	if b.RequiredTech != "" && !has(s.Known, b.RequiredTech) {
		return 0, 0, false
	}
	start := rng.Intn(8)
	for r := 1; r*2 <= cfg.Radius; r++ {
		var ring [][2]int
		for gx := -r; gx <= r; gx++ {
			for gy := -r; gy <= r; gy++ {
				if max(abs(gx), abs(gy)) == r {
					ring = append(ring, [2]int{s.CX + gx*2, s.CY + gy*2})
				}
			}
		}
		sort.Slice(ring, func(i, j int) bool {
			return ring[i][1] < ring[j][1] || ring[i][1] == ring[j][1] && ring[i][0] < ring[j][0]
		})
		for k := range ring {
			p := ring[(k+start)%len(ring)]
			grows := false
			for _, fc := range crops {
				grows = grows || fc.held > 0 && s.Farm.Grows(fc.c, p[0], p[1])
			}
			if grows && d.free(s, snap, f.Plot, b.IsEntity, p[0], p[1]) {
				return p[0], p[1], true
			}
		}
	}
	return 0, 0, false
}

// wildAnimals is the wild animals within reach a pen here could take
// (catchable now, or would be with a pen), nearest first; caught only
// those catchable now.
func (d *Director) wildAnimals(s *Site, f *campaign.DirectorFarm, any bool) []*ecs.Entity {
	return d.near(s, f.Reach, func(e *ecs.Entity) bool {
		if components.KeptOf(e) != nil || e.HasComponent(rlcomponents.Dead) || !e.HasComponent(rlcomponents.Health) ||
			lives.Get().Farm.AnimalByBlueprint(e.Blueprint) == nil {
			return false
		}
		if any {
			return true
		}
		return s.Farm.CatchWhy != nil && s.Farm.CatchWhy(e) == ""
	})
}

// ourTrough is the colony's trough (built, nearest the centre), nil for
// none; ordered: a trough build is open.
func (d *Director) ourTrough(s *Site, snap *snapshot, f *campaign.DirectorFarm) (*ecs.Entity, [2]int, bool) {
	for _, t := range s.Tasks.GetTasks() {
		if br, ok := t.Data.(task_requests.BuildRequest); ok && !t.Completed && br.Type == f.Trough && br.Z == s.CZ {
			return nil, [2]int{br.X, br.Y}, true
		}
	}
	for _, e := range d.near(s, f.Reach, func(e *ecs.Entity) bool {
		tr := components.TroughOf(e)
		return e.Blueprint == f.Trough && tr != nil && (tr.Owner == "" || tr.Owner == s.Colony)
	}) {
		x, y, _, _ := pos(e)
		return e, [2]int{x, y}, false
	}
	return nil, [2]int{}, false
}

// pen lays the colony's pen (its trough, then the fence round its ground
// and the gate in its top side), then catches animals into it.
func (d *Director) pen(s *Site, snap *snapshot, f *campaign.DirectorFarm, budget *int, tick int) {
	w, h := max(f.Pen[0], 2), max(f.Pen[1], 2)
	trough, at, ordered := d.ourTrough(s, snap, f)
	if trough == nil && !ordered {
		if *budget <= 0 {
			return
		}
		x0, y0, ok := d.penSite(s, snap, w, h)
		if !ok || !snap.afford(construction.GetBuildable(f.Trough).Cost) {
			return
		}
		before := len(s.Tasks.GetTasks())
		if s.Orders.Build(f.Trough, x0+w/2, y0+h/2, s.CZ) {
			*budget--
			d.watchNew(s, before, tick)
			d.note("build:"+f.Trough, "farm pen at "+strconv.Itoa(x0)+","+strconv.Itoa(y0), tick)
		}
		return
	}
	x0, y0 := at[0]-w/2, at[1]-h/2
	gx, gy := x0+w/2, y0-1
	for _, p := range penRing(x0, y0, w, h) {
		if *budget <= 0 {
			return
		}
		kind := f.Fence
		if p == [2]int{gx, gy} {
			kind = f.Gate
		}
		if snap.taskAt[[3]int{p[0], p[1], s.CZ}] || penEdge(s, p[0], p[1], kind) {
			continue // ordered, or closed already (a stuck fence is ordered again: the pen needs every tile)
		}
		if !snap.afford(construction.GetBuildable(kind).Cost) {
			return // the stores cover no more of it yet
		}
		before := len(s.Tasks.GetTasks())
		if s.Orders.Build(kind, p[0], p[1], s.CZ) {
			*budget--
			snap.taskAt[[3]int{p[0], p[1], s.CZ}] = true
			d.watchNew(s, before, tick)
			d.note("build:"+kind, "farm pen "+kind, tick)
		}
	}
	if trough == nil || s.Farm.Pen == nil {
		return
	}
	room, why := s.Farm.Pen(trough)
	if why != "" {
		return
	}
	if d.cull(s, f, room, tick) || room <= 0 {
		return
	}
	d.catch(s, snap, f, trough, tick)
}

// cull slaughters the surplus once the pen is full (no room for another of
// the smallest kind penned): one grown animal at a time, of the kind with
// the most grown, never below a breeding pair of a kind (the owner,
// 2026-12-20). True when a slaughter is open or was ordered.
func (d *Director) cull(s *Site, f *campaign.DirectorFarm, room, tick int) bool {
	if s.Farm.Slaughter == nil {
		return false
	}
	for _, t := range s.Tasks.GetTasks() {
		if !t.Completed && t.Action == task_requests.SlaughterAction {
			return true // one at a time
		}
	}
	ours := d.near(s, f.Reach, func(e *ecs.Entity) bool {
		k := components.KeptOf(e)
		return k != nil && k.Owner == s.Colony && !e.HasComponent(rlcomponents.Dead)
	})
	smallest := 0
	grown := map[string][]*ecs.Entity{}
	for _, e := range ours {
		k := components.KeptOf(e)
		sp := lives.Get().Farm.AnimalByID(k.Species)
		if sp == nil {
			continue
		}
		if smallest == 0 || sp.Room < smallest {
			smallest = sp.Room
		}
		if !k.Young && !k.Led {
			grown[k.Species] = append(grown[k.Species], e)
		}
	}
	if smallest == 0 || room >= smallest {
		return false // room for another yet
	}
	pick := ""
	for _, sp := range lives.Get().Farm.Animals { // data order breaks ties
		if len(grown[sp.ID]) > 2 && (pick == "" || len(grown[sp.ID]) > len(grown[pick])) {
			pick = sp.ID
		}
	}
	if pick == "" {
		return false
	}
	e := grown[pick][0] // the nearest the centre
	if !s.Farm.Slaughter(e) {
		return false
	}
	d.note("slaughter:"+e.Blueprint, "slaughter "+e.Blueprint, tick)
	return true
}

// penEdge reports that (x, y) already closes the pen: a wall, a fence, or
// a door (the gate) standing there.
func penEdge(s *Site, x, y int, kind string) bool {
	if !open(s.Level, x, y, s.CZ) {
		return true // a wall, or the fence tile laid
	}
	var buf []*ecs.Entity
	s.Level.GetEntitiesAt(x, y, s.CZ, &buf)
	for _, e := range buf {
		if e.HasComponent(rlcomponents.Door) || e.Blueprint == kind {
			return true
		}
	}
	return false
}

// penRing is the tiles round w x h ground whose corner is (x0, y0), top
// row first.
func penRing(x0, y0, w, h int) [][2]int {
	var out [][2]int
	for x := x0 - 1; x <= x0+w; x++ {
		out = append(out, [2]int{x, y0 - 1})
	}
	for y := y0; y < y0+h; y++ {
		out = append(out, [2]int{x0 - 1, y}, [2]int{x0 + w, y})
	}
	for x := x0 - 1; x <= x0+w; x++ {
		out = append(out, [2]int{x, y0 + h})
	}
	return out
}

// penSite is the corner of the nearest w x h natural ground (ring by ring
// out from the camp's radius) whose ring is free too, reachable, and whose
// fence cuts nobody off.
func (d *Director) penSite(s *Site, snap *snapshot, w, h int) (int, int, bool) {
	cfg := d.cfg(s)
	for r := cfg.Radius/2 + 2; r <= cfg.Reach; r++ {
		var ring [][2]int
		for gx := -r; gx <= r; gx++ {
			for gy := -r; gy <= r; gy++ {
				if max(abs(gx), abs(gy)) == r {
					ring = append(ring, [2]int{s.CX + gx, s.CY + gy})
				}
			}
		}
		sort.Slice(ring, func(i, j int) bool {
			return ring[i][1] < ring[j][1] || ring[i][1] == ring[j][1] && ring[i][0] < ring[j][0]
		})
		for _, c := range ring {
			if d.penFits(s, snap, c[0], c[1], w, h) {
				return c[0], c[1], true
			}
		}
	}
	return 0, 0, false
}

// penFits reports whether a pen of w x h ground at corner (x0, y0) can go
// there.
func (d *Director) penFits(s *Site, snap *snapshot, x0, y0, w, h int) bool {
	var buf []*ecs.Entity
	tiles := penRing(x0, y0, w, h)
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			tiles = append(tiles, [2]int{x, y})
		}
	}
	for _, t := range tiles {
		if !s.Level.InBounds(t[0], t[1], s.CZ) || !open(s.Level, t[0], t[1], s.CZ) || !snap.reach[t] ||
			snap.taskAt[[3]int{t[0], t[1], s.CZ}] || snap.blocked[t] || d.avoid[[3]int{t[0], t[1], s.CZ}] || snap.buildOff(s.Level, t[0], t[1], s.CZ) ||
			s.Farm.Ground != nil && !s.Farm.Ground(t[0], t[1]) {
			return false
		}
		buf = buf[:0]
		s.Level.GetEntitiesAt(t[0], t[1], s.CZ, &buf)
		for _, e := range buf {
			if lives.Get().Farm.AnimalByBlueprint(e.Blueprint) == nil && components.GatheredOf(e) == nil {
				return false // a plant, a structure, a body
			}
		}
	}
	blocked := map[[2]int]bool{}
	for k := range snap.blocked {
		blocked[k] = true
	}
	lost := 0
	for _, t := range penRing(x0, y0, w, h) {
		blocked[t] = true
		lost++
	}
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			blocked[[2]int{x, y}] = true // the pen's ground is reached through its gate
			lost++
		}
	}
	return len(reachableExcept(s, d.cfg(s), snap.colonists, blocked)) >= len(snap.reach)-lost
}

// catch orders the nearest catchable animal caught while the stores hold
// CatchFeed feed for each animal penned and one more (Catch open at once).
func (d *Director) catch(s *Site, snap *snapshot, f *campaign.DirectorFarm, trough *ecs.Entity, tick int) {
	if s.Farm.Catch == nil {
		return
	}
	// A catch waits for a Farmer's shift, so it is not watched as other
	// orders are (StuckTicks is shorter than a night): one not done in a
	// day is called off, and its tile avoided.
	if d.catchSince == nil {
		d.catchSince = map[*task.Task]int{}
	}
	open := 0
	live := map[*task.Task]bool{}
	for _, t := range s.Tasks.GetTasks() {
		if t.Completed || t.Action != task_requests.CatchAction {
			continue
		}
		live[t] = true
		since, ok := d.catchSince[t]
		if !ok {
			continue // the player's, or another's
		}
		if tick-since > lives.TicksPerDay {
			d.avoid[[3]int{t.X, t.Y, t.Z}] = true
			s.Orders.Cancel(t)
			d.Cancelled++
			d.note("cancel:catch", "called off a catch", tick)
			continue
		}
		open++
	}
	for t := range d.catchSince {
		if !live[t] {
			delete(d.catchSince, t)
		}
	}
	penned := 0
	for _, e := range d.near(s, f.Reach, func(e *ecs.Entity) bool {
		k := components.KeptOf(e)
		return k != nil && k.Owner == s.Colony && !e.HasComponent(rlcomponents.Dead)
	}) {
		_ = e
		penned++
	}
	feed := 0
	for _, it := range lives.Get().Farm.Pens.Feed {
		feed += max(snap.free[it], 0)
	}
	for _, e := range d.wildAnimals(s, f, false) {
		if open >= max(f.Catch, 1) || feed < f.CatchFeed*(penned+open+1) {
			return
		}
		x, y, z, _ := pos(e)
		if d.avoid[[3]int{x, y, z}] {
			continue
		}
		before := len(s.Tasks.GetTasks())
		if !s.Farm.Catch(e) {
			continue
		}
		open++
		ts := s.Tasks.GetTasks()
		for _, t := range ts[min(before, len(ts)):] {
			d.catchSince[t] = tick
		}
		d.note("catch:"+e.Blueprint, "catch "+e.Blueprint, tick)
	}
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
