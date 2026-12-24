//go:build linux && (purego || fluidui) && !gtk3 && !android && !server

package application

// embedded_webview_linux.c for a build with no cgo: call for call, and a change to one
// belongs in the other.
//
// The C file defines three GTK widget classes with G_DEFINE_TYPE. Here they are
// registered with GObject at run time, and their class_init sets the same virtual
// functions by writing to the class structure. A stock widget cannot stand in for them:
// none clips its child to several rectangles and answers the pointer for the same ones.
// There are no headers to give the structure's layout, so the offsets below were read
// from them once, and embeddedWebViews checks the installed libraries against what they
// were read from before any class is registered.

import (
	"fmt"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Offsets and sizes in bytes on a 64-bit Linux, printed by a C program compiled against
// the GTK 4.14.5 and GLib 2.80.0 headers. GObjectClass and GtkWidgetClass are public
// structures of pointers and pointer-sized integers only, so amd64 and arm64 lay them
// out alike, and GTK 4 only ever takes from GtkWidgetClass's padding at its end.
const (
	gObjectClassSize    = 136 // sizeof(GObjectClass)
	gObjectClassDispose = 40  // offsetof(GObjectClass, dispose)

	gtkWidgetClassSize         = 408 // sizeof(GtkWidgetClass)
	gtkWidgetClassSizeAllocate = 200 // offsetof(GtkWidgetClass, size_allocate)
	gtkWidgetClassMeasure      = 232 // offsetof(GtkWidgetClass, measure)
	gtkWidgetClassSnapshot     = 320 // offsetof(GtkWidgetClass, snapshot)
	gtkWidgetClassContains     = 328 // offsetof(GtkWidgetClass, contains)
)

const (
	gtkOverflowHidden = 1 // GtkOverflow

	webkitPolicyDecisionTypeNavigationAction = 0 // WebKitPolicyDecisionType
	webkitPolicyDecisionTypeResponse         = 2
	webkitNetworkErrorCancelled              = 302 // WebKitNetworkError

	embeddedWebFixedKey = "fluidui-embedded-web-fixed"
)

// GTypeQuery
type gTypeQuery struct {
	gtype                   uint64
	name                    uintptr
	classSize, instanceSize uint32
}

// graphene_point_t, graphene_rect_t and GskRoundedRect: floats throughout.
type graphenePoint struct{ x, y float32 }
type grapheneRect struct{ x, y, width, height float32 }
type gskRoundedRect struct {
	bounds grapheneRect
	corner [4][2]float32
}

// Only a window with a webview inside GPU content calls these, so they are bound when
// one is first wanted. A missing one then costs that feature, not the application.
var (
	g_type_query                         func(uint64, *gTypeQuery)
	g_type_register_static_simple        func(uint64, string, uint32, uintptr, uint32, uintptr, uint32) uint64
	g_type_class_ref                     func(uint64) uintptr
	g_type_class_peek_parent             func(uintptr) uintptr
	g_error_matches                      func(uintptr, uint32, int32) int32
	g_signal_handlers_disconnect_matched func(uintptr, uint32, uint32, uint32, uintptr, uintptr, uintptr) uint32

	gtk_widget_get_type             func() uint64
	gtk_fixed_get_type              func() uint64
	gtk_text_view_get_type          func() uint64
	gtk_fixed_put                   func(uintptr, uintptr, float64, float64)
	gtk_fixed_move                  func(uintptr, uintptr, float64, float64)
	gtk_fixed_remove                func(uintptr, uintptr)
	gtk_overlay_new                 func() uintptr
	gtk_overlay_set_child           func(uintptr, uintptr)
	gtk_overlay_add_overlay         func(uintptr, uintptr)
	gtk_overlay_set_measure_overlay func(uintptr, uintptr, int32)
	gtk_window_get_child            func(uintptr) uintptr
	gtk_widget_get_visible          func(uintptr) int32
	gtk_widget_get_first_child      func(uintptr) uintptr
	gtk_widget_get_next_sibling     func(uintptr) uintptr
	gtk_widget_allocate             func(uintptr, int32, int32, int32, uintptr)
	gtk_widget_set_can_target       func(uintptr, int32)
	gtk_widget_set_overflow         func(uintptr, int32)
	gtk_widget_compute_point        func(uintptr, uintptr, *graphenePoint, *graphenePoint) int32
	gtk_widget_contains             func(uintptr, float64, float64) int32
	gtk_widget_snapshot_child       func(uintptr, uintptr, uintptr)
	gtk_widget_queue_draw           func(uintptr)
	gtk_snapshot_push_clip          func(uintptr, *grapheneRect)
	gtk_snapshot_push_rounded_clip  func(uintptr, *gskRoundedRect)
	gtk_snapshot_pop                func(uintptr)
	gsk_rounded_rect_init_from_rect func(*gskRoundedRect, *grapheneRect, float32) uintptr

	webkit_network_session_new_ephemeral                          func() uintptr
	webkit_settings_set_enable_javascript                         func(uintptr, int32)
	webkit_settings_set_javascript_can_open_windows_automatically func(uintptr, int32)
	webkit_web_view_load_html                                     func(uintptr, string, string)
	webkit_web_view_evaluate_javascript_finish                    func(uintptr, uintptr, *uintptr) uintptr
	jsc_value_to_json                                             func(uintptr, uint32) uintptr
	webkit_navigation_policy_decision_get_navigation_action       func(uintptr) uintptr
	webkit_navigation_action_get_request                          func(uintptr) uintptr
	webkit_uri_request_get_uri                                    func(uintptr) uintptr
	webkit_response_policy_decision_is_mime_type_supported        func(uintptr) int32
	webkit_policy_decision_use                                    func(uintptr)
	webkit_policy_decision_ignore                                 func(uintptr)
	webkit_file_chooser_request_cancel                            func(uintptr)
	webkit_download_cancel                                        func(uintptr)
	webkit_network_error_quark                                    func() uint32
)

// The three classes of the C file: the first two once embeddedWebViews has registered
// them, the web content once embeddedWebContent has.
var (
	browserLayerType    uint64  // FluidUIBrowserLayer, a GtkFixed
	embeddedBrowserType uint64  // FluidUIEmbeddedBrowser, a GtkWidget
	webContentType      uint64  // FluidUIWebContent, a WebKitWebView
	embeddedParentClass uintptr // GtkWidgetClass, for the dispose it chains to
)

type embeddedFunction struct {
	function any
	library  uintptr
	name     string
}

func bindEmbeddedFunctions(bindings []embeddedFunction) error {
	var missing []string
	for _, binding := range bindings {
		symbol, err := purego.Dlsym(binding.library, binding.name)
		if err != nil || symbol == 0 {
			missing = append(missing, binding.name)
			continue
		}
		purego.RegisterFunc(binding.function, symbol)
	}
	if len(missing) > 0 {
		return fmt.Errorf("a webview inside a GPU window needs GTK 4.12 and WebKitGTK 6.0 or newer; the installed libraries lack %s", strings.Join(missing, ", "))
	}
	return nil
}

// embeddedWebViews sets up the GTK overlay before the GL area is realised.
// No browser libraries are needed until a webview is added. Its error is
// why a webview cannot go inside GPU content here, and the GPU content is unaffected.
var embeddedWebViews = sync.OnceValue(func() error {
	if linuxLibsErr != nil {
		return linuxLibsErr
	}
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return fmt.Errorf("a webview inside a GPU window needs a 64-bit Linux in a purego build")
	}
	if err := bindEmbeddedFunctions([]embeddedFunction{
		{&g_type_query, libGObject, "g_type_query"}, {&g_type_register_static_simple, libGObject, "g_type_register_static_simple"},
		{&g_type_class_ref, libGObject, "g_type_class_ref"}, {&g_type_class_peek_parent, libGObject, "g_type_class_peek_parent"},
		{&g_error_matches, libGLib, "g_error_matches"},
		{&g_signal_handlers_disconnect_matched, libGObject, "g_signal_handlers_disconnect_matched"},
		{&gtk_widget_get_type, libGtk, "gtk_widget_get_type"}, {&gtk_fixed_get_type, libGtk, "gtk_fixed_get_type"},
		{&gtk_text_view_get_type, libGtk, "gtk_text_view_get_type"}, {&gtk_fixed_put, libGtk, "gtk_fixed_put"},
		{&gtk_fixed_move, libGtk, "gtk_fixed_move"}, {&gtk_fixed_remove, libGtk, "gtk_fixed_remove"},
		{&gtk_overlay_new, libGtk, "gtk_overlay_new"}, {&gtk_overlay_set_child, libGtk, "gtk_overlay_set_child"},
		{&gtk_overlay_add_overlay, libGtk, "gtk_overlay_add_overlay"},
		{&gtk_overlay_set_measure_overlay, libGtk, "gtk_overlay_set_measure_overlay"},
		{&gtk_window_get_child, libGtk, "gtk_window_get_child"}, {&gtk_widget_get_visible, libGtk, "gtk_widget_get_visible"},
		{&gtk_widget_get_first_child, libGtk, "gtk_widget_get_first_child"},
		{&gtk_widget_get_next_sibling, libGtk, "gtk_widget_get_next_sibling"}, {&gtk_widget_allocate, libGtk, "gtk_widget_allocate"},
		{&gtk_widget_set_can_target, libGtk, "gtk_widget_set_can_target"}, {&gtk_widget_set_overflow, libGtk, "gtk_widget_set_overflow"},
		{&gtk_widget_compute_point, libGtk, "gtk_widget_compute_point"}, {&gtk_widget_contains, libGtk, "gtk_widget_contains"},
		{&gtk_widget_snapshot_child, libGtk, "gtk_widget_snapshot_child"}, {&gtk_widget_queue_draw, libGtk, "gtk_widget_queue_draw"},
		{&gtk_snapshot_push_clip, libGtk, "gtk_snapshot_push_clip"},
		{&gtk_snapshot_push_rounded_clip, libGtk, "gtk_snapshot_push_rounded_clip"}, {&gtk_snapshot_pop, libGtk, "gtk_snapshot_pop"},
		// GSK is part of the GTK library.
		{&gsk_rounded_rect_init_from_rect, libGtk, "gsk_rounded_rect_init_from_rect"},
	}); err != nil {
		return err
	}
	if major, minor := gtk_get_major_version(), gtk_get_minor_version(); major != 4 || minor < 12 {
		return fmt.Errorf("a webview inside a GPU window needs GTK 4.12 or newer; this is GTK %d.%d", major, minor)
	}
	// The classes are written to at fixed offsets. Refuse a library whose structures are
	// not the size those offsets were read from, before anything is written.
	for _, class := range []struct {
		name  string
		gtype uint64
		size  uint32
	}{{"GObjectClass", gtype_Object(), gObjectClassSize}, {"GtkWidgetClass", gtk_widget_get_type(), gtkWidgetClassSize}} {
		var query gTypeQuery
		g_type_query(class.gtype, &query)
		if query.classSize != class.size {
			return fmt.Errorf("a webview inside a GPU window cannot be made: %s is %d bytes in the installed library, not the %d this build knows", class.name, query.classSize, class.size)
		}
	}
	var err error
	if browserLayerType, _, err = registerEmbeddedClass(gtk_fixed_get_type(), "FluidUIBrowserLayer", browserLayerClassInitPtr); err != nil {
		return err
	}
	var browserClass uintptr
	if embeddedBrowserType, browserClass, err = registerEmbeddedClass(gtk_widget_get_type(), "FluidUIEmbeddedBrowser", embeddedBrowserClassInitPtr); err != nil {
		return err
	}
	embeddedParentClass = g_type_class_peek_parent(browserClass)
	return nil
})

