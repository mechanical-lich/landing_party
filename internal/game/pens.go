package game

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// Farming stage 3 (docs/brainstorm/farming_plan.md, "Animals";
// docs/developer/farming.md, "Stage 3"): pens. A pen is the ground a trough
// stands in, closed round by walls, fences and doors (no bigger than the
// pens' max_tiles, never open to the map's edge), with at least one pen gate
// in its edge. Kept animals live on its ground; the trough holds the pen's
// account (lives.PenStep). The pen step, from the live and the background
// step, brings each pen up to the campaign clock, has its young born, grown
// and starved, walks its animals about, and queues the Farmer's work.

// pen is one trough's pen as the level stands.
type pen struct {
	trough  *ecs.Entity
	x, y, z int
	// ground is the pen's tiles (the trough's own left out), in the order
	// the fill found them; in is the same as a set.
	ground [][2]int
	in     map[[2]int]bool
	// gates counts the pen gates in its edge; open the tiles of open,
	// natural ground (a large animal's need).
	gates int
	open  int
	// why is why it is not a pen ("" when it is).
	why string
}

// room is the pen's ground in tiles.
func (p *pen) room() int { return len(p.ground) }

// holds reports whether (x, y, z) is the pen's ground.
func (p *pen) holds(x, y, z int) bool { return p.why == "" && z == p.z && p.in[[2]int{x, y}] }

// penBlocked reports whether a pen's fill stops at (x, y, z): a solid or
// watery tile, nothing to stand on, or a solid entity (a door, a gate, a
// wall-like structure); isGate is a pen gate there.
func penBlocked(level *world.Level, x, y, z int, gate string) (blocked, isGate bool) {
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if e.HasComponent(rlcomponents.Door) { // a door or gate bounds the pen, on a fence tile or not
			return true, e.Blueprint == gate
		}
	}
	t := level.GetTilePtr(x, y, z)
	if t == nil || t.Floor.IsEmpty() {
		return true, false
	}
	if !t.Middle.IsEmpty() {
		def := world.TileDefinitions[t.Middle.Type]
		if def.Solid || def.Water {
			return true, false
		}
	}
	for _, e := range buf {
		// A solid structure bounds it; a body standing there (a person, an
		// animal) does not.
		if e.HasComponent(rlcomponents.Solid) && !e.HasComponent(rlcomponents.Item) && !e.HasComponent(rlcomponents.Initiative) {
			return true, false
		}
	}
	return false, false
}

// findPen fills out from trough's sides over the ground it can walk, up to
// the pens' max_tiles, and says whether that ground is a pen.
func findPen(level *world.Level, trough *ecs.Entity) *pen {
	x, y, z, ok := entityXYZ(trough)
	if !ok {
		return nil
	}
	rules := lives.Get().Farm.Pens
	p := &pen{trough: trough, x: x, y: y, z: z, in: map[[2]int]bool{}}
	w, h := level.GetWidth(), level.GetHeight()
	seen := map[[2]int]bool{{x, y}: true}
	gates := map[[2]int]bool{}
	queue := [][2]int{}
	push := func(cx, cy int) bool {
		c := [2]int{cx, cy}
		if seen[c] {
			return true
		}
		seen[c] = true
		if cx < 0 || cy < 0 || cx >= w || cy >= h {
			return false // off the map: open to its edge
		}
		blocked, gate := penBlocked(level, cx, cy, z, rules.Gate)
		if gate {
			gates[c] = true
		}
		if blocked {
			return true
		}
		if cx == 0 || cy == 0 || cx == w-1 || cy == h-1 {
			return false // open ground on the map's edge: open to it
		}
		queue = append(queue, c)
		return true
	}
	dirs := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for _, d := range dirs {
		if !push(x+d[0], y+d[1]) {
			p.why = "it is not closed in" // DRAFT
			return p
		}
	}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		p.ground = append(p.ground, c)
		p.in[c] = true
		if len(p.ground) > rules.MaxTiles {
			p.why = fmt.Sprintf("it is not closed in (more than %d tiles of ground)", rules.MaxTiles) // DRAFT
			return p
		}
		for _, d := range dirs {
			if !push(c[0]+d[0], c[1]+d[1]) {
				p.why = "it is not closed in" // DRAFT
				return p
			}
		}
	}
	p.gates = len(gates)
	switch {
	case len(p.ground) == 0:
		p.why = "there is no ground round the trough" // DRAFT
	case p.gates == 0:
		p.why = "it has no pen gate" // DRAFT
	}
	for _, c := range p.ground {
		if openGround(level, c[0], c[1], z) {
			p.open++
		}
	}
	return p
}

