//go:build cef && !server && windows

package application

/*
#include <stdlib.h>
#include "cef_shim_windows.h"
*/
import "C"

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// This file wires Wails' platform layer onto the Chromium Embedded Framework
// on Windows.
//
// CEF spreads a single application over several processes. Unlike macOS, where
// each has to live in its own bundle, Windows reuses the same executable: it is
// recognised by the "--type=" switch Chromium passes it and handed straight to
// cef_execute_process before Wails does anything else.
//
// The division of labour also differs from macOS. There, the whole window - the
// NSWindow, its delegate and everything reported from it - lives in the
// Objective-C shim, because that is what the system webview backend is written
// in too. Wails' Windows backend is already Go talking to w32, so the window
// stays in Go here and the C shim does only what has to go through CEF's own
// API. See webview_window_cef_windows.go.

func init() {
	if !isCefSubprocess() {
		return
	}
	os.Exit(int(C.wails_cef_execute_process()))
}

// cefPaths describes where the CEF runtime lives relative to the executable.
//
// A Windows CEF build is laid out flat, which is what CEF's own distribution
// expects: libcef.dll, its companion DLLs and the .pak files sit beside the
// executable, with the localised resources in a locales directory under it.
type cefPaths struct {
	runtimeDir string
	subprocess string
	resources  string
	locales    string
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
		resources:  dir,
		locales:    filepath.Join(dir, "locales"),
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
		"cef: libcef.dll not found in %q.\n"+
			"A CEF build runs beside the CEF runtime: libcef.dll, its companion\n"+
			"DLLs, the .pak files and the locales directory all live next to the\n"+
			"executable. Run `wails3 task windows:package:cef` to assemble it.",
		e.path)
}

// --- window class ---------------------------------------------------------

// cefWindowClass is the single window class every window in a CEF build uses,
// the hidden main-thread window included. Wails' system webview backend does
// the same with its own class.
var cefWindowClass w32.WNDCLASSEX

// initApplication registers the window class and creates the hidden window
// main-thread dispatch posts to. Wails installs menus and creates windows
// during startup, before the CEF message loop exists, so both have to be in
// place by then.
func initApplication() {
	// Before any window exists, so that every coordinate this process works in
	// afterwards means real pixels rather than ones Windows has quietly scaled.
	if err := setupDPIAwareness(); err != nil {
		globalApplication.handleError(err)
	}

	instance := w32.GetModuleHandle("")
	icon := w32.LoadIconWithResourceID(instance, w32.IDI_APPLICATION)

	cefWindowClass.Size = uint32(unsafe.Sizeof(cefWindowClass))
	cefWindowClass.Style = w32.CS_HREDRAW | w32.CS_VREDRAW
	cefWindowClass.WndProc = syscall.NewCallback(cefWndProc)
	cefWindowClass.Instance = instance
	cefWindowClass.Background = w32.COLOR_BTNFACE + 1
	cefWindowClass.Icon = icon
	cefWindowClass.Cursor = w32.LoadCursorWithResourceID(0, w32.IDC_ARROW)
	cefWindowClass.ClassName = w32.MustStringToUTF16Ptr(cefWindowClassName())
	cefWindowClass.MenuName = nil
	cefWindowClass.IconSm = icon

	if w32.RegisterClassEx(&cefWindowClass) == 0 {
		globalApplication.fatal("cef: unable to register the window class: %v", syscall.GetLastError())
	}

	initCefMainThreadWindow()

	// Seed the theme so the first setting change to actually alter it is the
	// first one reported.
	cefIsDarkMode = w32.IsCurrentlyDarkMode()
	cefIsSystemDarkMode = w32.IsSystemCurrentlyDarkMode()

	// The screen cache has to be filled here rather than alongside CEF, as the
	// macOS backend does: Wails creates its windows during startup, which
	// happens before the CEF message loop is started, and a window needs the
	// screen it is being placed on to convert its size into real pixels.
	if err := cefCacheScreens(); err != nil {
		globalApplication.error("cef: could not enumerate screens: %s", err)
	}
}

// cefWindowClassName is the class every CEF window is created with.
func cefWindowClassName() string {
	if globalApplication != nil && globalApplication.options.Windows.WndClass != "" {
		return globalApplication.options.Windows.WndClass
	}
	return "WailsWebviewWindow"
}

// cefWndProc is the window procedure for every window of the class, so it
// routes by handle: the hidden main-thread window, then any webview window,
// then the default.
func cefWndProc(hwnd w32.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	if msg == wmCefInvokeCallback {
		invokeMainThreadFunction(uint(wParam))
		return 0
	}
	if hwnd == cefMainThreadWindowHWND {
		cefAppWndProc(msg, wParam, lParam)
		return w32.DefWindowProc(hwnd, msg, wParam, lParam)
	}
	if window := cefWindowByHWND(hwnd); window != nil {
		return window.wndProc(msg, wParam, lParam)
	}
	// A system tray's window is message-only, so it is never one of the above.
	if tray := cefSystemTrayByHWND(hwnd); tray != nil {
		return tray.wndProc(msg, wParam, lParam)
	}
	return w32.DefWindowProc(hwnd, msg, wParam, lParam)
}

