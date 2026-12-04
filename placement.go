package main

import (
	"errors"
	"image"
)

// Keep the F6/F7 center fixed even when only a fragment is on screen.
func centeredArea(base image.Rectangle, size image.Point) image.Rectangle {
	origin := base.Min.Add(base.Size().Sub(size).Div(2))
	return image.Rectangle{Min: origin, Max: origin.Add(size)}
}

const coordinateMax = 1<<31 - 1 // Native Win32 pixel dimensions.

func linkedSize(amount int, width bool, source image.Point) (image.Point, error) {
	if amount < 1 || amount > coordinateMax || min(source.X, source.Y) < 1 {
		return image.Point{}, errors.New(tr("크기는 1 이상의 픽셀 수로 입력하세요."))
	}
	result := image.Pt(amount, amount)
	if width {
		result.Y = max(1, (amount*source.Y+source.X/2)/source.X)
	} else {
		result.X = max(1, (amount*source.X+source.Y/2)/source.Y)
	}
	if max(result.X, result.Y) > coordinateMax {
		return image.Point{}, errors.New(tr("Windows가 표현할 수 있는 픽셀 범위를 넘었습니다."))
	}
	return result, nil
}

// Ignore transparent padding while preserving internal holes.
func inkBounds(src image.Image, b image.Rectangle) image.Rectangle {
	if opaque, ok := src.(interface{ Opaque() bool }); ok && opaque.Opaque() {
		return b
	}
	l, t, r, bot := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := src.At(x, y).RGBA()
			if a >= 32768 {
				l = min(l, x)
				t = min(t, y)
				r = max(r, x+1)
				bot = max(bot, y+1)
			}
		}
	}
	if l >= r || t >= bot {
		return b
	}
	return image.Rect(l, t, r, bot)
}

// Source coordinates are half-open. Both endpoint pixels of the mouse drag count.
func sourceSelection(view, source image.Rectangle, a, b image.Point) image.Rectangle {
	if view.Empty() || source.Empty() || !a.In(view) {
		return image.Rectangle{}
	}
	b.X = max(view.Min.X, min(b.X, view.Max.X-1))
	b.Y = max(view.Min.Y, min(b.Y, view.Max.Y-1))
	left, top := min(a.X, b.X)-view.Min.X, min(a.Y, b.Y)-view.Min.Y
	right, bottom := max(a.X, b.X)+1-view.Min.X, max(a.Y, b.Y)+1-view.Min.Y
	return image.Rect(left*source.Dx()/view.Dx(), top*source.Dy()/view.Dy(),
		(right*source.Dx()+view.Dx()-1)/view.Dx(), (bottom*source.Dy()+view.Dy()-1)/view.Dy()).Add(source.Min)
}

type selectedImage struct {
	image.Image
	region image.Rectangle
}

func (s selectedImage) Bounds() image.Rectangle { return s.region }

const clearPixel uint32 = 0xff00ff
const previewInk uint32 = 0x52e2ff

// Use the exact physical cell extents used by buildPlan, including short end cells.
func overlayPixels(p plan, spacing int) []uint32 {
	w, h := p.fit.Dx(), p.fit.Dy()
	pixels := make([]uint32, w*h)
	for y := 0; y < h; y++ {
		maskRow := (y / spacing) * p.cols
		for x := 0; x < w; x++ {
			v := clearPixel
			if p.mask[maskRow+x/spacing] {
				v = previewInk
				if p.monoPreview != 0 {
					v = p.monoPreview
				}
				if p.cellRGB != nil {
					v = p.cellRGB[maskRow+x/spacing]
					if v == clearPixel {
						v ^= 1
					}
				}
			}
			pixels[y*w+x] = v
		}
	}
	return pixels
}

// Ordered dithering uses a fixed pattern, so a transparent or white cell
// stays clear even at the strongest density setting.
var bayer8 = [64]int{
	0, 48, 12, 60, 3, 51, 15, 63, 32, 16, 44, 28, 35, 19, 47, 31,
	8, 56, 4, 52, 11, 59, 7, 55, 40, 24, 36, 20, 43, 27, 39, 23,
	2, 50, 14, 62, 1, 49, 13, 61, 34, 18, 46, 30, 33, 17, 45, 29,
	10, 58, 6, 54, 9, 57, 5, 53, 42, 26, 38, 22, 41, 25, 37, 21,
}

func inkCell(tone, threshold, x, y int, photo bool) bool {
	if photo {
		threshold = max(0, min(254, bayer8[(y%8)*8+x%8]*4+2+threshold-160))
	}
	return tone <= threshold
}
