//go:build ios

package wailsui

/*
#include <stdbool.h>
#include <stdlib.h>
#include "editor_ios.h"
*/
import "C"

import (
	"encoding/json"
	"image"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// syncEditor shows the platform's text controls as the focused field now is.
func (s *surface) syncEditor() {
	provider := s.editorUI()
	if provider == nil || s.closed {
		return
	}
	encoded := ""
	e, editing := provider.HostTextEditor(uihost.Key{})
	s.keepEditorInView(e, editing)
	if editing {
		b, _ := json.Marshal(newMobileEditor(e).shifted(mobileKeyboard.shift() / s.metrics().Scale))
		encoded = string(b)
	}
	if encoded == s.editor {
		return
	}
	s.editor = encoded
	iosCalls.setEditor(s.view, uintptr(s.handle), encoded)
}

func init() {
	mobileKeyboard.set = gpu.SetFluidUIHostTextBounds
	mobileKeyboard.clear = gpu.ClearFluidUIHostTextBounds
	mobileKeyboard.shift = gpu.HostKeyboardShift
}

// wailsuiKeyboard is what the software keyboard leaves of the view, in points: all of
// its width, down to bottom.
//
//export wailsuiKeyboard
func wailsuiKeyboard(handle C.uintptr_t, width, bottom C.double) {
	s := surfaceOf(handle)
	if s == nil {
		return
	}
	scale := s.metrics().Scale
	visible := image.Rect(0, 0, int(float64(width)*scale), int(float64(bottom)*scale))
	s.keyboard.visible.Store(&visible)
	s.schedule.wake()
}

// edit applies what the platform's controls did to the focused field, and shows the
// controls what came of it, which need not be what they did.
func (s *surface) edit(apply func(*fluidui.UI, uihost.TextEditor[fluidui.Rect]) bool) bool {
	provider := s.editorUI()
	if provider == nil {
		return false
	}
	e, ok := provider.HostTextEditor(uihost.Key{})
	if !ok || !apply(provider, e) {
		return false
	}
	if game, ok := s.session.Game.(interface{ Invalidate() }); ok {
		game.Invalidate()
	}
	s.syncEditor()
	s.schedule.wake()
	return true
}

//export wailsuiEditReplace
func wailsuiEditReplace(handle C.uintptr_t, id C.uint64_t, start, end C.long, text *C.char) C.bool {
	s := surfaceOf(handle)
	if s == nil {
		return false
	}
	value := C.GoString(text)
	return C.bool(s.edit(func(u *fluidui.UI, e uihost.TextEditor[fluidui.Rect]) bool {
		return u.HostReplaceText(uihost.Key{}, uint64(id), runeOffset(e.Text, int(start)), runeOffset(e.Text, int(end)), value)
	}))
}

//export wailsuiEditSelect
func wailsuiEditSelect(handle C.uintptr_t, id C.uint64_t, anchor, caret C.long) C.bool {
	s := surfaceOf(handle)
	if s == nil {
		return false
	}
	return C.bool(s.edit(func(u *fluidui.UI, e uihost.TextEditor[fluidui.Rect]) bool {
		return u.HostSelectText(uihost.Key{}, uint64(id), runeOffset(e.Text, int(anchor)), runeOffset(e.Text, int(caret)))
	}))
}

//export wailsuiEditCompose
func wailsuiEditCompose(handle C.uintptr_t, id C.uint64_t, text *C.char, start, end C.long) C.bool {
	s := surfaceOf(handle)
	if s == nil {
		return false
	}
	value := C.GoString(text)
	return C.bool(s.edit(func(u *fluidui.UI, e uihost.TextEditor[fluidui.Rect]) bool {
		return u.HostComposeText(uihost.Key{}, uint64(id), value, runeOffset(value, int(start)), runeOffset(value, int(end)))
	}))
}

//export wailsuiEditCommit
func wailsuiEditCommit(handle C.uintptr_t, id C.uint64_t) C.bool {
	s := surfaceOf(handle)
	if s == nil {
		return false
	}
	return C.bool(s.edit(func(u *fluidui.UI, _ uihost.TextEditor[fluidui.Rect]) bool {
		return u.HostCommitComposition(uihost.Key{}, uint64(id))
	}))
}

// wailsuiEditKey presses a key the field's editing leaves to the content, such as
// Return. It is drawn at once, so that what is typed next follows it.
//
//export wailsuiEditKey
func wailsuiEditKey(handle C.uintptr_t, usage C.long) {
	s := surfaceOf(handle)
	key, ok := iosKeys[int(usage)]
	if s == nil || !ok {
		return
	}
	s.enqueue(gpu.HostInput{Kind: "key", Key: int(key), Down: true})
	s.frame()
	if s.closed {
		return
	}
	s.enqueue(gpu.HostInput{Kind: "key", Key: int(key)})
}

// wailsuiEditBlur is the person putting the keyboard away.
//
//export wailsuiEditBlur
func wailsuiEditBlur(handle C.uintptr_t, id C.uint64_t) {
	s := surfaceOf(handle)
	if s == nil {
		return
	}
	s.edit(func(u *fluidui.UI, e uihost.TextEditor[fluidui.Rect]) bool {
		if e.ID != uint64(id) {
			return false
		}
		u.Blur()
		return true
	})
}

func setIOSEditor(view unsafe.Pointer, handle uintptr, editor string) {
	if editor == "" {
		C.wailsuiViewSetEditor(view, C.uintptr_t(handle), nil)
		return
	}
	encoded := C.CString(editor)
	defer C.free(unsafe.Pointer(encoded))
	C.wailsuiViewSetEditor(view, C.uintptr_t(handle), encoded)
}
