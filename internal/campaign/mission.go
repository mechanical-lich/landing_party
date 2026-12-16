package campaign

import (
	"math"
	"math/rand"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/expedition"
)

// The mission's place in the galaxy (expedition_setup_plan.md, stage 3;
// docs/developer/expedition.md, "The mission's place"). A human run's
// mission is a memory the crew carry, and the galaxy answers it with what
// happened while they slept: a place they believe in, marked on the Star
// Map by the old charts, and what is there now, rolled from the mission's
// outcomes. It is a story, never an objective: nothing completes and
// nothing is paid. Finding it changes the dashboard's line, writes to
// Legends and moves the crew (the game's mission.go).

// MissionLocationID is a mission's new world (a gate mission's place is a
// controls world already in the galaxy).
const MissionLocationID = "mission"

// MissionKind is a fixture built at the mission's place.
const MissionKind = "mission"

// Mission is a human run's mission in the galaxy.
type Mission struct {
	// ID is the expedition mission (data/expeditions.json); Outcome what is
	// there now; LocationID its place.
	ID         string `json:"id"`
	Outcome    string `json:"outcome"`
	LocationID string `json:"location"`
	// Years is how late the ship is: rolled, never shown (decision 9).
	Years int `json:"years"`
	// ChartX, ChartY, ChartR: the old charts' circle, round (near) the
	// place.
	ChartX float64 `json:"chart_x"`
	ChartY float64 `json:"chart_y"`
	ChartR float64 `json:"chart_r"`
	// FoundDay is the star date + 1 the crew first landed there (0 not
	// yet).
	FoundDay int `json:"found_day,omitempty"`
	// Survivors is the people asleep on the site's pods, rolled with the
	// place (an earlier crossing's), placed when the site is built.
	Survivors int `json:"survivors,omitempty"`
	// Placed: the survivors' pods were put on the site.
	Placed bool `json:"placed,omitempty"`
}

// Found reports whether the crew have landed at the mission's place.
func (m *Mission) Found() bool { return m != nil && m.FoundDay > 0 }

// missionRNG is the mission's own stream: nothing else draws from it, so
// the galaxy, the crew and the opening are the same with any mission.
func (c *Campaign) missionRNG() *rand.Rand {
	return rand.New(rand.NewSource(c.Seed*2_654_435_761 + 40_503))
}

// MissionData is the run's mission and outcome data (nil, nil without).
func (c *Campaign) MissionData() (*expedition.Mission, *expedition.Outcome) {
	if c == nil || c.Mission == nil {
		return nil, nil
	}
	m := expedition.Get().Mission(c.Mission.ID)
	if m == nil {
		return nil, nil
	}
	return m, m.Outcome(c.Mission.Outcome)
}

