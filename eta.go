package main

import (
	"fmt"
	"time"
)

const startDelay = 2 * time.Second
const brushSettle = 155 * time.Millisecond

// How long the pointer rests on a swatch before the press, between press and
// release, and after the release. It spans three frames at 60 FPS.
const swatchHold = 48 * time.Millisecond

// Waits that were tuned as event counts at the 32 ms default keep their
// duration when the interval is shorter.
func eventsWithin(d time.Duration, intervalMS, floor int) int {
	step := time.Duration(intervalMS) * time.Millisecond
	return max(floor, int((d+step-1)/step))
}

type jobEstimate struct {
	inkEvents, brushEvents int
	step, prep             time.Duration
}

func estimateJob(events, intervalMS int, autoBrush bool, opacity int) jobEstimate {
	e := jobEstimate{inkEvents: events, step: time.Duration(intervalMS) * time.Millisecond}
	if autoBrush {
		probes := 8 // Low, high and target per slider; full opacity ends on high.
		if opacity != 100 {
			probes++
		}
		e.brushEvents = probes * 6
		settle := ((brushSettle + e.step - 1) / e.step) * e.step
		e.prep = time.Duration(probes)*(6*e.step+settle+2*e.step) + e.step
	}
	return e
}
func (e jobEstimate) total() time.Duration {
	if e.inkEvents == 0 {
		return 0
	}
	return startDelay + e.prep + time.Duration(e.inkEvents)*e.step
}
func durationText(d time.Duration) string {
	s := int((max(0, d) + time.Second - 1) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf(tr("%d시간 %02d분 %02d초"), s/3600, s/60%60, s%60)
	}
	if s >= 60 {
		return fmt.Sprintf(tr("%d분 %02d초"), s/60, s%60)
	}
	return fmt.Sprintf(tr("%d초"), s)
}

type jobClock struct {
	priorEvents int
	jobEstimate
	start, paintStart, nextReport time.Time
}

func newJobClock(e jobEstimate, now time.Time) jobClock {
	c := jobClock{jobEstimate: e, start: now.Add(startDelay)}
	if e.brushEvents == 0 {
		c.paintStart = c.start
	}
	return c
}
func (c jobClock) remaining(now time.Time, completed int, brushing bool) time.Duration {
	if now.Before(c.start) {
		return c.start.Sub(now) + c.total() - startDelay
	}
	nominalPaint := time.Duration(c.inkEvents) * c.step
	if brushing {
		return max(c.step, c.prep-now.Sub(c.start)) + nominalPaint
	}
	drawn := max(0, completed-c.brushEvents)
	left := max(0, c.inkEvents-drawn)
	if left == 0 {
		return 0
	}
	period := c.step
	if drawn > 0 && !c.paintStart.IsZero() && now.After(c.paintStart) {
		// Keep a short nominal prior while the first few game frames arrive.
		period = (now.Sub(c.paintStart) + 12*c.step) / time.Duration(drawn+12)
	}
	return time.Duration(left) * period
}