// embeddedWebContent registers the WebKitWebView subclass, once, when the first webview
// is made, as G_DEFINE_TYPE does in the cgo build. Its class_init runs WebKit's, which
// starts JavaScriptCore and installs its signal handlers, so a GPU window with no webview
// must never reach it: prepareEmbeddedWebViews uses embeddedWebViews alone.
var embeddedWebContent = sync.OnceValue(func() error {
	if err := embeddedWebViews(); err != nil {
		return err
	}
	if err := ensureWebKit(); err != nil {
		return err
	}
	if err := bindEmbeddedFunctions([]embeddedFunction{
		{&webkit_network_session_new_ephemeral, libWebKit, "webkit_network_session_new_ephemeral"},
		{&webkit_settings_set_enable_javascript, libWebKit, "webkit_settings_set_enable_javascript"},
		{&webkit_settings_set_javascript_can_open_windows_automatically, libWebKit, "webkit_settings_set_javascript_can_open_windows_automatically"},
		{&webkit_web_view_load_html, libWebKit, "webkit_web_view_load_html"},
		{&webkit_web_view_evaluate_javascript_finish, libWebKit, "webkit_web_view_evaluate_javascript_finish"},
		{&jsc_value_to_json, libJSC, "jsc_value_to_json"},
		{&webkit_navigation_policy_decision_get_navigation_action, libWebKit, "webkit_navigation_policy_decision_get_navigation_action"},
		{&webkit_navigation_action_get_request, libWebKit, "webkit_navigation_action_get_request"},
		{&webkit_uri_request_get_uri, libWebKit, "webkit_uri_request_get_uri"},
		{&webkit_response_policy_decision_is_mime_type_supported, libWebKit, "webkit_response_policy_decision_is_mime_type_supported"},
		{&webkit_policy_decision_use, libWebKit, "webkit_policy_decision_use"},
		{&webkit_policy_decision_ignore, libWebKit, "webkit_policy_decision_ignore"},
		{&webkit_file_chooser_request_cancel, libWebKit, "webkit_file_chooser_request_cancel"},
		{&webkit_download_cancel, libWebKit, "webkit_download_cancel"},
		{&webkit_network_error_quark, libWebKit, "webkit_network_error_quark"},
	}); err != nil {
		return err
	}
	var err error
	webContentType, _, err = registerEmbeddedClass(webkit_web_view_get_type(), "FluidUIWebContent", webContentClassInitPtr)
	return err
})