// openGround is natural ground on a site: a biome's column (the ship and a
// station have none) whose floor is still the ground the biome laid.
func openGround(level *world.Level, x, y, z int) bool {
	return level.GetBiome(x, y) != "" && naturalGround(level, x, y, z)
}

// takes says why p cannot keep an animal of species sp ("" when it can):
// a large animal needs a pen on open ground.
func (p *pen) takes(sp *lives.AnimalSpecies) string {
	if p.why != "" {
		return "the pen is not a pen: " + p.why // DRAFT
	}
	if !sp.Aboard && p.open*100 < lives.Get().Farm.Pens.OpenGround*p.room() {
		return "a " + speciesName(sp) + " needs a pen on a site's open ground" // DRAFT
	}
	return ""
}

// penCache keeps each level's pens for the tick they were found in, so a
// step's many questions fill each pen once.
var penCache = struct {
	sync.Mutex
	by map[*world.Level]penCacheEntry
}{by: map[*world.Level]penCacheEntry{}}

type penCacheEntry struct {
	tick uint64
	pens []*pen
}

// levelPens is the level's pens (every trough's, a pen or not), found
// afresh each tick.
func levelPens(level *world.Level) []*pen {
	if level == nil {
		return nil
	}
	penCache.Lock()
	defer penCache.Unlock()
	if c, ok := penCache.by[level]; ok && c.tick == level.Tick {
		return c.pens
	}
	var out []*pen
	for _, tr := range workerai.Troughs(level) {
		if p := findPen(level, tr); p != nil {
			out = append(out, p)
		}
	}
	if len(penCache.by) > 64 {
		penCache.by = map[*world.Level]penCacheEntry{} // levels come and go
	}
	penCache.by[level] = penCacheEntry{tick: level.Tick, pens: out}
	return out
}

// forgetPens drops the level's cached pens (a test that builds a fence in
// the middle of a tick).
func forgetPens(level *world.Level) {
	penCache.Lock()
	delete(penCache.by, level)
	penCache.Unlock()
}

// penAt is the pen whose ground holds (x, y, z), nil for none.
func penAt(pens []*pen, x, y, z int) *pen {
	for _, p := range pens {
		if p.holds(x, y, z) {
			return p
		}
	}
	return nil
}

// keptAnimals is the level's kept animals.
func keptAnimals(level *world.Level) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} { // a kept grazer stays in the static list (farming stage 4)
		for _, e := range list {
			if components.KeptOf(e) != nil && !e.HasComponent(rlcomponents.Dead) && e.HasComponent(rlcomponents.Position) {
				out = append(out, e)
			}
		}
	}
	return out
}

// penned is the kept animals standing on p's ground (not being carried).
func penned(level *world.Level, p *pen) []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range keptAnimals(level) {
		k := components.KeptOf(e)
		if x, y, z, ok := entityXYZ(e); ok && !k.Led && p.holds(x, y, z) {
			out = append(out, e)
		}
	}
	return out
}

// penAnimals is the account's view of animals.
func penAnimals(animals []*ecs.Entity) []lives.PenAnimal {
	f := &lives.Get().Farm
	out := make([]lives.PenAnimal, 0, len(animals))
	for _, e := range animals {
		k := components.KeptOf(e)
		out = append(out, lives.PenAnimal{Species: f.AnimalByID(k.Species), Young: k.Young})
	}
	return out
}

// speciesName is a kept animal's name, lower case ("critter").
func speciesName(sp *lives.AnimalSpecies) string {
	if sp == nil {
		return "animal"
	}
	return strings.ToLower(itemDisplayName(sp.Blueprint))
}

func init() {
	workerai.PenDest = penDest
	workerai.PenTakes = func(level *world.Level, animal *ecs.Entity, x, y, z int) bool {
		sp := workerai.SpeciesOf(animal)
		if sp == nil {
			return false
		}
		for _, p := range levelPens(level) {
			if p.holds(x, y, z) && p.takes(sp) == "" {
				return lives.PenRoomUsed(penAnimals(penned(level, p)))+sp.Room <= p.room()
			}
		}
		return false
	}
	workerai.OnPenFood = func(level *world.Level, item string, n int) {
		if lives.Now != nil {
			level.Food.NoteGrown(lives.Now()/lives.TicksPerDay, penMeals(item, float64(n)))
		}
	}
}

