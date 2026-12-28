package world

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/view"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rllayered"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/event"
)

// ZBand describes the semantic role of a z-level range.
type ZBand int

const (
	ZBandUnderground ZBand = iota
	ZBandSurface
	ZBandAtmosphere
	ZBandSpace
)

// LightMode controls how ambient/sun light is computed.
const (
	LightModedayNight  = "day_night"  // hour-based sun cycle (default)
	LightModeFixed     = "fixed"      // constant ambient level
	LightModePitchDark = "pitch_dark" // always 0
)

// TerrainKind labels each tile's role in the terrain skeleton produced by a
// TerrainPrimer. Biome rules use this to decide which concrete tile to paint.
type TerrainKind uint8

const (
	TKVoid        TerrainKind = iota // outside the playable region (e.g. between asteroids)
	TKSpace                          // vacuum
	TKAtmosphere                     // open air above surface
	TKSurface                        // exposed solid at top of column
	TKSubsurface                     // 1-3 tiles below surface (top soil)
	TKUnderground                    // deep solid
	TKCavern                         // carved underground air pocket
	TKBedrock                        // impassable floor
	TKWater                          // surface or sub-surface water
	TKStructure                      // tile placed by station/blueprint primer; biome rules skip
)

// PendingEntity is a blueprint to place at (X, Y, Z) once the level is
// built (Level.Pending).
type PendingEntity struct {
	Blueprint string
	X, Y, Z   int
}

// PendingPlace is a derelict place whose decay (derelicts_corruption_plan.md,
// stage 2) waits for the level to be built (Level.PendingPlaces): a wreck
// stamped in the middle of a site's build changes nothing a later feature
// of the same site finds. Generation-only; not persisted.
type PendingPlace struct {
	Kind, Make        string
	Decay, Corruption int
	X, Y, Z, W, H     int
	Seed              int64
	// Docked: a hull docked at a station (its holes open to space).
	Docked bool
	// Quiet: no defences are woken (also when the site's tier is quiet or
	// unset, read when the place is laid).
	Quiet bool
}

// SickAir is a sickness in a world's air: its kind (data/sickness.json), and
// the location's ID and name.
type SickAir struct {
	Kind, Site, Place string
}

