package main

import (
	"errors"
	"image"
)

type paletteSurface interface {
	canPick(image.Point) bool
	check(id int, selection bool) (bool, error)
}
type layerPhase int

const (
	toSwatch layerPhase = iota
	pressSwatch
	releaseSwatch
	leaveSwatch
	checkSwatch
	drawLayer
)

type inkSequence struct {
	grid         inkGrid
	layers       []inkPass
	live         paletteSurface
	index, tries int
	paintTicks   int
	phase        layerPhase
	path         penPath
	// Event counts for the selection wait and the periodic recheck. Zero
	// selects the values tuned for the 32 ms default.
	patience, recheck int
}
type nextInput struct {
	event                    penEvent
	onPalette, waiting, done bool
}

func (s *inkSequence) next() (nextInput, error) {
	for s.index < len(s.layers) {
		layer := s.layers[s.index]
		point := middle(s.grid.cells[layer.id])
		switch s.phase {
		case toSwatch:
			s.phase = pressSwatch
			return nextInput{event: penEvent{move, point}, onPalette: true}, nil
		case pressSwatch:
			ok, err := s.live.check(layer.id, false)
			if err != nil {
				return nextInput{}, err
			}
			if !ok {
				return nextInput{}, errGrid
			}
			s.phase = releaseSwatch
			return nextInput{event: penEvent{press, point}, onPalette: true}, nil
		case releaseSwatch:
			s.phase = leaveSwatch
			return nextInput{event: penEvent{release, point}, onPalette: true}, nil
		case leaveSwatch:
			s.phase = checkSwatch
			return nextInput{event: penEvent{move, layer.strokes[0].from}}, nil
		case checkSwatch:
			ok, err := s.live.check(layer.id, true)
			if err != nil {
				return nextInput{}, err
			}
			if !ok {
				s.tries++
				if s.tries >= max(18, s.patience) {
					return nextInput{}, errors.New(tr("게임에서 선택한 잉크의 흰 테두리를 확인하지 못해 중단했습니다."))
				}
				return nextInput{waiting: true}, nil
			}
			s.path = penPath{strokes: layer.strokes}
			s.phase = drawLayer
			s.tries = 0
		case drawLayer:
			// Recheck during long layers, including when the game still has focus
			// but the player has left the tattoo editor.
			if s.paintTicks >= max(48, s.recheck) {
				ok, err := s.live.check(layer.id, true)
				if err != nil {
					return nextInput{}, err
				}
				if !ok {
					return nextInput{}, errors.New(tr("작업 중 선택된 잉크가 바뀌어 중단했습니다."))
				}
				s.paintTicks = 0
			}
			if e, ok := s.path.next(); ok {
				s.paintTicks++
				return nextInput{event: e}, nil
			}
			s.index++
			s.paintTicks = 0
			s.phase = toSwatch
		}
	}
	return nextInput{done: true}, nil
}
