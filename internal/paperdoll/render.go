package paperdoll

import (
	"fmt"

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
	// textures are the frames Texture has put in resource.Textures, by
	// name, taken out again whenever the frames are dropped.
	textures = map[string]bool{}
	// The sheets' pixels, read back from their textures the first time a
	// character is drawn.
	sheetPixels = map[string]*Pixels{}
)

// pixelsOf returns a texture's pixels, or nil if there is no such texture.
func pixelsOf(texture string) *Pixels {
	if texture == "" {
		return nil
	}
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
	dropFrames()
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
// asks for the other walk frame. It returns nil when the manifest, the build's
// sheets or the body is missing. It must be called while the game is running,
// since it reads the sheets back from their textures.
func Image(look Look, second bool) *ebiten.Image {
	key := frameKey{look, second}
	if img, ok := frames[key]; ok {
		return img
	}
	m := Get()
	if m == nil {
		return nil
	}
	names, ok := m.Builds[look.Build]
	if !ok {
		return nil
	}
	sheets := SheetPixels{
		Body: pixelsOf(names.Body), Hair: pixelsOf(names.Hair), Hats: pixelsOf(names.Hats),
		Shirts: pixelsOf(names.Shirts), Pants: pixelsOf(names.Pants), Shoes: pixelsOf(names.Shoes),
		ArmourHead: pixelsOf(names.ArmourHead), ArmourTorso: pixelsOf(names.ArmourTorso),
		ArmourLegs: pixelsOf(names.ArmourLegs), ArmourFeet: pixelsOf(names.ArmourFeet),
		Back: pixelsOf(names.Back), BackFront: pixelsOf(names.BackFront), Weapons: pixelsOf(names.Weapons),
	}
	if sheets.Body == nil {
		return nil
	}
	first := m.Compose(sheets, look)
	if first == nil {
		return nil
	}
	if len(frames) >= maxFrames {
		dropFrames()
	}
	frames[frameKey{look, false}] = toImage(first)
	frames[frameKey{look, true}] = toImage(Bounce(first))
	return frames[key]
}

// dropFrames deallocates every finished frame and takes the ones registered
// as textures back out of resource.Textures.
func dropFrames() {
	for name := range textures {
		delete(resource.Textures, name)
		delete(textures, name)
	}
	for k, img := range frames {
		img.Deallocate()
		delete(frames, k)
	}
}

// Texture puts the look's first walk frame in resource.Textures and returns
// its name, so anything that draws from a named texture (a UI icon) can show
// the character. It returns "" when the look cannot be drawn. The name stays
// valid until the frames are dropped (Reset, or too many looks); call Texture
// again for a fresh one.
func Texture(look Look) string {
	img := Image(look, false)
	if img == nil {
		return ""
	}
	name := fmt.Sprintf("paperdoll %+v", look)
	resource.Textures[name] = img
	textures[name] = true
	return name
}
