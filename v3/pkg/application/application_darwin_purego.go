//go:build darwin && purego && !ios && !server

package application

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/objcblock"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// The shared application delegate instance and the terminate-behaviour flag
// (stored Go-side rather than as an Objective-C property).
var (
	appDelegate                            id
	appShouldTerminateAfterLastWindowClose bool
	// appShuttingDown mirrors the cgo delegate's shuttingDown property so
	// applicationShouldTerminate: runs cleanup() at most once.
	appShuttingDown atomic.Bool
	// nsWindowToID maps an NSWindow pointer to its Wails window id. Populated by
	// the window backend on creation and used by getCurrentWindowID.
	nsWindowToID sync.Map // uintptr -> uint
	// appEventListeners records which application event ids have a listener
	// registered through macosApp.on, mirroring the hasListener table the cgo
	// backend keeps in pkg/events/events_darwin.go.
	appEventListeners sync.Map // uint -> struct{}
)

// hasAppListener reports whether a listener is registered for the given
// application event id. It mirrors the cgo backend's hasListeners in
// pkg/events/events_darwin.go, whose C side stores the registration but
// currently always returns true; keep the two in step.
func hasAppListener(eventID uint) bool {
	// The cgo hasListeners() returns true unconditionally today, ignoring its
	// hasListener table, so the recorded set is not consulted yet. When the cgo
	// backend starts honouring that table, return this lookup instead:
	//
	//	_, ok := appEventListeners.Load(eventID)
	//	return ok
	return true
}

func newPlatformApp(app *App) *macosApp {
	appInit()
	return &macosApp{parent: app}
}

// ---------------------------------------------------------------------------
// Application delegate
// ---------------------------------------------------------------------------

// lifecycleEvent pairs an NSApplicationDelegate notification selector with the
// Wails application event it emits. Generated 1:1 from the cgo delegate.
type lifecycleEvent struct {
	sel string
	ev  events.ApplicationEventType
}

func lifecycleEvents() []lifecycleEvent {
	return []lifecycleEvent{
		{"applicationDidBecomeActive:", events.Mac.ApplicationDidBecomeActive},
		{"applicationDidChangeBackingProperties:", events.Mac.ApplicationDidChangeBackingProperties},
		{"applicationDidChangeEffectiveAppearance:", events.Mac.ApplicationDidChangeEffectiveAppearance},
		{"applicationDidChangeIcon:", events.Mac.ApplicationDidChangeIcon},
		{"applicationDidChangeOcclusionState:", events.Mac.ApplicationDidChangeOcclusionState},
		{"applicationDidChangeScreenParameters:", events.Mac.ApplicationDidChangeScreenParameters},
		{"applicationDidChangeStatusBarFrame:", events.Mac.ApplicationDidChangeStatusBarFrame},
		{"applicationDidChangeStatusBarOrientation:", events.Mac.ApplicationDidChangeStatusBarOrientation},
		{"applicationDidFinishLaunching:", events.Mac.ApplicationDidFinishLaunching},
		{"applicationDidHide:", events.Mac.ApplicationDidHide},
		{"applicationDidResignActive:", events.Mac.ApplicationDidResignActive},
		{"applicationDidUnhide:", events.Mac.ApplicationDidUnhide},
		{"applicationDidUpdate:", events.Mac.ApplicationDidUpdate},
		{"applicationWillBecomeActive:", events.Mac.ApplicationWillBecomeActive},
		{"applicationWillFinishLaunching:", events.Mac.ApplicationWillFinishLaunching},
		{"applicationWillHide:", events.Mac.ApplicationWillHide},
		{"applicationWillResignActive:", events.Mac.ApplicationWillResignActive},
		{"applicationWillTerminate:", events.Mac.ApplicationWillTerminate},
		{"applicationWillUnhide:", events.Mac.ApplicationWillUnhide},
		{"applicationWillUpdate:", events.Mac.ApplicationWillUpdate},
	}
}

var registerAppDelegateOnce sync.Once
var appDelegateClass id

