package campaign

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/history"
)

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
			if c.GateIsOn() {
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

// The gate's rules: identifying it identifies its controls world and says
// so; it comes on once, for good, with a Legends line (and an alert for a
// rival's doing), and once lit its summary says it leads nowhere yet.
func TestGateRules(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 4)
	gate, ctl := c.GateLocation(), c.ControlsLocation()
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
	if !c.SwitchGateOn("mirror") || c.SwitchGateOn(GateByPlayer) {
		t.Fatal("the gate should come on once")
	}
	if c.Galaxy.GateOnBy != "mirror" || len(c.News) != 1 || c.KnownEventCount() != before+1 {
		t.Errorf("by %q news %v events %d->%d", c.Galaxy.GateOnBy, c.News, before, c.KnownEventCount())
	}
	if gate.Summary != c.GateSummary() || !strings.Contains(gate.Summary, "nowhere") {
		t.Errorf("lit gate summary %q", gate.Summary)
	}
}
