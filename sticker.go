package main

import (
	"image"
	"math"
)

type handle struct{ x, y int }

var handles = []handle{{-1, -1}, {0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}}

type sticker struct {
	area      image.Rectangle
	direction orientation
}

func (s sticker) point(x, y float64) image.Point {
	a, b := math.Sincos(s.direction.degrees * math.Pi / 180)
	return image.Pt(int(math.Round(float64(s.area.Min.X+s.area.Max.X)/2+x*b-y*a)), int(math.Round(float64(s.area.Min.Y+s.area.Max.Y)/2+x*a+y*b)))
}
func (s sticker) knob(h handle) image.Point {
	return s.point(float64(h.x*s.area.Dx())/2, float64(h.y*s.area.Dy())/2)
}
func (s sticker) rotateKnob(distance int) image.Point {
	return s.point(0, -float64(s.area.Dy())/2-float64(distance))
}

type dragMode int

const (
	dragMove dragMode = iota
	dragResize
	dragTurn
)

type stickerDrag struct {
	start  sticker
	cursor image.Point
	mode   dragMode
	handle handle
}

func (d stickerDrag) at(p, source image.Point, alt, shift bool) sticker {
	s := d.start
	delta := p.Sub(d.cursor)
	if d.mode == dragMove {
		s.area = s.area.Add(delta)
		return s
	}
	center := middle(s.area)
	angle := func(p image.Point) float64 { return math.Atan2(float64(p.Y-center.Y), float64(p.X-center.X)) }
	if d.mode == dragTurn {
		s.direction.degrees = math.Mod(s.direction.degrees+(angle(p)-angle(d.cursor))*180/math.Pi, 360)
		s.direction.degrees = math.Round(s.direction.degrees*10) / 10
		return s
	}
	a, b := math.Sincos(s.direction.degrees * math.Pi / 180)
	h := d.handle
	x := b*float64(delta.X) + a*float64(delta.Y)
	y := -a*float64(delta.X) + b*float64(delta.Y)
	size := image.Pt(max(1, min(coordinateMax, s.area.Dx()+h.x*int(math.Round(x)))), max(1, min(coordinateMax, s.area.Dy()+h.y*int(math.Round(y)))))
	// An edge stretches in local image coordinates. A corner scales the
	// existing shape, including intentional distortion from earlier edits.
	if h.x != 0 && h.y != 0 && !alt {
		ratio := s.area.Size()
		if shift {
			ratio = source
		}
		byWidth := math.Abs(x)*float64(s.area.Dy()) >= math.Abs(y)*float64(s.area.Dx())
		n := size.Y
		if byWidth {
			n = size.X
		}
		var e error
		size, e = linkedSize(n, byWidth, ratio)
		if e != nil {
			return s
		}
	}
	change := size.Sub(s.area.Size())
	nextCenter := s.point(float64(change.X*h.x)/2, float64(change.Y*h.y)/2)
	s.area = centeredArea(s.area, size).Add(nextCenter.Sub(s.point(0, 0)))
	return s
}

// Render an interactive proxy in bounded time; release replaces it with the
// full-resolution painting plan. Both use the same inverse transform.
func ghostPixels(src []uint32, source image.Point, s sticker, clip image.Rectangle) (image.Rectangle, image.Point, []uint32) {
	proj := project(s.area, s.direction)
	dst := proj.outer.Intersect(clip)
	if dst.Empty() {
		return image.Rectangle{}, image.Point{}, nil
	}
	step := max(1, (max(dst.Dx(), dst.Dy())+699)/700)
	size := image.Pt((dst.Dx()+step-1)/step, (dst.Dy()+step-1)/step)
	pix := make([]uint32, size.X*size.Y)
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			pos := dst.Min.Add(image.Pt(min(dst.Dx()-1, x*step+step/2), min(dst.Dy()-1, y*step+step/2)))
			c := clearPixel
			if box, ok := proj.sourceBox(image.Rectangle{Min: pos, Max: pos.Add(image.Pt(1, 1))}, source.X, source.Y); ok {
				q := middle(box)
				c = src[q.Y*source.X+q.X]
			}
			pix[y*size.X+x] = c
		}
	}
	return dst, size, pix
}

func proportionalZoom(size image.Point, grow bool) (image.Point, error) {
	width := size.X >= size.Y
	n := max(size.X, size.Y)
	if grow {
		n = max(n+1, (n*5+2)/4)
	} else {
		n = max(1, (n*4+2)/5)
	}
	return linkedSize(n, width, size)
}