// AddMission places the run's mission in the galaxy, from its own stream,
// after the galaxy, its factions and the setup: a new world (kept out of
// contracts, faction sites, fleets and history like the Training Ground,
// but found by sight and scans like any system) or, for a gate mission,
// the controls world of the gate nearest the arrival. The outcome, how
// late the ship is and the old charts are rolled with it. Nothing for a run
// without a setup, or with the guided first landing (which keeps its
// galaxy as it was).
func AddMission(c *Campaign) *Mission {
	if c == nil || c.Setup == nil || c.Tutorial != nil || c.Mission != nil {
		return nil
	}
	d := expedition.Get()
	m := d.Mission(c.Setup.Mission)
	if m == nil || len(m.Outcomes) == 0 {
		return nil
	}
	start := c.Locations[c.StartID]
	if start == nil {
		start = c.Locations[AdriftLocationID] // where every run begins
	}
	if start == nil {
		return nil
	}
	t := d.Target
	rng := c.missionRNG()
	total := 0
	for _, o := range m.Outcomes {
		total += o.Weight
	}
	n := rng.Intn(total)
	out := &m.Outcomes[len(m.Outcomes)-1]
	for i := range m.Outcomes {
		if n < m.Outcomes[i].Weight {
			out = &m.Outcomes[i]
			break
		}
		n -= m.Outcomes[i].Weight
	}
	mi := &Mission{ID: m.ID, Outcome: out.ID, Years: t.YearsMin + rng.Intn(t.YearsMax-t.YearsMin+1)}

	var loc *Location
	if m.Gate {
		best := math.Inf(1)
		for _, g := range c.galaxyGates() {
			if l := c.Locations[g.ControlsID]; l != nil {
				if dd := math.Hypot(l.X-start.X, l.Y-start.Y); dd < best {
					best, loc = dd, l
				}
			}
		}
		if loc == nil {
			return nil
		}
	} else {
		// Inward of the rim, within 60 degrees of the galaxy's centre.
		in := 0.0
		if g := c.Galaxy; g != nil {
			in = math.Atan2(g.CY-start.Y, g.CX-start.X)
		}
		x, y := c.placeSeparated(func() (float64, float64) {
			ang := in + (rng.Float64()-0.5)*(2*math.Pi/3)
			r := t.DistanceMin + rng.Float64()*(t.DistanceMax-t.DistanceMin)
			return start.X + math.Cos(ang)*r, start.Y + math.Sin(ang)*r
		})
		loc = &Location{
			ID:      MissionLocationID,
			Name:    c.uniqueName(rng),
			Kind:    "planet",
			Seed:    rng.Int63(),
			X:       x,
			Y:       y,
			Mission: true,
		}
		missionWorld(loc, mi, out, rng)
		c.Locations[loc.ID] = loc
		if math.Hypot(x-start.X, y-start.Y) <= c.SightRange() {
			loc.Seen = true
		}
	}
	mi.LocationID = loc.ID
	ang := rng.Float64() * 2 * math.Pi
	off := rng.Float64() * t.ChartOffset
	mi.ChartX, mi.ChartY, mi.ChartR = loc.X+math.Cos(ang)*off, loc.Y+math.Sin(ang)*off, t.ChartRadius
	c.Mission = mi
	return mi
}

// missionWorld lays an outcome on the mission's new world: its map,
// scenario, summary and fixtures, and how many survivors sleep there.
func missionWorld(loc *Location, mi *Mission, out *expedition.Outcome, rng *rand.Rand) {
	loc.MapID, loc.ScenarioID, loc.Summary = out.Map, out.Scenario, out.Summary
	loc.Fixtures = nil
	for i, f := range out.Fixtures {
		loc.Fixtures = append(loc.Fixtures, QuestFixture{
			QuestID: MissionKind, EventID: string(rune('a' + i)), Kind: MissionKind,
			Structure: f.Structure, StructW: f.W, StructH: f.H, Params: f.Params,
		})
	}
	mi.Survivors = 0
	if lo, hi := out.Survivors[0], out.Survivors[1]; hi > 0 {
		mi.Survivors = lo + rng.Intn(hi-lo+1)
	}
}

// SetMissionOutcome makes the outcome id what is at the mission's place
// (tests and `debug mission`), before anyone has been there; false when
// there is no such outcome or the place was built.
func SetMissionOutcome(c *Campaign, id string) bool {
	m, _ := c.MissionData()
	if m == nil || c.Mission.Found() {
		return false
	}
	out := m.Outcome(id)
	loc := c.Locations[c.Mission.LocationID]
	if out == nil || loc == nil || (loc.Visited && !m.Gate) {
		return false
	}
	c.Mission.Outcome = id
	if !m.Gate {
		missionWorld(loc, c.Mission, out, c.missionRNG())
	}
	return true
}

// galaxyGates is the galaxy's gates (none without a galaxy).
func (c *Campaign) galaxyGates() []Gate {
	if c.Galaxy == nil {
		return nil
	}
	return c.Galaxy.Gates
}

// FindMission marks the mission found today (once) and records it in
// Legends; false when there is none, it is not at loc, or it was found.
func (c *Campaign) FindMission(loc *Location, vessel string) bool {
	if c == nil || c.Mission == nil || loc == nil || c.Mission.Found() || loc.ID != c.Mission.LocationID {
		return false
	}
	c.Mission.FoundDay = c.Day() + 1
	if _, o := c.MissionData(); o != nil {
		c.RecordLive("mission_found", loc, map[string]string{"found": fillMission(o.Legends, loc.Name, vessel)})
	}
	return true
}

// fillMission fills a mission text's {place} and {vessel}.
func fillMission(s, place, vessel string) string {
	return strings.NewReplacer("{place}", place, "{vessel}", vessel).Replace(s)
}
