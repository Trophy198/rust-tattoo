package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAlphaThresholdAndInversion(t *testing.T) {
	img := image.NewNRGBA(image.Rect(3, 5, 8, 6))
	for i, c := range []color.NRGBA{{A: 0}, {A: 255}, {255, 255, 255, 255}, {A: 30}, {255, 255, 255, 30}} {
		img.SetNRGBA(3+i, 5, c)
	}
	for _, tc := range []struct {
		invert bool
		mask   []bool
	}{
		{false, []bool{false, true, false, false, false}},
		{true, []bool{false, false, true, false, false}},
	} {
		p := buildPlan(makeToneMap(img, tc.invert), image.Rect(-10, 20, -5, 21), 1, 160, false)
		if !reflect.DeepEqual(p.mask, tc.mask) {
			t.Fatalf("invert=%t: %v", tc.invert, p.mask)
		}
	}
}

func TestDecodingSupportedFilesAndRejectingInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		suffix string
		encode func(*bytes.Buffer) error
	}{
		{"png", func(b *bytes.Buffer) error { return png.Encode(b, exampleDesign()) }},
		{"jpg", func(b *bytes.Buffer) error { return jpeg.Encode(b, exampleDesign(), nil) }},
	} {
		var b bytes.Buffer
		if err := tc.encode(&b); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "번개."+tc.suffix)
		if err := os.WriteFile(path, b.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		img, err := loadDesign(path)
		if err != nil || img.Bounds().Size() != image.Pt(80, 80) {
			t.Fatal(path, err)
		}
	}
	path := filepath.Join(t.TempDir(), "broken.png")
	if err := os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadDesign(path); err == nil {
		t.Fatal("invalid image accepted")
	}
}

func TestDownsampleUsesAverage(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{A: 255})
	p := buildPlan(makeToneMap(img, false), image.Rect(0, 0, 1, 1), 1, 160, false)
	if p.mask[0] {
		t.Fatal("one dark pixel should not fill a mostly transparent cell")
	}
	p = buildPlan(makeToneMap(img, false), image.Rect(0, 0, 1, 1), 1, 200, false)
	if !p.mask[0] {
		t.Fatal("threshold not applied to mean")
	}
}
func TestCenteredFitOnNegativeMonitor(t *testing.T) {
	area := image.Rect(-420, 20, -220, 220)
	got := fitImage(90, 45, area)
	want := image.Rect(-420, 70, -220, 170)
	if got != want {
		t.Fatal(got)
	}
	for _, size := range []image.Point{{1, 1000}, {1000, 1}, {49, 83}} {
		r := fitImage(size.X, size.Y, area)
		if r.Empty() || !r.In(area) {
			t.Fatal(r)
		}
	}
}
func TestPlannedPenPreservesMask(t *testing.T) {
	rng := rand.New(rand.NewSource(17))
	for trial := 0; trial < 150; trial++ {
		w, h := 1+rng.Intn(40), 1+rng.Intn(40)
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if rng.Intn(3) != 0 {
					img.SetNRGBA(x, y, color.NRGBA{A: 255})
				}
			}
		}
		area := image.Rect(-77, -32, -77+w, -32+h)
		p := buildPlan(makeToneMap(img, false), area, 1, 160, false)
		path := penPath{strokes: p.strokes}
		seen := make([]bool, w*h)
		count := 0
		var last image.Point
		down := false
		for {
			e, ok := path.next()
			if !ok {
				break
			}
			count++
			if !e.at.In(area) {
				t.Fatal("out of bounds", e)
			}
			switch e.kind {
			case move:
				if down {
					if e.at.Y != last.Y || max(e.at.X-last.X, last.X-e.at.X) > travelStep {
						t.Fatal("discontinuous stroke")
					}
					for x := min(last.X, e.at.X); x <= max(last.X, e.at.X); x++ {
						seen[(e.at.Y-area.Min.Y)*w+x-area.Min.X] = true
					}
				}
			case press:
				if down || e.at != last {
					t.Fatal("invalid press")
				}
				down = true
				seen[(e.at.Y-area.Min.Y)*w+e.at.X-area.Min.X] = true
			case release:
				if !down || last != e.at {
					t.Fatal("invalid release")
				}
				down = false
			}
			last = e.at
		}
		if down || count != p.ticks || !reflect.DeepEqual(seen, p.mask) {
			t.Fatal("mask or event count mismatch", trial)
		}
	}
}
func TestPartialCellsStayInFit(t *testing.T) {
	for _, gap := range []int{1, 2, 3, 4, 6} {
		p := buildPlan(makeToneMap(exampleDesign(), false), image.Rect(-49, 5, -12, 34), gap, 160, false)
		for _, s := range p.strokes {
			if !s.from.In(p.fit) || !s.to.In(p.fit) {
				t.Fatal(s)
			}
		}
	}
}

