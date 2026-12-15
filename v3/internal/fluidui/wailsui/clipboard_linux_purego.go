//go:build linux && (purego || fluidui) && !gtk3 && !android && !server && !gpuview

package wailsui

// The clipboard of clipboard_linux.c, for a build with no cgo. See that file for why a
// read is started and left, with a deadline of its own.

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	clipboardReadMS    = 2000
	clipboardReadLimit = 32 * 1024 * 1024
)

// clipboardRead is one read in progress. GDK's callback and the deadline each hold it,
// and it lets go of what it owns when both have finished with it. GTK knows it by a
// handle, as it is Go's memory.
type clipboardRead struct {
	handle   uintptr
	holders  int
	finished bool
	id       uintptr
	deadline uint32
	cancel   uintptr
	stream   uintptr
	mime     string
	bytes    []byte
}

func (r *clipboardRead) release() {
	if r.holders--; r.holders > 0 {
		return
	}
	if r.stream != 0 {
		g_object_unref(r.stream)
	}
	g_object_unref(r.cancel)
	deleteHostHandle(r.handle)
}

// end reports the read once, whichever comes first of an answer, a failure and the
// deadline. What arrives after that only lets go of the read.
func (r *clipboardRead) end(message string, failed bool) {
	if r.finished {
		return
	}
	r.finished = true
	if r.deadline != 0 {
		g_source_remove(r.deadline)
		r.deadline = 0
		r.release()
	}
	finishClipboardRead(r.id, r.mime, r.bytes, message, failed)
}

func (r *clipboardRead) failed(failure uintptr) {
	r.end(takeError(failure, "the clipboard could not be read"), true)
	r.release()
}

var clipboardLateCallback = purego.NewCallback(func(data uintptr) uintptr {
	r := hostHandle(data).(*clipboardRead)
	r.deadline = 0
	r.end("the program that owns the clipboard did not answer in time", true)
	g_cancellable_cancel(r.cancel)
	r.release()
	return 0 // G_SOURCE_REMOVE
})

func newClipboardRead(id uintptr) *clipboardRead {
	r := &clipboardRead{holders: 2, id: id, cancel: g_cancellable_new()}
	r.handle = newHostHandle(r)
	r.deadline = g_timeout_add(clipboardReadMS, clipboardLateCallback, r.handle)
	return r
}

var clipboardTextReadyCallback = purego.NewCallback(func(object, result, data uintptr) {
	r := hostHandle(data).(*clipboardRead)
	var failure uintptr
	text := gdk_clipboard_read_text_finish(object, result, &failure)
	if text == 0 {
		r.failed(failure)
		return
	}
	value := takeString(text)
	if !r.finished {
		r.mime = "text/plain"
		r.bytes = []byte(value)
	}
	r.end("", false)
	r.release()
})

func (n *nativeSurface) readText(id uintptr) {
	r := newClipboardRead(id)
	gdk_clipboard_read_text_async(gtk_widget_get_clipboard(n.area), r.cancel, clipboardTextReadyCallback, r.handle)
}

// It reads on until the stream ends, so it names itself and is made in init.
var clipboardBytesReadyCallback uintptr

func init() { clipboardBytesReadyCallback = purego.NewCallback(clipboardBytesReady) }

func clipboardBytesReady(object, result, data uintptr) {
	r := hostHandle(data).(*clipboardRead)
	var failure uintptr
	chunk := g_input_stream_read_bytes_finish(object, result, &failure)
	if chunk == 0 {
		r.failed(failure)
		return
	}
	var length uint64
	bytes := g_bytes_get_data(chunk, &length)
	if r.finished {
		length = 0
	}
	if uint64(len(r.bytes))+length > clipboardReadLimit {
		g_bytes_unref(chunk)
		r.end("Clipboard payload exceeds 32 MiB", true)
		r.release()
		return
	}
	if length > 0 {
		r.bytes = append(r.bytes, unsafe.Slice((*byte)(cPointer(bytes)), length)...)
	}
	g_bytes_unref(chunk)
	if length == 0 {
		r.end("", false)
		r.release()
		return
	}
	r.readMore()
}

func (r *clipboardRead) readMore() {
	g_input_stream_read_bytes_async(r.stream, 65536, gPriorityDefault, r.cancel, clipboardBytesReadyCallback, r.handle)
}

var clipboardFormatsReadyCallback = purego.NewCallback(func(object, result, data uintptr) {
	r := hostHandle(data).(*clipboardRead)
	var mime, failure uintptr
	r.stream = gdk_clipboard_read_finish(object, result, &mime, &failure)
	if r.stream == 0 {
		r.failed(failure)
		return
	}
	r.mime = goString(mime)
	r.readMore()
})

func (n *nativeSurface) readFormats(id uintptr, preferred string) {
	r := newClipboardRead(id)
	types := g_strsplit(preferred, "\n", -1)
	gdk_clipboard_read_async(gtk_widget_get_clipboard(n.area), types, gPriorityDefault, r.cancel, clipboardFormatsReadyCallback, r.handle)
	g_strfreev(types)
}

// waitClipboard is for what cannot be told later. GTK may render another surface
// meanwhile, so it resumes with the GL context it entered with, and the read's deadline
// is what bounds it. Inside a frame on X11 that is all it can come to. The loop is Go's,
// so the flag it watches is too: GTK never sees it.
func waitClipboard(read func(finished func())) {
	done := false
	read(func() { done = true })
	context := gdk_gl_context_get_current()
	if context != 0 {
		g_object_ref(context)
	}
	for !done {
		g_main_context_iteration(0, 1)
	}
	if context != 0 {
		gdk_gl_context_make_current(context)
		g_object_unref(context)
	} else {
		gdk_gl_context_clear_current()
	}
}

func (n *nativeSurface) writeFormats(formats map[string][]byte) bool {
	offers := make([]uintptr, 0, len(formats))
	for name, data := range formats {
		var first unsafe.Pointer
		if len(data) > 0 {
			first = unsafe.Pointer(&data[0])
		}
		bytes := g_bytes_new(first, uint64(len(data)))
		offers = append(offers, gdk_content_provider_new_for_bytes(name, bytes))
		g_bytes_unref(bytes)
	}
	// The union takes the offers, and copies the list of them.
	provider := gdk_content_provider_new_union(unsafe.Pointer(unsafe.SliceData(offers)), uint64(len(offers)))
	ok := gdk_clipboard_set_content(gtk_widget_get_clipboard(n.area), provider) != 0
	g_object_unref(provider)
	return ok
}
