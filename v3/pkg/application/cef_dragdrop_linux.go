//go:build cef && !server && linux

package application

/*
#cgo pkg-config: gtk4

#include <stdlib.h>
#include "cef_shim_linux.h"
*/
import "C"

import "unsafe"

// File drops on Linux come from GTK, not from CEF.
//
// The macOS backend takes them from CEF's drag handler and parks the paths on
// the page for a JavaScript drop listener to complete, because there the drag
// reaches the browser and the DOM drop event - which carries File objects with
// no path - is the thing that needs finishing. None of that works here: a drop
// on the browser's X window reaches neither CEF's drag handler nor the page.
//
// So the toolkit accepts the drop instead, which is what the default Linux
// build does too, and the paths go straight to the window.

//export goCefDropEnter
func goCefDropEnter(windowID C.uint) {
	if window := cefDropWindow(uint(windowID)); window != nil {
		window.HandleDragEnter()
	}
}

//export goCefDropLeave
func goCefDropLeave(windowID C.uint) {
	if window := cefDropWindow(uint(windowID)); window != nil {
		window.HandleDragLeave()
	}
}

//export goCefDropFiles
func goCefDropFiles(windowID C.uint, paths **C.char, count C.int, x, y C.int) {
	window := cefDropWindow(uint(windowID))
	if window == nil {
		return
	}

	filenames := make([]string, 0, int(count))
	if count > 0 && paths != nil {
		for _, item := range unsafe.Slice(paths, int(count)) {
			filenames = append(filenames, C.GoString(item))
		}
	}
	if len(filenames) == 0 {
		return
	}

	// The coordinates are the toplevel's, and the browser fills it below the
	// menu bar, so they are the CSS pixels the frontend expects.
	window.InitiateFrontendDropProcessing(filenames, int(x), int(y))
}

// cefDropWindow resolves a window that asked for file drops, or nil.
func cefDropWindow(windowID uint) *WebviewWindow {
	window, ok := globalApplication.Window.GetByID(windowID)
	if !ok || window == nil {
		return nil
	}
	webviewWindow, ok := window.(*WebviewWindow)
	if !ok || !webviewWindow.options.EnableFileDrop {
		return nil
	}
	return webviewWindow
}
