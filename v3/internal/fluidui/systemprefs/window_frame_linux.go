//go:build linux && cgo && !android && !server && !purego && !(fluidui && !gtk3)

package systemprefs

/*
#cgo !gtk3 pkg-config: gtk4
#cgo gtk3 pkg-config: gtk+-3.0
#include <gtk/gtk.h>

static void preferDark(gboolean dark) {
	GtkSettings *settings = gtk_settings_get_default();
	if (settings != NULL) {
		g_object_set(settings, "gtk-application-prefer-dark-theme", dark, NULL);
	}
}
*/
import "C"

// setWindowDark asks GTK for the dark variant of the theme. That is a setting for the
// whole application, so the menu bar and any header bar follow it. A title bar drawn by
// the window manager is the window manager's.
func setWindowDark(_ uintptr, dark bool) {
	value := C.gboolean(0)
	if dark {
		value = 1
	}
	C.preferDark(value)
}
