//go:build linux && cgo && !purego && !(!android && fluidui) && !gtk3

package main

/*
#cgo pkg-config: gtk4 webkitgtk-6.0
#include <gtk/gtk.h>
#include <webkit/webkit.h>
static int webview_at(void *window,double x,double y){GtkWidget *root=gtk_window_get_child(GTK_WINDOW(window));GtkWidget *picked=gtk_widget_pick(root,x,y,GTK_PICK_DEFAULT);for(GtkWidget *p=picked;p;p=gtk_widget_get_parent(p))if(WEBKIT_IS_WEB_VIEW(p))return 1;return 0;}
*/
import "C"
import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func verifyNativeRegions(window *application.WebviewWindow, bounds application.Rect) error {
	return application.InvokeSyncWithError(func() error {
		for _, tc := range []struct {
			x, y    int
			browser bool
		}{{20, 20, true}, {20, 100, false}, {20, 140, true}, {0, 0, false}, {-5, 20, false}} {
			got := C.webview_at(window.NativeWindow(), C.double(bounds.X+tc.x), C.double(bounds.Y+tc.y)) != 0
			if got != tc.browser {
				return fmt.Errorf("GTK hit region %d,%d browser=%v want=%v", tc.x, tc.y, got, tc.browser)
			}
		}
		return nil
	})
}
