package main

import (
	"fmt"
	"image"
	"math"
)

// Positions along the actual UI tracks, independent of game value ranges.
type brushProfile struct{ size, spacing, opacity int }

func (p brushProfile) description() string {
	return fmt.Sprintf(tr("게임 브러시 · 슬라이더 위치   Size %d%%     Spacing %d%%     Opacity %d%%"), p.size, p.spacing, p.opacity)
}
func chooseBrush(p plan, gap, mode, alpha int) brushProfile {
	// Short runs measure the typical amount of detail at final screen scale.
	var short, total int
	count := func(strokes []stroke) {
		for _, s := range strokes {
			total++
			if absInt(s.from.X-s.to.X) < gap*3 {
				short++
			}
		}
	}
	count(p.strokes)
	for _, layer := range p.passes {
		count(layer.strokes)
	}
	detail := 100 * short / max(1, total)
	size := min(16, max(2, gap*2+min(4, min(p.fit.Dx(), p.fit.Dy())/320)-detail/25))
	space := min(24, max(4, 8+gap*2-detail/15))
	opacity := max(50, min(100, (100*alpha+127)/255))
	if mode == detailMode {
		return brushProfile{1, 3, 100}
	}
	if mode == 1 {
		size = max(1, size/2)
		space = max(3, space/2)
		opacity = min(opacity, 88)
	}
	return brushProfile{size, space, opacity}
}
func paintedAlpha(src image.Image, b image.Rectangle) int {
	var sum, n int
	for y := b.Min.Y; y < b.Max.Y; y += max(1, b.Dy()/100) {
		for x := b.Min.X; x < b.Max.X; x += max(1, b.Dx()/100) {
			_, _, _, a := src.At(x, y).RGBA()
			if a >= 32768 {
				sum += int((a + 128) / 257)
				n++
			}
		}
	}
	if n == 0 {
		return 255
	}
	return (sum + n/2) / n
}

type brushRow struct{ track, value image.Rectangle }
type brushPanel [3]brushRow

var errBrush = messageError("BRUSH 세 줄의 위치를 찾지 못했습니다. 오른쪽의 막대와 숫자가 모두 보일 때 다시 시도하세요.")

func fieldBackground(c uint32) bool {
	r, g, b := channels(c)
	return g >= 45 && g <= 150 && g > r && g-b >= 10
}

