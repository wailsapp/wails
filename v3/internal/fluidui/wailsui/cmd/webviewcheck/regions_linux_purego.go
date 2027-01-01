//go:build linux && (purego || (!android && fluidui)) && !gtk3

package main

import (
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/gtk4lib"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// webviewAt reports whether GTK would give a pointer at x, y in the window's content to
// a WebKit view. The libraries are the ones the application has open.
func webviewAt() (func(window uintptr, x, y float64) bool, error) {
	gtk, _ := gtk4lib.Gtk.Open()
	gobject, _ := gtk4lib.GObject.Open()
	webkit, _ := gtk4lib.WebKit.Open()
	if gtk == 0 || gobject == 0 || webkit == 0 {
		return nil, fmt.Errorf("GTK4 and WebKitGTK are not loaded")
	}
	var (
		windowChild func(uintptr) uintptr
		pick        func(uintptr, float64, float64, int32) uintptr
		parent      func(uintptr) uintptr
		isA         func(uintptr, uint64) int32
		webViewType func() uint64
	)
	purego.RegisterLibFunc(&windowChild, gtk, "gtk_window_get_child")
	purego.RegisterLibFunc(&pick, gtk, "gtk_widget_pick")
	purego.RegisterLibFunc(&parent, gtk, "gtk_widget_get_parent")
	purego.RegisterLibFunc(&isA, gobject, "g_type_check_instance_is_a")
	purego.RegisterLibFunc(&webViewType, webkit, "webkit_web_view_get_type")
	return func(window uintptr, x, y float64) bool {
		const pickDefault = 0 // GTK_PICK_DEFAULT
		for widget := pick(windowChild(window), x, y, pickDefault); widget != 0; widget = parent(widget) {
			if isA(widget, webViewType()) != 0 {
				return true
			}
		}
		return false
	}, nil
}

func verifyNativeRegions(window *application.WebviewWindow, bounds application.Rect) error {
	return application.InvokeSyncWithError(func() error {
		at, err := webviewAt()
		if err != nil {
			return err
		}
		for _, tc := range []struct {
			x, y    int
			browser bool
		}{{20, 20, true}, {20, 100, false}, {20, 140, true}, {0, 0, false}, {-5, 20, false}} {
			got := at(uintptr(window.NativeWindow()), float64(bounds.X+tc.x), float64(bounds.Y+tc.y))
			if got != tc.browser {
				return fmt.Errorf("GTK hit region %d,%d browser=%v want=%v", tc.x, tc.y, got, tc.browser)
			}
		}
		return nil
	})
}
