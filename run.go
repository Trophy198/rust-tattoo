package main

import (
	"errors"
	"fmt"
	"image"
	"time"
)

type drawingSurface interface {
	valid() bool
	covers(image.Point) bool
	cursorPosition() (image.Point, bool)
	leftDown() bool
	send(penEvent) error
}

type drawingRun struct {
	target           drawingSurface
	path             penPath
	colors           *inkSequence
	brush            *brushSequence
	tour             []image.Point
	tourIndex        int
	held, positioned bool
	last             image.Point
	completed        int
	cursor           paintCursor
}

func (r *drawingRun) stop() error {
	if !r.held {
		return nil
	}
	err := r.target.send(penEvent{release, r.last})
	if err == nil {
		r.held = false
	}
	return err
}

func (r *drawingRun) advance() (bool, error) {
	done, err := r.step()
	if err != nil {
		if upErr := r.stop(); upErr != nil {
			return false, fmt.Errorf(tr("%v 왼쪽 버튼을 직접 눌렀다 떼세요."), err)
		}
	}
	return done, err
}

func (r *drawingRun) step() (bool, error) {
	if !r.target.valid() {
		return false, errors.New(tr("게임 창이 바뀌어 중단했습니다."))
	}
	if r.positioned {
		p, ok := r.target.cursorPosition()
		if !ok || p != r.last {
			return false, errors.New(tr("커서 위치가 달라져 중단했습니다."))
		}
	}
	if !r.held && r.target.leftDown() {
		return false, errors.New(tr("마우스 왼쪽 버튼을 놓고 다시 시작하세요."))
	}
	var e penEvent
	onPalette := false
	onBrush := false
	if r.tour != nil {
		if r.tourIndex == len(r.tour) {
			return true, nil
		}
		e = penEvent{move, r.tour[r.tourIndex]}
		r.tourIndex++
	} else if r.brush != nil {
		action, err := r.brush.next(time.Now())
		if err != nil {
			return false, err
		}
		if action.done {
			r.brush = nil
			return false, nil
		}
		if action.waiting {
			return false, nil
		}
		e, onBrush = action.event, true
	} else if r.colors != nil {
		action, err := r.colors.next()
		if err != nil {
			return false, err
		}
		if action.waiting || action.done {
			return action.done, nil
		}
		e, onPalette = action.event, action.onPalette
	} else {
		var ok bool
		e, ok = r.path.next()
		if !ok {
			return true, nil
		}
	}
	covers := r.target.covers
	if onBrush {
		covers = r.brush.live.canAdjust
	}
	if onPalette {
		covers = r.colors.live.canPick
	}
	if !covers(e.at) || (r.held && !covers(r.last)) {
		return false, errors.New(tr("그릴 위치를 다른 창이 가리거나 게임 영역을 벗어났습니다."))
	}
	if err := r.target.send(e); err != nil {
		return false, err
	}
	if !onBrush && !onPalette && r.tour == nil && (r.colors == nil || r.colors.phase == drawLayer) {
		r.cursor.record(e)
	}
	r.last = e.at
	r.positioned = true
	switch e.kind {
	case press:
		r.held = true
	case release:
		r.held = false
	}
	r.completed++
	return false, nil
}
