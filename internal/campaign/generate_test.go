package campaign

import (
	"math"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/landing_party/internal/objective"
)

// useRepoData points the data-driven loaders at the real templates/config in
// the repo's data/ directory (tests run from the package dir).
func useRepoData(t *testing.T) {
	t.Helper()
	LocationTemplatePath = "../../data/location_templates.json"
	QuestTemplatePath = "../../data/quest_templates.json"
	GenerationConfigPath = "../../data/generation.json"
	lore.NamesPath = "../../data/names.json"
	history.DataDir = "../../data/history"
	history.MapsDir = "../../data/maps"
	FactionsPath = "../../data/factions.json"
}

func genCampaign(t *testing.T, seed int64) *Campaign {
	t.Helper()
	c, err := GenerateCampaign("Test", seed)
	if err != nil {
		t.Fatalf("GenerateCampaign: %v", err)
	}
	return c
}

func TestGenerateCampaignShape(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 42)

	if shipPlace(c) == "" {
		t.Fatal("no start location set")
	}
	if start := c.StartLocation(); start == nil || !start.HasSite() {
		t.Fatalf("start location invalid: %+v", start)
	}
	gate, _ := firstGate(c)
	if gate == nil || gate.Kind != GateKind || gate.HasSite() {
		t.Fatalf("gate %+v", gate)
	}
	if len(c.QuestDefs) == 0 {
		t.Fatal("no quests generated")
	}
	// Only the landfall system identified; the Star Map draws what is seen.
	discovered := 0
	for _, l := range c.Locations {
		if l.Identified {
			discovered++
		}
	}
	if discovered != 2 || len(c.MapLocations()) < 3 {
		t.Fatalf("expected the Wreck Site and the landfall identified of the whole galaxy, got %d of %d", discovered, len(c.MapLocations()))
	}
}

func TestScannerResearchLevels(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 1)
	if c.ScannerLevel() != 0 {
		t.Fatalf("fresh scanner level = %d, want 0", c.ScannerLevel())
	}
	if c.ScanFuelCost() != 40 {
		t.Fatalf("base scan cost = %d, want 40", c.ScanFuelCost())
	}
	c.UnlockTech("ship_scanner_1")
	c.UnlockTech("ship_scanner_2")
	c.UnlockTech("ship_scanner_3")
	if c.ScannerLevel() != 3 {
		t.Fatalf("scanner level = %d, want 3", c.ScannerLevel())
	}
	c.UnlockTech("scan_efficiency_1")
	if c.ScanFuelCost() != 25 {
		t.Fatalf("scan cost after efficiency_1 = %d, want 25", c.ScanFuelCost())
	}
	c.UnlockTech("scan_efficiency_2")
	if c.ScanFuelCost() != 15 {
		t.Fatalf("scan cost after efficiency_2 = %d, want 15", c.ScanFuelCost())
	}
}

// A scan runs from wherever the ship is (with a scanner) and creates nothing.
func TestScanRuns(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 7)
	if l, r := c.Scan(soleShip(c), 0); l != nil || r {
		t.Fatal("level 0 should not scan")
	}
	n := len(c.Locations)
	if _, ran := c.Scan(soleShip(c), 3); !ran {
		t.Fatal("scan did not run")
	}
	if len(c.Locations) != n {
		t.Fatal("a scan added a location")
	}
}

func TestTooClose(t *testing.T) {
	c := &Campaign{Locations: map[string]*Location{
		"a": {X: 0, Y: 0},
		"b": {X: 100, Y: 0},
	}}
	if !c.tooClose(3, 4, 6) { // distance 5 from "a", under minSep 6
		t.Fatal("a point 5 away should be too close at minSep 6")
	}
	if c.tooClose(50, 0, 6) { // far from both
		t.Fatal("the midpoint should not be too close")
	}
	if c.tooClose(0.1, 0, 0) { // minSep <= 0 disables the check
		t.Fatal("minSep <= 0 must disable the separation check")
	}
}

