//go:build windows

package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
	"math"
	"unsafe"
)

func verifyNativeRegions(window *application.WebviewWindow, bounds application.Rect) error {
	return application.InvokeSyncWithError(func() error {
		dll := windows.NewLazySystemDLL("user32.dll")
		hwnd := uintptr(window.NativeWindow())
		dpi, _, _ := dll.NewProc("GetDpiForWindow").Call(hwnd)
		scale := float64(dpi) / 96
		for _, tc := range []struct {
			x, y    int
			browser bool
		}{{20, 20, true}, {20, 100, false}, {20, 140, true}, {0, 0, false}, {-5, 20, false}} {
			p := struct{ X, Y int32 }{int32(math.Round(float64(bounds.X+tc.x) * scale)), int32(math.Round(float64(bounds.Y+tc.y) * scale))}
			dll.NewProc("ClientToScreen").Call(hwnd, uintptr(unsafe.Pointer(&p)))
			packed := uintptr(uint64(uint32(p.X)) | uint64(uint32(p.Y))<<32)
			hit, _, _ := dll.NewProc("WindowFromPoint").Call(packed)
			browser := hit != 0 && hit != hwnd
			if browser != tc.browser {
				return fmt.Errorf("Win32 hit region %d,%d hwnd=%x root=%x browser=%v want=%v", tc.x, tc.y, hit, hwnd, browser, tc.browser)
			}
		}
		return nil
	})
}
