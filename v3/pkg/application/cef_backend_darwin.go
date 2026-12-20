//go:build cef && !server && darwin

package application

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#include <stdlib.h>
#include "cef_shim_darwin.h"
*/
import "C"

import (
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/events"
)

// This file wires Wails' platform layer onto the Chromium Embedded Framework
// on macOS.
//
// CEF spreads a single application over several processes. The same executable
// is reused for the helper processes; they are recognised by the "--type="
// switch Chromium passes them and are handed straight to cef_execute_process
// before Wails does anything else.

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

// cefPaths describes where the CEF framework and helper live inside the
// application bundle.
type cefPaths struct {
	mainBundle   string
	frameworkDir string
	subprocess   string
	cachePath    string
}

// resolveCefPaths derives the bundle layout from the running executable.
// A CEF build is expected to be packaged as
//
//	Foo.app/Contents/MacOS/foo
//	Foo.app/Contents/Frameworks/Chromium Embedded Framework.framework
//	Foo.app/Contents/Frameworks/foo Helper.app/Contents/MacOS/foo Helper
func resolveCefPaths(appName string) (cefPaths, error) {
	exe, err := os.Executable()
	if err != nil {
		return cefPaths{}, err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return cefPaths{}, err
	}

	contents := filepath.Dir(filepath.Dir(exe)) // .../Contents
	frameworks := filepath.Join(contents, "Frameworks")

	// The helper bundles are named after the executable. The packaging task
	// (build/darwin/Taskfile.yml, create:cef:app:bundle) derives the same name
	// from the app name, which is what the bundle executable is called. If the
	// two ever disagree CEF fails to launch its subprocesses, with no error
	// beyond a blank window.
	helperName := filepath.Base(exe) + " Helper"

	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}

	return cefPaths{
		mainBundle:   filepath.Dir(contents),
		frameworkDir: filepath.Join(frameworks, "Chromium Embedded Framework.framework"),
		subprocess:   filepath.Join(frameworks, helperName+".app", "Contents", "MacOS", helperName),
		cachePath:    cefProfilePath(cache, appName),
	}, nil
}

// initApplication creates the shared NSApplication. Wails installs the
// application menu during startup, before the CEF message loop exists, so
// NSApp has to be available by then.
func initApplication() {
	C.wails_cef_init_application()
}

// --- message loop ---------------------------------------------------------

var (
	cefContextOnce sync.Once
	// cefPending holds windows created before CEF finished initialising. It is
	// only touched on the main thread.
	cefPending []*cefWebviewWindow
	// cefContextReady is true once CEF has signalled context initialisation.
	cefContextReady bool
)

