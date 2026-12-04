package main

import (
	"image"
	"image/png"
	"os"
	"testing"
)

func TestPartialBrushSliders(t *testing.T) {
	f, e := os.Open("testdata/brush-partial.png")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	im, e := png.Decode(f)
	if e != nil {
		t.Fatal(e)
	}
	for _, scale := range []int{55, 75, 100, 140} {
		frame := frameFromImage(im, im.Bounds().Size().Mul(scale).Div(100), image.Pt(-320, 64))
		for _, gray := range []bool{false, true} {
			if gray {
				for i, v := range frame.pixels {
					r, g, b := channels(v)
					frame.pixels[i] = uint32((r*299+g*587+b*114)/1000) * 0x010101
				}
			}
			panel, e := identifyBrush(frame)
			if e != nil {
				t.Errorf("partial sliders %d%%: %v", scale, e)
				continue
			}
			for i, row := range panel {
				a := row.track.Sub(frame.bounds.Min)
				if absInt(a.Min.X*100/scale-192) > 5 || absInt(a.Max.X*100/scale-427) > 5 || absInt(middle(a).Y*100/scale-(186+i*52)) > 5 {
					t.Errorf("wrong track at %d%%: %v", scale, a)
				}
			}
		}
	}
}
