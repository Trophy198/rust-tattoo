package main

import (
	"image"
	"slices"
)

const resumeKey = 12

type paintSetup struct {
	target                   targetWindow
	placement                sticker
	crop                     image.Rectangle
	mode, level, invert, gap int
	blend                    int
	autoBrush                bool
}

func currentPaintSetup() paintSetup {
	return paintSetup{
		target: game.window, placement: currentSticker(), crop: crop.ink,
		mode: comboIndex(ui.mode), level: comboIndex(ui.level), invert: comboIndex(ui.invert),
		gap: comboIndex(ui.gap), autoBrush: checked(ui.brush),
		blend: comboIndex(ui.blend),
	}
}

type paintSession struct {
	setup    paintSetup
	original plan
	cursor   paintCursor
	brush    brushProfile
	buttons  []image.Rectangle
	inks     [32]uint32
}

func newPaintSession(p plan) *paintSession {
	return &paintSession{
		setup: currentPaintSetup(), original: plan{fit: p.fit, strokes: p.strokes, passes: p.passes, ticks: p.ticks},
		brush: ui.brushChoice, buttons: slices.Clone(game.bottomButtons), inks: game.grid.colors,
	}
}

// A new capture can find a button edge a pixel away from its previous box.
// Check the actual remaining paths only if those exclusion rectangles changed.
func (s *paintSession) canContinue(p plan) bool {
	if !p.fit.In(permittedArea()) {
		return false
	}
	for _, layer := range p.passes {
		if distanceRGB(s.inks[layer.id], game.grid.colors[layer.id]) > 26 {
			return false
		}
	}
	if slices.Equal(s.buttons, game.bottomButtons) {
		return true
	}
	clear := func(lines []stroke) bool {
		for _, line := range lines {
			r := image.Rect(min(line.from.X, line.to.X), line.from.Y, max(line.from.X, line.to.X)+1, line.to.Y+1)
			if overlapsButton(r, game.bottomButtons) {
				return false
			}
		}
		return true
	}
	if !clear(p.strokes) {
		return false
	}
	for _, layer := range p.passes {
		if !clear(layer.strokes) {
			return false
		}
	}
	return true
}
