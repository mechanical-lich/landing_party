// Package derelict gives a wreck or a station its make and its condition
// as looks (derelicts_corruption_plan.md, stage 1; docs/developer/lore.md,
// "Derelict looks"): which hull style or station shell it was built in, how
// decayed it is and how far the violet growth holds it. Stage 1 changes
// only what is drawn: a place's layout, loot, inhabitants and walkability
// are what they were, and nothing here acts in play.
//
// A place rolls its look from its own seed (Roll*), through a source of
// its own, so the roll moves no other draw. Dress then swaps, inside the
// place: its hull walls and floors for the look's tiles (each a look of
// hull_wall or hull_floor: world.TileDefinition.Base), its doors' sprites
// for the make's door, its fixtures' sheets for their derelict or corrupt
// look, and lays the growths, which do nothing.
package derelict

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"sync"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Path is the data file (tests point it at the repository's copy).
var Path = "data/derelicts.json"

// Place kinds.
const (
	Ship    = "ship"
	Station = "station"
)

// The hull tiles a place is built of, whose looks Dress lays.
const (
	HullWall  = "hull_wall"
	HullFloor = "hull_floor"
)

// Decay levels (a station's shell has tiles for each; a ship shows its age
// only in its fixtures).
const (
	Clean = iota
	Stained
	Failing
	Derelict
)

// Corruption levels.
const (
	None = iota
	Creeping
	Spreading
	Consuming
)

// Look is a place's make and condition.
type Look struct {
	Kind       string // Ship or Station
	Make       string // a hull style (Ship) or a station shell (Station)
	Decay      int    // Clean..Derelict
	Corruption int    // None..Consuming
}

// String is the look as the debug tools print it.
func (l Look) String() string {
	return fmt.Sprintf("%s %s decay %d corruption %d", l.Kind, l.Make, l.Decay, l.Corruption)
}

// Data is data/derelicts.json.
type Data struct {
	ShipMakes          []string                  `json:"ship_makes"`
	StationShells      []string                  `json:"station_shells"`
	ShipMakeWeights    map[string]map[string]int `json:"ship_make_weights"`
	StationShellWeight map[string]map[string]int `json:"station_shell_weights"`
	DecayWeights       map[string][]int          `json:"decay_weights"`
	CorruptionPercent  int                       `json:"corruption_percent"`
	CorruptionLevels   []int                     `json:"corruption_level_weights"`
	CorruptionReach    []float64                 `json:"corruption_reach"`
	FloorPerSource     int                       `json:"floor_tiles_per_source"`
	Sources            []string                  `json:"sources"`
	GrowthPercent      []int                     `json:"growth_percent"`
	GrowthsByState     [][]string                `json:"growths_by_state"`
	FixtureLooks       map[string][]string       `json:"fixture_looks"`
	DerelictFromDecay  int                       `json:"derelict_from_decay"`
	DoorFrom           []string                  `json:"door_from"`
	// Decay is what decay does in play (stage 2; decay.go).
	Decay *DecayRules `json:"decay"`
	// StationFrames weights the frame a station is laid on by its plan's.
	StationFrames map[string]map[string]int `json:"station_frames"`
	// Adrift is how derelicts adrift in space are rolled (adrift.go).
	Adrift *AdriftRules `json:"adrift"`
}

var (
	once sync.Once
	data *Data
)

// Get returns the data, loading Path once. A missing or bad file leaves an
// empty set: every place keeps its plain hull.
func Get() *Data {
	once.Do(func() {
		d, err := Load(Path)
		if err != nil {
			log.Printf("derelict: %v", err)
			d = &Data{}
		}
		data = d
	})
	return data
}

// Load reads a derelicts data file.
func Load(path string) (*Data, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d := &Data{}
	if err := json.Unmarshal(b, d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

// Ready reports whether the data loaded (a place is dressed only then).
func (d *Data) Ready() bool { return d != nil && len(d.ShipMakes) > 0 && len(d.StationShells) > 0 }

// Makes is the kind's makes, in their sheets' row order.
func (d *Data) Makes(kind string) []string {
	if kind == Station {
		return d.StationShells
	}
	return d.ShipMakes
}

// States is how many tile states a make of kind has: a ship's clean and
// three corruption levels; a station's clean, three decay and three
// corruption levels.
func States(kind string) int {
	if kind == Station {
		return 7
	}
	return 4
}

// Force, when set (a test, a vmtest debug command), changes every rolled
// look before its params override it.
var Force func(Look) Look

func forced(l Look) Look {
	if Force != nil {
		return Force(l)
	}
	return l
}

// lookSalt keeps the look's source apart from anything else seeded from the
// same seed ("Look").
const lookSalt = 0x4c6f6f6b

// dressSalt seeds the growth's spread and the growths ("Grow").
const dressSalt = 0x47726f77

// pick draws a key from weights in sorted key order.
func pick(rng *rand.Rand, weights map[string]int) string {
	keys := make([]string, 0, len(weights))
	total := 0
	for k, w := range weights {
		if w > 0 {
			keys = append(keys, k)
			total += w
		}
	}
	if total == 0 {
		return ""
	}
	sort.Strings(keys)
	n := rng.Intn(total)
	for _, k := range keys {
		n -= weights[k]
		if n < 0 {
			return k
		}
	}
	return keys[len(keys)-1]
}

// pickIndex draws an index from weights.
func pickIndex(rng *rand.Rand, weights []int) int {
	total := 0
	for _, w := range weights {
		total += max(w, 0)
	}
	if total == 0 {
		return 0
	}
	n := rng.Intn(total)
	for i, w := range weights {
		n -= max(w, 0)
		if n < 0 {
			return i
		}
	}
	return len(weights) - 1
}

// roll draws a look from its own source: the make (weighted by key), the
// decay, then whether it is corrupted and how far. Every draw is made
// whatever is overridden later, so an override changes nothing else.
func (d *Data) roll(kind, key string, seed int64) Look {
	rng := rand.New(rand.NewSource(seed ^ lookSalt))
	table := d.ShipMakeWeights
	if kind == Station {
		table = d.StationShellWeight
	}
	weights := table[key]
	if weights == nil {
		weights = table["default"]
	}
	l := Look{Kind: kind, Make: pick(rng, weights)}
	if l.Make == "" {
		l.Make = d.Makes(kind)[0]
	}
	l.Decay = pickIndex(rng, d.DecayWeights[kind])
	corrupt := rng.Intn(100) < d.CorruptionPercent
	level := 1 + pickIndex(rng, d.CorruptionLevels)
	if corrupt {
		l.Corruption = min(level, Consuming)
	}
	return l
}

// RollShip is a wreck's look from its seed, its make weighted by its class.
func RollShip(class string, seed int64) Look {
	d := Get()
	if !d.Ready() {
		return Look{Kind: Ship, Make: "standard"}
	}
	return forced(d.roll(Ship, class, seed))
}

// RollStation is a station's look from its seed, its shell weighted by its
// purpose; it is at least as decayed as its history left it (floor, the
// plan's station damage 0..3).
func RollStation(purpose string, floor int, seed int64) Look {
	d := Get()
	if !d.Ready() {
		return Look{Kind: Station, Make: "industrial"}
	}
	l := d.roll(Station, purpose, seed)
	l.Decay = max(l.Decay, min(max(floor, Clean), Derelict))
	return forced(l)
}

// Override sets what params name of the look: "make", "decay" and
// "corruption" (a number or its string), each only when given and valid.
func Override(l Look, params map[string]any) Look {
	d := Get()
	if m, ok := params["make"].(string); ok && m != "" {
		for _, k := range d.Makes(l.Kind) {
			if k == m {
				l.Make = m
			}
		}
	}
	if v, ok := paramInt(params, "decay"); ok {
		l.Decay = min(max(v, Clean), Derelict)
	}
	if v, ok := paramInt(params, "corruption"); ok {
		l.Corruption = min(max(v, None), Consuming)
	}
	return l
}

func paramInt(params map[string]any, key string) (int, bool) {
	switch v := params[key].(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case string:
		if v == "" {
			return 0, false
		}
		n, err := strconv.Atoi(v)
		return n, err == nil
	}
	return 0, false
}

// WallTile, FloorTile and DoorBlueprint name a make's tile and door at a
// state (States).
func WallTile(kind, make string, state int) string {
	return fmt.Sprintf("%s_%s_wall_%d", kind, make, state)
}

func FloorTile(kind, make string, state int) string {
	return fmt.Sprintf("%s_%s_floor_%d", kind, make, state)
}

func DoorBlueprint(kind, make string, state int) string {
	return fmt.Sprintf("%s_%s_door_%d", kind, make, state)
}

// Growths is every growth blueprint: the sources and those laid by state.
func (d *Data) Growths() []string {
	seen := map[string]bool{}
	var out []string
	for _, list := range append([][]string{d.Sources}, d.GrowthsByState...) {
		for _, g := range list {
			if !seen[g] {
				seen[g] = true
				out = append(out, g)
			}
		}
	}
	return out
}

// tileState is the tile state a place's tile is drawn at, from its decay
// (stations only) and its corruption there.
func tileState(kind string, decay, corruption int) int {
	if corruption > 0 {
		if kind == Station {
			return Derelict + corruption
		}
		return corruption
	}
	if kind == Station {
		return decay
	}
	return 0
}

// cell is a tile of the place.
type cell struct{ x, y, z int }

// Dress lays look over the place in the rect (x, y, w, h) on the decks zs.
// Only the plain hull is restyled (a tile named hull_wall or hull_floor, so
// a wreck docked inside a station keeps its own make), and only what stands
// on the place's restyled floor (a ship: anything in its rect) is dressed.
// seed spreads the growth; it draws from its own source.
func Dress(level *world.Level, look Look, x, y, w, h int, zs []int, seed int64) {
	d := Get()
	if !d.Ready() || level == nil || w <= 0 || h <= 0 {
		return
	}
	rng := rand.New(rand.NewSource(seed ^ dressSalt))
	var floors []cell
	isFloor := map[cell]bool{}
	var walls []cell
	for _, z := range zs {
		for yy := y; yy < y+h; yy++ {
			for xx := x; xx < x+w; xx++ {
				t := level.GetTilePtr(xx, yy, z)
				if t == nil {
					continue
				}
				c := cell{xx, yy, z}
				if !t.Floor.IsEmpty() && world.TileDefinitions[t.Floor.Type].Name == HullFloor {
					isFloor[c] = true
					if t.Middle.IsEmpty() || !t.IsSolid() {
						floors = append(floors, c)
					}
				}
				if !t.Middle.IsEmpty() && world.TileDefinitions[t.Middle.Type].Name == HullWall {
					walls = append(walls, c)
				}
			}
		}
	}
	state, sources := d.spread(look, floors, rng)
	decayAt := func(c cell) int {
		// A station's decay is mottled: one tile in four a level cleaner.
		if look.Decay > Clean && hash3(c.x, c.y, c.z)%4 == 0 {
			return look.Decay - 1
		}
		return look.Decay
	}
	at := func(c cell) int { return tileState(look.Kind, decayAt(c), state(c)) }
	for _, c := range walls {
		t := level.GetTilePtr(c.x, c.y, c.z)
		level.SetMiddle(c.x, c.y, c.z, WallTile(look.Kind, look.Make, at(c)), t.Middle.Variant)
	}
	for c := range isFloor {
		name := FloorTile(look.Kind, look.Make, at(c))
		level.SetFloor(c.x, c.y, c.z, name, world.TileVariantAt(name, c.x, c.y, c.z))
	}
	// Doors and fixtures on the place.
	doorFrom := map[string]bool{}
	for _, b := range d.DoorFrom {
		doorFrom[b] = true
	}
	inZ := map[int]bool{}
	for _, z := range zs {
		inZ[z] = true
	}
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(rlcomponents.Position) || !e.HasComponent(components.Appearance) {
				continue
			}
			pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			c := cell{pc.GetX(), pc.GetY(), pc.GetZ()}
			if c.x < x || c.y < y || c.x >= x+w || c.y >= y+h || !inZ[c.z] {
				continue
			}
			if look.Kind == Station && !isFloor[c] {
				continue // not on the station's own deck (a docked wreck)
			}
			ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
			corrupt := state(c)
			if doorFrom[e.Blueprint] && e.HasComponent(rlcomponents.Door) {
				restyleDoor(e, ac, DoorBlueprint(look.Kind, look.Make, at(c)))
				continue
			}
			looks, ok := d.FixtureLooks[ac.Resource]
			if !ok {
				continue
			}
			want := ""
			switch {
			case corrupt > 0:
				want = "corrupt"
			case look.Decay >= d.DerelictFromDecay && d.DerelictFromDecay > 0:
				want = "derelict"
			}
			for _, l := range looks {
				if l == want {
					ac.Resource = ac.Resource + "_" + want
				}
			}
		}
	}
	d.layGrowths(level, look, floors, sources, state, rng)
}

// restyleDoor draws a door from the make's door blueprint: its sheet and
// cells only; the door keeps its blueprint, name, owner, lock and power.
func restyleDoor(e *ecs.Entity, ac *components.AppearanceComponent, bp string) {
	tmpl, ok := doorTemplate(bp)
	if !ok {
		return
	}
	ac.Resource, ac.SpriteX, ac.SpriteY = tmpl.Resource, tmpl.SpriteX, tmpl.SpriteY
	dc := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
	dc.ClosedSpriteX, dc.ClosedSpriteY = tmpl.ClosedX, tmpl.ClosedY
	dc.OpenedSpriteX, dc.OpenedSpriteY = tmpl.OpenedX, tmpl.OpenedY
}

type doorCells struct {
	Resource                           string
	SpriteX, SpriteY                   int
	ClosedX, ClosedY, OpenedX, OpenedY int
}

var (
	doorMu    sync.Mutex
	doorCache = map[string]doorCells{}
)

func doorTemplate(bp string) (doorCells, bool) {
	doorMu.Lock()
	defer doorMu.Unlock()
	if c, ok := doorCache[bp]; ok {
		return c, true
	}
	e, err := factory.Create(bp, 0, 0, 0)
	if err != nil || !e.HasComponent(components.Appearance) || !e.HasComponent(rlcomponents.Door) {
		return doorCells{}, false
	}
	ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
	dc := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
	c := doorCells{ac.Resource, ac.SpriteX, ac.SpriteY, dc.ClosedSpriteX, dc.ClosedSpriteY, dc.OpenedSpriteX, dc.OpenedSpriteY}
	doorCache[bp] = c
	return c, true
}

// spread places the growth's sources and returns each tile's corruption: the
// place's level less one per reach tiles from the nearest source on its
// deck, ragged at the edges; a consuming place is creeping at least
// everywhere. The sources are the first floors of a shuffle.
func (d *Data) spread(look Look, floors []cell, rng *rand.Rand) (func(cell) int, []cell) {
	none := func(cell) int { return 0 }
	if look.Corruption <= None || len(floors) == 0 {
		return none, nil
	}
	lvl := min(look.Corruption, Consuming)
	reach := 3.0
	if lvl < len(d.CorruptionReach) && d.CorruptionReach[lvl] > 0 {
		reach = d.CorruptionReach[lvl]
	}
	per := max(d.FloorPerSource, 1)
	n := min(lvl*max(1, int(math.Round(float64(len(floors))/float64(per)))), len(floors))
	order := rng.Perm(len(floors))
	sources := make([]cell, 0, n)
	for _, i := range order[:n] {
		sources = append(sources, floors[i])
	}
	return func(c cell) int {
		best := math.MaxFloat64
		for _, s := range sources {
			if s.z != c.z {
				continue
			}
			dx, dy := float64(s.x-c.x), float64(s.y-c.y)
			best = min(best, math.Hypot(dx, dy))
		}
		v := 0
		if best < math.MaxFloat64 {
			// Ragged: up to one and a half tiles nearer or further.
			jitter := float64(hash3(c.x, c.y, c.z)%4)*0.5 - 0.75
			v = lvl - int(math.Floor(max(best+jitter, 0)/reach))
		}
		if lvl == Consuming {
			v = max(v, Creeping)
		}
		return min(max(v, None), lvl)
	}, sources
}

// layGrowths lays out a source on each source tile and, on a corrupted
// floor tile, a growth of its state at the data's odds, as the level's
// Pending: they are placed by LayPending once the level is built. They are
// not solid and do nothing.
func (d *Data) layGrowths(level *world.Level, look Look, floors, sources []cell, state func(cell) int, rng *rand.Rand) {
	if look.Corruption <= None || len(floors) == 0 {
		return
	}
	src := map[cell]bool{}
	for i, c := range sources {
		if len(d.Sources) > 0 {
			src[c] = true
			level.Pending = append(level.Pending, world.PendingEntity{Blueprint: d.Sources[i%len(d.Sources)], X: c.x, Y: c.y, Z: c.z})
		}
	}
	for _, c := range floors {
		s := state(c)
		if s <= None || s >= len(d.GrowthPercent) || s >= len(d.GrowthsByState) || len(d.GrowthsByState[s]) == 0 {
			continue
		}
		if rng.Intn(100) >= d.GrowthPercent[s] || src[c] {
			continue
		}
		list := d.GrowthsByState[s]
		level.Pending = append(level.Pending, world.PendingEntity{Blueprint: list[rng.Intn(len(list))], X: c.x, Y: c.y, Z: c.z})
	}
}

// LayPending decays the level's pending places (stage 2: DecayShip), then
// places the level's pending entities, each on its tile when it
// is still free: nothing stands there and nothing is in its middle (stairs,
// a breach, a wall built since). Called once the level is built: the end of
// a site's build (its fixtures and factions placed), of a stamp from a
// debug tool. Returns how many it placed.
func LayPending(level *world.Level) int {
	if level == nil {
		return 0
	}
	// The places' decay first, so a growth finds its tile as decay left it.
	layPlaces(level)
	n := 0
	for _, p := range level.Pending {
		t := level.GetTilePtr(p.X, p.Y, p.Z)
		if t == nil || t.Floor.IsEmpty() || !t.Middle.IsEmpty() || level.GetEntityAt(p.X, p.Y, p.Z) != nil {
			continue
		}
		e, err := factory.Create(p.Blueprint, p.X, p.Y, p.Z)
		if err != nil {
			log.Printf("derelict: %s: %v", p.Blueprint, err)
			continue
		}
		level.AddEntity(e)
		n++
	}
	level.Pending = nil
	return n
}

// hash3 is a position's hash, for the look's mottling (no draw).
func hash3(x, y, z int) uint64 {
	h := uint64(x)*0x9E3779B97F4A7C15 ^ uint64(y)*0xC2B2AE3D27D4EB4F ^ uint64(z)*0x165667B19E3779F9
	h ^= h >> 31
	h *= 0xBF58476D1CE4E5B9
	h ^= h >> 29
	return h
}
