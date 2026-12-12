package main

import (
	"fmt"
	"image"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	wmCommand   = 0x111
	wmTimer     = 0x113
	wmHotkey    = 0x312
	wsChild     = 0x40000000
	wsVisible   = 0x10000000
	wsTabStop   = 0x10000
	windowStyle = 0x00ca0000 // caption, system menu and minimize box
	baseWidth   = 680
	baseHeight  = 550
)

type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	smallIcon                          uintptr
}
type winMessage struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	point          point32
	private        uint32
}
type paintStruct struct {
	hdc             uintptr
	erase           int32
	rect            rect32
	restore, update int32
	reserved        [32]byte
}
type bitmapInfo struct {
	size                   uint32
	width, height          int32
	planes, bits           uint16
	compression, sizeImage uint32
	xppm, yppm             int32
	used, important        uint32
}
type control struct {
	handle     uintptr
	x, y, w, h int
	title      bool
	caption    string
	items      []string
}

var ui struct {
	window, instance                                                    uintptr
	dpi                                                                 int
	font, titleFont                                                     uintptr
	controls                                                            []control
	fileName, invert, level, gap, speed, arm, stats, state              uintptr
	widthEdit, heightEdit, lock, angle, flipX, flipY, brush, brushStats uintptr
	cropButton, mode, languageBox, step, jump, blend                    uintptr
	customFile                                                          bool
	source                                                              image.Image
	tone                                                                toneMap
	brushChoice                                                         brushProfile
	meanAlpha                                                           int
	forcedGap                                                           bool
	savedGap                                                            int
	plan                                                                plan
	pixels                                                              []uint32
}
var thresholds = []int{80, 120, 160, 200, 230}
var spacingValues = []int{1, 2, 3, 4, 6}
var timingValues = []int{8, 12, 16, 20, 32, 48}
var stepValues = []int{3, 6, 12}

func scale(v int) int { return (v*ui.dpi + 48) / 96 }
func comboIndex(h uintptr) int {
	i, _, _ := sendMsg.Call(h, 0x0147, 0, 0)
	if int32(i) < 0 {
		return 0
	}
	return int(i)
}
func setDetailSpacing(detail bool) {
	if detail == ui.forcedGap {
		return
	}
	enable := uintptr(1)
	if detail {
		enable = 0
		ui.savedGap = comboIndex(ui.gap)
		sendMsg.Call(ui.gap, 0x14e, 0, 0)
	} else {
		sendMsg.Call(ui.gap, 0x14e, uintptr(ui.savedGap), 0)
	}
	ui.forcedGap = detail
	user.NewProc("EnableWindow").Call(ui.gap, enable)
}
func interval() int { return timingValues[comboIndex(ui.speed)] }

