package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func frameFromImage(src image.Image, size, origin image.Point) screenFrame {
	b := src.Bounds()
	f := screenFrame{image.Rectangle{Min: origin, Max: origin.Add(size)}, make([]uint32, size.X*size.Y)}
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			r, g, bl, _ := src.At(b.Min.X+x*b.Dx()/size.X, b.Min.Y+y*b.Dy()/size.Y).RGBA()
			f.pixels[y*size.X+x] = (r>>8)<<16 | (g>>8)<<8 | (bl >> 8)
		}
	}
	return f
}
func TestActualEditorPalette(t *testing.T) {
	f, err := os.Open("testdata/tattoo-palette.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, pct := range []int{45, 65, 100, 150} {
		frame := frameFromImage(src, src.Bounds().Size().Mul(pct).Div(100), image.Pt(-1568, 55))
		g, err := detectGrid(frame)
		if err != nil {
			t.Fatalf("%d%%: %v", pct, err)
		}
		if !g.matches(frame, -1) {
			t.Fatal("original grid rejected")
		}
		for i, c := range g.colors {
			if distanceRGB(c, referenceInks[i]) > 14 {
				t.Fatalf("wrong colour %d at %d%%: %x", i, pct, c)
			}
			if g.selected(frame, i) != (i == 2) {
				t.Fatalf("wrong selection %d at %d%%", i, pct)
			}
		}
		// A panel covering one tile invalidates both selection and layout.
		cell := g.cells[17]
		for y := cell.Min.Y; y < cell.Max.Y; y++ {
			for x := cell.Min.X; x < cell.Max.X; x++ {
				frame.pixels[(y-frame.bounds.Min.Y)*frame.bounds.Dx()+x-frame.bounds.Min.X] = 0
			}
		}
		if g.matches(frame, -1) {
			t.Fatal("covered palette accepted")
		}
		if _, err := detectGrid(frame); err == nil {
			t.Fatal("incomplete palette accepted")
		}
	}
}
func TestColorPlanGroupsSelectedInks(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 6, 2))
	row := []int{-1, 10, 10, 25, 10, -1}
	for y := 0; y < 2; y++ {
		for x, id := range row {
			if id >= 0 {
				r, g, b := channels(referenceInks[id])
				img.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(b), 255})
			}
		}
	}
	p := colorPlan(img, image.Rect(1, 0, 6, 2), image.Rect(-15, 20, -10, 22), 1, referenceInks)
	if len(p.passes) != 2 || p.passes[0].id != 10 || p.passes[1].id != 25 || p.strokeCount() != 6 {
		t.Fatal("bad layers", p.passes)
	}
	for _, layer := range p.passes {
		for _, s := range layer.strokes {
			for x := min(s.from.X, s.to.X); x <= max(s.from.X, s.to.X); x++ {
				if row[x+16] != layer.id {
					t.Fatal("wrong ink at", x)
				}
			}
		}
	}
	pix := overlayPixels(p, 1)
	for i, c := range pix {
		id := row[i%5+1]
		if id < 0 && c != clearPixel || id >= 0 && c != referenceInks[id] {
			t.Fatal("preview mismatch", i, c)
		}
	}
}

type testPalette struct {
	approved, visible bool
	checks            int
}

func (p *testPalette) canPick(image.Point) bool { return p.visible }
func (p *testPalette) check(_ int, selection bool) (bool, error) {
	if selection {
		p.checks++
		return p.approved, nil
	}
	return p.visible, nil
}
func TestInkSelectionBeforeDrawing(t *testing.T) {
	for _, approved := range []bool{true, false} {
		device := &fakeSurface{active: true, visible: true}
		panel := &testPalette{approved: approved, visible: true}
		grid := inkGrid{}
		grid.cells[0] = image.Rect(100, 110, 120, 130)
		grid.cells[1] = image.Rect(130, 110, 150, 130)
		layers := []inkPass{{0, []stroke{{image.Pt(1, 1), image.Pt(2, 1)}}}, {1, []stroke{{image.Pt(4, 3), image.Pt(4, 3)}}}}
		run := drawingRun{target: device, colors: &inkSequence{grid: grid, layers: layers, live: panel}}
		var done bool
		var err error
		for n := 0; n < 100 && !done && err == nil; n++ {
			done, err = run.advance()
		}
		if approved != done || approved == (err != nil) || device.left {
			t.Fatal("unexpected result", approved, done, err)
		}
		var clicks []image.Point
		for _, e := range device.events {
			if e.kind == press {
				clicks = append(clicks, e.at)
			}
		}
		if approved {
			want := []image.Point{middle(grid.cells[0]), image.Pt(1, 1), middle(grid.cells[1]), image.Pt(4, 3)}
			if len(clicks) != len(want) {
				t.Fatal(clicks)
			}
			for i := range want {
				if clicks[i] != want[i] {
					t.Fatal(clicks)
				}
			}
		} else if len(clicks) != 1 || clicks[0] != middle(grid.cells[0]) {
			t.Fatal("painted without confirmation", clicks)
		}
	}
}

// No ink is as light as white or pale skin. They belong with the light grey
// rather than with yellow, which is merely the brightest ink.
func TestPaleColoursAvoidYellow(t *testing.T) {
	var palette [32]lab
	for i, c := range referenceInks {
		palette[i] = toLab(c)
	}
	pick := func(rgb uint32) int { return int(nearestInk(toLab(rgb), &palette)) - 1 }
	for _, pale := range []uint32{0xffffff, 0xf8f8f8, 0xf8e8d8, 0xf8e8d0, 0xf8e0d0, 0xf8f0e0, 0xffd5b5} {
		if got := pick(pale); got != 2 {
			t.Errorf("#%06x matched ink %d, want light grey", pale, got)
		}
	}
	// Genuinely yellow sources keep their ink, and every ink matches itself.
	for _, yellow := range []uint32{0xfff066, 0xffe94a, 0xf2dc3c} {
		if got := pick(yellow); got != 15 {
			t.Errorf("#%06x matched ink %d, want yellow", yellow, got)
		}
	}
	for i, c := range referenceInks {
		if got := pick(c); got != i {
			t.Errorf("ink %d matched %d", i, got)
		}
	}
}
