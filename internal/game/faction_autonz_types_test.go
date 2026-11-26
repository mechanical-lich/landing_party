package game

import (
	"image"
	_ "image/png"
	"os"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// autonzTypeX is each autonz type's first frame on autonz_units
// (assets/entities/autonz_creatures_32x48.png): 32x48 cells, two frames
// each, the metal row at y 0, mixed at 48, flesh at 96 (the rows are print
// materials; bronze is a tint: autonz_materials_plan.md).
var autonzTypeX = map[string]int{
	"wire_placer": 192, "enforcer": 256, "relay_drone": 0, "seeker": 64,
	"harvester": 384, "sentinel": 320, "warden": 448,
}

// Every autonz type spawns from its own blueprint with its column, the
// first row, its type's stats and role, and no tier (bronze went with print
// materials: autonz_materials_plan.md).
func TestAutonzTypesSpawn(t *testing.T) {
	d := campaign.LoadFactionData().Doctrine("autonz")
	if d == nil || !d.HasTypes() || d.Broods() {
		t.Fatalf("autonz doctrine typed %v, broods %v", d.HasTypes(), d.Broods())
	}
	if len(d.Types) != len(autonzTypeX) || len(d.Tiers) != 0 {
		t.Fatalf("autonz types %v, tiers %v", d.TypeKeys(), d.Tiers)
	}
	for typ, x := range autonzTypeX {
		dt := d.Types[typ]
		if dt.Blueprint == "" || !factory.BlueprintExists(dt.Blueprint) {
			t.Fatalf("%s: blueprint %q", typ, dt.Blueprint)
		}
		id := "fp_type_" + typ
		notePresenceTechs(id, nil)
		e, err := factory.CreateTyped(dt.Blueprint, 0, 0, 0, typ, id)
		if err != nil {
			t.Fatal(err)
		}
		a := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
		h := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
		s := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
		k := components.KinOf(e)
		if a.SpriteX != x || a.SpriteY != 0 {
			t.Errorf("%s: sprite (%d,%d), want (%d,0)", typ, a.SpriteX, a.SpriteY, x)
		}
		if h.MaxHealth != dt.Health || s.Str != dt.Str || s.Dex != dt.Dex || s.AC != dt.AC || s.BasicAttackDice != dt.Attack {
			t.Errorf("%s: hp %d str %d dex %d ac %d %s", typ, h.MaxHealth, s.Str, s.Dex, s.AC, s.BasicAttackDice)
		}
		if k == nil || k.Type != typ || k.Tier != "" {
			t.Errorf("%s: kin %+v", typ, k)
		}
	}
}

// Every autonz type's sprite cells are drawn on the sheet in all three
// material rows, both frames.
func TestAutonzSheetCells(t *testing.T) {
	f, err := os.Open("assets/entities/autonz_creatures_32x48.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	cells := map[string]int{"dormant enforcer": 512}
	for typ, x := range autonzTypeX {
		cells[typ] = x
	}
	for what, x0 := range cells {
		for _, c := range [][2]int{{x0, 0}, {x0, 48}, {x0, 96}, {x0 + 32, 0}, {x0 + 32, 48}, {x0 + 32, 96}} {
			x, y := c[0], c[1]
			n := 0
			for dy := 0; dy < 48; dy++ {
				for dx := 0; dx < 32; dx++ {
					if _, _, _, a := im.At(x+dx, y+dy).RGBA(); a > 0 {
						n++
					}
				}
			}
			if n < 50 {
				t.Errorf("%s at (%d,%d): %d drawn pixels", what, x, y, n)
			}
		}
	}
}

// A stage with nothing unlocked keeps Phase E's crew: a node 0.75 wire
// placers / 0.25 enforcers, a hub 0.6 / 0.4.
func TestAutonzMixFallsBack(t *testing.T) {
	d := campaign.LoadFactionData().Doctrine("autonz")
	for stage, want := range map[int]map[string]float64{0: {"wire_placer": 0.75, "enforcer": 0.25}, 1: {"wire_placer": 0.6, "enforcer": 0.4}} {
		got := d.TypeMix(stage, nil, nil)
		if len(got) != len(want) {
			t.Errorf("stage %d mix %v", stage, got)
		}
		for k, v := range want {
			if got[k] < v-1e-9 || got[k] > v+1e-9 {
				t.Errorf("stage %d %s %.3f, want %.2f", stage, k, got[k], v)
			}
		}
	}
	if e := d.EconomyTypes(); len(e) != 2 || e[0] != "wire_placer" || e[1] != "relay_drone" {
		t.Errorf("economy %v", e)
	}
}

// Each autonz type's print_cost is its print recipe's cost, the recipe
// prints its blueprint at a station that exists, and its tech is the type's
// unlock.
func TestAutonzPrintCosts(t *testing.T) {
	useContentTables(t)
	d := campaign.LoadFactionData().Doctrine("autonz")
	seen := map[string]bool{}
	for _, r := range crafting.AllRecipes() {
		key := r.Key
		dt := d.Types[r.KinType]
		if r.KinType == "" || dt == nil {
			continue
		}
		seen[r.KinType] = true
		if r.Output != dt.Blueprint || r.RequiresTech != dt.Unlock || !r.DeployOnCraft {
			t.Errorf("%s: output %s tech %q deploy %v; type %s unlock %q", key, r.Output, r.RequiresTech, r.DeployOnCraft, dt.Blueprint, dt.Unlock)
		}
		if len(r.Cost) != len(dt.PrintCost) {
			t.Errorf("%s cost %v, type %v", key, r.Cost, dt.PrintCost)
		}
		for k, v := range dt.PrintCost {
			if r.Cost[k] != v {
				t.Errorf("%s cost %v, type %v", key, r.Cost, dt.PrintCost)
			}
		}
		if !factory.BlueprintExists(r.Station) && r.Station != "autonz_foundry" {
			t.Errorf("%s station %s", key, r.Station)
		}
	}
	for typ := range d.Types {
		if !seen[typ] {
			t.Errorf("no print recipe for %s", typ)
		}
	}
	if r, ok := crafting.GetRecipe("refine_ferrite"); !ok || r.Station != "autonz_foundry" || r.Output != "ferrite" || r.Count != 2 {
		t.Errorf("refine_ferrite %+v", r)
	}
}
