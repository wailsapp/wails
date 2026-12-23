//go:build windows && !server

package main

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"golang.org/x/sys/windows"
	"unsafe"
)

var user32 = windows.NewLazySystemDLL("user32.dll")

func mouse(window *wailsui.Window, msg uint32, x, y int32) {
	user32.NewProc("SendMessageW").Call(uintptr(window.Native.NativeWindow()), uintptr(msg), 1, uintptr(uint16(x))|uintptr(uint16(y))<<16)
}
func exerciseDrag(source, target *wailsui.Window) {
	type point struct{ X, Y int32 }
	dpi, _, _ := user32.NewProc("GetDpiForWindow").Call(uintptr(source.Native.NativeWindow()))
	scale := float64(dpi) / 96
	mouse(source, 0x201, int32(10*scale), int32(10*scale))
	tdpi, _, _ := user32.NewProc("GetDpiForWindow").Call(uintptr(target.Native.NativeWindow()))
	tscale := float64(tdpi) / 96
	p := point{int32(30 * tscale), int32(30 * tscale)}
	user32.NewProc("ClientToScreen").Call(uintptr(target.Native.NativeWindow()), uintptr(unsafe.Pointer(&p)))
	user32.NewProc("ScreenToClient").Call(uintptr(source.Native.NativeWindow()), uintptr(unsafe.Pointer(&p)))
	mouse(source, 0x200, p.X, p.Y)
	mouse(source, 0x202, p.X, p.Y)
}
func exerciseCancel(source *wailsui.Window) {
	dpi, _, _ := user32.NewProc("GetDpiForWindow").Call(uintptr(source.Native.NativeWindow()))
	scale := float64(dpi) / 96
	mouse(source, 0x201, int32(10*scale), int32(10*scale))
	mouse(source, 0x200, int32(30*scale), int32(30*scale))
	user32.NewProc("SendMessageW").Call(uintptr(source.Native.NativeWindow()), 0x100, 0x1b, 0)
}
func exerciseDetach(source *wailsui.Window) {
	dpi, _, _ := user32.NewProc("GetDpiForWindow").Call(uintptr(source.Native.NativeWindow()))
	scale := float64(dpi) / 96
	mouse(source, 0x201, int32(10*scale), int32(10*scale))
	mouse(source, 0x200, -1000, -1000)
	mouse(source, 0x202, -1000, -1000)
}

func activateWindows(source, target *wailsui.Window) {
	user32.NewProc("SetForegroundWindow").Call(uintptr(target.Native.NativeWindow()))
}
