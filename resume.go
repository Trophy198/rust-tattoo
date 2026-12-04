package main

import (
	"image"
	"slices"
)

// Only successfully delivered canvas input advances the checkpoint. Brush and
// palette clicks, as well as the emergency button release, never finish a stroke.
type paintCursor struct {
	finished int
	touching bool
	tip      image.Point
}

func (c *paintCursor) record(e penEvent) {
	switch e.kind {
	case press:
		c.touching = true
		c.tip = e.at
	case move:
		if c.touching {
			c.tip = e.at
		}
	case release:
		c.touching = false
		c.finished++
	}
}

func (s stroke) ticks() int {
	n := 3 + (absInt(s.to.X-s.from.X)+travelStep-1)/travelStep
	if jumpPress {
		n--
	}
	return n
}

// Keep the original job immutable across any number of pauses. The first
// resumed stroke starts with a button-up move to its last confirmed point.
func (p plan) remaining(c paintCursor) plan {
	result := plan{fit: p.fit}
	tail := func(strokes []stroke) []stroke {
		n := min(c.finished, len(strokes))
		c.finished -= n
		strokes = strokes[n:]
		if len(strokes) != 0 && c.touching {
			strokes = slices.Clone(strokes)
			strokes[0].from = c.tip
			c.touching = false
		}
		for _, s := range strokes {
			result.ticks += s.ticks()
		}
		return strokes
	}
	result.strokes = tail(p.strokes)
	for _, layer := range p.passes {
		if strokes := tail(layer.strokes); len(strokes) != 0 {
			result.passes = append(result.passes, inkPass{layer.id, strokes})
			result.ticks += 4 // reselect and verify this layer's ink
		}
	}
	return result
}
