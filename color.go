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
	return rasterPlan(crop.Dx(), crop.Dy(), full, clip, spacing, &inks, func(_, _ int, box image.Rectangle) byte {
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
