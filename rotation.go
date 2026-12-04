package main

import (
	"image"
	"math"
)

type orientation struct {
	degrees          float64 // Clockwise in screen coordinates.
	mirrorX, mirrorY bool
}
type projection struct {
	full, outer image.Rectangle
	orientation
	sin, cos float64
}

func project(full image.Rectangle, o orientation) projection {
	s, c := math.Sincos(math.Mod(o.degrees, 360) * math.Pi / 180)
	// Preserve exact edges on quarter turns, including very large designs.
	if math.Abs(s) < 1e-12 {
		s = 0
	}
	if math.Abs(c) < 1e-12 {
		c = 0
	}
	w, h := float64(full.Dx()), float64(full.Dy())
	outer := centeredArea(full, image.Pt(int(math.Ceil(w*math.Abs(c)+h*math.Abs(s))), int(math.Ceil(h*math.Abs(c)+w*math.Abs(s)))))
	return projection{full, outer, o, s, c}
}

// Map a visible screen cell back into the original design. Pixel centers
// outside the rotated rectangle are transparent, even if inside its bounds.
func (p projection) sourceBox(cell image.Rectangle, sw, sh int) (image.Rectangle, bool) {
	w, h := p.full.Dx(), p.full.Dy()
	var box image.Rectangle
	if p.sin == 0 && p.cos == 1 {
		d := cell.Sub(p.full.Min)
		l, t := d.Min.X*sw/w, d.Min.Y*sh/h
		box = image.Rect(l, t, max(l+1, d.Max.X*sw/w), max(t+1, d.Max.Y*sh/h))
	} else {
		dx := float64(cell.Min.X+cell.Max.X-p.outer.Min.X-p.outer.Max.X) / 2
		dy := float64(cell.Min.Y+cell.Max.Y-p.outer.Min.Y-p.outer.Max.Y) / 2
		u := (p.cos*dx+p.sin*dy)/float64(w) + .5
		v := (-p.sin*dx+p.cos*dy)/float64(h) + .5
		if u < 0 || u >= 1 || v < 0 || v >= 1 {
			return image.Rectangle{}, false
		}
		rx := (math.Abs(p.cos)*float64(cell.Dx()) + math.Abs(p.sin)*float64(cell.Dy())) * .5 / float64(w)
		ry := (math.Abs(p.sin)*float64(cell.Dx()) + math.Abs(p.cos)*float64(cell.Dy())) * .5 / float64(h)
		axis := func(pos, radius float64, n int) (int, int) {
			left := max(0, min(n-1, int(math.Floor((pos-radius)*float64(n)+1e-9))))
			right := max(left+1, min(n, int(math.Floor((pos+radius)*float64(n)+1e-9))))
			return left, right
		}
		left, right := axis(u, rx, sw)
		top, bottom := axis(v, ry, sh)
		box = image.Rect(left, top, right, bottom)
	}
	if p.mirrorX {
		box.Min.X, box.Max.X = sw-box.Max.X, sw-box.Min.X
	}
	if p.mirrorY {
		box.Min.Y, box.Max.Y = sh-box.Max.Y, sh-box.Min.Y
	}
	return box, true
}
