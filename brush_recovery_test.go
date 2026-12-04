package main

import (
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"
)

func brushFixture(t *testing.T, scale int) screenFrame {
	t.Helper()
	f, e := os.Open("testdata/tattoo-controls.png")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	im, e := png.Decode(f)
	if e != nil {
		t.Fatal(e)
	}
	return frameFromImage(im, im.Bounds().Size().Mul(scale).Div(100), image.Pt(-960, 44))
}

func TestManualBrushMarksWithCustomColor(t *testing.T) {
	for _, scale := range []int{55, 100, 140} {
		f := brushFixture(t, scale)
		panel, err := identifyBrush(f)
		if err != nil {
			t.Fatal(err)
		}
		// Recolour the original panel while retaining glyph contrast. Its
		// fields no longer match either automatic background detector.
		for i, c := range f.pixels {
			r, g, b := channels(c)
			luma := uint32((77*r + 150*g + 29*b) / 256)
			f.pixels[i] = (65+luma*2/3)<<16 | (luma/2)<<8 | (90 + luma/2)
		}
		if _, err = identifyBrush(f); err == nil {
			t.Fatal("custom panel fixture unexpectedly matched automatic search")
		}
		left, right, number := rowPoint(panel[0], 0), rowPoint(panel[0], 100), middle(panel[2].value)
		marks, err := measureMarkedBrush(f, left, right, number)
		if err != nil {
			t.Fatal(scale, err)
		}
		layout := inspectEditor(f, f.bounds, false, true, marks)
		if !marks.visible(f) || layout.panel != marks.panel || layout.required(false, true) != nil {
			t.Fatalf("visible manual marks ignored at %d%%", scale)
		}
		if _, err := measureMarkedBrush(f, right, left, number); err == nil {
			t.Fatal("reversed endpoints accepted")
		}
		if _, err := measureMarkedBrush(f, left, right, image.Pt(left.X, number.Y)); err == nil {
			t.Fatal("a point inside the track was accepted as a number")
		}
		value := marks.panel[1].value
		for y := value.Min.Y; y < value.Max.Y; y++ {
			for x := value.Min.X; x < value.Max.X; x++ {
				f.pixels[(y-f.bounds.Min.Y)*f.bounds.Dx()+x-f.bounds.Min.X] = 0x444444
			}
		}
		if marks.visible(f) || inspectEditor(f, f.bounds, false, true, marks).required(false, true) == nil {
			t.Fatal("covered number accepted")
		}
	}
}

type intermittentBrush struct {
	fakeBrush
	blank bool
}

func (b *intermittentBrush) read(r brushRow) ([]uint64, error) {
	if b.blank {
		return nil, errBrushValue
	}
	return b.fakeBrush.read(r)
}

func TestBrushReadoutWaitAndRecovery(t *testing.T) {
	now := time.Unix(10, 0)
	for _, recover := range []bool{false, true} {
		dev := &intermittentBrush{blank: true}
		dev.panel[1].track = image.Rect(10, 20, 100, 30)
		seq := brushSequence{row: 1, phase: 1, live: dev, panel: dev.panel}
		act, err := seq.next(now)
		if err != nil || !act.waiting || seq.phase != 1 {
			t.Fatal("did not wait before pressing", act, err)
		}
		dev.blank = !recover
		act, err = seq.next(now.Add(time.Second))
		if recover {
			if err != nil || act.waiting || act.event.kind != press {
				t.Fatal("did not resume", act, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "SPACING") || err == errBrush {
			t.Fatal("expected a row-specific readout failure", err)
		}
	}
}
func TestNeutralBrushReadouts(t *testing.T) {
	for _, scale := range []int{55, 100, 140} {
		f := brushFixture(t, scale)
		expected, e := identifyBrush(f)
		if e != nil {
			t.Fatal(e)
		}
		for i, c := range f.pixels {
			r, g, b := channels(c)
			v := uint32((299*r + 587*g + 114*b) / 1000)
			f.pixels[i] = v * 0x010101
		}
		panel, e := identifyBrush(f)
		if e != nil {
			t.Fatalf("visible grayscale brush at %d%%: %v", scale, e)
		}
		for i, row := range panel {
			d := middle(row.track).Sub(middle(expected[i].track))
			if absInt(d.X) > 4 || absInt(d.Y) > 3 || fieldSignature(f, row.value) == nil {
				t.Fatal(scale, i, d)
			}
		}
	}
}
