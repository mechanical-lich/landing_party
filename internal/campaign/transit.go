package campaign

import (
	"hash/fnv"
	"math"
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/history"
)

// Travel modes and the ship in transit (docs/brainstorm/ftl_travel_plan.md,
// stage 2). A journey that takes days is a state of the campaign: the ship
// has left, has not arrived, and has ticks left. The world manager steps it
// with the campaign clock and finishes it on arrival
// (internal/game/journey.go); the galaxy lives through every day of it.

// Travel modes.
const (
	// ModeFTL is the drive: the distance in fuel, its days give or take,
	// safe only with everyone asleep.
	ModeFTL = "ftl"
	// ModeRegular is regular speed: less fuel, many more days, safe awake.
	ModeRegular = "regular"
	// ModeGate is a jump between two lit gates: flat fuel, no days.
	ModeGate = "gate"
)

// TravelConfig is generation.json's "travel" block.
type TravelConfig struct {
	RegularFuelMult   float64 `json:"regular_fuel_mult"`
	RegularDaysMult   int     `json:"regular_days_mult"`
	FTLSpread         float64 `json:"ftl_spread"`
	FTLLongOneIn      int     `json:"ftl_long_one_in"`
	FTLLongMin        float64 `json:"ftl_long_min"`
	FTLLongMax        float64 `json:"ftl_long_max"`
	FFTicksPerFrame   int     `json:"ff_ticks_per_frame"`
	AutoTicksPerFrame int     `json:"auto_ticks_per_frame"`
	FrameBudgetMS     int     `json:"frame_budget_ms"`

	// Exposure (stage 3): an awake FTL hop has a moment every ExposureEvery
	// ticks; at each, everyone awake aboard rolls ExposureChance (scaled by
	// the shield, stage 4) and on a hit draws an outcome by weight.
	ExposureEvery  int             `json:"exposure_every"`
	ExposureChance float64         `json:"exposure_chance"`
	Outcomes       []OutcomeWeight `json:"outcomes"`

	// Shield is the transit shield's tuning (stage 4).
	Shield ShieldConfig `json:"shield"`

	// Stations is what the ship's stations and their people do to a
	// journey and the ship's upkeep (ship_stations_plan.md, stage 2a).
	Stations StationsConfig `json:"stations"`

	// Stage 5. RobotOutcomes is a robot's table (corrupt, turned), rolled
	// at the same chance as a person's. At each moment the ship rolls
	// ShipChancePerAwake for everyone awake aboard (decision 3: each adds a
	// little), scaled by the shield; a hit draws from ShipOutcomes, where
	// "incursion" counts only on a hop of LongHopDays or more behind a
	// shield that is not sound.
	RobotOutcomes      []OutcomeWeight `json:"robot_outcomes"`
	ShipChancePerAwake float64         `json:"ship_chance_per_awake"`
	ShipOutcomes       []OutcomeWeight `json:"ship_outcomes"`
	LongHopDays        int             `json:"long_hop_days"`
	// HauntMood is the mood weight on everyone aboard each day while a
	// thing a hop left is aboard; ShunReach how near it nobody works.
	ShunReach int `json:"shun_reach"`

	// Stage 6: a rival ship's straight flight goes wrong with
	// RivalWrongPerDay for each day of it; RivalCryoPercent of the derelicts
	// still have sleepers in the cryo bay.
	RivalWrongPerDay float64 `json:"rival_wrong_per_day"`
	RivalCryoPercent int     `json:"rival_cryo_percent"`
}

// ShieldConfig is the transit shield's tuning (generation.json
// travel.shield).
type ShieldConfig struct {
	WearPerFuel      float64 `json:"wear_per_fuel"`
	SoundAbove       int     `json:"sound_above"`
	FailingBelow     int     `json:"failing_below"`
	WornExposureMax  float64 `json:"worn_exposure_max"`
	FailingExposure  float64 `json:"failing_exposure"`
	FailingPodChance float64 `json:"failing_pod_chance"`
	AsleepPodOneIn   int     `json:"asleep_pod_one_in"`
	RepairAmount     int     `json:"repair_amount"`
}