// initBrowserLayer initialises CEF. It must run on the main thread.
func (c *cefApp) initBrowserLayer() error {
	paths, err := resolveCefPaths(c.app.options.Name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(paths.frameworkDir); err != nil {
		return &cefBundleError{path: paths.frameworkDir}
	}
	paths.cachePath, cefProfileLock, err = claimCefProfile(paths.cachePath)
	if err != nil {
		return err
	}

	argc, argv := cefArgs()

	cFramework := C.CString(paths.frameworkDir)
	cBundle := C.CString(paths.mainBundle)
	cSubprocess := C.CString(paths.subprocess)
	cCache := C.CString(paths.cachePath)
	defer C.free(unsafe.Pointer(cFramework))
	defer C.free(unsafe.Pointer(cBundle))
	defer C.free(unsafe.Pointer(cSubprocess))
	defer C.free(unsafe.Pointer(cCache))

	devtools := C.int(cefDevToolsPort())

	cLogFile := C.CString(os.Getenv("WAILS_CEF_LOG"))
	defer C.free(unsafe.Pointer(cLogFile))

	if C.wails_cef_initialize(argc, argv, cFramework, cBundle, cSubprocess, cCache, devtools, cLogFile) != 1 {
		return errCefInitFailed
	}
	// The runtime reads screens straight from the manager's cache, so it has to
	// be primed here; the native backend does the same from
	// ApplicationDidFinishLaunching, which CEF mode does not receive.
	if err := c.processAndCacheScreens(); err != nil {
		c.app.error("cef: could not enumerate screens: %s", err)
	}

	c.app.debug("CEF initialised", "framework", paths.frameworkDir)
	return nil
}

// runMessageLoop initialises CEF and runs its message loop until the
// application quits. It must be called on the main thread.
func (c *cefApp) runMessageLoop() error {
	if err := c.initBrowserLayer(); err != nil {
		return err
	}
	if single := c.app.options.SingleInstance; single != nil {
		cUniqueID := C.CString(single.UniqueID)
		C.wails_cef_listen_for_second_instance(cUniqueID)
		C.free(unsafe.Pointer(cUniqueID))
	}
	// The default build reports this from its application delegate, which this
	// backend does not have.
	applicationEvents <- &ApplicationEvent{
		Id:  uint(events.Mac.ApplicationDidFinishLaunching),
		ctx: blankApplicationEventContext,
	}
	C.wails_cef_run_message_loop()
	stopCefRequests()
	return nil
}

// quitMessageLoop ends the CEF message loop once every browser has gone, or at
// once if force is set. Main thread only.
func (c *cefApp) quitMessageLoop(force bool) {
	C.wails_cef_quit_message_loop(cefBool(force))
}

func cefBool(v bool) C.int {
	if v {
		return 1
	}
	return 0
}

// dispatchOnMainThread schedules the stored function on the CEF UI thread,
// which on macOS is the main thread running the CEF message loop.
func (c *cefApp) dispatchOnMainThread(id uint) {
	C.wails_cef_dispatch(C.uint(id))
}

// setApplicationMenu installs the application menu. CEF windows are hosted in
// ordinary NSWindows under a normal NSApplication, so the shared darwin menu
// implementation applies unchanged; only the final handoff to AppKit differs.
// getCurrentWindowID resolves the key (or main) NSWindow to a Wails window
// ID. WindowManager.Current delegates here, so this must answer from AppKit
// rather than calling back into the manager.
func (c *cefApp) getCurrentWindowID() uint {
	return uint(C.wails_cef_current_window_id())
}

func (c *cefApp) setApplicationMenu(menu *Menu) {
	if menu == nil {
		menu = DefaultApplicationMenu()
	}
	menu.Update()

	impl, ok := menu.impl.(*macosMenu)
	if !ok {
		return
	}
	c.applicationMenu = impl.nsMenu
	C.wails_cef_set_application_menu(c.applicationMenu)
}

//export processMenuItemClick
func processMenuItemClick(menuID C.uint) {
	menuItemClicked <- uint(menuID)
}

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

//export goCefWindowShouldClose
func goCefWindowShouldClose(windowID C.uint) {
	w := cefWindowByID(uint(windowID))
	if w == nil {
		return
	}
	// Route through Wails so that cancellable close events are honoured.
	go w.parent.Close()
}

// goCefWindowEvent reports an AppKit window notification, using the same event
// identifiers and the same queue as the system webview backend.
//
// goCefKeyDown delivers a key the page did not consume, so key bindings can be
// matched against it. The press is named by the same code the system webview
// backend uses, in accelerator_darwin.go, which is why the parts of the press
// are passed rather than a name built on the C side.
//
//export goCefKeyDown
func goCefKeyDown(windowID C.uint, keyCode C.ushort, modifiers C.ulong, character C.uint, hasCharacter C.int) {
	accelerator := macAccelerator(uint16(keyCode), uint(modifiers), rune(character), hasCharacter != 0)
	if accelerator == "" {
		// A key with no name cannot be bound to.
		return
	}
	windowKeyEvents <- &windowKeyEvent{
		windowId:          uint(windowID),
		acceleratorString: accelerator,
	}
}

//export goCefWindowEvent
func goCefWindowEvent(windowID C.uint, eventID C.uint) {
	windowEvents <- &windowEvent{
		WindowID: uint(windowID),
		EventID:  uint(eventID),
	}
}
