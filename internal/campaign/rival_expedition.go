package campaign

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/expedition"
)

// Rival human expeditions with vessels and missions
// (expedition_setup_plan.md, stage 4; docs/developer/expedition.md, "Rival
// expeditions"). Every human rival (the colony doctrine's rival view) rolls
// one of the five vessels and one of the five missions when it is seeded,
// from a stream of its own keyed on the campaign seed and its faction key,
// so the galaxy, the seeding streams and the daily step's draws are the
// same with any roll. Its mission's target is an existing site 60 to 140
// from where it arrived (a gate mission: the nearest gate's controls world
// it may land on), never the player's landfall system. It is saved on the
// faction's row.

// RivalExpedition is a rival human expedition's vessel and mission.
type RivalExpedition struct {
	// Vessel and Mission are data/expeditions.json ids.
	Vessel  string `json:"vessel"`
	Mission string `json:"mission"`
	// TargetID is the mission's place ("" none found at seeding).
	TargetID string `json:"target,omitempty"`
	// Since is the star date it arrived (the give-up clock starts there).
	Since int `json:"since,omitempty"`
	// ReachedDay and GaveUpDay are the star date + 1 it landed on its
	// target, or gave up on it (0: not yet).
	ReachedDay int `json:"reached_day,omitempty"`
	GaveUpDay  int `json:"gave_up_day,omitempty"`
	// LostDay is the star date + 1 the player took or destroyed its ship (0:
	// not).
	LostDay int `json:"lost_day,omitempty"`
	// Known: the player has learned its mission (a parley, a datapad on
	// its bridge, a prisoner). Its vessel is told by its class and at
	// Contact.
	Known bool `json:"known,omitempty"`
}

// Open reports whether the mission still pulls it: a target, not reached,
// not given up.
func (r *RivalExpedition) Open() bool {
	return r != nil && r.TargetID != "" && r.ReachedDay == 0 && r.GaveUpDay == 0
}

// HumanRival reports whether doctrine key dkey is a rival human
// expedition: the colony doctrine's rival view.
func HumanRival(dkey string) bool {
	return LoadFactionData().Resolve(dkey) == DefaultPlayerDoctrine+RivalView
}

// RivalExpeditionOf is faction key's vessel and mission, nil for none (not
// a human rival, or one seeded by hand).
func (c *Campaign) RivalExpeditionOf(key string) *RivalExpedition {
	if f := c.FactionOf(key); f != nil {
		return f.Expedition
	}
	return nil
}

// rivalExpeditionRNG is a human rival's own stream: the campaign seed and
// its faction key, nothing else draws from it.
func (c *Campaign) rivalExpeditionRNG(key string) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte(key))
	return rand.New(rand.NewSource(c.Seed*2_147_483_629 + int64(h.Sum64()>>1) + 7_340_033))
}

// rollRivalExpedition gives the human rival faction key, arriving on at,
// its vessel, mission and target (once; nothing without a row or data).
func (c *Campaign) rollRivalExpedition(key string, at *Location) *RivalExpedition {
	row := c.FactionOf(key)
	if row == nil || row.Expedition != nil {
		return nil
	}
	d := expedition.Get()
	if len(d.Vessels) == 0 || len(d.Missions) == 0 {
		return nil
	}
	rng := c.rivalExpeditionRNG(key)
	v := d.Vessels[rng.Intn(len(d.Vessels))]
	m := d.Missions[rng.Intn(len(d.Missions))]
	r := &RivalExpedition{Vessel: v.ID, Mission: m.ID, Since: int(c.FactionDay)}
	if t := c.rivalTarget(rng, &m, d.Rival.Target, at); t != nil {
		r.TargetID = t.ID
	}
	row.Expedition = r
	return r
}