// Every generated location should sit at least MinSeparation from every other
// (so star-map icons don't overlap) and carry a unique name.
func TestGenerateSeparationAndUniqueNames(t *testing.T) {
	useRepoData(t)
	minSep := genConfig().MinSeparation
	if minSep <= 0 {
		t.Fatalf("expected positive min_separation from repo config, got %v", minSep)
	}
	for _, seed := range []int64{1, 7, 42, 99, 1234, 20240} {
		c := genCampaign(t, seed)
		names := make(map[string]string) // name -> owning id
		locs := make([]*Location, 0, len(c.Locations))
		for id, l := range c.Locations {
			if prev, dup := names[l.Name]; dup {
				t.Fatalf("seed %d: duplicate name %q on %s and %s", seed, l.Name, prev, id)
			}
			names[l.Name] = id
			locs = append(locs, l)
		}
		for i := 0; i < len(locs); i++ {
			for j := i + 1; j < len(locs); j++ {
				d := math.Hypot(locs[i].X-locs[j].X, locs[i].Y-locs[j].Y)
				if d < minSep {
					t.Fatalf("seed %d: %s and %s are %.2f apart (< min_separation %.1f)",
						seed, locs[i].ID, locs[j].ID, d, minSep)
				}
			}
		}
	}
}

func TestGenerateDeterministic(t *testing.T) {
	useRepoData(t)
	a := genCampaign(t, 1234)
	b := genCampaign(t, 1234)

	if shipPlace(a) != shipPlace(b) {
		t.Fatalf("start differs: %s vs %s", shipPlace(a), shipPlace(b))
	}
	if len(a.Locations) != len(b.Locations) || len(a.QuestDefs) != len(b.QuestDefs) {
		t.Fatalf("size differs: locs %d/%d quests %d/%d",
			len(a.Locations), len(b.Locations), len(a.QuestDefs), len(b.QuestDefs))
	}
	for id, la := range a.Locations {
		lb := b.Locations[id]
		if lb == nil || la.X != lb.X || la.Y != lb.Y || la.ScenarioID != lb.ScenarioID {
			t.Fatalf("location %s differs across identical seeds", id)
		}
	}
	// Different seed should (almost certainly) produce a different layout.
	if d := genCampaign(t, 9999); shipPlace(d) == shipPlace(a) &&
		len(d.Locations) == len(a.Locations) {
		t.Log("warning: seed 9999 produced same-size layout as 1234 (not necessarily a bug)")
	}
}

func TestFuelCostIsDistance(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 7)

	if got := c.FuelCost(soleShip(c), shipPlace(c)); got != 0 {
		t.Fatalf("fuel to current location should be 0, got %d", got)
	}
	for id, loc := range c.Locations {
		if id == shipPlace(c) {
			continue
		}
		fc := c.FuelCost(soleShip(c), id)
		if fc <= 0 {
			t.Fatalf("nearby system %s has non-positive fuel cost %d (x=%.1f y=%.1f)", id, fc, loc.X, loc.Y)
		}
	}
}

func TestLocationBoundQuestRevealAndScope(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 3)

	// Find a generated contract: location-bound, available, its location
	// hidden until accepted (datapad quests are excluded — they start hidden).
	var q *Quest
	for i := range c.QuestDefs {
		d := &c.QuestDefs[i]
		if d.Location == "" || d.Delivery == "datapad" {
			continue
		}
		if c.Quests[d.ID].Status != QuestAvailable {
			continue
		}
		if loc := c.Locations[d.Location]; loc != nil && !loc.Identified {
			q = d
			break
		}
	}
	if q == nil {
		t.Skip("no hidden contract quest in this seed")
	}
	loc := c.Locations[q.Location]

	if c.Quests[q.ID].Status != QuestAvailable {
		t.Fatalf("contract should start available, got %s", c.Quests[q.ID].Status)
	}
	if !c.AcceptQuest(q.ID) {
		t.Fatal("AcceptQuest failed")
	}
	if !loc.Identified {
		t.Fatal("accepting a location-bound quest must reveal its location")
	}

	// Off-site: objective met elsewhere must NOT complete it.
	placeShip(c, "elsewhere")
	c.EvaluateQuests(objective.EvalContext{
		EntityCounts: map[string]int{},
		ResourceCounts: map[string]int{
			q.Objective.Resource: q.Objective.Threshold + 100,
		},
	})
	if c.Quests[q.ID].Status == QuestCompleted {
		t.Fatal("location-bound quest completed while off-site")
	}
}

