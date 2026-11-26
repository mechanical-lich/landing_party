package paperdoll

// Composing a character is done on plain pixels, so it can be tested without
// a screen.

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

// SheetPixels are the pixels of one build's sheets, as Sheets names them. A
// nil sheet draws nothing.
type SheetPixels struct {
	Body, Hair, Hats, Shirts, Pants, Shoes          *Pixels
	ArmourHead, ArmourTorso, ArmourLegs, ArmourFeet *Pixels
	Back, BackFront                                 *Pixels
	Weapons                                         *Pixels
}

// Compose draws the look on its build's sheets: what is on the back behind
// everything, then the body, then shoes, pants and shirt, then the hair and
// hat, then armour from the feet up with the front of the back piece (a
// clasp, straps) over the torso and under the helmet, and the weapon last,
// in the hands. Head armour hides the hair and hat, and a hat that covers the
// head hides the hair.
// It returns nil when the body is not in the manifest.
func (m *Manifest) Compose(sheets SheetPixels, look Look) *Pixels {
	bodyCol, ok := m.Bodies[look.Body]
	if !ok {
		return nil
	}
	dst := NewPixels(m.CellW, m.CellH)
	draw := func(sheet *Pixels, col int, found bool) {
		if found && sheet != nil {
			m.over(dst, sheet, col)
		}
	}
	lookup := func(table map[string]int, name string) (int, bool) {
		if name == "" {
			return 0, false
		}
		col, found := table[name]
		return col, found
	}

	back, backed := lookup(m.Backs, look.Back)
	draw(sheets.Back, back, backed)
	draw(sheets.Body, bodyCol, true)
	col, found := lookup(m.Shoes, look.Shoes)
	draw(sheets.Shoes, col, found)
	col, found = lookup(m.Pants, look.Pants)
	draw(sheets.Pants, col, found)
	col, found = lookup(m.Shirts, look.Shirt)
	draw(sheets.Shirts, col, found)

	helmet, helmeted := lookup(m.Armour, look.Head)
	hat, hatted := m.Hats[look.Hat]
	hatted = hatted && look.Hat != "" && !helmeted
	if !helmeted && !(hatted && hat.HidesHair) {
		col, found = lookup(m.Hair, look.Hair)
		draw(sheets.Hair, col, found)
	}
	draw(sheets.Hats, hat.Col, hatted)

	col, found = lookup(m.Armour, look.Feet)
	draw(sheets.ArmourFeet, col, found)
	col, found = lookup(m.Armour, look.Legs)
	draw(sheets.ArmourLegs, col, found)
	col, found = lookup(m.Armour, look.Torso)
	draw(sheets.ArmourTorso, col, found)
	draw(sheets.BackFront, back, backed)
	draw(sheets.ArmourHead, helmet, helmeted)

	col, found = lookup(m.Weapons, look.Weapon)
	draw(sheets.Weapons, col, found)
	return dst
}

// over draws column col of a one-row sheet onto dst, blending each pixel by
// its alpha.
func (m *Manifest) over(dst, sheet *Pixels, col int) {
	ox := col * m.CellW
	for y := 0; y < m.CellH; y++ {
		for x := 0; x < m.CellW; x++ {
			s := sheet.At(ox+x, y)
			switch s[3] {
			case 0:
			case 255:
				dst.set(x, y, s)
			default:
				dst.set(x, y, blend(dst.At(x, y), s))
			}
		}
	}
}

// blend is s over d, in straight alpha.
func blend(d, s [4]byte) [4]byte {
	sa, da := int(s[3]), int(d[3])
	oa := sa + da*(255-sa)/255
	if oa == 0 {
		return [4]byte{}
	}
	var out [4]byte
	for i := 0; i < 3; i++ {
		out[i] = byte((int(s[i])*sa + int(d[i])*da*(255-sa)/255) / oa)
	}
	out[3] = byte(oa)
	return out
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