// rivalTarget is the mission's place for a rival arriving on at: a gate
// mission's nearest gate controls world it may land on, else a site a
// presence may be on, DistanceMin..Max from at, uniform; with none in the
// band, the nearest such site beyond it. Never at itself or the player's
// landfall system.
func (c *Campaign) rivalTarget(rng *rand.Rand, m *expedition.Mission, t expedition.RivalTarget, at *Location) *Location {
	if at == nil {
		return nil
	}
	player := ""
	if g := c.Galaxy; g != nil && c.Landfall >= 0 && c.Landfall < len(g.Landfalls) {
		player = g.Landfalls[c.Landfall].System
	}
	ok := func(l *Location) bool {
		return l != nil && l.ID != at.ID && l.ID != player && c.FactionSiteOK(l, false)
	}
	dist := func(l *Location) float64 { return math.Hypot(l.X-at.X, l.Y-at.Y) }
	if m.Gate {
		var best *Location
		for _, g := range c.galaxyGates() {
			if l := c.Locations[g.ControlsID]; ok(l) && (best == nil || dist(l) < dist(best) || dist(l) == dist(best) && l.ID < best.ID) {
				best = l
			}
		}
		if best != nil {
			return best
		}
	}
	var band []*Location
	var beyond *Location
	for _, l := range c.sortedLocations() {
		if !ok(l) {
			continue
		}
		switch dd := dist(l); {
		case dd >= t.DistanceMin && dd <= t.DistanceMax:
			band = append(band, l)
		case dd > t.DistanceMax && (beyond == nil || dd < dist(beyond)):
			beyond = l
		}
	}
	if len(band) > 0 {
		return band[rng.Intn(len(band))]
	}
	return beyond
}

// vesselOf is faction key's vessel, nil for none.
func (c *Campaign) vesselOf(key string) *expedition.Vessel {
	if r := c.RivalExpeditionOf(key); r != nil {
		return expedition.Get().Vessel(r.Vessel)
	}
	return nil
}

// rivalVessel is ship f's vessel: its faction's, nil for any ship but a
// human rival's.
func (c *Campaign) rivalVessel(f *Fleet) *expedition.Vessel {
	if c == nil || f == nil {
		return nil
	}
	return c.vesselOf(f.Presence.Faction)
}

// RivalVessel is the vessel of the human rival faction key, nil for none.
func (c *Campaign) RivalVessel(key string) *expedition.Vessel { return c.vesselOf(key) }

// RivalMission is the mission of the human rival faction key, nil for none.
func (c *Campaign) RivalMission(key string) *expedition.Mission {
	if r := c.RivalExpeditionOf(key); r != nil {
		return expedition.Get().Mission(r.Mission)
	}
	return nil
}

// fitRivalVessel loads a human rival's first ship as its vessel has it
// (stage 4): the vessel's kit on top of the rival block's, its fuel, and
// the knowledge of it that is in the rival's research walk.
func (c *Campaign) fitRivalVessel(d *Doctrine, f *Fleet) {
	v := c.rivalVessel(f)
	if v == nil || f == nil {
		return
	}
	p := &f.Presence
	if len(v.Rival.Kit) > 0 {
		if p.Stockpile == nil {
			p.Stockpile = map[string]int{}
		}
		for k, n := range v.Rival.Kit {
			p.Stockpile[k] += n
		}
	}
	if v.Rival.Fuel > 0 {
		p.Fuel = v.Rival.Fuel
	}
	for _, k := range v.Rival.Knowledge {
		for _, e := range d.Research {
			if e.ID == k && !hasStr(p.KnownTechs, k) {
				p.KnownTechs = append(p.KnownTechs, k)
			}
		}
	}
}

// missionPull is what a human rival's open mission adds to site loc's
// score, seen from a ship at from (stage 4): PerUnit for each unit loc is
// nearer the target than from, Bonus on the target, and StayPenalty off
// staying where it is. Once the target is
// reached, a settling mission keeps SettleBonus on staying there. Zero for
// any other ship.
func (c *Campaign) missionPull(f *Fleet, from, loc *Location) float64 {
	r := c.RivalExpeditionOf(f.Presence.Faction)
	if r == nil || r.TargetID == "" || from == nil || loc == nil {
		return 0
	}
	t := expedition.Get().Rival.Target
	target := c.Locations[r.TargetID]
	if target == nil {
		return 0
	}
	if !r.Open() {
		if m := expedition.Get().Mission(r.Mission); m != nil && m.Rival.Settle && r.GaveUpDay == 0 &&
			loc.ID == target.ID && from.ID == target.ID {
			return t.SettleBonus
		}
		return 0
	}
	if loc.ID == target.ID {
		return t.Bonus
	}
	if loc.ID == from.ID {
		return -t.StayPenalty // restless: not here, it was sent there
	}
	return t.PerUnit * (math.Hypot(from.X-target.X, from.Y-target.Y) - math.Hypot(loc.X-target.X, loc.Y-target.Y))
}

