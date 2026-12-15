//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview

package wailsui

// Frosted glass behind a see-through window on Linux. Nothing in a window can see the
// desktop behind it on Wayland, so the blur has to come from the compositor, which
// blurs behind a surface that asks with ext-background-effect-v1 (KWin, as seen on
// Plasma 6.8). GTK 4.24 asks for it when a window has a CSS backdrop-filter, and owns
// the request: a surface may have only one, so this gives the window that CSS and lets
// GTK send it, with the window's rounded corners. To know whether the compositor will
// blur, it reads the compositor's offer on GTK's connection, on an event queue of its
// own so that GTK's events are never dispatched from here.
//
// Elsewhere, on GNOME, an X11 session or an older GTK, nothing is asked for, and a
// see-through window shows the desktop as it is.

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// blurCSS asks GTK for the compositor's blur behind a window. The radius is the
// compositor's to choose; GTK passes on only that there is one.
const blurCSS = `window.fluidui-blur { backdrop-filter: blur(24px); }`

// wlMessage and wlInterface are libwayland's struct wl_message and wl_interface.
type wlMessage struct {
	name, signature *byte
	types           *uintptr
}

type wlInterface struct {
	name        *byte
	version     int32
	methodCount int32
	methods     *wlMessage
	eventCount  int32
	events      *wlMessage
}

// ext_background_effect_manager_v1, as wayland-scanner would write it, for its one
// event. libwayland keeps pointers to it, so it lives for the life of the process.
var (
	effectManagerInterface wlInterface
	effectManagerMethods   [2]wlMessage
	effectManagerEvents    [1]wlMessage
	effectTypes            [4]uintptr
)

// capabilityBlur is ext_background_effect_manager_v1.capability.blur.
const capabilityBlur = 1

func cstring(s string) *byte { return &append([]byte(s), 0)[0] }

// cAddress is an address C gave, which Go's collector does not manage.
func cAddress(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

// blurSupport is what was found, once, on GTK's thread.
var blurSupport struct {
	once      sync.Once
	offered   bool // the compositor blurs, and GTK can ask it to
	manager   uintptr
	marshal   func(proxy uintptr, opcode uint32, iface uintptr, version, flags uint32, args unsafe.Pointer) uintptr
	listener  [2]uintptr // wl_registry_listener: global, global_remove
	effects   [1]uintptr // ext_background_effect_manager_v1 listener: capabilities
	blurs     bool
	cssLoaded bool
}

func init() {
	blurSupport.listener[0] = purego.NewCallback(func(data, registry uintptr, name uint32, iface uintptr, version uint32) uintptr {
		if blurSupport.manager == 0 && interfaceName(iface) == "ext_background_effect_manager_v1" {
			args := [4]uintptr{uintptr(name), uintptr(unsafe.Pointer(effectManagerInterface.name)), 1, 0}
			blurSupport.manager = blurSupport.marshal(registry, 0, uintptr(unsafe.Pointer(&effectManagerInterface)), 1, 0, unsafe.Pointer(&args))
		}
		return 0
	})
	blurSupport.listener[1] = purego.NewCallback(func(data, registry uintptr, name uint32) uintptr { return 0 })
	blurSupport.effects[0] = purego.NewCallback(func(data, manager uintptr, flags uint32) uintptr {
		blurSupport.blurs = flags&capabilityBlur != 0
		return 0
	})
	compositorBlurs = func() bool {
		var offered bool
		application.InvokeSync(func() { offered = blurOffered() })
		return offered
	}
}

// interfaceName reads the C string a registry event names an interface with.
func interfaceName(p uintptr) string {
	if p == 0 {
		return ""
	}
	name := (*byte)(cAddress(p))
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(name), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(name, n))
}

// openLoaded opens a library the process has already loaded, by the first of its names
// that answers, in a cgo build or a purego one.
func openLoaded(names ...string) uintptr {
	for _, name := range names {
		if handle, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil && handle != 0 {
			return handle
		}
	}
	return 0
}

type binding = struct {
	function any
	library  uintptr
	name     string
}

// bindAll registers each function, and reports whether every symbol was there.
func bindAll(bindings ...binding) bool {
	for _, b := range bindings {
		if b.library == 0 {
			return false
		}
		symbol, err := purego.Dlsym(b.library, b.name)
		if err != nil || symbol == 0 {
			return false
		}
		purego.RegisterFunc(b.function, symbol)
	}
	return true
}

