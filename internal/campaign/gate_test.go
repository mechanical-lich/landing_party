package campaign

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/history"
)

// firstGate is the galaxy's first gate and its controls world.
func firstGate(c *Campaign) (gate, ctl *Location) {
	g := c.Gates()[0]
	return c.GateLocationOf(g), c.ControlsOf(g)
}

// A human expedition alone in a small and a medium galaxy does not seek the
// gate (its objective went with the exit ending): over 300 days the gate
// stays dark, the ship never leaves the galaxy, and every move it makes is
// one of its expedition table's.
func TestHumanExpeditionIgnoresTheGate(t *testing.T) {
	useRepoData(t)
	for _, size := range []string{"small", "medium"} {
		for seed := int64(1); seed <= 4; seed++ {
			c, err := GenerateCampaignOpts("Gate", seed, GenOptions{Size: size, Rivals: []RivalPick{{Doctrine: RivalColonyDoctrine}}})
			if err != nil {
				t.Fatal(err)
			}
			key := ""
			for _, f := range c.Fleets {
				if f.Presence.Doctrine == RivalColonyDoctrine {
					key = f.Presence.Faction
				}
			}
			if key == "" {
				t.Fatalf("seed %d %s: no human expedition seeded", seed, size)
			}
			moves := map[string]int{}
			for day := 1; day <= 300; day++ {
				c.StarDate = history.StarDate(day)
				c.StepFactions(nil)
				for i := range c.Fleets {
					if f := &c.Fleets[i]; f.Presence.Faction == key && f.LastMove != "" {
						moves[f.LastMove]++
					}
				}
			}
			if c.AnyGateOn() {
				t.Errorf("%s seed %d: the gate came on with no one at its controls", size, seed)
			}
			for m := range moves {
				switch m {
				case "table", "pack_up", "stay", "launch", "fallback":
				default:
					t.Errorf("%s seed %d: a move %q not from the expedition table", size, seed, m)
				}
			}
			for _, ev := range c.History.Events {
				if ev.Type == "faction_found_gate" || ev.Type == "faction_left_galaxy" {
					t.Errorf("%s seed %d: Legends records %s", size, seed, ev.Type)
				}
			}
			t.Logf("%s seed %d: moves %v", size, seed, moves)
		}
	}
}

// A gate's rules: identifying it identifies its controls world and says
// so; it comes on once, for good, with a Legends line naming it (and an
// alert for a rival's doing); every other gate is then seen, not
// identified; and once lit its summary says what it reaches.
func TestGateRules(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 4)
	g := c.Gates()[0]
	gate, ctl := firstGate(c)
	if gate.Identified || ctl.Identified {
		t.Fatal("gate or controls identified at the start")
	}
	c.Identify(gate)
	if !ctl.Identified || !strings.Contains(gate.Summary, ctl.Name) {
		t.Fatalf("identifying the gate: controls identified %v, summary %q", ctl.Identified, gate.Summary)
	}
	vault := false
	for _, f := range ctl.Fixtures {
		vault = vault || f.Kind == GateControlsKind && f.Structure == GateVaultStructure
	}
	if !vault || c.LocationTier(ctl) == history.TierThreat {
		t.Fatalf("controls world: vault %v, tier %s", vault, c.LocationTier(ctl))
	}
	before := c.KnownEventCount()
	revealed, ok := c.SwitchGateOn(g, "mirror")
	if _, again := c.SwitchGateOn(g, GateByPlayer); !ok || again {
		t.Fatal("the gate should come on once")
	}
	if g.OnBy != "mirror" || len(c.News) != 1 || !strings.Contains(c.News[0], gate.Name) || c.KnownEventCount() != before+1 {
		t.Errorf("by %q news %v events %d->%d", g.OnBy, c.News, before, c.KnownEventCount())
	}
	if ev := c.History.Events[len(c.History.Events)-1]; ev.Type != "gate_switched_on" || ev.Vars["gate"] != gate.Name {
		t.Errorf("Legends line %+v does not name %s", ev, gate.Name)
	}
	if revealed != len(c.Gates())-1 {
		t.Errorf("lighting revealed %d gates, want %d", revealed, len(c.Gates())-1)
	}
	for _, o := range c.Gates()[1:] {
		if l := c.GateLocationOf(o); !c.IsSeen(l) || l.Identified {
			t.Errorf("%s after the reveal: seen %v identified %v", l.ID, c.IsSeen(l), l.Identified)
		}
	}
	if gate.Summary != c.GateSummaryOf(g) || !strings.Contains(gate.Summary, "No other gate") {
		t.Errorf("lone lit gate summary %q", gate.Summary)
	}
	c.SwitchGateOn(c.Gates()[1], GateByPlayer)
	if !strings.Contains(gate.Summary, "(1)") {
		t.Errorf("lit gate summary with two lit %q", gate.Summary)
	}
}

