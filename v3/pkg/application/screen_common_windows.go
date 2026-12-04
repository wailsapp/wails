//go:build windows && !server

package application

import (
	"errors"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

// Screen enumeration is plain Win32 rather than anything to do with the
// webview, so it is shared between the system webview backend and the CEF one
// - which is the same arrangement the macOS backend has with AppKit. The
// per-backend files are screen_windows.go and cef_screens_windows.go; both do
// no more than hand what this returns to the screen manager.

// windowsScreenList enumerates the displays currently attached.
func windowsScreenList() ([]*Screen, error) {
	allScreens, err := w32.GetAllScreens()
	if err != nil {
		return nil, err
	}

	var screens []*Screen

	for _, screen := range allScreens {
		x := int(screen.MONITORINFOEX.RcMonitor.Left)
		y := int(screen.MONITORINFOEX.RcMonitor.Top)
		right := int(screen.MONITORINFOEX.RcMonitor.Right)
		bottom := int(screen.MONITORINFOEX.RcMonitor.Bottom)
		width := right - x
		height := bottom - y

		workArea := Rect{
			X:      int(screen.MONITORINFOEX.RcWork.Left),
			Y:      int(screen.MONITORINFOEX.RcWork.Top),
			Width:  int(screen.MONITORINFOEX.RcWork.Right - screen.MONITORINFOEX.RcWork.Left),
			Height: int(screen.MONITORINFOEX.RcWork.Bottom - screen.MONITORINFOEX.RcWork.Top),
		}

		screens = append(screens, &Screen{
			ID:               hMonitorToScreenID(screen.HMonitor),
			Name:             windows.UTF16ToString(screen.MONITORINFOEX.SzDevice[:]),
			X:                x,
			Y:                y,
			Size:             Size{Width: width, Height: height},
			Bounds:           Rect{X: x, Y: y, Width: width, Height: height},
			PhysicalBounds:   Rect{X: x, Y: y, Width: width, Height: height},
			WorkArea:         workArea,
			PhysicalWorkArea: workArea,
			IsPrimary:        screen.IsPrimary,
			ScaleFactor:      screen.ScaleFactor,
			Rotation:         0,
		})
	}

	return screens, nil
}

func getScreenForWindowHwnd(hwnd w32.HWND) (*Screen, error) {
	hMonitor := w32.MonitorFromWindow(hwnd, w32.MONITOR_DEFAULTTONEAREST)
	screenID := hMonitorToScreenID(hMonitor)
	for _, screen := range globalApplication.Screen.GetAll() {
		if screen.ID == screenID {
			return screen, nil
		}
	}
	return nil, errors.New("screen not found for window")
}

func hMonitorToScreenID(hMonitor uintptr) string {
	return strconv.Itoa(int(hMonitor))
}

// ScaleWithDPI converts a length in device-independent pixels to real ones at
// the given DPI, where 96 is unscaled.
func ScaleWithDPI(pixels int, dpi uint) int {
	return (pixels * int(dpi)) / 96
}

// setupDPIAwareness tells Windows this process works in real pixels, so that
// window coordinates are not silently scaled behind its back. DPI awareness is
// what makes every screen coordinate in the process mean what it says, so it
// belongs with the screen code, and it has to be set before any window exists.
//
// https://learn.microsoft.com/en-us/windows/win32/hidpi/setting-the-default-dpi-awareness-for-a-process
// https://learn.microsoft.com/en-us/windows/win32/hidpi/high-dpi-desktop-application-development-on-windows
func setupDPIAwareness() error {
	// Check if DPI awareness has already been set (e.g., via application manifest).
	// Windows only allows setting DPI awareness once per process - either via manifest
	// or API, not both. If already set, skip the API call to avoid "Access is denied" errors.
	// See: https://github.com/wailsapp/wails/issues/4803 and #4835

	// Prefer the newer GetThreadDpiAwarenessContext (Windows 10 1607+) over the older
	// GetProcessDpiAwareness (SHCORE) because a manifest entry with permonitorv2 sets the
	// context via SetProcessDpiAwarenessContext, which GetProcessDpiAwareness may not reflect.
	if w32.HasGetThreadDpiAwarenessContextFunc() && w32.HasAreDpiAwarenessContextsEqualFunc() {
		ctx := w32.GetThreadDpiAwarenessContext()
		if !w32.AreDpiAwarenessContextsEqual(ctx, w32.DPI_AWARENESS_CONTEXT_UNAWARE) {
			// DPI awareness already set (likely via manifest), skip API call
			return nil
		}
	} else if w32.HasGetProcessDpiAwarenessFunc() {
		awareness, err := w32.GetProcessDpiAwareness()
		if err == nil && awareness != w32.PROCESS_DPI_UNAWARE {
			// DPI awareness already set (likely via manifest), skip API call
			return nil
		}
	}

	if w32.HasSetProcessDpiAwarenessContextFunc() {
		// This is most recent version with the best results
		// supported beginning with Windows 10, version 1703
		return w32.SetProcessDpiAwarenessContext(w32.DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2)
	}

	if w32.HasSetProcessDpiAwarenessFunc() {
		// Supported beginning with Windows 8.1
		return w32.SetProcessDpiAwareness(w32.PROCESS_PER_MONITOR_DPI_AWARE)
	}

	if w32.HasSetProcessDPIAwareFunc() {
		// If none of the above is supported, fallback to SetProcessDPIAware
		// which is supported beginning with Windows Vista
		return w32.SetProcessDPIAware()
	}

	return errors.New("no DPI awareness method supported")
}