// penMeals is n units of an animal food in meals (the food line).
func penMeals(item string, n float64) float64 {
	u, ok := lives.Get().Farm.Pens.MealUnits[item]
	if !ok || u <= 0 {
		return 0
	}
	return n / u
}

// penDest is where an animal is carried: a tile of the nearest pen on its
// level that takes its kind and has room for it, beside the trough; why
// says why there is none.
func penDest(level *world.Level, animal *ecs.Entity) (int, int, int, string) {
	sp := workerai.SpeciesOf(animal)
	if sp == nil {
		return 0, 0, 0, "it cannot be kept" // DRAFT
	}
	pens := levelPens(level)
	if len(pens) == 0 {
		return 0, 0, 0, "there is no pen here" // DRAFT
	}
	ax, ay, _, _ := entityXYZ(animal)
	var best *pen
	bestD := 0
	why := ""
	for _, p := range pens {
		if w := p.takes(sp); w != "" {
			if why == "" {
				why = w
			}
			continue
		}
		used := lives.PenRoomUsed(penAnimals(penned(level, p)))
		if x, y, z, ok := entityXYZ(animal); ok && p.holds(x, y, z) && components.KeptOf(animal) != nil && !components.KeptOf(animal).Led {
			used -= sp.Room // already in it
		}
		if used+sp.Room > p.room() {
			why = "no pen has room for a " + speciesName(sp) // DRAFT
			continue
		}
		d := abs(p.x-ax) + abs(p.y-ay)
		if best == nil || d < bestD {
			best, bestD = p, d
		}
	}
	if best == nil {
		return 0, 0, 0, why
	}
	c := best.ground[0]
	return c[0], c[1], best.z, ""
}

// penOwner is the settlement whose Farmers keep a trough's pen.
func (s *MainState) penOwner(tr *components.TroughComponent) *settlement.Settlement {
	st := s.MainSettlement
	if tr.Owner != "" && (st == nil || tr.Owner != st.Name) {
		st = settlement.Settlements[tr.Owner]
	}
	return st
}

// stepPens brings the level's pens up to date (from both the live and the
// background step, so a pen lives the same anywhere): each pen's account,
// its young born and grown, its starved, its animals' walk, the trough's
// look, and the Farmer's work: a fill, a collecting, a carry for a kept
// animal out of a pen. Nothing for a level with no trough and no kept
// animal.
func (s *MainState) stepPens() {
	if s.level == nil || lives.Now == nil || s.tick%farmEvery != 0 || len(lives.Get().Farm.Animals) == 0 {
		return
	}
	troughs := workerai.Troughs(s.level)
	kept := keptAnimals(s.level)
	if len(troughs) == 0 && len(kept) == 0 {
		return
	}
	now := lives.Now()
	day := now / lives.TicksPerDay
	s.level.Food.Roll(day)
	f := &lives.Get().Farm
	pens := levelPens(s.level)
	anyPenned := false
	for _, p := range pens {
		tr := components.TroughOf(p.trough)
		var animals []*ecs.Entity
		if p.why == "" {
			animals = penned(s.level, p)
		}
		sort.SliceStable(animals, func(i, j int) bool { // the young die first
			return components.KeptOf(animals[i]).Young && !components.KeptOf(animals[j]).Young
		})
		out := lives.PenStep(tr, penAnimals(animals), p.room(), now)
		for item, n := range out.Produced {
			s.level.Food.NoteGrown(day, penMeals(item, n))
		}
		for i := 0; i < out.Starved && i < len(animals); i++ {
			e := animals[i]
			sp := workerai.SpeciesOf(e)
			s.level.RemoveEntity(e)
			s.penMessage(tr, fmt.Sprintf("A %s in the pen starved.", speciesName(sp))) // DRAFT
		}
		if out.Starved > 0 {
			animals = animals[min(out.Starved, len(animals)):]
		}
		for _, sp := range f.Animals {
			for i := 0; i < out.Born[sp.ID]; i++ {
				if e := s.bornInPen(p, &sp, tr.Owner, now); e != nil {
					animals = append(animals, e)
					s.penMessage(tr, fmt.Sprintf("A young %s was born in the pen.", speciesName(&sp))) // DRAFT
				}
			}
		}
		if len(animals) > 0 {
			anyPenned = true
		}
		setTroughLook(p.trough)
		if st := s.penOwner(tr); st != nil && p.why == "" {
			queuePenWork(s.level, st, p, tr, animals)
		}
		s.wanderPen(p, animals)
	}
	for _, e := range kept {
		k := components.KeptOf(e)
		if k.Young && now >= k.GrowsAt {
			growUp(e)
		}
		if k.Led {
			if s.ownerOf(k) != nil && animalTask(s.ownerOf(k), task_requests.CatchAction, e) == nil {
				k.Led = false // its carry was called off: set down, to be carried again
			}
			continue
		}
		x, y, z, _ := entityXYZ(e)
		if penAt(pens, x, y, z) == nil {
			s.queueCarry(e) // a kept animal out of a pen goes back to one
		}
	}
	s.followAnimalTasks()
	if anyPenned {
		s.keptMood(now)
	}
}

