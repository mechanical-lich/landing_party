// resample-sheets rescales sprite sheets from one cell size to another with
// nearest-neighbour sampling, so every from-px cell lands exactly on a to-px
// cell. It was used to move the game from 24px to 32px tiles: every 24px cell
// became a 32px cell, with every third source pixel doubled. That unevenness
// was accepted for the placeholder art; new art is drawn at 32px directly.
//
// It rewrites each named sheet in place unless -out names a directory, and it
// does not know whether a sheet has already been scaled, so run it on a sheet
// once, from its 24px original (git history keeps those):
//
//	go run ./cmd/resample-sheets -from 24 -to 32 assets/tilesets/oryx_16bit_scifi_world.png ...
//
// The 24 to 32 move scaled these sheets (all on a 24px grid from the top-left
// corner; any partial cell or padding at the right and bottom scales with them):
//
//	assets/tilesets/world.png
//	assets/tilesets/oryx_16bit_scifi_world.png
//	assets/tilesets/oryx_16bit_scifi_world_extra.png
//	assets/tilesets/oryx_16bit_fantasy_world.png
//	assets/tilesets/autotile_source/{rock,dirt,ice}.png
//	assets/entities/oryx_16bit_scifi_creatures.png
//	assets/entities/oryx_16bit_scifi_creatures_extra.png
//	assets/entities/oryx_16bit_scifi_vehicles.png
//	assets/entities/oryx_16bit_fantasy_creatures.png
//	assets/entities/{colonist,crew}_*.png
//	assets/entities/hive_creatures.png, autonz_creatures.png
//	assets/fx/oryx_16bit_scifi_FX_sm.png
//	assets/interface/cursor_reticle.png, task_reticle.png
//
// and left these alone: assets/items/* and assets/emotes/emotes.png (a 16px
// grid, drawn scaled to the tile), assets/fx/oryx_16bit_scifi_FX_lg.png
// (already 32px cells), assets/fx/oryx_16bit_fantasy_fx.png (a mixed 24px and
// 32px sample sheet), assets/interface/oryx_16bit_scifi_interface.png (no
// grid), and the *_32x48.png sheets (new art). The .aseprite sources were not
// touched.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

func main() {
	from := flag.Int("from", 24, "source cell size in pixels")
	to := flag.Int("to", 32, "target cell size in pixels")
	out := flag.String("out", "", "directory to write into (default: overwrite each sheet)")
	flag.Parse()
	if *from <= 0 || *to <= 0 || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: resample-sheets [-from 24] [-to 32] [-out dir] sheet.png...")
		os.Exit(2)
	}
	failed := false
	for _, path := range flag.Args() {
		dst := path
		if *out != "" {
			dst = filepath.Join(*out, filepath.Base(path))
		}
		w, h, err := resampleFile(path, dst, *from, *to)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			failed = true
			continue
		}
		fmt.Printf("%s -> %s (%dx%d)\n", path, dst, w, h)
	}
	if failed {
		os.Exit(1)
	}
}

func resampleFile(src, dst string, from, to int) (int, int, error) {
	f, err := os.Open(src)
	if err != nil {
		return 0, 0, err
	}
	img, err := png.Decode(f)
	f.Close()
	if err != nil {
		return 0, 0, err
	}
	scaled := Resample(img, from, to)
	o, err := os.Create(dst)
	if err != nil {
		return 0, 0, err
	}
	if err := png.Encode(o, scaled); err != nil {
		o.Close()
		return 0, 0, err
	}
	b := scaled.Bounds()
	return b.Dx(), b.Dy(), o.Close()
}

// Resample scales img by to/from with nearest-neighbour sampling. Target pixel
// x reads source pixel floor(x*from/to), so a cell starting at source pixel
// from*n starts at target pixel to*n and keeps only its own pixels; for 24 to
// 32, every third source pixel is doubled. The result is floor(size*to/from)
// on each side. A paletted image stays paletted with the same palette;
// anything else comes back as *image.NRGBA.
func Resample(img image.Image, from, to int) image.Image {
	b := img.Bounds()
	w, h := b.Dx()*to/from, b.Dy()*to/from
	r := image.Rect(0, 0, w, h)
	src := func(v int) int { return v * from / to }
	if p, ok := img.(*image.Paletted); ok {
		dst := image.NewPaletted(r, p.Palette)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dst.SetColorIndex(x, y, p.ColorIndexAt(b.Min.X+src(x), b.Min.Y+src(y)))
			}
		}
		return dst
	}
	dst := image.NewNRGBA(r)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, color.NRGBAModel.Convert(img.At(b.Min.X+src(x), b.Min.Y+src(y))))
		}
	}
	return dst
}
