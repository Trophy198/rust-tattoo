package main

import (
	"image"
	"syscall"
	"unsafe"
)

const overlayTimer = 2

var overlay struct {
	window  uintptr
	visible bool
	pixels  []uint32
	size    image.Point
	art     image.Rectangle
}

func hideOverlay() {
	if !overlay.visible {
		return
	}
	overlay.visible = false
	if editor.active != nil {
		editor.active = nil
		user.NewProc("ReleaseCapture").Call()
	}
	if editor.window != 0 {
		user.NewProc("ShowWindow").Call(editor.window, 0)
	}
	user.NewProc("KillTimer").Call(ui.window, overlayTimer)
	user.NewProc("ShowWindow").Call(overlay.window, 0)
	overlay.pixels = nil
}
func overlayProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case 0x84:
		return ^uintptr(0) // HTTRANSPARENT
	case 0x21:
		return 3 // MA_NOACTIVATE
	case 0x14:
		return 1 // paint supplies every pixel
	case 0xf:
		var ps paintStruct
		dc, _, _ := user.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hwnd == hud.window {
			timeBadge(dc, image.Rectangle{Max: hud.rect.Size()}, hud.text)
			user.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&ps)))
			return 0
		}
		if overlay.visible {
			fill(dc, rect32{0, 0, int32(editor.view.Dx()), int32(editor.view.Dy())}, uintptr(clearPixel))
		}
		if len(overlay.pixels) > 0 {
			blit(dc, overlay.art.Sub(editor.view.Min), overlay.size.X, overlay.size.Y, overlay.pixels)
		}
		if overlay.visible {
			s := currentSticker()
			if editor.active != nil {
				s = editor.draft
			}
			drawHandles(dc, s)
			stickerTimeBadge(dc, s)
		}
		user.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	v, _, _ := defWindow.Call(hwnd, uintptr(msg), wp, lp)
	return v
}
func initOverlay() bool {
	name := wide("RustTattooPreview")
	c := windowClass{proc: syscall.NewCallback(overlayProc), instance: ui.instance, name: name}
	c.size = uint32(unsafe.Sizeof(c))
	ok, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
	if ok == 0 {
		return false
	}
	// Layered, click-through, hidden from Alt+Tab, and never receives focus.
	overlay.window, _, _ = createWindow.Call(0x80000|0x20|0x80|0x08000000, uintptr(unsafe.Pointer(name)), 0, 0x80000000, 0, 0, 1, 1, 0, 0, ui.instance, 0)
	if overlay.window == 0 {
		return false
	}
	ok, _, _ = user.NewProc("SetLayeredWindowAttributes").Call(overlay.window, uintptr(clearPixel), 168, 3)
	if ok == 0 {
		user.NewProc("DestroyWindow").Call(overlay.window)
		overlay.window = 0
	}
	return ok != 0 && initPointerLayer()
}
func showOverlay() {
	hideOverlay()
	if !game.ready || !game.window.valid() {
		return
	}
	if overlay.window == 0 || editor.window == 0 {
		status(tr("미리보기 창을 열 수 없습니다. F9로 위치를 확인하세요."))
		return
	}
	r := permittedArea()
	if r.Empty() {
		return
	}
	editor.view = r
	prepareProxy()
	overlay.art = ui.plan.fit
	overlay.size = overlay.art.Size()
	overlay.pixels = overlayPixels(ui.plan, spacingValues[comboIndex(ui.gap)])
	overlay.visible = true
	timer, _, _ := user.NewProc("SetTimer").Call(ui.window, overlayTimer, 30, 0)
	ok, _, _ := user.NewProc("SetWindowPos").Call(overlay.window, ^uintptr(0), uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()), 0x10|0x40)
	inputOK, _, _ := user.NewProc("SetWindowPos").Call(editor.window, ^uintptr(0), uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()), 0x10|0x40)
	if timer == 0 || ok == 0 || inputOK == 0 {
		hideOverlay()
		status(tr("미리보기를 띄우지 못했습니다. F9로 위치를 확인하세요."))
		return
	}
	user.NewProc("InvalidateRect").Call(overlay.window, 0, 0)
	user.NewProc("UpdateWindow").Call(overlay.window)
}