// penMessage posts a pen's news for the player's own pens.
func (s *MainState) penMessage(tr *components.TroughComponent, text string) {
	if tr.Owner == "" || s.MainSettlement != nil && tr.Owner == s.MainSettlement.Name {
		message.PostMessage("Farm", text)
	}
}

// bornInPen places a young one of sp on p's ground: the first tile with no
// animal on it, else beside the trough.
func (s *MainState) bornInPen(p *pen, sp *lives.AnimalSpecies, owner string, now int) *ecs.Entity {
	at := p.ground[0]
	taken := map[[2]int]bool{}
	for _, e := range keptAnimals(s.level) {
		if x, y, _, ok := entityXYZ(e); ok {
			taken[[2]int{x, y}] = true
		}
	}
	for _, c := range p.ground {
		if !taken[c] {
			at = c
			break
		}
	}
	e, err := factory.Create(sp.Blueprint, at[0], at[1], p.z)
	if err != nil {
		return nil
	}
	k := workerai.KeepAnimal(e, sp, owner)
	k.Young, k.GrowsAt = true, now+sp.GrowTicks()
	if e.HasComponent(components.Appearance) {
		e.GetComponent(components.Appearance).(*components.AppearanceComponent).Resource = sp.YoungSheet
	}
	s.level.AddEntity(e)
	return e
}

// growUp makes a young kept animal an adult: its parent's look.
func growUp(e *ecs.Entity) {
	k := components.KeptOf(e)
	k.Young, k.GrowsAt = false, 0
	if e.HasComponent(components.Appearance) {
		if a, err := factory.Create(e.Blueprint, 0, 0, 0); err == nil && a.HasComponent(components.Appearance) {
			e.GetComponent(components.Appearance).(*components.AppearanceComponent).Resource =
				a.GetComponent(components.Appearance).(*components.AppearanceComponent).Resource
		}
	}
}

// setTroughLook draws a trough empty or full.
func setTroughLook(trough *ecs.Entity) {
	tr := components.TroughOf(trough)
	if tr == nil || !trough.HasComponent(components.Appearance) {
		return
	}
	look := "empty"
	if tr.Feed > 0 {
		look = "full"
	}
	at, ok := lives.Get().Farm.Pens.Looks[look]
	if !ok {
		return
	}
	ac := trough.GetComponent(components.Appearance).(*components.AppearanceComponent)
	ac.SpriteX, ac.SpriteY = at[0], at[1]
}

// wanderPen walks a pen's animals about its ground: each steps to a
// neighbouring tile of the pen now and then (by a hash of the tick, so it
// draws from no shared random source).
func (s *MainState) wanderPen(p *pen, animals []*ecs.Entity) {
	chance := lives.Get().Farm.Pens.Wander
	if chance <= 0 || len(animals) == 0 {
		return
	}
	dirs := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for i, e := range animals {
		h := uint32(s.tick)*2654435761 ^ uint32(i+1)*40503 ^ uint32(p.x*73856093^p.y*19349663)
		h ^= h >> 13
		h *= 0x5bd1e995
		h ^= h >> 15
		if int(h%100) >= chance {
			continue
		}
		x, y, z, ok := entityXYZ(e)
		if !ok {
			continue
		}
		d := dirs[(h>>8)%4]
		if p.holds(x+d[0], y+d[1], z) {
			s.level.PlaceEntity(x+d[0], y+d[1], z, e)
		}
	}
}