func TestBountyQuestRegistersFixture(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 3)
	// Roll a lot of travel quests so a bounty contract is very likely.
	for i := 0; i < 200; i++ {
		c.MaybeTravelQuests(soleShip(c))
	}
	found := false
	for i := range c.QuestDefs {
		q := &c.QuestDefs[i]
		if q.Objective.Trigger != objective.TriggerTargetKilled {
			continue
		}
		found = true
		if q.Objective.Target != q.ID {
			t.Fatalf("bounty %s objective target = %q, want its own id", q.ID, q.Objective.Target)
		}
		loc := c.Locations[q.Location]
		if loc == nil {
			t.Fatalf("bounty %s bound to missing location %q", q.ID, q.Location)
		}
		var fx *QuestFixture
		for j := range loc.Fixtures {
			if loc.Fixtures[j].QuestID == q.ID {
				fx = &loc.Fixtures[j]
			}
		}
		if fx == nil {
			t.Fatalf("bounty %s has no fixture on its location", q.ID)
		}
		// Valid if it either names a creature (legacy: spawned in the
		// open) or names a structure (the generator script spawns and
		// flags the target). Must not be pre-Spawned.
		if (fx.Blueprint == "" && fx.Structure == "") || fx.Spawned {
			t.Fatalf("fixture for %s invalid: %+v", q.ID, *fx)
		}
	}
	if !found {
		t.Skip("no bounty quest generated for this seed/run")
	}

	// AddFixture must dedupe by quest id.
	loc := &Location{}
	loc.AddFixture(QuestFixture{QuestID: "z", Blueprint: "a"})
	loc.AddFixture(QuestFixture{QuestID: "z", Blueprint: "b"})
	if len(loc.Fixtures) != 1 || loc.Fixtures[0].Blueprint != "a" {
		t.Fatalf("AddFixture should dedupe by quest id, got %+v", loc.Fixtures)
	}
}

func TestDatapadQuestsGenerated(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 11)

	dpQuests := 0
	for i := range c.QuestDefs {
		q := &c.QuestDefs[i]
		if q.Delivery != "datapad" {
			continue
		}
		dpQuests++
		// Hidden until its datapad is recovered.
		if c.Quests[q.ID].Status != QuestHidden {
			t.Fatalf("datapad quest %s should be hidden, got %s", q.ID, c.Quests[q.ID].Status)
		}
		loc := c.Locations[q.Location]
		if loc == nil {
			t.Fatalf("datapad quest %s bound to missing location %q", q.ID, q.Location)
		}
		found := false
		for _, fx := range loc.Fixtures {
			if fx.QuestID == q.ID {
				if fx.Kind != "datapad" || fx.Blueprint != "datapad" {
					t.Fatalf("fixture for %s wrong: %+v", q.ID, fx)
				}
				found = true
			}
		}
		if !found {
			t.Fatalf("datapad quest %s has no datapad fixture on its location", q.ID)
		}
	}
	if dpQuests == 0 {
		t.Fatal("no datapad quests generated")
	}
	t.Logf("generated %d datapad quests across %d locations", dpQuests, len(c.Locations))
}

func TestTravelRollRateAndProgression(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 55)
	baseQuests := len(c.QuestDefs)

	hits := 0
	for i := 0; i < 240; i++ {
		if added := c.MaybeTravelQuests(soleShip(c)); added > 0 {
			hits++
			if added < 1 || added > 4 {
				t.Fatalf("added out of 1d4 range: %d", added)
			}
		}
	}
	// ~1/6 of 240 ≈ 40; allow a wide band so it never flakes.
	if hits < 10 || hits > 80 {
		t.Fatalf("travel-roll hit rate implausible: %d/240 (expected ~40)", hits)
	}
	if len(c.QuestDefs) <= baseQuests {
		t.Fatal("travel rolls never added quests")
	}
}

func TestTravelRollDeterministic(t *testing.T) {
	useRepoData(t)
	a := genCampaign(t, 88)
	b := genCampaign(t, 88)
	for i := 0; i < 50; i++ {
		na := a.MaybeTravelQuests(soleShip(a))
		nb := b.MaybeTravelQuests(soleShip(b))
		if na != nb {
			t.Fatalf("jump %d: non-deterministic travel roll (%d vs %d)", i, na, nb)
		}
	}
}
