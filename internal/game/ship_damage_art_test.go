package game

import (
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/effect"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/tasklook"
	"github.com/mechanical-lich/mlge/task"
)

// drawn reports anything drawn in the size by size cell at (x, y) of a sheet.
func drawn(t *testing.T, sheet string, x, y, size int) bool {
	t.Helper()
	path, err := filepath.Abs(sheet)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if !(image.Rect(x, y, x+size, y+size)).In(im.Bounds()) {
		return false
	}
	for dy := 0; dy < size; dy++ {
		for dx := 0; dx < size; dx++ {
			if _, _, _, a := im.At(x+dx, y+dy).RGBA(); a > 0 {
				return true
			}
		}
	}
	return false
}

// Every cell a fight draws is on its sheet: a gun firing, a hit landing, the
// wreckage of each kind of fixture, the Repair Hull square.
func TestFightArtIsDrawn(t *testing.T) {
	useContentTables(t)
	const sheet = "assets/structures/ship_damage.png"
	cells := append([][2]int{}, hitFrames...)
	for bp, k := range gunsCfg().Kinds {
		if len(k.Firing) == 0 {
			t.Errorf("%s has no firing frames", bp)
		}
		cells = append(cells, k.Firing...)
	}
	for _, c := range cells {
		if !drawn(t, sheet, c[0], c[1], 32) {
			t.Errorf("nothing at %v of %s", c, sheet)
		}
	}
	cfg := gunsCfg()
	kinds := []string{cfg.Wreckage}
	for _, k := range cfg.WreckageOf {
		kinds = append(kinds, k.Blueprint)
	}
	for _, bp := range kinds {
		e, err := factory.Create(bp, 0, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		a := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
		if a.Resource != damageSheet || !drawn(t, sheet, a.SpriteX, a.SpriteY, 32) {
			t.Errorf("%s: %s at %d,%d", bp, a.Resource, a.SpriteX, a.SpriteY)
		}
	}
	look := taskLook(&task.Task{Action: task_requests.BuildAction, Data: task_requests.BuildRequest{Type: repairBuild}})
	if look.Name != "Repair Hull" || !look.HasIcon || !drawn(t, "assets/interface/icons.png", look.IconX, look.IconY, tasklook.Get().IconSize) {
		t.Errorf("the Repair Hull square: %+v", look)
	}
}

// What is left of a fixture is of its kind.
func TestWreckageByKind(t *testing.T) {
	cfg := gunsCfg()
	for bp, want := range map[string]string{
		"engine_console": "wrecked_console", "computer_terminal": "wrecked_console", "navigation_table": "wrecked_console",
		"munitions_rack": "wrecked_rack", "storage_locker": "wrecked_rack", "damage_control_locker": "wrecked_rack", "crew_bed": "wrecked_rack",
		"turbine": "wrecked_machine", "autocannon": "wrecked_machine", "ftl_drive": "wrecked_machine",
	} {
		if got := wreckageOf(bp, cfg); got != want {
			t.Errorf("%s leaves %s, want %s", bp, got, want)
		}
	}
}

// A hit is drawn on the player's ship on screen, and on the other's deck when
// that is; not on a level nobody looks at.
func TestHitsAreDrawnOnScreen(t *testing.T) {
	wm, sh, _, ms, _ := gunScene(t, 1, 40)
	em := effect.GetEffectManager()
	count := func() int { return em.Count() }
	was := count()
	wm.strikeOurs(sh, 1, nil)
	if count() != was {
		t.Error("a hit out of sight is drawn")
	}
	wm.strikeOurs(sh, 1, sh.ms)
	if count() != was+1 {
		t.Error("a hit on the ship on screen is not drawn")
	}
	mustFire(t, wm, sh)
	was = count()
	for i := 0; i < 1500 && count() == was; i++ {
		wm.TickBackground(ms)
	}
	if count() != was+1 {
		t.Error("a hit on her deck, on screen, is not drawn")
	}
}