// queuePenWork queues what a pen needs from a Farmer in st's queue: a fill
// when the feed will run out within the feed lead (of the first feed the
// stores hold, up to fill_days of eating), a collecting when produce
// waits. Never twice for one trough.
func queuePenWork(level *world.Level, st *settlement.Settlement, p *pen, tr *components.TroughComponent, animals []*ecs.Entity) {
	rules := lives.Get().Farm.Pens
	queued := map[task.TaskAction]bool{}
	for _, t := range st.Tasks.GetTasks() {
		if !t.Completed && (t.Action == task_requests.FeedAction || t.Action == task_requests.CollectProduceAction) &&
			t.X == p.x && t.Y == p.y && t.Z == p.z {
			queued[t.Action] = true
		}
	}
	pa := penAnimals(animals)
	if !queued[task_requests.FeedAction] && len(pa) > 0 && lives.FeedLeftTicks(tr, pa) <= rules.FeedLead {
		if item, n := feedToFetch(level, st.Name, lives.FillWanted(tr, pa)); n > 0 {
			st.Tasks.AddTask(&task.Task{Action: task_requests.FeedAction, X: p.x, Y: p.y, Z: p.z,
				Data: task_requests.FarmRequest{Required: max(1, rules.FeedWork), Cost: map[string]int{item: n}}})
		}
	}
	if !queued[task_requests.CollectProduceAction] {
		for _, q := range tr.Produce {
			if q >= rules.CollectAt {
				st.Tasks.AddTask(&task.Task{Action: task_requests.CollectProduceAction, X: p.x, Y: p.y, Z: p.z,
					Data: task_requests.FarmRequest{Required: max(1, rules.CollectWork)}})
				break
			}
		}
	}
}

// feedToFetch is the feed a fill fetches: the first of the pens' feed the
// stores of settlementName hold, up to want of it; n 0 when they hold none.
func feedToFetch(level *world.Level, settlementName string, want int) (string, int) {
	if want <= 0 {
		return "", 0
	}
	feed := lives.Get().Farm.Pens.Feed
	held := storage.CountAll(storage.LevelProvider{Level: level}, []string{settlementName}, feed)
	for _, item := range feed {
		if held[item] > 0 {
			return item, min(want, held[item])
		}
	}
	return "", 0
}

// animalTask is the queued catch or slaughter of e, nil for none.
func animalTask(st *settlement.Settlement, action task.TaskAction, e *ecs.Entity) *task.Task {
	if st == nil {
		return nil
	}
	for _, t := range st.Tasks.GetTasks() {
		if t.Completed || t.Action != action {
			continue
		}
		if r, ok := t.Data.(*task_requests.AnimalRequest); ok && r.Animal == e {
			return t
		}
	}
	return nil
}

// ownerOf is the settlement whose Farmers keep a kept animal.
func (s *MainState) ownerOf(k *components.KeptComponent) *settlement.Settlement {
	st := s.MainSettlement
	if k.Owner != "" && (st == nil || k.Owner != st.Name) {
		st = settlement.Settlements[k.Owner]
	}
	return st
}

// queueCarry queues the carry back to a pen of a kept animal out of one
// (its carry broken off, its pen's fence taken down), when a pen can take
// it and none is queued.
func (s *MainState) queueCarry(e *ecs.Entity) {
	st := s.ownerOf(components.KeptOf(e))
	if st == nil || animalTask(st, task_requests.CatchAction, e) != nil {
		return
	}
	if _, _, _, why := penDest(s.level, e); why != "" {
		return
	}
	x, y, z, _ := entityXYZ(e)
	st.Tasks.AddTask(&task.Task{Action: task_requests.CatchAction, X: x, Y: y, Z: z,
		Data: &task_requests.AnimalRequest{Animal: e}})
}

// followAnimalTasks moves each queued catch's and slaughter's square to
// where its animal now stands, so the marker stays on it.
func (s *MainState) followAnimalTasks() {
	if s.MainSettlement == nil {
		return
	}
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.Completed || t.InProgress || t.Action != task_requests.CatchAction && t.Action != task_requests.SlaughterAction {
			continue
		}
		if r, ok := t.Data.(*task_requests.AnimalRequest); ok && r.Animal != nil {
			if x, y, z, ok := entityXYZ(r.Animal); ok {
				t.X, t.Y, t.Z = x, y, z
			}
		}
	}
}

