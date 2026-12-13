package campaign

import (
	"math"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/objective"
)

// Campaign is the persistent root of a landing_party game: the ship hub, the
// space overworld (Locations), and campaign-wide progress. Only one location's
// level is live at a time; every other location is frozen on disk.
// CampaignVersion is the current campaign-save schema version, stamped at
// generation. Version 2 added the generated history and the star date; older
// campaigns are refused on load rather than migrated (see game.LoadCampaign).
// Version 3 added enemy faction presences, version 4 moved the player's known
// techs onto the player's own presence (Player). Version 5 is the
// pregenerated galaxy (Galaxy): every older save was charted as it went and
// is refused (MigrateCampaign). Version 6 is the move from 24px to 32px
// tiles: level saves hold each entity's sprite coordinates in pixels, so an
// older save would draw the wrong sprites, and is refused. Version 7 is
// colonist lives (stages 0 and 1: no bio-printer, the ship's stasis pods, a
// person's life, job and mood, the job caps); an older save is refused.
// Version 8 is the gate network (Galaxy.Gates replaces the single gate's
// fields); an older save is refused. Version 9 is FTL travel
// (ftl_travel_plan.md, stages 1 and 2: reusable pods that hold the whole
// person, a ship in transit, the hull's open first pod room); an older save
// is refused. Version 10 is farming (farming_plan.md, stage 1: the algae
// vat's growth, the Farmer's tend and harvest orders, the ship's starting
// vat); an older save is refused. Version 11 is the damaged opening
// (expedition_setup_plan.md, stage 0: the drive down, its part on a world,
// the hull's engine room, the dark pod rooms, the dead in the crossing);
// an older save is refused. Version 12 is the expedition's setup
// (expedition_setup_plan.md, stages 1 and 2: the vessel, mission and crew
// size, a hull per vessel); an older save is refused. Version 13 is the
// mission's place (stage 3: the mission's world or vault, what is there
// now, the old charts); an older save is refused. Version 14 is materials
// stage 1 (materials_plan.md: plants drop wood and fruit, the forage order,
// furniture of wood, the hive's and autonz' conversion); an older save is
// refused. Version 15 is materials stage 2 (fibre, resin and hide, the loom,
// press and tannery; a saved plant or animal carries its old drops); an
// older save is refused. Version 16 is farming stage 2 (farm plots and
// grow trays: a grower's crop and sowing, the sow order in the queue, the
// wild crop plants); an older save is refused. Version 17 is hull breach
// stage 1 (hull_breach_plan.md: the suit rack and its suits aboard, a worn
// suit saved on its wearer, the Patch order, the hull's rack spot); an
// older save is refused. Version 18 is materials stage 3 (metal and the
// smelter: costs ask for metal, holds and kits carry it, the autonz' and
// the greys' stockpiles and costs are kept in metal); an older save is
// refused. Version 19 is materials stage 4 (made parts: machine parts,
// circuits and seals; salvaged machine parts are the made item, holds carry
// parts, benches, robots and the ship's machinery cost them); an older save
// is refused.
// Version 20 is wounds stage 1 (wounds_sickness_plan.md: named wounds
// saved on a body, the treatment bed, the Medic's job); an older save is
// refused. Version 21 is the day length plan, stages 1 and 2
// (day_length_plan.md: a star-date day of 18,000 ticks, not 750, so the
// clock, mood reasons, cooldowns, vats' tending, wounds' days and journeys
// in a save are counted in the old day); an older save is refused.
// Wounds stage 2 (wounds_sickness_plan.md) stays on 21 (owner's decision):
// a wound's infection, worst severity and best care and a body's worry are
// new fields that read as zero from a version 21 save (an uninfected wound,
// its worst severity its present one, its best care none); the lasting
// marks are traits (TestWoundsLoadVersion21Shape).
const CampaignVersion = 21

