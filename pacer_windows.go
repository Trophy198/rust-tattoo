package main

import (
	"sync/atomic"
	"syscall"
	"unsafe"
)

// Window timers follow the 15.6 ms system tick and are delivered only when
// the message queue is otherwise idle. A high-resolution waitable timer keeps
// the selected interval instead. The UI thread arms it after each input, so two
// events are never closer than one interval; a helper thread posts each expiry
// back to the window.
const wmPace = 0x8000 + 1 // WM_APP + 1

var pacer struct {
	generation atomic.Uint32
	timer      uintptr
	due        int64 // Relative delay in 100 ns units.
	coarse     bool
}

var (
	winmm       = syscall.NewLazyDLL("winmm.dll")
	createTimer = kernel.NewProc("CreateWaitableTimerExW")
	setTimer    = kernel.NewProc("SetWaitableTimer")
	waitObject  = kernel.NewProc("WaitForSingleObject")
	closeHandle = kernel.NewProc("CloseHandle")
	postMessage = user.NewProc("PostMessageW")
)

func startPacer(intervalMS int) bool {
	stopPacer()
	// CREATE_WAITABLE_TIMER_HIGH_RESOLUTION needs Windows 10 1803. Older
	// systems get an ordinary timer on a 1 ms system tick.
	timer, _, _ := createTimer.Call(0, 0, 2, 0x1f0003)
	coarse := timer == 0
	if coarse {
		if timer, _, _ = createTimer.Call(0, 0, 0, 0x1f0003); timer == 0 {
			return false
		}
		winmm.NewProc("timeBeginPeriod").Call(1)
	}
	id := pacer.generation.Add(1)
	pacer.timer, pacer.coarse = timer, coarse
	pacer.due = -int64(intervalMS) * 10_000
	window := ui.window
	go func() {
		defer closeHandle.Call(timer)
		for {
			r, _, _ := waitObject.Call(timer, 1000)
			if pacer.generation.Load() != id || (r != 0 && r != 0x102) {
				return
			}
			if r == 0 {
				postMessage.Call(window, wmPace, uintptr(id), 0)
			}
		}
	}()
	if !armPacer() {
		stopPacer()
		return false
	}
	return true
}

// Schedule the next beat one interval from now.
func armPacer() bool {
	ok, _, _ := setTimer.Call(pacer.timer, uintptr(unsafe.Pointer(&pacer.due)), 0, 0, 0, 0)
	return ok != 0
}

func stopPacer() {
	if pacer.timer == 0 {
		return
	}
	pacer.generation.Add(1)
	// Wake the helper so that it notices the new generation and closes the timer.
	pacer.due = -1
	armPacer()
	if pacer.coarse {
		winmm.NewProc("timeEndPeriod").Call(1)
	}
	pacer.timer, pacer.coarse = 0, false
}

// A beat from an earlier run may still be in the queue after a restart.
func pace(id uintptr) {
	if uint32(id) != pacer.generation.Load() || game.run == nil {
		return
	}
	tick()
	if game.run != nil && !armPacer() {
		endRun(tr("입력 타이머를 시작할 수 없습니다."))
	}
}