// Level embeds rllayered.Level and adds rendering state and z-band metadata.
type Level struct {
	*rllayered.Level

	Flags map[string]any

	// Tick is the world-round counter, advanced by stepWorld each round.
	// Used by sense systems (hearing, scent) for event TTLs and inbox diffs.
	Tick uint64

	// Sounds is the level's per-tick list of one-shot sound events.
	// Appended via EmitSound, swept by HearingSystem.
	Sounds []SoundEvent

	// SoundSeq is a strictly monotonic counter assigned to each emitted
	// sound. Listeners track the highest seq they've ingested so they
	// never miss or double-count events regardless of emit/listen ordering
	// within a tick.
	SoundSeq uint64

	// SmellMap is a sparse per-tag map of scent intensities at tiles.
	// Decayed every round; one tag is diffused per round (sharded). Sub-
	// epsilon entries are removed for sparsity.
	SmellMap map[SmellTag]map[TileCoord]float32

	// SmellTagOrder is the rotation order for sharded diffusion. Appended
	// to when a new tag is first emitted on the level.
	SmellTagOrder []SmellTag

	// SmellDiffuseIndex is the next tag to diffuse (advances each round).
	SmellDiffuseIndex int

	// Z-band boundaries (inclusive). Set during generation.
	SurfaceZ    int // the "ground" z-level
	AtmosphereZ int // first z-level of air above surface
	SpaceZ      int // first z-level of vacuum/space

	// FeatureAreaScale multiplies areal feature counts (ore veins, scatters,
	// etc.) so resource density stays constant across the map-size roll: a map
	// that rolls larger than its typical footprint gets proportionally more.
	// Set by generation.BuildWorld from rolledArea/referenceArea. 0 means unset
	// and is treated as 1 (see FeatureAreaMultiplier). Generation-only; not
	// persisted.
	FeatureAreaScale float64

	// StampFootprints are the stamps placed so far in this build, as
	// (x, y, w, h, anchorX, anchorY) with anchor -1 for an unanchored stamp,
	// so later stamps keep their distance (generation.placeStamp), and a
	// faction presence sited after a thaw keeps clear (persisted in the
	// level's save).
	StampFootprints [][6]int

	// Pending is what a generator laid out to place once the level is
	// built (a derelict's growths, derelict.LayPending), so nothing placed
	// after it in the same build finds a tile taken that was free before.
	// Generation-only; not persisted.
	Pending []PendingEntity
	// PendingPlaces are the derelict places to decay once the level is built
	// (derelict.LayPending runs them before the growths). Generation-only.
	PendingPlaces []PendingPlace
	// DecayedPlaces are the places decayed on this level, as they were laid
	// (tests and the debug tools read them). Generation-only.
	DecayedPlaces []PendingPlace

	// Terrain skeleton produced by a TerrainPrimer. Indexed by (z*H + y)*W + x.
	// Empty until a primer fills it.
	Terrain []TerrainKind

	// Per-column biome label (indexed by y*W + x). Empty until biomes applied.
	BiomeMap []string

	// Per-column surface Z. -1 if column has no surface (pure space, between asteroids).
	SurfaceMap []int16

	// Region tags emitted by primers / scripts (e.g. "starting_asteroid").
	// Maps tag → list of (x,y,z) anchor points.
	Regions map[string][][3]int

	// Rooms are named areas structure scripts mark (name_room): the hover
	// panel shows the name of the room a tile is in ("Specimen Tanks").
	Rooms []Room

	// Modules are a station's modules as the primer laid them out (saved):
	// origins resolve into them, the power system and the planet generator
	// read them. Empty on any other level.
	Modules []Module

	// Yards are the shipyards laid out on this level (shipyard.go; saved).
	Yards []Yard

	// Air is the level's air map (air.go): set on the player's ships only,
	// nil elsewhere. Not saved.
	Air *AirMap

	// Sick is the sickness this world's air carries (wounds stage 3, piece
	// 4), nil for none and on every ship. Not saved: worked out from the site
	// when it is loaded.
	Sick *SickAir

	// CatchingUntil is the tick until which someone here is known to have a
	// sickness that passes on (they renew it each turn). Not saved.
	CatchingUntil uint64

	// Airlocks is the airlocks aboard (airlocks.go): nil on a level with no
	// airlock door aboard a ship. Not saved.
	Airlocks *Airlocks

	// Background is true while this level ticks as a background level. Anything
	// that presents to the player (effects, music) must skip it: those are global
	// and belong to the level in view.
	Background bool

	// Food is the level's food line (farming_plan.md, stage 1): food grown
	// and eaten today and the day before. Saved with the level (SaveData.Food).
	Food FoodLedger

	// Events is this level's own simulation event bus. Each planet fires and
	// consumes its own sim events (deaths, structures, research, etc.) here so
	// background planets don't cross-contaminate the live one. UI/input events
	// stay on the global event.GetQueuedInstance() bus. See
	// docs/developer/background_simulation.md.
	Events *event.QueuedEventManager

	// ResourceAmount holds the remaining yield of each mineable deposit tile
	// (ore/crystal/radioactive), keyed by packed coordinate. Rolled at
	// generation, decremented as a deposit is mined, and the tile is cleared
	// when it reaches zero. Persisted in saves so partial mining survives
	// save/load and campaign freeze — and so it can't be re-rolled by
	// cancelling and re-issuing a mine order.
	ResourceAmount map[TileCoord]int

	// Lighting config — set from scenario at level creation.
	LightMode    string // "day_night", "fixed", or "pitch_dark"
	FixedAmbient int    // used when LightMode == "fixed"

	// RevealAll draws the whole level as seen and visible, for dev tools. It only
	// affects rendering: Seen/Visible keep their usual values, so the simulation
	// behaves as it does in the game.
	RevealAll bool

	// Fog of war: Visible is reset each FOV pass and marks tiles with current
	// line-of-sight from any worker. Seen (on the embedded Level) is permanent.
	Visible []bool

	// WorkerZLevels is the set of z-levels that have active worker FOV this tick.
	// Reset by FOVSystem each pass. DrawLevel uses it to decide whether to apply
	// live fog-of-war (worker Z) or just use Seen as visible (camera Z).
	WorkerZLevels map[int]bool

	op             *ebiten.DrawImageOptions
	entitiesBuffer []*ecs.Entity
	lightOverlay   *ebiten.Image
	lightPixels    []byte
	lightW, lightH int
}

// FeatureAreaMultiplier returns the areal-feature count multiplier, defaulting
// to 1 when FeatureAreaScale is unset (0) so callers never divide density to
// zero on levels built without a reference area.
func (l *Level) FeatureAreaMultiplier() float64 {
	if l.FeatureAreaScale <= 0 {
		return 1
	}
	return l.FeatureAreaScale
}

