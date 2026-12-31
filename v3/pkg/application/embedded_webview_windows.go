//go:build windows && !server

package application

import (
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/webview2/pkg/edge"
	"golang.org/x/sys/windows"
	"math"
	"os"
	"unsafe"
)

var embeddedUser32 = windows.NewLazySystemDLL("user32.dll")
var embeddedGDI = windows.NewLazySystemDLL("gdi32.dll")

type windowsEmbeddedWebView struct {
	hwnd, parent   uintptr
	browser        *edge.Chromium
	policyClose    func()
	profile        string
	htmlNavigation string
}

func newEmbeddedWebView(parent *WebviewWindow, owner *EmbeddedWebView) (_ embeddedWebViewImpl, err error) {
	v := &windowsEmbeddedWebView{parent: uintptr(parent.NativeWindow())}
	defer func() {
		if err != nil {
			v.close()
		}
	}()
	// SS_NOTIFY keeps the standard child host hit-testable; plain STATIC
	// controls are transparent to WindowFromPoint and mouse targeting.
	class, _ := windows.UTF16PtrFromString("STATIC")
	v.hwnd, _, err = embeddedUser32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0x40000000|0x04000000|0x02000000|0x00000100, 0, 0, 1, 1, v.parent, 0, 0, 0)
	if v.hwnd == 0 {
		return nil, fmt.Errorf("create webview child: %w", err)
	}
	v.profile, err = os.MkdirTemp("", "fluidui-webview-")
	if err != nil {
		return nil, err
	}
	v.browser = edge.NewChromium()
	v.browser.DataPath = v.profile
	v.browser.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	if err = v.browser.EmbedWithError(v.hwnd); err != nil {
		return nil, err
	}
	settings, err := v.browser.GetSettings()
	if err != nil {
		return nil, err
	}
	err = errors.Join(settings.PutIsScriptEnabled(owner.options.JavaScript), settings.PutAreHostObjectsAllowed(false), settings.PutIsWebMessageEnabled(false), settings.PutAreDefaultScriptDialogsEnabled(false), settings.PutAreDevToolsEnabled(false))
	if err != nil {
		return nil, err
	}
	v.policyClose, err = v.browser.EmbeddedPolicy(func(raw string) bool {
		return raw == v.htmlNavigation && v.htmlNavigation != "" || owner.allowNavigation(raw)
	})
	if err != nil {
		return nil, err
	}
	v.browser.NavigationCompletedCallback = func(_ *edge.ICoreWebView2, args *edge.ICoreWebView2NavigationCompletedEventArgs) {
		success, e := args.GetIsSuccess()
		if !success && e == nil {
			e = fmt.Errorf("webview navigation failed")
		}
		owner.loaded(e)
	}
	return v, nil
}
func (v *windowsEmbeddedWebView) layout(bounds Rect, clips []Rect, radius float64) error {
	if bounds.Width <= 0 || bounds.Height <= 0 || len(clips) == 0 {
		embeddedUser32.NewProc("ShowWindow").Call(v.hwnd, 0)
		return nil
	}
	dpi, _, _ := embeddedUser32.NewProc("GetDpiForWindow").Call(v.parent)
	scale := float64(dpi) / 96
	pixel := func(n int) uintptr { return uintptr(int32(math.Round(float64(n) * scale))) }
	w, h := pixel(bounds.Width), pixel(bounds.Height)
	embeddedUser32.NewProc("SetWindowPos").Call(v.hwnd, 0, pixel(bounds.X), pixel(bounds.Y), w, h, 0x0014)
	region, _, _ := embeddedGDI.NewProc("CreateRectRgn").Call(0, 0, 0, 0)
	for _, clip := range clips {
		part, _, _ := embeddedGDI.NewProc("CreateRectRgn").Call(pixel(clip.X), pixel(clip.Y), pixel(clip.X+clip.Width), pixel(clip.Y+clip.Height))
		embeddedGDI.NewProc("CombineRgn").Call(region, region, part, 2)
		embeddedGDI.NewProc("DeleteObject").Call(part)
	}
	if radius > 0 {
		r := uintptr(math.Round(radius * scale * 2))
		round, _, _ := embeddedGDI.NewProc("CreateRoundRectRgn").Call(0, 0, w+1, h+1, r, r)
		embeddedGDI.NewProc("CombineRgn").Call(region, region, round, 1)
		embeddedGDI.NewProc("DeleteObject").Call(round)
	}
	if ok, _, err := embeddedUser32.NewProc("SetWindowRgn").Call(v.hwnd, region, 1); ok == 0 {
		embeddedGDI.NewProc("DeleteObject").Call(region)
		return err
	}
	v.browser.ResizeWithBounds(&edge.Rect{Right: int32(w), Bottom: int32(h)})
	embeddedUser32.NewProc("ShowWindow").Call(v.hwnd, 5)
	// The controller was created in a hidden host, so its browser stays hidden until told.
	return v.browser.Show()
}
func (v *windowsEmbeddedWebView) navigate(url string) error {
	v.htmlNavigation = ""
	return v.browser.NavigateEmbedded(url, false)
}
func (v *windowsEmbeddedWebView) html(html string) error {
	// WebView2 reports this exact URI for app-owned NavigateToString content.
	// Do not allow arbitrary page-initiated data: navigation.
	v.htmlNavigation = "data:text/html;charset=utf-8;base64," + base64.StdEncoding.EncodeToString([]byte(html))
	return v.browser.NavigateEmbedded(html, true)
}
func (v *windowsEmbeddedWebView) focus() error { v.browser.Focus(); return nil }
func (v *windowsEmbeddedWebView) evaluate(script string, cb func(string, error)) error {
	return v.browser.EvalWithResult(script, cb)
}
func (v *windowsEmbeddedWebView) close() {
	if v.policyClose != nil {
		v.policyClose()
		v.policyClose = nil
	}
	if v.browser != nil {
		v.browser.Close()
		v.browser = nil
	}
	if v.hwnd != 0 {
		embeddedUser32.NewProc("DestroyWindow").Call(v.hwnd)
		v.hwnd = 0
	}
	if v.profile != "" {
		_ = os.RemoveAll(v.profile)
	}
}
