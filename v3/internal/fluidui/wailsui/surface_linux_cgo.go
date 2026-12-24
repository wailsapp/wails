//go:build linux && cgo && !purego && !fluidui && !gtk3 && !android && !server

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
type nativeSurface C.FluidUISurface

func newNativeSurface(window unsafe.Pointer, handle uintptr) *nativeSurface {
	return (*nativeSurface)(C.fluidui_surface_new((*C.GtkWindow)(window), C.uintptr_t(handle)))
}

// roundFrameless gives a frameless window GTK's rounded corners and shadow.
func roundFrameless(window unsafe.Pointer) { C.fluidui_window_round_frameless((*C.GtkWindow)(window)) }

func (n *nativeSurface) c() *C.FluidUISurface   { return (*C.FluidUISurface)(n) }
func (n *nativeSurface) widget() *C.GtkWidget { return C.fluidui_surface_widget(n.c()) }
func (n *nativeSurface) acceptFiles()         { C.fluidui_surface_accept_files(n.c()) }
func (n *nativeSurface) requestFrame()        { C.fluidui_surface_request_frame(n.c()) }
func (n *nativeSurface) makeCurrent()         { C.fluidui_surface_make_current(n.c()) }
func (n *nativeSurface) restoreFramebuffer()  { C.fluidui_surface_restore_framebuffer(n.c()) }
func (n *nativeSurface) resetIME()            { C.fluidui_surface_reset_ime(n.c()) }
func (n *nativeSurface) close()               { C.fluidui_surface_close(n.c()) }
func (n *nativeSurface) mapped() bool         { return C.gtk_widget_get_mapped(n.widget()) != 0 }

func (n *nativeSurface) size() (width, height, scale int) {
	w := n.widget()
	return int(C.gtk_widget_get_width(w)), int(C.gtk_widget_get_height(w)), int(C.gtk_widget_get_scale_factor(w))
}

func (n *nativeSurface) windowCursor(shape int) int {
	return int(C.fluidui_surface_window_cursor(n.c(), C.int(shape)))
}

func (n *nativeSurface) setCursor(name string) {
	value := C.CString(name)
	defer C.free(unsafe.Pointer(value))
	C.gtk_widget_set_cursor_from_name(n.widget(), value)
}

func (n *nativeSurface) caret(x, y, width, height int) {
	C.fluidui_surface_caret(n.c(), C.int(x), C.int(y), C.int(width), C.int(height))
}

func (n *nativeSurface) glError() (string, bool) {
	message := C.fluidui_surface_error(n.c())
	return C.GoString(message), message != nil
}

func (n *nativeSurface) usesX11() bool {
	name := C.CString("GdkX11Display")
	defer C.free(unsafe.Pointer(name))
	x11 := C.g_type_from_name(name)
	display := C.gtk_widget_get_display(n.widget())
	return x11 != 0 && C.g_type_check_instance_is_a((*C.GTypeInstance)(unsafe.Pointer(display)), x11) != 0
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
	C.fluidui_surface_set_continuous(n.c(), enabled)
}

func (n *nativeSurface) writeText(text string) {
	value := C.CString(text)
	defer C.free(unsafe.Pointer(value))
	C.fluidui_clipboard_write(n.c(), value)
}

// hostAvailable has nothing to find out here: the build refused a GTK that is too old.
func hostAvailable() error { return nil }

func onMainContext() bool { return C.g_main_context_is_owner(C.g_main_context_default()) != 0 }
func framebuffer() uint32 { return uint32(C.fluidui_framebuffer()) }

func readPixels(framebuffer uint32, width, height int, pixels []byte) uint32 {
	return uint32(C.fluidui_read_pixels(C.uint(framebuffer), C.int(width), C.int(height), unsafe.Pointer(&pixels[0])))
}

func keyvalToLower(keyval uint32) uint32 { return uint32(C.gdk_keyval_to_lower(C.guint(keyval))) }

//export fluiduiRender
func fluiduiRender(handle C.uintptr_t) { getSurface(uintptr(handle)).render() }

//export fluiduiUnrealize
func fluiduiUnrealize(handle C.uintptr_t) { getSurface(uintptr(handle)).unrealize() }

//export fluiduiPointer
func fluiduiPointer(handle C.uintptr_t, x, y C.double) {
	getSurface(uintptr(handle)).pointer(float64(x), float64(y))
}