func registerAppDelegateClass() id {
	registerAppDelegateOnce.Do(func() {
		methods := []objc.MethodDef{}

		// Generated lifecycle notifications -> application events.
		for _, le := range lifecycleEvents() {
			ev := le.ev
			methods = append(methods, objc.MethodDef{
				Cmd: sel_(le.sel),
				Fn: func(self objc.ID, cmd objc.SEL, notif objc.ID) {
					if ev == events.Mac.ApplicationDidFinishLaunching {
						captureLaunchedAsLoginItem()
					}
					pushAppEvent(ev, nil)
				},
			})
		}

		// Custom notification observers (theme + workspace power events).
		custom := []lifecycleEvent{
			{"themeChanged:", events.Mac.ApplicationDidChangeTheme},
			{"workspaceWillSleep:", events.Mac.ApplicationWillSleep},
			{"workspaceDidWake:", events.Mac.ApplicationDidWake},
			{"workspaceScreensDidSleep:", events.Mac.ApplicationScreensDidSleep},
			{"workspaceScreensDidWake:", events.Mac.ApplicationScreensDidWake},
		}
		for _, le := range custom {
			ev := le.ev
			methods = append(methods, objc.MethodDef{
				Cmd: sel_(le.sel),
				Fn: func(self objc.ID, cmd objc.SEL, notif objc.ID) {
					pushAppEvent(ev, nil)
				},
			})
		}

		// application:openFile:
		methods = append(methods, objc.MethodDef{
			Cmd: sel_("application:openFile:"),
			Fn: func(self objc.ID, cmd objc.SEL, app objc.ID, filename objc.ID) bool {
				HandleOpenFile(id(filename).string())
				return true
			},
		})

		// application:continueUserActivity:restorationHandler: — universal
		// links (cgo parity: forward BrowsingWeb webpage URLs to HandleOpenURL).
		methods = append(methods, objc.MethodDef{
			Cmd: sel_("application:continueUserActivity:restorationHandler:"),
			Fn: func(self objc.ID, cmd objc.SEL, app objc.ID, activity objc.ID, handler objc.ID) bool {
				act := id(activity)
				if act.isNil() {
					return false
				}
				// Literal value of NSUserActivityTypeBrowsingWeb.
				if act.send("activityType").string() != "NSUserActivityTypeBrowsingWeb" {
					return false
				}
				url := act.send("webpageURL")
				if url.isNil() {
					return false
				}
				HandleOpenURL(url.send("absoluteString").string())
				return true
			},
		})

		// applicationShouldTerminateAfterLastWindowClosed:
		methods = append(methods, objc.MethodDef{
			Cmd: sel_("applicationShouldTerminateAfterLastWindowClosed:"),
			Fn: func(self objc.ID, cmd objc.SEL, app objc.ID) bool {
				return appShouldTerminateAfterLastWindowClose
			},
		})

		// applicationShouldTerminate:
		methods = append(methods, objc.MethodDef{
			Cmd: sel_("applicationShouldTerminate:"),
			Fn: func(self objc.ID, cmd objc.SEL, sender objc.ID) int {
				const nsTerminateCancel = 0
				const nsTerminateNow = 1
				// cgo keeps a shuttingDown flag on the delegate so cleanup()
				// runs at most once even if AppKit re-enters.
				if appShuttingDown.Swap(true) {
					return nsTerminateNow
				}
				if !shouldQuitApplication() {
					appShuttingDown.Store(false)
					return nsTerminateCancel
				}
				cleanup()
				return nsTerminateNow
			},
		})

		// applicationShouldHandleReopen:hasVisibleWindows:
		methods = append(methods, objc.MethodDef{
			Cmd: sel_("applicationShouldHandleReopen:hasVisibleWindows:"),
			Fn: func(self objc.ID, cmd objc.SEL, notif objc.ID, flag bool) bool {
				pushAppEvent(events.Mac.ApplicationShouldHandleReopen, map[string]any{"hasVisibleWindows": flag})
				return true
			},
		})

		// applicationSupportsSecureRestorableState:
		methods = append(methods, objc.MethodDef{
			Cmd: sel_("applicationSupportsSecureRestorableState:"),
			Fn: func(self objc.ID, cmd objc.SEL, app objc.ID) bool {
				return true
			},
		})

		// handleSecondInstanceNotification: (single instance)
		methods = append(methods, objc.MethodDef{
			Cmd: sel_("handleSecondInstanceNotification:"),
			Fn: func(self objc.ID, cmd objc.SEL, note objc.ID) {
				obj := id(note).send("object")
				if !obj.isNil() {
					handleSecondInstanceData(obj.string())
				}
			},
		})

		appDelegateClass = registerDelegateClass("WailsAppDelegate", "NSResponder", nil, methods)
	})
	return appDelegateClass
}

