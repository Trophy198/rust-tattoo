package main

import (
	"image"
	"image/color"
	"testing"
)

func TestUnlimitedSizeAndCrop(t *testing.T) {
	base := image.Rect(-420, 152, -284, 253)
	for _, size := range []image.Point{{6000, 1800}, {3, 12000}, {1, 1}, {coordinateMax, coordinateMax}} {
		r := centeredArea(base, size)
		if r.Size() != size {
			t.Fatal(r)
		}
		d := r.Min.Add(r.Max).Sub(base.Min.Add(base.Max))
		if absInt(d.X) > 1 || absInt(d.Y) > 1 {
			t.Fatal(d)
		}
		src := exampleDesign()
		clip := image.Rect(-410, 170, -297, 240)
		p := colorPlanAt(src, src.Bounds(), project(r, orientation{degrees: 36.5}), clip, 2, referenceInks)
		if len(p.mask) > clip.Dx()*clip.Dy() {
			t.Fatal("allocated virtual canvas")
		}
	}
	for _, c := range []struct {
		n     int
		width bool
		want  image.Point
	}{{6000, true, image.Pt(6000, 9000)}, {99, false, image.Pt(66, 99)}} {
		s, e := linkedSize(c.n, c.width, image.Pt(2, 3))
		if e != nil || s != c.want {
			t.Fatal(s, e)
		}
	}
	img := image.NewNRGBA(image.Rect(-2, -1, 5, 9))
	img.SetNRGBA(1, 2, color.NRGBA{A: 255})
	img.SetNRGBA(3, 6, color.NRGBA{A: 180})
	if inkBounds(img, img.Bounds()) != image.Rect(1, 2, 4, 7) {
		t.Fatal("alpha margins")
	}
}
func TestRotationReflectionAndClip(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i := 0; i < 6; i++ {
		r, g, b := channels(referenceInks[i])
		img.SetNRGBA(i%3, i/3, color.NRGBA{uint8(r), uint8(g), uint8(b), 255})
	}
	for _, tc := range []struct {
		o    orientation
		want []int
	}{{orientation{}, []int{0, 1, 2, 3, 4, 5}}, {orientation{mirrorX: true}, []int{2, 1, 0, 5, 4, 3}}, {orientation{mirrorY: true}, []int{3, 4, 5, 0, 1, 2}}, {orientation{degrees: 90}, []int{3, 0, 4, 1, 5, 2}}, {orientation{degrees: -90}, []int{2, 5, 1, 4, 0, 3}}, {orientation{degrees: 180}, []int{5, 4, 3, 2, 1, 0}}} {
		full := project(image.Rect(8, 11, 11, 13), tc.o)
		p := colorPlanAt(img, img.Bounds(), full, full.outer, 1, referenceInks)
		for i, id := range tc.want {
			if p.cellRGB[i] != referenceInks[id] {
				t.Fatalf("%+v at %d: %x want %x", tc.o, i, p.cellRGB[i], referenceInks[id])
			}
		}
	}
	for _, deg := range []float64{0, 27.5, 90, -153.1} {
		s := sticker{image.Rect(-200, 25, 350, 185), orientation{deg, true, false}}
		full := project(s.area, s.direction)
		p := colorPlanAt(img, img.Bounds(), full, full.outer, 1, referenceInks)
		clip := image.Rect(-55, 42, 48, 103)
		cut := colorPlanAt(img, img.Bounds(), full, clip, 1, referenceInks)
		for y := cut.fit.Min.Y; y < cut.fit.Max.Y; y++ {
			for x := cut.fit.Min.X; x < cut.fit.Max.X; x++ {
				i := (y-cut.fit.Min.Y)*cut.cols + x - cut.fit.Min.X
				j := (y-p.fit.Min.Y)*p.cols + x - p.fit.Min.X
				if p.cellRGB[j] != cut.cellRGB[i] || cut.mask[i] != p.mask[j] {
					t.Fatal("clipping changed scale")
				}
			}
		}
	}
}
func TestStickerTransforms(t *testing.T) {
	s := sticker{image.Rect(100, 100, 300, 200), orientation{}}
	move := stickerDrag{s, image.Pt(135, 120), dragMove, handle{}}
	if a := move.at(image.Pt(95, 180), s.area.Size(), false, false); a.area != s.area.Add(image.Pt(-40, 60)) {
		t.Fatal(a)
	}
	for _, c := range []struct {
		h     handle
		delta image.Point
		want  image.Point
	}{{handle{1, 0}, image.Pt(110, 40), image.Pt(310, 100)}, {handle{0, 1}, image.Pt(23, 4300), image.Pt(200, 4400)}, {handle{1, 1}, image.Pt(140, 10), image.Pt(340, 170)}} {
		anchor := s.knob(c.h)
		d := stickerDrag{s, anchor, dragResize, c.h}
		out := d.at(anchor.Add(c.delta), s.area.Size(), false, false)
		if out.area.Size() != c.want {
			t.Fatal(out)
		}
		opp := handle{-c.h.x, -c.h.y}
		if out.knob(opp) != s.knob(opp) {
			t.Fatal("moving opposite handle", out)
		}
	}
	d := stickerDrag{s, s.rotateKnob(25), dragTurn, handle{}}
	if out := d.at(image.Pt(275, 150), s.area.Size(), false, false); out.direction.degrees != 90 {
		t.Fatal(out)
	}
	src := []uint32{1, 2, 3, 4, 5, 6}
	st := sticker{image.Rect(0, 0, 3, 2), orientation{degrees: 90}}
	_, _, pix := ghostPixels(src, image.Pt(3, 2), st, project(st.area, st.direction).outer)
	want := []uint32{4, 1, 5, 2, 6, 3}
	for i := range pix {
		if pix[i] != want[i] {
			t.Fatal(pix)
		}
	}
}

func TestDistortedStickerKeepsShapeOnCornerAndWheel(t *testing.T) {
	for _, degrees := range []float64{0, 90, -32} {
		source := image.Pt(200, 100)
		s := sticker{image.Rect(20, 40, 420, 140), orientation{degrees: degrees}}
		for _, tc := range []struct {
			h          handle
			dx, dy     int
			alt, shift bool
			want       image.Point
		}{
			{handle{1, 0}, 50, 20, false, false, image.Pt(450, 100)},
			{handle{0, 1}, 20, 50, false, false, image.Pt(400, 150)},
			{handle{1, 1}, 200, 5, false, false, image.Pt(600, 150)},
			{handle{1, 1}, 200, 5, false, true, image.Pt(600, 300)},
			{handle{1, 1}, 200, 35, true, false, image.Pt(600, 135)},
		} {
			anchor := s.knob(tc.h)
			delta := s.point(float64(tc.dx), float64(tc.dy)).Sub(s.point(0, 0))
			got := (stickerDrag{s, anchor, dragResize, tc.h}).at(anchor.Add(delta), source, tc.alt, tc.shift)
			err := got.area.Size().Sub(tc.want)
			if absInt(err.X) > 1 || absInt(err.Y) > 1 {
				t.Fatal(degrees, tc, got)
			}
			opp := handle{-tc.h.x, -tc.h.y}
			offset := s.knob(opp).Sub(got.knob(opp))
			if absInt(offset.X) > 1 || absInt(offset.Y) > 1 {
				t.Fatal("anchor", offset)
			}
		}
		size, err := proportionalZoom(s.area.Size(), true)
		if err != nil || size != image.Pt(500, 125) {
			t.Fatal(size, err)
		}
	}
}
