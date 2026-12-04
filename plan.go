package main

import (
	"errors"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
)

const maxPixels = 12_000_000

func loadDesign(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > 48<<20 {
		return nil, errors.New(tr("48 MB 이하의 이미지를 선택하세요."))
	}
	config, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, errors.New(tr("PNG 또는 JPEG 파일을 읽을 수 없습니다."))
	}
	if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > maxPixels {
		return nil, errors.New(tr("1,200만 픽셀 이하의 이미지를 선택하세요."))
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	decoded, _, err := image.Decode(f)
	return decoded, err
}

// The integral image lets a screen cell use the average of its source pixels.
// Transparent pixels stay unpainted in both normal and inverted modes.
type toneMap struct {
	w, h int
	sum  []uint32
}

func makeToneMap(src image.Image, invert bool) toneMap {
	b := src.Bounds()
	t := toneMap{w: b.Dx(), h: b.Dy(), sum: make([]uint32, (b.Dx()+1)*(b.Dy()+1))}
	for y := 0; y < t.h; y++ {
		var row uint32
		for x := 0; x < t.w; x++ {
			r, g, bv, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			luma := (299*r + 587*g + 114*bv + 500) / 1000
			value := 65535 - a + luma
			if invert {
				value = 65535 - luma
			}
			row += (value + 128) / 257
			i := (y+1)*(t.w+1) + x + 1
			t.sum[i] = row + t.sum[i-(t.w+1)]
		}
	}
	return t
}

func (t toneMap) average(x0, y0, x1, y1 int) int {
	stride := t.w + 1
	sum := t.sum[y1*stride+x1] - t.sum[y1*stride+x0] - t.sum[y0*stride+x1] + t.sum[y0*stride+x0]
	return int(sum) / ((x1 - x0) * (y1 - y0))
}

type stroke struct{ from, to image.Point }
type plan struct {
	fit         image.Rectangle
	cols, rows  int
	mask        []bool
	strokes     []stroke
	ticks       int
	passes      []inkPass
	cellRGB     []uint32
	monoPreview uint32
}

func (p plan) strokeCount() int {
	count := len(p.strokes)
	for _, pass := range p.passes {
		count += len(pass.strokes)
	}
	return count
}

func fitImage(w, h int, area image.Rectangle) image.Rectangle {
	fw := area.Dx()
	fh := max(1, h*fw/w)
	if fh > area.Dy() {
		fh = area.Dy()
		fw = max(1, w*fh/h)
	}
	start := area.Min.Add(image.Pt((area.Dx()-fw)/2, (area.Dy()-fh)/2))
	return image.Rectangle{Min: start, Max: start.Add(image.Pt(fw, fh))}
}

// Pen pacing. travelStep is the distance covered by one drag event, and
// jumpPress folds the move to a stroke's first point into its button press.
// The defaults reproduce the original, most conservative input.
var (
	travelStep = 3
	jumpPress  = false
)

func buildPlan(t toneMap, area image.Rectangle, spacing, threshold int, photo bool) plan {
	return buildPlanAt(t, project(fitImage(t.w, t.h, area), orientation{}), area, spacing, threshold, photo)
}
func buildPlanAt(t toneMap, full projection, clip image.Rectangle, spacing, threshold int, photo bool, buttons ...image.Rectangle) plan {
	return rasterPlan(t.w, t.h, full, clip, spacing, nil, func(x, y int, r image.Rectangle) byte {
		if inkCell(t.average(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y), threshold, x, y, photo) {
			return 1
		}
		return 0
	}, buttons...)
}

type inkPass struct {
	id      int
	strokes []stroke
}

