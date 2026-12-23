//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32            = windows.NewLazySystemDLL("user32.dll")
	gdi32             = windows.NewLazySystemDLL("gdi32.dll")
	winmm             = windows.NewLazySystemDLL("winmm.dll")
	findWindow        = user32.NewProc("FindWindowW")
	setForeground     = user32.NewProc("SetForegroundWindow")
	getClientRect     = user32.NewProc("GetClientRect")
	clientToScreen    = user32.NewProc("ClientToScreen")
	getDC             = user32.NewProc("GetDC")
	releaseDC         = user32.NewProc("ReleaseDC")
	getSystemMetrics  = user32.NewProc("GetSystemMetrics")
	setCursorPos      = user32.NewProc("SetCursorPos")
	mouseEvent        = user32.NewProc("mouse_event")
	systemParameters  = user32.NewProc("SystemParametersInfoW")
	createCompatible  = gdi32.NewProc("CreateCompatibleDC")
	createDIBSection  = gdi32.NewProc("CreateDIBSection")
	selectObject      = gdi32.NewProc("SelectObject")
	deleteObject      = gdi32.NewProc("DeleteObject")
	deleteDC          = gdi32.NewProc("DeleteDC")
	bitBlt            = gdi32.NewProc("BitBlt")
	timeBeginPeriod   = winmm.NewProc("timeBeginPeriod")
	setThreadPriority = syscall.NewLazyDLL("kernel32.dll").NewProc("SetThreadPriority")
)

type bitmapInfo struct {
	size, width, height                      int32
	planes, bits                             uint16
	compression, image, xppm, yppm, used, im uint32
	colors                                   [4]byte
}

type windowsScreen struct {
	hwnd, source, target, bitmap uintptr
	pixels                       []byte
}

func openScreen() (screen, error) {
	name, _ := windows.UTF16PtrFromString(title)
	hwnd, _, _ := findWindow.Call(0, uintptr(unsafe.Pointer(name)))
	if hwnd == 0 {
		return nil, fmt.Errorf("no %s window", title)
	}
	var full int32
	systemParameters.Call(0x0026, 0, uintptr(unsafe.Pointer(&full)), 0) // SPI_GETDRAGFULLWINDOWS
	if full == 0 {
		return nil, fmt.Errorf("this desktop shows only an outline during a drag")
	}
	timeBeginPeriod.Call(1)
	setForeground.Call(hwnd)
	width, _, _ := getSystemMetrics.Call(0) // SM_CXSCREEN
	source, _, _ := getDC.Call(0)
	target, _, _ := createCompatible.Call(source)
	info := bitmapInfo{width: int32(width), height: -1, planes: 1, bits: 32}
	info.size = 40
	var bits unsafe.Pointer
	bitmap, _, _ := createDIBSection.Call(target, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		return nil, fmt.Errorf("no bitmap to read the screen into")
	}
	selectObject.Call(target, bitmap)
	return &windowsScreen{hwnd: hwnd, source: source, target: target, bitmap: bitmap, pixels: unsafe.Slice((*byte)(bits), int(width)*4)}, nil
}

func (s *windowsScreen) client() (x, y, width, height int) {
	var r struct{ left, top, right, bottom int32 }
	getClientRect.Call(s.hwnd, uintptr(unsafe.Pointer(&r)))
	var at struct{ x, y int32 }
	clientToScreen.Call(s.hwnd, uintptr(unsafe.Pointer(&at)))
	return int(at.x), int(at.y), int(r.right - r.left), int(r.bottom - r.top)
}

func (s *windowsScreen) outside() int { return 3 }

func (s *windowsScreen) row(y int) []byte {
	const sourceCopy = 0x00CC0020
	bitBlt.Call(s.target, 0, 0, uintptr(len(s.pixels)/4), 1, s.source, 0, uintptr(y), sourceCopy)
	return s.pixels
}

func (s *windowsScreen) move(x, y int) { setCursorPos.Call(uintptr(x), uintptr(y)) }

func (s *windowsScreen) button(down bool) {
	flag := uintptr(0x0004) // MOUSEEVENTF_LEFTUP
	if down {
		flag = 0x0002 // MOUSEEVENTF_LEFTDOWN
	}
	mouseEvent.Call(flag, 0, 0, 0, 0)
}

func (s *windowsScreen) close() {
	deleteObject.Call(s.bitmap)
	deleteDC.Call(s.target)
	releaseDC.Call(0, s.source)
}