// EffectiveSunIntensity returns the ambient light level for the current frame.
func (l *Level) EffectiveSunIntensity() int {
	switch l.LightMode {
	case LightModeFixed:
		return l.FixedAmbient
	case LightModePitchDark:
		return 0
	default: // "day_night" or unset
		return l.SunIntensity()
	}
}

func NewLevel(width, height, depth int) *Level {
	base := rllayered.NewLevel(width, height, depth)
	total := width * height * depth
	level := &Level{
		Level:          base,
		Flags:          make(map[string]any),
		Regions:        make(map[string][][3]int),
		Events:         &event.QueuedEventManager{},
		ResourceAmount: make(map[TileCoord]int),
		Visible:        make([]bool, total),
		WorkerZLevels:  make(map[int]bool),
		op:             &ebiten.DrawImageOptions{},
		entitiesBuffer: make([]*ecs.Entity, 0, 16),
	}
	base.PathCostFunc = getPathCostFunction(level)
	return level
}

// QueueEvent queues a simulation event on this level's own event bus, to be
// dispatched when the level is stepped. Nil-safe so zero-value levels (tests)
// don't panic.
func (l *Level) QueueEvent(evt event.EventData) {
	if l.Events == nil {
		l.Events = &event.QueuedEventManager{}
	}
	l.Events.QueueEvent(evt)
}

func (l *Level) visibleIdx(x, y, z int) int {
	return (z*l.GetHeight()+y)*l.GetWidth() + x
}

func (l *Level) GetVisible(x, y, z int) bool {
	if !l.InBounds(x, y, z) {
		return false
	}
	return l.Visible[l.visibleIdx(x, y, z)]
}

func (l *Level) SetVisible(x, y, z int) {
	if !l.InBounds(x, y, z) {
		return
	}
	l.Visible[l.visibleIdx(x, y, z)] = true
}

func (l *Level) ClearVisible() {
	for i := range l.Visible {
		l.Visible[i] = false
	}
}

// ClearVisibleViewport zeroes only the Visible entries within the given camera
// viewport rect, across all Z levels from 0 up to maxZ (inclusive).
// This is cheaper than ClearVisible when most of the map is off-screen.
func (l *Level) ClearVisibleViewport(vp view.Viewport, maxZ int) {
	w, h, depth := l.GetWidth(), l.GetHeight(), l.GetDepth()
	if maxZ >= depth {
		maxZ = depth - 1
	}
	x0 := vp.X
	x1 := vp.X + vp.W
	y0 := vp.Y
	y1 := vp.Y + vp.H
	if x0 < 0 {
		x0 = 0
	}
	if x1 > w {
		x1 = w
	}
	if y0 < 0 {
		y0 = 0
	}
	if y1 > h {
		y1 = h
	}
	for z := 0; z <= maxZ; z++ {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				l.Visible[l.visibleIdx(x, y, z)] = false
			}
		}
	}
}

// ZBandOf returns the semantic band for a given z-level.
func (level *Level) ZBandOf(z int) ZBand {
	switch {
	case z >= level.SpaceZ:
		return ZBandSpace
	case z >= level.AtmosphereZ:
		return ZBandAtmosphere
	case z == level.SurfaceZ:
		return ZBandSurface
	default:
		return ZBandUnderground
	}
}

// AllocTerrain (re)allocates the terrain skeleton + biome/surface maps.
// Call once before a TerrainPrimer fills them.
func (l *Level) AllocTerrain() {
	w, h, d := l.GetWidth(), l.GetHeight(), l.GetDepth()
	l.Terrain = make([]TerrainKind, w*h*d)
	l.BiomeMap = make([]string, w*h)
	l.SurfaceMap = make([]int16, w*h)
	for i := range l.SurfaceMap {
		l.SurfaceMap[i] = -1
	}
}

func (l *Level) terrainIdx(x, y, z int) int {
	w, h := l.GetWidth(), l.GetHeight()
	return (z*h+y)*w + x
}

func (l *Level) GetTerrainKind(x, y, z int) TerrainKind {
	if l.Terrain == nil || x < 0 || y < 0 || z < 0 ||
		x >= l.GetWidth() || y >= l.GetHeight() || z >= l.GetDepth() {
		return TKVoid
	}
	return l.Terrain[l.terrainIdx(x, y, z)]
}

func (l *Level) SetTerrainKind(x, y, z int, k TerrainKind) {
	if l.Terrain == nil || x < 0 || y < 0 || z < 0 ||
		x >= l.GetWidth() || y >= l.GetHeight() || z >= l.GetDepth() {
		return
	}
	l.Terrain[l.terrainIdx(x, y, z)] = k
}

