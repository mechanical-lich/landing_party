package campaign

import (
	"math/rand"
)

// The damaged opening (docs/brainstorm/expedition_setup_plan.md, stage 0):
// a human run opens with the ship just out of FTL, late and hurt. The FTL
// drive is down and the ship is on auxiliary power until a part fetched
// from a nearby world is fitted. The game package lays the damage aboard
// (internal/game/opening.go); this file holds what the campaign saves and
// the part's place in the galaxy.

// OpeningConfig is the opening's tuning (generation.json "opening"). Every
// number is DRAFT for the owner.
type OpeningConfig struct {
	DeadMin         int      `json:"dead_min"`
	DeadMax         int      `json:"dead_max"`
	MinSurvivors    int      `json:"min_survivors"`
	MinWakeable     int      `json:"min_wakeable"`
	DarkPodRooms    int      `json:"dark_pod_rooms"`
	DebrisMin       int      `json:"debris_min"`
	DebrisMax       int      `json:"debris_max"`
	BreachOneIn     int      `json:"breach_one_in"`
	BreachTilesMin  int      `json:"breach_tiles_min"`
	BreachTilesMax  int      `json:"breach_tiles_max"`
	ShieldMin       int      `json:"shield_min"`
	ShieldMax       int      `json:"shield_max"`
	AuxAmbient      int      `json:"aux_ambient"`
	PoweredStations []string `json:"powered_stations"`
	ResearchPowered bool     `json:"research_powered"`
	PartDistanceMin int      `json:"part_distance_min"`
	PartDistanceMax int      `json:"part_distance_max"`
	TutorialPartOff [2]int   `json:"tutorial_part_offset"`
}

// defaultOpeningConfig is the opening without a data file.
func defaultOpeningConfig() OpeningConfig {
	return OpeningConfig{
		DeadMin: 1, DeadMax: 3, MinSurvivors: 6, MinWakeable: 4, DarkPodRooms: 2,
		DebrisMin: 2, DebrisMax: 4, BreachOneIn: 2, BreachTilesMin: 2, BreachTilesMax: 4,
		ShieldMin: 45, ShieldMax: 80, AuxAmbient: 45, ResearchPowered: true,
		PartDistanceMin: 6, PartDistanceMax: 12, TutorialPartOff: [2]int{-1, -7},
	}
}

// Opening is a ship's damage from the crossing (Ship.Opening), saved; nil
// on a ship that opened sound (another race, an observer run, or the test
// and vmtest switch).
type Opening struct {
	// DriveDown holds until the FTL drive is repaired: no FTL, the long
	// scanner dark, the dark pod rooms shut, the powered stations aboard
	// waiting, the ship on auxiliary light.
	DriveDown bool `json:"drive_down"`
	// PartAt is the location the drive's part lies on: the landfall system
	// (StartID), or the Training Ground in the guided first landing.
	PartAt string `json:"part_at,omitempty"`
	// Dead names the sleepers who died in the crossing, in pod order.
	Dead []string `json:"dead,omitempty"`
	// RestoredDay is the star date the drive came back (0 while down).
	RestoredDay int `json:"restored_day,omitempty"`
}

// DriveDown reports whether s's FTL drive is down (the damaged opening,
// until repaired).
func (s *Ship) DriveDown() bool {
	return s != nil && s.Opening != nil && s.Opening.DriveDown
}

// DrivePartKind is the fixture kind of the drive's part where it lies
// (a QuestFixture on the part's location, placed when its level is built).
const DrivePartKind = "drive_part"

// DriveWreckBlueprint is the structure the part is found in: an older
// ship's wreckage, cleared with a Mine order, which drops the part.
const DriveWreckBlueprint = "drive_wreck"

// DrivePartItem is the part itself, a material: the drive's repair cost.
const DrivePartItem = "drive_part"

// OpeningConfiguration is the opening's tuning.
func OpeningConfiguration() OpeningConfig { return genConfig().Opening }

// OpeningRNG is the source the opening's rolls are drawn from: the
// campaign seed alone, a stream of its own, so the galaxy, the crew and the
// simulation draw nothing different for it.
func (c *Campaign) OpeningRNG() *rand.Rand {
	return rand.New(rand.NewSource(c.Seed*6_700_417 + 524_287))
}

// BeginOpening marks s, the run's ship, damaged by the crossing and lays
// the part on its world: the Training Ground in the guided first landing,
// else the landfall system, which every run starts in reach of at regular
// speed (decision 3). Returns the opening.
func (c *Campaign) BeginOpening(s *Ship) *Opening {
	at := c.StartID
	if c.Locations[TutorialLocationID] != nil {
		at = TutorialLocationID
	}
	s.Opening = &Opening{DriveDown: true, PartAt: at}
	if loc := c.Locations[at]; loc != nil {
		loc.AddFixture(QuestFixture{QuestID: DrivePartKind, Blueprint: DriveWreckBlueprint, Kind: DrivePartKind})
	}
	return s.Opening
}

// RestoreDrive marks s's drive repaired on the current star date. It
// reports false when it was not down.
func (c *Campaign) RestoreDrive(s *Ship) bool {
	if !s.DriveDown() {
		return false
	}
	s.Opening.DriveDown = false
	s.Opening.RestoredDay = c.Day()
	return true
}