// registerEmbeddedClass is G_DEFINE_TYPE: a class the size of its parent's, whose
// class_init runs now, while nothing is being constructed. The class is kept for good,
// as a static type's is. No instance_init is given: Go sets an instance up once
// g_object_new has returned, so no Go runs inside construction.
func registerEmbeddedClass(parent uint64, name string, classInit uintptr) (gtype uint64, class uintptr, err error) {
	var query gTypeQuery
	g_type_query(parent, &query)
	if query.gtype == 0 || query.classSize < gtkWidgetClassSize {
		return 0, 0, fmt.Errorf("a webview inside a GPU window cannot be made: the parent class of %s is not a widget class", name)
	}
	gtype = g_type_register_static_simple(parent, name, query.classSize, classInit, query.instanceSize, 0, 0)
	if gtype == 0 {
		return 0, 0, fmt.Errorf("a webview inside a GPU window cannot be made: GObject refused the class %s", name)
	}
	return gtype, g_type_class_ref(gtype), nil
}

// setClassFunction writes one virtual function of a class.
func setClassFunction(class uintptr, offset uintptr, function uintptr) {
	*(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&class)), offset)) = function
}

// Empty overlay regions must pass pointer events through to the GPU surface.
var browserLayerClassInitPtr = purego.NewCallback(func(class, data uintptr) {
	setClassFunction(class, gtkWidgetClassContains, browserLayerContainsPtr)
})