// StationsConfig is generation.json travel.stations: the bridge and the
// engine room (ship_stations_plan.md, stage 2a). Every number is a draft.
type StationsConfig struct {
	// PilotDaysMult is a regular-speed journey's days, as a multiple of an
	// FTL hop's, with a Pilot at the helm the whole way (RegularDaysMult
	// with nobody there). Cover gives half the difference.
	PilotDaysMult float64 `json:"pilot_days_mult"`
	// NavFuelCut is the share of a journey's fuel a Navigator at the
	// navigation table saves: an FTL hop's when staffed as it leaves, a
	// regular-speed journey's by the share of it staffed (given back on
	// arrival).
	NavFuelCut float64 `json:"nav_fuel_cut"`
	// NavPlotDays is how long a plot at the navigation table holds for an
	// FTL hop (the Navigator plots it before the crew sleep).
	NavPlotDays float64 `json:"nav_plot_days"`
	// SensorsScanCut is the share of a scan's fuel the sensor console
	// staffed at the press saves.
	SensorsScanCut float64 `json:"sensors_scan_cut"`
	// CoverShare is what a bridge officer at another's bridge station
	// gives of its bonus.
	CoverShare float64 `json:"cover_share"`
	// DriveDriftPerDay is the drive's condition lost a day under way;
	// EngineerPerDay what an Engineer at the engine room the whole day
	// restores; DriveFloor the condition it settles at with none.
	DriveDriftPerDay float64 `json:"drive_drift_per_day"`
	EngineerPerDay   float64 `json:"engineer_per_day"`
	DriveFloor       float64 `json:"drive_floor"`
	// Below DriveMark a journey takes longer, up to DriveSlowAtFloor more
	// (0.2: a fifth longer) at the floor.
	DriveMark        float64 `json:"drive_mark"`
	DriveSlowAtFloor float64 `json:"drive_slow_at_floor"`
	// ShieldFloor is the condition an FTL hop's wear stops at;
	// ShieldPerDay what an Engineer at the engine room the whole day
	// restores of it, up to full.
	ShieldFloor  int     `json:"shield_floor"`
	ShieldPerDay float64 `json:"shield_per_day"`
	// MinAwake is the fewest a ship may have awake, whatever its beds.
	MinAwake int `json:"min_awake"`
	// SampleTicks is how often the stations' people are looked at (and the
	// ship's air, stage 2b).
	SampleTicks int `json:"sample_ticks"`
	// Air is the ship's air (ship_stations_plan.md, stage 2b).
	Air AirConfig `json:"air"`
	// LifeSupport is what keeps it (stage 2b, build stage 2).
	LifeSupport LifeSupportConfig `json:"life_support"`
	// Guns is the ship's guns (ship_combat_plan.md, stage 1).
	Guns GunsConfig `json:"guns"`
}

// GunsConfig is generation.json travel.stations.guns (DRAFT numbers): the
// ship's guns and what a hit does.
type GunsConfig struct {
	// Munition is the item a gun takes one of a shot.
	Munition string `json:"munition"`
	// HullFull is a whole ship's hull.
	HullFull int `json:"hull_full"`
	// One hit in HoleOneIn opens a hole of 1 to HoleTiles tiles.
	HoleOneIn int `json:"hole_one_in"`
	HoleTiles int `json:"hole_tiles"`
	// NeverWrecked are fixtures a hit leaves standing; Wreckage is what is
	// left of any other; Marks are what a hit leaves on the bare deck.
	NeverWrecked []string `json:"never_wrecked"`
	Wreckage     string   `json:"wreckage"`
	// WreckageOf is what is left of some kinds of fixture instead, the first
	// that names a word of its blueprint.
	WreckageOf []WreckKind `json:"wreckage_of"`
	Marks      []string    `json:"marks"`
	// Kinds is each gun, by its blueprint.
	Kinds map[string]GunKind `json:"kinds"`
	// Armour is the share of the hull each hit would take that the armour of
	// a player's ship of a make keeps, in a fight (a rival's by class:
	// ShipClassGuns.Armour).
	Armour map[string]float64 `json:"armour"`
	// Rivals is what a ship that is not the player's fights with, by class;
	// a class left out cannot be fought. Fight is how a fight goes
	// (ship_fight.go).
	Rivals map[string]ShipClassGuns `json:"rivals"`
	Fight  FightConfig              `json:"fight"`
}

// GunKind is one gun: it fires every ReloadTicks when fully staffed, and a
// hit takes Hull off the other ship's.
type GunKind struct {
	ReloadTicks int `json:"reload_ticks"`
	Hull        int `json:"hull"`
	// GunsHurt and EnginesHurt are what a shot aimed at the other ship's
	// guns or engines, and on the mark, takes off one gun's condition or the
	// engines' (of 100), beside the hull.
	GunsHurt    float64 `json:"guns_hurt"`
	EnginesHurt float64 `json:"engines_hurt"`
	// Munitions is what a shot takes from the hold (0: power alone).
	Munitions int `json:"munitions"`
	// Pierces reports that armour takes nothing off its hits; HoleOneIn is
	// the gun's own GunsConfig.HoleOneIn (0: that one).
	Pierces   bool `json:"pierces,omitempty"`
	HoleOneIn int  `json:"hole_one_in,omitempty"`
	// Loaded reports a gun loaded as a fight begins: its first shot waits
	// for nobody but a Gunner.
	Loaded bool `json:"loaded,omitempty"`
	// Firing is the cells of ship_damage.png (x, y) drawn over the gun as it
	// fires, one after another.
	Firing [][2]int `json:"firing"`
}

