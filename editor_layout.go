package main

import "image"

type editorLayout struct {
	grid          inkGrid
	panel         brushPanel
	bottomButtons []image.Rectangle
}

// A colour pass needs the swatches. A brush pass locates the three sliders
// independently, including in monochrome and dither modes.
func inspectEditor(f screenFrame, window image.Rectangle, inks, brush bool, marked *brushMarks) editorLayout {
	var layout editorLayout
	if inks {
		layout.grid, _ = detectGrid(f)
	}
	if brush {
		if marked != nil && marked.visible(f) {
			layout.panel = marked.panel
		} else {
			layout.panel, _ = identifyBrush(f)
		}
	}
	left, width := layout.panelMetrics(window)
	bottom := window.Max.Y
	// Search near the two lower-right navigation buttons. Only their own
	// footprints are omitted from painted strokes. The sticker can cross them.
	for _, r := range []image.Rectangle{
		image.Rect(left-width*67/100, bottom-width*16/100, left-width*54/100, bottom-width*3/100),
		image.Rect(left-width*525/1000, bottom-width*425/1000, left-width*13/100, bottom-width*3/100),
	} {
		if b, ok := buttonEdges(f, r); ok {
			layout.bottomButtons = append(layout.bottomButtons, b.Inset(-2))
		}
	}
	return layout
}
func (l editorLayout) required(inks, brush bool) error {
	if inks && l.grid.bounds.Empty() {
		return errGrid
	}
	if brush && l.panel[0].track.Empty() {
		return errBrush
	}
	return nil
}

func (l editorLayout) panelMetrics(window image.Rectangle) (int, int) {
	if !l.grid.bounds.Empty() {
		return l.grid.bounds.Min.X, l.grid.bounds.Dx()
	}
	if r := l.panel[0]; !r.track.Empty() {
		width := (r.value.Max.X - r.track.Min.X) * 100 / 65
		return r.value.Max.X - width, width
	}
	width := max(1, window.Dx()/5)
	return window.Min.X + window.Dx()*79/100, width
}
func (l editorLayout) modelArea(window, screen image.Rectangle) image.Rectangle {
	left, width := l.panelMetrics(window)
	model := window
	model.Max.X = min(model.Max.X, left-width/3)
	model.Min.Y += width / 4
	return model.Intersect(screen)
}

// Refine a predicted button box against four straight edges in the capture.
// Reject weak or inconsistent edges instead of discarding a whole strip.
func buttonEdges(f screenFrame, guess image.Rectangle) (image.Rectangle, bool) {
	if guess.Dx() < 8 || guess.Dy() < 8 {
		return image.Rectangle{}, false
	}
	search := max(3, min(guess.Dx(), guess.Dy())/9)
	if !guess.In(f.bounds) {
		return image.Rectangle{}, false
	}
	edge := func(xAxis bool, at int) (int, bool) {
		best, coord := 0, at
		lo, hi := f.bounds.Min.Y, f.bounds.Max.Y
		if xAxis {
			lo, hi = f.bounds.Min.X, f.bounds.Max.X
		}
		for k := max(lo+1, at-search); k <= min(hi-2, at+search); k++ {
			votes, sum := 0, 0
			for i := 1; i <= 7; i++ {
				a, b := image.Pt(k-1, guess.Min.Y+guess.Dy()*i/8), image.Pt(k+1, guess.Min.Y+guess.Dy()*i/8)
				if !xAxis {
					a = image.Pt(guess.Min.X+guess.Dx()*i/8, k-1)
					b = image.Pt(a.X, k+1)
				}
				v := distanceRGB(f.at(a), f.at(b))
				if v >= 9 {
					votes++
					sum += min(v, 70)
				}
			}
			if votes >= 5 && sum > best {
				best, coord = sum, k
			}
		}
		return coord, best > 0
	}
	x0, a := edge(true, guess.Min.X)
	x1, b := edge(true, guess.Max.X)
	y0, c := edge(false, guess.Min.Y)
	y1, d := edge(false, guess.Max.Y)
	return image.Rect(x0, y0, x1, y1), a && b && c && d
}
