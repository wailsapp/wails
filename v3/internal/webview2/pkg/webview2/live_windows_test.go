//go:build windows

package webview2_test

// TestLiveRoundTrip drives the generated bindings against the installed
// WebView2 Runtime: it creates an environment, a controller and a webview,
// and checks each argument class the generator marshals (by-value RECT,
// double, BOOL, 4-byte struct, EventRegistrationToken, two doubles in the
// middle of a signature, string in/out, string callbacks, a counted input
// array, QueryInterface helpers). Counted output arrays have no runtime path
// here that needs no extra setup; their marshalling is covered by fixtures. Each setter is read back through its getter, so a
// wrongly passed argument shows up as a mismatch rather than a silent no-op.
//
// It needs a desktop session and the Runtime, so it only runs when
// WEBVIEW2_LIVE=1.

import (
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/webview2/pkg/webview2"
	"github.com/wailsapp/wails/v3/internal/webview2/webviewloader"
	"golang.org/x/sys/windows"
)

const eNoInterface = 0x80004002

type unknown struct{}

func (unknown) QueryInterface(_, _ uintptr) uintptr { return eNoInterface }
func (unknown) AddRef() uintptr                     { return 1 }
func (unknown) Release() uintptr                    { return 1 }

type envHandler struct {
	done func(uintptr, *webview2.ICoreWebView2Environment)
}

func (h *envHandler) EnvironmentCompleted(code webviewloader.HRESULT, env *webviewloader.ICoreWebView2Environment) webviewloader.HRESULT {
	h.done(uintptr(code), (*webview2.ICoreWebView2Environment)(unsafe.Pointer(env)))
	return 0
}

type controllerHandler struct {
	unknown
	done func(uintptr, *webview2.ICoreWebView2Controller)
}

func (h *controllerHandler) CreateCoreWebView2ControllerCompleted(code uintptr, c *webview2.ICoreWebView2Controller) uintptr {
	h.done(code, c)
	return 0
}

type navigationHandler struct {
	unknown
	done func(*webview2.ICoreWebView2NavigationCompletedEventArgs)
}

func (h *navigationHandler) NavigationCompleted(_ *webview2.ICoreWebView2, args *webview2.ICoreWebView2NavigationCompletedEventArgs) uintptr {
	h.done(args)
	return 0
}

type scriptHandler struct {
	unknown
	done func(uintptr, string)
}

func (h *scriptHandler) ExecuteScriptCompleted(code uintptr, result string) uintptr {
	h.done(code, result)
	return 0
}

type clearHandler struct {
	unknown
	done func(uintptr)
}

func (h *clearHandler) ClearBrowsingDataCompleted(code uintptr) uintptr {
	h.done(code)
	return 0
}

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	createWindowExW  = user32.NewProc("CreateWindowExW")
	destroyWindow    = user32.NewProc("DestroyWindow")
	peekMessageW     = user32.NewProc("PeekMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessageW = user32.NewProc("DispatchMessageW")
)

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      webview2.POINT
	private uint32
}