// cefAppWndProc handles the messages that belong to the application rather
// than to any one window. They arrive at the hidden main-thread window, which
// is the only window guaranteed to exist for the life of the application.
func cefAppWndProc(msg uint32, wParam, lParam uintptr) {
	switch msg {
	case wmTaskbarCreated:
		// Explorer restarted and took every tray icon with it.
		cefReshowSystemTrays()

	case w32.WM_DISPLAYCHANGE:
		cefRefreshScreens()

	case w32.WM_SETTINGCHANGE:
		if wParam == w32.SPI_SETWORKAREA {
			// The taskbar moved or changed size, so every screen's work area
			// has, and with it where a centred window belongs.
			cefRefreshScreens()
			return
		}
		// Windows reports a theme change as one of many setting changes, told
		// apart only by the name it carries.
		if lParam == 0 {
			return
		}
		if w32.UTF16PtrToString((*uint16)(unsafe.Pointer(lParam))) != "ImmersiveColorSet" {
			return
		}
		isDarkMode := w32.IsCurrentlyDarkMode()
		isSystemDarkMode := w32.IsSystemCurrentlyDarkMode()
		if isDarkMode == cefIsDarkMode && isSystemDarkMode == cefIsSystemDarkMode {
			return
		}
		cefIsDarkMode = isDarkMode
		cefIsSystemDarkMode = isSystemDarkMode

		eventContext := newApplicationEventContext()
		eventContext.setIsDarkMode(isDarkMode)
		applicationEvents <- &ApplicationEvent{
			Id:  uint(events.Windows.SystemThemeChanged),
			ctx: eventContext,
		}

	case w32.WM_POWERBROADCAST:
		switch wParam {
		case w32.PBT_APMPOWERSTATUSCHANGE:
			applicationEvents <- newApplicationEvent(events.Windows.APMPowerStatusChange)
		case w32.PBT_APMSUSPEND:
			applicationEvents <- newApplicationEvent(events.Windows.APMSuspend)
		case w32.PBT_APMRESUMEAUTOMATIC:
			applicationEvents <- newApplicationEvent(events.Windows.APMResumeAutomatic)
		case w32.PBT_APMRESUMESUSPEND:
			applicationEvents <- newApplicationEvent(events.Windows.APMResumeSuspend)
		case w32.PBT_POWERSETTINGCHANGE:
			applicationEvents <- newApplicationEvent(events.Windows.APMPowerSettingChange)
		}
	}
}

// cefIsDarkMode and cefIsSystemDarkMode remember what the theme was, so that
// the many setting changes Windows sends produce an event only when it has
// actually changed.
var (
	cefIsDarkMode       bool
	cefIsSystemDarkMode bool
)

// cefRefreshScreens re-reads the display layout into the screen manager's
// cache. The runtime and every window size conversion read that cache.
func cefRefreshScreens() {
	if err := cefCacheScreens(); err != nil {
		globalApplication.error("cef: could not re-enumerate screens: %s", err)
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
func (c *cefApp) initBrowserLayer() error {
	paths, err := resolveCefPaths(c.app.options.Name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(paths.runtimeDir, "libcef.dll")); err != nil {
		return &cefRuntimeError{path: paths.runtimeDir}
	}
	paths.cachePath, cefProfileLock, err = claimCefProfile(paths.cachePath)
	if err != nil {
		return err
	}

	cSubprocess := C.CString(paths.subprocess)
	cCache := C.CString(paths.cachePath)
	cResources := C.CString(paths.resources)
	cLocales := C.CString(paths.locales)
	cLogFile := C.CString(os.Getenv("WAILS_CEF_LOG"))
	defer C.free(unsafe.Pointer(cSubprocess))
	defer C.free(unsafe.Pointer(cCache))
	defer C.free(unsafe.Pointer(cResources))
	defer C.free(unsafe.Pointer(cLocales))
	defer C.free(unsafe.Pointer(cLogFile))

	devtools := C.int(cefDevToolsPort())

	if C.wails_cef_initialize(cSubprocess, cCache, cResources, cLocales, devtools, cLogFile) != 1 {
		return errCefInitFailed
	}

	c.app.debug("CEF initialised", "runtime", paths.runtimeDir)
	return nil
}

// runMessageLoop initialises CEF and runs its message loop until the
// application quits. It must be called on the main thread.
//
// cef_run_message_loop is an ordinary Win32 GetMessage loop, so the hidden
// main-thread window and every webview window are pumped by it exactly as they
// would be by Wails' own loop.
func (c *cefApp) runMessageLoop() error {
	if err := c.initBrowserLayer(); err != nil {
		return err
	}
	// Reported here rather than from the shared run(), which has no way to know
	// what a started application means on this platform. The default build
	// reports it at the same point, just before its own loop starts.
	applicationEvents <- &ApplicationEvent{
		Id:  uint(events.Windows.ApplicationStarted),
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

func cefBool(v bool) C.int {
	if v {
		return 1
	}
	return 0
}

// --- callbacks from CEF ---------------------------------------------------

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

//export goCefWindowShouldClose
func goCefWindowShouldClose(windowID C.uint) {
	w := cefWindowByID(uint(windowID))
	if w == nil {
		return
	}
	// Route through Wails so that cancellable close events are honoured.
	go w.parent.Close()
}

//export goCefLoadEnd
func goCefLoadEnd(windowID C.uint) {
	w := cefWindowByID(uint(windowID))
	if w == nil {
		return
	}
	w.onLoadEnd()
}

// goCefKeyDown delivers a key the page did not consume, so key bindings can be
// matched against it. The press is named by the same code the system webview
// backend uses, in accelerator_windows.go, which is why the parts of the press
// are passed rather than a name built on the C side.
//
//export goCefKeyDown
func goCefKeyDown(windowID C.uint, vkey C.uint, ctrl, alt, shift, super C.int) {
	accelerator := windowsAccelerator(uint(vkey), windowsModifiers{
		Control: ctrl != 0,
		Alt:     alt != 0,
		Shift:   shift != 0,
		Super:   super != 0,
	})
	if accelerator == "" {
		// A key with no name cannot be bound to.
		return
	}
	windowKeyEvents <- &windowKeyEvent{
		windowId:          uint(windowID),
		acceleratorString: accelerator,
	}
}