// appInit performs the equivalent of the cgo init(): create the shared
// NSApplication, install the delegate, and register the theme/power observers.
func appInit() {
	loadFrameworks()
	// appInit runs before [NSApp run] installs the main run-loop pool; wrap
	// the autoreleased objects created below (notification-name NSStrings,
	// ...) so they don't trigger one-time "autorelease with no pool" leaks.
	// appInit runs on the main thread, which is locked already; the lock keeps
	// the pool rule (puregocheck poolthread) free of exceptions.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := class("NSAutoreleasePool").send("alloc").send("init")
	defer pool.send("drain")
	app := class("NSApplication").send("sharedApplication")
	cls := registerAppDelegateClass()
	appDelegate = cls.send("new")
	app.send("setDelegate:", appDelegate)

	// Theme change notification (distributed centre).
	dnc := class("NSDistributedNotificationCenter").send("defaultCenter")
	dnc.send("addObserver:selector:name:object:", appDelegate, sel_("themeChanged:"),
		nsString("AppleInterfaceThemeChangedNotification"), objc.ID(0))

	// Workspace power/screen notifications live on NSWorkspace's own centre.
	wsCenter := class("NSWorkspace").send("sharedWorkspace").send("notificationCenter")
	for sel, name := range map[string]string{
		"workspaceWillSleep:":       "NSWorkspaceWillSleepNotification",
		"workspaceDidWake:":         "NSWorkspaceDidWakeNotification",
		"workspaceScreensDidSleep:": "NSWorkspaceScreensDidSleepNotification",
		"workspaceScreensDidWake:":  "NSWorkspaceScreensDidWakeNotification",
	} {
		wsCenter.send("addObserver:selector:name:object:", appDelegate, sel_(sel),
			nsString(name), objc.ID(0))
	}

	// Local mouse-down monitor: native window dragging from the invisible
	// title-bar strip of frameless / transparent-titlebar windows. Mirrors the
	// cgo handleLeftMouseDown: logic, implemented directly in Go.
	installFramelessDragMonitor()
	installFunctionKeyMonitor()

	startCustomProtocolHandler()
}

// lastLeftMouseDown stores the retained left-mouse-down NSEvent per NSWindow
// pointer, mirroring cgo's `@property (retain) NSEvent* leftMouseEvent`. A
// JS-initiated drag (--wails-draggable) round-trips through the bridge, by
// which time NSApp.currentEvent is usually a later drag event — anchoring the
// drag at the wrong point. Cleared (and released) on left-mouse-up.
var lastLeftMouseDown sync.Map // uintptr(NSWindow) -> id (retained NSEvent)

func storeLeftMouseDown(win id, event id) {
	event.send("retain")
	if prev, loaded := lastLeftMouseDown.Swap(win.ptr(), event); loaded {
		prev.(id).send("release")
	}
}

func clearLeftMouseDown(win id) {
	if prev, loaded := lastLeftMouseDown.LoadAndDelete(win.ptr()); loaded {
		prev.(id).send("release")
	}
}

// takeLeftMouseDown returns the retained mouse-down event for the window, or
// nil. Ownership stays with the map (released on mouse-up / next mouse-down).
func takeLeftMouseDown(win id) id {
	if v, ok := lastLeftMouseDown.Load(win.ptr()); ok {
		return v.(id)
	}
	return 0
}

// installFunctionKeyMonitor offers the Fn/Globe key to the current input method
// (cgo parity, see init in application_darwin.go). The key arrives as a modifier
// change and WebKit drops keyCode 63 before it reaches interpretKeyEvent:, so an
// input method bound to holding Fn would otherwise do nothing in a Wails window.
// The event is returned unchanged, so the page still does not see Fn.
func installFunctionKeyMonitor() {
	const nsEventMaskFlagsChanged = 1 << 12
	const kVKFunction = 63
	block := objcblock.New(func(b objc.Block, event objc.ID) objc.ID {
		ev := id(event)
		if get[uint16](ev, "keyCode") != kVKFunction {
			return event
		}
		win := ev.send("window")
		if win.isNil() {
			return event
		}
		if _, ours := nsWindowToID.Load(win.ptr()); !ours {
			return event
		}
		// inputContext is declared on NSView, and the first responder is not
		// necessarily a view.
		responder := win.send("firstResponder")
		if responder.isNil() || !get[bool](responder, "isKindOfClass:", class("NSView")) {
			return event
		}
		if inputContext := responder.send("inputContext"); !inputContext.isNil() {
			get[bool](inputContext, "handleEvent:", ev)
		}
		return event
	})
	class("NSEvent").send("addLocalMonitorForEventsMatchingMask:handler:",
		uint(nsEventMaskFlagsChanged), block)
	// The monitor copied the block; drop our +1.
	block.Release()
}

