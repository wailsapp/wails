package main

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

var resizeUser32 = windows.NewLazySystemDLL("user32.dll")
var resizeGetClientRect = resizeUser32.NewProc("GetClientRect")
var resizeGetDPI = resizeUser32.NewProc("GetDpiForWindow")

type resizeRect struct{ left, top, right, bottom int32 }

// SetSize uses outer DIP bounds, while Layout rounds client physical pixels
// divided by HWND DPI. Repeat those conversions instead of assuming equal sizes
// or introducing an arbitrary one-pixel acceptance tolerance.
func (p *nativeProbe) resizeTarget(width, height int) (resizeGeometry, error) {
	window := p.window.Native
	hwnd := uintptr(window.NativeWindow())
	var client resizeRect
	if ok, _, err := resizeGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client))); ok == 0 {
		return resizeGeometry{}, fmt.Errorf("read resize client geometry: %w", err)
	}
	dpi, _, _ := resizeGetDPI.Call(hwnd)
	if dpi == 0 {
		return resizeGeometry{}, fmt.Errorf("read resize window DPI")
	}
	before := window.PhysicalBounds()
	desired := window.Bounds()
	desired.Width, desired.Height = width, height
	physical := application.DipToPhysicalRect(desired)
	normalized := application.PhysicalToDipRect(physical)
	clientWidth := physical.Width - before.Width + int(client.right-client.left)
	clientHeight := physical.Height - before.Height + int(client.bottom-client.top)
	scale := float64(dpi) / 96
	return resizeGeometry{nativeWidth: normalized.Width, nativeHeight: normalized.Height,
		contentWidth: int(math.Round(float64(clientWidth) / scale)), contentHeight: int(math.Round(float64(clientHeight) / scale))}, nil
}
