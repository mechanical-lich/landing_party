package campaign

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/history"
)

// A fight between two ships (docs/brainstorm/ship_combat_plan.md, stage 1,
// piece 2a). It begins with the answer Fight to a meeting: the other
// ship's deck is built and held beside the player's ship as a boarding's
// is, and nobody goes aboard. The game steps it (internal/game,
// ship_fight.go); here is what is saved of it, and what each class of ship
// fights with.

// AnswerFight answers a meeting with a fight.
const AnswerFight = "fight"

// How a fight ended (Fight.Ended).
const (
	// FightBrokeOff: the player's ship got away; FightTheyLeft: the other.
	FightBrokeOff = "broke_off"
	FightTheyLeft = "they_left"
	// FightCrippled: the other ship has no hull left, or nobody able to
	// fight her: she is held there, to be boarded.
	FightCrippled = "crippled"
	// FightTaken: her crew is dead; she is nobody's.
	FightTaken = "taken"
	// FightBeaten: the player's ship has no hull left. The other goes.
	FightBeaten = "beaten"
	// FightFinished: crippled, and then finished by the player: she broke up
	// (BreakUp).
	FightFinished = "finished"
)

// Fight is the ship fight under way, or the last one. One at a time.
type Fight struct {
	// ShipID is the player's ship, EnemyID the other, Class what the other
	// fights with (GunsConfig.Rivals).
	ShipID  string           `json:"ship_id"`
	EnemyID string           `json:"enemy_id"`
	Class   string           `json:"class"`
	Day     history.StarDate `json:"day"`
	// Ticks is how long it has lasted.
	Ticks int `json:"ticks,omitempty"`
	// Load is how far each of their guns has loaded, in ticks; Shots how
	// many they have fired.
	Load  []float64 `json:"load,omitempty"`
	Shots int       `json:"shots,omitempty"`
	// BreakFuel is what a try to break off costs and Catch the chance it
	// fails, as evading them did at the meeting. Breaking is the ticks left
	// of the try under way (0 none), Tries how many were made.
	BreakFuel int     `json:"break_fuel,omitempty"`
	Catch     float64 `json:"catch,omitempty"`
	Breaking  int     `json:"breaking,omitempty"`
	Tries     int     `json:"tries,omitempty"`
	// Fleeing is the ticks left of their own try to get away, Flights how
	// many they made.
	Fleeing int `json:"fleeing,omitempty"`
	Flights int `json:"flights,omitempty"`
	// Aim is what of hers the player's guns are aimed at: AimHull (""),
	// AimGuns or AimEngines (stage 1, piece 3a).
	Aim string `json:"aim,omitempty"`
	// Ended is how it ended, "" while it goes on. Clearing is the ticks left
	// for the crew to patch the last holes before they stow their outfits
	// (0: done).
	Ended    string `json:"ended,omitempty"`
	Clearing int    `json:"clearing,omitempty"`
}

// What the player's guns are aimed at in a fight (Fight.Aim).
const (
	AimHull    = ""
	AimGuns    = "guns"
	AimEngines = "engines"
)

// HerGun is gun i of a ship that is not the player's, as Ship.GunHurt keeps
// its damage: she has no gun on her deck, so it goes by number.
func HerGun(i int) string { return fmt.Sprintf("gun%d", i+1) }

// HerGunOut reports gun i of the other ship silent.
func (s *Ship) HerGunOut(i int) bool {
	return 100-s.GunHurt[HerGun(i)] < TravelCfg().Stations.Guns.Fight.GunWorksFrom
}

// HerGunsLeft is how many of the other ship's of guns still fire.
func (s *Ship) HerGunsLeft(of int) int {
	n := 0
	for i := 0; i < of; i++ {
		if !s.HerGunOut(i) {
			n++
		}
	}
	return n
}

// HerEngines is the condition of the other ship's engines, 0 to 100.
func (s *Ship) HerEngines() float64 { return max(100-s.DriveHurt, 0) }