var browserLayerContainsPtr = purego.NewCallback(func(widget uintptr, x, y float64) uintptr {
	point := graphenePoint{float32(x), float32(y)}
	for child := gtk_widget_get_first_child(widget); child != 0; child = gtk_widget_get_next_sibling(child) {
		var local graphenePoint
		if gtk_widget_get_visible(child) != 0 && gtk_widget_compute_point(widget, child, &point, &local) != 0 &&
			gtk_widget_contains(child, float64(local.x), float64(local.y)) != 0 {
			return 1
		}
	}
	return 0
})

// embeddedBrowser is what the C file keeps in an FluidUIEmbeddedBrowser instance. It is
// kept here, by the instance's address, so the instance stays the size of its parent's.
type embeddedBrowser struct {
	widget, browser, fixed uintptr
	clips                  []Rect
	radius                 float64
	owner                  *EmbeddedWebView
}

// embeddedBrowsers belongs to the GTK main thread. An entry goes when its widget is
// disposed, as GLib uses the address again.
var embeddedBrowsers = map[uintptr]*embeddedBrowser{}

var embeddedBrowserClassInitPtr = purego.NewCallback(func(class, data uintptr) {
	setClassFunction(class, gtkWidgetClassMeasure, embeddedMeasurePtr)
	setClassFunction(class, gtkWidgetClassSizeAllocate, embeddedAllocatePtr)
	setClassFunction(class, gtkWidgetClassSnapshot, embeddedSnapshotPtr)
	setClassFunction(class, gtkWidgetClassContains, embeddedContainsPtr)
	setClassFunction(class, gObjectClassDispose, embeddedDisposePtr)
})

