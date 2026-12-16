package gui

import (
	"strings"
	"testing"

	minui "github.com/mechanical-lich/mlge/ui/minui"
)

// Every line of a wrapped tooltip fits, no word is lost, and the text's own
// line breaks stay.
func TestWrapTooltip(t *testing.T) {
	var patch string
	for _, it := range buildOrderItems {
		if it.id == "patch" {
			patch = it.description
		}
	}
	if len(patch) <= tooltipWrapChars {
		t.Fatalf("the Patch description (%d chars) no longer needs wrapping; pick a longer one", len(patch))
	}
	got := wrapTooltip(patch)
	for _, line := range strings.Split(got, "\n") {
		if len(line) > tooltipWrapChars {
			t.Errorf("line %q is %d chars, over %d", line, len(line), tooltipWrapChars)
		}
	}
	if strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(patch), " ") {
		t.Errorf("words changed:\n%q\n%q", patch, got)
	}
	if got := wrapTooltip("Short."); got != "Short." {
		t.Errorf("short text changed: %q", got)
	}
	if got := wrapTooltip("A bed.\nCost: 2 wood"); got != "A bed.\nCost: 2 wood" {
		t.Errorf("line breaks lost: %q", got)
	}
}

// The Patch order's tooltip, as the build menu shows it, is narrower than
// half the screen (1152): before wrapping it was about 1,250px, wider than
// the screen, and was pushed off both sides.
func TestPatchTooltipFits(t *testing.T) {
	var patch hudBuildOrderItem
	for _, it := range buildOrderItems {
		if it.id == "patch" {
			patch = it
		}
	}
	tt := minui.NewTooltip("t")
	tt.SetContent(patch.label, patch.description, nil)
	tt.Layout()
	before := tt.GetBounds().Width
	tt.SetContent(patch.label, wrapTooltip(patch.description), nil)
	tt.Layout()
	if w := tt.GetBounds().Width; w > 576 {
		t.Errorf("wrapped Patch tooltip %dpx wide (unwrapped %d)", w, before)
	}
}

// Every hover panel line fits the panel: the longest a derelict place can
// show (a dead door's lines, a decayed station's floor name) wraps, indent
// kept.
func TestWrapDetail(t *testing.T) {
	for _, s := range []string{
		"Click to have a Labourer force it open.",
		"Tile: Research station floor, corroded",
		"Name: Main Generator (dead)",
		"  - Station Keycard x1 and a long tail of words",
	} {
		for _, l := range strings.Split(wrapDetail(s), "\n") {
			if len(l) > detailWrapChars {
				t.Errorf("%q: line %q is %d characters, the panel fits %d", s, l, len(l), detailWrapChars)
			}
		}
	}
	if got := wrapDetail("  - Station Keycard x1 and a long tail of words"); !strings.HasPrefix(got, "  - ") {
		t.Errorf("indent lost: %q", got)
	}
	if wrapDetail("Door: closed") != "Door: closed" {
		t.Error("a short line changed")
	}
}
