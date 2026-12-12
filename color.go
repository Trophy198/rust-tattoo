package main

import (
	"image"
	"math"
)

// Perceptual distance in Oklab keeps lightness and hue comparable.
var linearSRGB = func() (values [256]float64) {
	for i := range values {
		v := float64(i) / 255
		if v <= 0.04045 {
			values[i] = v / 12.92
		} else {
			values[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return
}()

type lab struct{ l, a, b float64 }

func toLab(rgb uint32) lab {
	ri, gi, bi := channels(rgb)
	r, g, b := linearSRGB[ri], linearSRGB[gi], linearSRGB[bi]
	l := math.Cbrt(.4122214708*r + .5363325363*g + .0514459929*b)
	m := math.Cbrt(.2119034982*r + .6806995451*g + .1073969566*b)
	s := math.Cbrt(.0883024619*r + .2817188376*g + .6299787005*b)
	return lab{.2104542553*l + .793617785*m - .0040720468*s, 1.9779984951*l - 2.428592205*m + .4505937099*s, .0259040371*l + .7827717662*m - .808675766*s}
}

// Hue matters more than lightness when choosing among so few inks.
const lightnessWeight = 0.7

// The brightest ink is yellow and the brightest neutral is a light grey.
// White and pale skin are lighter than both, so a plain distance leaves them
// nearly tied and a slight warm tint selects yellow. Compare such colours at
// the lightness of the brightest ink, which is the most any ink can offer.
func nearestInk(sample lab, palette *[32]lab) byte {
	ceiling := 0.0
	for _, p := range palette {
		ceiling = max(ceiling, p.l)
	}
	sample.l = min(sample.l, ceiling)
	return closestInk(sample, palette)
}
func closestInk(sample lab, palette *[32]lab) byte {
	best := math.Inf(1)
	var id byte
	for i, p := range palette {
		l, a, b := (p.l-sample.l)*lightnessWeight, p.a-sample.a, p.b-sample.b
		if dist := l*l + a*a + b*b; dist < best {
			best, id = dist, byte(i+1)
		}
	}
	return id
}

// Colour blending. With so few inks a face is mostly one tan, and its soft
// shading disappears. A share of each cell's matching error, in percent, is
// therefore passed on to the cells beside and below it, so that two or three
// inks alternate where no single ink matches. Zero paints every cell with its
// nearest ink. Alternating inks split long strokes into short ones.
var colorBlend = 0

// Off, low and high. Past 75 the match barely improves and strokes keep
// getting shorter.
var blendValues = []int{0, 50, 75}

// The largest error one cell passes on, which keeps a colour no mixture can
// reach from flooding its neighbours.
const blendLimit = 0.12

// Lightness the inks can reproduce for a sample. No mixture is lighter than
// the lightest ink or darker than the darkest. The lightest inks are yellow,
// so a colour with less chroma is held nearer the lightest neutral ink, or
// yellow specks would be used to lift white and pale areas.
type inkRange struct{ floor, neutral, ceiling, chroma float64 }

func rangeOf(palette *[32]lab) inkRange {
	r := inkRange{floor: math.Inf(1)}
	for _, p := range palette {
		c := math.Hypot(p.a, p.b)
		r.floor = min(r.floor, p.l)
		if c < 0.03 {
			r.neutral = max(r.neutral, p.l)
		}
		if p.l > r.ceiling {
			r.ceiling, r.chroma = p.l, c
		}
	}
	if r.neutral == 0 || r.chroma < 0.03 {
		r.neutral = r.ceiling
	}
	return r
}
func (r inkRange) fit(s lab) lab {
	top := r.ceiling
	if r.neutral < r.ceiling {
		top = r.neutral + (r.ceiling-r.neutral)*min(1, math.Hypot(s.a, s.b)/r.chroma)
	}
	s.l = max(r.floor, min(s.l, top))
	return s
}

// Error diffusion over cells that arrive a row at a time, in either
// direction along the row. The weights below are symmetric so that the
// direction does not need to be known.
type blender struct {
	share       float64
	row, last   int
	started     bool
	ahead       lab
	here, below []lab
}

func (d *blender) enter(x, y int) lab {
	if !d.started || y != d.row {
		if d.started && y == d.row+1 {
			d.here, d.below = d.below, d.here
		} else {
			clear(d.here)
		}
		clear(d.below)
		d.started, d.row, d.last, d.ahead = true, y, x, lab{}
	}
	for len(d.here) < x+2 {
		d.here = append(d.here, lab{})
	}
	for len(d.below) < x+2 {
		d.below = append(d.below, lab{})
	}
	e := d.here[x]
	if absInt(x-d.last) == 1 {
		e.l, e.a, e.b = e.l+d.ahead.l, e.a+d.ahead.a, e.b+d.ahead.b
	}
	d.last, d.ahead = x, lab{}
	return e
}
func (d *blender) leave(x int, e lab) {
	bound := func(v float64) float64 { return max(-blendLimit, min(blendLimit, v*d.share)) }
	e = lab{bound(e.l), bound(e.a), bound(e.b)}
	give := func(to *lab, sixteenths float64) {
		to.l, to.a, to.b = to.l+e.l*sixteenths/16, to.a+e.a*sixteenths/16, to.b+e.b*sixteenths/16
	}
	give(&d.ahead, 7)
	give(&d.below[x], 5)
	give(&d.below[x+1], 2)
	if x > 0 {
		give(&d.below[x-1], 2)
	}
}

// In a mixture, an ink far more saturated than the colour it stands in for
// reads as a speck, such as a yellow dot on pale skin. Count that excess
// against it so that mixtures prefer the calmer of two similar candidates.
const vividPenalty = 2.0

func calmInk(sample lab, palette *[32]lab) byte {
	best := math.Inf(1)
	var id byte
	chroma := math.Hypot(sample.a, sample.b)
	for i, p := range palette {
		l, a, b := (p.l-sample.l)*lightnessWeight, p.a-sample.a, p.b-sample.b
		dist := l*l + a*a + b*b
		if extra := math.Hypot(p.a, p.b) - chroma; extra > 0 {
			dist += vividPenalty * extra * extra
		}
		if dist < best {
			best, id = dist, byte(i+1)
		}
	}
	return id
}

func colorPlan(src image.Image, crop, area image.Rectangle, spacing int, inks [32]uint32) plan {
	return colorPlanAt(src, crop, project(fitImage(crop.Dx(), crop.Dy(), area), orientation{}), area, spacing, inks)
}
func colorPlanAt(src image.Image, crop image.Rectangle, full projection, clip image.Rectangle, spacing int, inks [32]uint32, buttons ...image.Rectangle) plan {
	var palette [32]lab
	cache := make(map[uint32]byte)
	for i, c := range inks {
		palette[i] = toLab(c)
		cache[c] = byte(i + 1)
	}
	mix := blender{share: float64(colorBlend) / 100}
	reach := rangeOf(&palette)
	// Cells are numbered across the whole design, which can be far larger
	// than the part on screen. The blender counts from the visible corner.
	first := full.outer.Intersect(clip).Min.Sub(full.outer.Min).Div(spacing)
	return rasterPlan(crop.Dx(), crop.Dy(), full, clip, spacing, &inks, func(x, y int, box image.Rectangle) byte {
		box = box.Add(crop.Min)
		var red, green, blue, alpha uint64
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				r, g, b, a := src.At(x, y).RGBA()
				red += uint64(r)
				green += uint64(g)
				blue += uint64(b)
				alpha += uint64(a)
			}
		}
		if alpha < uint64(box.Dx()*box.Dy())*32768 {
			return 0
		}
		channel := func(v uint64) uint32 { return uint32((v*255 + alpha/2) / alpha) }
		c := channel(red)<<16 | channel(green)<<8 | channel(blue)
		if mix.share > 0 {
			want := reach.fit(toLab(c))
			x, y = x-first.X, y-first.Y
			carried := mix.enter(x, y)
			want.l, want.a, want.b = want.l+carried.l, want.a+carried.a, want.b+carried.b
			id := calmInk(want, &palette)
			ink := palette[id-1]
			mix.leave(x, lab{want.l - ink.l, want.a - ink.a, want.b - ink.b})
			return id
		}
		if id := cache[c]; id != 0 {
			return id
		}
		id := nearestInk(toLab(c), &palette)
		if len(cache) < 65536 {
			cache[c] = id
		}
		return id
	}, buttons...)
}