// Every galaxy has its size's gate count (3 / 5 / 7), each with its own
// controls world (a start world, not a threat, with the vault fixture),
// none of either inside a safe start, every gate named and all names
// different, and the first five vaults' guardian sets all different.
func TestGateNetworkPlacement(t *testing.T) {
	useRepoData(t)
	want := map[string]int{"small": 3, "medium": 5, "large": 7}
	safeR := safeRadius(genConfig())
	for _, sz := range []string{"small", "medium", "large"} {
		for _, sh := range []string{"spiral", "ring", "irregular", "elliptical"} {
			for seed := int64(1); seed <= 3; seed++ {
				c, err := generateGalaxy(seed, sz, sh)
				if err != nil {
					t.Fatal(err)
				}
				where := sz + "/" + sh
				gs := c.Gates()
				if len(gs) != want[sz] {
					t.Errorf("%s seed %d: %d gates, want %d", where, seed, len(gs), want[sz])
				}
				names, ctls, sets := map[string]bool{}, map[string]bool{}, map[string]bool{}
				minD := math.Inf(1)
				for i, g := range gs {
					gl, ctl := c.GateLocationOf(g), c.ControlsOf(g)
					if gl == nil || ctl == nil || !ctl.HasSite() {
						t.Fatalf("%s seed %d: gate %d %v controls %v", where, seed, i, gl, ctl)
					}
					if names[gl.Name] || ctls[ctl.ID] {
						t.Errorf("%s seed %d: gate %s shares a name or controls world", where, seed, gl.ID)
					}
					names[gl.Name], ctls[ctl.ID] = true, true
					if i < 5 {
						if sets[g.Guardians] || GuardianSetByID(g.Guardians) == nil {
							t.Errorf("%s seed %d: gate %s guardians %q repeat or unknown", where, seed, gl.ID, g.Guardians)
						}
						sets[g.Guardians] = true
					}
					if c.nearLandfall(gl.X, gl.Y, safeR) || c.nearLandfall(ctl.X, ctl.Y, safeR) {
						t.Errorf("%s seed %d: %s or its controls inside a safe start", where, seed, gl.ID)
					}
					if tier := c.LocationTier(ctl); tier == history.TierThreat {
						t.Errorf("%s seed %d: %s's controls world is a threat", where, seed, gl.ID)
					}
					vault := 0
					for _, f := range ctl.Fixtures {
						if f.Kind == GateControlsKind {
							vault++
						}
					}
					if vault != 1 {
						t.Errorf("%s seed %d: %s's controls world has %d vaults", where, seed, gl.ID, vault)
					}
					for _, o := range gs[:i] {
						oc := c.ControlsOf(o)
						minD = math.Min(minD, math.Hypot(oc.X-ctl.X, oc.Y-ctl.Y))
					}
				}
				t.Logf("%s seed %d: %d gates, controls worlds at least %.0f apart", where, seed, len(gs), minD)
			}
		}
	}
}

