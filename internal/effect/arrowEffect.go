package effect

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/view"
	"github.com/mechanical-lich/mlge/resource"
)

type ArrowEffect struct {
	X, Y, Z                   float64
	TargetX, TargetY, TargetZ float64
	Resource                  string
	SX, SY                    int
	op                        ebiten.DrawImageOptions
}

func NewArrowEffect(x, y, z, targetX, targetY, targetZ int, res string, sx, sy int) *ArrowEffect {
	return &ArrowEffect{
		X: float64(x), Y: float64(y), Z: float64(z),
		TargetX: float64(targetX), TargetY: float64(targetY), TargetZ: float64(targetZ),
		Resource: res, SX: sx, SY: sy,
	}
}

func (ae *ArrowEffect) Update() {
	dx := ae.TargetX - ae.X
	dy := ae.TargetY - ae.Y
	dz := ae.TargetZ - ae.Z
	ae.X += dx * 0.1
	ae.Y += dy * 0.1
	ae.Z += dz * 0.1
	if dx*dx+dy*dy+dz*dz < 1 {
		GetEffectManager().RemoveEffect(ae)
	}
}

func (ae *ArrowEffect) Draw(screen *ebiten.Image, cam view.Camera) {
	screenX, screenY := cam.WorldToScreenFloat(ae.X, ae.Y)
	// No weapon names a projectile sprite yet, and GetSubImage returns nil for
	// an unknown texture, so a shot without one draws as a short tracer.
	var img *ebiten.Image
	if ae.Resource != "" {
		cfg := config.Global()
		img = resource.GetSubImage(ae.Resource, ae.SX+ae.getFrame()*cfg.SpriteSizeW, ae.SY, cfg.SpriteSizeW, cfg.SpriteSizeH)
	}
	if img == nil {
		ae.drawTracer(screen, cam, screenX, screenY)
		return
	}
	ae.op.GeoM.Reset()
	ae.op.GeoM.Scale(float64(cam.TileW)/float64(cam.SpriteW), float64(cam.TileH)/float64(cam.SpriteH))
	ae.op.GeoM.Translate(screenX, screenY)
	screen.DrawImage(img, &ae.op)
}

// drawTracer draws the shot as a short line along its flight.
func (ae *ArrowEffect) drawTracer(screen *ebiten.Image, cam view.Camera, screenX, screenY float64) {
	dx, dy := ae.TargetX-ae.X, ae.TargetY-ae.Y
	length := math.Hypot(dx, dy)
	if length == 0 {
		return
	}
	half := float64(cam.TileW) / 2
	cx, cy := screenX+half, screenY+half
	tail := float64(cam.TileW) * 0.35
	vector.StrokeLine(screen,
		float32(cx-dx/length*tail), float32(cy-dy/length*tail),
		float32(cx), float32(cy),
		2, color.RGBA{255, 240, 180, 255}, false)
}

func (ae *ArrowEffect) getFrame() int {
	dx := ae.TargetX - ae.X
	dy := ae.TargetY - ae.Y
	angle := math.Atan2(dy, dx)
	if angle < 0 {
		angle += 2 * math.Pi
	}
	return int((angle/(math.Pi/4))+0.5) % 8
}