type Campaign struct {
	// Version is the save-schema version (see CampaignVersion).
	Version           int                  `json:"version,omitempty"`
	Name              string               `json:"name"`
	Seed              int64                `json:"seed"`
	CurrentLocationID string               `json:"current_location_id"`
	Locations         map[string]*Location `json:"locations"`
	// Galaxy is the pregenerated galaxy's shape, landfalls and gate
	// (galaxy.go); nil on a campaign built by hand.
	Galaxy *Galaxy `json:"galaxy,omitempty"`
	// Landfall is the index in Galaxy.Landfalls the expedition arrived at;
	// StartID its landfall system, the first jump.
	Landfall int        `json:"landfall"`
	StartID  string     `json:"start_id,omitempty"`
	Ship     *ShipState `json:"ship"`
	// Transit is the ship between two locations, nil while it is at one
	// (transit.go, ftl_travel_plan.md).
	Transit *Transit `json:"transit,omitempty"`
	// StarDate is the single campaign clock, in days since the campaign began.
	// It counts world ticks (TickStarDate, TicksPerDay a day) wherever the
	// player is, stops when the world clock stops, and jumps forward by each
	// jump's day cost (AdvanceDays). Levels keep their own Day/Hour only for
	// the day-night cycle.
	StarDate history.StarDate `json:"star_date"`
	// StarTick counts world ticks into the current star-date day.
	StarTick int `json:"star_tick,omitempty"`
	// JobCaps is the player's cap on each job's holders per colony
	// (colonist lives, stage 1); a job absent or 0 has none.
	JobCaps map[string]int `json:"job_caps,omitempty"`
	// Quests holds per-quest progress (status).
	Quests map[string]*QuestProgress `json:"quests,omitempty"`
	// QuestDefs are the campaign's generated quest definitions, persisted here
	// (the procedural overworld is not re-derivable from a static file).
	// Bound at session start via BindQuests.
	QuestDefs []Quest `json:"quest_defs,omitempty"`
	// GenSeq numbers generated systems and quests; combined with Seed it
	// makes every quest roll deterministic and reproducible across save/load.
	GenSeq int `json:"gen_seq,omitempty"`
	// TravelSeq counts jumps; it advances the per-travel quest roll every
	// jump (even on a miss) so the 1d6 chance actually varies, while staying
	// deterministic and persisted.
	TravelSeq int `json:"travel_seq,omitempty"`
	// Lost is the terminal campaign state: the player's people are gone
	// (a total wipe, or a spreading race with nothing left). There is no
	// win: runs are endless (simulation_direction.md step 1).
	Lost bool `json:"lost,omitempty"`
	// News is alerts the campaign raises off any loaded level (the gate
	// switched on by a rival, a rival leaving through it), posted and
	// cleared by the world manager. Not saved.
	News []string `json:"-"`
	// MilestoneReached: a spreading race's run has held its milestone's
	// worlds at once (SpreadMilestone, recorded once).
	MilestoneReached bool `json:"milestone_reached,omitempty"`
	// KilledTargets is the set of quest IDs whose tagged target entity has
	// died (named bosses / bounty creatures). Persisted so completion
	// survives freeze/thaw and save/load.
	KilledTargets map[string]bool `json:"killed_targets,omitempty"`
	// Player is the player's settlement as a faction presence (faction and
	// doctrine "colony" by default, phase C0): its KnownTechs are the techs
	// the colony has researched, kept here (not on a Settlement) so they
	// persist across planets and save/load, where every faction keeps its
	// own (plan, "Two homes for known techs"). It lives on no location and
	// is never stepped by StepFactions. nil on a campaign built by hand;
	// UnlockTech creates it.
	Player *FactionPresence `json:"player,omitempty"`

	// KnownEntities is the set of blueprint IDs the player has hovered at
	// least once. Populated regardless of whether the Encyclopedia is
	// unlocked, so the bestiary is already populated the moment the research
	// finishes. Persisted across save/load.
	KnownEntities []string `json:"known_entities,omitempty"`

	// TravelEdges counts how many times the ship has jumped directly between
	// each pair of locations, keyed by a canonical unordered pair. The Star Map
	// draws these as trade-route lines that darken with use.
	TravelEdges map[string]int `json:"travel_edges,omitempty"`

	// History is the campaign's generated past (civs, figures, site histories)
	// and, later, the record of play. See internal/history.
	History *history.History `json:"history,omitempty"`
	// DatapadsRead are the datapads the crew has picked up, in the order
	// read, with what each said: the Legends tab lists them for re-reading
	// (datapads.go).
	DatapadsRead []DatapadRead `json:"datapads_read,omitempty"`

	// Tutorial is the guided first landing's progress; nil when the expedition
	// started without it (and on every older save).
	Tutorial *TutorialProgress `json:"tutorial,omitempty"`

	// PatchKits is how many Patch orders still come with their own
	// material: the guided first landing's breach (day length plan, after
	// the owner's review). Such an order starts with its cost delivered, so
	// it never takes the metal the player packs.
	PatchKits int `json:"patch_kits,omitempty"`

	// Opening is a human run's damaged opening (opening.go,
	// expedition_setup_plan.md stage 0); nil on a run that opened sound.
	Opening *Opening `json:"opening,omitempty"`

	// Setup is a human run's vessel, mission and crew size
	// (expedition_setup_plan.md, stages 1 and 2), resolved from New
	// Expedition's rows; nil for an observer run, another race and a
	// campaign built by hand (which get the colony ship).
	Setup *expedition.Chosen `json:"setup,omitempty"`

	// Mission is the mission's place in the galaxy (mission.go,
	// expedition_setup_plan.md stage 3); nil without a setup or with the
	// guided first landing.
	Mission *Mission `json:"mission,omitempty"`

	// FactionCount is the New Expedition "Rival factions" choice the campaign
	// was created with; it scales spread pressure (see faction.go).
	FactionCount int `json:"faction_count,omitempty"`
	// Observer marks an observer run (observer.go): started with observer
	// mode on, no player ship, the expedition a fleet-carried presence.
	// Saved; the whole run is one.
	Observer bool `json:"observer,omitempty"`
	// FactionDay is the last star-date day StepFactions has stepped.
	FactionDay history.StarDate `json:"faction_day,omitempty"`
	// FactionSeq numbers presences (FactionPresence.ID).
	FactionSeq int `json:"faction_seq,omitempty"`
	// Fleets are things in flight between locations (eggs a launcher fired)
	// and faction ships, flying or landed; numbered by FleetSeq.
	Fleets   []Fleet `json:"fleets,omitempty"`
	FleetSeq int     `json:"fleet_seq,omitempty"`
	// Diplomacy is each faction's stance toward the player where it has
	// changed from its doctrine's (faction_ship.go, Stance).
	Diplomacy map[string]string `json:"diplomacy,omitempty"`

	// FactionTable is the campaign's faction instances by key
	// (faction_table.go): additive, rebuilt from the presences for a save
	// from before it.
	FactionTable map[string]*Faction `json:"faction_table,omitempty"`
	// RivalPicks are the rival boxes the run was started with (nil: the
	// Rival factions count alone), for the sidecar and debugging.
	RivalPicks []RivalPick `json:"rival_picks,omitempty"`
	// Encounter is a faction ship met in space awaiting the player's
	// answer, or just answered (phase D; faction_intercept.go).
	Encounter *Encounter `json:"encounter,omitempty"`
	// EncounterSeq numbers boarding locations.
	EncounterSeq int `json:"encounter_seq,omitempty"`

	questByID map[string]*Quest               `json:"-"`
	questEval map[string]*objective.Evaluator `json:"-"`

	// shipOrders are the factions whose mothership builds a ship this day
	// (phase D; built after the fleet pass, never saved).
	shipOrders []string
}