// blurOffered answers, once, whether a window that asks gets the compositor's blur:
// GTK 4.24 or newer on Wayland, and a compositor offering ext-background-effect-v1
// with blur among its capabilities. It runs on GTK's thread.
func blurOffered() bool {
	blurSupport.once.Do(func() {
		gtk := openLoaded("libgtk-4.so.1", "libgtk-4.so")
		gobject := openLoaded("libgobject-2.0.so.0", "libgobject-2.0.so")
		wayland := openLoaded("libwayland-client.so.0")
		var (
			major, minor                 func() uint32
			defaultDisplay               func() uintptr
			displayOf                    func(display uintptr) uintptr
			typeFromName                 func(name string) uint64
			isA                          func(instance uintptr, gtype uint64) int32
			createQueue, createWrapper   func(uintptr) uintptr
			wrapperDestroy, destroyQueue func(uintptr)
			destroyProxy                 func(uintptr)
			setQueue                     func(proxy, queue uintptr)
			roundtripQueue               func(display, queue uintptr) int32
			addListener                  func(proxy uintptr, listener unsafe.Pointer, data uintptr) int32
			getVersion                   func(proxy uintptr) uint32
		)
		if !bindAll(
			binding{&major, gtk, "gtk_get_major_version"}, binding{&minor, gtk, "gtk_get_minor_version"},
			binding{&defaultDisplay, gtk, "gdk_display_get_default"},
			binding{&typeFromName, gobject, "g_type_from_name"}, binding{&isA, gobject, "g_type_check_instance_is_a"},
		) || major() != 4 || minor() < 24 {
			return
		}
		display := defaultDisplay()
		waylandDisplay := typeFromName("GdkWaylandDisplay")
		if display == 0 || waylandDisplay == 0 || isA(display, waylandDisplay) == 0 {
			return
		}
		if !bindAll(
			binding{&displayOf, gtk, "gdk_wayland_display_get_wl_display"},
			binding{&createQueue, wayland, "wl_display_create_queue"}, binding{&destroyQueue, wayland, "wl_event_queue_destroy"},
			binding{&createWrapper, wayland, "wl_proxy_create_wrapper"}, binding{&wrapperDestroy, wayland, "wl_proxy_wrapper_destroy"},
			binding{&destroyProxy, wayland, "wl_proxy_destroy"},
			binding{&setQueue, wayland, "wl_proxy_set_queue"}, binding{&roundtripQueue, wayland, "wl_display_roundtrip_queue"},
			binding{&addListener, wayland, "wl_proxy_add_listener"}, binding{&blurSupport.marshal, wayland, "wl_proxy_marshal_array_flags"},
			binding{&getVersion, wayland, "wl_proxy_get_version"},
		) {
			return
		}
		registryInterface, err := purego.Dlsym(wayland, "wl_registry_interface")
		if err != nil || registryInterface == 0 {
			return
		}
		wl := displayOf(display)
		if wl == 0 {
			return
		}
		// destroy, get_background_effect(new_id, object); capabilities(uint).
		effectManagerMethods = [2]wlMessage{
			{cstring("destroy"), cstring(""), &effectTypes[2]},
			{cstring("get_background_effect"), cstring("no"), &effectTypes[0]},
		}
		effectManagerEvents = [1]wlMessage{{cstring("capabilities"), cstring("u"), &effectTypes[2]}}
		effectManagerInterface = wlInterface{name: cstring("ext_background_effect_manager_v1"), version: 1,
			methodCount: 2, methods: &effectManagerMethods[0], eventCount: 1, events: &effectManagerEvents[0]}

		queue := createQueue(wl)
		defer destroyQueue(queue)
		wrapper := createWrapper(wl)
		setQueue(wrapper, queue)
		args := [1]uintptr{0}
		registry := blurSupport.marshal(wrapper, 1, registryInterface, getVersion(wrapper), 0, unsafe.Pointer(&args))
		wrapperDestroy(wrapper)
		if registry == 0 {
			return
		}
		defer destroyProxy(registry)
		addListener(registry, unsafe.Pointer(&blurSupport.listener[0]), 0)
		roundtripQueue(wl, queue) // the globals, and the manager bound
		if blurSupport.manager == 0 {
			return
		}
		addListener(blurSupport.manager, unsafe.Pointer(&blurSupport.effects[0]), 0)
		roundtripQueue(wl, queue)                                 // its capabilities
		blurSupport.marshal(blurSupport.manager, 0, 0, 1, 1, nil) // destroy: GTK holds its own
		blurSupport.offered = blurSupport.blurs
	})
	return blurSupport.offered
}

// askForBlur gives a GtkWindow the CSS that has GTK ask the compositor to blur behind
// it. It does nothing where the compositor would not. It runs on GTK's thread.
func askForBlur(window uintptr) {
	if window == 0 || !blurOffered() {
		return
	}
	gtk := openLoaded("libgtk-4.so.1", "libgtk-4.so")
	gobject := openLoaded("libgobject-2.0.so.0", "libgobject-2.0.so")
	var (
		newProvider    func() uintptr
		load           func(provider uintptr, css string)
		addForDisplay  func(display, provider uintptr, priority uint32)
		defaultDisplay func() uintptr
		addClass       func(widget uintptr, class string)
		unref          func(object uintptr)
	)
	if !bindAll(
		binding{&newProvider, gtk, "gtk_css_provider_new"}, binding{&load, gtk, "gtk_css_provider_load_from_string"},
		binding{&addForDisplay, gtk, "gtk_style_context_add_provider_for_display"},
		binding{&defaultDisplay, gtk, "gdk_display_get_default"}, binding{&addClass, gtk, "gtk_widget_add_css_class"},
		binding{&unref, gobject, "g_object_unref"},
	) {
		return
	}
	if !blurSupport.cssLoaded {
		provider := newProvider()
		load(provider, blurCSS)
		addForDisplay(defaultDisplay(), provider, 802) // GTK_STYLE_PROVIDER_PRIORITY_USER + 2
		unref(provider)
		blurSupport.cssLoaded = true
	}
	addClass(window, "fluidui-blur")
}