// Locate the numeric readouts directly. Their aligned olive fields and
// adjoining tracks are visible even when the entire COLOUR section is closed.
func identifyBrush(f screenFrame) (brushPanel, error) {
	if panel, ok := brushFromTracks(f, false); ok {
		return panel, nil
	}
	panel, e := findBrushRows(f, false)
	if e == nil {
		return panel, nil
	}
	if panel, ok := brushFromTracks(f, true); ok {
		return panel, nil
	}
	return findBrushRows(f, true)
}
func findBrushRows(f screenFrame, neutral bool) (brushPanel, error) {
	var rows []brushRow
	stride := max(2, f.bounds.Dy()/480)
	for y := f.bounds.Min.Y; y < f.bounds.Max.Y; y += stride {
		for x := f.bounds.Min.X; x < f.bounds.Max.X; {
			point := image.Pt(x, y)
			c := f.at(point)
			r, g, b := channels(c)
			isNeutral := neutral && min(r, g, b) >= 22 && max(r, g, b) <= 175 && max(r, g, b)-min(r, g, b) < 44
			if !fieldBackground(c) && !isNeutral {
				x++
				continue
			}
			end := x + 1
			for end < f.bounds.Max.X && distanceRGB(f.at(image.Pt(end, y)), c) <= 16 {
				end++
			}
			start := x
			x = end
			width := end - start
			if width < 12 || width > f.bounds.Dx()/3 {
				continue
			}
			// Probe near the right edge to avoid the number itself.
			probe := image.Pt(end-1-max(1, width/18), y)
			top, bottom := f.span(probe, image.Pt(0, 1), f.at(probe))
			h := bottom - top
			if h < 6 || width*10 < 12*h || width*10 > 35*h {
				continue
			}
			// Exact horizontal bounds from rows above and below the numerals.
			lefts, rights := [3]int{}, [3]int{}
			for i, yy := range []int{top + h/7, top + h/5, bottom - 1 - h/7} {
				q := image.Pt(probe.X, yy)
				lefts[i], rights[i] = f.span(q, image.Pt(1, 0), f.at(q))
			}
			left, right := median(lefts[0], lefts[1], lefts[2]), median(rights[0], rights[1], rights[2])
			if (right-left)*10 < 13*h || (right-left)*10 > 34*h {
				continue
			}
			val := image.Rect(left+1, top+1, right-1, bottom-1)
			if len(rows) > 0 && rows[len(rows)-1].value == val {
				continue
			}
			track := image.Rect(left-(right-left)*25/8, top, left, bottom)
			if !track.In(f.bounds) || len(fieldSignature(f, val)) == 0 {
				continue
			}
			// Check for a light row label left of the slider, where the label
			// can vary with the game's selected language.
			hits := 0
			for yy := top; yy < bottom; yy++ {
				for xx := max(f.bounds.Min.X, track.Min.X-h*5); xx < track.Min.X-h/3; xx++ {
					r, g, b := channels(f.at(image.Pt(xx, yy)))
					if min(r, g, b) > 102 && max(r, g, b)-min(r, g, b) < 45 {
						hits++
					}
				}
			}
			if hits < max(6, h) {
				continue
			}
			// Locate the actual vertical start of the track near its nominal
			// position. A one-pixel border on the readout scales poorly at low DPI.
			best := 15
			expected := track.Min.X
			for xx := max(expected-h/2, f.bounds.Min.X+1); xx < min(expected+h/2, left); xx++ {
				contrast := [3]int{}
				for j := range contrast {
					yy := top + (j+1)*h/4
					contrast[j] = distanceRGB(f.at(image.Pt(xx-1, yy)), f.at(image.Pt(xx, yy)))
				}
				score := median(contrast[0], contrast[1], contrast[2])
				if score > best {
					best = score
					track.Min.X = xx
				}
			}
			row := brushRow{track, val}
			duplicate := false
			for _, seen := range rows {
				if seen.value.Overlaps(val) {
					duplicate = true
					break
				}
			}
			if !duplicate {
				rows = append(rows, row)
			}
		}
	}
	return groupBrushRows(rows)
}
func groupBrushRows(rows []brushRow) (brushPanel, error) {
	var found brushPanel
	for _, a := range rows {
		for _, b := range rows {
			d := middle(b.value).Y - middle(a.value).Y
			if d < a.track.Dy() || 10*d > 23*a.track.Dy() || !alignedRows(a, b) {
				continue
			}
			for _, c := range rows {
				if !alignedRows(b, c) || absInt(middle(c.value).Y-middle(b.value).Y-d) > max(2, d/10) {
					continue
				}
				if !found[0].track.Empty() {
					return brushPanel{}, errBrush
				}
				found = brushPanel{a, b, c}
			}
		}
	}
	if found[0].track.Empty() {
		return found, errBrush
	}
	return found, nil
}
func alignedRows(a, b brushRow) bool {
	tolerance := max(2, a.track.Dy()/6)
	return absInt(a.value.Min.X-b.value.Min.X) <= tolerance && absInt(a.value.Max.X-b.value.Max.X) <= tolerance && absInt(a.track.Dy()-b.track.Dy()) <= tolerance
}

// Store the bright glyphs only. Fixed bounds let us ignore shading and the
// mouse hover glow outside the number.
func fieldSignature(f screenFrame, r image.Rectangle) []uint64 {
	if !r.In(f.bounds) || r.Empty() {
		return nil
	}
	// Normalize the text against its own background and foreground. This
	// works for white digits as well as the olive-tinted reference display.
	luma := func(p image.Point) int {
		red, green, blue := channels(f.at(p))
		return (77*red + 150*green + 29*blue) / 256
	}
	base := median(luma(r.Min), luma(image.Pt(r.Max.X-1, r.Min.Y)), luma(r.Max.Sub(image.Pt(1, 1))))
	peak := base
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			peak = max(peak, luma(image.Pt(x, y)))
		}
	}
	if peak-base < 22 {
		return nil
	}
	cutoff := base + max(13, (peak-base)*45/100)
	out := make([]uint64, (r.Dx()*r.Dy()+63)/64)
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if luma(image.Pt(x, y)) > cutoff {
				i := (y-r.Min.Y)*r.Dx() + x - r.Min.X
				out[i/64] |= 1 << uint(i%64)
				n++
			}
		}
	}
	if n < max(3, r.Dy()/3) || n*2 > r.Dx()*r.Dy() {
		return nil
	}
	return out
}
func rowPoint(row brushRow, percent int) image.Point {
	track := row.track
	inset := max(1, track.Dx()/100)
	return image.Pt(track.Min.X+inset+int(math.Round(float64(track.Dx()-2*inset-1)*float64(percent)/100)), middle(track).Y)
}
