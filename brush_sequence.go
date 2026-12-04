package main

import (
	"errors"
	"fmt"
	"image"
	"math/bits"
	"time"
)

var errBrushValue = messageError("브러시 숫자 영역을 읽지 못했습니다")

type brushReader interface {
	canAdjust(image.Point) bool
	read(brushRow) ([]uint64, error)
}

func sameValue(a, b []uint64) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	diff, total := 0, 0
	for i, v := range a {
		diff += bits.OnesCount64(v ^ b[i])
		total += bits.OnesCount64(v | b[i])
	}
	return total > 0 && diff*100 <= total*9
}

type brushSequence struct {
	panel                      brushPanel
	profile                    brushProfile
	live                       brushReader
	row, probe, phase, retries int
	earliest                   time.Time
	unreadSince                [3]time.Time
	low, high, previous        []uint64
	confirmed                  [3][]uint64
}

// A digit may disappear briefly while the game redraws a hovered field.
func (b *brushSequence) readRow(now time.Time, i int) ([]uint64, error) {
	v, e := b.live.read(b.panel[i])
	if e == nil {
		b.unreadSince[i] = time.Time{}
		return v, nil
	}
	if !errors.Is(e, errBrushValue) {
		return nil, e
	}
	if b.unreadSince[i].IsZero() {
		b.unreadSince[i] = now
	}
	if now.Sub(b.unreadSince[i]) < time.Second {
		return nil, nil
	}
	return nil, fmt.Errorf(tr("%s 숫자를 읽지 못했습니다. F4로 브러시 위치를 다시 지정하세요."), brushNames[i])
}
func (b *brushSequence) next(now time.Time) (nextInput, error) {
	if b.row == 3 {
		for i := range b.panel {
			value, e := b.readRow(now, i)
			if e != nil {
				return nextInput{}, e
			}
			if value == nil {
				return nextInput{waiting: true}, nil
			}
			if !sameValue(b.confirmed[i], value) {
				return nextInput{}, fmt.Errorf(tr("%s가 설정 직후 달라졌습니다. 값을 확인하고 F8로 다시 시도하세요."), brushNames[i])
			}
		}
		return nextInput{done: true}, nil
	}
	row := b.panel[b.row]
	want := [3]int{b.profile.size, b.profile.spacing, b.profile.opacity}[b.row]
	pct := [3]int{0, 100, want}[b.probe]
	point := rowPoint(row, pct)
	if !b.live.canAdjust(point) {
		return nextInput{}, fmt.Errorf(tr("%s 막대 위치가 가려졌거나 게임 창이 바뀌었습니다."), brushNames[b.row])
	}
	// Sweep the track to support sliders that respond only while dragging.
	from := 100
	if b.probe == 1 {
		from = 0
	}
	if b.phase < 6 {
		phase := b.phase
		if phase == 1 {
			v, e := b.readRow(now, b.row)
			if e != nil {
				return nextInput{}, e
			}
			if v == nil {
				return nextInput{waiting: true}, nil
			}
		}
		b.phase++
		kind := [6]eventKind{move, press, move, move, move, release}[phase]
		progress := [6]int{0, 0, 1, 2, 3, 3}[phase]
		point = rowPoint(row, from+(pct-from)*progress/3)
		if kind == release {
			b.earliest = now.Add(brushSettle)
			b.previous = nil
			b.retries = 0
		}
		return nextInput{event: penEvent{kind, point}}, nil
	}
	if now.Before(b.earliest) {
		return nextInput{waiting: true}, nil
	}
	value, e := b.readRow(now, b.row)
	if e != nil {
		return nextInput{}, e
	}
	if value == nil {
		return nextInput{waiting: true}, nil
	}
	if !sameValue(b.previous, value) {
		b.retries++
		if b.retries > 20 {
			return nextInput{}, fmt.Errorf(tr("%s 숫자가 계속 변합니다. 마우스를 놓고 다시 시도하세요."), brushNames[b.row])
		}
		b.previous = value
		return nextInput{waiting: true}, nil
	}
	switch b.probe {
	case 0:
		b.low = value
	case 1:
		if sameValue(b.low, value) {
			return nextInput{}, fmt.Errorf(tr("%s 막대를 양끝으로 움직였지만 숫자가 그대로입니다. F4로 막대 양끝을 다시 지정하세요."), brushNames[b.row])
		}
		b.high = value
	case 2:
		if want < 96 && sameValue(b.high, value) {
			return nextInput{}, fmt.Errorf(tr("%s 숫자가 최댓값에서 바뀌지 않았습니다. F4로 막대 양끝을 다시 지정하세요."), brushNames[b.row])
		}
	}
	if b.probe == 2 || (b.probe == 1 && want == 100) {
		b.confirmed[b.row] = value
		b.row++
		b.probe = 0
	} else {
		b.probe++
	}
	b.phase = 0
	return nextInput{waiting: true}, nil
}