// On reports a fight going on.
func (f *Fight) On() bool { return f != nil && f.Ended == "" }

// ShipClassGuns is what a ship of a class fights with when it is not the
// player's (generation.json travel.stations.guns rivals; DRAFT numbers):
// numbers, nothing aboard its deck.
type ShipClassGuns struct {
	// Hull is the class's whole hull.
	Hull int `json:"hull"`
	// Guns is how many guns; each fires every ReloadTicks with the whole
	// crew able, slower by the share that is not, and takes HullPerHit.
	Guns        int `json:"guns"`
	ReloadTicks int `json:"reload_ticks"`
	HullPerHit  int `json:"hull_per_hit"`
	// Armour is the share of the hull a hit would take that hers keeps.
	Armour float64 `json:"armour,omitempty"`
}

// FightConfig is generation.json travel.stations.guns.fight (DRAFT
// numbers).
type FightConfig struct {
	// ReadyTicks is how long the other ship's people take to get to their
	// guns, before those begin to load.
	ReadyTicks int `json:"ready_ticks"`
	// BreakTicks is how long a try to break off takes, under fire.
	BreakTicks int `json:"break_ticks"`
	// With FleeBelow of her hull left or less the other ship tries to get
	// away: a try takes FleeTicks and works FleeChance of the time.
	FleeBelow  float64 `json:"flee_below"`
	FleeTicks  int     `json:"flee_ticks"`
	FleeChance float64 `json:"flee_chance"`
	// With every gun of hers out she tries to get away whatever her hull, and
	// a try works FleeDisarmed of the time. Damaged engines make any try less
	// likely by as much as they have lost; at nothing she cannot try.
	FleeDisarmed float64 `json:"flee_disarmed"`
	// OnMark is the share of aimed shots that go where they are aimed, with
	// nobody at the sensors; a Sensors officer adds SensorsMark, another
	// bridge officer the cover share of it.
	OnMark      float64 `json:"on_mark"`
	SensorsMark float64 `json:"sensors_mark"`
	// MarkHull is the share of its hull a shot on the mark still takes: what
	// goes into her guns or engines is spent there.
	MarkHull float64 `json:"mark_hull"`
	// EngineRoom is the room of her deck a hit on her engines lands in (a
	// deck with none: anywhere).
	EngineRoom string `json:"engine_room"`
	// A Pilot at the helm takes PilotBreak off the chance a try to break off
	// fails (another bridge officer the cover share of it), never below
	// BreakLeast.
	PilotBreak float64 `json:"pilot_break"`
	BreakLeast float64 `json:"break_least"`
	// A hit hurts everyone within HurtReach tiles of it: a wound of one of
	// HurtKinds, its severity by the weights HurtSeverity. A body that takes
	// no wounds loses HurtHealth.
	HurtReach    int            `json:"hurt_reach"`
	HurtKinds    []string       `json:"hurt_kinds"`
	HurtSeverity map[string]int `json:"hurt_severity"`
	HurtHealth   int            `json:"hurt_health"`
	// ClearTicks is the longest the crew stay in their outfits after a
	// fight, for the holes to be patched.
	ClearTicks int `json:"clear_ticks"`
	// HullLow is the share of the player's hull left at which it is an
	// emergency.
	HullLow float64 `json:"hull_low"`
	// RepairHull is the hull one Repair Hull order mends.
	RepairHull int `json:"repair_hull"`
	// FinishHull is how much more than her whole hull a crippled ship takes
	// before she breaks up, and WreckHoles how many tiles of her hull that
	// opens (ship_wreck.go).
	FinishHull int `json:"finish_hull"`
	WreckHoles int `json:"wreck_holes"`
	// ApartTicks is how long the player's ship with no hull left holds
	// before she comes apart, and PodTicks how long before that everyone
	// still aboard goes to a pod (ship_lost.go).
	ApartTicks int `json:"apart_ticks"`
	PodTicks   int `json:"pod_ticks"`
	// A hit damages one station of the room it lands in by its number (of
	// 100): a gun, the drive, life support, the transit shield. A gun fires
	// from GunWorksFrom up.
	GunHurt      float64 `json:"gun_hurt"`
	DriveHurt    float64 `json:"drive_hurt"`
	AirHurt      float64 `json:"air_hurt"`
	ShieldHurt   float64 `json:"shield_hurt"`
	GunWorksFrom float64 `json:"gun_works_from"`
	// DriveCatch is what a drive damaged to nothing adds to the chance a try
	// to break off fails, less as it is damaged less; no more than CatchMost.
	DriveCatch float64 `json:"drive_catch"`
	CatchMost  float64 `json:"catch_most"`
	// MendPerTick is the condition an Engineer at their post mends a tick.
	MendPerTick float64 `json:"mend_per_tick"`
}

