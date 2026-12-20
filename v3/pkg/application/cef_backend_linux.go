//go:build cef && !server && linux

package application

/*
#cgo pkg-config: gtk4
#cgo LDFLAGS: -lX11

#include <stdlib.h>
#include "cef_shim_linux.h"
*/
import "C"

import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/events"
)

// This file wires Wails' platform layer onto the Chromium Embedded Framework
// on Linux.
//
// CEF spreads a single application over several processes. As on Windows, and
// unlike macOS, they are all this same executable: it is recognised by the
// "--type=" switch Chromium passes it and handed straight to
// cef_execute_process before Wails does anything else.
//
// The window itself lives in the C shim rather than here, because the browser
// has to be parented to an X window created alongside the GTK toplevel. See
// cef_shim_linux.c and webview_window_cef_linux.go.

func init() {
	if !isCefSubprocess() {
		return
	}
	argc, argv := cefArgs()
	os.Exit(int(C.wails_cef_execute_process(argc, argv)))
}

// cefArgs converts os.Args into a C argv. The allocation intentionally lives
// for the life of the process: CEF keeps a reference to it.
func cefArgs() (C.int, **C.char) {
	argv := make([]*C.char, len(os.Args)+1)
	for i, arg := range os.Args {
		argv[i] = C.CString(arg)
	}
	cefArgvKeepAlive = argv
	return C.int(len(os.Args)), (**C.char)(unsafe.Pointer(&argv[0]))
}

var cefArgvKeepAlive []*C.char

// cefPaths describes where the CEF runtime lives relative to the executable.
//
// A Linux CEF build is laid out flat, which is what CEF's own distribution
// expects: libcef.so, its companion libraries, the .pak files and icudtl.dat
// sit beside the executable, with the localised resources in a locales
// directory under it.
type cefPaths struct {
	runtimeDir string
	subprocess string
	cachePath  string
}

// resolveCefPaths derives the layout from the running executable.
func resolveCefPaths(appName string) (cefPaths, error) {
	exe, err := os.Executable()
	if err != nil {
		return cefPaths{}, err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return cefPaths{}, err
	}
	dir := filepath.Dir(exe)

	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}

	return cefPaths{
		runtimeDir: dir,
		// The subprocesses are this same executable. init() above hands them
		// to CEF before Wails starts, so no second binary is needed.
		subprocess: exe,
		cachePath:  cefProfilePath(cache, appName),
	}, nil
}

// cefRuntimeError is returned when the CEF runtime is missing from the
// directory the executable was started from.
type cefRuntimeError struct {
	path string
}

func (e *cefRuntimeError) Error() string {
	return fmt.Sprintf(
		"cef: libcef.so not found in %q.\n"+
			"A CEF build runs beside the CEF runtime: libcef.so, its companion\n"+
			"libraries, the .pak files, icudtl.dat and the locales directory all\n"+
			"live next to the executable. Run `wails3 task linux:package:cef` to\n"+
			"assemble it.",
		e.path)
}

// initApplication starts GTK. Wails creates windows during startup, before the
// CEF message loop exists, so the toolkit has to be up by then.
func initApplication() {
	C.wails_cef_init_application()

	// The shim reports window events by id; the numbering lives in pkg/events
	// and is handed over here rather than duplicated in C.
	C.wails_cef_set_event_ids(
		C.uint(events.Linux.WindowDidResize),
		C.uint(events.Linux.WindowFocusIn),
		C.uint(events.Linux.WindowFocusOut),
		C.uint(events.Linux.WindowDeleteEvent),
	)

	// The screen cache has to be filled here rather than alongside CEF: Wails
	// creates its windows during startup, which happens before the message
	// loop is started, and a window needs the screen it is being placed on.
	if err := cefCacheScreens(); err != nil {
		globalApplication.error("cef: could not enumerate screens: %s", err)
	}
}

// --- message loop ---------------------------------------------------------

var (
	// cefPending holds windows created before CEF finished initialising. It is
	// only touched on the main thread.
	cefPending []*cefWebviewWindow
	// cefContextReady is true once CEF has signalled context initialisation.
	cefContextReady bool
)

// initBrowserLayer initialises CEF. It must run on the main thread.
//
// Note that on Linux on_context_initialized fires from inside cef_initialize
// rather than after it, so cefContextReady is already true by the time this
// returns and any window created during startup has had its browser made.
func (c *cefApp) initBrowserLayer() error {
	paths, err := resolveCefPaths(c.app.options.Name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(paths.runtimeDir, "libcef.so")); err != nil {
		return &cefRuntimeError{path: paths.runtimeDir}
	}
	paths.cachePath, cefProfileLock, err = claimCefProfile(paths.cachePath)
	if err != nil {
		return err
	}

	argc, argv := cefArgs()

	cSubprocess := C.CString(paths.subprocess)
	cCache := C.CString(paths.cachePath)
	cLogFile := C.CString(os.Getenv("WAILS_CEF_LOG"))
	defer C.free(unsafe.Pointer(cSubprocess))
	defer C.free(unsafe.Pointer(cCache))
	defer C.free(unsafe.Pointer(cLogFile))

	devtools := C.int(cefDevToolsPort())

	if C.wails_cef_initialize(argc, argv, cSubprocess, cCache, devtools, cLogFile) != 1 {
		return errCefInitFailed
	}

	c.app.debug("CEF initialised", "runtime", paths.runtimeDir)
	return nil
}

