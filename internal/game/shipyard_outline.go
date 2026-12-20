package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The yard's outline on the decks over it (getting_a_ship_plan.md, decision
// 23): a hull of several decks is built up the yard's column, so on each
// deck over the yard its rectangle is drawn, where an upper deck may go.

// yardOutline is the outline's colour: the yard's hazard band, faint.
var (
	yardOutline     = color.NRGBA{230, 180, 40, 170}
	yardOutlineFill = color.NRGBA{230, 180, 40, 22}
)

// drawYardColumns outlines each yard whose column the camera's deck is in,
// above the yard's own deck (there its plates show it).
func (s *MainState) drawYardColumns(screen *ebiten.Image) {
	if s.level == nil || len(s.level.Yards) == 0 || s.aboardShip() {
		return
	}
	z := s.camera.Z
	tw, th := float32(s.camera.TileW), float32(s.camera.TileH)
	for _, yd := range s.level.Yards {
		if z <= yd.Z || z > yd.Top(s.level.GetDepth()) {
			continue
		}
		sx, sy := s.camera.WorldToScreenF(yd.X, yd.Y)
		w, h := float32(yd.W)*tw, float32(yd.H)*th
		vector.DrawFilledRect(screen, sx, sy, w, h, yardOutlineFill, false)
		vector.StrokeRect(screen, sx, sy, w, h, 2, yardOutline, false)
	}
}
