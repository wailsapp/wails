//go:build linux && (purego || fluidui) && !gtk3 && !android && !server && !gpuview

package application

import (
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

// The hit region is the rounded bounds cut down to the rectangles the GPU content
// leaves: the same answer the C file gives for the cases webviewcheck asks GTK about.
func TestEmbeddedRegionContains(t *testing.T) {
	clips := []Rect{{Width: 260, Height: 80}, {Y: 120, Width: 260, Height: 120}}
	for _, tc := range []struct {
		name string
		x, y float64
		want bool
	}{
		{"inside the first rectangle", 20, 20, true},
		{"in the gap between rectangles", 20, 100, false},
		{"inside the second rectangle", 20, 140, true},
		{"outside the rounded corner", 0, 0, false},
		{"just inside the rounded corner", 5, 5, true},
		{"left of the bounds", -5, 20, false},
		{"at the right edge", 260, 20, false},
		{"below the bounds", 20, 240, false},
		{"outside the bottom right corner", 259, 239, false},
	} {
		if got := embeddedRegionContains(260, 240, 14, clips, tc.x, tc.y); got != tc.want {
			t.Errorf("%s: (%v, %v) = %t, want %t", tc.name, tc.x, tc.y, got, tc.want)
		}
	}
	if embeddedRegionContains(260, 240, 14, nil, 20, 20) {
		t.Error("a browser with nothing visible took the pointer")
	}
	if !embeddedRegionContains(100, 100, 0, []Rect{{Width: 100, Height: 100}}, 0, 0) {
		t.Error("a square corner was cut")
	}
}

// inOwnProcess runs the test again in a process of its own and reports false, or
// reports true in that process. Registering a class writes into GObject's memory: a
// wrong offset is a crash, which must be this test's failure and no other's.
func inOwnProcess(t *testing.T) bool {
	t.Helper()
	const marker = "WAILS_EMBEDDED_WEBVIEW_TEST_CHILD"
	if os.Getenv(marker) != "" {
		return true
	}
	command := exec.Command(os.Args[0], "-test.run=^"+regexp.QuoteMeta(t.Name())+"$", "-test.count=1", "-test.v=true")
	command.Env = append(os.Environ(), marker+"=1")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("%s failed in its own process: %v\n%s", t.Name(), err, output)
	}
	return false
}

func classFunction(class uintptr, offset uintptr) uintptr {
	return *(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&class)), offset))
}

