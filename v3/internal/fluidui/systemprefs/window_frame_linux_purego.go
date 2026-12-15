//go:build linux && (purego || fluidui) && !gtk3 && !android && !server

package systemprefs

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/gtk4lib"
)

// gValue mirrors GValue: a GType and two words of payload.
type gValue struct {
	gtype uint64
	data  [2]uint64
}

var gtk struct {
	settingsGetDefault func() uintptr
	objectSetProperty  func(uintptr, string, *gValue)
	valueInit          func(*gValue, uint64) uintptr
	valueSetBoolean    func(*gValue, int32)
}

// loadGTK binds the four calls below from the libraries the application has open. It
// reports false where one is missing, and the theme is then left as it is.
var loadGTK = sync.OnceValue(func() bool {
	gtkLibrary, _ := gtk4lib.Gtk.Open()
	gobject, _ := gtk4lib.GObject.Open()
	for _, binding := range []struct {
		function any
		library  uintptr
		name     string
	}{
		{&gtk.settingsGetDefault, gtkLibrary, "gtk_settings_get_default"},
		{&gtk.objectSetProperty, gobject, "g_object_set_property"},
		{&gtk.valueInit, gobject, "g_value_init"},
		{&gtk.valueSetBoolean, gobject, "g_value_set_boolean"},
	} {
		if binding.library == 0 {
			return false
		}
		symbol, err := purego.Dlsym(binding.library, binding.name)
		if err != nil || symbol == 0 {
			return false
		}
		purego.RegisterFunc(binding.function, symbol)
	}
	return true
})

const gTypeBoolean = 5 << 2 // G_TYPE_BOOLEAN, a fundamental type

// setWindowDark asks GTK for the dark variant of the theme. That is a setting for the
// whole application, so the menu bar and any header bar follow it. A title bar drawn by
// the window manager is the window manager's. g_object_set takes its values as variable
// arguments, which cannot be called from here, so the value goes in a GValue.
func setWindowDark(_ uintptr, dark bool) {
	if !loadGTK() {
		return
	}
	settings := gtk.settingsGetDefault()
	if settings == 0 {
		return
	}
	var value gValue
	gtk.valueInit(&value, gTypeBoolean)
	if dark {
		gtk.valueSetBoolean(&value, 1)
	}
	gtk.objectSetProperty(settings, "gtk-application-prefer-dark-theme", &value)
}
