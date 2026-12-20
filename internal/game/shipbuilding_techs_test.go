package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/research"
)

// The Shipbuilding techs (getting_a_ship_plan.md, decision 26, the owner:
// "Put them behind tech. I like the idea of a Shipbuilding tech tree").

// shipbuildingLocks is what each tech of the tree unlocks in the build menu.
var shipbuildingLocks = map[string][]string{
	"shipbuilding":           {"shipyard_small", "shipyard_console", "hull_window"},
	"yard_machinery":         {"shipyard_medium", "welding_arm"},
	"heavy_yards":            {"shipyard_large"},
	"ftl_drive_construction": {"ftl_drive_build"},
}

// Each tech locks what it should and no more: the tree's order (Shipbuilding,
// then Yard Machinery, then Heavy Yards; the FTL drive from Shipbuilding),
// every one the player's own (manual_only); before a tech is known its
// entries are locked and a click lays no yard; after, they are open, and
// still after a load. The
// hull's common pieces (walls, floors, doors, stairs, the helm) are never
// locked: aboard ships and in the directors' builds they are as they were.
func TestShipbuildingTechsLockTheirEntries(t *testing.T) {
	w, ms, _, _ := yardScene(t)
	parent := map[string]string{"shipbuilding": "basic_metallurgy", "yard_machinery": "shipbuilding",
		"heavy_yards": "yard_machinery", "ftl_drive_construction": "shipbuilding"}
	for k, p := range parent {
		tech, ok := research.GetTech(k)
		if !ok || tech.RequiresTech != p || !tech.ManualOnly {
			t.Errorf("%s: %+v, want after %s and the player's own", k, tech, p)
		}
	}
	for tech, kinds := range shipbuildingLocks {
		for _, k := range kinds {
			if b := construction.GetBuildable(k); b.RequiredTech != tech {
				t.Errorf("%s needs %q, want %q", k, b.RequiredTech, tech)
			}
		}
	}
	for _, k := range []string{"hull_wall", "hull_floor", "airlock", "blast_door", "stairs_up", "stairs_down", "helm"} {
		if ms.techLocked(k) {
			t.Errorf("%s is locked", k)
		}
	}
	// No yard is laid by a click before Shipbuilding.
	yards := len(ms.level.Yards)
	x, y, ok := clearYardSpot(ms, 14, 10)
	if !ok {
		t.Skip("no clear ground for a second yard")
	}
	ms.buildMode = "shipyard_small"
	if ms.canPlaceBuild("shipyard_small", x, y) {
		t.Error("the small yard's ghost is open before Shipbuilding")
	}
	ms.addBuildTask(x, y)
	if len(ms.level.Yards) != yards {
		t.Fatal("a yard laid before Shipbuilding")
	}
	ms.unlockTech("basic_metallurgy")
	for _, tech := range []string{"shipbuilding", "yard_machinery", "heavy_yards", "ftl_drive_construction"} {
		for _, k := range shipbuildingLocks[tech] {
			if !ms.techLocked(k) {
				t.Errorf("%s is open before %s", k, tech)
			}
		}
		ms.unlockTech(tech)
		for _, k := range shipbuildingLocks[tech] {
			if ms.techLocked(k) {
				t.Errorf("%s is locked after %s", k, tech)
			}
		}
	}
	ms.buildMode = "shipyard_small"
	if !ms.canPlaceBuild("shipyard_small", x, y) {
		t.Error("the small yard's ghost is shut after Shipbuilding")
	}
	ms.addBuildTask(x, y)
	if len(ms.level.Yards) != yards+1 {
		t.Error("no yard laid after Shipbuilding")
	}
	// Known after a load.
	loaded := reloadCampaign(t, w.wm)
	site := loaded.loaded[w.a]
	if site == nil {
		var err error
		if site, err = loaded.ViewLocation(w.a); err != nil {
			t.Fatal(err)
		}
	}
	for tech, kinds := range shipbuildingLocks {
		for _, k := range kinds {
			if site.techLocked(k) {
				t.Errorf("%s is locked after a load, %s known before it", k, tech)
			}
		}
	}
}

// clearYardSpot is the first place near the colony where a yard w by h may
// be laid, scanning outward ring by ring.
func clearYardSpot(ms *MainState, w, h int) (int, int, bool) {
	st := ms.MainSettlement
	z := ms.camera.Z
	for r := 0; r <= 60; r++ {
		for oy := -r; oy <= r; oy++ {
			for ox := -r; ox <= r; ox++ {
				if max(absI(ox), absI(oy)) != r {
					continue
				}
				if x, y := st.CenterX+ox, st.CenterY+oy; yardClearWhy(ms.level, x, y, z, w, h) == "" {
					return x, y, true
				}
			}
		}
	}
	return 0, 0, false
}
