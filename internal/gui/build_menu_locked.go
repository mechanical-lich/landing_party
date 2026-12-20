package gui

import (
	"strings"

	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/mlge/text"
)

// lockedNoteSize is the font size of a locked build entry's note, the
// size a Label draws at by default.
const lockedNoteSize = 14.0

// lockedBuildNote is the line under a locked build-menu entry naming the
// tech it waits for, by the tech's name (its key when the tech is not in
// research.json), wrapped so no line is wider than maxW.
func lockedBuildNote(techKey string, maxW int) []string {
	name := techKey
	if t, ok := research.GetTech(techKey); ok && t.Name != "" {
		name = t.Name
	}
	return wrapToWidth("requires "+name, lockedNoteSize, maxW)
}

// wrapToWidth breaks s at spaces into lines whose drawn width at size is
// at most maxW. A single word wider than maxW is shortened with an
// ellipsis.
func wrapToWidth(s string, size float64, maxW int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(s) {
		try := word
		if line != "" {
			try = line + " " + word
		}
		if w, _ := text.Measure(try, size); int(w) <= maxW || line == "" {
			line = try
			continue
		}
		lines = append(lines, line)
		line = word
	}
	if line != "" {
		lines = append(lines, line)
	}
	for i, l := range lines {
		lines[i] = text.Truncate(l, size, maxW)
	}
	return lines
}

// lockedNoteLineH is the height of one line of the note, as a Label
// spaces its lines.
const lockedNoteLineH = int(lockedNoteSize) + 4
