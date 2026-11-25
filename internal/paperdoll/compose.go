package paperdoll

// Composing a character is done on plain pixels, so it can recolour skin and
// read a face window, and so it can be tested without a screen.

// Pixels is an image as straight RGBA bytes, row by row.
type Pixels struct {
	W, H int
	Pix  []byte
}

// NewPixels returns a clear image.
func NewPixels(w, h int) *Pixels { return &Pixels{W: w, H: h, Pix: make([]byte, w*h*4)} }

// At returns the pixel at x, y, clear outside the image.
func (p *Pixels) At(x, y int) [4]byte {
	if p == nil || x < 0 || y < 0 || x >= p.W || y >= p.H {
		return [4]byte{}
	}
	i := (y*p.W + x) * 4
	return [4]byte{p.Pix[i], p.Pix[i+1], p.Pix[i+2], p.Pix[i+3]}
}

func (p *Pixels) set(x, y int, c [4]byte) {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return
	}
	copy(p.Pix[(y*p.W+x)*4:], c[:])
}

// The human skin ramp, lightest first. Outfits and arms are drawn in it.
var humanSkin = [3][3]uint8{{0xff, 0xd1, 0xa6}, {0xfc, 0x98, 0x38}, {0xb8, 0x6e, 0x28}}

// SheetPixels are the pixels of the five layer sheets.
type SheetPixels struct{ Bodies, Heads, Outfits, Arms, Items *Pixels }

// cell is one cell of a sheet.
type cell struct {
	sheet    *Pixels
	col, row int
}

type composer struct {
	m    *Manifest
	size int
	dst  *Pixels
	skin [3][3]uint8
}

func (c *composer) pixel(src cell, x, y int) [4]byte {
	return src.sheet.At(src.col*c.size+x, src.row*c.size+y)
}

func is(p [4]byte, rgb [3]uint8) bool { return p[0] == rgb[0] && p[1] == rgb[1] && p[2] == rgb[2] }

// toSkin recolours a pixel of the human skin ramp to the body's skin.
func (c *composer) toSkin(p [4]byte) [4]byte {
	if c.skin == humanSkin {
		return p
	}
	for i, h := range humanSkin {
		if is(p, h) {
			return [4]byte{c.skin[i][0], c.skin[i][1], c.skin[i][2], p[3]}
		}
	}
	return p
}

// over draws a cell onto the character. recolour turns its human skin into
// the body's.
func (c *composer) over(src cell, recolour bool) {
	for y := 0; y < c.size; y++ {
		for x := 0; x < c.size; x++ {
			p := c.pixel(src, x, y)
			if p[3] == 0 {
				continue
			}
			if recolour {
				p = c.toSkin(p)
			}
			c.dst.set(x, y, p)
		}
	}
}

// How bright a gloved hand is painted for each shade of the skin ramp,
// lightest first, out of 255.
var gloveShade = [3]int{255, 255, 190}

// arm draws an arm cell. Arms hold no colour of their own: their cloth is
// drawn in shades of pure red, and each is painted as the sleeve colour at
// that brightness. The hands are drawn bare: they take the body's skin, or
// the sleeve colour when gloved.
func (c *composer) arm(src cell, sleeve [3]uint8, gloved bool) {
	paint := func(p [4]byte, shade int) [4]byte {
		for i := 0; i < 3; i++ {
			p[i] = byte(shade * int(sleeve[i]) / 255)
		}
		return p
	}
	// hand reports which shade of the skin ramp a pixel is.
	hand := func(p [4]byte) (int, bool) {
		for i, h := range humanSkin {
			if is(p, h) {
				return i, true
			}
		}
		return 0, false
	}
	for y := 0; y < c.size; y++ {
		for x := 0; x < c.size; x++ {
			p := c.pixel(src, x, y)
			switch {
			case p[3] == 0:
				continue
			case p[0] > 0 && p[1] == 0 && p[2] == 0:
				p = paint(p, int(p[0]))
			default:
				if i, ok := hand(p); ok && gloved {
					p = paint(p, gloveShade[i])
				} else {
					p = c.toSkin(p)
				}
			}
			c.dst.set(x, y, p)
		}
	}
}

// headgear draws a head piece. Where it is painted in the window colour the
// wearer's own face shows instead, and any window pixel the wearer's head
// does not reach is filled with its skin. scalp recolours the piece's bare
// skin.
func (c *composer) headgear(piece, own cell, scalp bool) {
	for y := 0; y < c.size; y++ {
		for x := 0; x < c.size; x++ {
			p := c.pixel(piece, x, y)
			switch {
			case p[3] == 0:
				continue
			case is(p, c.m.Window):
				p = c.pixel(own, x, y)
				if p[3] == 0 {
					p = [4]byte{c.skin[1][0], c.skin[1][1], c.skin[1][2], 255}
				}
			case scalp:
				p = c.toSkin(p)
			}
			c.dst.set(x, y, p)
		}
	}
}

