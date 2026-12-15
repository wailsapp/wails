//go:build linux && (purego || fluidui) && !gtk3 && !android && !server

package systemprefs

import (
	"os"
	"runtime"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/gtk4lib"
)

// The theme setting is written through a GValue, so read it back the same way: a wrong
// layout or type would leave the property as it was, or crash.
func TestSetWindowDarkSetsTheGTKSetting(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("GTK needs a display")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	gtkLibrary, _ := gtk4lib.Gtk.Open()
	gobject, _ := gtk4lib.GObject.Open()
	if gtkLibrary == 0 || gobject == 0 {
		t.Skip("GTK4 is not installed")
	}
	var initCheck func() int32
	var getProperty func(uintptr, string, *gValue)
	var getBoolean func(*gValue) int32
	purego.RegisterLibFunc(&initCheck, gtkLibrary, "gtk_init_check")
	purego.RegisterLibFunc(&getProperty, gobject, "g_object_get_property")
	purego.RegisterLibFunc(&getBoolean, gobject, "g_value_get_boolean")
	if initCheck() == 0 {
		t.Skip("GTK cannot open the display")
	}
	if !loadGTK() {
		t.Fatal("the GTK calls did not bind")
	}
	for _, dark := range []bool{true, false, true} {
		setWindowDark(0, dark)
		var value gValue
		gtk.valueInit(&value, gTypeBoolean)
		getProperty(gtk.settingsGetDefault(), "gtk-application-prefer-dark-theme", &value)
		if got := getBoolean(&value) != 0; got != dark {
			t.Fatalf("gtk-application-prefer-dark-theme = %t after asking for %t", got, dark)
		}
	}
}