func installFramelessDragMonitor() {
	const nsEventMaskLeftMouseDown = 1 << 1
	const nsEventMaskLeftMouseUp = 1 << 2
	block := objcblock.New(func(b objc.Block, event objc.ID) objc.ID {
		ev := id(event)
		win := ev.send("window")
		if win.isNil() {
			return event
		}
		v, ok := nsWindowToID.Load(win.ptr())
		if !ok {
			return event
		}
		// Remember the press for JS-initiated drags (cgo retains it on the
		// delegate; see startDrag).
		storeLeftMouseDown(win, ev)
		impl := windowImplForID(v.(uint))
		if impl == nil || impl.invisibleTitleBarHeight == 0 {
			return event
		}
		loc := get[NSPoint](ev, "locationInWindow")
		frame := get[NSRect](win, "frame")
		if loc.Y > frame.Size.Height-CGFloat(impl.invisibleTitleBarHeight) {
			// Skip near the left/right edges so native corner resize still works.
			const resizeThreshold = 5.0
			if loc.X < resizeThreshold || loc.X > frame.Size.Width-resizeThreshold {
				return event
			}
			win.send("performWindowDragWithEvent:", event)
		}
		return event
	})
	class("NSEvent").send("addLocalMonitorForEventsMatchingMask:handler:",
		uint(nsEventMaskLeftMouseDown), block)
	// The monitor copied the block; drop our +1.
	block.Release()

	upBlock := objcblock.New(func(b objc.Block, event objc.ID) objc.ID {
		if win := id(event).send("window"); !win.isNil() {
			clearLeftMouseDown(win)
		}
		return event
	})
	class("NSEvent").send("addLocalMonitorForEventsMatchingMask:handler:",
		uint(nsEventMaskLeftMouseUp), upBlock)
	upBlock.Release()
}

// pushAppEvent constructs and enqueues an application event, mirroring the cgo
// processApplicationEvent post-processing (dark-mode annotation on theme change).
func pushAppEvent(id events.ApplicationEventType, data map[string]any) {
	event := newApplicationEvent(id)
	if data != nil {
		event.Context().setData(data)
	}
	if uint(event.Id) == uint(events.Mac.ApplicationDidChangeTheme) {
		event.Context().setIsDarkMode(globalApplication.Env.IsDarkMode())
	}
	applicationEvents <- event
}

// ---------------------------------------------------------------------------
// platformApp implementation
// ---------------------------------------------------------------------------

func (m *macosApp) isDarkMode() bool {
	// Called from arbitrary goroutines (no ambient autorelease pool).
	var dark bool
	withAutoreleasePool(func() {
		ud := class("NSUserDefaults").send("standardUserDefaults")
		if ud.isNil() {
			return
		}
		style := ud.send("stringForKey:", nsString("AppleInterfaceStyle"))
		if style.isNil() {
			return
		}
		dark = get[bool](style, "isEqualToString:", nsString("Dark"))
	})
	return dark
}

func (m *macosApp) getAccentColor() string {
	var result string
	runOnMain(func() {
		withAutoreleasePool(func() {
			// controlAccentColor is macOS 10.14+; cgo falls back to
			// systemBlueColor under @available.
			var accent id
			if respondsTo(class("NSColor"), "controlAccentColor") {
				accent = class("NSColor").send("controlAccentColor")
			} else {
				accent = class("NSColor").send("systemBlueColor")
			}
			rgb := accent.send("colorUsingColorSpace:", class("NSColorSpace").send("sRGBColorSpace"))
			if rgb.isNil() {
				rgb = accent
			}
			var r, g, b, a CGFloat
			objc.ID(rgb).Send(sel_("getRed:green:blue:alpha:"),
				unsafe.Pointer(&r), unsafe.Pointer(&g), unsafe.Pointer(&b), unsafe.Pointer(&a))
			result = "rgb(" + itoa(int(r*255)) + "," + itoa(int(g*255)) + "," + itoa(int(b*255)) + ")"
		})
	})
	return result
}