// WreckKind is the wreckage left of fixtures whose blueprint holds one of
// Words.
type WreckKind struct {
	Blueprint string   `json:"blueprint"`
	Words     []string `json:"words"`
}

// LifeSupportConfig is generation.json travel.stations.life_support (DRAFT
// numbers): life support's condition, worn by the people awake aboard.
type LifeSupportConfig struct {
	// WearPerAwake is the condition lost a day for each person awake
	// aboard; PerDay what Life support at the unit the whole day restores;
	// Floor the condition it settles at with nobody there.
	WearPerAwake float64 `json:"wear_per_awake"`
	PerDay       float64 `json:"per_day"`
	Floor        float64 `json:"floor"`
	// Below Mark the air is stale: a mood on everyone awake aboard, and a
	// patched room takes StaleRefillMult times as long to refill.
	Mark            float64 `json:"mark"`
	StaleRefillMult float64 `json:"stale_refill_mult"`
}

// AirConfig is generation.json travel.stations.air (DRAFT numbers).
type AirConfig struct {
	// HarmTurns is how many of a person's turns without air take one
	// health.
	HarmTurns int `json:"harm_turns"`
	// RefillTicks is how long a compartment takes to have air again once
	// its last breach is patched, at most.
	RefillTicks int `json:"refill_ticks"`
	// RefillPerTile is how long it takes for each tile of a small one, up
	// to RefillTicks (0: RefillTicks whatever its size).
	RefillPerTile int `json:"refill_ticks_per_tile"`
	// AirlockSteps is what going through an airlock counts for on a route,
	// in steps; AirlockGiveUp how many of a person's turns they wait at one
	// for the same thing before their order goes back in the queue.
	AirlockSteps  int `json:"airlock_steps"`
	AirlockGiveUp int `json:"airlock_give_up_turns"`
}

// OutcomeWeight is one exposure outcome and its weight.
type OutcomeWeight struct {
	ID     string `json:"id"`
	Weight int    `json:"weight"`
}

