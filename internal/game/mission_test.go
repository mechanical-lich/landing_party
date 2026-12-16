package game

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/mlge/ecs"
)

// The mission's place (expedition_setup_plan.md, stage 3): a story, never
// an objective.

// hasMood reports whether l carries the mood reason id.
func hasMood(l *components.LifeComponent, id string) bool {
	return l != nil && slices.ContainsFunc(l.Moods, func(m components.MoodReason) bool { return m.ID == id })
}

// Every mission is placed, the same for a seed, its new world in the band
// inward of the arrival (a gate mission at the nearest controls world),
// the old charts round it; the guided first landing has none.
func TestMissionPlaced(t *testing.T) {
	d := expedition.Get()
	for _, m := range d.Missions {
		c, _ := newSetupRun(t, 71, expedition.Picks{Mission: m.ID})
		mi := c.Mission
		if mi == nil || mi.ID != m.ID || m.Outcome(mi.Outcome) == nil {
			t.Fatalf("%s: mission %+v", m.ID, mi)
		}
		loc := c.Locations[mi.LocationID]
		start := c.Locations[c.StartID]
		if loc == nil || start == nil {
			t.Fatalf("%s: no place", m.ID)
		}
		dist := math.Hypot(loc.X-start.X, loc.Y-start.Y)
		if m.Gate {
			if c.GateByControls(loc.ID) == nil {
				t.Fatalf("gates: %s is no controls world", loc.ID)
			}
		} else {
			if !loc.Mission || loc.ID != campaign.MissionLocationID || loc.MapID == "" || loc.ScenarioID == "" {
				t.Fatalf("%s: world %+v", m.ID, loc)
			}
			if dist < d.Target.DistanceMin-0.01 || dist > d.Target.DistanceMax+0.01 {
				t.Errorf("%s: %0.1f from the arrival", m.ID, dist)
			}
			if slices.Contains(c.Systems(), loc) || c.FactionSiteOK(loc, false) {
				t.Errorf("%s: the world is open to contracts or factions", m.ID)
			}
			if loc.Identified {
				t.Errorf("%s: identified from the start", m.ID)
			}
		}
		if math.Hypot(mi.ChartX-loc.X, mi.ChartY-loc.Y) > d.Target.ChartOffset+0.01 || mi.ChartR != d.Target.ChartRadius {
			t.Errorf("%s: old charts %+v", m.ID, mi)
		}
		if mi.Years < d.Target.YearsMin || mi.Years > d.Target.YearsMax {
			t.Errorf("%s: %d years late", m.ID, mi.Years)
		}
		again, _ := newSetupRun(t, 71, expedition.Picks{Mission: m.ID})
		if *again.Mission != *mi || again.Locations[mi.LocationID].X != loc.X {
			t.Errorf("%s: not the same for the seed", m.ID)
		}
	}
	rollRows(t)
	noWakeOnSeed(t)
	isolateSettlements(t)
	c, _, err := newExpeditionOpts("Tut", 71, true, campaign.GenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Mission != nil || c.Locations[campaign.MissionLocationID] != nil {
		t.Fatal("the guided first landing has a mission's place")
	}
}

// The mission changes nothing else in the galaxy: the same seed with two
// missions has the same systems, gates and factions.
func TestMissionGalaxyUnchanged(t *testing.T) {
	a, _ := newSetupRun(t, 72, expedition.Picks{Mission: "deliver"})
	b, _ := newSetupRun(t, 72, expedition.Picks{Mission: "gates"})
	if len(a.Locations) != len(b.Locations)+1 {
		t.Fatalf("%d and %d locations", len(a.Locations), len(b.Locations))
	}
	for id, lb := range b.Locations {
		la := a.Locations[id]
		if la == nil || la.X != lb.X || la.Y != lb.Y || la.Name != lb.Name || la.ScenarioID != lb.ScenarioID ||
			la.Seen != lb.Seen || la.Identified != lb.Identified || len(la.Factions) != len(lb.Factions) {
			t.Fatalf("%s differs", id)
		}
	}
	if a.GenSeq != b.GenSeq || a.FactionSeq != b.FactionSeq || len(a.Galaxy.Gates) != len(b.Galaxy.Gates) {
		t.Fatal("generation state differs")
	}
}

// Every outcome of every mission: the first arrival builds it, finds it
// (once), changes the line, writes Legends, and the crew of this
// expedition awake feel and remember it; a sleeper woken after feels it
// too. The derelict's survivors sleep there and wake into the landing.
func TestMissionOutcomesFound(t *testing.T) {
	if testing.Short() {
		t.Skip("long: every outcome's site")
	}
	withSites(t)
	for _, m := range expedition.Get().Missions {
		for _, o := range m.Outcomes {
			c, wm := newSetupRun(t, 73, expedition.Picks{Mission: m.ID})
			if !campaign.SetMissionOutcome(c, o.ID) {
				t.Fatalf("%s/%s: not set", m.ID, o.ID)
			}
			if missionLine(c) != m.Line {
				t.Fatalf("%s: line %q before", m.ID, missionLine(c))
			}
			pods := soleShip(wm).pods()
			awake, err := wm.WakeSleeper(pods[0])
			if err != nil {
				t.Fatal(err)
			}
			mi := c.Mission
			loc := c.Locations[mi.LocationID]
			events := len(c.History.Events)
			if err := wm.Travel(loc.ID); err != nil {
				t.Fatalf("%s/%s: travel: %v", m.ID, o.ID, err)
			}
			if !mi.Found() || missionLine(c) != o.Line || missionTag(c, loc) != "  "+o.Tag {
				t.Fatalf("%s/%s: found %v line %q", m.ID, o.ID, mi.Found(), missionLine(c))
			}
			if c.FindMission(loc, "x") {
				t.Fatalf("%s/%s: found twice", m.ID, o.ID)
			}
			legend := false
			for _, ev := range c.History.Events[events:] {
				if ev.Type == "mission_found" {
					legend = true
				}
			}
			if !legend {
				t.Errorf("%s/%s: nothing in Legends", m.ID, o.ID)
			}
			l := components.LifeOf(awake)
			if !hasMood(l, moodMissionFound) || l.Past[len(l.Past)-1] != o.Memory {
				t.Errorf("%s/%s: the woken crew neither feel nor remember it", m.ID, o.ID)
			}
			for _, f := range loc.Fixtures {
				if f.Kind == campaign.MissionKind && !f.Spawned {
					t.Errorf("%s/%s: %s not built", m.ID, o.ID, f.Structure)
				}
			}
			// A sleeper of this expedition woken now hears of it.
			var later *ecs.Entity
			for _, p := range soleShip(wm).pods() {
				if sp := components.StasisPodOf(p); sp.Sleeper != nil {
					if later, err = wm.WakeSleeper(p); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
			if later != nil && !hasMood(components.LifeOf(later), moodMissionFound) {
				t.Errorf("%s/%s: a sleeper woken after does not feel it", m.ID, o.ID)
			}
			// Survivors.
			found := 0
			var first *ecs.Entity
			lvl := wm.Current().level
			for _, e := range slices.Concat(lvl.Entities, lvl.StaticEntities) {
				if sp := components.StasisPodOf(e); sp != nil && sp.Found && sp.Sleeper != nil {
					found++
					if first == nil {
						first = e
					}
				}
			}
			if found != mi.Survivors || (o.Survivors[1] > 0) != (found > 0) {
				t.Fatalf("%s/%s: %d found pods, %d survivors", m.ID, o.ID, found, mi.Survivors)
			}
			if first != nil {
				if wm.wakeReason(first) == "" {
					t.Fatal("a found pod opens with nobody of ours there")
				}
				if err := wm.BeamDown(awake); err != nil {
					t.Fatal(err)
				}
				if r := wm.wakeReason(first); r != "" {
					t.Fatalf("a found pod: %s", r)
				}
				e, err := wm.WakeSleeper(first)
				if err != nil {
					t.Fatal(err)
				}
				if l := components.LifeOf(e); l == nil || l.Origin != originEarlier || hasMood(l, moodMissionFound) {
					t.Errorf("a survivor: %+v", l)
				}
				if !slices.Contains(wm.Current().level.Entities, e) {
					t.Error("the survivor did not wake on the site")
				}
			}
		}
	}
}

// The texts: the Legends line names the place and the vessel; every
// outcome's lines are filled.
func TestMissionTexts(t *testing.T) {
	c, _ := newSetupRun(t, 74, expedition.Picks{Vessel: "science", Mission: "find"})
	loc := c.Locations[c.Mission.LocationID]
	events := len(c.History.Events)
	if !c.FindMission(loc, setupVessel(c).Short) {
		t.Fatal("not found")
	}
	var text string
	for _, ev := range c.History.Events[events:] {
		if ev.Type == "mission_found" {
			text, _ = c.RevealEvent(ev.ID)
		}
	}
	if !strings.Contains(text, loc.Name) || !strings.Contains(text, "science vessel") || strings.Contains(text, "{") {
		t.Errorf("legends %q", text)
	}
	for _, m := range expedition.Get().Missions {
		for _, o := range m.Outcomes {
			if o.Tag == "" || o.Memory == "" || o.Mood.Label == "" || o.Mood.Ticks <= 0 {
				t.Errorf("%s/%s: a text or the mood is missing", m.ID, o.ID)
			}
		}
		if m.Line == "" || m.Chart == "" || m.Tag == "" {
			t.Errorf("%s: a text is missing", m.ID)
		}
	}
	_ = lives.OriginExpedition
}
