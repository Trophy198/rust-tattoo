package main

import (
	"image"
	"image/color"
	"math/rand"
	"reflect"
	"testing"
	"time"
)

func withPacing(t *testing.T, step int, jump bool) {
	oldStep, oldJump := travelStep, jumpPress
	travelStep, jumpPress = step, jump
	t.Cleanup(func() { travelStep, jumpPress = oldStep, oldJump })
}

// Every pacing choice must paint the same cells, and the planned event
// count must match what the pen produces.
func TestPacingOptionsPreserveMaskAndCount(t *testing.T) {
	for _, step := range []int{3, 6, 12} {
		for _, jump := range []bool{false, true} {
			withPacing(t, step, jump)
			rng := rand.New(rand.NewSource(int64(step)))
			for trial := 0; trial < 60; trial++ {
				w, h := 1+rng.Intn(60), 1+rng.Intn(20)
				img := image.NewNRGBA(image.Rect(0, 0, w, h))
				for y := 0; y < h; y++ {
					for x := 0; x < w; x++ {
						if rng.Intn(4) != 0 {
							img.SetNRGBA(x, y, color.NRGBA{A: 255})
						}
					}
				}
				area := image.Rect(-30, 9, -30+w, 9+h)
				p := buildPlan(makeToneMap(img, false), area, 1, 160, false)
				path := penPath{strokes: p.strokes}
				seen := make([]bool, w*h)
				mark := func(a, b image.Point) {
					for x := min(a.X, b.X); x <= max(a.X, b.X); x++ {
						seen[(a.Y-area.Min.Y)*w+x-area.Min.X] = true
					}
				}
				var last image.Point
				down := false
				count, hovers := 0, 0
				for {
					e, ok := path.next()
					if !ok {
						break
					}
					count++
					switch e.kind {
					case move:
						if !down {
							hovers++
						} else if e.at.Y != last.Y || absInt(e.at.X-last.X) > step || e.at == last {
							t.Fatal("bad drag", step, jump, last, e)
						} else {
							mark(last, e.at)
						}
					case press:
						if down || (!jump && e.at != last) {
							t.Fatal("bad press", step, jump, e)
						}
						down = true
						mark(e.at, e.at)
					case release:
						if !down || e.at != last {
							t.Fatal("bad release", step, jump, e)
						}
						down = false
					}
					last = e.at
				}
				if down || count != p.ticks || !reflect.DeepEqual(seen, p.mask) {
					t.Fatal("mask or event count mismatch", step, jump, trial, count, p.ticks)
				}
				if want := map[bool]int{false: len(p.strokes), true: 0}[jump]; hovers != want {
					t.Fatal("hover moves", step, jump, hovers, want)
				}
			}
		}
	}
}

func TestPacingShortensTheSameJob(t *testing.T) {
	strokes := []stroke{{image.Pt(0, 0), image.Pt(0, 0)}, {image.Pt(0, 1), image.Pt(120, 1)}}
	count := func(step int, jump bool) int {
		withPacing(t, step, jump)
		return plan{strokes: strokes}.remaining(paintCursor{}).ticks
	}
	// A dot is move, press, release; the line adds 120 px of travel.
	if got := count(3, false); got != 3+3+40 {
		t.Fatal(got)
	}
	if got := count(3, true); got != 2+2+40 {
		t.Fatal(got)
	}
	if got := count(12, true); got != 2+2+10 {
		t.Fatal(got)
	}
}

// With the merged press the pointer jumps as the button goes down. The run
// must still track the cursor, finish every stroke and resume mid-stroke.
func TestJumpPressRunAndResume(t *testing.T) {
	withPacing(t, 6, true)
	p := plan{strokes: []stroke{{image.Pt(40, 1), image.Pt(2, 1)}, {image.Pt(9, 2), image.Pt(9, 2)}, {image.Pt(3, 3), image.Pt(30, 3)}}}
	full := p.remaining(paintCursor{})
	for cut := 1; cut <= full.ticks; cut++ {
		f := &fakeSurface{active: true, visible: true}
		r := testDrawing(f, p, paintCursor{})
		for n := 0; n < cut; n++ {
			if done, e := r.advance(); e != nil || done {
				t.Fatal(cut, n, e, done)
			}
		}
		f.pos.X++
		if _, e := r.advance(); e == nil || f.left {
			t.Fatal("interrupt didn't release", cut)
		}
		left := p.remaining(r.cursor)
		restart := testDrawing(f, left, r.cursor)
		before := len(f.events)
		for n := 0; n <= left.ticks; n++ {
			done, e := restart.advance()
			if e != nil {
				t.Fatal(cut, e)
			}
			if done {
				break
			}
		}
		if restart.cursor.finished != len(p.strokes) || f.left || len(f.events)-before != left.ticks {
			t.Fatal(cut, restart.cursor, len(f.events)-before, left.ticks)
		}
	}
}

func TestEventWaitsKeepTheirDuration(t *testing.T) {
	for _, tc := range []struct{ ms, patience, recheck int }{{48, 18, 48}, {32, 18, 48}, {16, 36, 96}, {8, 72, 192}} {
		if got := eventsWithin(576*time.Millisecond, tc.ms, 18); got != tc.patience {
			t.Fatal(tc.ms, got)
		}
		if got := eventsWithin(1536*time.Millisecond, tc.ms, 48); got != tc.recheck {
			t.Fatal(tc.ms, got)
		}
	}
}
