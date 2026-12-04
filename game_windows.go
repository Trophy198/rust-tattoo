package main

import (
	"errors"
	"fmt"
	"image"
	"time"
)

type gameSurface struct {
	targetWindow
	screen, area image.Rectangle
}

func (s gameSurface) covers(p image.Point) bool {
	return p.In(s.area) && p.In(s.screen) && windowAt(p) == s.hwnd
}
func (s gameSurface) cursorPosition() (image.Point, bool) { return cursor() }
func (s gameSurface) leftDown() bool                      { return keyDown(1) }
func (s gameSurface) send(e penEvent) error {
	switch e.kind {
	case press:
		return putMouse(2, e.at, s.screen)
	case release:
		return putMouse(4, e.at, s.screen)
	default:
		return putMouse(absoluteMove, e.at, s.screen)
	}
}

var game struct {
	armed, first, ready bool
	window              targetWindow
	corner              image.Point
	base                image.Rectangle
	area                image.Rectangle
	run                 *drawingRun
	clock               jobClock
	editorLayout
}

const timerID = 1
const shrinkKey = 6
const growKey = 7

const fitKey = 8
const ccwKey = 9
const cwKey = 10

var keyCodes = []uintptr{0x75, 0x76, 0x77, 0x78, 0x79}

func unregisterKeys() {
	hideMarkPrompt()
	for i := range keyCodes {
		user.NewProc("UnregisterHotKey").Call(ui.window, uintptr(i+1))
	}
	for _, id := range []uintptr{shrinkKey, growKey, fitKey, ccwKey, cwKey, brushMarkKey} {
		user.NewProc("UnregisterHotKey").Call(ui.window, id)
	}
	game.armed = false
}
func arm() {
	if game.armed {
		endRun("")
		unregisterKeys()
		game.first, game.ready = false, false
		rebuild()
		putText(ui.arm, tr("게임 단축키 켜기"))
		status(tr("단축키를 껐습니다."))
		return
	}
	for i, key := range keyCodes {
		ok, _, _ := user.NewProc("RegisterHotKey").Call(ui.window, uintptr(i+1), 0x4000, key)
		if ok == 0 {
			unregisterKeys()
			tell(ui.window, fmt.Sprintf(tr("F%d 단축키를 등록할 수 없습니다. 다른 프로그램의 단축키를 해제한 뒤 다시 시도하세요."), i+6))
			return
		}
	}
	game.armed = true
	putText(ui.arm, tr("게임 단축키 끄기"))
	status(tr("Rust 문신 편집기에서 F7을 눌러 스티커를 띄우세요."))
	for _, binding := range []struct{ id, key uintptr }{{shrinkKey, 0x75}, {growKey, 0x76}, {fitKey, 0x23}, {ccwKey, 0x25}, {cwKey, 0x27}} {
		ok, _, _ := user.NewProc("RegisterHotKey").Call(ui.window, binding.id, 0x4002, binding.key) // MOD_NOREPEAT | MOD_CONTROL
		if ok == 0 {
			status(tr("일부 크기 단축키가 사용 중입니다. 앱의 가로·세로 입력란을 사용하세요."))
		}
	}
	ok, _, _ := user.NewProc("RegisterHotKey").Call(ui.window, brushMarkKey, 0x4000, 0x73)
	if ok == 0 {
		status(tr("F4 위치 지정 단축키가 사용 중입니다. 다른 프로그램의 F4 단축키를 해제하고 단축키를 다시 켜세요."))
	}

}
func permittedArea() image.Rectangle {
	return game.modelArea(game.window.bounds, virtualScreen())
}
func capture(first bool) {
	hideOverlay()
	if first {
		game.editorLayout = editorLayout{}
		game.first = false
		if game.ready {
			game.ready = false
			rebuild()
		}
	}
	w, err := rustWindow()
	if err != nil {
		status(err.Error())
		return
	}
	if !first && !game.first {
		if game.ready && w == game.window {
			panelErr := syncEditor()
			rebuild()
			if panelErr != nil {
				editorIssue(panelErr)
			}
			showOverlay()
			return
		}
		game.window = w
		panelErr := syncEditor()
		view := permittedArea()
		if view.Empty() {
			status(tr("게임의 모델 영역을 찾지 못했습니다."))
			return
		}
		box := centeredArea(view, image.Pt(max(1, view.Dx()*55/100), max(1, view.Dy()*55/100)))
		size := fitImage(crop.ink.Dx(), crop.ink.Dy(), box).Size()
		if sizing.pending.X > 0 {
			size = sizing.pending
			sizing.pending = image.Point{}
		}
		game.base = box
		game.area = centeredArea(box, size)
		game.ready = true
		writeSize(size)
		rebuild()
		status(tr("스티커를 드래그해 맞춘 뒤 F8로 그리세요."))
		if panelErr != nil {
			editorIssue(panelErr)
		}
		showOverlay()
		return
	}
	p, ok := cursor()
	if !ok || !p.In(w.bounds) || windowAt(p) != w.hwnd {
		status(tr("커서를 Rust 게임 화면 안에 놓으세요."))
		return
	}
	if first {
		game.first = true
		game.window, game.corner = w, p
		status(tr("첫 모서리를 기록했습니다. 반대쪽 모서리에서 F7을 누르세요."))
		return
	}
	if !game.first || w != game.window {
		status(tr("현재 게임 창에서 F6으로 첫 모서리를 다시 지정하세요."))
		return
	}
	r := image.Rect(min(game.corner.X, p.X), min(game.corner.Y, p.Y), max(game.corner.X, p.X)+1, max(game.corner.Y, p.Y)+1)
	game.base = r
	size := r.Size()
	if checked(ui.lock) {
		size = fitImage(crop.ink.Dx(), crop.ink.Dy(), r).Size()
	}
	if sizing.pending.X > 0 {
		size = sizing.pending
		sizing.pending = image.Point{}
	}
	game.area, game.ready, game.first = centeredArea(r, size), true, false
	writeSize(size)
	panelErr := syncEditor()
	rebuild()
	status(tr("스티커를 드래그해 맞춘 뒤 F8로 그리세요."))
	if panelErr != nil {
		editorIssue(panelErr)
	}
	showOverlay()
}
func editorIssue(err error) {
	if errors.Is(err, errBrush) {
		markMessage(game.window, tr("BRUSH 위치 미인식 · SIZE 막대 왼쪽 끝에서 F4"), false)
		return
	}
	status(err.Error())
}
func syncEditor() error {
	layout, e := readEditor(game.window, autoColor(), checked(ui.brush))
	game.editorLayout = layout
	return e
}
func startRun(trace bool) {
	if !game.ready {
		status(tr("게임에서 F7로 스티커를 먼저 띄우세요."))
		return
	}
	if !game.window.valid() {
		status(tr("영역을 지정한 Rust 창으로 돌아가세요. 창 크기나 위치가 바뀌었다면 다시 지정하세요."))
		return
	}
	if editor.active != nil || keyDown(1) || keyDown(2) {
		status(tr("마우스 왼쪽 버튼을 놓고 다시 시작하세요."))
		return
	}
	if !trace {
		hideOverlay()
		if err := syncEditor(); err != nil && (autoColor() || checked(ui.brush)) {
			editorIssue(err)
			return
		}
		rebuild()
	}
	if ui.plan.strokeCount() == 0 {
		status(tr("칠할 부분이 없습니다. 밝기 기준이나 반전 설정을 바꾸세요."))
		return
	}
	screen := virtualScreen()
	if ui.plan.fit.Empty() || !ui.plan.fit.In(permittedArea()) {
		status(tr("선택 영역이 화면을 벗어났습니다. 다시 지정하세요."))
		return
	}
	r := &drawingRun{target: gameSurface{game.window, screen, ui.plan.fit}}
	hideOverlay()
	if trace {
		r.tour = outline(ui.plan.fit)
	} else if autoColor() {
		r.colors = &inkSequence{grid: game.grid, layers: ui.plan.passes, live: gamePalette{game.window, game.grid}}
	} else {
		r.path = penPath{strokes: ui.plan.strokes}
	}
	if !trace && checked(ui.brush) {
		panel := game.panel
		r.brush = &brushSequence{panel: panel, profile: ui.brushChoice, live: gameBrush{game.window, panel}}
	}
	game.run = r
	e := plannedDuration()
	if trace {
		e = estimateJob(len(r.tour), 25, false, 100)
	}
	game.clock = newJobClock(e, time.Now())
	ms := e.step.Milliseconds()
	ok, _, _ := user.NewProc("SetTimer").Call(ui.window, timerID, uintptr(ms), 0)
	if ok == 0 {
		game.run = nil
		status(tr("입력 타이머를 시작할 수 없습니다."))
		return
	}
	reportProgress(r, time.Now())
}
func endRun(message string) string {
	hideRunHUD()
	if game.run != nil {
		user.NewProc("KillTimer").Call(ui.window, timerID)
		if err := game.run.stop(); err != nil {
			message = tr("버튼 해제 입력을 보내지 못했습니다. 마우스 왼쪽 버튼을 직접 눌렀다 떼세요.")
		}
		game.run = nil
	}
	if message != "" {
		status(message)
	}
	return message
}
func tick() {
	r := game.run
	if r == nil {
		return
	}
	if keyDown(0x1b) {
		endRun(tr("작업을 중단했습니다."))
		return
	}
	now := time.Now()
	if now.Before(game.clock.start) {
		if !game.window.valid() {
			endRun(tr("게임 창이 바뀌어 중단했습니다."))
		} else {
			reportProgress(r, now)
		}
		return
	}
	wasBrushing := r.brush != nil
	done, err := r.advance()
	if wasBrushing && r.brush == nil {
		game.clock.paintStart = time.Now()
	}
	switch {
	case err != nil:
		message := endRun(err.Error())
		if wasBrushing && game.window.valid() {
			markMessage(game.window, message, false)
		}
	case done:
		if r.tour != nil {
			endRun(tr("위치 확인을 마쳤습니다. 도안과 브러시를 확인한 뒤 F8로 그리세요."))
			showOverlay()
		} else {
			endRun(tr("그리기를 마쳤습니다. 게임에서 결과를 확인한 뒤 직접 저장하세요."))
		}
	default:
		reportProgress(r, time.Now())
	}
}
func hotkey(id uintptr) {
	if !game.armed {
		return
	}
	if id == 5 {
		hideMarkPrompt()
		hideOverlay()
		if game.run != nil {
			endRun(tr("작업을 중단했습니다."))
		}
		return
	}
	if game.run != nil {
		return
	}
	if crop.editing {
		status(tr("사진에서 범위를 드래그하거나 자르기를 취소한 뒤 단축키를 사용하세요."))
		return
	}
	if id == brushMarkKey {
		recordBrushMark()
		return
	}
	if marking.step != 0 {
		status(tr("브러시 위치 지정 중입니다. F4로 다음 점을 지정하거나 F10으로 취소하세요."))
		return
	}
	if !marking.until.IsZero() {
		hideMarkPrompt()
	}
	switch id {
	case 1:
		capture(true)
	case 2:
		capture(false)
	case 3:
		startRun(false)
	case 4:
		startRun(true)
	case shrinkKey:
		zoomDesign(false)
	case growKey:
		zoomDesign(true)
	case fitKey:
		if game.ready && game.window.valid() {
			fitScreen()
		}
	case ccwKey, cwKey:
		if game.ready && game.window.valid() {
			if id == cwKey {
				rotateBy(5)
			} else {
				rotateBy(-5)
			}
		}
	}
}