// noteRivalLanding marks a human rival's mission reached when its ship
// lands on the target, with its Legends line (the mission was stale: what
// it found is the mission's stale words).
func (c *Campaign) noteRivalLanding(d *Doctrine, f *Fleet, loc *Location, day int) {
	r := c.RivalExpeditionOf(f.Presence.Faction)
	if !r.Open() || loc == nil || loc.ID != r.TargetID {
		return
	}
	r.ReachedDay = day + 1
	c.recordFaction("faction_mission_reached", loc, &f.Presence, d, c.missionVars(r))
}

// stepRivalMission gives up a human rival's mission unreached after
// give_up_days from the start (stage 4), with its Legends line at the
// target.
func (c *Campaign) stepRivalMission(d *Doctrine, f *Fleet, day int) {
	r := c.RivalExpeditionOf(f.Presence.Faction)
	if !r.Open() || f.Mothership {
		return
	}
	if day < r.Since+expedition.Get().Rival.Target.GiveUpDays {
		return
	}
	r.GaveUpDay = day + 1
	c.recordFaction("faction_mission_given_up", c.Locations[r.TargetID], &f.Presence, d, c.missionVars(r))
}

// missionVars fill a rival mission's Legends lines: {vessel} ("military
// ship"), {premise} ("sent to carry supplies to a young colony"), {stale}.
func (c *Campaign) missionVars(r *RivalExpedition) map[string]string {
	v := map[string]string{}
	d := expedition.Get()
	if ves := d.Vessel(r.Vessel); ves != nil {
		v["vessel"] = ves.Short
	}
	if m := d.Mission(r.Mission); m != nil {
		v["premise"], v["stale"] = m.Premise, m.Rival.Stale
	}
	return v
}

// LearnRivalMission marks the human rival faction key's mission known to
// the player (a parley, its bridge's datapad, a prisoner); true when it
// was not known before.
func (c *Campaign) LearnRivalMission(key string) bool {
	r := c.RivalExpeditionOf(key)
	if r == nil || r.Known {
		return false
	}
	r.Known = true
	return true
}

// RivalMissionPad is the event id a rival's bridge datapad carries:
// reading it teaches the mission of the faction named after it.
const RivalMissionPad = "rival_mission:"

// RivalMissionText is what a human rival's own people say of their
// mission: "Sent to carry supplies to a young colony, aboard the military
// ship." "" for none.
func (c *Campaign) RivalMissionText(key string) string {
	v, m := c.vesselOf(key), c.RivalMission(key)
	if v == nil || m == nil {
		return ""
	}
	return fmt.Sprintf("%s, aboard the %s.", upperFirstASCII(m.Premise), v.Short) // DRAFT
}

// RivalMissionState is how a known rival mission stands: "on its way to
// Ember Pit", "reached Ember Pit and found …", "gave up on Ember Pit".
func (c *Campaign) RivalMissionState(key string) string {
	r := c.RivalExpeditionOf(key)
	m := c.RivalMission(key)
	if r == nil || m == nil {
		return ""
	}
	name := "a place it never named" // DRAFT
	if l := c.Locations[r.TargetID]; l != nil && c.IsSeen(l) {
		name = l.Name
	}
	switch {
	case r.LostDay > 0 && r.ReachedDay > 0:
		return fmt.Sprintf("reached %s and %s; lost since, with its ship", name, m.Rival.Stale) // DRAFT
	case r.LostDay > 0:
		return fmt.Sprintf("lost with its ship before it reached %s", name) // DRAFT
	case r.ReachedDay > 0:
		return fmt.Sprintf("reached %s and %s", name, m.Rival.Stale) // DRAFT
	case r.GaveUpDay > 0:
		return fmt.Sprintf("gave up on reaching %s", name) // DRAFT
	}
	return fmt.Sprintf("bound for %s", name) // DRAFT
}

func upperFirstASCII(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-32) + s[1:]
}

// missionHopFactor scales the hop risk of f's flight (stage 4): a human
// rival's leg toward its open mission's target (arriving nearer it than it
// set out) rolls hop_risk times the risk, so the journey the mission adds
// does not lose rivals faster than roaming did; any other leg, one on the
// way back, or one after the mission was reached or given up, 1.
func (c *Campaign) missionHopFactor(f *Fleet) float64 {
	r := c.RivalExpeditionOf(f.Presence.Faction)
	if !r.Open() {
		return 1
	}
	t := c.Locations[r.TargetID]
	if t == nil || math.Hypot(f.ToX-t.X, f.ToY-t.Y) >= math.Hypot(f.FromX-t.X, f.FromY-t.Y) {
		return 1
	}
	return expedition.Get().Rival.Target.HopRisk
}