var embeddedMeasurePtr = purego.NewCallback(func(widget uintptr, orientation, forSize int32, minimum, natural, minimumBaseline, naturalBaseline *int32) {
	*minimum, *natural, *minimumBaseline, *naturalBaseline = 0, 0, -1, -1
})

var embeddedAllocatePtr = purego.NewCallback(func(widget uintptr, width, height, baseline int32) {
	v := embeddedBrowsers[widget]
	if v == nil || v.browser == 0 {
		return
	}
	gtk_widget_allocate(v.browser, width, height, -1, 0)
	// WebKit's offscreen GtkTextView exists for IME only. It must not steal
	// pointer events at (0,0), which GTK picks before its parent's region test.
	for child := gtk_widget_get_first_child(v.browser); child != 0; child = gtk_widget_get_next_sibling(child) {
		if gTypeInstanceIsA(child, gtk_text_view_get_type()) {
			gtk_widget_set_can_target(child, 0)
		}
	}
})

var embeddedSnapshotPtr = purego.NewCallback(func(widget, snapshot uintptr) {
	v := embeddedBrowsers[widget]
	if v == nil || v.browser == 0 {
		return
	}
	bounds := grapheneRect{0, 0, float32(gtk_widget_get_width(widget)), float32(gtk_widget_get_height(widget))}
	var round gskRoundedRect
	gsk_rounded_rect_init_from_rect(&round, &bounds, float32(v.radius))
	gtk_snapshot_push_rounded_clip(snapshot, &round)
	for _, r := range v.clips {
		clip := grapheneRect{float32(r.X), float32(r.Y), float32(r.Width), float32(r.Height)}
		gtk_snapshot_push_clip(snapshot, &clip)
		gtk_widget_snapshot_child(widget, v.browser, snapshot)
		gtk_snapshot_pop(snapshot)
	}
	gtk_snapshot_pop(snapshot)
})

// embeddedRegionContains reports whether a point is where the browser shows: inside its
// rounded bounds and inside one of the rectangles the GPU content leaves it.
func embeddedRegionContains(width, height, radius float64, clips []Rect, x, y float64) bool {
	if x < 0 || y < 0 || x >= width || y >= height {
		return false
	}
	cx, cy := min(max(x, radius), width-radius), min(max(y, radius), height-radius)
	if (x-cx)*(x-cx)+(y-cy)*(y-cy) > radius*radius {
		return false
	}
	for _, r := range clips {
		if x >= float64(r.X) && y >= float64(r.Y) && x < float64(r.X+r.Width) && y < float64(r.Y+r.Height) {
			return true
		}
	}
	return false
}