// The extra gates change nothing else: a galaxy generated with one gate
// and the same galaxy with its size's count hold the same systems with the
// same archetypes, names, histories, tiers and quests, and the first gate
// in the same place. What differs is the extra gates and the vault
// fixtures on their controls worlds (the off-screen history stays
// identical while no gate is lit).
func TestExtraGatesChangeNoHistory(t *testing.T) {
	useRepoData(t)
	raw, err := os.ReadFile(GenerationConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	for _, s := range cfg["galaxy"].(map[string]any)["sizes"].([]any) {
		s.(map[string]any)["gates"] = 1
	}
	one, _ := json.Marshal(cfg)
	path := filepath.Join(t.TempDir(), "generation.json")
	if err := os.WriteFile(path, one, 0o644); err != nil {
		t.Fatal(err)
	}
	full := GenerationConfigPath
	t.Cleanup(func() { GenerationConfigPath = full })
	for _, sz := range []string{"small", "large"} {
		for seed := int64(1); seed <= 3; seed++ {
			GenerationConfigPath = path
			a, err := GenerateCampaignOpts("One", seed, GenOptions{Size: sz})
			if err != nil {
				t.Fatal(err)
			}
			GenerationConfigPath = full
			b, err := GenerateCampaignOpts("One", seed, GenOptions{Size: sz})
			if err != nil {
				t.Fatal(err)
			}
			if len(a.Gates()) != 1 || len(b.Gates()) < 3 {
				t.Fatalf("%s seed %d: %d and %d gates", sz, seed, len(a.Gates()), len(b.Gates()))
			}
			ga, gb := a.Gates()[0], b.Gates()[0]
			if ga.ID != gb.ID || ga.ControlsID != gb.ControlsID || a.Locations[ga.ID].X != b.Locations[gb.ID].X {
				t.Errorf("%s seed %d: the first gate moved", sz, seed)
			}
			for _, la := range a.Systems() {
				lb := b.Locations[la.ID]
				if lb == nil || la.Name != lb.Name || la.Archetype != lb.Archetype || la.History != lb.History ||
					a.LocationTier(la) != b.LocationTier(lb) || la.ScenarioID != lb.ScenarioID {
					t.Errorf("%s seed %d: %s differs", sz, seed, la.ID)
				}
			}
			if len(a.History.Events) != len(b.History.Events) || len(a.QuestDefs) != len(b.QuestDefs) || len(a.Fleets) != len(b.Fleets) {
				t.Errorf("%s seed %d: events %d/%d quests %d/%d fleets %d/%d", sz, seed,
					len(a.History.Events), len(b.History.Events), len(a.QuestDefs), len(b.QuestDefs), len(a.Fleets), len(b.Fleets))
			}
			for i := range a.QuestDefs {
				if i < len(b.QuestDefs) && a.QuestDefs[i].ID != b.QuestDefs[i].ID {
					t.Errorf("%s seed %d: quest %d %s vs %s", sz, seed, i, a.QuestDefs[i].ID, b.QuestDefs[i].ID)
				}
			}
		}
	}
}

// With the tutorial on, no gate sits in the Training Ground's start: every
// gate is farther from the Wreck Site than the Training Ground, and none is
// within a safe start of it.
func TestGatesClearOfTheTutorial(t *testing.T) {
	useRepoData(t)
	for seed := int64(1); seed <= 8; seed++ {
		c := genCampaign(t, seed)
		tg := AddTutorialLocation(c)
		w := c.Locations[AdriftLocationID]
		r := safeRadius(genConfig())
		for _, g := range c.Gates() {
			gl := c.GateLocationOf(g)
			if math.Hypot(gl.X-w.X, gl.Y-w.Y) <= math.Hypot(tg.X-w.X, tg.Y-w.Y) || math.Hypot(gl.X-tg.X, gl.Y-tg.Y) <= r {
				t.Errorf("seed %d: %s inside the tutorial's start", seed, gl.ID)
			}
			if c.TutorialTravelLock(soleShip(c), gl.ID) == "" {
				t.Errorf("seed %d: the tutorial's travel lock lets the ship go to %s", seed, gl.ID)
			}
		}
	}
}

// The jump: from a lit gate to another lit gate costs jump_fuel and
// jump_days whatever the distance; from a dark gate, to a dark gate, or to
// anywhere else it is ordinary travel; and nothing routes through the gates
// by itself.
func TestGateJumpRule(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 5)
	gs := c.Gates()
	a, b, d := c.GateLocationOf(gs[0]), c.GateLocationOf(gs[1]), c.GateLocationOf(gs[2])
	placeShip(c, a.ID)
	far := int(math.Round(math.Hypot(b.X-a.X, b.Y-a.Y)))
	if c.GateJump(soleShip(c), b.ID) || c.FuelCost(soleShip(c), b.ID) != far {
		t.Fatalf("dark gates: jump %v fuel %d, want ordinary %d", c.GateJump(soleShip(c), b.ID), c.FuelCost(soleShip(c), b.ID), far)
	}
	c.SwitchGateOn(gs[0], GateByPlayer)
	if c.GateJump(soleShip(c), b.ID) {
		t.Fatal("a jump to a dark gate")
	}
	c.SwitchGateOn(gs[1], GateByPlayer)
	cfg := GateCfg()
	if !c.GateJump(soleShip(c), b.ID) || c.FuelCost(soleShip(c), b.ID) != cfg.JumpFuel || c.TravelDays(soleShip(c), b.ID) != cfg.JumpDays {
		t.Errorf("lit to lit: jump %v fuel %d days %d, want %d and %d", c.GateJump(soleShip(c), b.ID), c.FuelCost(soleShip(c), b.ID), c.TravelDays(soleShip(c), b.ID), cfg.JumpFuel, cfg.JumpDays)
	}
	if c.GateJump(soleShip(c), d.ID) || c.GateJump(soleShip(c), a.ID) {
		t.Error("a jump to a dark gate, or to where the ship is")
	}
	// Anywhere else from a lit gate is the straight line: no auto-routing.
	ctl := c.ControlsOf(gs[1])
	if want := int(math.Round(math.Hypot(ctl.X-a.X, ctl.Y-a.Y))); c.FuelCost(soleShip(c), ctl.ID) != want || c.GateJump(soleShip(c), ctl.ID) {
		t.Errorf("to %s beside the far gate: fuel %d, want the straight %d", ctl.ID, c.FuelCost(soleShip(c), ctl.ID), want)
	}
	// Away from the gate, the far gate costs the distance.
	placeShip(c, c.ControlsOf(gs[0]).ID)
	if c.GateJump(soleShip(c), b.ID) || c.TravelDays(soleShip(c), b.ID) != JumpDays(c.FuelCost(soleShip(c), b.ID)) {
		t.Error("a jump from somewhere not a gate")
	}
}