// keptMood gives the people of the level the kept mood once an hour while
// it has animals penned (the reason lasts a day, so it holds while they
// do).
func (s *MainState) keptMood(now int) {
	id := lives.Get().Farm.Pens.KeptMood
	hour := now / spawnCheckTicks
	if id == "" || hour == s.penMoodHour {
		return
	}
	s.penMoodHour = hour
	for _, e := range s.level.Entities {
		if l := components.LifeOf(e); l != nil && !e.HasComponent(rlcomponents.Dead) {
			lives.AddMood(l, id, now)
		}
	}
}

// catchWhy says why animal cannot be caught here ("" when it can).
func catchWhy(level *world.Level, animal *ecs.Entity) string {
	switch {
	case animal == nil || !animal.HasComponent(rlcomponents.Health):
		return "only an animal can be caught" // DRAFT
	case components.KeptOf(animal) != nil:
		return "it is already kept" // DRAFT
	case workerai.SpeciesOf(animal) == nil:
		return "it cannot be kept" // DRAFT
	}
	_, _, _, why := penDest(level, animal)
	return why
}

// orderCatch queues the catch of animal in st's queue: refused with the
// reason when it cannot be kept or no pen here takes it.
func orderCatch(st *settlement.Settlement, level *world.Level, animal *ecs.Entity) string {
	if st == nil {
		return "nobody here takes orders" // DRAFT
	}
	if why := catchWhy(level, animal); why != "" {
		return why
	}
	if animalTask(st, task_requests.CatchAction, animal) != nil {
		return ""
	}
	// Alive: an attack on it not yet started is called off.
	for _, t := range st.Tasks.GetTasks() {
		if e, ok := t.Data.(*ecs.Entity); ok && e == animal && t.Action == task_requests.AttackAction && !t.Completed && !t.InProgress {
			t.Complete()
		}
	}
	x, y, z, _ := entityXYZ(animal)
	st.Tasks.AddTask(&task.Task{Action: task_requests.CatchAction, X: x, Y: y, Z: z,
		Data: &task_requests.AnimalRequest{Animal: animal, Required: max(1, lives.Get().Farm.Pens.CatchWork)}})
	return ""
}

// orderSlaughter queues the slaughter of a kept animal in st's queue:
// refused with the reason when it is not kept or is being carried.
func orderSlaughter(st *settlement.Settlement, animal *ecs.Entity) string {
	k := components.KeptOf(animal)
	switch {
	case st == nil:
		return "nobody here takes orders" // DRAFT
	case k == nil:
		return "only a kept animal is slaughtered" // DRAFT
	case k.Led:
		return "it is being carried to a pen" // DRAFT
	}
	if animalTask(st, task_requests.SlaughterAction, animal) != nil {
		return ""
	}
	x, y, z, _ := entityXYZ(animal)
	st.Tasks.AddTask(&task.Task{Action: task_requests.SlaughterAction, X: x, Y: y, Z: z,
		Data: &task_requests.AnimalRequest{Animal: animal, Required: max(1, lives.Get().Farm.Pens.SlaughterWork)}})
	return ""
}

// slaughterFromInspector is the kept animal's Slaughter button: the order,
// or why not (shown in the inspector and as a message).
func (s *MainState) slaughterFromInspector(animal *ecs.Entity) string {
	if !s.ordersHere() {
		return "the director gives the orders here" // DRAFT
	}
	why := orderSlaughter(s.MainSettlement, animal)
	if why != "" {
		message.PostMessage("Farm", "Cannot slaughter it: "+why) // DRAFT
	}
	return why
}

// penDays is ticks in days for the player, "1.5 days".
func penDays(ticks int) string {
	d := float64(ticks) / float64(lives.TicksPerDay)
	if d < 1 {
		return fmt.Sprintf("%d hours", max(0, ticks*24/lives.TicksPerDay))
	}
	return fmt.Sprintf("%.1f days", d)
}

