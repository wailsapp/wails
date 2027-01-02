//go:build linux && (purego || fluidui) && !gtk3 && !android && !server

package application

// What a window of native content needs from GTK beyond what a webview window does:
// the ports of the matching parts of linux_cgo.c. These bindings are typed by hand, as
// the generator needs Clang and the GTK headers; move them to its manifest when it is
// next run.

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	gtk_widget_measure          func(uintptr, int32, int32, *int32, *int32, *int32, *int32)
	gtk_widget_realize          func(uintptr)
	gdk_surface_get_mapped      func(uintptr) int32
	gdk_toplevel_lower          func(uintptr) int32
	gdk_toplevel_get_type       func() uint64
	g_timeout_add               func(uint32, uintptr, uintptr) uint32
	g_idle_add_full             func(int32, uintptr, uintptr, uintptr) uint32
	g_signal_handler_disconnect func(uintptr, uint64)

	// Only a GTK built with its X11 backend has these.
	_native_gdk_x11_surface_set_user_time func(uintptr, uint32)
	_native_gdk_x11_monitor_get_workarea  func(uintptr, *gdkRectangle)

	// Xlib, where GDK has loaded it. See resolveX11Funcs.
	xGetWindowProperty func(display, window, property uintptr, offset, length int64, remove int32, kind uintptr, actualKind *uintptr, format *int32, count, remaining *uint64, data *uintptr) int32
	xFree              func(uintptr) int32
)

func registerNativeContentFunctions() {
	register(&gtk_widget_measure, libGtk, "gtk_widget_measure")
	register(&gtk_widget_realize, libGtk, "gtk_widget_realize")
	register(&gdk_surface_get_mapped, libGtk, "gdk_surface_get_mapped")
	register(&gdk_toplevel_lower, libGtk, "gdk_toplevel_lower")
	register(&gdk_toplevel_get_type, libGtk, "gdk_toplevel_get_type")
	register(&g_timeout_add, libGLib, "g_timeout_add")
	register(&g_idle_add_full, libGLib, "g_idle_add_full")
	register(&g_signal_handler_disconnect, libGObject, "g_signal_handler_disconnect")
	registerOptional(&_native_gdk_x11_surface_set_user_time, libGtk, "gdk_x11_surface_set_user_time")
	registerOptional(&_native_gdk_x11_monitor_get_workarea, libGtk, "gdk_x11_monitor_get_workarea")
}

const (
	gtkStyleProviderPriorityApplication = 600

	xaCardinal = 6 // XA_CARDINAL
)

// isX11Instance reports whether a GObject is of GDK's X11 type of that name. The type
// only exists where the X11 backend is in use.
func isX11Instance(instance uintptr, name string) bool {
	return gTypeInstanceIsA(instance, g_type_from_name(name))
}

// windowClearBackground lets what is behind a window show through where its content
// draws nothing. GTK4 does this with style, not a visual.
func windowClearBackground(window pointer) {
	provider := gtk_css_provider_new()
	gtk_css_provider_load_from_data(provider, "window.wails-see-through, window.wails-see-through #webview-box { background: transparent; }", -1)
	gtk_style_context_add_provider_for_display(gtk_widget_get_display(uintptr(window)), provider, gtkStyleProviderPriorityApplication)
	g_object_unref(provider)
	gtk_widget_add_css_class(uintptr(window), "wails-see-through")
}

// naturalHeight is how tall a widget wants to be.
func naturalHeight(widget pointer) int {
	var natural int32
	gtk_widget_measure(uintptr(widget), gtkOrientationVertical, -1, nil, &natural, nil, nil)
	return int(natural)
}

// showInactive maps a window without asking for focus: a user time of zero is how a
// client tells an X11 window manager not to give it any, and present would ask for it.
// Wayland has no such word, so what happens there is the compositor's.
func (w *linuxWebviewWindow) showInactive() {
	window := uintptr(w.window)
	gtk_widget_realize(window)
	if surface := toplevelForWindow(window); surface != 0 && _native_gdk_x11_surface_set_user_time != nil && isX11Instance(surface, "GdkX11Surface") {
		_native_gdk_x11_surface_set_user_time(surface, 0)
	}
	gtk_widget_set_visible(window, 1)
	windowApplyPendingAlwaysOnTop(window)
	// A window manager raises what it maps, focused or not, and this one is to stay
	// out of the way. Lowering is a request, so a Wayland compositor may not.
	if mapped := toplevelForWindow(window); gTypeInstanceIsA(mapped, gdk_toplevel_get_type()) {
		gdk_toplevel_lower(mapped)
	}
}

