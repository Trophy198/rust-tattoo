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
		} else {
			// An unconfirmed swatch is clicked again, and nothing is painted.
			if len(clicks) != swatchAttempts {
				t.Fatal("wrong number of swatch clicks", clicks)
			}
			for _, c := range clicks {
				if c != middle(grid.cells[0]) {
					t.Fatal("painted without confirmation", clicks)
				}
			}
		}
	}
}

// A palette that confirms the ink only after a number of clicks, as when the
// game drops a click.
type deafPalette struct{ ignore, clicks int }

func (p *deafPalette) canPick(image.Point) bool { return true }
func (p *deafPalette) check(_ int, selection bool) (bool, error) {
	if !selection {
		p.clicks++
		return true, nil
	}
	return p.clicks > p.ignore, nil
}

func TestSwatchClickIsHeldAndRepeated(t *testing.T) {
	grid := inkGrid{}
	grid.cells[0] = image.Rect(100, 110, 120, 130)
	swatch := middle(grid.cells[0])
	layers := []inkPass{{0, []stroke{{image.Pt(1, 1), image.Pt(2, 1)}}}}
	for _, hold := range []int{0, 1, 2, 6} {
		for ignore := 0; ignore <= swatchAttempts; ignore++ {
			device := &fakeSurface{active: true, visible: true}
			panel := &deafPalette{ignore: ignore}
			run := drawingRun{target: device, colors: &inkSequence{grid: grid, layers: layers, live: panel, hold: hold}}
			// The tick on which each event was sent.
			var sent []int
			var done bool
			var err error
			for n := 0; n < 400 && !done && err == nil; n++ {
				before := len(device.events)
				done, err = run.advance()
				if len(device.events) != before {
					sent = append(sent, n)
				}
			}
			if ignore >= swatchAttempts {
				if err == nil || done || device.left || panel.clicks != swatchAttempts {
					t.Fatal("kept going without the ink", hold, ignore, done, err, panel.clicks)
				}
				for _, e := range device.events {
					if e.kind == press && e.at != swatch {
						t.Fatal("painted without confirmation", hold, ignore)
					}
				}
				continue
			}
			if err != nil || !done || panel.clicks != ignore+1 {
				t.Fatal("did not recover", hold, ignore, done, err, panel.clicks)
			}
			// Every swatch press waits out the hold before it, between press
			// and release, and before the pointer leaves the swatch.
			gap := max(1, hold)
			presses := 0
			for i, e := range device.events {
				if e.kind != press || e.at != swatch {
					continue
				}
				presses++
				if i == 0 || i+2 >= len(device.events) {
					t.Fatal("incomplete click", hold, ignore)
				}
				arrive, up, leave := device.events[i-1], device.events[i+1], device.events[i+2]
				if arrive.kind != move || arrive.at != swatch || up.kind != release || up.at != swatch || leave.kind != move || leave.at != image.Pt(1, 1) {
					t.Fatal("wrong click sequence", hold, ignore, device.events[i-1:i+3])
				}
				for j := i; j <= i+2; j++ {
					if sent[j]-sent[j-1] != gap {
						t.Fatal("palette step not held", hold, ignore, sent[i-1:i+3])
					}
				}
			}
			if presses != ignore+1 {
				t.Fatal("wrong number of swatch clicks", hold, ignore, presses)
			}
		}
	}
}

// The game reads the pointer once per frame, so a click only counts when one
// frame sees the press and one sees the release while the pointer is still on
// the swatch. Play the palette events to a game running at 30 FPS.
func TestSwatchClickSurvivesSlowFrames(t *testing.T) {
	const frame = 33
	grid := inkGrid{}
	grid.cells[0] = image.Rect(100, 110, 120, 130)
	swatch := middle(grid.cells[0])
	layers := []inkPass{{0, []stroke{{image.Pt(1, 1), image.Pt(2, 1)}}}}
	registers := func(interval, hold, phase int) bool {
		device := &fakeSurface{active: true, visible: true}
		run := drawingRun{target: device, colors: &inkSequence{grid: grid, layers: layers, live: &testPalette{approved: true, visible: true}, hold: hold}}
		type timed struct {
			penEvent
			at int
		}
		var events []timed
		for n := 0; n < 200; n++ {
			before := len(device.events)
			done, err := run.advance()
			if err != nil {
				t.Fatal(err)
			}
			if len(device.events) != before {
				events = append(events, timed{device.events[before], n * interval})
			}
			if done {
				break
			}
		}
		var pos image.Point
		next, pressedOn := 0, false
		for now := phase; next < len(events); now += frame {
			down, up := false, false
			for ; next < len(events) && events[next].at <= now; next++ {
				switch e := events[next]; e.kind {
				case press:
					down = true
				case release:
					up = true
				default:
					pos = e.penEvent.at
				}
			}
			if down {
				pressedOn = pos == swatch
			}
			if up {
				return pressedOn && pos == swatch
			}
		}
		return false
	}
	for _, interval := range []int{8, 12, 16, 20, 32, 48} {
		for phase := 0; phase < frame; phase++ {
			if !registers(interval, eventsWithin(swatchHold, interval, 1), phase) {
				t.Fatal("click lost", interval, phase)
			}
		}
	}
	// The same click sent at the painting interval is lost.
	lost := 0
	for phase := 0; phase < frame; phase++ {
		if !registers(8, 0, phase) {
			lost++
		}
	}
	if lost == 0 {
		t.Fatal("the model no longer shows the fault")
	}
}

// No ink is as light as white or pale skin. White and near-white belong with
// the light grey rather than with yellow, which is merely the brightest ink.
func TestPaleColoursAvoidYellow(t *testing.T) {
	var palette [32]lab
	for i, c := range referenceInks {
		palette[i] = toLab(c)
	}
	pick := func(rgb uint32) int { return int(nearestInk(toLab(rgb), &palette)) - 1 }
	for _, pale := range []uint32{0xffffff, 0xf8f8f8, 0xf8e8d8, 0xf8e8d0, 0xf8e0d0, 0xf8f0e0} {
		if got := pick(pale); got != 2 {
			t.Errorf("#%06x matched ink %d, want light grey", pale, got)
		}
	}
	// Bright skin with a clear hue belongs with the tan, which is darker
	// but related, rather than with grey or with the more vivid yellows.
	for _, skin := range []uint32{0xffd5b5, 0xf5c9a3, 0xfbc59a, 0xf0b98d, 0xffc890} {
		if got := pick(skin); got != 6 {
			t.Errorf("#%06x matched ink %d, want tan", skin, got)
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
