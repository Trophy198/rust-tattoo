package main

import (
	"image"
	"time"
)

const brushMarkKey = 11
const brushMarkTimer = 3

var marking struct {
	step                int
	target, savedTarget targetWindow
	points              [2]image.Point
	reference           screenFrame
	saved               *brushMarks
	until               time.Time
}

func hideMarkPrompt() {
	user.NewProc("KillTimer").Call(ui.window, brushMarkTimer)
	marking.step = 0
	marking.reference = screenFrame{}
	marking.until = time.Time{}
	hideRunHUD()
}
func markMessage(w targetWindow, s string, keep bool) {
	status(s)
	marking.target = w
	marking.until = time.Time{}
	if !keep {
		marking.until = time.Now().Add(6 * time.Second)
	}
	showWindowHUD(s, w, (editorLayout{}).modelArea(w.bounds, virtualScreen()))
	user.NewProc("SetTimer").Call(ui.window, brushMarkTimer, 175, 0)
}
func markTick() {
	if keyDown(0x1b) || !marking.target.valid() || (!marking.until.IsZero() && !time.Now().Before(marking.until)) {
		hideMarkPrompt()
	}
}
func savedBrush(t targetWindow) *brushMarks {
	if t == marking.savedTarget {
		return marking.saved
	}
	return nil
}
func recordBrushMark() {
	w, e := rustWindow()
	if e != nil {
		status(e.Error())
		return
	}
	if marking.step != 0 && w != marking.target {
		hideMarkPrompt()
	}
	if keyDown(1) || keyDown(2) {
		markMessage(w, tr("마우스 버튼을 놓고 커서만 올린 뒤 F4를 누르세요."), marking.step != 0)
		return
	}
	hideOverlay()
	p, ok := cursor()
	r := editorPanelBounds(w)
	if !ok || !p.In(r) || windowAt(p) != w.hwnd {
		markMessage(w, tr("오른쪽 BRUSH의 막대 위에 커서를 놓고 F4를 누르세요."), marking.step != 0)
		return
	}
	switch marking.step {
	case 0:
		marking.points[0] = p
		marking.step = 1
		markMessage(w, tr("2/3  SIZE 막대 오른쪽 끝(숫자 직전)에서 F4"), true)
	case 1:
		if p.X-marking.points[0].X < 12 || absInt(p.Y-marking.points[0].Y) > max(5, (p.X-marking.points[0].X)/15) {
			markMessage(w, tr("2/3  첫 점과 같은 높이의 SIZE 막대 오른쪽 끝에서 F4"), true)
			return
		}
		marking.points[1] = p
		// The OPACITY digits are unobstructed before the third mark.
		marking.reference, _ = capturePixels(r)
		marking.step = 2
		markMessage(w, tr("3/3  OPACITY 오른쪽 숫자 가운데에서 F4"), true)
	case 2:
		marks, err := measureMarkedBrush(marking.reference, marking.points[0], marking.points[1], p)
		marking.reference = screenFrame{}
		if err != nil {
			var frame screenFrame
			frame, err = capturePixels(r)
			if err == nil {
				marks, err = measureMarkedBrush(frame, marking.points[0], marking.points[1], p)
			}
		}
		if err != nil {
			marking.step = 0
			markMessage(w, err.Error()+tr(" SIZE 왼쪽 끝에서 F4로 다시 시작하세요."), false)
			return
		}
		marking.savedTarget = w
		marking.saved = marks
		marking.step = 0
		markMessage(w, tr("브러시 위치 지정 완료 · F7 배치 / F8 그리기"), false)
	}
}