// penLines is the entity inspector's Pen section on a trough (DRAFT): what
// pen it makes, or why it makes none; its animals and room; its feed and
// how long it lasts; whether they are fed, hungry or dying; the produce
// waiting; who farms here.
func penLines(level *world.Level, e *ecs.Entity) []string {
	tr := components.TroughOf(e)
	if tr == nil || level == nil {
		return nil
	}
	var p *pen
	for _, q := range levelPens(level) {
		if q.trough == e {
			p = q
		}
	}
	if p == nil {
		return nil
	}
	if p.why != "" {
		return []string{
			"Not a pen yet: " + p.why + ".",
			"A pen is the ground round a trough closed in by walls or a pen fence, with a pen gate to let people in.",
		}
	}
	animals := penned(level, p)
	pa := penAnimals(animals)
	out := []string{fmt.Sprintf("A pen of %d tiles: room used %d of %d.", p.room(), lives.PenRoomUsed(pa), p.room())}
	if p.open*100 < lives.Get().Farm.Pens.OpenGround*p.room() {
		out = append(out, "Not open ground: small animals only.")
	} else {
		out = append(out, "Open ground: small and large animals.")
	}
	out = append(out, "Animals: "+animalCount(animals))
	if left := lives.FeedLeftTicks(tr, pa); left >= 0 {
		out = append(out, fmt.Sprintf("Feed: %.1f (eaten %.1f a day; lasts %s)", tr.Feed, lives.PenNeed(pa), penDays(left)))
	} else {
		out = append(out, fmt.Sprintf("Feed: %.1f", tr.Feed))
	}
	out = append(out, penState(tr, pa, lives.Now))
	if prod := produceLine(tr); prod != "" {
		out = append(out, "Waiting to be collected: "+prod)
	}
	adults := map[string]int{}
	for _, a := range pa {
		if a.Species != nil && !a.Young {
			adults[a.Species.ID]++
		}
	}
	for _, sp := range lives.Get().Farm.Animals {
		if b := tr.Breed[sp.ID]; b > 0 && adults[sp.ID] >= 2 {
			out = append(out, fmt.Sprintf("Breeding %ss: a young one in %s.", speciesName(&sp), penDays(sp.BreedTicks()-b)))
		}
	}
	if n := farmersOn(level); n == 0 {
		out = append(out, "Nobody here is a Farmer.")
	} else {
		out = append(out, fmt.Sprintf("Farmers here: %d", n))
	}
	return out
}

// penState says whether a pen's animals are fed, and if not how long
// until one starves (DRAFT).
func penState(tr *components.TroughComponent, pa []lives.PenAnimal, now func() int) string {
	if len(pa) == 0 {
		return "Empty: catch an animal to keep it here."
	}
	if tr.UnfedSince == 0 || now == nil {
		return "Fed."
	}
	starve := 0
	for _, a := range pa {
		if a.Species != nil && (starve == 0 || a.Species.StarveTicks() < starve) {
			starve = a.Species.StarveTicks()
		}
	}
	left := starve - (now() - tr.UnfedSince)
	return fmt.Sprintf("Unfed for %s: one will starve in %s unless a Farmer fills the trough.", penDays(now()-tr.UnfedSince), penDays(left))
}

// animalCount names a pen's animals: "3 critters (1 young)".
func animalCount(animals []*ecs.Entity) string {
	if len(animals) == 0 {
		return "none"
	}
	n, young := map[string]int{}, map[string]int{}
	var order []string
	for _, e := range animals {
		k := components.KeptOf(e)
		if n[k.Species] == 0 {
			order = append(order, k.Species)
		}
		n[k.Species]++
		if k.Young {
			young[k.Species]++
		}
	}
	var parts []string
	for _, id := range order {
		name := speciesName(lives.Get().Farm.AnimalByID(id))
		p := fmt.Sprintf("%d %s", n[id], name)
		if n[id] > 1 {
			p += "s"
		}
		if young[id] > 0 {
			p += fmt.Sprintf(" (%d young)", young[id])
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, ", ")
}

// produceLine is the produce waiting in a trough: "6 egg, 2 milk".
func produceLine(tr *components.TroughComponent) string {
	var items []string
	for item := range tr.Produce {
		items = append(items, item)
	}
	sort.Strings(items)
	var parts []string
	for _, item := range items {
		if n := int(tr.Produce[item]); n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, strings.ToLower(itemDisplayName(item))))
		}
	}
	return strings.Join(parts, ", ")
}