// windowX11Frame is the size of a mapped window's content, the size of that with the
// window manager's frame, and the work area of its monitor. Only X11 can tell. A window
// manager that draws no frame has no extents, and the frame is then the content.
func windowX11Frame(window pointer) (width, height, frameWidth, frameHeight int, workArea Rect, ok bool) {
	surface := toplevelForWindow(uintptr(window))
	if surface == 0 {
		return
	}
	display := gdk_surface_get_display(surface)
	if !isX11Display(display) {
		return
	}
	monitor := gdk_display_get_monitor_at_surface(display, surface)
	if monitor == 0 || _native_gdk_x11_monitor_get_workarea == nil || !isX11Instance(monitor, "GdkX11Monitor") {
		return
	}
	var area gdkRectangle
	_native_gdk_x11_monitor_get_workarea(monitor, &area)
	workArea = Rect{X: int(area.x), Y: int(area.y), Width: int(area.width), Height: int(area.height)}
	width, height = int(gdk_surface_get_width(surface)), int(gdk_surface_get_height(surface))
	frameWidth, frameHeight = width, height

	xdisplay, xwindow, found := x11WindowForGtkWindow(uintptr(window))
	if !found || xGetWindowProperty == nil || xInternAtom == nil || xFree == nil {
		return width, height, frameWidth, frameHeight, workArea, true
	}
	var kind, data uintptr
	var format int32
	var count, remaining uint64
	extents := xInternAtom(xdisplay, "_NET_FRAME_EXTENTS", 0)
	if xGetWindowProperty(xdisplay, xwindow, extents, 0, 4, 0, xaCardinal, &kind, &format, &count, &remaining, &data) == 0 && data != 0 {
		if kind == xaCardinal && format == 32 && count == 4 {
			// Xlib gives a 32-bit property as longs: left, right, top, bottom.
			sides := unsafe.Slice((*int64)(*(*unsafe.Pointer)(unsafe.Pointer(&data))), 4)
			frameWidth += int(sides[0] + sides[1])
			frameHeight += int(sides[2] + sides[3])
		}
		xFree(data)
	}
	return width, height, frameWidth, frameHeight, workArea, true
}

// screenWorkArea returns the area panels and docks leave free, in X11 pixels, and
// whether it could be determined at all. right is the right edge of the rightmost monitor
// in the same pixels, or 0 if the scale of the monitor applies.
//
// It is the port of screen_work_area in linux_cgo.c, which says why the X11 root window
// is asked, also from a Wayland app.
func screenWorkArea() (area Rect, right int, ok bool) {
	resolveX11Funcs()
	if xOpenDisplay == nil || xCloseDisplay == nil || xDefaultRootWindow == nil || xDefaultScreen == nil ||
		xDisplayWidth == nil || xInternAtom == nil || xGetWindowProperty == nil || xFree == nil {
		return
	}
	xdisplay := xOpenDisplay(0)
	if xdisplay == 0 {
		return
	}
	defer xCloseDisplay(xdisplay)

	areas := rootCardinals(xdisplay, "_NET_WORKAREA")
	if len(areas) < 4 {
		return
	}
	// There is one rectangle for each virtual desktop.
	if desktop := rootCardinals(xdisplay, "_NET_CURRENT_DESKTOP"); len(desktop) > 0 && desktop[0] >= 0 && desktop[0] < int64(len(areas)/4) {
		areas = areas[desktop[0]*4:]
	}
	if !isX11Display(gdk_display_get_default()) {
		right = x11MonitorsRight(xdisplay)
	}
	area = Rect{X: int(areas[0]), Y: int(areas[1]), Width: int(areas[2]), Height: int(areas[3])}
	return area, right, area.Width > 0 && area.Height > 0
}

// xrrMonitorInfo is XRRMonitorInfo.
type xrrMonitorInfo struct {
	name                                       uint64
	primary, automatic, noutput                int32
	x, y, width, height, widthInMM, heightInMM int32
	outputs                                    uintptr
}