func (m *macosApp) hide() {
	runOnMain(func() { class("NSApplication").send("sharedApplication").send("hide:", objc.ID(0)) })
}
func (m *macosApp) show() {
	runOnMain(func() { class("NSApplication").send("sharedApplication").send("unhide:", objc.ID(0)) })
}

func (m *macosApp) on(eventID uint) {
	// Mirror the cgo backend, which calls C.registerListener to set
	// hasListener[event] = true.
	appEventListeners.Store(eventID, struct{}{})
}

func (m *macosApp) setIcon(icon []byte) {
	if len(icon) == 0 {
		return
	}
	runOnMain(func() {
		image := class("NSImage").send("alloc").send("initWithData:", nsData(icon))
		class("NSApplication").send("sharedApplication").send("setApplicationIconImage:", image)
		// The application retains its icon image; drop the creation reference.
		image.send("release")
	})
}

func (m *macosApp) name() string {
	// Called from arbitrary goroutines (no ambient autorelease pool).
	var name string
	withAutoreleasePool(func() {
		running := class("NSRunningApplication").send("currentApplication").send("localizedName")
		if running.isNil() {
			name = class("NSProcessInfo").send("processInfo").send("processName").string()
			return
		}
		name = running.string()
	})
	return name
}

func (m *macosApp) getCurrentWindowID() uint {
	var result uint
	runOnMain(func() {
		app := class("NSApplication").send("sharedApplication")
		win := app.send("keyWindow")
		if win.isNil() {
			win = app.send("mainWindow")
		}
		if win.isNil() {
			return
		}
		if v, ok := nsWindowToID.Load(win.ptr()); ok {
			result = v.(uint)
		}
	})
	return result
}

func (m *macosApp) setApplicationMenu(menu *Menu) {
	if menu == nil {
		menu = DefaultApplicationMenu()
	}
	menu.Update()
	m.applicationMenu = (menu.impl).(*macosMenu).nsMenu
	runOnMain(func() {
		class("NSApplication").send("sharedApplication").
			send("setMainMenu:", id(uintptr(m.applicationMenu)))
	})
}

func (m *macosApp) run() error {
	if m.parent.options.SingleInstance != nil {
		startSingleInstanceListener(m.parent.options.SingleInstance.UniqueID)
	}
	m.parent.Event.OnApplicationEvent(events.Mac.ApplicationDidFinishLaunching, func(*ApplicationEvent) {
		appShouldTerminateAfterLastWindowClose = m.parent.options.Mac.ApplicationShouldTerminateAfterLastWindowClosed
		// This handler runs on a background goroutine; AppKit wants the
		// main thread.
		runOnMain(func() {
			app := class("NSApplication").send("sharedApplication")
			app.send("setActivationPolicy:", int(m.parent.options.Mac.ActivationPolicy))
			if m.parent.activateAtLaunch() {
				app.send("activateIgnoringOtherApps:", true)
			}
		})
		if err := m.processAndCacheScreens(); err != nil {
			m.parent.handleError(err)
		}
	})
	m.parent.Event.OnApplicationEvent(events.Mac.ApplicationDidChangeScreenParameters, func(*ApplicationEvent) {
		if err := m.processAndCacheScreens(); err != nil {
			m.parent.handleError(err)
		}
	})
	m.setupCommonEvents()
	for eventID := range m.parent.applicationEventListeners {
		m.on(eventID)
	}
	app := class("NSApplication").send("sharedApplication")
	app.send("run")
	// cgo parity after [NSApp run] returns: release the delegate and abort
	// any modal session so termination isn't blocked by one.
	appDelegate.send("release")
	app.send("abortModal")
	return nil
}

func (m *macosApp) destroy() {
	runOnMain(func() { class("NSApplication").send("sharedApplication").send("terminate:", objc.ID(0)) })
}

// startSingleInstanceListener registers this app to receive second-instance
// notifications for the given unique id (mirrors the cgo helper of the same
// role).
func startSingleInstanceListener(uniqueID string) {
	class("NSDistributedNotificationCenter").send("defaultCenter").
		send("addObserver:selector:name:object:", appDelegate,
			sel_("handleSecondInstanceNotification:"), nsString(uniqueID), objc.ID(0))
}

// ---------------------------------------------------------------------------
// Custom URL scheme (Apple Event) handler
// ---------------------------------------------------------------------------

var registerProtocolOnce sync.Once

