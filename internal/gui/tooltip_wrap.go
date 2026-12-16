package gui

import (
	"strings"

	mlge_text "github.com/mechanical-lich/mlge/text"
)

// tooltipWrapChars is the widest line of a tooltip's text, in characters.
// minui's Tooltip lays its text out one line per "\n" and never wraps, so a
// long description (the Patch order's) came out wider than the screen and
// was pushed off both sides. At its 14px font this is about 480px. DRAFT
// number.
const tooltipWrapChars = 60

// wrapTooltip breaks s into lines of at most tooltipWrapChars at spaces,
// keeping its own line breaks.
func wrapTooltip(s string) string {
	if len(s) <= tooltipWrapChars && !strings.Contains(s, "\n") {
		return s
	}
	return strings.Join(mlge_text.Wrap(s, tooltipWrapChars, 0), "\n")
}

// detailWrapChars is the widest line of the hover details panel, in
// characters: its 220px less padding at the label font (about 6px a
// character). Without it a long line (a dead door's, a decayed station's
// floor name) ran past the panel and off the screen. DRAFT number.
const detailWrapChars = 33

// wrapDetail breaks a hover panel line at spaces to fit the panel, its
// leading indent kept and its continuation lines indented two more.
func wrapDetail(s string) string {
	if len(s) <= detailWrapChars || strings.Contains(s, "\n") {
		return s
	}
	trimmed := strings.TrimLeft(s, " ")
	indent := s[:len(s)-len(trimmed)]
	lines := mlge_text.Wrap(trimmed, detailWrapChars-len(indent)-2, 0)
	for i := range lines {
		if i == 0 {
			lines[i] = indent + lines[i]
		} else {
			lines[i] = indent + "  " + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}