// Day is the star date as a plain day count, for displays and end screens.
func (c *Campaign) Day() int { return int(c.StarDate) }

// TickStarDate advances the campaign clock by one world tick. The world manager
// calls it once per frame of simulation, whether a level is live or the player
// is on the dashboard with only background planets ticking, and never while the
// world clock is stopped.
func (c *Campaign) TickStarDate() {
	c.StarTick++
	if c.StarTick >= history.TicksPerDay {
		c.StarTick = 0
		c.StarDate++
	}
}

// AdvanceDays moves the star date on by whole days (a jump's travel time).
func (c *Campaign) AdvanceDays(days int) {
	if days > 0 {
		c.StarDate += history.StarDate(days)
	}
}

// JumpDays is the travel time of a jump costing fuel: ceil(fuel / N) days, N
// being generation.json's jump_fuel_per_day. A free jump takes no time.
func JumpDays(fuel int) int {
	if fuel <= 0 {
		return 0
	}
	per := genConfig().JumpFuelPerDay
	if per < 1 {
		per = 1
	}
	return (fuel + per - 1) / per
}

// travelEdgeKey builds the canonical (order-independent) key for a location pair.
func travelEdgeKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "\x00" + b
}

// RecordTravel increments the traversal count for the fromID↔toID route.
func (c *Campaign) RecordTravel(fromID, toID string) {
	if fromID == "" || toID == "" || fromID == toID {
		return
	}
	if c.TravelEdges == nil {
		c.TravelEdges = map[string]int{}
	}
	c.TravelEdges[travelEdgeKey(fromID, toID)]++
}