// runMessageLoop initialises CEF and runs its message loop until the
// application quits. It must be called on the main thread.
//
// CEF's Linux message pump is glib-based and runs on the default GMainContext,
// which is the same context GTK's sources are attached to, so this one loop
// drives both the toolkit and the browser.
func (c *cefApp) runMessageLoop() error {
	if err := c.initBrowserLayer(); err != nil {
		return err
	}
	// The default build reports this from the GTK application's startup, which
	// this backend does not use.
	applicationEvents <- &ApplicationEvent{
		Id:  uint(events.Linux.ApplicationStartup),
		ctx: blankApplicationEventContext,
	}
	C.wails_cef_run_message_loop()
	stopCefRequests()
	// The loop only returns once the application is quitting, and CEF has to be
	// shut down before the process ends or its subprocesses are left running.
	C.wails_cef_shutdown()
	return nil
}

// quitMessageLoop ends the CEF message loop once every browser has gone, or at
// once if force is set. Main thread only.
func (c *cefApp) quitMessageLoop(force bool) {
	C.wails_cef_quit_message_loop(cefBool(force))
}

// dispatchOnMainThread schedules the stored function on the main thread, by
// posting to the GMainContext the CEF message loop is servicing.
func (c *cefApp) dispatchOnMainThread(id uint) {
	C.wails_cef_dispatch(C.uint(id))
}

// --- callbacks from CEF ---------------------------------------------------

//export goCefMainThreadCallback
func goCefMainThreadCallback(id C.uint) {
	invokeMainThreadFunction(uint(id))
}

//export goCefContextInitialized
func goCefContextInitialized() {
	globalApplication.debug("cef: context initialized", "pending", len(cefPending))
	cefContextReady = true
	pending := cefPending
	cefPending = nil
	for _, w := range pending {
		w.createBrowser()
	}
}

//export goCefBrowserCreated
func goCefBrowserCreated(windowID C.uint) {
	w := cefWindowByID(uint(windowID))
	if w == nil {
		return
	}
	w.onBrowserCreated()
}

//export goCefLoadEnd
func goCefLoadEnd(windowID C.uint) {
	w := cefWindowByID(uint(windowID))
	if w == nil {
		return
	}
	w.onLoadEnd()
}

// goCefWindowEvent reports a toolkit window notification, using the same event
// identifiers and the same queue as the system webview backend. Those are what
// make an application's events.Common listeners fire too:
// events.DefaultWindowEventMapping is keyed on runtime.GOOS rather than on a
// build tag, so the mapping from events.Linux.* to events.Common.* applies
// unchanged here.
//
//export goCefWindowEvent
func goCefWindowEvent(windowID C.uint, eventID C.uint) {
	windowEvents <- &windowEvent{
		WindowID: uint(windowID),
		EventID:  uint(eventID),
	}
}

// goCefKeyDown delivers a key press so that key bindings can be matched against
// it. The press is named from the X11 keysym by the same table the system
// webview backend uses, in keys_linux.go, so that a binding registered by an
// application resolves identically on both backends.
//
//export goCefKeyDown
func goCefKeyDown(windowID C.uint, keyval C.uint, modifiers C.uint) {
	acceleratorString, ok := cefAcceleratorForKey(uint(keyval), uint(modifiers))
	if !ok {
		// A key with no name cannot be bound to.
		return
	}
	windowKeyEvents <- &windowKeyEvent{
		windowId:          uint(windowID),
		acceleratorString: acceleratorString,
	}
}

//export goCefWindowShouldClose
func goCefWindowShouldClose(windowID C.uint) {
	w := cefWindowByID(uint(windowID))
	if w == nil {
		return
	}
	// Route through Wails so that cancellable close events are honoured.
	go w.parent.Close()
}

// Menus are in cef_menu_linux.go.

// --- Clipboard ------------------------------------------------------------

func newClipboardImpl() clipboardImpl { return &cefClipboard{} }

type cefClipboard struct{}

func (c *cefClipboard) setText(text string) bool {
	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))
	return C.wails_cef_clipboard_set_text(cText) == 1
}

func (c *cefClipboard) text() (string, bool) {
	cText := C.wails_cef_clipboard_text()
	if cText == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(cText))
	return C.GoString(cText), true
}

// The system tray is shared with the default Linux build; see
// cef_systemtray_linux.go.

// --- Appearance -----------------------------------------------------------

func (c *cefApp) isDarkMode() bool {
	return C.wails_cef_is_dark_mode() == 1
}

// getCurrentWindowID resolves the focused window to a Wails window ID.
// WindowManager.Current delegates here, so it has to answer from the toolkit
// rather than by calling back into the manager.
func (c *cefApp) getCurrentWindowID() uint {
	for _, w := range cefAllWindows() {
		if w.isFocused() {
			return w.parent.ID()
		}
	}
	return 0
}
