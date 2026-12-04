package main

import (
	"errors"
	"image"
	"unsafe"
)

func capturePixels(r image.Rectangle) (screenFrame, error) {
	fail := errors.New(tr("게임 화면 색상을 읽지 못했습니다. Rust를 창 모드 또는 테두리 없는 창으로 열어 주세요."))
	w, h := r.Dx(), r.Dy()
	if r.Empty() || int64(w)*int64(h) > 36_000_000 || !r.In(virtualScreen()) {
		return screenFrame{}, fail
	}
	dc, _, _ := user.NewProc("GetDC").Call(0)
	if dc == 0 {
		return screenFrame{}, fail
	}
	defer user.NewProc("ReleaseDC").Call(0, dc)
	mem, _, _ := gdi.NewProc("CreateCompatibleDC").Call(dc)
	if mem == 0 {
		return screenFrame{}, fail
	}
	defer gdi.NewProc("DeleteDC").Call(mem)
	bmp, _, _ := gdi.NewProc("CreateCompatibleBitmap").Call(dc, uintptr(w), uintptr(h))
	if bmp == 0 {
		return screenFrame{}, fail
	}
	defer gdi.NewProc("DeleteObject").Call(bmp)
	old, _, _ := gdi.NewProc("SelectObject").Call(mem, bmp)
	if old == 0 || old == ^uintptr(0) {
		return screenFrame{}, fail
	}
	ok, _, _ := gdi.NewProc("BitBlt").Call(mem, 0, 0, uintptr(w), uintptr(h), dc, uintptr(r.Min.X), uintptr(r.Min.Y), 0x00cc0020|0x40000000)
	gdi.NewProc("SelectObject").Call(mem, old)
	if ok == 0 {
		return screenFrame{}, fail
	}
	f := screenFrame{r, make([]uint32, w*h)}
	info := bitmapInfo{size: 40, width: int32(w), height: -int32(h), planes: 1, bits: 32}
	n, _, _ := gdi.NewProc("GetDIBits").Call(dc, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&f.pixels[0])), uintptr(unsafe.Pointer(&info)), 0)
	if n != uintptr(h) {
		return screenFrame{}, fail
	}
	return f, nil
}
func editorPanelBounds(t targetWindow) image.Rectangle {
	r := t.bounds
	r.Min.X += r.Dx() / 2
	return r.Intersect(virtualScreen())
}
func readEditor(t targetWindow, inks, brush bool) (editorLayout, error) {
	if !t.valid() {
		return editorLayout{}, errors.New(tr("Rust 문신 편집기 창으로 돌아가세요."))
	}
	frame, e := capturePixels(editorPanelBounds(t))
	if e != nil {
		return editorLayout{}, e
	}
	layout := inspectEditor(frame, t.bounds, inks, brush, savedBrush(t))
	return layout, layout.required(inks, brush)
}

type gamePalette struct {
	target targetWindow
	grid   inkGrid
}

func (p gamePalette) canPick(pt image.Point) bool {
	return p.target.valid() && windowAt(pt) == p.target.hwnd
}
func (p gamePalette) check(id int, selection bool) (bool, error) {
	r := p.grid.bounds.Inset(-max(9, p.grid.cells[id].Dy()/7)).Intersect(p.target.bounds)
	f, err := capturePixels(r)
	if err != nil {
		return false, err
	}
	hovered := -1
	if !selection {
		hovered = id
	}
	if !p.grid.matches(f, hovered) {
		return false, errGrid
	}
	return !selection || p.grid.selected(f, id), nil
}

type gameBrush struct {
	target targetWindow
	panel  brushPanel
}

func (p gameBrush) canAdjust(pt image.Point) bool {
	if !p.target.valid() || windowAt(pt) != p.target.hwnd {
		return false
	}
	for _, r := range p.panel {
		if pt.In(r.track) {
			return true
		}
	}
	return false
}
func (p gameBrush) read(row brushRow) ([]uint64, error) {
	if !p.target.valid() {
		return nil, errors.New(tr("Rust 창이 바뀌어 브러시 설정을 중단했습니다."))
	}
	frame, e := capturePixels(row.value)
	if e != nil {
		return nil, e
	}
	v := fieldSignature(frame, row.value)
	if len(v) == 0 {
		return nil, errBrushValue
	}
	return v, nil
}
