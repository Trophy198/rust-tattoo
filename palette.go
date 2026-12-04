package main

import (
	"image"
)

// Row-major colours sampled from the supplied editor image. These identify
// the layout and power the offline preview. Live plans use the captured colours.
var referenceInks = [32]uint32{
	0x25252a, 0x76797b, 0xbbbfbe, 0x4e3220, 0x6e382b, 0xa2572d, 0xc09761, 0x6f2b60,
	0x6d1826, 0x9d2927, 0xd33432, 0xdf573e, 0xdf712e, 0xe79939, 0xeebd48, 0xf6e24d,
	0xd2df55, 0x97c75e, 0x59a856, 0x347339, 0x2d5234, 0x5cc3aa, 0x3d878f, 0x58bbcd,
	0x7bc4f9, 0x3563c7, 0x223073, 0x3f3092, 0x634aa0, 0x9c70c9, 0xba3893, 0xca6c93,
}

type screenFrame struct {
	bounds image.Rectangle
	pixels []uint32
}

func (f screenFrame) at(p image.Point) uint32 {
	return f.pixels[(p.Y-f.bounds.Min.Y)*f.bounds.Dx()+p.X-f.bounds.Min.X] & 0xffffff
}
func channels(c uint32) (int, int, int) { return int(c >> 16 & 255), int(c >> 8 & 255), int(c & 255) }
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
func distanceRGB(a, b uint32) int {
	r, g, bl := channels(a)
	r2, g2, b2 := channels(b)
	return max(absInt(r-r2), absInt(g-g2), absInt(bl-b2))
}
func middle(r image.Rectangle) image.Point { return r.Min.Add(r.Size().Div(2)) }

type inkGrid struct {
	colors [32]uint32
	cells  [32]image.Rectangle
	bounds image.Rectangle
}

var errGrid = messageError("컬러 자동 선택에 필요한 COLOUR 4×8 색판을 읽지 못했습니다. 오른쪽 색판을 펼친 뒤 F8을 누르세요.")

// Locate the flat interior of a swatch. Take the median across three chords
// so that a cursor or a small compression artefact does not shorten an edge.
func (f screenFrame) span(p, axis image.Point, c uint32) (int, int) {
	lo, hi := p, p
	for q := lo.Sub(axis); q.In(f.bounds) && distanceRGB(f.at(q), c) <= 15; q = q.Sub(axis) {
		lo = q
	}
	for q := hi.Add(axis); q.In(f.bounds) && distanceRGB(f.at(q), c) <= 15; q = q.Add(axis) {
		hi = q
	}
	if axis.X != 0 {
		return lo.X, hi.X + 1
	}
	return lo.Y, hi.Y + 1
}
func median(a, b, c int) int { return max(min(a, b), min(max(a, b), c)) }
func (f screenFrame) tile(p image.Point) image.Rectangle {
	if !p.In(f.bounds) {
		return image.Rectangle{}
	}
	c := f.at(p)
	x0, x1 := f.span(p, image.Pt(1, 0), c)
	y0, y1 := f.span(p, image.Pt(0, 1), c)
	dx, dy := (x1-x0)/5, (y1-y0)/5
	xa, xb := f.span(image.Pt(p.X, max(y0, p.Y-dy)), image.Pt(1, 0), c)
	xc, xd := f.span(image.Pt(p.X, min(y1-1, p.Y+dy)), image.Pt(1, 0), c)
	ya, yb := f.span(image.Pt(max(x0, p.X-dx), p.Y), image.Pt(0, 1), c)
	yc, yd := f.span(image.Pt(min(x1-1, p.X+dx), p.Y), image.Pt(0, 1), c)
	return image.Rect(median(x0, xa, xc), median(y0, ya, yc), median(x1, xb, xd), median(y1, yb, yd))
}

// Compare swatch hues after fitting a common brightness multiplier. The
// displayed values are retained for choosing the nearest actual ink.
func peak(c uint32) int { r, g, b := channels(c); return max(r, g, b) }
func shade(rgb uint32, num, den int) uint32 {
	r, g, b := channels(rgb)
	return uint32(min(255, r*num/den)<<16 | min(255, g*num/den)<<8 | min(255, b*num/den))
}

var anchorIDs = [...]int{15, 25, 21}

