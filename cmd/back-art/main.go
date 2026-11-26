// back-art draws placeholder art for what colonists wear on the back: capes
// and packs, two sheets per build, fitted to that build's body.
//
//	go run ./cmd/back-art            # writes assets/entities/<build>/Back.png and BackFront.png
//	go run ./cmd/back-art -force     # writes over sheets that are already there
//
// Back.png is drawn behind the body: a cape hangs from the shoulders to the
// ankles and shows around the body, under the arms and between the legs; a
// pack shows beside the shoulders. BackFront.png is drawn over the torso: a
// cape's fold over the shoulders and its clasp, a pack's straps. The columns
// are in the order of backs below, which data/colonist_layers.json's Backs
// table follows.
//
// The shapes come from each build's Body.png (column 0) and Shirt.png: the
// collar row is where the shirts start, the shoulders and legs are the body's
// width at their rows. It is placeholder art, to be replaced by hand-drawn
// sheets; so it will not write over sheets that are there unless -force.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

const cellW, cellH = 32, 48

// rgb is a colour by its parts.
type rgb struct{ r, g, b uint8 }

func (c rgb) nrgba() color.NRGBA { return color.NRGBA{c.r, c.g, c.b, 255} }

// shade lightens (f > 1) or darkens (f < 1) a colour.
func (c rgb) shade(f float64) rgb {
	s := func(v uint8) uint8 { return uint8(min(255, max(0, float64(v)*f))) }
	return rgb{s(c.r), s(c.g), s(c.b)}
}

var (
	outline = rgb{0x26, 0x26, 0x26}
	gold    = rgb{220, 180, 60}
	ermine  = rgb{235, 232, 222}
	leather = rgb{92, 62, 38}
)

// back is one piece: a cape or a pack.
type back struct {
	name string
	cape bool
	main rgb
	trim *rgb // a band at a cape's hem
	fur  *rgb // a cape's collar
	roll *rgb // a pack's bedroll
}

func ptr(c rgb) *rgb { return &c }

// backs are the pieces, in column order. The names are the tags the back
// items in data/blueprints/items/capes.json carry.
var backs = []back{
	{name: "blue cape", cape: true, main: rgb{58, 88, 168}},
	{name: "brown cape", cape: true, main: rgb{118, 80, 46}},
	{name: "fur cape", cape: true, main: rgb{104, 78, 54}, fur: ptr(rgb{186, 166, 134})},
	{name: "green cape", cape: true, main: rgb{58, 118, 62}},
	{name: "grey cape", cape: true, main: rgb{118, 120, 126}},
	{name: "magenta cape", cape: true, main: rgb{168, 52, 138}},
	{name: "plum cape", cape: true, main: rgb{98, 52, 88}},
	{name: "red cape", cape: true, main: rgb{168, 40, 40}},
	{name: "red ceremonial cape", cape: true, main: rgb{176, 30, 36}, trim: ptr(gold)},
	{name: "royal cape", cape: true, main: rgb{88, 42, 140}, trim: ptr(gold), fur: ptr(ermine)},
	{name: "white cape", cape: true, main: rgb{222, 222, 216}},
	{name: "white-and-gold cape", cape: true, main: rgb{228, 226, 218}, trim: ptr(gold)},
	{name: "bedroll pack", main: rgb{112, 104, 72}, roll: ptr(rgb{150, 62, 50})},
	{name: "field pack", main: rgb{120, 110, 72}},
}

// shape is where a build's body is.
type shape struct {
	left, right [cellH]int // the body's extent on each row; right < left on an empty row
	collar      int        // the first row of the shirts
	centre      int        // the middle of the torso
}

func main() {
	force := flag.Bool("force", false, "write over sheets that are already there")
	dir := flag.String("dir", "assets/entities", "the folder of build folders")
	flag.Parse()
	for _, build := range []string{"mid", "slim"} {
		bd := filepath.Join(*dir, build)
		s, err := measure(filepath.Join(bd, "Body.png"), filepath.Join(bd, "Shirt.png"))
		if err != nil {
			log.Fatalf("%s: %v", build, err)
		}
		behind := image.NewNRGBA(image.Rect(0, 0, cellW*len(backs), cellH))
		front := image.NewNRGBA(image.Rect(0, 0, cellW*len(backs), cellH))
		for i, b := range backs {
			c := canvas{behind, i * cellW}
			f := canvas{front, i * cellW}
			if b.cape {
				drawCape(c, f, s, b)
			} else {
				drawPack(c, f, s, b)
			}
		}
		for name, img := range map[string]*image.NRGBA{"Back.png": behind, "BackFront.png": front} {
			path := filepath.Join(bd, name)
			if _, err := os.Stat(path); err == nil && !*force {
				log.Fatalf("%s is already there; pass -force to write over it", path)
			}
			if err := writePNG(path, img); err != nil {
				log.Fatal(err)
			}
			fmt.Println("wrote", path)
		}
	}
	for i, b := range backs {
		fmt.Printf("%2d %s\n", i, b.name)
	}
}

