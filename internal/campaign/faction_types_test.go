package campaign

import (
	"math"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/history"
)

// The hive's types are data: nine of them (hive_rework_plan.md, a; the
// Pool Tender since the hive's food), one morph, each at its cell of the
// sheet (the Pool Tender borrows the Viner's until it has art of its own);
// the stage mixes name types; the fallbacks, the maturing graph and the
// aliases resolve.
func TestHiveTypesLoad(t *testing.T) {
	useRepoData(t)
	d := hiveDoctrine(t)
	if len(d.Types) != 9 {
		t.Fatalf("%d types, want 9", len(d.Types))
	}
	cells := map[int]bool{}
	for k, ty := range d.Types {
		if d.Morphs[ty.Morph] == nil || ty.SpriteDX%64 != 0 || ty.SpriteDX > 448 || ty.Name == "" || ty.Health <= 0 {
			t.Errorf("type %s: %+v", k, ty)
		}
		if k == "pool_tender" {
			continue // the Viner's cell, borrowed (DRAFT: no art yet)
		}
		if cells[ty.SpriteDX] {
			t.Errorf("type %s shares cell %d", k, ty.SpriteDX)
		}
		cells[ty.SpriteDX] = true
	}
	for m, fb := range d.MorphFallback {
		if ty := d.Types[fb]; ty == nil || ty.Unlock != "" {
			t.Errorf("fallback of %s is %s, want a starting type", m, fb)
		}
	}
	for i, st := range d.Stages {
		for k := range st.Mix {
			if d.Types[k] == nil {
				t.Errorf("stage %d mix names %q, not a type", i, k)
			}
		}
	}
	open := d.TypesUnlocked(nil)
	for _, k := range []string{"crawler", "viner", "slasher", "mother_plant", "pool_tender"} {
		if !open[k] {
			t.Errorf("unlocked at the start: %v, want %s", open, k)
		}
	}
	if len(open) != 5 {
		t.Errorf("unlocked at the start: %v, want five", open)
	}
	open = d.TypesUnlocked([]string{"tier_advanced", "tier_elite"})
	if !open["hive_guard"] || !open["scythe"] || open["spitter"] {
		t.Errorf("an old save's tier techs unlock %v, want the guard and the scythe", open)
	}
	// The graph: Crawler to Viner, Spitter or Pool Tender, Viner to Slasher
	// or Scythe, Slasher to Hive Guard, Spitter to Lobber, Lobber to Mother
	// Plant.
	want := map[string][]string{"crawler": {"viner", "spitter", "pool_tender"}, "viner": {"slasher", "scythe"}, "slasher": {"hive_guard"},
		"spitter": {"lobber"}, "lobber": {"mother_plant"}}
	for k := range d.Types {
		got := d.MatureEdges(k)
		if len(got) != len(want[k]) {
			t.Errorf("%s matures into %v, want %v", k, got, want[k])
			continue
		}
		for i := range got {
			if got[i] != want[k][i] {
				t.Errorf("%s matures into %v, want %v", k, got, want[k])
			}
		}
		for _, into := range got {
			ty := d.Types[into]
			if ty.MatureCost <= 0 || ty.MatureTicks <= 0 {
				t.Errorf("%s: no maturing cost or time", into)
			}
			// A body's cost is its biomass from a Crawler.
			if ty.Cost != d.Types[k].Cost+ty.MatureCost {
				t.Errorf("%s cost %d, want %s's %d + %d", into, ty.Cost, k, d.Types[k].Cost, ty.MatureCost)
			}
		}
	}
	for old, n := range d.TypeAliases {
		if d.Types[old] != nil || d.Types[n] == nil {
			t.Errorf("type alias %s -> %s", old, n)
		}
	}
}

// Maturing: an edge needs its target's research, except a Mother Plant while
// none stands.
func TestCanMature(t *testing.T) {
	useRepoData(t)
	d := hiveDoctrine(t)
	if !d.CanMature("crawler", "viner", nil, 0) || d.CanMature("crawler", "slasher", nil, 0) {
		t.Error("crawler edges wrong")
	}
	if d.CanMature("slasher", "hive_guard", nil, 0) || !d.CanMature("slasher", "hive_guard", []string{"hive_guard_graft"}, 3) {
		t.Error("the guard needs its graft")
	}
	if !d.CanMature("slasher", "hive_guard", []string{"hive_warrior_brood"}, 0) {
		t.Error("an old save's warrior brood is the guard graft")
	}
	if !d.CanMature("lobber", "mother_plant", nil, 0) || d.CanMature("lobber", "mother_plant", nil, 1) ||
		!d.CanMature("lobber", "mother_plant", []string{"hive_mother_graft"}, 1) {
		t.Error("a Mother Plant: free while none stands, else its graft")
	}
}

