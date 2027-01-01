//go:build linux && (purego || (fluidui && !gtk3)) && !android

package gtk4lib

import "testing"

func TestOpenFallsBack(t *testing.T) {
	// Only bogus names: every failed attempt is reported.
	handle, errs := Library{Names: []string{"libwails-no-such-lib.so.9", "libwails-no-such-lib.so"}}.Open()
	if handle != 0 {
		t.Fatalf("bogus library loaded: %#x", handle)
	}
	if len(errs) != 2 {
		t.Fatalf("dlopen errors = %q, want 2", errs)
	}
	// A real soname is found on the first candidate that exists.
	handle, errs = Library{Names: []string{"libwails-no-such-lib.so.9", GLib.Names[0]}}.Open()
	if handle == 0 || errs != nil {
		t.Fatalf("fallback to libglib failed: handle=%#x errs=%q", handle, errs)
	}
	again, _ := GLib.Open()
	if again != handle {
		t.Fatalf("opening libglib again gave %#x, not %#x", again, handle)
	}
}
