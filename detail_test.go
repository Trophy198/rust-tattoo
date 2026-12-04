package main

import (
	"image"
	"image/color"
	"testing"
)

func TestFineInkAndPaper(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 64, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 64; x++ {
			v := uint8(234 + (y+x)%11)
			if x == 16 {
				v = 120
			}
			if x >= 24 && x < 40 {
				v = 155
			}
			if x >= 48 {
				v = 12
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	tone := makeToneMap(img, false)
	p := detailPlan(tone, project(img.Bounds(), orientation{}), img.Bounds(), 160)
	if p.cols != 64 || p.rows != 48 || p.monoPreview != detailInk {
		t.Fatal("not a one-pixel ink plan")
	}
	dots := 0
	for y := 0; y < 48; y++ {
		if !p.mask[y*64+16] || p.mask[y*64+6] || !p.mask[y*64+56] {
			t.Fatal("thin line, paper or solid fill lost", y)
		}
		for x := 28; x < 36; x++ {
			if p.mask[y*64+x] {
				dots++
			}
		}
	}
	if dots == 0 || dots == 48*8 {
		t.Fatal("flat gray lost", dots)
	}
	if chooseBrush(p, 1, detailMode, 255) != (brushProfile{1, 3, 100}) {
		t.Fatal("precision brush profile")
	}
}
