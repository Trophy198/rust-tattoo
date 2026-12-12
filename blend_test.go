package main

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
)

func withBlend(t *testing.T, percent int) {
	t.Helper()
	old := colorBlend
	colorBlend = percent
	t.Cleanup(func() { colorBlend = old })
}

func flat(rgb uint32, w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	r, g, b := channels(rgb)
	for i := 0; i < w*h; i++ {
		img.SetNRGBA(i%w, i/w, color.NRGBA{uint8(r), uint8(g), uint8(b), 255})
	}
	return img
}

// The colour a viewer sees when the cells merge: their mean in linear light.
func meanLab(cells []uint32) lab {
	var r, g, b float64
	for _, c := range cells {
		ri, gi, bi := channels(c)
		r, g, b = r+linearSRGB[ri], g+linearSRGB[gi], b+linearSRGB[bi]
	}
	n := float64(len(cells))
	r, g, b = r/n, g/n, b/n
	l := math.Cbrt(.4122214708*r + .5363325363*g + .0514459929*b)
	m := math.Cbrt(.2119034982*r + .6806995451*g + .1073969566*b)
	s := math.Cbrt(.0883024619*r + .2817188376*g + .6299787005*b)
	return lab{.2104542553*l + .793617785*m - .0040720468*s, 1.9779984951*l - 2.428592205*m + .4505937099*s, .0259040371*l + .7827717662*m - .808675766*s}
}
func labDistance(p, q lab) float64 {
	return math.Sqrt((p.l-q.l)*(p.l-q.l) + (p.a-q.a)*(p.a-q.a) + (p.b-q.b)*(p.b-q.b))
}
func inksUsed(p plan) []int {
	var ids []int
	for _, pass := range p.passes {
		ids = append(ids, pass.id)
	}
	return ids
}

// Skin tones fall between the tan, the browns and the light grey. One ink
// misses them, and a mixture comes much closer.
func TestBlendReachesInBetweenTones(t *testing.T) {
	area := image.Rect(0, 0, 60, 60)
	for _, tone := range []uint32{0xd9a27c, 0xb97c55, 0xe3b08c, 0xc98f6b, 0x8d5a3c} {
		want := toLab(tone)
		img := flat(tone, 60, 60)
		withBlend(t, 0)
		single := colorPlan(img, img.Bounds(), area, 1, referenceInks)
		if len(single.passes) != 1 {
			t.Fatalf("#%06x: unblended plan uses %v", tone, inksUsed(single))
		}
		miss := labDistance(meanLab(single.cellRGB), want)
		// The low level may leave a flat area alone and must not make it worse.
		for percent, share := range map[int]float64{blendValues[1]: 1, blendValues[2]: 0.6} {
			withBlend(t, percent)
			mixed := colorPlan(img, img.Bounds(), area, 1, referenceInks)
			if got := labDistance(meanLab(mixed.cellRGB), want); got > miss*share+1e-9 {
				t.Errorf("#%06x at %d%%: error %.4f with inks %v, one ink gives %.4f", tone, percent, got, inksUsed(mixed), miss)
			}
			if again := colorPlan(img, img.Bounds(), area, 1, referenceInks); !slices.Equal(again.cellRGB, mixed.cellRGB) {
				t.Fatalf("#%06x at %d%%: plan is not repeatable", tone, percent)
			}
		}
	}
}

// A design drawn in the inks themselves has nothing to mix.
func TestBlendKeepsExactInks(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 64; x++ {
			r, g, b := channels(referenceInks[(x/8+y/10*8)%32])
			img.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	area := image.Rect(0, 0, 64, 40)
	plain := colorPlan(img, img.Bounds(), area, 1, referenceInks)
	withBlend(t, 75)
	mixed := colorPlan(img, img.Bounds(), area, 1, referenceInks)
	if !slices.Equal(plain.cellRGB, mixed.cellRGB) || plain.ticks != mixed.ticks {
		t.Fatal("blending changed a design made of exact inks")
	}
}

// No mixture is lighter than the lightest ink or darker than the darkest.
// Such areas stay one flat ink, and white does not pick up yellow specks.
func TestBlendLeavesUnreachableTonesFlat(t *testing.T) {
	withBlend(t, 75)
	area := image.Rect(0, 0, 48, 48)
	for tone, ink := range map[uint32]int{0xffffff: 2, 0xf8f8f8: 2, 0xe6e6e6: 2, 0x000000: 0, 0x101012: 0} {
		img := flat(tone, 48, 48)
		p := colorPlan(img, img.Bounds(), area, 1, referenceInks)
		if got := inksUsed(p); len(got) != 1 || got[0] != ink {
			t.Errorf("#%06x used inks %v, want only %d", tone, got, ink)
		}
	}
	// Pale skin stays mostly light grey. A warm ink may be mixed in to tint
	// it, but never the pure yellows, which made faces yellow before.
	for _, tone := range []uint32{0xf8e8d8, 0xf8e0d0, 0xffd5b5} {
		img := flat(tone, 48, 48)
		p := colorPlan(img, img.Bounds(), area, 1, referenceInks)
		grey := 0
		for _, c := range p.cellRGB {
			if c == referenceInks[2] {
				grey++
			}
			if c == referenceInks[15] || c == referenceInks[16] {
				t.Fatalf("#%06x used a pure yellow ink", tone)
			}
		}
		if grey*2 < len(p.cellRGB) {
			t.Errorf("#%06x is only %d%% light grey, inks %v", tone, grey*100/len(p.cellRGB), inksUsed(p))
		}
		flatGrey := labDistance(toLab(referenceInks[2]), toLab(tone))
		if got := labDistance(meanLab(p.cellRGB), toLab(tone)); got > flatGrey {
			t.Errorf("#%06x: mixture misses by %.4f, plain light grey by %.4f", tone, got, flatGrey)
		}
	}
}

// Transparent cells stay empty, and a small window onto a huge rotated
// design does not size the blender by the whole design.
func TestBlendWithHolesRotationAndClip(t *testing.T) {
	withBlend(t, 75)
	img := flat(0xd9a27c, 40, 40)
	for y := 10; y < 30; y++ {
		for x := 10; x < 30; x++ {
			img.SetNRGBA(x, y, color.NRGBA{})
		}
	}
	area := image.Rect(0, 0, 40, 40)
	p := colorPlan(img, img.Bounds(), area, 1, referenceInks)
	for y := 0; y < p.rows; y++ {
		for x := 0; x < p.cols; x++ {
			if hole := x >= 10 && x < 30 && y >= 10 && y < 30; p.mask[y*p.cols+x] == hole {
				t.Fatal("wrong cell at", x, y)
			}
		}
	}
	base := image.Rect(-420, 152, -284, 253)
	clip := image.Rect(-410, 170, -297, 240)
	src := exampleDesign()
	for _, size := range []image.Point{{6000, 1800}, {coordinateMax, coordinateMax}} {
		big := colorPlanAt(src, src.Bounds(), project(centeredArea(base, size), orientation{degrees: 36.5}), clip, 2, referenceInks)
		if len(big.mask) > clip.Dx()*clip.Dy() {
			t.Fatal("allocated virtual canvas")
		}
	}
}
