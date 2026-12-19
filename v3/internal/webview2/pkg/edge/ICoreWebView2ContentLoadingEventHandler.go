//go:build windows

package edge

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

type ICoreWebView2ContentLoadingEventHandler struct {
	vtbl     *contentLoadingVtbl
	chromium *Chromium
}

type contentLoadingVtbl struct {
	_IUnknownVtbl
	Invoke ComProc
}

var contentLoadingIID = NewGUID("{364471e7-f2be-4910-bdba-d72077d51c4b}")
var unknownIID = NewGUID("{00000000-0000-0000-c000-000000000046}")

var contentLoadingMethods = contentLoadingVtbl{
	_IUnknownVtbl: _IUnknownVtbl{
		QueryInterface: NewComProc(func(this *ICoreWebView2ContentLoadingEventHandler, iid *GUID, result **ICoreWebView2ContentLoadingEventHandler) uintptr {
			if result == nil {
				return uintptr(windows.E_POINTER)
			}
			*result = nil
			if iid == nil || (*iid != *unknownIID && *iid != *contentLoadingIID) {
				return uintptr(windows.E_NOINTERFACE)
			}
			*result = this
			handlerAddRef(unsafe.Pointer(this))
			return 0
		}),
		AddRef:  NewComProc(handlerAddRef),
		Release: NewComProc(handlerRelease),
	},
	Invoke: NewComProc(func(this *ICoreWebView2ContentLoadingEventHandler, sender *ICoreWebView2, _ *IUnknown) uintptr {
		if callback := this.chromium.ContentLoadingCallback; callback != nil {
			callback(sender)
		}
		return 0
	}),
}
