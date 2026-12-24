package gui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// A ship's deck from above in flat colours, one square a tile: the guns'
// panel's view of the ship alongside (ship_combat_plan.md, stage 1, piece
// 2a). The game says what each square is; nothing here is art.

// PlanCell is what a square of a deck plan shows.
type PlanCell uint8

const (
	PlanSpace PlanCell = iota
	PlanHull           // the outer wall
	PlanDeck           // inside the hull
	PlanWall           // a wall between rooms, or a door
	PlanAim            // deck the guns are aimed at
	PlanNoAir          // deck with no air
	PlanHit            // where a hit landed
	PlanCrew           // someone of hers
	PlanHole           // a hole in the hull
)

var planColours = map[PlanCell]color.RGBA{
	PlanSpace: {12, 14, 22, 255},
	PlanHull:  {150, 160, 175, 255},
	PlanDeck:  {52, 60, 76, 255},
	PlanWall:  {96, 104, 120, 255},
	PlanAim:   {104, 78, 58, 255},
	PlanNoAir: {36, 62, 110, 255},
	PlanHit:   {220, 150, 50, 255},
	PlanCrew:  {110, 210, 120, 255},
	PlanHole:  {225, 60, 50, 255},
}

// DeckPlan is a deck plan: W by H squares, row by row.
type DeckPlan struct {
	W, H  int
	Cells []PlanCell
}

// planTile is how many pixels a square of a plan takes at most.
const planTile = 8

// Size is the plan's size on a panel with room pixels across.
func (p *DeckPlan) Size(room int) (w, h int) {
	t := planTile
	if p.W > 0 {
		t = max(min(t, room/p.W), 1)
	}
	return p.W * t, p.H * t
}

// Image is the plan at a pixel a square.
func (p *DeckPlan) Image() *ebiten.Image {
	if p.W <= 0 || p.H <= 0 {
		return nil
	}
	px := make([]byte, 0, 4*p.W*p.H)
	for _, c := range p.Cells {
		k := planColours[c]
		px = append(px, k.R, k.G, k.B, k.A)
	}
	im := ebiten.NewImage(p.W, p.H)
	im.WritePixels(px)
	return im
}

// Count is how many squares of the plan are c.
func (p *DeckPlan) Count(c PlanCell) int {
	n := 0
	for _, have := range p.Cells {
		if have == c {
			n++
		}
	}
	return n
}
