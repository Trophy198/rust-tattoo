package main

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var common = syscall.NewLazyDLL("comdlg32.dll")
var (
	createWindow  = user.NewProc("CreateWindowExW")
	defWindow     = user.NewProc("DefWindowProcW")
	sendMsg       = user.NewProc("SendMessageW")
	getClientRect = user.NewProc("GetClientRect")
	getCursor     = user.NewProc("GetCursorPos")
	setTextProc   = user.NewProc("SetWindowTextW")
	sendInput     = user.NewProc("SendInput")
	asyncKey      = user.NewProc("GetAsyncKeyState")
	getMetric     = user.NewProc("GetSystemMetrics")
	fillRect      = user.NewProc("FillRect")
	getForeground = user.NewProc("GetForegroundWindow")
)

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

type point32 struct{ X, Y int32 }
type rect32 struct{ Left, Top, Right, Bottom int32 }

func (p point32) point() image.Point { return image.Pt(int(p.X), int(p.Y)) }
func cursor() (image.Point, bool) {
	var p point32
	ok, _, _ := getCursor.Call(uintptr(unsafe.Pointer(&p)))
	return p.point(), ok != 0
}
func clientBounds(hwnd uintptr) (image.Rectangle, bool) {
	var r rect32
	var origin point32
	ok, _, _ := getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return image.Rectangle{}, false
	}
	ok, _, _ = user.NewProc("ClientToScreen").Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	return image.Rect(0, 0, int(r.Right), int(r.Bottom)).Add(origin.point()), ok != 0
}
func metric(id uintptr) int { v, _, _ := getMetric.Call(id); return int(int32(v)) }
func virtualScreen() image.Rectangle {
	x, y := metric(76), metric(77)
	return image.Rect(x, y, x+metric(78), y+metric(79))
}
func windowAt(p image.Point) uintptr {
	packed := uint64(uint32(p.X)) | uint64(uint32(p.Y))<<32
	h, _, _ := user.NewProc("WindowFromPoint").Call(uintptr(packed))
	root, _, _ := user.NewProc("GetAncestor").Call(h, 2)
	return root
}
func keyDown(key uintptr) bool { v, _, _ := asyncKey.Call(key); return v&0x8000 != 0 }

type targetWindow struct {
	hwnd   uintptr
	pid    uint32
	bounds image.Rectangle
}

func processID(hwnd uintptr) uint32 {
	var pid uint32
	user.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}
func rustWindow() (targetWindow, error) {
	hwnd, _, _ := getForeground.Call()
	pid := processID(hwnd)
	h, _, _ := kernel.NewProc("OpenProcess").Call(0x1000, 0, uintptr(pid))
	if h == 0 {
		return targetWindow{}, errors.New(tr("Rust 게임 창을 활성화하세요."))
	}
	defer kernel.NewProc("CloseHandle").Call(h)
	var buffer [32768]uint16
	n := uint32(len(buffer))
	ok, _, _ := kernel.NewProc("QueryFullProcessImageNameW").Call(h, 0, uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 || !strings.EqualFold(filepath.Base(syscall.UTF16ToString(buffer[:n])), "RustClient.exe") {
		return targetWindow{}, errors.New(tr("RustClient.exe 게임 창에서 단축키를 누르세요."))
	}
	bounds, okBounds := clientBounds(hwnd)
	if !okBounds || bounds.Empty() {
		return targetWindow{}, errors.New(tr("게임 창 위치를 읽지 못했습니다."))
	}
	return targetWindow{hwnd, pid, bounds}, nil
}
func (t targetWindow) valid() bool {
	h, _, _ := getForeground.Call()
	if h != t.hwnd || processID(h) != t.pid {
		return false
	}
	bounds, ok := clientBounds(h)
	return ok && bounds == t.bounds
}

// INPUT has a four-byte tag, four alignment bytes, and a MOUSEINPUT union on
// both supported 64-bit Windows architectures.
type mouseInput struct {
	kind, pad         uint32
	dx, dy            int32
	data, flags, time uint32
	extra             uintptr
}

const inputSize = unsafe.Sizeof(mouseInput{})

var _ [40 - inputSize]byte
var _ [inputSize - 40]byte

func putMouse(flags uint32, pos image.Point, screen image.Rectangle) error {
	input := mouseInput{flags: flags}
	if flags&1 != 0 {
		if !pos.In(screen) {
			return errors.New(tr("마우스 위치가 화면을 벗어났습니다."))
		}
		// Aim at the center of the pixel's bin in the 0..65535 virtual desktop.
		input.dx = int32(((int64(pos.X-screen.Min.X)*2 + 1) * 65536) / (2 * int64(screen.Dx())))
		input.dy = int32(((int64(pos.Y-screen.Min.Y)*2 + 1) * 65536) / (2 * int64(screen.Dy())))
	}
	ok, _, _ := sendInput.Call(1, uintptr(unsafe.Pointer(&input)), inputSize)
	if ok != 1 {
		return errors.New(tr("Windows가 마우스 입력을 전달하지 못했습니다."))
	}
	return nil
}

const absoluteMove = 0x8000 | 0x4000 | 0x2000 | 1

type dialogFile struct {
	size                   uint32
	owner, instance        uintptr
	filter, customFilter   *uint16
	maxCustom, filterIndex uint32
	file                   *uint16
	maxFile                uint32
	fileTitle              *uint16
	maxTitle               uint32
	initialDir, title      *uint16
	flags                  uint32
	fileOffset, extension  uint16
	defaultExt             *uint16
	customer, hook         uintptr
	template               *uint16
	reserved               uintptr
	reservedCount, flagsEx uint32
}

func pickFile(owner uintptr) (string, error) {
	filter := []uint16{}
	for _, item := range []string{tr("이미지 (PNG, JPEG)"), "*.png;*.jpg;*.jpeg", tr("모든 파일"), "*.*", ""} {
		part, _ := syscall.UTF16FromString(item)
		filter = append(filter, part...)
	}
	buf := make([]uint16, 32768)
	d := dialogFile{owner: owner, filter: &filter[0], filterIndex: 1, file: &buf[0], maxFile: uint32(len(buf)), flags: 0x180c}
	d.size = uint32(unsafe.Sizeof(d))
	ok, _, _ := common.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&d)))
	if ok == 0 {
		code, _, _ := common.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return "", errors.New(tr("파일 선택 창을 열지 못했습니다."))
		}
		return "", nil
	}
	return syscall.UTF16ToString(buf), nil
}
func putText(hwnd uintptr, s string) { setTextProc.Call(hwnd, uintptr(unsafe.Pointer(wide(s)))) }
func tell(hwnd uintptr, s string) {
	user.NewProc("MessageBoxW").Call(hwnd, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Rust Tattoo"))), 0x30)
}
func fatal(s string) { tell(0, s); os.Exit(1) }
