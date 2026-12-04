package main

import "image"

// In a partly filled slider the empty track can have almost the same colour
// as the readout. Find the outer edges of the entire strip before splitting it.
func brushTrackPixel(c uint32, neutral bool) bool {
	r, g, b := channels(c)
	if neutral {
		return g >= 40 && g <= 198 && max(r, g, b)-min(r, g, b) <= 12
	}
	return g >= 40 && g <= 198 && g >= r && g-b >= 12 && r-b >= 3
}

func brushFromTracks(f screenFrame, neutral bool) (brushPanel, bool) {
	var rows []brushRow
	for y := f.bounds.Min.Y; y < f.bounds.Max.Y; y += max(2, f.bounds.Dy()/500) {
		for x := f.bounds.Min.X; x < f.bounds.Max.X; {
			if !brushTrackPixel(f.at(image.Pt(x, y)), neutral) {
				x++
				continue
			}
			left := x
			for x < f.bounds.Max.X && brushTrackPixel(f.at(image.Pt(x, y)), neutral) {
				x++
			}
			width := x - left
			if width < 42 {
				continue
			}
			right := x
			// Sample the margin to the right of the digits. The upper and
			// lower bands are uninterrupted even when the text splits a scanline.
			outer := right - max(2, width/80)
			top, bottom := y, y+1
			for top > f.bounds.Min.Y && brushTrackPixel(f.at(image.Pt(outer, top-1)), neutral) {
				top--
			}
			for bottom < f.bounds.Max.Y && brushTrackPixel(f.at(image.Pt(outer, bottom)), neutral) {
				bottom++
			}
			h := bottom - top
			if h < 6 || width*10 < 74*h || width*10 > 92*h {
				continue
			}
			split := right - (width*24+50)/100
			track := image.Rect(left, top, split, bottom)
			value := image.Rect(split+2, top+1, right-1, bottom-1)
			row := brushRow{track, value}
			duplicate := false
			for _, seen := range rows {
				if seen.value.Overlaps(value) {
					duplicate = true
					break
				}
			}
			if duplicate || len(fieldSignature(f, value)) == 0 {
				continue
			}
			label := image.Rect(left-5*h, top+1, left-h/3, bottom-1).Intersect(f.bounds)
			if len(fieldSignature(f, label)) == 0 {
				continue
			}
			rows = append(rows, row)
		}
	}
	panel, err := groupBrushRows(rows)
	return panel, err == nil
}
