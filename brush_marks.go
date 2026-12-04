package main

import (
	"errors"
	"fmt"
	"image"
)

var brushNames = [3]string{"SIZE", "SPACING", "OPACITY"}

type brushMarks struct {
	panel    brushPanel
	labels   [3]image.Rectangle
	labelInk [3][]uint64
}

// The user marks both ends of SIZE and the center of the OPACITY number.
// Use the actual track width and line pitch of this editor, independently
// of the automatic detector's field proportions or UI colours.
func measureMarkedBrush(f screenFrame, left, right, number image.Point) (*brushMarks, error) {
	if !left.In(f.bounds) || !right.In(f.bounds) || !number.In(f.bounds) {
		return nil, errors.New(tr("오른쪽 BRUSH 안에서 세 위치를 다시 지정하세요."))
	}
	width := right.X - left.X + 1
	y := (left.Y + right.Y) / 2
	height := number.Y - y
	if width < 12 || height < 12 || absInt(right.Y-left.Y) > max(3, height/8) {
		return nil, errors.New(tr("SIZE 막대 양끝은 같은 높이로, 세 번째 점은 아래 OPACITY 숫자 가운데로 지정하세요."))
	}
	halfH := max(3, height*14/100)
	halfW := min(width/4, max(6, height*33/100))
	if number.X <= right.X {
		return nil, errors.New(tr("세 번째 점을 OPACITY 숫자 가운데에 지정하세요."))
	}
	halfW = min(halfW, max(4, number.X-right.X-2))
	marks := new(brushMarks)
	for i := range marks.panel {
		cy := y + (height*i+1)/2
		row := brushRow{track: image.Rect(left.X, cy-halfH, right.X+1, cy+halfH+1), value: image.Rect(number.X-halfW, cy-halfH, number.X+halfW+1, cy+halfH+1)}
		if !row.track.In(f.bounds) || len(fieldSignature(f, row.value)) == 0 {
			return nil, fmt.Errorf(tr("%s 숫자를 읽지 못했습니다. 세 번째 점은 OPACITY 막대 오른쪽에 표시된 숫자 가운데입니다."), brushNames[i])
		}
		marks.panel[i] = row
		label := image.Rect(left.X-3*width/4, cy-halfH, left.X-3, cy+halfH+1).Intersect(f.bounds)
		marks.labels[i] = label
		if !label.Empty() {
			marks.labelInk[i] = fieldSignature(f, label)
		}
	}
	return marks, nil
}

func (m *brushMarks) visible(f screenFrame) bool {
	for i, r := range m.panel {
		if !r.track.In(f.bounds) || len(fieldSignature(f, r.value)) == 0 {
			return false
		}
		if ref := m.labelInk[i]; len(ref) > 0 && !sameValue(ref, fieldSignature(f, m.labels[i])) {
			return false
		}
	}
	return true
}
