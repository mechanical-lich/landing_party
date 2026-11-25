package paperdoll

import (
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

var (
	frames = map[frameKey]*ebiten.Image{}
	// The sheets' pixels, read back from their textures the first time a
	// character is drawn.
	sheetPixels = map[string]*Pixels{}
)

// pixelsOf returns a texture's pixels, or nil if there is no such texture.
func pixelsOf(texture string) *Pixels {
	if p, ok := sheetPixels[texture]; ok {
		return p
	}
	tex := resource.Textures[texture]
	if tex == nil {
		return nil
	}
	b := tex.Bounds()
	p := NewPixels(b.Dx(), b.Dy())
	tex.ReadPixels(p.Pix)
	sheetPixels[texture] = p
	return p
}

// Reset forgets every finished frame and the sheets' pixels, so the next
// Image is drawn afresh from the textures and the manifest as they are now.
// Call it after replacing a sheet's texture or the manifest.
func Reset() {
	for k, img := range frames {
		img.Deallocate()
		delete(frames, k)
	}
	for k := range sheetPixels {
		delete(sheetPixels, k)
	}
}

func toImage(p *Pixels) *ebiten.Image {
	img := ebiten.NewImage(p.W, p.H)
	img.WritePixels(p.Pix)
	return img
}

// Image returns the character drawn from its pieces, one cell in size. second
// asks for the other walk frame. It returns nil when the manifest, a sheet or
// the body is missing. It must be called while the game is running, since it
// reads the sheets back from their textures.
func Image(look Look, second bool) *ebiten.Image {
	key := frameKey{look, second}
	if img, ok := frames[key]; ok {
		return img
	}
	m := Get()
	if m == nil {
		return nil
	}
	sheets := SheetPixels{
		Bodies: pixelsOf(m.Sheets.Bodies), Heads: pixelsOf(m.Sheets.Heads),
		Outfits: pixelsOf(m.Sheets.Outfits), Arms: pixelsOf(m.Sheets.Arms), Items: pixelsOf(m.Sheets.Items),
	}
	if sheets.Bodies == nil || sheets.Heads == nil || sheets.Outfits == nil || sheets.Arms == nil || sheets.Items == nil {
		return nil
	}
	first := m.Compose(sheets, look)
	if first == nil {
		return nil
	}
	if len(frames) >= maxFrames {
		for k, img := range frames {
			img.Deallocate()
			delete(frames, k)
		}
	}
	frames[frameKey{look, false}] = toImage(first)
	frames[frameKey{look, true}] = toImage(Bounce(first))
	return frames[key]
}
