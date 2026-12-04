package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestBottomRowRemainsEditableAndDrawable(t *testing.T) {
	src := image.NewUniform(color.Black)
	source := image.Rect(0, 0, 20, 10)
	for _, window := range []image.Rectangle{image.Rect(0, 0, 1900, 1080), image.Rect(-1450, -90, 210, 900)} {
		for _, grid := range []image.Rectangle{{}, image.Rect(window.Max.X-320, window.Min.Y+290, window.Max.X-12, window.Min.Y+680)} {
			layout := editorLayout{grid: inkGrid{bounds: grid}}
			viewport := layout.modelArea(window, window)
			if viewport.Max.Y != window.Max.Y {
				t.Fatal("bottom clipped", viewport)
			}
			bottom := image.Rect(viewport.Min.X+15, window.Max.Y-12, viewport.Min.X+45, window.Max.Y)
			btn := image.Rect(bottom.Min.X+10, bottom.Min.Y+2, bottom.Min.X+16, window.Max.Y)
			proj := project(bottom, orientation{})
			for _, p := range []plan{buildPlanAt(makeToneMap(selectedImage{src, source}, false), proj, viewport, 1, 160, false, btn), colorPlanAt(src, source, proj, viewport, 1, referenceInks, btn)} {
				if !p.mask[(p.rows-1)*p.cols] || p.mask[(p.rows-1)*p.cols+12] {
					t.Fatal("bottom mask", bottom)
				}
				layers := append([]inkPass{{strokes: p.strokes}}, p.passes...)
				for _, l := range layers {
					for _, s := range l.strokes {
						r := image.Rect(min(s.from.X, s.to.X), s.from.Y, max(s.from.X, s.to.X)+1, s.to.Y+1)
						if r.Overlaps(btn) {
							t.Fatal("stroke crosses button", s)
						}
					}
				}
			}
		}
	}
}
func TestIndependentPanelsAndDarkerPalette(t *testing.T) {
	f, e := os.Open("testdata/tattoo-controls.png")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	im, e := png.Decode(f)
	if e != nil {
		t.Fatal(e)
	}
	frame := frameFromImage(im, im.Bounds().Size(), image.Pt(100, 40))
	for _, mode := range []struct{ color, brush bool }{{true, true}, {true, false}, {false, true}, {false, false}} {
		layout := inspectEditor(frame, frame.bounds, mode.color, mode.brush, nil)
		if e = layout.required(mode.color, mode.brush); e != nil {
			t.Fatal(mode, e)
		}
		if layout.grid.bounds.Empty() == mode.color || layout.panel[0].track.Empty() == mode.brush {
			t.Fatal(mode)
		}
	}
	for i, v := range frame.pixels {
		frame.pixels[i] = shade(v, 63, 100)
	}
	if _, e := identifyBrush(frame); e != nil {
		t.Fatal("dim brush", e)
	}
	grid, e := detectGrid(frame)
	if e != nil || !grid.selected(frame, 2) {
		t.Fatal("dimmer palette", e)
	}
	if (editorLayout{}).required(false, false) != nil || (editorLayout{}).required(true, false) != errGrid || (editorLayout{}).required(false, true) != errBrush {
		t.Fatal("wrong panel diagnostic")
	}
}
