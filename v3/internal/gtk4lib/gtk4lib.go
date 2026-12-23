//go:build linux && (purego || (fluidui && !gtk3)) && !android

// Package gtk4lib names the GTK4 runtime libraries a build without cgo opens, so that
// everything which binds them opens the same ones.
package gtk4lib

import "github.com/ebitengine/purego"

// Library is one shared library: the sonames to try, most specific first, and the
// Debian/Ubuntu package that installs it. The unversioned name is tried last: it
// usually only exists when -dev packages are installed.
type Library struct {
	Install string
	Names   []string
}

var (
	GLib    = Library{"libglib2.0-0", []string{"libglib-2.0.so.0", "libglib-2.0.so"}}
	GObject = Library{"libglib2.0-0", []string{"libgobject-2.0.so.0", "libgobject-2.0.so"}}
	Gio     = Library{"libglib2.0-0", []string{"libgio-2.0.so.0", "libgio-2.0.so"}}
	Gtk     = Library{"libgtk-4-1", []string{"libgtk-4.so.1", "libgtk-4.so"}}
	WebKit  = Library{"libwebkitgtk-6.0-4", []string{"libwebkitgtk-6.0.so.4", "libwebkitgtk-6.0.so"}}
	JSC     = Library{"libjavascriptcoregtk-6.0-1", []string{"libjavascriptcoregtk-6.0.so.1", "libjavascriptcoregtk-6.0.so"}}
	Soup    = Library{"libsoup-3.0-0", []string{"libsoup-3.0.so.0", "libsoup-3.0.so"}}
)

// Open returns the handle of the first name that loads, or zero and why each failed.
// Opening a library again gives the handle it already has.
func (l Library) Open() (uintptr, []string) {
	var errs []string
	for _, name := range l.Names {
		handle, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil && handle != 0 {
			return handle, nil
		}
		if err != nil {
			errs = append(errs, err.Error())
		}
	}
	return 0, errs
}