type fakeSurface struct {
	active, visible, left bool
	pos                   image.Point
	events                []penEvent
	failMove              bool
}

func (f *fakeSurface) valid() bool                         { return f.active }
func (f *fakeSurface) covers(p image.Point) bool           { return f.visible }
func (f *fakeSurface) leftDown() bool                      { return f.left }
func (f *fakeSurface) cursorPosition() (image.Point, bool) { return f.pos, true }
func (f *fakeSurface) send(e penEvent) error {
	if f.failMove && e.kind == move {
		return errors.New("move failed")
	}
	f.events = append(f.events, e)
	switch e.kind {
	case press:
		f.left = true
		f.pos = e.at
	case release:
		f.left = false
	case move:
		f.pos = e.at
	}
	return nil
}
func TestAbortReleasesHeldButton(t *testing.T) {
	for name, interrupt := range map[string]func(*fakeSurface){
		"lost focus": func(f *fakeSurface) { f.active = false },
		"occluded":   func(f *fakeSurface) { f.visible = false },
		"user moved": func(f *fakeSurface) { f.pos.X++ },
		"OS error":   func(f *fakeSurface) { f.failMove = true },
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeSurface{active: true, visible: true}
			r := drawingRun{target: f, path: penPath{strokes: []stroke{{image.Pt(2, 2), image.Pt(30, 2)}}}}
			for i := 0; i < 2; i++ {
				if _, err := r.advance(); err != nil {
					t.Fatal(err)
				}
			}
			if !f.left {
				t.Fatal("button should be held")
			}
			interrupt(f)
			if _, err := r.advance(); err == nil || f.left || r.held {
				t.Fatal("abort should release", err)
			}
			if err := r.stop(); err != nil || len(f.events) != 3 {
				t.Fatal("duplicate release")
			}
		})
	}
}
func TestNoClickWhenAlreadyDownOrOutsideGame(t *testing.T) {
	for _, f := range []*fakeSurface{{active: true, visible: true, left: true}, {active: false, visible: true}, {active: true, visible: false}} {
		r := drawingRun{target: f, path: penPath{strokes: []stroke{{image.Pt(1, 1), image.Pt(2, 1)}}}}
		if _, err := r.advance(); err == nil || len(f.events) != 0 {
			t.Fatal("unexpected mouse event")
		}
	}
}
func TestTraceIsClickFree(t *testing.T) {
	f := &fakeSurface{active: true, visible: true}
	area := image.Rect(-500, 5, -380, 87)
	r := drawingRun{target: f, tour: outline(area)}
	for {
		done, err := r.advance()
		if err != nil {
			t.Fatal(err)
		}
		if done {
			break
		}
	}
	for _, e := range f.events {
		if e.kind != move || !e.at.In(area) {
			t.Fatal(e)
		}
	}
	if f.events[0].at != area.Min || f.events[len(f.events)-1].at != area.Min {
		t.Fatal("outline must return to first corner")
	}
}