// TravelRoute is one traversed route between two locations with its use count.
type TravelRoute struct {
	A, B  string
	Count int
}

// TravelRoutes returns every recorded route, for rendering on the Star Map.
func (c *Campaign) TravelRoutes() []TravelRoute {
	out := make([]TravelRoute, 0, len(c.TravelEdges))
	for k, n := range c.TravelEdges {
		if i := strings.IndexByte(k, 0); i >= 0 {
			out = append(out, TravelRoute{A: k[:i], B: k[i+1:], Count: n})
		}
	}
	return out
}

// AdriftKind marks the Wreck Site: the empty point in space where the damaged
// life-raft came to rest and every expedition begins. It has no map or
// scenario, never generates a level, and cannot be landed on, so the first act
// of a campaign is choosing a destination. Travelling there again is refused.
const AdriftKind = "adrift"

// AdriftLocationID is the fixed ID of the Wreck Site.
const AdriftLocationID = "adrift"

// IsAdrift reports whether the ship sits in empty space with nothing to
// orbit or land on: the Wreck Site, or the gate.
func (c *Campaign) IsAdrift() bool {
	loc := c.CurrentLocation()
	return loc != nil && (loc.Kind == AdriftKind || loc.Kind == GateKind)
}

// HasSite reports whether a location can hold a level: not the gate, not the
// Wreck Site.
func (l *Location) HasSite() bool {
	return l != nil && l.Kind != GateKind && l.Kind != AdriftKind
}

// DefaultPlayerDoctrine is the player's doctrine when nothing chooses one:
// today's colony. A title-screen race choice (phase F) sets
// GenOptions.Doctrine instead.
const DefaultPlayerDoctrine = "colony"

// NewPlayerPresence is the player's presence running doctrine ("" is
// DefaultPlayerDoctrine).
func NewPlayerPresence(doctrine string) *FactionPresence {
	if doctrine == "" {
		doctrine = DefaultPlayerDoctrine
	}
	faction := doctrine
	if doctrine != DefaultPlayerDoctrine {
		// A race (phase F) plays under the player's own faction key, never
		// its doctrine's, so a rival of the same doctrine (rival greys, a
		// rival hive) stays a rival.
		faction = PlayerFaction
	}
	return &FactionPresence{ID: PlayerPresenceID, Faction: faction, Doctrine: doctrine, LastShotDay: NeverFired}
}

// PlayerPresenceID is the player's presence's ID; FactionSeq never makes it.
const PlayerPresenceID = "player"

// KnownTechs is the tech keys the colony has researched (the player
// presence's).
func (c *Campaign) KnownTechs() []string {
	if c.Player == nil {
		return nil
	}
	return c.Player.KnownTechs
}

// HasTech reports whether the campaign has researched the given tech key.
func (c *Campaign) HasTech(key string) bool {
	for _, k := range c.KnownTechs() {
		if k == key {
			return true
		}
	}
	return false
}

