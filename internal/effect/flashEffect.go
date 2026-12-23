package effect

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/view"
	"github.com/mechanical-lich/mlge/resource"
)

// tileFlashTicks is how long each frame of a TileFlash shows.
const tileFlashTicks = 8

// TileFlash is a few frames of a sheet shown once on a tile (a ship's gun
// firing).
type TileFlash struct {
	x, y, z int
	sheet   string
	frames  [][2]int
	tick    int
}

// NewTileFlash shows frames (source x, y on sheet) on tile (x, y, z).
func NewTileFlash(x, y, z int, sheet string, frames ...[2]int) *TileFlash {
	return &TileFlash{x: x, y: y, z: z, sheet: sheet, frames: frames}
}

func (f *TileFlash) Update() {
	f.tick++
	if f.tick >= tileFlashTicks*len(f.frames) {
		GetEffectManager().RemoveEffect(f)
	}
}

func (f *TileFlash) Draw(screen *ebiten.Image, cam view.Camera) {
	i := f.tick / tileFlashTicks
	if f.z != cam.Z || i >= len(f.frames) {
		return
	}
	cfg := config.Global()
	img := resource.GetSubImage(f.sheet, f.frames[i][0], f.frames[i][1], cfg.SpriteSizeW, cfg.SpriteSizeH)
	if img == nil {
		return
	}
	sx, sy := cam.WorldToScreenFloat(float64(f.x), float64(f.y))
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(cam.TileW)/float64(cam.SpriteW), float64(cam.TileH)/float64(cam.SpriteH))
	op.GeoM.Translate(sx, sy)
	screen.DrawImage(img, &op)
}