// The planner and the pen read these when counting and producing events.
func applyPacing() {
	travelStep = stepValues[comboIndex(ui.step)]
	jumpPress = checked(ui.jump)
	colorBlend = blendValues[comboIndex(ui.blend)]
}
func autoColor() bool { return comboIndex(ui.mode) == 2 }
func status(s string) {
	if ui.state != 0 {
		putText(ui.state, s)
	}
}
func add(class, label string, style uintptr, id, x, y, w, h int, title bool) uintptr {
	handle, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(tr(label)))), wsVisible|wsChild|style,
		0, 0, 1, 1, ui.window, uintptr(id), ui.instance, 0)
	if handle == 0 {
		fatal(tr("Windows 화면 컨트롤을 만들 수 없습니다."))
	}
	ui.controls = append(ui.controls, control{handle: handle, x: x, y: y, w: w, h: h, title: title})
	if class == "STATIC" || class == "BUTTON" {
		ui.controls[len(ui.controls)-1].caption = label
	}
	return handle
}
func label(s string, x, y, w, h int) uintptr { return add("STATIC", s, 0x80, 0, x, y, w, h, false) }
func choice(id, x, y, w int, items []string, selected int) uintptr {
	h := add("COMBOBOX", "", wsTabStop|0x00200000|3, id, x, y, w, 180, false)
	ui.controls[len(ui.controls)-1].items = items
	setChoices(h, items, selected)
	return h
}
func buildUI() {
	add("STATIC", "문신 도안", 0, 0, 20, 12, 220, 40, true)
	ui.cropButton = add("BUTTON", "사진 자르기", wsTabStop, 107, 272, 18, 116, 31, false)
	add("BUTTON", "원본 전체", wsTabStop, 108, 396, 18, 116, 31, false)
	add("BUTTON", "이미지 열기…", wsTabStop, 101, 523, 18, 136, 31, false)
	ui.fileName = add("STATIC", "컬러 번개 예제", 0x4080, 0, 22, 60, 302, 22, false)
	label("그리기 설정", 350, 60, 98, 22)
	label("언어 / Language", 453, 60, 105, 22)
	langIndex := 0
	if currentLanguage == english {
		langIndex = 1
	}
	ui.languageBox = choice(121, 559, 56, 100, []string{"한국어", "English"}, langIndex)
	label("칠할 부분", 350, 92, 94, 24)
	ui.invert = choice(102, 445, 87, 214, []string{"어두운 부분", "밝은 부분 (반전)"}, 0)
	label("밝기 기준", 350, 127, 94, 24)
	ui.level = choice(103, 445, 122, 214, []string{"80", "120", "160", "200", "230"}, 2)
	label("행 간격", 350, 162, 94, 24)
	ui.gap = choice(104, 445, 157, 104, []string{"1 px", "2 px", "3 px", "4 px", "6 px"}, 1)
	ui.blend = choice(124, 555, 157, 104, []string{"색 혼합 끔", "색 혼합 약", "색 혼합 강"}, 0)
	label("입력 속도", 350, 197, 94, 24)
	ui.speed = choice(105, 445, 192, 104, []string{"8 ms", "12 ms", "16 ms", "20 ms", "32 ms", "48 ms"}, 4)
	ui.step = choice(122, 555, 192, 104, []string{"끌기 3 px", "끌기 6 px", "끌기 12 px"}, 0)
	label("표현 방식", 350, 232, 94, 24)
	ui.mode = choice(109, 445, 227, 214, []string{"선화 · 단색", "사진 · 점묘", "컬러 · 잉크 자동 선택", "흑백 정밀 · 한 색 (1 px)"}, 2)
	ui.brush = add("BUTTON", "게임 브러시 자동 설정", wsTabStop|3, 114, 350, 261, 178, 24, false)
	sendMsg.Call(ui.brush, 0xf1, 1, 0)
	ui.jump = add("BUTTON", "빠른 누름", wsTabStop|3, 123, 535, 261, 124, 24, false)
	ui.brushStats = label("", 22, 288, 637, 23)
	label("가로 px", 22, 325, 58, 24)
	ui.widthEdit = add("EDIT", "", wsTabStop|0x800000|0x2080, 110, 82, 320, 100, 27, false)
	label("세로 px", 195, 325, 58, 24)
	ui.heightEdit = add("EDIT", "", wsTabStop|0x800000|0x2080, 111, 253, 320, 100, 27, false)
	ui.lock = add("BUTTON", "숫자 비율 유지", wsTabStop|3, 112, 362, 320, 123, 27, false)
	sendMsg.Call(ui.lock, 0xf1, 1, 0)
	add("BUTTON", "크기 적용", wsTabStop, 113, 489, 320, 80, 27, false)
	add("BUTTON", "화면 맞춤", wsTabStop, 115, 577, 320, 82, 27, false)
	label("각도 °", 22, 365, 58, 24)
	ui.angle = add("EDIT", "0", wsTabStop|0x800080, 116, 82, 359, 100, 27, false)
	ui.flipX = add("BUTTON", "좌우 반전", wsTabStop|3, 117, 197, 359, 100, 27, false)
	ui.flipY = add("BUTTON", "상하 반전", wsTabStop|3, 118, 310, 359, 104, 27, false)
	add("BUTTON", "각도 적용", wsTabStop, 119, 489, 359, 80, 27, false)
	add("BUTTON", "+90°", wsTabStop, 120, 577, 359, 82, 27, false)
	ui.stats = label("", 22, 397, 637, 23)
	label("F7 스티커   ·   하늘색 가로/세로   ·   흰 모서리 비율 유지   ·   노란색 회전", 22, 426, 638, 24)
	label("F4 브러시 보정    F5 이어 그리기    F8 처음부터    F9 테두리 확인    F10 / Esc 일시정지", 22, 451, 638, 24)
	ui.arm = add("BUTTON", "게임 단축키 켜기", wsTabStop, 106, 22, 489, 158, 36, false)
	ui.state = label("단축키를 켜고 Rust 문신 편집기로 이동하세요.", 197, 484, 462, 59)
	setSource(exampleDesign())
	rebuild()
}
func makeFont(size, weight int) uintptr {
	font, _, _ := gdi.NewProc("CreateFontW").Call(uintptr(-scale(size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Malgun Gothic"))))
	return font
}
func layout() {
	oldFont, oldTitle := ui.font, ui.titleFont
	ui.font, ui.titleFont = makeFont(15, 400), makeFont(28, 700)
	for _, c := range ui.controls {
		font := ui.font
		if c.title {
			font = ui.titleFont
		}
		sendMsg.Call(c.handle, 0x30, font, 0)
		user.NewProc("MoveWindow").Call(c.handle, uintptr(scale(c.x)), uintptr(scale(c.y)), uintptr(scale(c.w)), uintptr(scale(c.h)), 1)
	}
	for _, f := range []uintptr{oldFont, oldTitle} {
		if f != 0 {
			gdi.NewProc("DeleteObject").Call(f)
		}
	}
	user.NewProc("InvalidateRect").Call(ui.window, 0, 1)
}
func previewBox() rect32 {
	return rect32{int32(scale(22)), int32(scale(87)), int32(scale(325)), int32(scale(264))}
}
func rebuild() {
	hideOverlay()
	applyPacing()
	detail := comboIndex(ui.mode) == detailMode
	setDetailSpacing(detail)
	clip := image.Rect(0, 0, 220, 160)
	size := crop.ink.Size()
	if sizing.pending.X > 0 {
		size = sizing.pending
	}
	small := fitImage(size.X, size.Y, clip)
	full := project(small, sizing.direction)
	if !full.outer.In(clip) {
		view := fitImage(full.outer.Dx(), full.outer.Dy(), clip)
		full = project(centeredArea(clip, image.Pt(max(1, small.Dx()*view.Dx()/full.outer.Dx()), max(1, small.Dy()*view.Dy()/full.outer.Dy()))), sizing.direction)
	}
	// For detailed artwork and requested dimensions, build the offline
	// preview near the requested resolution, then filter it down for the UI.
	if !game.ready && (detail || sizing.pending.X > 0) {
		thumb := image.Rectangle{Max: size}
		if max(size.X, size.Y) > 1024 {
			thumb = fitImage(size.X, size.Y, image.Rect(0, 0, 1024, 1024))
		}
		full = project(thumb, sizing.direction)
		clip = full.outer
	}
	var buttons []image.Rectangle
	if game.ready {
		buttons = game.bottomButtons
		full = project(game.area, sizing.direction)
		clip = permittedArea()
	}
	spacing := spacingValues[comboIndex(ui.gap)]
	inColor := autoColor()
	enabled := uintptr(1)
	if inColor {
		enabled = 0
		inks := referenceInks
		if game.ready && !game.grid.bounds.Empty() {
			inks = game.grid.colors
		}
		ui.plan = colorPlanAt(ui.source, crop.ink, full, clip, spacing, inks, buttons...)
	} else if detail {
		ui.plan = detailPlan(ui.tone, full, clip, thresholds[comboIndex(ui.level)], buttons...)
	} else {
		ui.plan = buildPlanAt(ui.tone, full, clip, spacing, thresholds[comboIndex(ui.level)], comboIndex(ui.mode) == 1, buttons...)
	}
	for _, control := range []uintptr{ui.level, ui.invert} {
		user.NewProc("EnableWindow").Call(control, enabled)
	}
	user.NewProc("EnableWindow").Call(ui.blend, 1-enabled)
	p := &ui.plan
	ui.pixels = make([]uint32, len(p.mask))
	for i, ink := range p.mask {
		ui.pixels[i] = 0xf5f4f0
		if ink {
			ui.pixels[i] = 0x222a2c
			if inColor {
				ui.pixels[i] = p.cellRGB[i]
			}
		}
	}
	ui.brushChoice = chooseBrush(ui.plan, spacing, comboIndex(ui.mode), ui.meanAlpha)
	refreshPlanText()
	box := previewBox()
	user.NewProc("InvalidateRect").Call(ui.window, uintptr(unsafe.Pointer(&box)), 0)
}
func refreshPlanText() {
	p := &ui.plan
	if checked(ui.brush) {
		putText(ui.brushStats, ui.brushChoice.description())
	} else {
		putText(ui.brushStats, tr("게임 브러시 수동 · Rust에 설정한 값을 사용합니다."))
	}
	if game.ready {
		duration := durationText(plannedDuration().total())
		colours := ""
		if autoColor() {
			colours = fmt.Sprintf(tr(" · 잉크 %d색"), len(p.passes))
		}
		putText(ui.stats, fmt.Sprintf(tr("%d × %d px · %g°%s   ·   %d획   ·   예상 %s"), game.area.Dx(), game.area.Dy(), sizing.direction.degrees, colours, p.strokeCount(), duration))
	} else {
		putText(ui.stats, tr("예시 크기로 미리보기 중  ·  영역 지정 후 획 수와 예상 시간이 표시됩니다."))
	}
}
func fill(hdc uintptr, r rect32, rgb uintptr) {
	brush, _, _ := gdi.NewProc("CreateSolidBrush").Call(rgb)
	fillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), brush)
	gdi.NewProc("DeleteObject").Call(brush)
}
func paint(hwnd uintptr) {
	var ps paintStruct
	dc, _, _ := user.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	defer user.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	box := previewBox()
	fill(dc, box, 0xe2e5e7)
	if crop.editing && ui.source != nil {
		paintCrop(dc)
		return
	}
	p := ui.plan
	if len(ui.pixels) == 0 {
		return
	}
	inner := image.Rect(int(box.Left)+2, int(box.Top)+2, int(box.Right)-2, int(box.Bottom)-2)
	design := fitImage(p.fit.Dx(), p.fit.Dy(), inner)
	blitMode(dc, design, p.cols, p.rows, ui.pixels, 4) // HALFTONE keeps thin lines visible in the reduced thumbnail.
}
func command(id, notification int) {
	if sizing.writing || ui.source == nil {
		return
	}
	if (id == 110 || id == 111) && notification == 0x300 {
		linkEdit(id == 110)
		return
	}
	if notification != 0 && notification != 1 {
		return
	}
	if id == 121 && notification == 1 {
		switchLanguage()
		return
	}
	if game.run != nil {
		endRun(tr("작업을 중단했습니다."))
	}
	switch {
	case id == 101 && notification == 0:
		path, err := pickFile(ui.window)
		if err != nil {
			tell(ui.window, err.Error())
			return
		}
		if path == "" {
			return
		}
		img, err := loadDesign(path)
		if err != nil {
			tell(ui.window, err.Error())
			return
		}
		setSource(img)
		ui.customFile = true
		putText(ui.fileName, filepath.Base(path))
		rebuild()
		status(tr("도안을 불러왔습니다."))
	case (id >= 102 && id <= 105 || id == 109 || id == 122 || id == 124) && notification == 1:
		if id == 102 {
			rebuildTone()
		}
		rebuild()
		if id == 109 && comboIndex(ui.mode) == detailMode {
			status(tr("게임에서 검은 잉크를 고르세요. 가는 선과 명암을 1px 간격으로 그립니다."))
		}
		if id == 105 {
			// Each input has to land in a game frame of its own.
			status(fmt.Sprintf(tr("%d ms 입력은 게임이 약 %d FPS 이상을 유지할 때 사용하세요. 획이 빠지거나 서로 이어지면 간격을 늘리세요."), interval(), 1150/interval()))
		}
		if id == 124 && colorBlend > 0 {
			status(tr("가까운 두세 잉크를 번갈아 찍어 중간 톤을 만듭니다. 획이 잘게 나뉘어 시간이 더 걸립니다."))
		}
		if id == 122 && travelStep > 3 {
			status(tr("끌기 폭을 넓히면 긴 획이 빨라집니다. 굴곡진 부위에서 선이 끊기면 3 px로 되돌리세요."))
		}
	case id == 123 && notification == 0:
		rebuild()
		if jumpPress {
			status(tr("획의 첫 지점으로 이동하면서 바로 누릅니다. 획 사이에 원치 않는 선이 생기면 끄세요."))
		}
	case id == 106 && notification == 0:
		arm()
	case id == 107 && notification == 0:
		toggleCrop()
	case id == 108 && notification == 0:
		resetCrop()
	case id == 112 && notification == 0:
		linkEdit(!sizing.byHeight)
		if game.ready || sizing.pending.X > 0 {
			applySize()
		}
	case id == 113 && notification == 0:
		applySize()
	case id == 114 && notification == 0:
		rebuild()
	case id == 115 && notification == 0:
		fitScreen()
	case (id == 117 || id == 118 || id == 119) && notification == 0:
		applyAngle()
	case id == 120 && notification == 0:
		rotateBy(90)
	case id == 2 && notification == 0 && crop.editing:
		stopCrop()
		status(tr("자르기를 취소했습니다."))
	}
}
func wndProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case 0x200, 0x201, 0x202:
		if crop.editing {
			dragCrop(msg, localPoint(lp))
			return 0
		}
	case 0x215, 0x1f: // WM_CAPTURECHANGED / WM_CANCELMODE
		if crop.dragging {
			crop.dragging = false
			invalidatePreview()
		}
	case 0x0f:
		paint(hwnd)
		return 0
	case wmCommand:
		command(int(wp&0xffff), int((wp>>16)&0xffff))
		return 0
	case wmHotkey:
		hotkey(wp)
		return 0
	case wmPace:
		pace(wp)
		return 0
	case wmTimer:
		if wp == brushMarkTimer {
			markTick()
		} else if wp == overlayTimer && overlay.visible && (!game.window.valid() || keyDown(0x1b)) {
			hideOverlay()
		} else if wp == overlayTimer && overlay.visible {
			drawDraft()
		}
		return 0
	case 0x138: // WM_CTLCOLORSTATIC
		gdi.NewProc("SetTextColor").Call(wp, 0x302a24)
		gdi.NewProc("SetBkMode").Call(wp, 1)
		brush, _, _ := gdi.NewProc("GetStockObject").Call(0)
		return brush
	case 0x02e0: // WM_DPICHANGED
		ui.dpi = int(wp & 0xffff)
		// The new bounds are supplied by the window manager.
		var r rect32
		user.NewProc("CopyRect").Call(uintptr(unsafe.Pointer(&r)), lp)
		user.NewProc("SetWindowPos").Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x14)
		if len(ui.controls) > 0 {
			layout()
		}
		return 0
	case 0x001c: // WM_ACTIVATEAPP: switching to the tool stops a running job.
		if wp != 0 {
			hideOverlay()
		}
		if wp != 0 && game.run != nil {
			endRun(tr("Rust 창을 벗어나 중단했습니다."))
		}
	case 0x16:
		endRun("")
		return 1 // WM_QUERYENDSESSION
	case 0x10:
		endRun("")
		user.NewProc("DestroyWindow").Call(hwnd)
		return 0
	case 0x02:
		hideOverlay()
		if hud.window != 0 {
			user.NewProc("DestroyWindow").Call(hud.window)
			hud.window = 0
		}
		if editor.window != 0 {
			user.NewProc("DestroyWindow").Call(editor.window)
		}
		if overlay.window != 0 {
			user.NewProc("DestroyWindow").Call(overlay.window)
		}
		endRun("")
		unregisterKeys()
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	v, _, _ := defWindow.Call(hwnd, uintptr(msg), wp, lp)
	return v
}
func main() {
	runtime.LockOSThread()
	currentLanguage = loadLanguage()
	user.NewProc("SetProcessDpiAwarenessContext").Call(^uintptr(3)) // PER_MONITOR_AWARE_V2
	dpi, _, _ := user.NewProc("GetDpiForSystem").Call()
	ui.dpi = int(dpi)
	ui.instance, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	name := wide("RustTattooPainterWindow")
	c := windowClass{proc: syscall.NewCallback(wndProc), instance: ui.instance, name: name, background: 6}
	c.size = uint32(unsafe.Sizeof(c))
	c.cursor, _, _ = user.NewProc("LoadCursorW").Call(0, 32512)
	c.icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
	ok, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c)))
	if ok == 0 {
		fatal(tr("앱 창을 등록할 수 없습니다."))
	}
	r := rect32{Right: int32(scale(baseWidth)), Bottom: int32(scale(baseHeight))}
	user.NewProc("AdjustWindowRectExForDpi").Call(uintptr(unsafe.Pointer(&r)), windowStyle, 0, 0, dpi)
	ui.window, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(wide("Rust Tattoo v6.5"))), windowStyle,
		0x80000000, 0x80000000, uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0, 0, ui.instance, 0)
	if ui.window == 0 {
		fatal(tr("앱 창을 열 수 없습니다."))
	}
	actual, _, _ := user.NewProc("GetDpiForWindow").Call(ui.window)
	if actual != dpi {
		ui.dpi = int(actual)
		r = rect32{Right: int32(scale(baseWidth)), Bottom: int32(scale(baseHeight))}
		user.NewProc("AdjustWindowRectExForDpi").Call(uintptr(unsafe.Pointer(&r)), windowStyle, 0, 0, actual)
		user.NewProc("SetWindowPos").Call(ui.window, 0, 0, 0, uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x16)
	}
	buildUI()
	initOverlay()
	layout()
	user.NewProc("ShowWindow").Call(ui.window, 5)
	user.NewProc("UpdateWindow").Call(ui.window)
	var m winMessage
	for {
		v, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		handled, _, _ := user.NewProc("IsDialogMessageW").Call(ui.window, uintptr(unsafe.Pointer(&m)))
		if handled == 0 {
			user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
			user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
		}
	}
}
