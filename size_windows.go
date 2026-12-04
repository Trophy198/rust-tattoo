package main

import (
	"image"
	"math"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var sizing struct {
	pending           image.Point
	direction         orientation
	writing, byHeight bool
}

func checked(hwnd uintptr) bool { n, _, _ := sendMsg.Call(hwnd, 0xf0, 0, 0); return n == 1 }
func editText(hwnd uintptr) string {
	var b [96]uint16
	user.NewProc("GetWindowTextW").Call(hwnd, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return strings.TrimSpace(syscall.UTF16ToString(b[:]))
}
func dimension(hwnd uintptr) (int, bool) {
	n, e := strconv.ParseInt(editText(hwnd), 10, 32)
	return int(n), e == nil && n > 0
}
func writeSize(size image.Point) {
	sizing.writing = true
	defer func() { sizing.writing = false }()
	for i, hwnd := range []uintptr{ui.widthEdit, ui.heightEdit} {
		value := ""
		n := []int{size.X, size.Y}[i]
		if n > 0 {
			value = strconv.Itoa(n)
		}
		putText(hwnd, value)
	}
}
func linkEdit(width bool) {
	sizing.byHeight = !width
	if !checked(ui.lock) {
		return
	}
	field, other := ui.widthEdit, ui.heightEdit
	if !width {
		field, other = other, field
	}
	n, ok := dimension(field)
	if !ok {
		return
	}
	size, e := linkedSize(n, width, crop.ink.Size())
	sizing.writing = true
	defer func() { sizing.writing = false }()
	if e != nil {
		putText(other, "")
		return
	}
	if width {
		putText(other, strconv.Itoa(size.Y))
	} else {
		putText(other, strconv.Itoa(size.X))
	}
}
func refreshPlacement() {
	rebuild()
	if game.ready && game.window.valid() {
		showOverlay()
	}
}
func useSize(size image.Point) {
	if size.X < 1 || size.Y < 1 || max(size.X, size.Y) > coordinateMax {
		status(tr("Windows가 표현할 수 있는 양의 픽셀 수를 입력하세요."))
		return
	}
	if game.ready {
		game.area = centeredArea(game.base, size)
	} else {
		sizing.pending = size
	}
	writeSize(size)
	refreshPlacement()
	if game.ready {
		status(tr("크기를 적용했습니다. Rust에서 F7을 누르면 도안이 보입니다."))
	} else {
		status(tr("Rust에서 F7을 누르면 이 크기로 스티커가 열립니다."))
	}
}
func applySize() {
	w, ok := dimension(ui.widthEdit)
	h, ok2 := dimension(ui.heightEdit)
	if !ok || !ok2 {
		status(tr("가로와 세로에 양의 정수를 입력하세요."))
		return
	}
	useSize(image.Pt(w, h))
}
func zoomDesign(grow bool) {
	if !game.ready || !game.window.valid() {
		return
	}
	s, e := proportionalZoom(game.area.Size(), grow)
	if e != nil {
		status(e.Error())
		return
	}
	useSize(s)
}
func fitScreen() {
	if !game.ready {
		status(tr("Rust 화면에서 F7로 스티커를 먼저 여세요."))
		return
	}
	c := middle(game.base)
	bounds := permittedArea()
	if !c.In(bounds) {
		status(tr("도안 중심을 모델 위에 다시 지정하세요."))
		return
	}
	room := image.Pt(2*min(c.X-bounds.Min.X, bounds.Max.X-c.X), 2*min(c.Y-bounds.Min.Y, bounds.Max.Y-c.Y))
	cur := project(game.area, sizing.direction).outer.Size()
	scale := math.Min(float64(room.X)/float64(cur.X), float64(room.Y)/float64(cur.Y))
	useSize(image.Pt(max(1, int(float64(game.area.Dx())*scale)), max(1, int(float64(game.area.Dy())*scale))))
}
func applyAngle() {
	deg, e := strconv.ParseFloat(editText(ui.angle), 64)
	if e != nil || math.IsNaN(deg) || math.IsInf(deg, 0) {
		status(tr("각도를 숫자로 입력하세요. 예: -27.5"))
		return
	}
	setAngle(deg)
}
func rotateBy(delta float64) { setAngle(sizing.direction.degrees + delta) }
func setAngle(deg float64) {
	deg = math.Mod(deg, 360)
	sizing.direction = orientation{deg, checked(ui.flipX), checked(ui.flipY)}
	sizing.writing = true
	putText(ui.angle, strconv.FormatFloat(deg, 'f', -1, 64))
	sizing.writing = false
	refreshPlacement()
	status(tr("방향을 적용했습니다. Rust에서 F7로 확인하세요."))
}