// FullHull is the ship's whole hull: her class's once she has been met with
// a deck (HullMax), else the tuning's hull_full.
func (s *Ship) FullHull() int {
	if s.HullMax > 0 {
		return s.HullMax
	}
	return TravelCfg().Stations.Guns.HullFull
}

// Crippled reports a ship with no hull left. The player's own then begins to
// come apart (internal/game, ship_lost.go).
func (s *Ship) Crippled() bool { return s != nil && s.HullLeft() <= 0 }

// TakeHit takes n of the hull off s for a hit at (x, y, z). The hit that
// takes the last of it counts nothing past that, however big; one after it
// counts whole (HullPast).
func (s *Ship) TakeHit(n int, at [3]int) {
	s.Hits++
	if s.Crippled() {
		s.HullPast += n
	}
	s.HullLost = min(s.HullLost+n, s.FullHull())
	if s.HitAt = append(s.HitAt, at); len(s.HitAt) > hitsKept {
		s.HitAt = s.HitAt[len(s.HitAt)-hitsKept:]
	}
}

// hitsKept is how many hits' places a ship keeps, for the plan of her deck.
const hitsKept = 40

// FightWith is the class e's ship would fight as, and whether she can be
// fought at all: a mothership, or a class with no numbers, cannot.
func (c *Campaign) FightWith(e *Encounter) (string, bool) {
	f := c.fleetByID(e.FleetID)
	if f == nil || f.Mothership {
		return "", false
	}
	class := c.shipClass(LoadFactionData().Doctrine(e.Doctrine), f)
	_, ok := TravelCfg().Stations.Guns.Rivals[class]
	return class, ok
}

// beginFight records the fight e's answer begins, against fleet f.
func (c *Campaign) beginFight(e *Encounter, f *Fleet, class string) {
	r := LoadFactionData().Intercept
	catch := interceptCatch(f.Presence.KnownTechs)
	if len(r.CatchChance) > 0 {
		catch += r.CatchChance[e.ruleIndex(len(r.CatchChance))]
	}
	g := TravelCfg().Stations.Guns.Rivals[class]
	fight := &Fight{ShipID: e.ShipID, EnemyID: f.ID, Class: class, Day: c.StarDate, BreakFuel: e.EvadeFuel(), Catch: catch}
	for i := 0; i < g.Guns; i++ {
		fight.Load = append(fight.Load, float64(i*g.ReloadTicks/g.Guns-TravelCfg().Stations.Guns.Fight.ReadyTicks)) // not all at once, and not at once
	}
	c.Fight = fight
}

// EndFight ends the fight under way as how, with its Legends line.
func (c *Campaign) EndFight(how string, clearing int) {
	f := c.Fight
	if !f.On() {
		return
	}
	f.Ended, f.Clearing, f.Breaking, f.Fleeing = how, clearing, 0, 0
	loc := c.Locations[f.EnemyID]
	if loc == nil || loc.Boarding == nil {
		return
	}
	if d := LoadFactionData().Doctrine(loc.Boarding.Doctrine); d != nil {
		at := c.ShipLocation(c.ShipByID(f.ShipID))
		c.recordFaction("faction_fight_"+how, at, nil, d, map[string]string{"ship": loc.Name})
	}
}