func startCustomProtocolHandler() {
	registerProtocolOnce.Do(func() {
		cls := registerDelegateClass("WailsProtocolHandler", "NSObject", nil, []objc.MethodDef{{
			Cmd: sel_("handleGetURLEvent:withReplyEvent:"),
			Fn: func(self objc.ID, cmd objc.SEL, event objc.ID, reply objc.ID) {
				const keyDirectObject = 0x2d2d2d2d // '----'
				desc := id(event).send("paramDescriptorForKeyword:", uint(keyDirectObject))
				urlStr := desc.send("stringValue")
				if !urlStr.isNil() {
					HandleOpenURL(urlStr.string())
				}
			},
		}})
		handler := cls.send("new")
		const kInternetEventClass = 0x4755524c // 'GURL'
		const kAEGetURL = 0x4755524c           // 'GURL'
		class("NSAppleEventManager").send("sharedAppleEventManager").
			send("setEventHandler:andSelector:forEventClass:andEventID:",
				handler, sel_("handleGetURLEvent:withReplyEvent:"),
				uint(kInternetEventClass), uint(kAEGetURL))
	})
}

// ---------------------------------------------------------------------------
// Event / message plumbing (Go-native ports of the cgo //export callbacks)
// ---------------------------------------------------------------------------

func processWindowEvent(windowID uint, eventID uint) {
	windowEvents <- &windowEvent{WindowID: windowID, EventID: eventID}
}

func processMessage(windowID uint, message string, origin string, isMainFrame bool) {
	windowMessageBuffer <- &windowMessage{
		windowId:   windowID,
		message:    message,
		originInfo: &OriginInfo{Origin: origin, IsMainFrame: isMainFrame},
	}
}

func processWindowKeyDownEvent(windowID uint, acceleratorString string) {
	windowKeyEvents <- &windowKeyEvent{windowId: windowID, acceleratorString: acceleratorString}
}

func shouldQuitApplication() bool { return globalApplication.shouldQuit() }

func cleanup() { globalApplication.cleanup() }

func HandleOpenFile(goFilepath string) {
	eventContext := newApplicationEventContext()
	eventContext.setOpenedWithFile(goFilepath)
	applicationEvents <- &ApplicationEvent{Id: uint(events.Common.ApplicationOpenedWithFile), ctx: eventContext}
}

func HandleOpenURL(urlString string) {
	eventContext := newApplicationEventContext()
	eventContext.setURL(urlString)
	applicationEvents <- &ApplicationEvent{Id: uint(events.Common.ApplicationLaunchedWithUrl), ctx: eventContext}
}

func (a *App) platformEnvironment() map[string]any { return map[string]any{} }

func fatalHandler(errFunc func(error)) {}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// ---------------------------------------------------------------------------
// Drag-and-drop throttling (verbatim port of the pure-Go cgo logic)
// ---------------------------------------------------------------------------

var (
	dragOverJSBuffer = make([]byte, 128)
	dragOverJSMutex  sync.Mutex
	dragOverJSPrefix = []byte("window._wails.handleDragOver(")
	windowImplCache  sync.Map // windowID -> *macosWebviewWindow
	dragThrottle     sync.Map // windowID -> *dragThrottleState
)

type dragThrottleState struct {
	mu           sync.Mutex
	lastX, lastY int
	timer        *time.Timer
	pendingX     int
	pendingY     int
	hasPending   bool
}

func processDragItems(windowID uint, filenames []string, x, y int) {
	targetWindow, ok := globalApplication.Window.GetByID(windowID)
	if !ok || targetWindow == nil {
		return
	}
	targetWindow.InitiateFrontendDropProcessing(filenames, x, y)
}

// macosOnDragOver is the pure-Go entry point for the drag-over callback; the
// throttling logic lives in throttleDragOver.
func macosOnDragOver(windowID uint, x int, y int) {
	throttleDragOver(windowID, x, y)
}

// processURLRequest is the pure-Go entry point for WKURLSchemeTask requests.
func processURLRequest(windowID uint, wkURLSchemeTask unsafe.Pointer) {
	handleURLRequest(windowID, wkURLSchemeTask)
}

// macosOnDragEnter is the pure-Go entry point for a drag entering a window.
func macosOnDragEnter(windowID uint) {
	handleDragEnter(windowID)
}

// macosOnDragExit is the pure-Go entry point for a drag leaving a window.
func macosOnDragExit(windowID uint) {
	handleDragExit(windowID)
}