func (l *Level) GetBiome(x, y int) string {
	if l.BiomeMap == nil || x < 0 || y < 0 || x >= l.GetWidth() || y >= l.GetHeight() {
		return ""
	}
	return l.BiomeMap[y*l.GetWidth()+x]
}

func (l *Level) SetBiome(x, y int, biome string) {
	if l.BiomeMap == nil || x < 0 || y < 0 || x >= l.GetWidth() || y >= l.GetHeight() {
		return
	}
	l.BiomeMap[y*l.GetWidth()+x] = biome
}

// ColumnsWithBiome returns the (x, y) columns whose biome label equals id, in
// row-major order. Feature placement samples from this directly so a
// biome-restricted feature finds its tiles even when the biome is a small
// fraction of a large map (uniform sampling would mostly miss it). Returns nil
// if the level has no biome map.
func (l *Level) ColumnsWithBiome(id string) [][2]int {
	if l.BiomeMap == nil {
		return nil
	}
	w, h := l.GetWidth(), l.GetHeight()
	cols := make([][2]int, 0, len(l.BiomeMap)/8)
	for y := 0; y < h; y++ {
		base := y * w
		for x := 0; x < w; x++ {
			if l.BiomeMap[base+x] == id {
				cols = append(cols, [2]int{x, y})
			}
		}
	}
	return cols
}

func (l *Level) GetSurfaceZ(x, y int) int {
	if l.SurfaceMap == nil || x < 0 || y < 0 || x >= l.GetWidth() || y >= l.GetHeight() {
		return -1
	}
	return int(l.SurfaceMap[y*l.GetWidth()+x])
}

func (l *Level) SetSurfaceZ(x, y, z int) {
	if l.SurfaceMap == nil || x < 0 || y < 0 || x >= l.GetWidth() || y >= l.GetHeight() {
		return
	}
	l.SurfaceMap[y*l.GetWidth()+x] = int16(z)
}

// Room is a named rectangle on one level of the map.
type Room struct {
	X, Y, Z, W, H int
	Name          string
}

// Module is one module of a station: a rect on one deck.
type Module struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Z    int    `json:"z"`
	W    int    `json:"w"`
	H    int    `json:"h"`
	Name string `json:"name,omitempty"`
	// Door is the entrance the frame opened (x, y on the module's deck).
	DoorX  int    `json:"door_x"`
	DoorY  int    `json:"door_y"`
	Sealed string `json:"sealed,omitempty"`
	Damage int    `json:"damage,omitempty"`
	Event  string `json:"event,omitempty"`
}

// Contains reports whether (x, y, z) lies inside the module's rect.
func (m Module) Contains(x, y, z int) bool {
	return z == m.Z && x >= m.X && x < m.X+m.W && y >= m.Y && y < m.Y+m.H
}

// Center is the module's centre tile.
func (m Module) Center() (int, int, int) { return m.X + m.W/2, m.Y + m.H/2, m.Z }

// ModuleAt is the module holding (x, y, z), nil for none.
func (l *Level) ModuleAt(x, y, z int) *Module {
	for i := range l.Modules {
		if l.Modules[i].Contains(x, y, z) {
			return &l.Modules[i]
		}
	}
	return nil
}

// ModuleByID is the module with that ID, nil for none.
func (l *Level) ModuleByID(id string) *Module {
	for i := range l.Modules {
		if l.Modules[i].ID == id {
			return &l.Modules[i]
		}
	}
	return nil
}

// AddRoom names a rectangle (x, y, w, h) at z.
func (l *Level) AddRoom(x, y, z, w, h int, name string) {
	l.Rooms = append(l.Rooms, Room{X: x, Y: y, Z: z, W: w, H: h, Name: name})
}

// RoomAt is the name of the innermost (last named) room holding (x, y, z),
// "" for none.
func (l *Level) RoomAt(x, y, z int) string {
	for i := len(l.Rooms) - 1; i >= 0; i-- {
		r := l.Rooms[i]
		if z == r.Z && x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
			return r.Name
		}
	}
	return ""
}

// TagRegion records a named anchor point. Multiple anchors per tag are allowed.
func (l *Level) TagRegion(name string, x, y, z int) {
	if l.Regions == nil {
		l.Regions = make(map[string][][3]int)
	}
	l.Regions[name] = append(l.Regions[name], [3]int{x, y, z})
}
