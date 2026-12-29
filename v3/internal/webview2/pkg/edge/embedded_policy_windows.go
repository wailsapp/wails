//go:build windows

package edge

import (
	"fmt"
	"golang.org/x/sys/windows"
	"syscall"
	"unsafe"
)

type embeddedEventVtbl struct {
	_IUnknownVtbl
	Invoke ComProc
}
type embeddedEvent struct {
	vtbl   *embeddedEventVtbl
	invoke func(uintptr) uintptr
	iid    windows.GUID
}

var embeddedEventTable = embeddedEventVtbl{_IUnknownVtbl{
	NewComProc(func(this *embeddedEvent, iid, out uintptr) uintptr {
		if out == 0 || iid == 0 {
			return 0x80004003
		}
		*(*uintptr)(unsafe.Pointer(out)) = 0
		if *(*windows.GUID)(unsafe.Pointer(iid)) != this.iid && *(*windows.GUID)(unsafe.Pointer(iid)) != (windows.GUID{Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}) {
			return 0x80004002
		}
		*(*uintptr)(unsafe.Pointer(out)) = uintptr(unsafe.Pointer(this))
		handlerAddRef(unsafe.Pointer(this))
		return 0
	}),
	NewComProc(func(this *embeddedEvent) uintptr { return handlerAddRef(unsafe.Pointer(this)) }),
	NewComProc(func(this *embeddedEvent) uintptr { return handlerRelease(unsafe.Pointer(this)) }),
}, NewComProc(func(this *embeddedEvent, _ uintptr, args uintptr) uintptr { return this.invoke(args) })}

// EmbeddedPolicy installs restrictions before navigating an unprivileged child.
// The returned cleanup unregisters callbacks before its controller is released.
func (e *Chromium) EmbeddedPolicy(allow func(string) bool) (func(), error) {
	e.NavigationPolicy = allow
	popup := &embeddedEvent{vtbl: &embeddedEventTable, iid: *(*windows.GUID)(unsafe.Pointer(NewGUID("{d4c185fe-c81c-4989-97af-2d3fa7ab5651}"))), invoke: func(args uintptr) uintptr {
		// ICoreWebView2NewWindowRequestedEventArgs::put_Handled.
		table := *(*[12]ComProc)(*(*unsafe.Pointer)(unsafe.Pointer(args)))
		hr, _, _ := table[6].Call(args, 1)
		return hr
	}}
	var popupToken _EventRegistrationToken
	hr, _, _ := e.webview.vtbl.AddNewWindowRequested.Call(uintptr(unsafe.Pointer(e.webview)), uintptr(unsafe.Pointer(popup)), uintptr(unsafe.Pointer(&popupToken)))
	if int32(hr) < 0 {
		return nil, syscall.Errno(hr)
	}
	// ICoreWebView2_4 extends the complete base vtable, seven _2 methods and five
	// _3 methods. Keep that inheritance here; its generated wrapper omits it.
	type downloadVtbl struct {
		iCoreWebView2Vtbl
		V2                                                 [7]ComProc
		V3                                                 [5]ComProc
		AddFrame, RemoveFrame, AddDownload, RemoveDownload ComProc
	}
	type downloadInterface struct{ vtbl *downloadVtbl }
	var downloads *downloadInterface
	iid := NewGUID("{20d02d59-6df2-42dc-bd06-f98a694b1302}")
	hr, _, _ = e.webview.vtbl.QueryInterface.Call(uintptr(unsafe.Pointer(e.webview)), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&downloads)))
	if int32(hr) < 0 || downloads == nil {
		e.webview.vtbl.RemoveNewWindowRequested.Call(uintptr(unsafe.Pointer(e.webview)), uintptr(popupToken.value))
		return nil, fmt.Errorf("WebView2 download policy unavailable")
	}
	download := &embeddedEvent{vtbl: &embeddedEventTable, iid: *(*windows.GUID)(unsafe.Pointer(NewGUID("{efedc989-c396-41ca-83f7-07f845a55724}"))), invoke: func(args uintptr) uintptr {
		// ICoreWebView2DownloadStartingEventArgs::put_Cancel.
		table := *(*[12]ComProc)(*(*unsafe.Pointer)(unsafe.Pointer(args)))
		hr, _, _ := table[5].Call(args, 1)
		return hr
	}}
	var downloadToken _EventRegistrationToken
	hr, _, _ = downloads.vtbl.AddDownload.Call(uintptr(unsafe.Pointer(downloads)), uintptr(unsafe.Pointer(download)), uintptr(unsafe.Pointer(&downloadToken)))
	if int32(hr) < 0 {
		downloads.vtbl.Release.Call(uintptr(unsafe.Pointer(downloads)))
		e.webview.vtbl.RemoveNewWindowRequested.Call(uintptr(unsafe.Pointer(e.webview)), uintptr(popupToken.value))
		return nil, syscall.Errno(hr)
	}
	return func() {
		e.NavigationPolicy = nil
		downloads.vtbl.RemoveDownload.Call(uintptr(unsafe.Pointer(downloads)), uintptr(downloadToken.value))
		downloads.vtbl.Release.Call(uintptr(unsafe.Pointer(downloads)))
		e.webview.vtbl.RemoveNewWindowRequested.Call(uintptr(unsafe.Pointer(e.webview)), uintptr(popupToken.value))
	}, nil
}

func (e *Chromium) allowEmbeddedNavigation(args *IUnknown) bool {
	if e.NavigationPolicy == nil {
		return true
	}
	table := *(*[10]ComProc)(*(*unsafe.Pointer)(unsafe.Pointer(args)))
	var uri *uint16
	hr, _, _ := table[3].Call(uintptr(unsafe.Pointer(args)), uintptr(unsafe.Pointer(&uri)))
	allowed := int32(hr) >= 0 && uri != nil && e.NavigationPolicy(windows.UTF16PtrToString(uri))
	if uri != nil {
		windows.CoTaskMemFree(unsafe.Pointer(uri))
	}
	if !allowed {
		table[8].Call(uintptr(unsafe.Pointer(args)), 1)
	}
	return allowed
}

type scriptCompletion struct {
	*Chromium
	callback func(string, error)
}

func (s *scriptCompletion) ExecuteScriptCompleted(code uintptr, result *uint16) uintptr {
	if int32(code) < 0 {
		s.callback("", syscall.Errno(code))
	} else {
		s.callback(windows.UTF16PtrToString(result), nil)
	}
	return 0
}
func (e *Chromium) EvalWithResult(script string, callback func(string, error)) error {
	if e.shuttingDown || e.webview == nil {
		return fmt.Errorf("WebView2 is closed")
	}
	return e.webview.ExecuteScript(script, newICoreWebView2ExecuteScriptCompletedHandler(&scriptCompletion{e, callback}))
}

// NavigateEmbedded returns synchronous API failures to the retained host.
func (e *Chromium) NavigateEmbedded(content string, html bool) error {
	if e.shuttingDown || e.webview == nil {
		return fmt.Errorf("WebView2 is closed")
	}
	if html {
		return e.webview.NavigateToString(content)
	}
	return e.webview.Navigate(content)
}