func embeddedContains(widget uintptr, x, y float64) bool {
	v := embeddedBrowsers[widget]
	return v != nil && embeddedRegionContains(float64(gtk_widget_get_width(widget)), float64(gtk_widget_get_height(widget)), v.radius, v.clips, x, y)
}

var embeddedContainsPtr = purego.NewCallback(func(widget uintptr, x, y float64) uintptr {
	return uintptr(gbool(embeddedContains(widget, x, y)))
})

var embeddedDisposePtr = purego.NewCallback(func(object uintptr) {
	if v := embeddedBrowsers[object]; v != nil {
		if v.browser != 0 {
			gtk_widget_unparent(v.browser)
			v.browser = 0
		}
		delete(embeddedBrowsers, object)
	}
	// The parent's dispose is read from the parent's class: the instance's own class
	// has this function in that place.
	if dispose := *(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&embeddedParentClass)), gObjectClassDispose)); dispose != 0 {
		purego.SyscallN(dispose, object)
	}
})

// GTK picks descendant widgets before testing an ancestor's contains(). Put
// the region predicate on the WebKit event target itself as well.
var webContentClassInitPtr = purego.NewCallback(func(class, data uintptr) {
	setClassFunction(class, gtkWidgetClassContains, webContentContainsPtr)
})

var webContentContainsPtr = purego.NewCallback(func(widget uintptr, x, y float64) uintptr {
	parent := gtk_widget_get_parent(widget)
	return uintptr(gbool(parent != 0 && embeddedContains(parent, x, y)))
})

var embeddedPolicyPtr = purego.NewCallback(func(browser, decision uintptr, kind int32, data uintptr) uintptr {
	allowed := false
	switch kind {
	case webkitPolicyDecisionTypeNavigationAction:
		request := webkit_navigation_action_get_request(webkit_navigation_policy_decision_get_navigation_action(decision))
		v := embeddedBrowsers[data]
		allowed = v != nil && v.owner != nil && v.owner.allowNavigation(goString(webkit_uri_request_get_uri(request)))
	case webkitPolicyDecisionTypeResponse:
		allowed = webkit_response_policy_decision_is_mime_type_supported(decision) != 0
	}
	if allowed {
		webkit_policy_decision_use(decision)
	} else {
		webkit_policy_decision_ignore(decision)
	}
	return 1
})

var embeddedPermissionPtr = purego.NewCallback(func(browser, request, data uintptr) uintptr {
	webkit_permission_request_deny(request)
	return 1
})

var embeddedFileChooserPtr = purego.NewCallback(func(browser, request, data uintptr) uintptr {
	webkit_file_chooser_request_cancel(request)
	return 1
})

// A script dialog and a context menu are both handled by showing nothing.
var embeddedDialogPtr = purego.NewCallback(func(browser, dialog, data uintptr) uintptr { return 1 })
var embeddedContextPtr = purego.NewCallback(func(browser, menu, hit, data uintptr) uintptr { return 1 })

var embeddedDownloadPtr = purego.NewCallback(func(session, download, data uintptr) {
	webkit_download_cancel(download)
})

var embeddedLoadPtr = purego.NewCallback(func(browser uintptr, event int32, data uintptr) {
	if v := embeddedBrowsers[data]; event == webkitLoadFinished && v != nil && v.owner != nil {
		v.owner.loaded(nil)
	}
})

var embeddedFailurePtr = purego.NewCallback(func(browser uintptr, event int32, uri, failure, data uintptr) uintptr {
	v := embeddedBrowsers[data]
	if v != nil && v.owner != nil && g_error_matches(failure, webkit_network_error_quark(), webkitNetworkErrorCancelled) == 0 {
		v.owner.loaded(fmt.Errorf("%s", gErrorMessage(failure)))
	}
	return 1
})

