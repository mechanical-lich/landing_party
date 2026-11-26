package main

import (
	"image"
	"image/color"
	"testing"
)

// Each 24px cell must land exactly on a 32px cell: a sheet of solid cells
// keeps every cell's colour inside its own 32px square.
func TestUpKeepsCells(t *testing.T) {
	const cols, rows = 3, 2
	src := image.NewNRGBA(image.Rect(0, 0, cols*24, rows*24))
	cellColour := func(c, r int) color.NRGBA {
		return color.NRGBA{uint8(40 * c), uint8(90 * r), 7, 255}
	}
	for y := 0; y < rows*24; y++ {
		for x := 0; x < cols*24; x++ {
			src.SetNRGBA(x, y, cellColour(x/24, y/24))
		}
	}
	got := Resample(src, 24, 32).(*image.NRGBA)
	if b := got.Bounds(); b.Dx() != cols*32 || b.Dy() != rows*32 {
		t.Fatalf("size %v, want %dx%d", b, cols*32, rows*32)
	}
	for y := 0; y < rows*32; y++ {
		for x := 0; x < cols*32; x++ {
			if c := got.NRGBAAt(x, y); c != cellColour(x/32, y/32) {
				t.Fatalf("pixel (%d,%d) = %v, want cell (%d,%d)'s colour", x, y, c, x/32, y/32)
			}
		}
	}
}

// A paletted sheet stays paletted, on the same palette.
func TestUpKeepsPalette(t *testing.T) {
	pal := color.Palette{color.NRGBA{}, color.NRGBA{255, 0, 255, 255}}
	src := image.NewPaletted(image.Rect(0, 0, 24, 24), pal)
	src.SetColorIndex(23, 23, 1)
	got, ok := Resample(src, 24, 32).(*image.Paletted)
	if !ok {
		t.Fatal("a paletted sheet came back unpaletted")
	}
	if got.ColorIndexAt(31, 31) != 1 || got.ColorIndexAt(30, 30) != 0 {
		t.Error("the last pixel did not land on the last pixel only")
	}
}
