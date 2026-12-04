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
		if jumpPress {
			// One input moves the pointer and then presses, in that order.
			return putMouse(absoluteMove|2, e.at, s.screen)
		}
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
	session             *paintSession
	clock               jobClock
	editorLayout
}

const traceInterval = 25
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
	for _, id := range []uintptr{shrinkKey, growKey, fitKey, ccwKey, cwKey, brushMarkKey, resumeKey} {
		user.NewProc("UnregisterHotKey").Call(ui.window, id)
	}
	game.armed = false
}
func arm() {
	if game.armed {
		endRun("")
		unregisterKeys()
		game.first, game.ready = false, false
		game.session = nil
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
	ok, _, _ = user.NewProc("RegisterHotKey").Call(ui.window, resumeKey, 0x4000, 0x74)
	if ok == 0 {
		status(tr("F5 이어 그리기 단축키가 사용 중입니다. 다른 앱의 F5를 해제한 뒤 단축키를 다시 켜세요."))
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
		markMessage(game.window, tr("BRUSH 미인식 · 세 줄이 보이면 다시 시도하세요."), false)
		return
	}
	status(err.Error())
}
func syncEditor() error {
	layout, e := readEditor(game.window, autoColor(), checked(ui.brush))
	game.editorLayout = layout
	return e
}

type runAction int

const (
	freshPaint runAction = iota
	resumePaint
	traceOutline
)

func startRun(action runAction) {
	trace := action == traceOutline
	session := game.session
	applyPacing()
	if action == resumePaint {
		if session == nil {
			status(tr("이어 그릴 작업이 없습니다. F8로 시작하세요."))
			return
		}
		if session.setup != currentPaintSetup() {
			status(tr("도안이나 배치가 바뀌었습니다. 원래 설정으로 되돌려 F5를 누르거나, F8로 새로 시작하세요."))
			return
		}
	}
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
		if action == freshPaint {
			rebuild()
			session = newPaintSession(ui.plan)
		}
	}
	p := ui.plan
	if action == resumePaint {
		p = session.original.remaining(session.cursor)
		if p.ticks == 0 {
			game.session = nil
			status(tr("모든 획을 마쳤습니다. 게임에서 결과를 확인하세요."))
			return
		}
		if !session.canContinue(p) {
			status(tr("게임 편집기 배치 또는 팔레트가 달라졌습니다. 원래 화면으로 되돌려 F5를 누르세요."))
			return
		}
	}
	if p.strokeCount() == 0 {
		status(tr("칠할 부분이 없습니다. 밝기 기준이나 반전 설정을 바꾸세요."))
		return
	}
	screen := virtualScreen()
	if p.fit.Empty() || !p.fit.In(permittedArea()) {
		status(tr("선택 영역이 화면을 벗어났습니다. 다시 지정하세요."))
		return
	}
	r := &drawingRun{target: gameSurface{game.window, screen, p.fit}}
	hideOverlay()
	if trace {
		r.tour = outline(p.fit)
	} else if autoColor() {
		r.colors = &inkSequence{grid: game.grid, layers: p.passes, live: gamePalette{game.window, game.grid},
			patience: eventsWithin(576*time.Millisecond, interval(), 18), recheck: eventsWithin(1536*time.Millisecond, interval(), 48),
			hold: eventsWithin(swatchHold, interval(), 1)}
	} else {
		r.path = penPath{strokes: p.strokes}
	}
	if !trace && checked(ui.brush) {
		panel := game.panel
		r.brush = &brushSequence{panel: panel, profile: session.brush, live: gameBrush{game.window, panel}}
	}
	if !trace {
		r.cursor = session.cursor
	}
	game.run = r
	var e jobEstimate
	if trace {
		e = estimateJob(len(r.tour), traceInterval, false, 100)
	} else {
		e = estimateJob(p.ticks, interval(), checked(ui.brush), session.brush.opacity)
	}
	game.clock = newJobClock(e, time.Now())
	if !startPacer(int(e.step.Milliseconds())) {
		game.run = nil
		status(tr("입력 타이머를 시작할 수 없습니다."))
		return
	}
	if !trace {
		game.session = session
		// Count the finished part at the current pacing, which may differ
		// from the settings the job started with.
		game.clock.priorEvents = max(0, session.original.remaining(paintCursor{}).ticks-p.ticks)
	}
	reportProgress(r, time.Now())
}
func endRun(message string) string {
	hideRunHUD()
	if game.run != nil {
		stopPacer()
		if err := game.run.stop(); err != nil {
			message = tr("버튼 해제 입력을 보내지 못했습니다. 마우스 왼쪽 버튼을 직접 눌렀다 떼세요.")
		}
		if game.session != nil && game.run.tour == nil {
			game.session.cursor = game.run.cursor
			if message != "" {
				message += tr("  ·  F5 이어 그리기")
			}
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
		if game.window.valid() && r.tour == nil {
			if wasBrushing {
				markMessage(game.window, message, false)
			} else {
				markMessage(game.window, tr("일시정지 · 같은 화면에서 F5로 이어 그리기"), false)
				status(message)
			}
		}
	case done:
		if r.tour != nil {
			endRun(tr("위치 확인을 마쳤습니다. 도안과 브러시를 확인한 뒤 F8로 그리세요."))
			showOverlay()
		} else {
			game.session = nil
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
		startRun(freshPaint)
	case 4:
		startRun(traceOutline)
	case resumeKey:
		startRun(resumePaint)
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
