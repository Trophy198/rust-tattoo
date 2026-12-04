package main

import (
	"image"
	"slices"
	"testing"
)

func testDrawing(f *fakeSurface, p plan, c paintCursor) *drawingRun {
	r := &drawingRun{target: f, cursor: c}
	if len(p.passes) == 0 {
		r.path = penPath{strokes: p.strokes}
	} else {
		var grid inkGrid
		for _, l := range p.passes {
			x := 100 + l.id*10
			grid.cells[l.id] = image.Rect(x, 100, x+8, 108)
		}
		r.colors = &inkSequence{grid: grid, layers: p.passes, live: &testPalette{approved: true, visible: true}}
	}
	return r
}

func TestResumeEveryPaintEvent(t *testing.T) {
	a := stroke{image.Pt(20, 1), image.Pt(2, 1)}
	b := stroke{image.Pt(1, 2), image.Pt(1, 2)}
	c := stroke{image.Pt(3, 3), image.Pt(15, 3)}
	original := []stroke{a, b, c}
	for _, p := range []plan{{strokes: original}, {passes: []inkPass{{3, []stroke{a, b}}, {7, []stroke{c}}}}} {
		full := p.remaining(paintCursor{})
		for cut := 1; cut <= full.ticks; cut++ {
			f := &fakeSurface{active: true, visible: true}
			r := testDrawing(f, p, paintCursor{})
			for n := 0; n < cut; n++ {
				done, e := r.advance()
				if e != nil || done {
					t.Fatal(n, e, done)
				}
			}
			f.pos.X++
			if _, e := r.advance(); e == nil || f.left {
				t.Fatalf("interrupt at event %d didn't release", cut)
			}
			saved := r.cursor
			left := p.remaining(saved)
			if left.strokeCount() != len(original)-saved.finished {
				t.Fatal(cut, saved, left)
			}
			// Inspect the paths themselves, including the last confirmed point.
			lines := slices.Clone(left.strokes)
			for _, l := range left.passes {
				lines = append(lines, l.strokes...)
			}
			want := slices.Clone(original[saved.finished:])
			if saved.touching {
				want[0].from = saved.tip
			}
			if !slices.Equal(lines, want) {
				t.Fatal(cut, lines, want)
			}
			restart := testDrawing(f, left, saved)
			newEvents := len(f.events)
			for n := 0; n <= left.ticks+1; n++ {
				done, e := restart.advance()
				if e != nil {
					t.Fatal(cut, e)
				}
				if done {
					break
				}
			}
			if restart.cursor.finished != 3 || f.left || len(f.events)-newEvents != left.ticks {
				t.Fatal(cut, restart.cursor, left.ticks)
			}
			if len(left.passes) > 0 && f.events[newEvents+1].at != middle(restart.colors.grid.cells[left.passes[0].id]) {
				t.Fatal("ink not reselected before remaining paths")
			}
		}
	}
	if original[0] != a {
		t.Fatal("original mutated after resuming")
	}
}

func TestResumeAfterFailedMoveAndSecondPause(t *testing.T) {
	p := plan{strokes: []stroke{{image.Pt(0, 1), image.Pt(18, 1)}}}
	f := &fakeSurface{active: true, visible: true}
	r := testDrawing(f, p, paintCursor{})
	for range 3 {
		if _, e := r.advance(); e != nil {
			t.Fatal(e)
		}
	}
	f.failMove = true
	if _, e := r.advance(); e == nil || r.cursor.tip.X != 3 || f.left {
		t.Fatal("failed move advanced the checkpoint")
	}
	f.failMove = false
	r = testDrawing(f, p.remaining(r.cursor), r.cursor)
	for range 3 {
		if _, e := r.advance(); e != nil {
			t.Fatal(e)
		}
	}
	if e := r.stop(); e != nil {
		t.Fatal(e)
	}
	if got := p.remaining(r.cursor).strokes[0].from; got != image.Pt(6, 1) {
		t.Fatal("second pause resumed at", got)
	}
}
