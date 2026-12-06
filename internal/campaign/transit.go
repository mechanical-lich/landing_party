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
	}
}

// TravelCfg is the travel tuning in use.
func TravelCfg() TravelConfig { return genConfig().Travel }

// Transit is the ship between two locations. Saved with the campaign.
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

// InTransit reports a ship between locations.
func (c *Campaign) InTransit() bool { return c != nil && c.Transit != nil }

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

// Plan is what the journey from the ship's location to toID costs in mode.
// A gate jump is always ModeGate, whatever mode asks.
func (c *Campaign) Plan(toID, mode string) TravelPlan {
	fuel := c.FuelCost(toID)
	if c.GateJump(toID) {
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

// JourneyTicks is how long the journey to toID in mode takes, rolled once
// from the campaign seed and the hop (its number and ends): regular speed
// takes its days exactly, an FTL hop its days give or take FTLSpread, and
// one in FTLLongOneIn noticeably longer. The galaxy's random source is not
// touched.
func (c *Campaign) JourneyTicks(toID, mode string) int {
	p := c.Plan(toID, mode)
	if p.Mode != ModeFTL || p.Days == 0 {
		return p.MinTicks
	}
	cfg := TravelCfg()
	rng := c.journeyRNG(c.CurrentLocationID, toID)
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

// JourneyRNG is the source for the rolls of the journey under way (its
// moments: who is exposed, what they meet), from its own number and ends.
func (c *Campaign) JourneyRNG(salt int64) *rand.Rand {
	t := c.Transit
	if t == nil {
		return rand.New(rand.NewSource(c.Seed + salt))
	}
	h := fnv.New64a()
	h.Write([]byte(t.From))
	h.Write([]byte{0})
	h.Write([]byte(t.To))
	return rand.New(rand.NewSource(c.Seed*2_000_029 + int64(t.Seq)*104_729 + int64(h.Sum64()&0x7fffffff) + salt))
}