// A zero cell is transparent; values 1..32 index the available inks.
func rasterPlan(sw, sh int, full projection, clip image.Rectangle, spacing int, inks *[32]uint32, sample func(int, int, image.Rectangle) byte, buttons ...image.Rectangle) plan {
	fit := full.outer.Intersect(clip)
	if fit.Empty() {
		return plan{}
	}
	offset := fit.Min.Sub(full.outer.Min)
	w, h := fit.Dx(), fit.Dy()
	cols, rows := (w+spacing-1)/spacing, (h+spacing-1)/spacing
	p := plan{fit: fit, cols: cols, rows: rows, mask: make([]bool, cols*rows)}
	if inks != nil {
		p.cellRGB = make([]uint32, len(p.mask))
	}
	var layers [32][]stroke
	center := func(x int) int { left := x * spacing; return fit.Min.X + (left+min(left+spacing, w)-1)/2 }
	for y := 0; y < rows; y++ {
		top, bottom := y*spacing, min((y+1)*spacing, h)
		cy := fit.Min.Y + (top+bottom-1)/2
		var active byte
		var first, last int
		for step := 0; step <= cols; step++ {
			x := step
			if y%2 == 1 {
				x = cols - 1 - step
			}
			var id byte
			if step < cols {
				left, right := x*spacing, min((x+1)*spacing, w)
				cell := image.Rect(left, top, right, bottom).Add(fit.Min)
				if box, ok := full.sourceBox(cell, sw, sh); ok && !overlapsButton(cell, buttons) {
					id = sample(x+offset.X/spacing, y+offset.Y/spacing, box)
				}
				i := y*cols + x
				p.mask[i] = id != 0
				if inks != nil && id != 0 {
					p.cellRGB[i] = inks[id-1]
				}
			}
			if id != active {
				if active != 0 {
					a, b := image.Pt(center(first), cy), image.Pt(center(last), cy)
					line := stroke{a, b}
					layers[active-1] = append(layers[active-1], line)
					p.ticks += line.ticks()
				}
				active, first = id, x
			}
			last = x
		}
	}
	if inks == nil {
		p.strokes = layers[0]
		return p
	}
	for i, layer := range layers {
		if len(layer) > 0 {
			p.passes = append(p.passes, inkPass{i, layer})
			p.ticks += 4
		}
	}
	return p
}

type eventKind int

const (
	move eventKind = iota
	press
	release
)

type penEvent struct {
	kind eventKind
	at   image.Point
}

type penPath struct {
	strokes      []stroke
	index, phase int
	pos          image.Point
}

func (r *penPath) next() (penEvent, bool) {
	if r.index >= len(r.strokes) {
		return penEvent{}, false
	}
	s := r.strokes[r.index]
	switch r.phase {
	case 0:
		r.pos = s.from
		if jumpPress {
			r.phase = 2
			return penEvent{press, r.pos}, true
		}
		r.phase = 1
		return penEvent{move, r.pos}, true
	case 1:
		r.phase = 2
		return penEvent{press, r.pos}, true
	default:
		if r.pos != s.to {
			r.pos.X += max(-travelStep, min(travelStep, s.to.X-r.pos.X))
			return penEvent{move, r.pos}, true
		}
		r.index++
		r.phase = 0
		return penEvent{release, r.pos}, true
	}
}

// A pointer-only tour of the fitted image bounds.
func outline(r image.Rectangle) []image.Point {
	a, b := r.Min, r.Max.Sub(image.Pt(1, 1))
	corners := []image.Point{a, image.Pt(b.X, a.Y), b, image.Pt(a.X, b.Y), a}
	points := []image.Point{a}
	for i := 1; i < len(corners); i++ {
		from, to := corners[i-1], corners[i]
		for j := 1; j <= 18; j++ {
			points = append(points, from.Add(to.Sub(from).Mul(j).Div(18)))
		}
	}
	return points
}

func exampleDesign() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 80, 80))
	vertices := []image.Point{{43, 5}, {17, 45}, {35, 45}, {27, 75}, {64, 30}, {45, 30}, {54, 5}}
	for y := 0; y < 80; y++ {
		for x := 0; x < 80; x++ {
			inside := false
			for i, a := range vertices {
				b := vertices[(i+1)%len(vertices)]
				if (a.Y > y) != (b.Y > y) && float64(x) < float64(b.X-a.X)*float64(y-a.Y)/float64(b.Y-a.Y)+float64(a.X) {
					inside = !inside
				}
			}
			if inside {
				id := 12
				if y >= 52 {
					id = 8
				} else if y >= 28 {
					id = 10
				}
				r, g, b := channels(referenceInks[id])
				img.SetNRGBA(x, y, color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255})
			}
		}
	}
	return img
}

func overlapsButton(cell image.Rectangle, buttons []image.Rectangle) bool {
	for _, r := range buttons {
		if cell.Overlaps(r) {
			return true
		}
	}
	return false
}
