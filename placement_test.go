package main

import (
	"image"
	"image/color"
	"testing"
)

func TestDragToSourceCoordinates(t *testing.T) {
	view := image.Rect(20, 40, 120, 90)
	source := image.Rect(7, 9, 207, 109)
	a, b := image.Pt(30, 50), image.Pt(39, 59)
	want := image.Rect(27, 29, 47, 49)
	for _, points := range [][2]image.Point{{a, b}, {b, a}} {
		if got := sourceSelection(view, source, points[0], points[1]); got != want {
			t.Fatal(got)
		}
	}
	if got := sourceSelection(view, source, view.Min, image.Pt(1000, 900)); got != source {
		t.Fatal(got)
	}
	if got := sourceSelection(view, source, image.Pt(0, 0), b); !got.Empty() {
		t.Fatal(got)
	}
}
func TestCropDrivesPlanAndOverlay(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, y, color.NRGBA{A: 255})
		}
	}
	area := image.Rect(-50, 20, -39, 31)
	for _, tc := range []struct {
		crop image.Rectangle
		ink  bool
	}{{image.Rect(0, 0, 8, 8), true}, {image.Rect(8, 0, 16, 8), false}} {
		p := buildPlan(makeToneMap(selectedImage{img, tc.crop}, false), area, 3, 160, false)
		pixels := overlayPixels(p, 3)
		if (len(p.strokes) > 0) != tc.ink || len(pixels) != 121 {
			t.Fatal(tc)
		}
		for _, pixel := range pixels {
			if (pixel == previewInk) != tc.ink {
				t.Fatal("overlay and crop disagree")
			}
		}
	}
	p := plan{fit: image.Rect(-5, 8, 0, 11), cols: 2, rows: 1, mask: []bool{true, false}}
	for i, pixel := range overlayPixels(p, 3) {
		if (pixel == previewInk) != (i%5 < 3) {
			t.Fatal("partial cell mapping", i)
		}
	}
}
func TestPhotoTones(t *testing.T) {
	for _, tc := range []struct{ value, expected int }{{0, 64}, {128, 32}, {255, 0}} {
		total := 0
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				if inkCell(tc.value, 160, x, y, true) {
					total++
				}
			}
		}
		if total != tc.expected {
			t.Fatal(tc.value, total)
		}
	}
}