// UnlockTech adds key to the player's known techs if not already present.
func (c *Campaign) UnlockTech(key string) {
	if c.HasTech(key) {
		return
	}
	if c.Player == nil {
		c.Player = NewPlayerPresence("")
	}
	c.Player.KnownTechs = append(c.Player.KnownTechs, key)
}

// Ship-scanner research chains. A level is the count of consecutive techs
// researched from the front of each chain.
var (
	scannerPowerTechs   = []string{"ship_scanner_1", "ship_scanner_2", "ship_scanner_3"}
	scanEfficiencyTechs = []string{"scan_efficiency_1", "scan_efficiency_2"}
)

func (c *Campaign) techChainLevel(chain []string) int {
	n := 0
	for _, k := range chain {
		if !c.HasTech(k) {
			break
		}
		n++
	}
	return n
}

// ScannerLevel is the ship scanner's power level (0 = no scanner researched).
func (c *Campaign) ScannerLevel() int { return c.techChainLevel(scannerPowerTechs) }

// ScanFuelCost is the fuel one scan burns at the current efficiency research.
func (c *Campaign) ScanFuelCost() int {
	costs := genConfig().ScanFuelCosts
	if len(costs) == 0 {
		return 0
	}
	lvl := c.techChainLevel(scanEfficiencyTechs)
	if lvl >= len(costs) {
		lvl = len(costs) - 1
	}
	return costs[lvl]
}

// KnownTechSet returns KnownTechs as a set for O(1) lookup.
func (c *Campaign) KnownTechSet() map[string]bool {
	set := make(map[string]bool, len(c.KnownTechs()))
	for _, k := range c.KnownTechs() {
		set[k] = true
	}
	return set
}

// IsKnownEntity reports whether blueprint has been registered in the
// Encyclopedia (i.e. the player has hovered an entity of this type at least
// once).
func (c *Campaign) IsKnownEntity(blueprint string) bool {
	for _, b := range c.KnownEntities {
		if b == blueprint {
			return true
		}
	}
	return false
}

// AddKnownEntity registers blueprint in the Encyclopedia. Returns true if the
// blueprint was newly added; false if it was already known (or empty). The
// boolean lets the hover hot path emit a one-shot "newly catalogued" message
// without keeping a separate dedup set.
func (c *Campaign) AddKnownEntity(blueprint string) bool {
	if blueprint == "" || c.IsKnownEntity(blueprint) {
		return false
	}
	c.KnownEntities = append(c.KnownEntities, blueprint)
	return true
}

// KnownEntitySet returns KnownEntities as a set for O(1) lookup.
func (c *Campaign) KnownEntitySet() map[string]bool {
	set := make(map[string]bool, len(c.KnownEntities))
	for _, b := range c.KnownEntities {
		set[b] = true
	}
	return set
}

// MarkTargetKilled records that the tagged target for questID has died.
func (c *Campaign) MarkTargetKilled(questID string) {
	if questID == "" {
		return
	}
	if c.KilledTargets == nil {
		c.KilledTargets = map[string]bool{}
	}
	c.KilledTargets[questID] = true
}

// CurrentLocation returns the descriptor for the location the landing party is
// currently on, or nil if none is set.
func (c *Campaign) CurrentLocation() *Location {
	if c == nil {
		return nil
	}
	return c.Locations[c.CurrentLocationID]
}

// FuelCost returns the fuel needed to travel from the ship's current location
// to toID: zero if it is the current location, the gates' flat jump_fuel
// from a lit gate to another (GateJump), otherwise the rounded star-map
// distance between them.
func (c *Campaign) FuelCost(toID string) int {
	to := c.Locations[toID]
	if to == nil || toID == c.CurrentLocationID {
		return 0
	}
	if c.GateJump(toID) {
		return gateJumpFuel() // through the gates: a flat cost, whatever the distance
	}
	from := c.Locations[c.CurrentLocationID]
	if from == nil {
		return 0
	}
	return int(math.Round(math.Hypot(to.X-from.X, to.Y-from.Y)))
}

