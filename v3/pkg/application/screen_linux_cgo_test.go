//go:build linux && cgo && !gtk3 && !android && !server && !purego && !fluidui

package application

import (
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/ebitengine/purego"
)

// Test-only Xlib/GTK entry points for the cgo GTK4 build. cgo cannot be used
// in *_test.go files, so these are resolved from the libraries the cgo binary
// already links (RTLD_DEFAULT) and called through purego.
var (
	cgoTestBindOnce       sync.Once
	cgoTestGTKInit        func() int32
	cgoTestDisplayDefault func() uintptr
	cgoTestDisplayName    func(uintptr) string
	cgoTestXOpenDisplay   func(uintptr) uintptr
	cgoTestXCloseDisplay  func(uintptr) int32
	cgoTestXRootWindow    func(uintptr) uintptr
	cgoTestXWarpPointer   func(uintptr, uintptr, uintptr, int32, int32, uint32, uint32, int32, int32) int32
	cgoTestXSync          func(uintptr, int32) int32
)

func bindCGOTestX11() {
	cgoTestBindOnce.Do(func() {
		reg := func(fptr any, name string) {
			sym, err := purego.Dlsym(purego.RTLD_DEFAULT, name)
			if err == nil && sym != 0 {
				purego.RegisterFunc(fptr, sym)
			}
		}
		reg(&cgoTestGTKInit, "gtk_init_check")
		reg(&cgoTestDisplayDefault, "gdk_display_get_default")
		reg(&cgoTestDisplayName, "gdk_display_get_name")
		reg(&cgoTestXOpenDisplay, "XOpenDisplay")
		reg(&cgoTestXCloseDisplay, "XCloseDisplay")
		reg(&cgoTestXRootWindow, "XDefaultRootWindow")
		reg(&cgoTestXWarpPointer, "XWarpPointer")
		reg(&cgoTestXSync, "XSync")
	})
}

// getMousePosition used to return the centre of the first monitor. With the
// X11 pointer query it follows the actual pointer and reports the monitor
// under it; on a multi-monitor X11 display the last monitor would be missed
// by the old first-monitor behaviour.
func TestCGOGetMousePositionFollowsPointerX11(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no display: run under xvfb-run -a")
	}
	bindCGOTestX11()
	if cgoTestGTKInit == nil || cgoTestDisplayDefault == nil || cgoTestDisplayName == nil ||
		cgoTestXOpenDisplay == nil || cgoTestXCloseDisplay == nil || cgoTestXRootWindow == nil ||
		cgoTestXWarpPointer == nil || cgoTestXSync == nil {
		t.Skip("Xlib/GTK entry points are unavailable")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if cgoTestGTKInit() == 0 {
		t.Skip("display is set but gtk_init_check failed")
	}
	display := cgoTestDisplayDefault()
	if display == 0 {
		t.Fatal("no default GDK display")
	}
	if name := cgoTestDisplayName(display); !strings.HasPrefix(name, ":") {
		t.Skipf("GDK display %q is not X11", name)
	}

	xdisplay := cgoTestXOpenDisplay(0)
	if xdisplay == 0 {
		t.Skip("cannot open the X11 display")
	}
	// Cleanups run LIFO: the pointer is restored before the connection closes.
	t.Cleanup(func() { cgoTestXCloseDisplay(xdisplay) })

	screens, err := getScreens(nil)
	if err != nil || len(screens) == 0 {
		t.Fatalf("getScreens = %v, %v", screens, err)
	}
	for _, screen := range screens {
		if screen.ScaleFactor != 1 {
			t.Skip("pointer coordinates are in X11 device pixels; this test assumes scale 1")
		}
	}
	target := screens[len(screens)-1]
	wantX := target.X + target.Size.Width/3
	wantY := target.Y + target.Size.Height/2
	root := cgoTestXRootWindow(xdisplay)
	if cgoTestXWarpPointer(xdisplay, 0, root, 0, 0, 0, 0, int32(wantX), int32(wantY)) == 0 {
		t.Fatal("XWarpPointer failed")
	}
	cgoTestXSync(xdisplay, 0)
	centre := screens[0]
	t.Cleanup(func() {
		cgoTestXWarpPointer(xdisplay, 0, root, 0, 0, 0, 0,
			int32(centre.X+centre.Size.Width/2), int32(centre.Y+centre.Size.Height/2))
		cgoTestXSync(xdisplay, 0)
	})

	gotX, gotY, gotScreen := getMousePosition()
	if gotScreen == nil {
		t.Fatal("getMousePosition returned no screen")
	}
	if gotX != wantX || gotY != wantY {
		t.Fatalf("getMousePosition = %d,%d, want pointer position %d,%d", gotX, gotY, wantX, wantY)
	}
	if gotScreen.X != target.X || gotScreen.Y != target.Y || gotScreen.Size != target.Size {
		t.Fatalf("getMousePosition screen = %+v, want %+v", gotScreen, target)
	}
}
