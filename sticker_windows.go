package main

import (
	"image"
	"math"
	"strconv"
	"syscall"
	"unsafe"
)

var editor struct {
	window                uintptr
	view                  image.Rectangle
	active                *stickerDrag
	draft                 sticker
	proxy                 []uint32
	proxySize             image.Point
	redraw                bool
	proxyMode, proxyLevel int
	proxyBlend            int
	proxyInks             [32]uint32
}

func currentSticker() sticker { return sticker{game.area, sizing.direction} }
func changedSticker(s sticker) {
	game.area = s.area
	game.base = s.area
	sizing.direction = s.direction
	writeSize(s.area.Size())
	sizing.writing = true
	putText(ui.angle, strconv.FormatFloat(s.direction.degrees, 'f', -1, 64))
	sizing.writing = false
	refreshPlacement()
}
func prepareProxy() {
	area := fitImage(crop.ink.Dx(), crop.ink.Dy(), image.Rect(0, 0, 256, 256))
	mode, level := comboIndex(ui.mode), comboIndex(ui.level)
	inks := referenceInks
	if !game.grid.bounds.Empty() {
		inks = game.grid.colors
	}
	if editor.proxy != nil && editor.proxyMode == mode && editor.proxyLevel == level && editor.proxyInks == inks && editor.proxyBlend == colorBlend {
		return
	}
	editor.proxyMode, editor.proxyLevel, editor.proxyInks, editor.proxyBlend = mode, level, inks, colorBlend
	var p plan
	if autoColor() {
		p = colorPlan(ui.source, crop.ink, area, 1, inks)
	} else if mode == detailMode {
		p = detailPlan(ui.tone, project(area, orientation{}), area, thresholds[level])
	} else {
		p = buildPlan(ui.tone, area, 1, thresholds[comboIndex(ui.level)], comboIndex(ui.mode) == 1)
	}
	editor.proxySize = p.fit.Size()
	editor.proxy = overlayPixels(p, 1)
}
func near(a, b image.Point, d int) bool { return absInt(a.X-b.X) <= d && absInt(a.Y-b.Y) <= d }
func beginDrag(pos image.Point, right bool) {
	s := currentSticker()
	mode := dragMove
	h := handle{}
	if right || near(pos, s.rotateKnob(scale(25)), scale(11)) {
		mode = dragTurn
	} else {
		for _, v := range handles {
			if near(pos, s.knob(v), scale(9)) {
				mode = dragResize
				h = v
				break
			}
		}
	}
	if mode == dragMove && !pos.In(project(s.area, s.direction).outer) {
		s.area = s.area.Add(pos.Sub(middle(s.area)))
	}
	editor.draft = s
	editor.active = &stickerDrag{s, pos, mode, h}
	user.NewProc("SetCapture").Call(editor.window)
	editor.redraw = true
}
func drawDraft() {
	if editor.active == nil || !editor.redraw {
		return
	}
	editor.redraw = false
	overlay.art, overlay.size, overlay.pixels = ghostPixels(editor.proxy, editor.proxySize, editor.draft, editor.view)
	user.NewProc("InvalidateRect").Call(overlay.window, 0, 0)
}
func finishDrag(pos image.Point) {
	if editor.active == nil {
		return
	}
	s := editor.active.at(pos, crop.ink.Size(), keyDown(0x12), keyDown(0x10))
	editor.active = nil
	user.NewProc("ReleaseCapture").Call()
	changedSticker(s)
}
func inputProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case 0x21:
		return 3 // MA_NOACTIVATE
	case 0x84:
		return 1
	case 0x0201, 0x0204:
		if overlay.visible && game.window.valid() {
			beginDrag(localPoint(lp).Add(editor.view.Min), msg == 0x204)
		}
		return 0
	case 0x0200:
		if editor.active != nil {
			editor.draft = editor.active.at(localPoint(lp).Add(editor.view.Min), crop.ink.Size(), keyDown(0x12), keyDown(0x10))
			editor.redraw = true
		}
		return 0
	case 0x0202, 0x0205:
		if overlay.visible {
			finishDrag(localPoint(lp).Add(editor.view.Min))
		}
		return 0
	case 0x020a:
		if overlay.visible && editor.active == nil {
			delta := int(int16(wp >> 16))
			if delta != 0 {
				if keyDown(0x10) {
					rotateBy(math.Copysign(5, float64(delta)))
				} else {
					zoomDesign(delta > 0)
				}
			}
		}
		return 0
	case 0x0215, 0x1f:
		if editor.active != nil {
			editor.active = nil
			hideOverlay()
		}
		return 0
	case 0x20:
		cur, _, _ := user.NewProc("LoadCursorW").Call(0, 32646)
		user.NewProc("SetCursor").Call(cur)
		return 1
	}
	v, _, _ := defWindow.Call(hwnd, uintptr(msg), wp, lp)
	return v
}
func initPointerLayer() bool {
	name := wide("RustTattooStickerInput")
	c := windowClass{proc: syscall.NewCallback(inputProc), instance: ui.instance, name: name, background: 5 + 1}
	c.size = uint32(unsafe.Sizeof(c))
	ok, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
	if ok == 0 {
		return false
	}
	editor.window, _, _ = createWindow.Call(0x80000|0x80|0x08000000, uintptr(unsafe.Pointer(name)), 0, 0x80000000, 0, 0, 1, 1, 0, 0, ui.instance, 0)
	if editor.window == 0 {
		return false
	}
	// A separate alpha-1 input layer catches drag starts in transparent holes
	// as well as opaque ink, without painting on the underlying model.
	ok, _, _ = user.NewProc("SetLayeredWindowAttributes").Call(editor.window, 0, 1, 2)
	if ok == 0 {
		user.NewProc("DestroyWindow").Call(editor.window)
		editor.window = 0
	}
	return ok != 0
}
func drawHandles(dc uintptr, s sticker) {
	local := func(p image.Point) image.Point { return p.Sub(editor.view.Min) }
	line := func(a, b image.Point) { a = local(a); b = local(b); userClipLine(dc, a, b) }
	mark := func(p image.Point, r int, rgb uintptr) {
		p = local(p)
		if !p.In(image.Rectangle{Max: editor.view.Size()}.Inset(-r)) {
			return
		}
		fill(dc, rect32{int32(p.X - r), int32(p.Y - r), int32(p.X + r + 1), int32(p.Y + r + 1)}, rgb)
	}
	r := max(3, scale(4))
	for pass, color := range []uintptr{0x171513, 0xf7f7ee} {
		width := max(1, scale(3-pass*2))
		pen, _, _ := gdi.NewProc("CreatePen").Call(0, uintptr(width), color)
		old, _, _ := gdi.NewProc("SelectObject").Call(dc, pen)
		for i := 0; i < 8; i += 2 {
			line(s.knob(handles[i]), s.knob(handles[(i+2)%8]))
		}
		line(s.knob(handle{0, -1}), s.rotateKnob(scale(25)))
		gdi.NewProc("SelectObject").Call(dc, old)
		gdi.NewProc("DeleteObject").Call(pen)
	}
	for _, h := range handles {
		pt := s.knob(h)
		mark(pt, r+1, 0x171513)
		color := uintptr(0xf7f7ee)
		if h.x == 0 || h.y == 0 {
			color = 0xf2cf5e
		}
		mark(pt, r, color)
	}
	pt := s.rotateKnob(scale(25))
	mark(pt, r+3, 0x171513)
	mark(pt, r+1, 0x51deff)
}

// Clip huge virtual lines before passing them to GDI's coordinate system.
func userClipLine(dc uintptr, a, b image.Point) {
	start, end := 0., 1.
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	bound := func(p, q float64) bool {
		if p == 0 {
			return q >= 0
		}
		u := q / p
		if p < 0 {
			start = math.Max(start, u)
		} else {
			end = math.Min(end, u)
		}
		return start <= end
	}
	if !bound(-dx, float64(a.X)) || !bound(dx, float64(editor.view.Dx()-a.X)) || !bound(-dy, float64(a.Y)) || !bound(dy, float64(editor.view.Dy()-a.Y)) {
		return
	}
	gdi.NewProc("MoveToEx").Call(dc, uintptr(int(float64(a.X)+start*dx)), uintptr(int(float64(a.Y)+start*dy)), 0)
	gdi.NewProc("LineTo").Call(dc, uintptr(int(float64(a.X)+end*dx)), uintptr(int(float64(a.Y)+end*dy)))
}