// gErrorMessage is the message of a GError, which stays its owner's. GError is a quark
// and a code, four bytes each, and then the message.
func gErrorMessage(failure uintptr) string {
	return goString(*(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&failure)), 8)))
}

// newEmbeddedObject is g_object_new with the object properties given, which C passes
// as variable arguments. The names and values are C's memory for the call.
func newEmbeddedObject(gtype uint64, properties ...any) uintptr {
	count := len(properties) / 2
	if count == 0 {
		return g_object_new_with_properties(gtype, 0, 0, 0)
	}
	const pointerSize, valueSize = unsafe.Sizeof(uintptr(0)), unsafe.Sizeof(gValue{})
	names, values := g_malloc0(uint64(count)*uint64(pointerSize)), g_malloc0(uint64(count)*uint64(valueSize))
	for i := 0; i < count; i++ {
		*(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&names)), uintptr(i)*pointerSize)) = cString(properties[2*i].(string))
		value := values + uintptr(i)*valueSize
		g_value_init(value, gtype_Object())
		g_value_set_object(value, properties[2*i+1].(uintptr))
	}
	object := g_object_new_with_properties(gtype, uint32(count), names, values)
	for i := 0; i < count; i++ {
		g_free(*(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&names)), uintptr(i)*pointerSize)))
		g_value_unset(values + uintptr(i)*valueSize)
	}
	g_free(names)
	g_free(values)
	return object
}

// Install the overlay before Attach can realise a GPU surface. Reparenting an
// existing GtkGLArea destroys its GL context and the renderer's shared textures.
// Where the classes cannot be made nothing is installed, and the window is one of GPU
// content alone: newEmbeddedWebView says why.
func prepareEmbeddedWebViews(parent *WebviewWindow) {
	window := uintptr(parent.NativeWindow())
	if embeddedWebViews() != nil || g_object_get_data(window, embeddedWebFixedKey) != 0 {
		return
	}
	root := gtk_window_get_child(window)
	overlay := gtk_overlay_new()
	g_object_ref(root)
	gtk_window_set_child(window, 0)
	gtk_overlay_set_child(overlay, root)
	g_object_unref(root)
	gtk_window_set_child(window, overlay)
	fixed := newEmbeddedObject(browserLayerType)
	gtk_widget_set_hexpand(fixed, 1)
	gtk_widget_set_vexpand(fixed, 1)
	gtk_overlay_add_overlay(overlay, fixed)
	gtk_overlay_set_measure_overlay(overlay, fixed, 0)
	g_object_set_data(window, embeddedWebFixedKey, fixed)
}

type nativeEmbeddedWebView struct{ native *embeddedBrowser }

func newEmbeddedWebView(parent *WebviewWindow, owner *EmbeddedWebView) (embeddedWebViewImpl, error) {
	if err := embeddedWebViews(); err != nil {
		return nil, err
	}
	fixed := g_object_get_data(uintptr(parent.NativeWindow()), embeddedWebFixedKey)
	if fixed == 0 {
		return nil, fmt.Errorf("create native embedded webview")
	}
	if err := embeddedWebContent(); err != nil {
		return nil, err
	}
	v := &embeddedBrowser{widget: newEmbeddedObject(embeddedBrowserType), fixed: fixed, owner: owner}
	embeddedBrowsers[v.widget] = v
	gtk_widget_set_overflow(v.widget, gtkOverflowHidden)
	session := webkit_network_session_new_ephemeral()
	signalConnect(session, "download-started", embeddedDownloadPtr, 0)
	settings := webkit_settings_new()
	webkit_settings_set_enable_javascript(settings, gbool(owner.options.JavaScript))
	webkit_settings_set_javascript_can_open_windows_automatically(settings, 0)
	webkit_settings_set_enable_developer_extras(settings, 0)
	v.browser = newEmbeddedObject(webContentType, "network-session", session, "settings", settings)
	g_object_unref(session)
	g_object_unref(settings)
	gtk_widget_set_parent(v.browser, v.widget)
	signalConnect(v.browser, "decide-policy", embeddedPolicyPtr, v.widget)
	signalConnect(v.browser, "permission-request", embeddedPermissionPtr, 0)
	signalConnect(v.browser, "run-file-chooser", embeddedFileChooserPtr, 0)
	signalConnect(v.browser, "script-dialog", embeddedDialogPtr, 0)
	signalConnect(v.browser, "context-menu", embeddedContextPtr, 0)
	signalConnect(v.browser, "load-changed", embeddedLoadPtr, v.widget)
	signalConnect(v.browser, "load-failed", embeddedFailurePtr, v.widget)
	gtk_fixed_put(v.fixed, v.widget, 0, 0)
	gtk_widget_set_visible(v.widget, 0)
	return &nativeEmbeddedWebView{native: v}, nil
}

