//go:build linux && cgo && !purego && !fluidui && !gtk3 && !android && !server && !gpuview

package wailsui

/*
#cgo pkg-config: gtk4
#cgo LDFLAGS: -ldl
#include "surface_linux.h"
#include <stdlib.h>
*/
import "C"

import "unsafe"

// nativeSurface is the surface of surface_linux.c. Everything here hands a call across
// to it, or brings one of its callbacks back.
type nativeSurface C.GPUUISurface

func newNativeSurface(window unsafe.Pointer, handle uintptr) *nativeSurface {
	return (*nativeSurface)(C.gpuui_surface_new((*C.GtkWindow)(window), C.uintptr_t(handle)))
}

// roundFrameless gives a frameless window GTK's rounded corners and shadow.
func roundFrameless(window unsafe.Pointer) { C.gpuui_window_round_frameless((*C.GtkWindow)(window)) }

func (n *nativeSurface) c() *C.GPUUISurface   { return (*C.GPUUISurface)(n) }
func (n *nativeSurface) widget() *C.GtkWidget { return C.gpuui_surface_widget(n.c()) }
func (n *nativeSurface) acceptFiles()         { C.gpuui_surface_accept_files(n.c()) }
func (n *nativeSurface) requestFrame()        { C.gpuui_surface_request_frame(n.c()) }
func (n *nativeSurface) makeCurrent()         { C.gpuui_surface_make_current(n.c()) }
func (n *nativeSurface) restoreFramebuffer()  { C.gpuui_surface_restore_framebuffer(n.c()) }
func (n *nativeSurface) resetIME()            { C.gpuui_surface_reset_ime(n.c()) }
func (n *nativeSurface) close()               { C.gpuui_surface_close(n.c()) }
func (n *nativeSurface) mapped() bool         { return C.gtk_widget_get_mapped(n.widget()) != 0 }

func (n *nativeSurface) size() (width, height, scale int) {
	w := n.widget()
	return int(C.gtk_widget_get_width(w)), int(C.gtk_widget_get_height(w)), int(C.gtk_widget_get_scale_factor(w))
}

func (n *nativeSurface) windowCursor(shape int) int {
	return int(C.gpuui_surface_window_cursor(n.c(), C.int(shape)))
}

func (n *nativeSurface) setCursor(name string) {
	value := C.CString(name)
	defer C.free(unsafe.Pointer(value))
	C.gtk_widget_set_cursor_from_name(n.widget(), value)
}

func (n *nativeSurface) caret(x, y, width, height int) {
	C.gpuui_surface_caret(n.c(), C.int(x), C.int(y), C.int(width), C.int(height))
}

func (n *nativeSurface) glError() (string, bool) {
	message := C.gpuui_surface_error(n.c())
	return C.GoString(message), message != nil
}

func (n *nativeSurface) usesES() bool {
	context := C.gtk_gl_area_get_context((*C.GtkGLArea)(unsafe.Pointer(n.widget())))
	return C.gdk_gl_context_get_use_es(context) != 0
}

func (n *nativeSurface) setContinuous(active bool) {
	enabled := C.int(0)
	if active {
		enabled = 1
	}
	C.gpuui_surface_set_continuous(n.c(), enabled)
}

func (n *nativeSurface) writeText(text string) {
	value := C.CString(text)
	defer C.free(unsafe.Pointer(value))
	C.gpuui_clipboard_write(n.c(), value)
}

// hostAvailable has nothing to find out here: the build refused a GTK that is too old.
func hostAvailable() error { return nil }

func onMainContext() bool { return C.g_main_context_is_owner(C.g_main_context_default()) != 0 }
func framebuffer() uint32 { return uint32(C.gpuui_framebuffer()) }

func readPixels(framebuffer uint32, width, height int, pixels []byte) uint32 {
	return uint32(C.gpuui_read_pixels(C.uint(framebuffer), C.int(width), C.int(height), unsafe.Pointer(&pixels[0])))
}

func keyvalToLower(keyval uint32) uint32 { return uint32(C.gdk_keyval_to_lower(C.guint(keyval))) }

//export gpuuiRender
func gpuuiRender(handle C.uintptr_t) { getSurface(uintptr(handle)).render() }

//export gpuuiUnrealize
func gpuuiUnrealize(handle C.uintptr_t) { getSurface(uintptr(handle)).unrealize() }