// measure reads where the body is from a body sheet's first column and where
// the collar is from the shirts.
func measure(bodyPath, shirtPath string) (shape, error) {
	var s shape
	body, err := readPNG(bodyPath)
	if err != nil {
		return s, err
	}
	shirts, err := readPNG(shirtPath)
	if err != nil {
		return s, err
	}
	for y := 0; y < cellH; y++ {
		s.left[y], s.right[y] = cellW, -1
		for x := 0; x < cellW; x++ {
			if opaque(body, x, y) {
				s.left[y] = min(s.left[y], x)
				s.right[y] = max(s.right[y], x)
			}
		}
	}
	s.collar = -1
	for y := 0; y < cellH && s.collar < 0; y++ {
		for x := 0; x < shirts.Bounds().Dx(); x++ {
			if opaque(shirts, x, y) {
				s.collar = y
				break
			}
		}
	}
	if s.collar < 0 {
		return s, fmt.Errorf("%s has no shirts", shirtPath)
	}
	sh := s.collar + 3
	s.centre = (s.left[sh] + s.right[sh] + 1) / 2
	return s, nil
}

func opaque(img image.Image, x, y int) bool {
	_, _, _, a := img.At(img.Bounds().Min.X+x, img.Bounds().Min.Y+y).RGBA()
	return a > 0
}

// canvas is one cell of a sheet.
type canvas struct {
	img *image.NRGBA
	x0  int
}

func (c canvas) set(x, y int, col rgb) {
	if x < 0 || y < 0 || x >= cellW || y >= cellH {
		return
	}
	c.img.SetNRGBA(c.x0+x, y, col.nrgba())
}

func lerp(a, b int, t float64) int { return a + int(float64(b-a)*t+0.5) }

// drawCape draws a cape hanging behind from the shoulders to above the
// feet, flaring out past the legs, with its folds; and in front, the cloth
// over each shoulder and the clasp.
func drawCape(behind, front canvas, s shape, b back) {
	top := s.collar + 1
	bottom := cellH - 4 // the row above the feet
	sh := s.collar + 3
	l0, r0 := s.left[sh]-1, s.right[sh]+1
	// The hem flares past the legs, so it shows beside them.
	l1, r1 := max(0, s.left[bottom]-3), min(cellW-1, s.right[bottom]+3)
	light, dark := b.main.shade(1.18), b.main.shade(0.72)
	for y := top; y <= bottom; y++ {
		t := float64(y-top) / float64(bottom-top)
		l, r := lerp(l0, l1, t), lerp(r0, r1, t)
		for x := l; x <= r; x++ {
			col := b.main
			switch {
			case x == l || x == r || y == bottom || y == top:
				col = outline
			case b.trim != nil && y >= bottom-2:
				col = *b.trim
			case b.fur != nil && y <= top+2:
				col = *b.fur
				if (x+y)%3 == 0 {
					col = b.fur.shade(0.82)
				}
			case x == l+1:
				col = light
			case (x-l)%4 == 3 && y > top+3:
				col = dark // a fold
			}
			behind.set(x, y, col)
		}
	}
	// In front: the cape over each shoulder, and the clasp between.
	for _, side := range []int{-1, 1} {
		edge := s.left[sh+1]
		if side > 0 {
			edge = s.right[sh+1]
		}
		for y := s.collar + 1; y <= sh+1; y++ {
			for i := 0; i < 3; i++ {
				x := edge - side*i
				col := b.main
				switch {
				case y == s.collar+1 || i == 0:
					col = outline
				case b.fur != nil:
					col = *b.fur
				case y == sh+1:
					col = dark
				}
				front.set(x, y, col)
			}
		}
	}
	clasp := gold
	if b.trim == nil && b.fur == nil {
		clasp = rgb{170, 170, 176} // a plain cape's clasp is iron
	}
	front.set(s.centre-1, sh, clasp)
	front.set(s.centre, sh, clasp.shade(0.75))
}

// drawPack draws a pack behind the shoulders, showing past them and above
// them beside the neck, a bedroll across the top if it has one; and in
// front, its two straps.
func drawPack(behind, front canvas, s shape, b back) {
	sh := s.collar + 3
	l, r := s.left[sh]-2, s.right[sh]+2
	top, bottom := s.collar-1, s.collar+13
	light, dark := b.main.shade(1.15), b.main.shade(0.75)
	for y := top; y <= bottom; y++ {
		for x := l; x <= r; x++ {
			col := b.main
			switch {
			case x == l || x == r || y == top || y == bottom:
				col = outline
			case y == top+3:
				col = dark // the flap
			case x == l+1:
				col = light
			}
			behind.set(x, y, col)
		}
	}
	if b.roll != nil {
		// A blanket rolled across the top, wider than the shoulders.
		rl, rr := s.left[sh]-4, s.right[sh]+4
		rt, rb := s.collar-3, s.collar+1
		for y := rt; y <= rb; y++ {
			for x := rl; x <= rr; x++ {
				end := x == rl || x == rr
				if end && (y == rt || y == rb) {
					continue // rounded ends
				}
				col := *b.roll
				switch {
				case end || y == rt || y == rb:
					col = outline
				case x == rl+1 || x == rr-1:
					col = b.roll.shade(0.7) // the rolled end
				case y == rt+1:
					col = b.roll.shade(1.2)
				case (x-rl)%5 == 0:
					col = rgb{200, 180, 140} // a stripe
				}
				behind.set(x, y, col)
			}
		}
	}
	// The straps, over the shoulders and down the chest.
	for _, x := range []int{s.centre - 4, s.centre + 3} {
		for y := s.collar + 1; y <= s.collar+12; y++ {
			col := leather
			if y == s.collar+7 {
				col = rgb{196, 176, 96} // a buckle
			}
			front.set(x, y, col)
		}
	}
}

func readPNG(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
