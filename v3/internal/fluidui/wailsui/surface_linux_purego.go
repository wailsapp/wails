//go:build linux && (purego || fluidui) && !gtk3 && !android && !server

package wailsui

// The surface of surface_linux.c, for a build with no cgo. It is that file in Go, call
// for call, and a change to one belongs in the other.

import (
	"math"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type nativeSurface struct {
	area, window, ime uintptr
	// data is what GTK hands back to every callback: C memory holding the handle. It is
	// an address of the surface's own, as disconnecting by data must not match what
	// anything else connected to the window.
	data                             uintptr
	owner                            *surface
	bootstrapTick, continuousTick    uint32
	dragToken                        string
	pinchScale                       float64
	dragCancelled, dragFailed        bool
	dropInside                       bool
	dropX, dropY, pointerX, pointerY float64
	// The last press on a handle, by its event's time, for telling a double click.
	lastPressTime          uint32
	lastPressX, lastPressY float64
}

func (n *nativeSurface) usesX11() bool {
	x11 := g_type_from_name("GdkX11Display")
	return x11 != 0 && isA(gtk_widget_get_display(n.area), x11)
}

// Ebitengine owns one atlas/device per process. All areas reuse this exact
// context so textures, framebuffer objects and vertex arrays remain valid when
// switching windows. A display context outlives any individual native window, and this
// one stays when there is none, for the next to open.
var (
	rendererContext  uintptr
	activeDragSource uintptr
)

// surfaceOf is the surface a callback's data belongs to, and its native half.
func surfaceOf(data uintptr) (*surface, *nativeSurface) {
	s := getSurface(*(*uintptr)(cPointer(data)))
	return s, s.native
}

// A private boxed value has no MIME serialiser. GTK can transfer it between
// windows in this process, but the desktop cannot interpret a workspace token
// as text, a URI or a file to open. GLib copies and frees the token itself: the
// functions it is given are its own, not callbacks into Go.
var dragTokenGType uint64

func dragTokenType() uint64 {
	if dragTokenGType == 0 {
		copyToken, _ := purego.Dlsym(libGLib, "g_strdup")
		freeToken, _ := purego.Dlsym(libGLib, "g_free")
		dragTokenGType = g_boxed_type_register_static("FluidUIWorkspaceDragToken", copyToken, freeToken)
	}
	return dragTokenGType
}

var createContextCallback = purego.NewCallback(func(area, data uintptr) uintptr {
	if rendererContext == 0 {
		var failure uintptr
		context := gdk_display_create_gl_context(gtk_widget_get_display(area), &failure)
		if context != 0 {
			gdk_gl_context_set_required_version(context, 3, 0)
			gdk_gl_context_set_allowed_apis(context, gdkGLAPIGL|gdkGLAPIGLES)
			if gdk_gl_context_realize(context, &failure) == 0 {
				g_object_unref(context)
				context = 0
			}
		}
		if context == 0 {
			gtk_gl_area_set_error(area, failure)
			if failure != 0 {
				g_error_free(failure)
			}
			return 0
		}
		rendererContext = context
	}
	return g_object_ref(rendererContext)
})

var renderCallback = purego.NewCallback(func(area, context, data uintptr) uintptr {
	s, _ := surfaceOf(data)
	s.render()
	return 1
})

var unrealizeCallback = purego.NewCallback(func(widget, data uintptr) {
	s, _ := surfaceOf(data)
	s.unrealize()
})

// A frame can turn continuous frames on or off, so this names itself and is made in init.
var continuousFrameCallback uintptr

func init() { continuousFrameCallback = purego.NewCallback(continuousFrame) }

func continuousFrame(widget, clock, data uintptr) uintptr {
	s, n := surfaceOf(data)
	if gtk_gl_area_get_error(widget) != 0 {
		n.continuousTick = 0
		s.render()
		return 0 // G_SOURCE_REMOVE
	}
	gtk_gl_area_queue_render(widget)
	return 1 // G_SOURCE_CONTINUE
}

func (n *nativeSurface) setContinuous(active bool) {
	if active && n.continuousTick == 0 {
		n.continuousTick = gtk_widget_add_tick_callback(n.area, continuousFrameCallback, n.data, 0)
	} else if !active && n.continuousTick != 0 {
		gtk_widget_remove_tick_callback(n.area, n.continuousTick)
		n.continuousTick = 0
	}
}

// GtkGLArea may not emit render when context creation fails. One initial
// frame-clock callback reports that error after Go has received the surface.
var bootstrapCallback = purego.NewCallback(func(widget, clock, data uintptr) uintptr {
	s, n := surfaceOf(data)
	n.bootstrapTick = 0
	if gtk_gl_area_get_error(widget) != 0 {
		s.render()
	} else {
		gtk_gl_area_queue_render(widget)
	}
	return 0 // G_SOURCE_REMOVE
})

// toplevel is the GdkToplevel of the window the area is in, with the window, or zeros.
func (n *nativeSurface) toplevel() (root, native uintptr) {
	root = gtk_widget_get_root(n.area)
	if !isA(root, gtk_window_get_type()) {
		return 0, 0
	}
	native = gtk_native_get_surface(root)
	if !isA(native, gdk_toplevel_get_type()) {
		return root, 0
	}
	return root, native
}

// doubleClick reports a press on a handle close enough in time and place to the last
// to make a double click. GTK cannot count one: the window manager has taken the first
// press, and its release, to move the window.
func (n *nativeSurface) doubleClick(time uint32, x, y float64) bool {
	interval, distance := doubleClickSettings()
	double := n.lastPressTime != 0 && time-n.lastPressTime <= interval && math.Abs(x-n.lastPressX) <= distance && math.Abs(y-n.lastPressY) <= distance
	if double {
		n.lastPressTime = 0
	} else {
		n.lastPressTime, n.lastPressX, n.lastPressY = time, x, y
	}
	return double
}

// doubleClickSettings are GTK's, as the person set them, read once.
var doubleClickSettings = sync.OnceValues(func() (uint32, float64) {
	interval, distance := uint32(400), 5. // GTK's own defaults
	settings := gtk_settings_get_default()
	if settings == 0 {
		return interval, distance
	}
	read := func(name string) (int32, bool) {
		var value gValue
		g_value_init(&value, gTypeInt)
		defer g_value_unset(&value)
		g_object_get_property(settings, name, &value)
		got := g_value_get_int(&value)
		return got, got > 0
	}
	if v, ok := read("gtk-double-click-time"); ok {
		interval = uint32(v)
	}
	if v, ok := read("gtk-double-click-distance"); ok {
		distance = float64(v)
	}
	return interval, distance
})

// gTypeInt is G_TYPE_INT, a fundamental type: its number shifted by two.
const gTypeInt = 6 << 2

// motionCallback is for a pointer that moves and for one that enters.
var motionCallback = purego.NewCallback(func(controller uintptr, x, y float64, data uintptr) {
	s, n := surfaceOf(data)
	n.pointerX, n.pointerY = x, y
	s.pointer(x, y)
})

func (n *nativeSurface) windowEdge(x, y float64) int {
	if !n.owner.windowFrameless() {
		return -1
	}
	root := gtk_widget_get_root(n.area)
	if !isA(root, gtk_window_get_type()) {
		return -1
	}
	left, right := x < 5, x >= float64(gtk_widget_get_width(n.area)-5)
	top, bottom := y < 5, y >= float64(gtk_widget_get_height(n.area)-5)
	if gtk_window_get_resizable(root) == 0 || gtk_window_is_maximized(root) != 0 {
		return -1
	}
	switch {
	case top && left:
		return gdkEdgeNorthWest
	case top && right:
		return gdkEdgeNorthEast
	case top:
		return gdkEdgeNorth
	case bottom && left:
		return gdkEdgeSouthWest
	case bottom && right:
		return gdkEdgeSouthEast
	case bottom:
		return gdkEdgeSouth
	case left:
		return gdkEdgeWest
	case right:
		return gdkEdgeEast
	}
	return -1
}

func (n *nativeSurface) windowCursor(shape int) int {
	switch n.windowEdge(n.pointerX, n.pointerY) {
	case gdkEdgeNorthWest, gdkEdgeSouthEast:
		return 6
	case gdkEdgeNorthEast, gdkEdgeSouthWest:
		return 7
	case gdkEdgeNorth, gdkEdgeSouth:
		return 5
	case gdkEdgeWest, gdkEdgeEast:
		return 4
	}
	if n.owner.windowDrag(n.pointerX, n.pointerY) {
		return 0
	}
	return shape
}

// A frameless window still delegates movement and resizing to the compositor.
// Use the originating GDK event's device/time, required by Wayland's input serial.
func (n *nativeSurface) windowGesture(gesture uintptr, count int32, x, y float64) bool {
	if gtk_gesture_single_get_current_button(gesture) != 1 {
		return false
	}
	root, native := n.toplevel()
	event := gtk_event_controller_get_current_event(gesture)
	if native == 0 || event == 0 {
		return false
	}
	edge := n.windowEdge(x, y)
	if edge < 0 && !n.owner.windowDrag(x, y) {
		return false
	}
	var sx, sy float64
	if gdk_event_get_position(event, &sx, &sy) == 0 {
		return false
	}
	device := gdk_event_get_device(event)
	if device == 0 {
		return false
	}
	gtk_gesture_set_state(gesture, gtkEventSequenceClaimed)
	n.owner.windowGesture()
	switch {
	case edge >= 0:
		gdk_toplevel_begin_resize(native, int32(edge), device, 1, sx, sy, gdk_event_get_time(event))
	case count == 2 || n.doubleClick(gdk_event_get_time(event), x, y):
		n.lastPressTime = 0
		if gtk_window_is_maximized(root) != 0 {
			gtk_window_unmaximize(root)
		} else {
			gtk_window_maximize(root)
		}
	default:
		// The move starts on the press. Waiting for the pointer to pass a threshold
		// first, as GtkWindowHandle does, loses the way it has gone by then: a Wayland
		// compositor holds the window where it is under the pointer as the move starts,
		// and on a busy main thread the motion that passes the threshold comes late.
		gdk_toplevel_begin_move(native, device, 1, sx, sy, gdk_event_get_time(event))
	}
	return true
}

var pressCallback = purego.NewCallback(func(gesture uintptr, count int32, x, y float64, data uintptr) {
	s, n := surfaceOf(data)
	if n.windowGesture(gesture, count, x, y) {
		return
	}
	gtk_widget_grab_focus(n.area)
	s.button(gtk_gesture_single_get_current_button(gesture), true, x, y)
	// Leave the sequence available to GtkDragSource until it decides whether
	// the original press was on a transferable tab.
})

var releaseCallback = purego.NewCallback(func(gesture uintptr, count int32, x, y float64, data uintptr) {
	s, _ := surfaceOf(data)
	s.button(gtk_gesture_single_get_current_button(gesture), false, x, y)
})

// unshiftedKeyval is what the key types with no modifiers held, in the layout in
// use, or 0.
func unshiftedKeyval(n *nativeSurface, controller uintptr, code uint32) uint32 {
	var keyval uint32
	gdk_display_translate_key(gtk_widget_get_display(n.area), code, 0, int32(gtk_event_controller_key_get_group(controller)), &keyval, nil, nil, nil)
	return keyval
}

var keyPressCallback = purego.NewCallback(func(controller uintptr, key, code, state uint32, data uintptr) uintptr {
	if activeDragSource != 0 {
		if key == gdkKeyEscape {
			gtk_drag_source_drag_cancel(activeDragSource)
		}
		return 1
	}
	s, n := surfaceOf(data)
	event := gtk_event_controller_get_current_event(controller)
	s.beginKeyFilter()
	s.endKeyFilter(key, unshiftedKeyval(n, controller, code), state, gtk_im_context_filter_keypress(n.ime, event) != 0)
	return 1
})

var keyReleaseCallback = purego.NewCallback(func(controller uintptr, key, code, state uint32, data uintptr) {
	if activeDragSource != 0 {
		return
	}
	s, n := surfaceOf(data)
	// The input method may need the release. The UI hears it either way, and
	// ignores one for a key it never saw go down.
	gtk_im_context_filter_keypress(n.ime, gtk_event_controller_get_current_event(controller))
	s.key(key, unshiftedKeyval(n, controller, code), state, false)
})

var commitCallback = purego.NewCallback(func(context, text, data uintptr) {
	if activeDragSource != 0 {
		return
	}
	s, _ := surfaceOf(data)
	s.text(goString(text))
})

var preeditCallback = purego.NewCallback(func(context, data uintptr) {
	if activeDragSource != 0 {
		return
	}
	var text, attributes uintptr
	var cursor int32
	gtk_im_context_get_preedit_string(context, &text, &attributes, &cursor)
	s, _ := surfaceOf(data)
	s.preedit(takeString(text), int(cursor))
	if attributes != 0 {
		pango_attr_list_unref(attributes)
	}
})

var focusEnterCallback = purego.NewCallback(func(controller, data uintptr) {
	s, n := surfaceOf(data)
	gtk_im_context_focus_in(n.ime)
	s.focus(true)
})

var focusLeaveCallback = purego.NewCallback(func(controller, data uintptr) {
	s, n := surfaceOf(data)
	gtk_im_context_focus_out(n.ime)
	s.focus(false)
})

var scrollCallback = purego.NewCallback(func(controller uintptr, x, y float64, data uintptr) uintptr {
	event := gtk_event_controller_get_current_event(controller)
	precise := gtk_event_controller_scroll_get_unit(controller) == gdkScrollUnitSurface
	var time uint32
	if event != 0 {
		time = gdk_event_get_time(event)
	}
	s, _ := surfaceOf(data)
	s.scroll(-x, -y, precise, time)
	return 1
})

// GTK gives a pinch's scale from where it began, and the UI takes each change.
var pinchBeginCallback = purego.NewCallback(func(gesture, sequence, data uintptr) {
	_, n := surfaceOf(data)
	n.pinchScale = 1
})

var pinchChangeCallback = purego.NewCallback(func(gesture uintptr, scale float64, data uintptr) {
	s, n := surfaceOf(data)
	if scale <= 0 || n.pinchScale <= 0 {
		return
	}
	s.pinch(scale/n.pinchScale - 1)
	n.pinchScale = scale
})

// gdk_content_provider_new_typed takes its value as variable arguments, which cannot be
// called from here, so the token goes in a GValue. The boxed type copies it.
var dragPrepareCallback = purego.NewCallback(func(source uintptr, x, y float64, data uintptr) uintptr {
	s, n := surfaceOf(data)
	token := s.dragPrepare(x, y)
	if token == "" {
		return 0
	}
	n.dragToken = token
	n.dragCancelled, n.dragFailed = false, false
	var value gValue
	g_value_init(&value, dragTokenType())
	text := g_strdup(token)
	g_value_set_boxed(&value, text)
	g_free(text)
	provider := gdk_content_provider_new_for_value(&value)
	g_value_unset(&value)
	return provider
})

var dragCancelCallback = purego.NewCallback(func(source, drag uintptr, reason int32, data uintptr) uintptr {
	_, n := surfaceOf(data)
	n.dragCancelled = reason != gdkDragCancelNoTarget
	n.dragFailed = true
	return 1
})

var dragBeginCallback = purego.NewCallback(func(source, drag, data uintptr) {
	s, n := surfaceOf(data)
	activeDragSource = source
	gtk_im_context_reset(n.ime)
	label := gtk_label_new(s.dragBegin(n.dragToken))
	gtk_widget_set_margin_start(label, 14)
	gtk_widget_set_margin_end(label, 14)
	gtk_widget_set_margin_top(label, 8)
	gtk_widget_set_margin_bottom(label, 8)
	frame := gtk_frame_new(0)
	gtk_frame_set_child(frame, label)
	gtk_widget_add_css_class(frame, "background")
	gtk_drag_icon_set_child(gtk_drag_icon_get_for_drag(drag), frame)
	gdk_drag_set_hotspot(drag, 12, 12)
})

var dragEndCallback = purego.NewCallback(func(source, drag uintptr, deleteData int32, data uintptr) {
	s, n := surfaceOf(data)
	if activeDragSource == source {
		activeDragSource = 0
	}
	token := n.dragToken
	n.dragToken = ""
	if token != "" {
		s.dragEnd(token, deleteData != 0 && !n.dragFailed, n.dragCancelled)
	}
})

func (n *nativeSurface) evaluateDragTarget(target uintptr) uint32 {
	value := gtk_drop_target_get_value(target)
	// GTK waits for pending preload data before emitting ::drop, where the
	// application validates the token. Advertise a possible move meanwhile so
	// an immediate release isn't misreported to the source as "no target".
	if value == 0 {
		return gdkActionMove
	}
	if g_type_check_value_holds(value, dragTokenType()) == 0 {
		return 0
	}
	if n.owner.dragOver(goString(g_value_get_boxed(value)), n.dropX, n.dropY) {
		return gdkActionMove
	}
	return 0
}

// dragOverCallback is for a drag that moves over the area and for one that enters it.
var dragOverCallback = purego.NewCallback(func(target uintptr, x, y float64, data uintptr) uintptr {
	_, n := surfaceOf(data)
	n.dropInside = true
	n.dropX, n.dropY = x, y
	return uintptr(n.evaluateDragTarget(target))
})

var dragValueChangedCallback = purego.NewCallback(func(target, property, data uintptr) {
	_, n := surfaceOf(data)
	drop := gtk_drop_target_get_current_drop(target)
	if !n.dropInside || drop == 0 || gtk_drop_target_get_value(target) == 0 {
		return
	}
	// Preload completion doesn't emit motion. Refresh the docking preview and
	// native acceptance even if the user holds the pointer completely still.
	action := n.evaluateDragTarget(target)
	gdk_drop_status(drop, action, action)
	if action != 0 {
		gtk_widget_set_state_flags(n.area, gtkStateFlagDropActive, 0)
	} else {
		gtk_widget_unset_state_flags(n.area, gtkStateFlagDropActive)
	}
})

var dragLeaveCallback = purego.NewCallback(func(target, data uintptr) {
	s, n := surfaceOf(data)
	n.dropInside = false
	s.dragLeave()
})

var dragDropCallback = purego.NewCallback(func(target, value uintptr, x, y float64, data uintptr) uintptr {
	if g_type_check_value_holds(value, dragTokenType()) == 0 {
		return 0
	}
	s, _ := surfaceOf(data)
	return uintptr(gbool(s.dragDrop(goString(g_value_get_boxed(value)), x, y)))
})

var windowActiveChangedCallback = purego.NewCallback(func(object, property, data uintptr) {
	s, n := surfaceOf(data)
	s.windowActive(gtk_widget_get_visible(n.window) != 0 && gtk_window_is_active(n.window) != 0)
})

// framelessCSS rounds every corner, above the user's own stylesheet, which some desktops
// write to square a window's foot.
const framelessCSS = `window.fluidui-frameless.csd:not(.maximized):not(.fullscreen):not(.tiled):not(.tiled-top):not(.tiled-bottom):not(.tiled-left):not(.tiled-right) { border-radius: 8px; }`

var framelessStyled bool

// roundFrameless gives a frameless window GTK's rounded corners and shadow; see
// fluidui_window_round_frameless.
func roundFrameless(window unsafe.Pointer) {
	w := uintptr(window)
	if display := gdk_display_get_default(); !framelessStyled && display != 0 {
		provider := gtk_css_provider_new()
		gtk_css_provider_load_from_string(provider, framelessCSS)
		gtk_style_context_add_provider_for_display(display, provider, 801) // GTK_STYLE_PROVIDER_PRIORITY_USER + 1
		g_object_unref(provider)
		framelessStyled = true
	}
	gtk_widget_remove_css_class(w, "wails-frameless")
	gtk_widget_add_css_class(w, "fluidui-frameless")
	bar := gtk_box_new(0, 0) // GTK_ORIENTATION_HORIZONTAL
	gtk_widget_set_visible(bar, 0)
	gtk_window_set_titlebar(w, bar)
	gtk_window_set_decorated(w, 1)
}

func newNativeSurface(window unsafe.Pointer, handle uintptr) *nativeSurface {
	n := &nativeSurface{window: uintptr(window), owner: getSurface(handle)}
	// GTK calls back before this returns, and a callback finds this through its owner.
	n.owner.native = n
	n.data = g_malloc0(uint64(unsafe.Sizeof(handle)))
	*(*uintptr)(cPointer(n.data)) = handle
	connect(n.window, "notify::is-active", windowActiveChangedCallback, n.data)
	connect(n.window, "notify::visible", windowActiveChangedCallback, n.data)
	n.area = gtk_gl_area_new()
	connect(n.area, "create-context", createContextCallback, n.data)
	gtk_gl_area_set_required_version(n.area, 3, 0)
	gtk_gl_area_set_allowed_apis(n.area, gdkGLAPIGL|gdkGLAPIGLES)
	gtk_gl_area_set_has_depth_buffer(n.area, 0)
	gtk_gl_area_set_has_stencil_buffer(n.area, 1)
	gtk_widget_set_hexpand(n.area, 1)
	gtk_widget_set_vexpand(n.area, 1)
	gtk_widget_set_focusable(n.area, 1)
	gtk_widget_set_focus_on_click(n.area, 1)
	gtk_widget_set_name(n.area, "fluidui-content")
	n.ime = gtk_im_multicontext_new()
	gtk_im_context_set_client_widget(n.ime, n.area)
	gtk_im_context_set_use_preedit(n.ime, 1)
	connect(n.ime, "commit", commitCallback, n.data)
	connect(n.ime, "preedit-changed", preeditCallback, n.data)
	keys := gtk_event_controller_key_new()
	connect(keys, "key-pressed", keyPressCallback, n.data)
	connect(keys, "key-released", keyReleaseCallback, n.data)
	gtk_widget_add_controller(n.area, keys)
	pointer := gtk_event_controller_motion_new()
	connect(pointer, "motion", motionCallback, n.data)
	connect(pointer, "enter", motionCallback, n.data)
	gtk_widget_add_controller(n.area, pointer)
	click := gtk_gesture_click_new()
	gtk_gesture_single_set_button(click, 0)
	connect(click, "pressed", pressCallback, n.data)
	connect(click, "released", releaseCallback, n.data)
	gtk_widget_add_controller(n.area, click)
	source := gtk_drag_source_new()
	gtk_drag_source_set_actions(source, gdkActionMove)
	gtk_event_controller_set_propagation_phase(source, gtkPhaseCapture)
	connect(source, "prepare", dragPrepareCallback, n.data)
	connect(source, "drag-begin", dragBeginCallback, n.data)
	connect(source, "drag-cancel", dragCancelCallback, n.data)
	connect(source, "drag-end", dragEndCallback, n.data)
	gtk_widget_add_controller(n.area, source)
	target := gtk_drop_target_new(dragTokenType(), gdkActionMove)
	gtk_drop_target_set_preload(target, 1)
	connect(target, "notify::value", dragValueChangedCallback, n.data)
	connect(target, "enter", dragOverCallback, n.data)
	connect(target, "motion", dragOverCallback, n.data)
	connect(target, "leave", dragLeaveCallback, n.data)
	connect(target, "drop", dragDropCallback, n.data)
	gtk_widget_add_controller(n.area, target)
	focus := gtk_event_controller_focus_new()
	connect(focus, "enter", focusEnterCallback, n.data)
	connect(focus, "leave", focusLeaveCallback, n.data)
	gtk_widget_add_controller(n.area, focus)
	wheel := gtk_event_controller_scroll_new(gtkEventControllerScrollBothAxes)
	connect(wheel, "scroll", scrollCallback, n.data)
	gtk_widget_add_controller(n.area, wheel)
	zoom := gtk_gesture_zoom_new()
	connect(zoom, "begin", pinchBeginCallback, n.data)
	connect(zoom, "scale-changed", pinchChangeCallback, n.data)
	gtk_widget_add_controller(n.area, zoom)
	connect(n.area, "render", renderCallback, n.data)
	connect(n.area, "unrealize", unrealizeCallback, n.data)
	n.bootstrapTick = gtk_widget_add_tick_callback(n.area, bootstrapCallback, n.data, 0)

	content := gtk_window_get_child(n.window)
	if isA(content, gtk_overlay_get_type()) {
		content = gtk_overlay_get_child(content)
	}
	if isA(content, gtk_box_get_type()) {
		gtk_box_append(content, n.area)
	} else {
		gtk_window_set_child(n.window, n.area)
	}
	gtk_window_set_focus(n.window, n.area)
	return n
}

// A file manager offers a GdkFileList. The toolkit's own drags are a different type, on
// a target of their own.
var filesDroppedCallback = purego.NewCallback(func(target, value uintptr, x, y float64, data uintptr) uintptr {
	files := gdk_file_list_get_files(g_value_get_boxed(value))
	var paths []string
	// A GSList node is its data and then the next node.
	for node := files; node != 0; node = *(*uintptr)(unsafe.Add(cPointer(node), unsafe.Sizeof(node))) {
		if path := g_file_get_path(*(*uintptr)(cPointer(node))); path != 0 {
			paths = append(paths, takeString(path))
		}
	}
	g_slist_free(files)
	if len(paths) > 0 {
		s, _ := surfaceOf(data)
		s.filesDropped(paths, x, y)
	}
	return 1
})

func (n *nativeSurface) acceptFiles() {
	target := gtk_drop_target_new(gdk_file_list_get_type(), gdkActionCopy)
	connect(target, "drop", filesDroppedCallback, n.data)
	gtk_widget_add_controller(n.area, target)
}

func (n *nativeSurface) close() {
	n.setContinuous(false)
	if n.bootstrapTick != 0 {
		gtk_widget_remove_tick_callback(n.area, n.bootstrapTick)
	}

	disconnectByData(n.window, n.data)
	disconnectByData(n.area, n.data)
	controllers := gtk_widget_observe_controllers(n.area)
	for i := uint32(0); i < g_list_model_get_n_items(controllers); i++ {
		controller := g_list_model_get_item(controllers, i)
		if activeDragSource == controller {
			activeDragSource = 0
		}
		disconnectByData(controller, n.data)
		g_object_unref(controller)
	}
	g_object_unref(controllers)
	disconnectByData(n.ime, n.data)
	gtk_im_context_set_client_widget(n.ime, 0)
	g_object_unref(n.ime)
	g_free(n.data)
	n.data = 0
}

func (n *nativeSurface) makeCurrent()  { gtk_gl_area_make_current(n.area) }
func (n *nativeSurface) requestFrame() { gtk_gl_area_queue_render(n.area) }
func (n *nativeSurface) resetIME()     { gtk_im_context_reset(n.ime) }
func (n *nativeSurface) mapped() bool  { return gtk_widget_get_mapped(n.area) != 0 }

func (n *nativeSurface) restoreFramebuffer() {
	gtk_gl_area_make_current(n.area)
	gtk_gl_area_attach_buffers(n.area)
}

func (n *nativeSurface) glError() (string, bool) {
	failure := gtk_gl_area_get_error(n.area)
	if failure == 0 {
		return "", false
	}
	return goString(*(*uintptr)(unsafe.Add(cPointer(failure), 8))), true
}

func (n *nativeSurface) usesES() bool {
	return gdk_gl_context_get_use_es(gtk_gl_area_get_context(n.area)) != 0
}

func (n *nativeSurface) size() (width, height, scale int) {
	return int(gtk_widget_get_width(n.area)), int(gtk_widget_get_height(n.area)), int(gtk_widget_get_scale_factor(n.area))
}

func (n *nativeSurface) setCursor(name string) { gtk_widget_set_cursor_from_name(n.area, name) }

func (n *nativeSurface) caret(x, y, width, height int) {
	gtk_im_context_set_cursor_location(n.ime, &gdkRectangle{int32(x), int32(y), int32(width), int32(height)})
}

func (n *nativeSurface) writeText(text string) {
	gdk_clipboard_set_text(gtk_widget_get_clipboard(n.area), text)
}

func onMainContext() bool { return g_main_context_is_owner(g_main_context_default()) != 0 }

func keyvalToLower(keyval uint32) uint32 { return gdk_keyval_to_lower(keyval) }

// The OpenGL calls a capture makes, from the library the current context draws with.
type glLibrary struct {
	getIntegerv     func(uint32, *int32)
	readPixels      func(int32, int32, int32, int32, uint32, uint32, unsafe.Pointer)
	bindFramebuffer func(uint32, uint32)
	bindBuffer      func(uint32, uint32)
	pixelStorei     func(uint32, int32)
	getError        func() uint32
}

var desktopGL, embeddedGL *glLibrary

// currentGL binds each library once. It returns nil where the library or one of the
// calls is missing.
func currentGL() *glLibrary {
	context := gdk_gl_context_get_current()
	library, name := &desktopGL, "libGL.so.1"
	if context != 0 && gdk_gl_context_get_use_es(context) != 0 {
		library, name = &embeddedGL, "libGLESv2.so.2"
	}
	if *library != nil {
		return *library
	}
	handle, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil || handle == 0 {
		return nil
	}
	gl := &glLibrary{}
	for _, binding := range []struct {
		function any
		name     string
	}{
		{&gl.getIntegerv, "glGetIntegerv"}, {&gl.readPixels, "glReadPixels"}, {&gl.bindFramebuffer, "glBindFramebuffer"},
		{&gl.bindBuffer, "glBindBuffer"}, {&gl.pixelStorei, "glPixelStorei"}, {&gl.getError, "glGetError"},
	} {
		symbol, err := purego.Dlsym(handle, binding.name)
		if err != nil || symbol == 0 {
			return nil
		}
		purego.RegisterFunc(binding.function, symbol)
	}
	*library = gl
	return gl
}

func framebuffer() uint32 {
	bound := int32(-1)
	if gl := currentGL(); gl != nil {
		gl.getIntegerv(0x8CA6 /* GL_DRAW_FRAMEBUFFER_BINDING */, &bound)
	}
	return uint32(bound)
}

func readPixels(framebuffer uint32, width, height int, pixels []byte) uint32 {
	gl := currentGL()
	if gl == nil {
		return 0xffffffff
	}
	if failure := gl.getError(); failure != 0 {
		return failure
	}
	var readFBO, packBuffer, packAlignment, packRowLength, packSkipRows, packSkipPixels int32
	gl.getIntegerv(0x8CAA, &readFBO)
	gl.getIntegerv(0x88ED, &packBuffer)
	gl.getIntegerv(0x0D05, &packAlignment)
	gl.getIntegerv(0x0D02, &packRowLength)
	gl.getIntegerv(0x0D03, &packSkipRows)
	gl.getIntegerv(0x0D04, &packSkipPixels)
	gl.bindFramebuffer(0x8CA8, framebuffer) /* GL_READ_FRAMEBUFFER */
	gl.bindBuffer(0x88EB, 0)                /* GL_PIXEL_PACK_BUFFER */
	gl.pixelStorei(0x0D05, 1)
	gl.pixelStorei(0x0D02, 0)
	gl.pixelStorei(0x0D03, 0)
	gl.pixelStorei(0x0D04, 0)
	gl.readPixels(0, 0, int32(width), int32(height), 0x1908 /* RGBA */, 0x1401 /* UNSIGNED_BYTE */, unsafe.Pointer(&pixels[0]))
	failure := gl.getError()
	gl.bindFramebuffer(0x8CA8, uint32(readFBO))
	gl.bindBuffer(0x88EB, uint32(packBuffer))
	gl.pixelStorei(0x0D05, packAlignment)
	gl.pixelStorei(0x0D02, packRowLength)
	gl.pixelStorei(0x0D03, packSkipRows)
	gl.pixelStorei(0x0D04, packSkipPixels)
	return failure
}
