package paperdoll

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/mlge/resource"
)

type frameKey struct {
	look   Look
	second bool
}

// Finished frames, kept because a look is the same every tick. The number of
// looks in play is small; the cap only guards against a runaway.
const maxFrames = 1024

var frames = map[frameKey]*ebiten.Image{}

// Image returns the character drawn from its pieces, one cell in size. second
// asks for the other walk frame. It returns nil when the manifest, the sheet
// or the body is missing.
func Image(look Look, second bool) *ebiten.Image {
	key := frameKey{look, second}
	if img, ok := frames[key]; ok {
		return img
	}
	m := Get()
	sheet := resource.Textures[look.Sheet]
	if m == nil || sheet == nil {
		return nil
	}
	if _, ok := m.Bodies[look.Body]; !ok {
		return nil
	}
	if len(frames) >= maxFrames {
		for k, img := range frames {
			img.Deallocate()
			delete(frames, k)
		}
	}
	first, ok := frames[frameKey{look, false}]
	if !ok {
		first = m.compose(sheet, look)
		frames[frameKey{look, false}] = first
	}
	if !second {
		return first
	}
	img := bounce(first, m.CellSize)
	frames[key] = img
	return img
}

// compose stacks the pieces: back, legs, feet, torso, head, then the weapon
// with the sleeves that hold it.
func (m *Manifest) compose(sheet *ebiten.Image, look Look) *ebiten.Image {
	size := m.CellSize
	dst := ebiten.NewImage(size, size)
	put := func(col, row, dx int, blend ebiten.Blend) {
		r := image.Rect(col*size, row*size, (col+1)*size, (row+1)*size)
		if !r.In(sheet.Bounds()) {
			return
		}
		op := &ebiten.DrawImageOptions{Blend: blend}
		op.GeoM.Translate(float64(dx), 0)
		dst.DrawImage(sheet.SubImage(r).(*ebiten.Image), op)
	}
	over := ebiten.BlendSourceOver

	body := m.Bodies[look.Body]
	// piece draws a set's piece, or the body's when nothing is worn there.
	piece := func(set string, setCol, bodyOffset, dx int) {
		if s, ok := m.Sets[set]; ok {
			put(setCol, s.Row, dx, over)
			return
		}
		put(body.Col+bodyOffset, body.Row, dx, over)
	}

	neckX := body.ChinX
	torso, wearsTorso := m.Sets[look.Torso]
	if wearsTorso {
		neckX = torso.ChinX
		put(m.Columns.Back, torso.Row, 0, over)
	}
	piece(look.Legs, m.Columns.Legs, 2, 0)
	piece(look.Feet, m.Columns.Feet, 3, 0)
	piece(look.Torso, m.Columns.Torso, 1, 0)

	headX := body.ChinX
	if s, ok := m.Sets[look.Head]; ok {
		headX = s.ChinX
	}
	piece(look.Head, m.Columns.Head, 0, neckX-headX)

	if w, ok := m.Weapons[look.Weapon]; ok {
		if wearsTorso && torso.Sleeves {
			col := m.Columns.FirstWeapon + w*m.Columns.PerWeapon
			// A heavy weapon changes the pose: clear the body it replaces.
			put(col+1, torso.Row, 0, ebiten.BlendDestinationOut)
			put(col, torso.Row, 0, over)
		}
		put(w, m.WeaponRow, 0, over)
	}
	return dst
}

// bounce makes the second walk frame: everything above the feet drops a pixel.
func bounce(first *ebiten.Image, size int) *ebiten.Image {
	dst := ebiten.NewImage(size, size)
	const feet = 2 // rows that stay planted
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, 1)
	dst.DrawImage(first.SubImage(image.Rect(0, 0, size, size-feet-1)).(*ebiten.Image), op)
	op = &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, float64(size-feet))
	dst.DrawImage(first.SubImage(image.Rect(0, size-feet, size, size)).(*ebiten.Image), op)
	return dst
}