// pump runs the message loop until cond holds or the timeout expires.
func pump(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	var m msg
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		for {
			r, _, _ := peekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1 /* PM_REMOVE */)
			if r == 0 {
				break
			}
			translateMessage.Call(uintptr(unsafe.Pointer(&m)))
			dispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func check(t *testing.T, what string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

func TestLiveRoundTrip(t *testing.T) {
	if os.Getenv("WEBVIEW2_LIVE") != "1" {
		t.Skip("set WEBVIEW2_LIVE=1 to run against the installed WebView2 Runtime")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		t.Fatal(err)
	}
	defer windows.CoUninitialize()

	className, _ := windows.UTF16PtrFromString("STATIC")
	hwnd, _, err := createWindowExW.Call(0, uintptr(unsafe.Pointer(className)), 0,
		0x10CF0000 /* WS_OVERLAPPEDWINDOW|WS_VISIBLE */, 0, 0, 800, 600, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatalf("CreateWindowEx: %v", err)
	}
	defer destroyWindow.Call(hwnd)

	// Environment
	var env *webview2.ICoreWebView2Environment
	var envDone bool
	envH := &envHandler{done: func(code uintptr, e *webview2.ICoreWebView2Environment) {
		if code != 0 || e == nil {
			t.Errorf("environment creation failed: %#x", code)
		} else {
			e.AddRef()
			env = e
		}
		envDone = true
	}}
	userData := t.TempDir()
	check(t, "CreateCoreWebView2EnvironmentWithOptions", webviewloader.CreateCoreWebView2EnvironmentWithOptions(
		envH, webviewloader.WithUserDataFolder(userData)))
	pump(t, "environment", func() bool { return envDone })
	if env == nil {
		t.FailNow()
	}
	defer env.Release()

	version, err := env.GetBrowserVersionString()
	check(t, "GetBrowserVersionString", err)
	t.Logf("runtime %s", version)
	if version == "" {
		t.Fatal("empty browser version")
	}

	// Controller: HWND by value.
	var controller *webview2.ICoreWebView2Controller
	var controllerDone bool
	controllerH := webview2.NewICoreWebView2CreateCoreWebView2ControllerCompletedHandler(&controllerHandler{
		done: func(code uintptr, c *webview2.ICoreWebView2Controller) {
			if code != 0 || c == nil {
				t.Errorf("controller creation failed: %#x", code)
			} else {
				c.AddRef()
				controller = c
			}
			controllerDone = true
		}})
	check(t, "CreateCoreWebView2Controller", env.CreateCoreWebView2Controller(webview2.HWND(hwnd), controllerH))
	pump(t, "controller", func() bool { return controllerDone })
	runtime.KeepAlive(controllerH)
	if controller == nil {
		t.FailNow()
	}
	defer func() {
		check(t, "Close", controller.Close())
		controller.Release()
	}()

	// By-value RECT.
	want := webview2.RECT{Left: 10, Top: 20, Right: 650, Bottom: 500}
	check(t, "PutBounds", controller.PutBounds(want))
	got, err := controller.GetBounds()
	check(t, "GetBounds", err)
	if got != want {
		t.Errorf("bounds round trip: put %+v, got %+v", want, got)
	}

	// By-value double.
	check(t, "PutZoomFactor", controller.PutZoomFactor(1.25))
	zoom, err := controller.GetZoomFactor()
	check(t, "GetZoomFactor", err)
	if zoom != 1.25 {
		t.Errorf("zoom round trip: put 1.25, got %v", zoom)
	}

	// RECT and double together.
	want = webview2.RECT{Left: 0, Top: 0, Right: 640, Bottom: 480}
	check(t, "SetBoundsAndZoomFactor", controller.SetBoundsAndZoomFactor(want, 0.75))
	got, err = controller.GetBounds()
	check(t, "GetBounds", err)
	zoom, err = controller.GetZoomFactor()
	check(t, "GetZoomFactor", err)
	if got != want || zoom != 0.75 {
		t.Errorf("SetBoundsAndZoomFactor: got %+v zoom %v, want %+v zoom 0.75", got, zoom, want)
	}

	// By-value BOOL.
	check(t, "PutIsVisible(false)", controller.PutIsVisible(false))
	visible, err := controller.GetIsVisible()
	check(t, "GetIsVisible", err)
	if visible {
		t.Error("PutIsVisible(false) left the controller visible")
	}
	check(t, "PutIsVisible(true)", controller.PutIsVisible(true))
	visible, err = controller.GetIsVisible()
	check(t, "GetIsVisible", err)
	if !visible {
		t.Error("PutIsVisible(true) left the controller hidden")
	}

	// 4-byte struct by value, through a QueryInterface helper.
	controller2 := controller.GetICoreWebView2Controller2()
	if controller2 == nil {
		t.Fatal("ICoreWebView2Controller2 not available")
	}
	color := webview2.COREWEBVIEW2_COLOR{A: 255, R: 1, G: 2, B: 3}
	check(t, "PutDefaultBackgroundColor", controller2.PutDefaultBackgroundColor(color))
	gotColor, err := controller2.GetDefaultBackgroundColor()
	check(t, "GetDefaultBackgroundColor", err)
	if gotColor != color {
		t.Errorf("background color round trip: put %+v, got %+v", color, gotColor)
	}
	controller2.Release()

	// Counted input array: the count is derived from the slice.
	if env14 := env.GetICoreWebView2Environment14(); env14 != nil {
		items := []*webview2.IUnknown{
			(*webview2.IUnknown)(unsafe.Pointer(controller)),
			(*webview2.IUnknown)(unsafe.Pointer(env)),
		}
		collection, err := env14.CreateObjectCollection(items)
		check(t, "CreateObjectCollection", err)
		view := (*webview2.ICoreWebView2ObjectCollectionView)(unsafe.Pointer(collection))
		count, err := view.GetCount()
		check(t, "GetCount", err)
		if count != uint32(len(items)) {
			t.Errorf("object collection has %d items, want %d", count, len(items))
		}
		for index, want := range items {
			got, err := view.GetValueAtIndex(uint32(index))
			check(t, "GetValueAtIndex", err)
			if got != want {
				t.Errorf("item %d = %p, want %p", index, got, want)
			}
			got.Release()
		}
		collection.Release()
		env14.Release()
	} else {
		t.Log("ICoreWebView2Environment14 not available: skipping the array check")
	}

	webview, err := controller.GetCoreWebView2()
	check(t, "GetCoreWebView2", err)
	defer webview.Release()

	settings, err := webview.GetSettings()
	check(t, "GetSettings", err)
	check(t, "PutIsStatusBarEnabled(false)", settings.PutIsStatusBarEnabled(false))
	statusBar, err := settings.GetIsStatusBarEnabled()
	check(t, "GetIsStatusBarEnabled", err)
	if statusBar {
		t.Error("PutIsStatusBarEnabled(false) did not stick")
	}
	settings.Release()

	// Event registration, navigation with a string argument, and removal
	// with a by-value EventRegistrationToken.
	var navigated, navigationOK bool
	navH := webview2.NewICoreWebView2NavigationCompletedEventHandler(&navigationHandler{
		done: func(args *webview2.ICoreWebView2NavigationCompletedEventArgs) {
			ok, err := args.GetIsSuccess()
			navigationOK = err == nil && ok
			navigated = true
		}})
	token, err := webview.AddNavigationCompleted(navH)
	check(t, "AddNavigationCompleted", err)
	check(t, "NavigateToString", webview.NavigateToString(`<html><body><p id="p">日本語 🐇</p></body></html>`))
	pump(t, "navigation", func() bool { return navigated })
	if !navigationOK {
		t.Error("navigation did not succeed")
	}
	check(t, "RemoveNavigationCompleted", webview.RemoveNavigationCompleted(token))
	runtime.KeepAlive(navH)

	// String callback.
	var scriptDone bool
	var scriptResult string
	scriptH := webview2.NewICoreWebView2ExecuteScriptCompletedHandler(&scriptHandler{
		done: func(code uintptr, result string) {
			if code != 0 {
				t.Errorf("ExecuteScript failed: %#x", code)
			}
			scriptResult = result
			scriptDone = true
		}})
	check(t, "ExecuteScript", webview.ExecuteScript(`document.getElementById("p").textContent`, scriptH))
	pump(t, "script", func() bool { return scriptDone })
	runtime.KeepAlive(scriptH)
	if scriptResult != `"日本語 🐇"` {
		t.Errorf("ExecuteScript result %q", scriptResult)
	}

	// Cookie expiry: another by-value double, with string inputs.
	webview2_2 := webview.GetICoreWebView2_2()
	if webview2_2 == nil {
		t.Fatal("ICoreWebView2_2 not available")
	}
	cookies, err := webview2_2.GetCookieManager()
	check(t, "GetCookieManager", err)
	cookie, err := cookies.CreateCookie("name", "value", ".example.com", "/")
	check(t, "CreateCookie", err)
	expires := float64(time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC).Unix())
	check(t, "PutExpires", cookie.PutExpires(expires))
	gotExpires, err := cookie.GetExpires()
	check(t, "GetExpires", err)
	if gotExpires != expires {
		t.Errorf("cookie expiry round trip: put %v, got %v", expires, gotExpires)
	}
	domain, err := cookie.GetDomain()
	check(t, "GetDomain", err)
	if domain != ".example.com" {
		t.Errorf("cookie domain %q", domain)
	}
	cookie.Release()
	cookies.Release()
	webview2_2.Release()

	// A failing call must surface its HRESULT, not a stale GetLastError.
	err = controller.PutZoomFactor(-1)
	if errno, ok := err.(syscall.Errno); !ok || int32(errno) >= 0 {
		t.Errorf("PutZoomFactor(-1) = %v, want an HRESULT failure", err)
	}

	// Two doubles in the middle of the signature, followed by a handler.
	webview2_13 := webview.GetICoreWebView2_13()
	if webview2_13 == nil {
		t.Skip("ICoreWebView2_13 not available: runtime too old for the profile checks")
	}
	profile, err := webview2_13.GetProfile()
	check(t, "GetProfile", err)
	profileName, err := profile.GetProfileName()
	check(t, "GetProfileName", err)
	profilePath, err := profile.GetProfilePath()
	check(t, "GetProfilePath", err)
	t.Logf("profile %q at %s", profileName, profilePath)
	if !strings.HasPrefix(strings.ToLower(profilePath), strings.ToLower(userData)) {
		t.Errorf("profile path %q is not under the user data folder %q", profilePath, userData)
	}
	profile2 := profile.GetICoreWebView2Profile2()
	if profile2 == nil {
		t.Fatal("ICoreWebView2Profile2 not available")
	}
	var clearDone bool
	var clearCode uintptr
	clearH := webview2.NewICoreWebView2ClearBrowsingDataCompletedHandler(&clearHandler{
		done: func(code uintptr) { clearCode, clearDone = code, true }})
	now := float64(time.Now().Unix())
	check(t, "ClearBrowsingDataInTimeRange", profile2.ClearBrowsingDataInTimeRange(
		webview2.COREWEBVIEW2_BROWSING_DATA_KINDS_ALL_SITE, now-3600, now, clearH))
	pump(t, "ClearBrowsingDataInTimeRange", func() bool { return clearDone })
	runtime.KeepAlive(clearH)
	if clearCode != 0 {
		t.Errorf("ClearBrowsingDataInTimeRange completed with %#x", clearCode)
	}
	profile2.Release()
	profile.Release()
	webview2_13.Release()

}