// x11MonitorsRight is the right edge of the rightmost monitor, in X11 pixels. The root
// window is no substitute: Xwayland may make it larger than the monitors.
func x11MonitorsRight(xdisplay uintptr) int {
	var major, minor, count int32
	var monitors uintptr
	// A server older than RandR 1.5 answers the request with an error, and Xlib exits
	// the process on one.
	if xrrQueryVersion != nil && xrrGetMonitors != nil &&
		xrrQueryVersion(xdisplay, &major, &minor) != 0 && (major > 1 || major == 1 && minor >= 5) {
		monitors = xrrGetMonitors(xdisplay, xDefaultRootWindow(xdisplay), 1, &count)
	}
	if monitors == 0 {
		return int(xDisplayWidth(xdisplay, xDefaultScreen(xdisplay)))
	}
	defer xFree(monitors)
	right := 0
	for _, monitor := range unsafe.Slice((*xrrMonitorInfo)(*(*unsafe.Pointer)(unsafe.Pointer(&monitors))), int(count)) {
		right = max(right, int(monitor.x+monitor.width))
	}
	return right
}

// rootCardinals reads a CARDINAL list from the X11 root window. It is empty if the
// property is missing or malformed.
func rootCardinals(xdisplay uintptr, name string) []int64 {
	property := xInternAtom(xdisplay, name, 1)
	if property == 0 {
		return nil
	}
	var kind, data uintptr
	var format int32
	var count, remaining uint64
	if xGetWindowProperty(xdisplay, xDefaultRootWindow(xdisplay), property, 0, 4096, 0, xaCardinal, &kind, &format, &count, &remaining, &data) != 0 || data == 0 {
		return nil
	}
	defer xFree(data)
	if kind != xaCardinal || format != 32 {
		return nil
	}
	// Xlib gives a 32-bit property as longs.
	return append([]int64(nil), unsafe.Slice((*int64)(*(*unsafe.Pointer)(unsafe.Pointer(&data))), int(count))...)
}

// A window manager frames a window a moment after GDK calls it mapped, and GDK has no
// signal for that, so this looks for the frame. One that never comes is not a fault: a
// window manager may draw none, and then the content is the whole window.
const (
	windowFrameChecks  = 40
	windowFrameCheckMS = 50
)

type windowFrameWait struct {
	window  uintptr
	id      uint
	checks  int
	handler uint64 // the signal it is waiting on
}

// windowFrameWaits holds the waits in progress, by the number GTK knows each one by.
// It belongs to the GTK main thread.
var (
	windowFrameWaits    = map[uintptr]*windowFrameWait{}
	lastWindowFrameWait uintptr
)

var checkWindowFramePtr = purego.NewCallback(func(data uintptr) uintptr {
	wait := windowFrameWaits[data]
	width, height, frameWidth, frameHeight, _, ok := windowX11Frame(pointer(wait.window))
	framed := ok && width > 1 && height > 1 && (frameWidth > width || frameHeight > height)
	if wait.checks--; !framed && wait.checks > 0 {
		return gSourceContinue
	}
	if framed {
		windowFramed(wait.id)
	}
	g_object_unref(wait.window)
	delete(windowFrameWaits, data)
	return gSourceRemove
})

var onSurfaceMappedForFramePtr = purego.NewCallback(func(surface, pspec, data uintptr) {
	if gdk_surface_get_mapped(surface) == 0 {
		return
	}
	g_signal_handler_disconnect(surface, windowFrameWaits[data].handler)
	g_timeout_add(windowFrameCheckMS, checkWindowFramePtr, data)
})

var onWindowRealizedForFramePtr = purego.NewCallback(func(widget, data uintptr) {
	g_signal_handler_disconnect(widget, windowFrameWaits[data].handler)
	watchSurfaceForFrame(widget, data)
})

func watchSurfaceForFrame(window, data uintptr) {
	if surface := gtk_native_get_surface(window); surface != 0 {
		windowFrameWaits[data].handler = g_signal_connect_data(surface, "notify::mapped", onSurfaceMappedForFramePtr, data, 0, 0)
	}
}

// fitFrameWhenShown calls windowFramed once, when the window is first on screen with a
// frame around it. Only X11 reports one, so anywhere else it never calls.
func (w *linuxWebviewWindow) fitFrameWhenShown() {
	window := uintptr(w.window)
	if !isX11Display(gtk_widget_get_display(window)) {
		return
	}
	lastWindowFrameWait++
	data := lastWindowFrameWait
	windowFrameWaits[data] = &windowFrameWait{window: g_object_ref(window), id: w.parent.id, checks: windowFrameChecks}
	if gtk_widget_get_realized(window) != 0 {
		watchSurfaceForFrame(window, data)
	} else {
		windowFrameWaits[data].handler = g_signal_connect_data(window, "realize", onWindowRealizedForFramePtr, data, 0, 0)
	}
}
