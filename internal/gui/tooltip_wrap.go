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
