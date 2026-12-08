package gui

import (
	"testing"

	minui "github.com/mechanical-lich/mlge/ui/minui"
)

// A scrolled page holds still at its end and moves its content by the
// scroll offset once: minui's ScrollPanel already shifts its children, so a
// second shift made the content height shrink as it scrolled and the clamp
// at the end flip each frame (the colonist modal's jitter).
func TestScrollingVBoxHoldsAtTheEnd(t *testing.T) {
	s := newScrollingVBox("page", 0)
	s.SetBounds(minui.Rect{X: 0, Y: 0, Width: 100, Height: 100})
	var rows []*minui.Label
	for i := 0; i < 10; i++ {
		l := minui.NewLabel("row", "row")
		l.SetBounds(minui.Rect{Width: 100, Height: 30})
		s.AddContent(l)
		rows = append(rows, l)
	}
	s.Update() // lays the rows out
	contentH := s.vbox.GetBounds().Height
	end := contentH - 100
	if end <= 0 {
		t.Fatalf("content %d tall does not overflow the 100 high panel", contentH)
	}
	s.ScrollTo(end + 50) // past the end: clamped
	var offsets []int
	for i := 0; i < 4; i++ {
		s.Update()
		offsets = append(offsets, s.ScrollOffsetY())
	}
	for _, o := range offsets {
		if o != end {
			t.Fatalf("offset over four frames %v, want it held at the end %d", offsets, end)
		}
	}
	_, panelY := s.GetAbsolutePosition()
	_, firstY := rows[0].GetAbsolutePosition()
	if firstY != panelY-end {
		t.Errorf("first row at %d, want %d (scrolled once by %d)", firstY, panelY-end, end)
	}
	_, lastY := rows[9].GetAbsolutePosition()
	if bottom := lastY + rows[9].GetBounds().Height; bottom != panelY+100 {
		t.Errorf("last row ends at %d, want the panel's bottom %d", bottom, panelY+100)
	}
}
