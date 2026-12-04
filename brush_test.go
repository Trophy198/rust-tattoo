package main

import (
	"image"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestActualBrushPanel(t *testing.T) {
	f, e := os.Open("testdata/tattoo-controls.png")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	im, e := png.Decode(f)
	if e != nil {
		t.Fatal(e)
	}
	for _, pct := range []int{55, 75, 100, 140} {
		frame := frameFromImage(im, im.Bounds().Size().Mul(pct).Div(100), image.Pt(-960, 44))
		_, e = detectGrid(frame)
		if e != nil {
			t.Fatal(pct, e)
		}
		// Remove everything below the brush block, including the whole palette.
		cut := frame.bounds.Min.Y + 310*pct/100
		frame.bounds.Max.Y = cut
		frame.pixels = frame.pixels[:frame.bounds.Dx()*frame.bounds.Dy()]
		if _, e := detectGrid(frame); e == nil {
			t.Fatal("test still contains a palette")
		}
		panel, e := identifyBrush(frame)
		if e != nil {
			t.Fatal(pct, e)
		}
		for i, row := range panel {
			pt := middle(row.track).Sub(frame.bounds.Min).Mul(100).Div(pct)
			ref := []int{173, 225, 277}[i]
			if absInt(pt.X-330) > 4 || absInt(pt.Y-ref) > 4 {
				t.Fatalf("wrong slider %d at %d%%: %v", i, pct, pt)
			}
			if !rowPoint(row, 0).In(row.track) || !rowPoint(row, 100).In(row.track) {
				t.Fatal("endpoints")
			}
		}
		for y := panel[1].value.Min.Y; y < panel[1].value.Max.Y; y++ {
			for x := panel[1].value.Min.X; x < panel[1].value.Max.X; x++ {
				frame.pixels[(y-frame.bounds.Min.Y)*frame.bounds.Dx()+x-frame.bounds.Min.X] = 0x494f38
			}
		}
		if _, e := identifyBrush(frame); e == nil {
			t.Fatal("covered readout accepted")
		}
	}
}

type fakeBrush struct {
	panel        brushPanel
	current      [3]int
	unresponsive bool
}

func (f *fakeBrush) canAdjust(image.Point) bool { return true }
func (f *fakeBrush) read(row brushRow) ([]uint64, error) {
	for i, r := range f.panel {
		if r == row {
			return []uint64{uint64(0xff) << uint(f.current[i])}, nil
		}
	}
	return nil, errBrush
}
func TestBrushSequenceRequiresFeedback(t *testing.T) {
	for _, stuck := range []bool{false, true} {
		dev := &fakeBrush{unresponsive: stuck}
		for i := range dev.panel {
			dev.panel[i] = brushRow{track: image.Rect(0, i*30, 100, i*30+10)}
		}
		seq := brushSequence{panel: dev.panel, profile: brushProfile{4, 10, 100}, live: dev}
		done := false
		var e error
		now := time.Unix(2, 0)
		for n := 0; n < 200 && !done && e == nil; n++ {
			now = now.Add(time.Second)
			var act nextInput
			act, e = seq.next(now)
			done = act.done
			if !act.waiting && !act.done && e == nil && act.event.kind == release && !stuck {
				v := act.event.at.X/5 + 1
				dev.current[seq.row] = v
			}
		}
		if done == stuck || (e != nil) != stuck {
			t.Fatal(stuck, done, e)
		}
	}
}
