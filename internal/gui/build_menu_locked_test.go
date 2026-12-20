package gui

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/mlge/text"
)

// A locked build entry's note names the tech by its name, not its key,
// and every line of it fits the build menu.
func TestLockedBuildNoteNamesTechAndFits(t *testing.T) {
	if err := research.Load("../../data/research.json"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = research.Load("") })
	const maxW = 192 - 24
	lines := lockedBuildNote("ftl_drive_construction", maxW)
	joined := strings.Join(lines, " ")
	if joined != "requires FTL Drive Construction" {
		t.Errorf("note %q, want the tech's name", joined)
	}
	if len(lines) < 2 {
		t.Errorf("note %q on one line; expected it to wrap at %d px", lines, maxW)
	}
	for _, l := range lines {
		if w, _ := text.Measure(l, lockedNoteSize); int(w) > maxW {
			t.Errorf("line %q is %v px wide, over %d", l, w, maxW)
		}
		if strings.Contains(l, "…") {
			t.Errorf("line %q is cut off", l)
		}
	}
	// A key with no tech behind it is shown as is.
	if got := lockedBuildNote("no_such_tech", maxW); strings.Join(got, " ") != "requires no_such_tech" {
		t.Errorf("unknown tech note %q", got)
	}
}