func plausibleAnchor(c uint32, id int) bool {
	ref := referenceInks[id]
	num, den := peak(c), peak(ref)
	return num*100 >= den*50 && num*100 <= den*150 && distanceRGB(c, shade(ref, num, den)) < 38
}
func measureGrid(f screenFrame, anchor image.Rectangle, id int) (inkGrid, bool) {
	var grid inkGrid
	c := middle(anchor)
	left := f.tile(c.Sub(image.Pt(anchor.Dx()+2, 0)))
	below := f.tile(c.Add(image.Pt(0, anchor.Dy()+2)))
	if left.Empty() || below.Empty() {
		return grid, false
	}
	dx, dy := c.X-middle(left).X, middle(below).Y-c.Y
	if dx < 10 || dy < 7 || absInt(dx-anchor.Dx()) > max(8, dx/5) || absInt(dy-anchor.Dy()) > max(8, dy/4) {
		return grid, false
	}
	gain, refPeak := peak(f.at(c)), peak(referenceInks[id])
	matches := 0
	for i, ref := range referenceInks {
		p := c.Add(image.Pt((i%4-id%4)*dx, (i/4-id/4)*dy))
		ref = shade(ref, gain, refPeak)
		if !p.In(f.bounds) || distanceRGB(f.at(p), ref) > 106 {
			return grid, false
		}
		cell := f.tile(p)
		if cell.Dx()*3 < dx*2 || cell.Dx()*4 > dx*5 || cell.Dy()*3 < dy*2 || cell.Dy()*4 > dy*5 {
			return grid, false
		}
		color := f.at(middle(cell))
		if distanceRGB(color, ref) < 64 {
			matches++
		}
		grid.colors[i], grid.cells[i] = color, cell
		grid.bounds = grid.bounds.Union(cell)
	}
	return grid, matches >= 28
}
func detectGrid(f screenFrame) (inkGrid, error) {
	var found inkGrid
	var tried []image.Rectangle
	stride := max(3, f.bounds.Dy()/240)
	for y := f.bounds.Min.Y + 1; y < f.bounds.Max.Y; y += stride {
		for x := f.bounds.Min.X + 1; x < f.bounds.Max.X; x += 3 {
			p := image.Pt(x, y)
			clr := f.at(p)
			if !plausibleAnchor(clr, 15) && !plausibleAnchor(clr, 25) && !plausibleAnchor(clr, 21) {
				continue
			}
			skipped := false
			for _, known := range tried {
				if p.In(known) {
					x = known.Max.X - 1
					skipped = true
					break
				}
			}
			if skipped {
				continue
			}
			x0, x1 := f.span(p, image.Pt(1, 0), clr)
			x = x1 - 1
			if x1-x0 < 14 {
				continue
			}
			rect := f.tile(image.Pt((x0+x1)/2, y))
			if rect.Dy() < 8 || rect.Dx() < rect.Dy() || rect.Dx() > 4*rect.Dy() {
				continue
			}
			// Cache only reasonably palette-like tiles, not arbitrary scene textures.
			if len(tried) < 192 {
				tried = append(tried, rect)
			}
			for _, id := range anchorIDs {
				if !plausibleAnchor(clr, id) {
					continue
				}
				grid, ok := measureGrid(f, rect, id)
				if !ok {
					continue
				}
				if !found.bounds.Empty() && !grid.bounds.Overlaps(found.bounds) {
					return inkGrid{}, errGrid
				}
				found = grid
				break
			}
		}
	}
	if found.bounds.Empty() {
		return found, errGrid
	}
	return found, nil
}
func (g inkGrid) matches(f screenFrame, hovered int) bool {
	for i, cell := range g.cells {
		if !cell.In(f.bounds) {
			return false
		}
		p := middle(cell)
		var delta [3]int
		for j, offset := range []int{-1, 0, 1} {
			delta[j] = distanceRGB(f.at(p.Add(image.Pt(offset*cell.Dx()/5, 0))), g.colors[i])
		}
		limit := 26
		if i == hovered {
			limit = 64
		}
		if median(delta[0], delta[1], delta[2]) > limit {
			return false
		}
	}
	return true
}

// The active colour has a light outline on all four sides. Test away from
// corners and from the cursor, after it has returned to the tattoo area.
func (g inkGrid) selected(f screenFrame, id int) bool {
	cell := g.cells[id]
	mid := middle(cell)
	maxInk := 0
	for _, v := range g.colors {
		maxInk = max(maxInk, peak(v))
	}
	whiteBorder := func(pixel uint32) bool {
		r, g, b := channels(pixel)
		return min(r, g, b) >= min(218, maxInk*90/100) && max(r, g, b)-min(r, g, b) < 25
	}
	sides := 0
	for side := 0; side < 4; side++ {
		hits := 0
		for t := -1; t <= 1; t++ {
			for d := -max(4, cell.Dy()/8); d <= max(4, cell.Dy()/8); d++ {
				var p image.Point
				switch side {
				case 0:
					p = image.Pt(mid.X+t*cell.Dx()/5, cell.Min.Y+d)
				case 1:
					p = image.Pt(mid.X+t*cell.Dx()/5, cell.Max.Y-1+d)
				case 2:
					p = image.Pt(cell.Min.X+d, mid.Y+t*cell.Dy()/5)
				case 3:
					p = image.Pt(cell.Max.X-1+d, mid.Y+t*cell.Dy()/5)
				}
				if p.In(f.bounds) && whiteBorder(f.at(p)) && distanceRGB(f.at(p), g.colors[id]) > max(12, maxInk*11/100) {
					hits++
					break
				}
			}
		}
		if hits >= 2 {
			sides++
		}
	}
	return sides == 4
}
