//go:build linux && cgo && !purego && !fluidui && !gtk3 && !android && !server && !gpuview

package wailsui

/*
#include "clipboard_linux.h"
#include <stdlib.h>
*/
import "C"

import "unsafe"

func (n *nativeSurface) readText(id uintptr) { C.fluidui_clipboard_read_text(n.c(), C.uintptr_t(id)) }

func (n *nativeSurface) readFormats(id uintptr, preferred string) {
	names := C.CString(preferred)
	defer C.free(unsafe.Pointer(names))
	C.fluidui_clipboard_read_formats(n.c(), C.uintptr_t(id), names)
}

//export fluiduiClipboardRead
func fluiduiClipboardRead(id C.uintptr_t, mime *C.char, data unsafe.Pointer, length C.gsize, message *C.char) {
	finishClipboardRead(uintptr(id), C.GoString(mime), C.GoBytes(data, C.int(length)), C.GoString(message), message != nil)
}

// waitClipboard runs the main loop until read calls finished. C reads the flag while
// Go's stack may move, so the flag is C's.
func waitClipboard(read func(finished func())) {
	flag := (*C.int)(C.calloc(1, C.sizeof_int))
	defer C.free(unsafe.Pointer(flag))
	read(func() { *flag = 1 })
	C.fluidui_clipboard_wait(flag)
}

func (n *nativeSurface) writeFormats(formats map[string][]byte) bool {
	offers := C.g_ptr_array_new()
	for name, data := range formats {
		mime := C.CString(name)
		var p unsafe.Pointer
		if len(data) > 0 {
			p = unsafe.Pointer(&data[0])
		}
		C.fluidui_clipboard_offer_add(offers, mime, p, C.gsize(len(data)))
		C.free(unsafe.Pointer(mime))
	}
	return C.fluidui_clipboard_offer_commit(n.c(), offers) != 0
}