func defaultTravelConfig() TravelConfig {
	return TravelConfig{
		RegularFuelMult: 0.5, RegularDaysMult: 4,
		FTLSpread: 0.1, FTLLongOneIn: 8, FTLLongMin: 0.25, FTLLongMax: 0.5,
		FFTicksPerFrame: 960, AutoTicksPerFrame: 72000, FrameBudgetMS: 14,
		ExposureEvery: history.TicksPerDay / 2, ExposureChance: 0.18,
		Outcomes:           []OutcomeWeight{{ID: "shaken", Weight: 84}, {ID: "marked", Weight: 14}, {ID: "changed", Weight: 2}},
		RobotOutcomes:      []OutcomeWeight{{ID: "corrupt", Weight: 80}, {ID: "turned", Weight: 20}},
		ShipChancePerAwake: 0.002, ShipOutcomes: []OutcomeWeight{{ID: "haunt", Weight: 75}, {ID: "incursion", Weight: 25}},
		LongHopDays: 6, ShunReach: 3,
		RivalWrongPerDay: 0.004, RivalCryoPercent: 40,
		Shield: ShieldConfig{WearPerFuel: 0.5, SoundAbove: 60, FailingBelow: 25, WornExposureMax: 2, FailingExposure: 3,
			FailingPodChance: 0.06, AsleepPodOneIn: 60, RepairAmount: 25},
		Stations: StationsConfig{PilotDaysMult: 3, NavFuelCut: 0.15, NavPlotDays: 1, SensorsScanCut: 0.25, CoverShare: 0.5,
			DriveDriftPerDay: 1, EngineerPerDay: 3, DriveFloor: 50, DriveMark: 70, DriveSlowAtFloor: 0.2,
			ShieldFloor: 25, ShieldPerDay: 5, MinAwake: 12, SampleTicks: 10,
			Air:         AirConfig{HarmTurns: 4, RefillTicks: 750, AirlockSteps: 25, AirlockGiveUp: 60},
			LifeSupport: LifeSupportConfig{WearPerAwake: 0.25, PerDay: 4, Floor: 50, Mark: 70, StaleRefillMult: 2},
			Guns: GunsConfig{Munition: "munitions", HullFull: 100, HoleOneIn: 3, HoleTiles: 2, NeverWrecked: []string{"helm"},
				Wreckage: "wrecked_machine", Marks: []string{"hit_scorch", "hit_scorch_wide"},
				Kinds: map[string]GunKind{"autocannon": {ReloadTicks: 300, Hull: 8, GunsHurt: 25, EnginesHurt: 34, Munitions: 1, Firing: [][2]int{{0, 64}, {32, 64}}},
					"beam_lance":   {ReloadTicks: 300, Hull: 4, GunsHurt: 50, EnginesHurt: 50, Firing: [][2]int{{64, 64}, {96, 64}}},
					"torpedo_tube": {ReloadTicks: 900, Hull: 30, Loaded: true, GunsHurt: 25, EnginesHurt: 34, Munitions: 3, Pierces: true, HoleOneIn: 1, Firing: [][2]int{{128, 64}, {160, 64}}},
				},
				Armour: map[string]float64{"military": 0.25, "warship": 0.25},
				Rivals: map[string]ShipClassGuns{
					"scout":     {Hull: 60, Guns: 1, ReloadTicks: 600, HullPerHit: 8},
					"freighter": {Hull: 100, Guns: 1, ReloadTicks: 300, HullPerHit: 8},
					"colony":    {Hull: 100, Guns: 1, ReloadTicks: 300, HullPerHit: 8},
					"warship":   {Hull: 110, Guns: 2, ReloadTicks: 300, HullPerHit: 8, Armour: 0.25},
				},
				Fight: FightConfig{ReadyTicks: 500, BreakTicks: 300, FleeBelow: 0.25, FleeTicks: 600, FleeChance: 0.25, FleeDisarmed: 0.5,
					OnMark: 0.5, SensorsMark: 0.2, MarkHull: 0.5, EngineRoom: "Engine Room", PilotBreak: 0.15, BreakLeast: 0.05,
					HurtReach: 1, HurtKinds: []string{"cut", "burn", "break"}, HurtSeverity: map[string]int{"minor": 70, "serious": 25, "grave": 5},
					HurtHealth: 6, ClearTicks: 4500, RepairHull: 10, HullLow: 0.25,
					GunHurt: 60, DriveHurt: 40, AirHurt: 25, ShieldHurt: 25, GunWorksFrom: 50,
					DriveCatch: 0.4, CatchMost: 0.9, MendPerTick: 0.06}}},
	}
}

// TravelCfg is the travel tuning in use.
func TravelCfg() TravelConfig { return genConfig().Travel }

// Transit is a ship between two locations (Ship.Transit). Saved with the
// campaign.
type Transit struct {
	From string `json:"from"`
	To   string `json:"to"`
	Mode string `json:"mode"`
	// Ticks is the journey's whole length in world ticks, Done how many
	// have passed.
	Ticks int `json:"ticks"`
	Done  int `json:"done,omitempty"`
	// Fuel is what the journey cost (spent on leaving).
	Fuel int `json:"fuel,omitempty"`
	// Seq is the journey's number (TravelSeq when it left), for its rolls.
	Seq int `json:"seq,omitempty"`
	// Met is a faction ship the journey will meet, found as it left and
	// answered on arrival (phase D, interception).
	Met *Encounter `json:"met,omitempty"`
	// Events are the journey's moments not yet spent, by the tick they
	// fall on (the awake hop's mood, later the exposure rolls).
	Events []TransitEvent `json:"events,omitempty"`

	// Ship stations (ship_stations_plan.md, stage 2a). A journey's ticks of
	// progress (Done) can run faster or slower than the clock: a Pilot at
	// the helm speeds a regular-speed journey, a worn drive slows any.
	// Carry is the part of a tick of progress not yet counted, in
	// thousandths; Gained and Lost are the ticks of progress the helm gave
	// and the worn drive took. Elapsed is the clock's ticks since leaving,
	// and Nav the ticks the navigation table was staffed over them, a
	// navigator's tick counting 2 and a bridge officer's cover 1.
	Carry   int `json:"carry,omitempty"`
	Gained  int `json:"gained,omitempty"`
	Lost    int `json:"lost,omitempty"`
	Elapsed int `json:"elapsed,omitempty"`
	Nav     int `json:"nav,omitempty"`
}

// TransitEvent is one moment of a journey: what happens (Kind), to whom
// (Who: a stable id, "" the ship), at which tick of the journey.
type TransitEvent struct {
	At   int    `json:"at"`
	Kind string `json:"kind"`
	Who  string `json:"who,omitempty"`
	Arg  string `json:"arg,omitempty"`
	Done bool   `json:"done,omitempty"`
}

