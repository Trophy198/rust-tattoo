package main

import (
	"fmt"
	"image"
	"time"
	"unsafe"
)

var hud struct {
	window uintptr
	rect   image.Rectangle
	text   string
}

func plannedDuration() jobEstimate {
	return estimateJob(ui.plan.ticks, interval(), checked(ui.brush), ui.brushChoice.opacity)
}
func timeBadge(dc uintptr, box image.Rectangle, s string) {
	if box.Empty() {
		return
	}
	r := rect32{int32(box.Min.X), int32(box.Min.Y), int32(box.Max.X), int32(box.Max.Y)}
	fill(dc, r, 0x292621)
	old, _, _ := gdi.NewProc("SelectObject").Call(dc, ui.font)
	gdi.NewProc("SetTextColor").Call(dc, 0xf8f8f8)
	gdi.NewProc("SetBkMode").Call(dc, 1)
	r.Left += int32(scale(8))
	r.Right -= int32(scale(6))
	user.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(wide(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x24|0x8000) // single line, centered vertically, ellipsis
	gdi.NewProc("SelectObject").Call(dc, old)
}
func stickerTimeBadge(dc uintptr, s sticker) {
	bounds := project(s.area, s.direction).outer.Intersect(editor.view)
	if bounds.Empty() {
		return
	}
	view := editor.view.Size()
	width, height := min(scale(230), view.X), min(scale(26), view.Y)
	x := max(0, min(bounds.Min.X-editor.view.Min.X, view.X-width))
	y := bounds.Max.Y - editor.view.Min.Y + scale(10)
	if y+height > view.Y {
		y = max(0, bounds.Min.Y-editor.view.Min.Y-height-scale(10))
	}
	label := tr("예상 총시간  ") + durationText(plannedDuration().total())
	if editor.active != nil {
		label = tr("놓으면 예상 시간 갱신")
	}
	timeBadge(dc, image.Rect(x, y, x+width, y+height), label)
}
func hideRunHUD() {
	if hud.window != 0 {
		user.NewProc("ShowWindow").Call(hud.window, 0)
	}
	hud.text = ""
	hud.rect = image.Rectangle{}
}
func showRunHUD(s string) { showWindowHUD(s, game.window, permittedArea()) }
func showWindowHUD(s string, target targetWindow, model image.Rectangle) {
	if hud.window == 0 {
		name := wide("RustTattooPreview")
		hud.window, _, _ = createWindow.Call(0x80000|0x20|0x80|0x08000000, uintptr(unsafe.Pointer(name)), 0, 0x80000000, 0, 0, 1, 1, 0, 0, ui.instance, 0)
		if hud.window == 0 {
			return
		}
		ok, _, _ := user.NewProc("SetLayeredWindowAttributes").Call(hud.window, 0, 232, 2)
		if ok == 0 {
			user.NewProc("DestroyWindow").Call(hud.window)
			hud.window = 0
			return
		}
	}
	// The toolbar is above the writable model area, away from both panel reads
	// and the stroke coordinates. Never take foreground focus.
	header := target.bounds.Intersect(virtualScreen())
	header.Max.Y = min(header.Max.Y, model.Min.Y)
	header.Max.X = min(header.Max.X, model.Max.X)
	h := min(scale(27), header.Dy())
	w := min(scale(490), header.Dx())
	if w < scale(120) || h < scale(16) {
		hideRunHUD()
		return
	}
	pos := image.Pt(header.Min.X, header.Min.Y)
	r := image.Rectangle{Min: pos, Max: pos.Add(image.Pt(w, h))}
	if r == hud.rect && s == hud.text {
		return
	}
	hud.text = s
	if r != hud.rect {
		hud.rect = r
		user.NewProc("SetWindowPos").Call(hud.window, ^uintptr(0), uintptr(pos.X), uintptr(pos.Y), uintptr(w), uintptr(h), 0x10|0x40)
	}
	user.NewProc("InvalidateRect").Call(hud.window, 0, 0)
}
func reportProgress(r *drawingRun, now time.Time) {
	c := &game.clock
	if now.Before(c.nextReport) {
		return
	}
	c.nextReport = now.Add(350 * time.Millisecond)
	pct := min(99, 100*(c.priorEvents+r.completed)/max(1, c.priorEvents+c.inkEvents+c.brushEvents))
	label := tr("그리는 중")
	switch {
	case now.Before(c.start):
		label = tr("시작 대기")
	case r.brush != nil:
		label = tr("브러시 조절")
	case r.tour != nil:
		label = tr("테두리 확인")
	case r.colors != nil:
		label = fmt.Sprintf(tr("잉크 %d/%d"), min(r.colors.index+1, len(r.colors.layers)), len(r.colors.layers))
	}
	s := fmt.Sprintf(tr("%s · %d%% · 남은 시간 %s"), label, pct, durationText(c.remaining(now, r.completed, r.brush != nil)))
	status(s + tr("   F10 / Esc 중단"))
	showRunHUD(s)
}