// Locked types give their share to their fallback, so a stage's mix always
// sums to 1 over unlocked types.
func TestTypeMixFallsBack(t *testing.T) {
	useRepoData(t)
	d := hiveDoctrine(t)
	loc := &Location{ScenarioID: "earth_like"}
	for _, techs := range [][]string{nil, {"hive_guard_graft"}, {"hive_guard_graft", "hive_scythe_graft", "hive_spitter_graft", "hive_lobber_graft"}} {
		for stage := range d.Stages {
			mix := d.TypeMix(stage, loc, techs)
			open := d.TypesUnlocked(techs)
			sum := 0.0
			for k, v := range mix {
				if !open[k] {
					t.Errorf("techs %v stage %d: locked %s in the mix", techs, stage, k)
				}
				sum += v
			}
			if math.Abs(sum-1) > 1e-9 {
				t.Errorf("techs %v stage %d: mix sums to %.2f", techs, stage, sum)
			}
		}
	}
	if mix := d.TypeMix(1, loc, nil); math.Abs(mix["viner"]-0.45) > 1e-9 || math.Abs(mix["slasher"]-0.3) > 1e-9 || math.Abs(mix["crawler"]-0.25) > 1e-9 {
		t.Errorf("a fresh nest's mix %v, want viner 0.45 slasher 0.3 crawler 0.25", mix)
	}
}

// Growth adds to the type most under the mix, starvation takes the type most
// over it with the Crawlers and Viners late and the Mother Plant last, a shot
// takes Crawlers first, a new presence is founded from the found list.
func TestUnitsCompositionRules(t *testing.T) {
	useRepoData(t)
	d := hiveDoctrine(t)
	loc := &Location{ScenarioID: "earth_like"}
	p := &FactionPresence{Stage: 1, KnownTechs: []string{"hive_guard_graft"}}
	d.AddUnits(p, loc, 20)
	// nest with guards: viner .45, slasher .15, guard .15, crawler .25
	if p.Units["viner"] != 9 || p.Units["slasher"] != 3 || p.Units["hive_guard"] != 3 || p.Units["crawler"] != 5 {
		t.Errorf("20 grown: %v, want 9 viners, 3 slashers, 3 guards, 5 crawlers", p.Units)
	}
	p.Units["mother_plant"] = 1
	d.StarveUnits(p, loc, 6)
	if p.Units["mother_plant"] != 1 || p.Units["viner"] != 9 || p.UnitsTotal() != 15 {
		t.Errorf("6 starved: %v, want the Viners and the Mother Plant kept", p.Units)
	}
	p.Units = map[string]int{"crawler": 2, "viner": 3, "hive_guard": 4, "mother_plant": 1}
	d.ShotUnits(p, loc, 4)
	if p.Units["crawler"] != 0 || p.Units["viner"] != 1 || p.Units["hive_guard"] != 4 || p.Units["mother_plant"] != 1 {
		t.Errorf("shot of 4: %v, want the 2 crawlers then 2 viners", p.Units)
	}
	q := &FactionPresence{}
	d.AddEconomyUnits(q, 2)
	if q.Units["mother_plant"] != 1 || q.Units["viner"] != 1 || len(q.Units) != 2 {
		t.Errorf("a landed seed: %v, want a Mother Plant and a Viner", q.Units)
	}
	d.AddEconomyUnits(q, 2)
	if q.Units["mother_plant"] != 1 || q.Units["viner"] != 3 {
		t.Errorf("a reinforced nest: %v, want two more Viners and no second Mother Plant", q.Units)
	}
	r := &FactionPresence{}
	d.AddEconomyUnits(r, 9)
	if r.Units["mother_plant"] != 1 || r.Units["viner"] != 6 || r.Units["crawler"] != 2 {
		t.Errorf("a nest of nine: %v, want the found list then Viners", r.Units)
	}
	// An old save's units are renamed.
	o := &FactionPresence{Population: 5, Units: map[string]int{"drone": 3, "warrior": 1, "scout": 1}}
	d.NormalizeUnits(o, loc)
	if o.Units["viner"] != 3 || o.Units["hive_guard"] != 1 || o.Units["scythe"] != 1 || o.UnitsTotal() != 5 {
		t.Errorf("an old save's units: %v", o.Units)
	}
}

// Over 300 days of Tier 1 every presence's units sum to its population, and
// its types are among the unlocked ones.
func TestUnitsTrackPopulation(t *testing.T) {
	useRepoData(t)
	for seed := int64(1); seed <= 4; seed++ {
		c, err := GenerateCampaignOpts("Units", seed, GenOptions{Factions: 2})
		if err != nil {
			t.Fatal(err)
		}
		fd := LoadFactionData()
		for day := 10; day <= 300; day += 10 {
			c.StarDate = history.StarDate(day)
			c.StepFactions(nil)
			for _, l := range c.sortedLocations() {
				for i := range l.Factions {
					p := &l.Factions[i]
					d := fd.Doctrine(p.Doctrine)
					if !d.HasTypes() {
						if p.Units != nil {
							t.Fatalf("seed %d day %d: untyped %s has units %v", seed, day, p.Doctrine, p.Units)
						}
						continue
					}
					if p.UnitsTotal() != p.Population {
						t.Fatalf("seed %d day %d %s: units %v sum %d, population %d", seed, day, p.ID, p.Units, p.UnitsTotal(), p.Population)
					}
					open := d.TypesUnlocked(p.KnownTechs)
					for k := range p.Units {
						if !open[k] {
							t.Errorf("seed %d day %d %s: locked %s", seed, day, p.ID, k)
						}
					}
				}
			}
		}
	}
}
