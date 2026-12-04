package main

import "image"

const detailMode = 3
const detailInk uint32 = 0x25252a

// Keep small dark linework continuous. Use one-pixel ordered dots for
// intermediate washes and leave the texture of light paper unpainted.
func detailPlan(t toneMap, full projection, clip image.Rectangle, threshold int, buttons ...image.Rectangle) plan {
	bounds := image.Rect(0, 0, t.w, t.h)
	p := rasterPlan(t.w, t.h, full, clip, 1, nil, func(x, y int, r image.Rectangle) byte {
		v := t.average(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
		if v >= 235 {
			return 0
		}
		radius := max(2, min(12, 2*max(r.Dx(), r.Dy())))
		around := r.Inset(-radius).Intersect(bounds)
		mean := t.average(around.Min.X, around.Min.Y, around.Max.X, around.Max.Y)
		delta := mean - v
		bias := (threshold - 160) / 2
		if v < 150+bias && delta >= 24 {
			return 1
		}
		value := v - delta*3/4 - bias
		// The solid and empty ends remove speckle inside stripes and in paper.
		coverage := max(0, min(255, (222-value)*255/(222-36)))
		if coverage > bayer8[(y%8)*8+x%8]*4+2 {
			return 1
		}
		return 0
	}, buttons...)
	p.monoPreview = detailInk
	return p
}