func (e *nativeEmbeddedWebView) layout(bounds Rect, clips []Rect, radius float64) error {
	v := e.native
	v.clips = append(v.clips[:0], clips...)
	v.radius = max(0, min(radius, float64(min(bounds.Width, bounds.Height))/2))
	gtk_fixed_move(v.fixed, v.widget, float64(bounds.X), float64(bounds.Y))
	gtk_widget_set_size_request(v.widget, int32(max(0, bounds.Width)), int32(max(0, bounds.Height)))
	gtk_widget_set_visible(v.widget, gbool(len(clips) > 0 && bounds.Width > 0 && bounds.Height > 0))
	gtk_widget_queue_draw(v.widget)
	return nil
}

func (e *nativeEmbeddedWebView) navigate(url string) error {
	webkit_web_view_load_uri(e.native.browser, url)
	return nil
}

func (e *nativeEmbeddedWebView) html(html string) error {
	webkit_web_view_load_html(e.native.browser, html, "about:blank")
	return nil
}

func (e *nativeEmbeddedWebView) focus() error {
	if gtk_widget_get_visible(e.native.widget) != 0 {
		gtk_widget_grab_focus(e.native.browser)
	}
	return nil
}

// embeddedEvaluations holds the scripts whose results are awaited, by the number GTK
// knows each one by. It belongs to the GTK main thread.
var (
	embeddedEvaluations    = map[uintptr]func(string, error){}
	lastEmbeddedEvaluation uintptr
)

var embeddedEvaluatedPtr = purego.NewCallback(func(object, result, data uintptr) {
	var failure uintptr
	value := webkit_web_view_evaluate_javascript_finish(object, result, &failure)
	text := "null"
	if value != 0 {
		if json := jsc_value_to_json(value, 0); json != 0 {
			text = takeGString(json)
		}
		g_object_unref(value)
	}
	var err error
	if failure != 0 {
		err = fmt.Errorf("%s", gErrorMessage(failure))
		g_error_free(failure)
	}
	callback := embeddedEvaluations[data]
	delete(embeddedEvaluations, data)
	if callback != nil {
		callback(text, err)
	}
})

func (e *nativeEmbeddedWebView) evaluate(script string, callback func(string, error)) error {
	lastEmbeddedEvaluation++
	embeddedEvaluations[lastEmbeddedEvaluation] = callback
	source := cString(script)
	defer g_free(source)
	webkit_web_view_evaluate_javascript(e.native.browser, source, -1, 0, 0, 0, embeddedEvaluatedPtr, lastEmbeddedEvaluation)
	return nil
}

func (e *nativeEmbeddedWebView) close() {
	v := e.native
	if v == nil {
		return
	}
	e.native = nil
	v.owner = nil
	g_signal_handlers_disconnect_matched(v.browser, embeddedSignalMatchData, 0, 0, 0, 0, v.widget)
	webkit_web_view_stop_loading(v.browser)
	// GTK disposes the widget once it has let go of it, and its entry goes then.
	gtk_fixed_remove(v.fixed, v.widget)
}

const embeddedSignalMatchData = 1 << 4 // G_SIGNAL_MATCH_DATA