// MapLocations returns every location the Star Map draws: those the player
// has seen (identified or not), the Wreck Site, the Training Ground and
// boarding decks.
func (c *Campaign) MapLocations() []*Location {
	out := make([]*Location, 0, len(c.Locations))
	for _, loc := range c.Locations {
		if c.IsSeen(loc) {
			out = append(out, loc)
		}
	}
	return out
}

// IsSeen reports whether the player has seen loc: Seen, or identified (an
// identified location is always seen).
func (c *Campaign) IsSeen(loc *Location) bool {
	return loc != nil && (loc.Seen || loc.Identified || !loc.GalaxyPoint())
}

// GalaxyPoint reports whether loc is one of the galaxy's systems or the gate
// (what sight reveals), not the Wreck Site, the Training Ground or a
// boarding deck (always on the map).
func (l *Location) GalaxyPoint() bool {
	return l != nil && (l.Kind == GateKind || (l.HasSite() && l.Kind != EncounterKind && !l.Tutorial))
}

// See makes loc seen; it reports whether that was news.
func (c *Campaign) See(loc *Location) bool {
	if loc == nil || c.IsSeen(loc) {
		return false
	}
	loc.Seen = true
	return true
}

// SightRange is how far round the ship systems become seen: generation's
// sight_range (or the galaxy size's own) plus sight_bonus by scanner level.
func (c *Campaign) SightRange() float64 {
	cfg := genConfig()
	r := cfg.SightRange
	if c.Galaxy != nil {
		if sz := cfg.Galaxy.size(c.Galaxy.Size); sz.ID == c.Galaxy.Size && sz.SightRange > 0 {
			r = sz.SightRange
		}
	}
	if lvl := c.ScannerLevel(); lvl > 0 && len(cfg.SightBonus) > 0 {
		r += cfg.SightBonus[min(lvl, len(cfg.SightBonus))-1]
	}
	return r
}

// SeeWithin makes every system and the gate within r of (x, y) seen,
// returning the newly seen.
func (c *Campaign) SeeWithin(x, y, r float64) []*Location {
	var out []*Location
	for _, l := range c.sortedLocations() {
		if !l.GalaxyPoint() {
			continue
		}
		if math.Hypot(l.X-x, l.Y-y) <= r && c.See(l) {
			out = append(out, l)
		}
	}
	return out
}

// SeeAround makes everything within the ship's sight range of loc seen (on
// arrival, and at the start from the landfall point).
func (c *Campaign) SeeAround(loc *Location) []*Location {
	if loc == nil {
		return nil
	}
	return c.SeeWithin(loc.X, loc.Y, c.SightRange())
}

// SeenCount is how many of the galaxy's systems (and the gate) the player has
// seen.
func (c *Campaign) SeenCount() int {
	n := 0
	for _, l := range c.Locations {
		if l.GalaxyPoint() && c.IsSeen(l) {
			n++
		}
	}
	return n
}

// KnownName is loc's name as the player knows it: "Unidentified system"
// until it is identified.
func (c *Campaign) KnownName(loc *Location) string {
	if loc == nil {
		return ""
	}
	if !loc.Identified {
		return UnidentifiedName
	}
	return loc.Name
}

// UnidentifiedName is what the Star Map calls a system nobody has identified.
const UnidentifiedName = "Unidentified system" // DRAFT

// Identify makes loc identified; it reports whether that was news. A
// gate identified shows what it is: dark, with its controls on the world
// beside it, which is identified with it; or lit.
func (c *Campaign) Identify(loc *Location) bool {
	if loc == nil || loc.Identified {
		return false
	}
	loc.Identified = true
	loc.Seen = true
	if loc.Kind == GateKind {
		g := c.GateAt(loc.ID)
		loc.Summary = c.GateSummaryOf(g)
		c.Identify(c.ControlsOf(g))
	}
	return true
}

// IdentifiedCount is how many of the galaxy's systems (and the gate) the
// player has identified, and how many there are.
func (c *Campaign) IdentifiedCount() (known, total int) {
	for _, l := range c.Locations {
		if l.Kind == GateKind || (l.HasSite() && l.Kind != EncounterKind && !l.Tutorial && !l.Mission) {
			total++
			if l.Identified {
				known++
			}
		}
	}
	return known, total
}