// Left is the journey's ticks still to go.
func (t *Transit) Left() int {
	if t == nil {
		return 0
	}
	return max(0, t.Ticks-t.Done)
}

// DaysLeft is the journey's time still to go in star-date days.
func (t *Transit) DaysLeft() float64 {
	return float64(t.Left()) / float64(history.TicksPerDay)
}

// TravelPlan is what a journey to a destination costs in one mode: its fuel
// and its length in ticks, from MinTicks to MaxTicks (an FTL hop varies;
// it can also run long, beyond MaxTicks).
type TravelPlan struct {
	Mode     string
	Fuel     int
	Days     int // the nominal days
	MinTicks int
	MaxTicks int
	// CanRunLong: an FTL hop may come out noticeably later than MaxTicks.
	CanRunLong bool
}

// MinDays and MaxDays are the plan's length in whole days, rounded out.
func (p TravelPlan) MinDays() int {
	return p.MinTicks / history.TicksPerDay
}
func (p TravelPlan) MaxDays() int {
	return (p.MaxTicks + history.TicksPerDay - 1) / history.TicksPerDay
}

// Plan is what s's journey from its place to toID costs in mode. A gate
// jump is always ModeGate, whatever mode asks.
func (c *Campaign) Plan(s *Ship, toID, mode string) TravelPlan {
	fuel := c.FuelCost(s, toID)
	if c.GateJump(s, toID) {
		d := max(GateCfg().JumpDays, 0)
		return TravelPlan{Mode: ModeGate, Fuel: fuel, Days: d, MinTicks: d * history.TicksPerDay, MaxTicks: d * history.TicksPerDay}
	}
	cfg := TravelCfg()
	days := JumpDays(fuel)
	switch mode {
	case ModeRegular:
		f := int(math.Ceil(float64(fuel) * cfg.RegularFuelMult))
		d := days * max(cfg.RegularDaysMult, 1)
		return TravelPlan{Mode: ModeRegular, Fuel: f, Days: d, MinTicks: d * history.TicksPerDay, MaxTicks: d * history.TicksPerDay}
	default:
		nom := float64(days * history.TicksPerDay)
		return TravelPlan{Mode: ModeFTL, Fuel: fuel, Days: days,
			MinTicks: int(math.Round(nom * (1 - cfg.FTLSpread))), MaxTicks: int(math.Round(nom * (1 + cfg.FTLSpread))),
			CanRunLong: days > 0 && cfg.FTLLongOneIn > 0}
	}
}

// JourneyTicks is how long s's journey to toID in mode takes, rolled once
// from the campaign seed and the hop (its number and ends): regular speed
// takes its days exactly, an FTL hop its days give or take FTLSpread, and
// one in FTLLongOneIn noticeably longer. The galaxy's random source is not
// touched.
func (c *Campaign) JourneyTicks(s *Ship, toID, mode string) int {
	p := c.Plan(s, toID, mode)
	if p.Mode != ModeFTL || p.Days == 0 {
		return p.MinTicks
	}
	cfg := TravelCfg()
	rng := c.journeyRNG(s.LocationID, toID)
	r := (rng.Float64()*2 - 1) * cfg.FTLSpread
	if cfg.FTLLongOneIn > 0 && rng.Intn(cfg.FTLLongOneIn) == 0 {
		r += cfg.FTLLongMin + rng.Float64()*max(0, cfg.FTLLongMax-cfg.FTLLongMin)
	}
	return max(1, int(math.Round(float64(p.Days*history.TicksPerDay)*(1+r))))
}

// journeyRNG is the source of a journey's rolls: the campaign seed, the
// journey's number and its two ends.
func (c *Campaign) journeyRNG(from, to string) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte(from))
	h.Write([]byte{0})
	h.Write([]byte(to))
	return rand.New(rand.NewSource(c.Seed*1_000_003 + int64(c.TravelSeq)*7919 + int64(h.Sum64()&0x7fffffff)))
}

// JourneyRNG is the source for the rolls of t, a journey under way (its
// moments: who is exposed, what they meet), from its own number and ends.
func (c *Campaign) JourneyRNG(t *Transit, salt int64) *rand.Rand {
	if t == nil {
		return rand.New(rand.NewSource(c.Seed + salt))
	}
	h := fnv.New64a()
	h.Write([]byte(t.From))
	h.Write([]byte{0})
	h.Write([]byte(t.To))
	return rand.New(rand.NewSource(c.Seed*2_000_029 + int64(t.Seq)*104_729 + int64(h.Sum64()&0x7fffffff) + salt))
}