// keptLines is the entity inspector's Kept section on a kept animal
// (DRAFT): young or grown, where it is, what it eats and gives.
func keptLines(level *world.Level, e *ecs.Entity) []string {
	k := components.KeptOf(e)
	if k == nil {
		return nil
	}
	sp := lives.Get().Farm.AnimalByID(k.Species)
	var out []string
	if k.Young && lives.Now != nil {
		out = append(out, "Young: grows up in "+penDays(max(0, k.GrowsAt-lives.Now()))+".")
	} else {
		out = append(out, "Grown.")
	}
	x, y, z, _ := entityXYZ(e)
	switch {
	case k.Led:
		out = append(out, "Being carried to a pen.")
	case level != nil && penAt(levelPens(level), x, y, z) != nil:
		out = append(out, "In a pen.")
	default:
		out = append(out, "Out of a pen: a Farmer will carry it back to one with room.")
	}
	if sp != nil {
		out = append(out, fmt.Sprintf("Eats %.1f feed a day from the trough.", sp.FeedPerDay))
		if sp.Produce != "" {
			out = append(out, fmt.Sprintf("Gives %.1f %s a day when grown and fed.", sp.ProducePerDay, strings.ToLower(itemDisplayName(sp.Produce))))
		}
		var gives []string
		for _, item := range sortedKeys(sp.Slaughter) {
			gives = append(gives, fmt.Sprintf("%d %s", sp.Slaughter[item], strings.ToLower(itemDisplayName(item))))
		}
		out = append(out, "Slaughtered: "+strings.Join(gives, ", ")+" (a young one half).")
		if sp.Aboard {
			out = append(out, "Small: kept aboard or on a site.")
		} else {
			out = append(out, "Large: kept only in a pen on a site's open ground.")
		}
	}
	return out
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// penHover is the hover panel's lines on a trough or a kept animal (DRAFT):
// the pen in brief.
func penHover(level *world.Level, e *ecs.Entity) []string {
	if tr := components.TroughOf(e); tr != nil {
		var p *pen
		for _, q := range levelPens(level) {
			if q.trough == e {
				p = q
			}
		}
		if p == nil {
			return nil
		}
		if p.why != "" {
			return []string{"Not a pen yet:", p.why}
		}
		animals := penned(level, p)
		pa := penAnimals(animals)
		out := []string{
			fmt.Sprintf("Pen: room %d of %d used", lives.PenRoomUsed(pa), p.room()),
			"Animals: " + animalCount(animals),
		}
		if left := lives.FeedLeftTicks(tr, pa); left >= 0 {
			out = append(out, fmt.Sprintf("Feed: %.1f, lasts %s", tr.Feed, penDays(left)))
		} else {
			out = append(out, fmt.Sprintf("Feed: %.1f", tr.Feed))
		}
		if tr.UnfedSince > 0 && len(pa) > 0 {
			out = append(out, "Unfed: they will starve")
		}
		if prod := produceLine(tr); prod != "" {
			out = append(out, "To collect: "+prod)
		}
		return out
	}
	if k := components.KeptOf(e); k != nil {
		lines := keptLines(level, e)
		if len(lines) > 2 {
			lines = lines[:2]
		}
		return append([]string{"Kept animal"}, lines...)
	}
	return nil
}

// penTrouble is the food line's reason a level's pens are not looked
// after (DRAFT), "" when they are.
func penTrouble(level *world.Level) string {
	var hungry, noFeed int
	held := 0
	if st := levelSettlement(level); st != "" {
		for _, n := range storage.CountAll(storage.LevelProvider{Level: level}, []string{st}, lives.Get().Farm.Pens.Feed) {
			held += n
		}
	}
	pens := 0
	for _, p := range levelPens(level) {
		if p.why != "" {
			continue
		}
		pa := penAnimals(penned(level, p))
		if len(pa) == 0 {
			continue
		}
		pens++
		if components.TroughOf(p.trough).UnfedSince > 0 {
			hungry++
			if held == 0 {
				noFeed++
			}
		}
	}
	switch {
	case hungry == 0:
		return ""
	case farmersOn(level) == 0:
		return penPlural(hungry, "a pen is hungry with no Farmer", "%d pens are hungry with no Farmer")
	case noFeed > 0:
		return penPlural(noFeed, "a pen is hungry: no feed in the stores", "%d pens are hungry: no feed in the stores")
	}
	return penPlural(hungry, "a pen waits to be fed", "%d pens wait to be fed")
}

func penPlural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf(many, n)
}