// The classes are made by writing virtual functions at offsets typed in from the GTK
// headers. This needs no display: it checks that each class has exactly the functions
// the C file gives it, in the places GTK looks for them, and its parent's elsewhere.
func TestEmbeddedClassesOverrideOnlyTheirOwnFunctions(t *testing.T) {
	if !inOwnProcess(t) {
		return
	}
	if linuxLibsErr != nil {
		t.Skip(linuxLibsErr)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := embeddedWebContent(); err != nil {
		t.Fatal(err)
	}
	const (
		show           = 136 // offsetof(GtkWidgetClass, show), the first after GObjectClass
		getRequestMode = 224 // the function before measure
		finalize       = 48  // offsetof(GObjectClass, finalize), the function after dispose
	)
	all := []uintptr{gObjectClassDispose, finalize, show, gtkWidgetClassSizeAllocate, getRequestMode, gtkWidgetClassMeasure, gtkWidgetClassSnapshot, gtkWidgetClassContains}
	for _, class := range []struct {
		name          string
		gtype, parent uint64
		own           map[uintptr]uintptr
	}{
		{"FluidUIBrowserLayer", browserLayerType, gtk_fixed_get_type(), map[uintptr]uintptr{gtkWidgetClassContains: browserLayerContainsPtr}},
		{"FluidUIEmbeddedBrowser", embeddedBrowserType, gtk_widget_get_type(), map[uintptr]uintptr{
			gtkWidgetClassMeasure: embeddedMeasurePtr, gtkWidgetClassSizeAllocate: embeddedAllocatePtr,
			gtkWidgetClassSnapshot: embeddedSnapshotPtr, gtkWidgetClassContains: embeddedContainsPtr, gObjectClassDispose: embeddedDisposePtr}},
		{"FluidUIWebContent", webContentType, webkit_web_view_get_type(), map[uintptr]uintptr{gtkWidgetClassContains: webContentContainsPtr}},
	} {
		if class.gtype == 0 || class.gtype != g_type_from_name(class.name) {
			t.Fatalf("%s is not registered", class.name)
		}
		var query, parentQuery gTypeQuery
		g_type_query(class.gtype, &query)
		g_type_query(class.parent, &parentQuery)
		if query.classSize != parentQuery.classSize || query.instanceSize != parentQuery.instanceSize {
			t.Errorf("%s is %d/%d bytes, its parent %d/%d", class.name, query.classSize, query.instanceSize, parentQuery.classSize, parentQuery.instanceSize)
		}
		own, parent := g_type_class_ref(class.gtype), g_type_class_ref(class.parent)
		if g_type_class_peek_parent(own) != parent {
			t.Errorf("%s does not derive from the class it was given", class.name)
		}
		for _, offset := range all {
			got, inherited := classFunction(own, offset), classFunction(parent, offset)
			if want, overridden := class.own[offset]; overridden {
				if got != want {
					t.Errorf("%s: the function at %d is %#x, not the override %#x", class.name, offset, got, want)
				}
			} else if got != inherited {
				t.Errorf("%s: the function at %d is %#x, not its parent's %#x", class.name, offset, got, inherited)
			}
		}
	}
	if embeddedParentClass != g_type_class_ref(gtk_widget_get_type()) {
		t.Error("dispose would not chain to GtkWidget's")
	}
	// gsk_rounded_rect_init_from_rect takes its radius as a float, not a double: a
	// wrong binding gives corners of nonsense.
	bounds := grapheneRect{0, 0, 260, 240}
	var round gskRoundedRect
	gsk_rounded_rect_init_from_rect(&round, &bounds, 14)
	if round.bounds != bounds || round.corner != [4][2]float32{{14, 14}, {14, 14}, {14, 14}, {14, 14}} {
		t.Errorf("rounded rectangle = %+v", round)
	}
}

// With a display there is a real window of native content with a browser in it: GTK is
// asked what the classes answer, so the overrides are reached the way a pointer and a
// layout pass reach them.
func TestEmbeddedBrowserAnswersGTK(t *testing.T) {
	if !runGTKTestInChild(t) {
		return
	}
	app := newTestLinuxApp(t)
	const id = 1901
	window, _, _, _ := windowNewContent(app.application, nilPointer, LinuxMenuStyleMenuBar, id, WebviewGpuPolicyNever, true)
	app.registerWindow(window, id)
	parent := &WebviewWindow{id: id}
	parent.impl = &linuxWebviewWindow{id: id, application: app.application, window: window, parent: parent}
	t.Cleanup(func() {
		app.unregisterWindowQuiet(window)
		gtk_window_destroy(uintptr(window))
	})
	if _, err := newEmbeddedWebView(parent, &EmbeddedWebView{}); err == nil {
		t.Fatal("a browser was made in a window with no layer for it")
	}
	prepareEmbeddedWebViews(parent)
	if err := embeddedWebViews(); err != nil {
		t.Fatal(err)
	}
	// Making the class runs WebKit's class_init, which starts JavaScriptCore: a GPU
	// window with no webview in it must not.
	if webContentType != 0 || g_type_from_name("FluidUIWebContent") != 0 {
		t.Fatal("preparing a GPU window registered the WebKit class before any webview was made")
	}
	layer := g_object_get_data(uintptr(window), embeddedWebFixedKey)
	if !gTypeInstanceIsA(layer, browserLayerType) {
		t.Fatal("the window has no browser layer")
	}
	prepareEmbeddedWebViews(parent)
	if g_object_get_data(uintptr(window), embeddedWebFixedKey) != layer {
		t.Fatal("preparing twice made a second layer")
	}

	impl, err := newEmbeddedWebView(parent, &EmbeddedWebView{options: EmbeddedWebViewOptions{JavaScript: true}})
	if err != nil {
		t.Fatal(err)
	}
	v := impl.(*nativeEmbeddedWebView).native
	if !gTypeInstanceIsA(v.browser, webkit_web_view_get_type()) || !gTypeInstanceIsA(v.browser, webContentType) {
		t.Fatal("the browser is not the web content class")
	}
	// A browser is made with two properties, which C passes as variable arguments: it
	// must come back holding the very objects it was given.
	session, settings := webkit_network_session_new_ephemeral(), webkit_settings_new()
	content := g_object_ref_sink(newEmbeddedObject(webContentType, "network-session", session, "settings", settings))
	if got := webkit_web_view_get_settings(content); got != settings {
		t.Errorf("a browser has settings %#x, not the %#x it was made with", got, settings)
	}
	g_object_unref(content)
	g_object_unref(session)
	g_object_unref(settings)
	minimum, natural := int32(-7), int32(-7)
	gtk_widget_measure(v.widget, gtkOrientationVertical, -1, &minimum, &natural, nil, nil)
	if minimum != 0 || natural != 0 {
		t.Errorf("measure = %d, %d, want 0, 0", minimum, natural)
	}

	bounds := Rect{X: 30, Y: 40, Width: 260, Height: 240}
	if err := impl.layout(bounds, []Rect{{Width: 260, Height: 80}, {Y: 120, Width: 260, Height: 120}}, 14); err != nil {
		t.Fatal(err)
	}
	gtk_window_set_default_size(uintptr(window), 400, 320)
	gtk_window_present(uintptr(window))
	for i := 0; i < 400 && gtk_widget_get_width(v.widget) != int32(bounds.Width); i++ {
		g_main_context_iteration(0, 0)
		time.Sleep(5 * time.Millisecond)
	}
	if width, height := gtk_widget_get_width(v.widget), gtk_widget_get_height(v.widget); width != 260 || height != 240 {
		t.Fatalf("the browser was allocated %dx%d, want 260x240", width, height)
	}
	if width := gtk_widget_get_width(v.browser); width != 260 {
		t.Errorf("the WebKit view inside is %d wide, want 260", width)
	}
	for _, tc := range []struct {
		x, y float64
		want bool
	}{{20, 20, true}, {20, 100, false}, {20, 140, true}, {0, 0, false}, {-5, 20, false}} {
		if got := gtk_widget_contains(v.widget, tc.x, tc.y) != 0; got != tc.want {
			t.Errorf("the browser at %v, %v: contains = %t, want %t", tc.x, tc.y, got, tc.want)
		}
		if got := gtk_widget_contains(v.browser, tc.x, tc.y) != 0; got != tc.want {
			t.Errorf("the WebKit view at %v, %v: contains = %t, want %t", tc.x, tc.y, got, tc.want)
		}
		// The layer covers the window, and takes the pointer only where a browser does.
		if got := gtk_widget_contains(layer, float64(bounds.X)+tc.x, float64(bounds.Y)+tc.y) != 0; got != tc.want {
			t.Errorf("the layer under the browser's %v, %v: contains = %t, want %t", tc.x, tc.y, got, tc.want)
		}
	}
	if gtk_widget_contains(layer, 350, 300) != 0 {
		t.Error("the layer took the pointer where there is no browser")
	}

	widget := v.widget
	impl.close()
	impl.close()
	// GTK lets go of a widget it has just laid out a moment after it is removed.
	for i := 0; i < 400 && embeddedBrowsers[widget] != nil; i++ {
		g_main_context_iteration(0, 0)
		time.Sleep(5 * time.Millisecond)
	}
	if embeddedBrowsers[widget] != nil {
		t.Error("a closed browser was never disposed")
	}
}