//export fluiduiButton
func fluiduiButton(handle C.uintptr_t, button C.uint, down C.int, x, y C.double) {
	getSurface(uintptr(handle)).button(uint32(button), down != 0, float64(x), float64(y))
}

//export fluiduiKey
func fluiduiKey(handle C.uintptr_t, keyval, state C.uint, down C.int) {
	getSurface(uintptr(handle)).key(uint32(keyval), uint32(state), down != 0)
}

//export fluiduiText
func fluiduiText(handle C.uintptr_t, text *C.char) { getSurface(uintptr(handle)).text(C.GoString(text)) }

//export fluiduiPreedit
func fluiduiPreedit(handle C.uintptr_t, text *C.char, cursor C.int) {
	getSurface(uintptr(handle)).preedit(C.GoString(text), int(cursor))
}

//export fluiduiFocus
func fluiduiFocus(handle C.uintptr_t, focused C.int) { getSurface(uintptr(handle)).focus(focused != 0) }

//export fluiduiScroll
func fluiduiScroll(handle C.uintptr_t, x, y C.double, precise C.int, timestamp C.uint) {
	getSurface(uintptr(handle)).scroll(float64(x), float64(y), precise != 0, uint32(timestamp))
}

//export fluiduiPinch
func fluiduiPinch(handle C.uintptr_t, change C.double) {
	getSurface(uintptr(handle)).pinch(float64(change))
}

//export fluiduiWindowActive
func fluiduiWindowActive(handle C.uintptr_t, active C.int) {
	getSurface(uintptr(handle)).windowActive(active != 0)
}

// A token or label goes to C as a string for it to free, and no token as NULL.
func cToken(value string) *C.char {
	if value == "" {
		return nil
	}
	return C.CString(value)
}

//export fluiduiDragPrepare
func fluiduiDragPrepare(handle C.uintptr_t, x, y C.double) *C.char {
	return cToken(getSurface(uintptr(handle)).dragPrepare(float64(x), float64(y)))
}

//export fluiduiDragOver
func fluiduiDragOver(handle C.uintptr_t, token *C.char, x, y C.double) C.int {
	return cBool(getSurface(uintptr(handle)).dragOver(C.GoString(token), float64(x), float64(y)))
}

//export fluiduiDragLabel
func fluiduiDragLabel(handle C.uintptr_t, token *C.char) *C.char {
	return C.CString(getSurface(uintptr(handle)).dragLabel(C.GoString(token)))
}

//export fluiduiDragLeave
func fluiduiDragLeave(handle C.uintptr_t) { getSurface(uintptr(handle)).dragLeave() }

//export fluiduiDragDrop
func fluiduiDragDrop(handle C.uintptr_t, token *C.char, x, y C.double) C.int {
	return cBool(getSurface(uintptr(handle)).dragDrop(C.GoString(token), float64(x), float64(y)))
}

//export fluiduiDragEnd
func fluiduiDragEnd(handle C.uintptr_t, token *C.char, dropped, cancelled C.int) {
	getSurface(uintptr(handle)).dragEnd(C.GoString(token), dropped != 0, cancelled != 0)
}

//export fluiduiFilesDropped
func fluiduiFilesDropped(handle C.uintptr_t, paths **C.char, count C.int, x, y C.double) {
	dropped := make([]string, 0, int(count))
	for _, path := range unsafe.Slice(paths, int(count)) {
		dropped = append(dropped, C.GoString(path))
	}
	getSurface(uintptr(handle)).filesDropped(dropped, float64(x), float64(y))
}

//export fluiduiWindowFrameless
func fluiduiWindowFrameless(handle C.uintptr_t) C.int {
	return cBool(getSurface(uintptr(handle)).windowFrameless())
}

//export fluiduiWindowDrag
func fluiduiWindowDrag(handle C.uintptr_t, x, y C.double) C.int {
	return cBool(getSurface(uintptr(handle)).windowDrag(float64(x), float64(y)))
}

//export fluiduiWindowGesture
func fluiduiWindowGesture(handle C.uintptr_t) { getSurface(uintptr(handle)).windowGesture() }

func cBool(value bool) C.int {
	if value {
		return 1
	}
	return 0
}
