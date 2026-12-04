package main

import (
	"testing"
	"time"
)

func TestEstimatedAndRemainingTime(t *testing.T) {
	start := time.Unix(0, 0)
	e := estimateJob(400, 25, false, 100)
	c := newJobClock(e, start)
	if e.total() != 12*time.Second || c.remaining(start, 0, false) != e.total() {
		t.Fatal(e.total())
	}
	if d := c.remaining(c.start.Add(5*time.Second), 200, false); d != 5*time.Second {
		t.Fatal(d)
	}
	if d := c.remaining(c.start.Add(8*time.Second), 200, false); d < 7*time.Second || d > 8*time.Second {
		t.Fatal("slow client", d)
	}
	if d := c.remaining(c.start.Add(15*time.Second), 400, false); d != 0 {
		t.Fatal(d)
	}
	var previous time.Duration
	for _, opacity := range []int{100, 85} {
		b := estimateJob(400, 25, true, opacity)
		c := newJobClock(b, start)
		if b.prep <= previous || b.total() != e.total()+b.prep {
			t.Fatal(b)
		}
		previous = b.prep
		if d := c.remaining(c.start.Add(time.Second), 2, true); d != 10*time.Second+b.prep-time.Second {
			t.Fatal(d)
		}
		c.paintStart = c.start.Add(30 * time.Second)
		if d := c.remaining(c.paintStart.Add(5*time.Second), b.brushEvents+200, false); d != 5*time.Second {
			t.Fatal("setup skew", d)
		}
	}
	if durationText(3640*time.Second+10*time.Millisecond) != "1시간 00분 41초" || durationText(-1) != "0초" {
		t.Fatal("format")
	}
}