// Compose stacks the pieces of a look: back, back arm, feet, legs, torso,
// head, weapon, front arm. What is worn on the back has a front, its clasp,
// drawn over the torso; a hooded cloak adds its own cape and clasp the same
// way. It returns nil when the body is unknown.
//
// A worn torso has no front arm of its own. With empty hands the outfit's
// resting arm is drawn; holding a weapon, the arms for that weapon's grip
// are, painted in the outfit's sleeve colour.
//
// A worn head piece has a window, painted in the manifest's Window colour,
// where its own face was drawn, and the body's face shows through it, so an
// open helmet or a hood keeps the wearer's face. A crown or tiara is an
// ornament: it is drawn over the body's whole head, hair included.
func (m *Manifest) Compose(sheets SheetPixels, look Look) *Pixels {
	body, ok := m.Bodies[look.Body]
	if !ok {
		return nil
	}
	size := m.CellSize
	c := &composer{m: m, size: size, dst: NewPixels(size, size), skin: body.Skin}
	if c.skin == ([3][3]uint8{}) {
		c.skin = humanSkin
	}
	bodyCell := func(col int) cell { return cell{sheets.Bodies, col, body.Row} }
	outfitCell := func(col, row int) cell { return cell{sheets.Outfits, col, row} }
	bc, oc := m.BodyColumns, m.OutfitColumns

	torso, wearsTorso := m.Torsos[look.Torso]
	weapon, armed := m.Weapons[look.Weapon]
	armed = armed && weapon.Grip >= 0 && weapon.Grip < len(m.Grips)

	// The arms a weapon is held with, painted in the torso's sleeve colour,
	// or in skin on a bare torso.
	sleeve, gloved := c.skin[1], false
	if wearsTorso {
		sleeve, gloved = torso.Sleeve, torso.Gloved
	}
	gripArm := func(front int) {
		c.arm(cell{sheets.Arms, 2*weapon.Grip + front, 0}, sleeve, gloved)
	}

	back, wearsBack := m.Backs[look.Back]
	if wearsBack {
		c.over(outfitCell(oc.Back, back.Row), false)
	}
	// A hooded cloak brings its own cape, and a clasp over the torso.
	head, wearsHead := m.Heads[look.Head]
	if wearsHead && head.Cape != nil {
		c.over(cell{sheets.Heads, head.Cape.Col, head.Cape.Row}, false)
	}
	if armed {
		gripArm(0)
	}
	// worn draws a worn piece, or the body's when nothing is worn there.
	worn := func(row int, wears bool, col, bodyCol int) {
		if wears {
			c.over(outfitCell(col, row), true)
			return
		}
		c.over(bodyCell(bodyCol), false)
	}
	// Feet go under legs: a robe or dress hangs over the shoes, with a gap
	// in its hem where they show.
	feet, wearsFeet := m.Feet[look.Feet]
	legs, wearsLegs := m.Legs[look.Legs]
	if wearsFeet || !(wearsLegs && legs.HidesFeet) {
		worn(feet.Row, wearsFeet, oc.Feet, bc.Feet)
	}
	worn(legs.Row, wearsLegs, oc.Legs, bc.Legs)
	worn(torso.Row, wearsTorso, oc.Torso, bc.Torso)

	// The front of what is on the back: a cape's band across the chest.
	if wearsBack {
		c.over(outfitCell(oc.Clasp, back.Row), false)
	}
	if wearsHead && head.Clasp != nil {
		c.over(cell{sheets.Heads, head.Clasp.Col, head.Clasp.Row}, false)
	}

	ownHead := bodyCell(bc.Head)
	switch {
	case !wearsHead:
		c.over(ownHead, false)
	case head.Ornament:
		c.over(ownHead, false)
		c.over(cell{sheets.Heads, head.Col, head.Row}, false)
	default:
		c.headgear(cell{sheets.Heads, head.Col, head.Row}, ownHead, head.Scalp)
	}

	switch {
	case armed:
		c.over(cell{sheets.Items, weapon.Col, 0}, false)
		gripArm(1)
	case wearsTorso:
		c.over(outfitCell(oc.Arm, torso.Arm), true)
	}
	return c.dst
}

// Bounce makes the second walk frame: everything above the feet drops a
// pixel.
func Bounce(first *Pixels) *Pixels {
	const planted = 2 // rows that stay put
	out := NewPixels(first.W, first.H)
	for y := 0; y < first.H; y++ {
		from := y - 1
		if y >= first.H-planted {
			from = y
		}
		for x := 0; x < first.W; x++ {
			out.set(x, y, first.At(x, from))
		}
	}
	return out
}