//export gpuuiPointer
func gpuuiPointer(handle C.uintptr_t, x, y C.double) {
	getSurface(uintptr(handle)).pointer(float64(x), float64(y))
}

//export gpuuiButton
func gpuuiButton(handle C.uintptr_t, button C.uint, down C.int, x, y C.double) {
	getSurface(uintptr(handle)).button(uint32(button), down != 0, float64(x), float64(y))
}

//export gpuuiKey
func gpuuiKey(handle C.uintptr_t, keyval, state C.uint, down C.int) {
	getSurface(uintptr(handle)).key(uint32(keyval), uint32(state), down != 0)
}

//export gpuuiText
func gpuuiText(handle C.uintptr_t, text *C.char) { getSurface(uintptr(handle)).text(C.GoString(text)) }

//export gpuuiPreedit
func gpuuiPreedit(handle C.uintptr_t, text *C.char, cursor C.int) {
	getSurface(uintptr(handle)).preedit(C.GoString(text), int(cursor))
}

//export gpuuiFocus
func gpuuiFocus(handle C.uintptr_t, focused C.int) { getSurface(uintptr(handle)).focus(focused != 0) }

//export gpuuiScroll
func gpuuiScroll(handle C.uintptr_t, x, y C.double, precise C.int, timestamp C.uint) {
	getSurface(uintptr(handle)).scroll(float64(x), float64(y), precise != 0, uint32(timestamp))
}

//export gpuuiPinch
func gpuuiPinch(handle C.uintptr_t, change C.double) {
	getSurface(uintptr(handle)).pinch(float64(change))
}

//export gpuuiWindowActive
func gpuuiWindowActive(handle C.uintptr_t, active C.int) {
	getSurface(uintptr(handle)).windowActive(active != 0)
}

// A token or label goes to C as a string for it to free, and no token as NULL.
func cToken(value string) *C.char {
	if value == "" {
		return nil
	}
	return C.CString(value)
}

//export gpuuiDragPrepare
func gpuuiDragPrepare(handle C.uintptr_t, x, y C.double) *C.char {
	return cToken(getSurface(uintptr(handle)).dragPrepare(float64(x), float64(y)))
}

//export gpuuiDragOver
func gpuuiDragOver(handle C.uintptr_t, token *C.char, x, y C.double) C.int {
	return cBool(getSurface(uintptr(handle)).dragOver(C.GoString(token), float64(x), float64(y)))
}

//export gpuuiDragLabel
func gpuuiDragLabel(handle C.uintptr_t, token *C.char) *C.char {
	return C.CString(getSurface(uintptr(handle)).dragLabel(C.GoString(token)))
}

//export gpuuiDragLeave
func gpuuiDragLeave(handle C.uintptr_t) { getSurface(uintptr(handle)).dragLeave() }

//export gpuuiDragDrop
func gpuuiDragDrop(handle C.uintptr_t, token *C.char, x, y C.double) C.int {
	return cBool(getSurface(uintptr(handle)).dragDrop(C.GoString(token), float64(x), float64(y)))
}

//export gpuuiDragEnd
func gpuuiDragEnd(handle C.uintptr_t, token *C.char, dropped, cancelled C.int) {
	getSurface(uintptr(handle)).dragEnd(C.GoString(token), dropped != 0, cancelled != 0)
}

//export gpuuiFilesDropped
func gpuuiFilesDropped(handle C.uintptr_t, paths **C.char, count C.int, x, y C.double) {
	dropped := make([]string, 0, int(count))
	for _, path := range unsafe.Slice(paths, int(count)) {
		dropped = append(dropped, C.GoString(path))
	}
	getSurface(uintptr(handle)).filesDropped(dropped, float64(x), float64(y))
}

//export gpuuiWindowFrameless
func gpuuiWindowFrameless(handle C.uintptr_t) C.int {
	return cBool(getSurface(uintptr(handle)).windowFrameless())
}

//export gpuuiWindowDrag
func gpuuiWindowDrag(handle C.uintptr_t, x, y C.double) C.int {
	return cBool(getSurface(uintptr(handle)).windowDrag(float64(x), float64(y)))
}

//export gpuuiWindowGesture
func gpuuiWindowGesture(handle C.uintptr_t) { getSurface(uintptr(handle)).windowGesture() }

func cBool(value bool) C.int {
	if value {
		return 1
	}
	return 0
}
