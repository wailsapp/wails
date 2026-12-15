//go:build (darwin && cgo && !ios && !server && !gpuview) || (linux && cgo && !purego && !fluidui && !gtk3 && !android && !server && !gpuview)

package application

/*
#include "embedded_webview_native.h"
*/
import "C"
import (
	"fmt"
	"runtime/cgo"
	"unsafe"
)

type nativeEmbeddedWebView struct {
	native unsafe.Pointer
	owner  cgo.Handle
}

func newEmbeddedWebView(parent *WebviewWindow, owner *EmbeddedWebView) (embeddedWebViewImpl, error) {
	v := &nativeEmbeddedWebView{owner: cgo.NewHandle(owner)}
	js := 0
	if owner.options.JavaScript {
		js = 1
	}
	v.native = C.fluidui_web_new(parent.NativeWindow(), C.uintptr_t(v.owner), C.int(js))
	if v.native == nil {
		v.owner.Delete()
		return nil, fmt.Errorf("create native embedded webview")
	}
	return v, nil
}
func (v *nativeEmbeddedWebView) layout(r Rect, clips []Rect, radius float64) error {
	rect := func(r Rect) C.FluidUIWebRect {
		return C.FluidUIWebRect{x: C.int(r.X), y: C.int(r.Y), width: C.int(r.Width), height: C.int(r.Height)}
	}
	regions := make([]C.FluidUIWebRect, len(clips))
	for i, r := range clips {
		regions[i] = rect(r)
	}
	var first *C.FluidUIWebRect
	if len(regions) > 0 {
		first = &regions[0]
	}
	C.fluidui_web_layout(v.native, rect(r), first, C.int(len(regions)), C.double(radius))
	return nil
}
func (v *nativeEmbeddedWebView) navigate(url string) error {
	str := C.CString(url)
	defer C.free(unsafe.Pointer(str))
	C.fluidui_web_navigate(v.native, str)
	return nil
}
func (v *nativeEmbeddedWebView) html(html string) error {
	str := C.CString(html)
	defer C.free(unsafe.Pointer(str))
	C.fluidui_web_html(v.native, str)
	return nil
}
func (v *nativeEmbeddedWebView) focus() error { C.fluidui_web_focus(v.native); return nil }
func (v *nativeEmbeddedWebView) evaluate(script string, callback func(string, error)) error {
	str := C.CString(script)
	defer C.free(unsafe.Pointer(str))
	request := cgo.NewHandle(callback)
	C.fluidui_web_evaluate(v.native, str, C.uintptr_t(request))
	return nil
}
func (v *nativeEmbeddedWebView) close() {
	if v.native != nil {
		C.fluidui_web_close(v.native)
		v.native = nil
		v.owner.Delete()
	}
}

//export fluiduiWebNavigation
func fluiduiWebNavigation(owner C.uintptr_t, url *C.char) C.int {
	if cgo.Handle(owner).Value().(*EmbeddedWebView).allowNavigation(C.GoString(url)) {
		return 1
	}
	return 0
}

//export fluiduiWebLoaded
func fluiduiWebLoaded(owner C.uintptr_t, message *C.char) {
	var err error
	if message != nil {
		err = fmt.Errorf("%s", C.GoString(message))
	}
	cgo.Handle(owner).Value().(*EmbeddedWebView).loaded(err)
}

//export fluiduiWebEvaluated
func fluiduiWebEvaluated(request C.uintptr_t, result, message *C.char) {
	handle := cgo.Handle(request)
	callback := handle.Value().(func(string, error))
	handle.Delete()
	var err error
	if message != nil {
		err = fmt.Errorf("%s", C.GoString(message))
	}
	callback(C.GoString(result), err)
}
