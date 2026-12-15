//go:build android && cgo

package wailsui

/*
#include "surface_android.h"
*/
import "C"

import (
	"encoding/json"
	"unicode/utf16"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

// WailsGPUView edits the focused text field with a real text field of Android's, over
// the content's, laid out as the content's is. The person types into Android's own
// copy of the text. What changes there is queued, in order and numbered, for the next
// frame, and each frame says how the content then has the field and the last change
// that is in it. A frame that is behind what the person has since typed changes
// nothing in the copy.

// syncEditor shows the platform's text field as the focused field now is.
func (s *surface) syncEditor() {
	provider := s.editorUI()
	if provider == nil || s.closed {
		return
	}
	encoded := ""
	e, editing := provider.HostTextEditor(uihost.Key{})
	s.keepEditorInView(e, editing)
	if editing {
		editor := newMobileEditor(e).shifted(mobileKeyboard.shift() / s.metrics().Scale)
		editor.Applied = s.edits.applied
		b, _ := json.Marshal(editor)
		encoded = string(b)
	}
	if encoded == s.editor {
		return
	}
	s.editor = encoded
	androidCalls.setEditor(encoded)
}

func init() {
	mobileKeyboard.set = gpu.SetGPUUIHostTextBounds
	mobileKeyboard.clear = gpu.ClearGPUUIHostTextBounds
	mobileKeyboard.shift = gpu.HostKeyboardShift
}

// pushEdit queues what the text field did, from the main thread.
func (s *surface) pushEdit(op editorOp) {
	s.edits.push(op)
	s.schedule.wake()
}

//export Java_com_wails_app_WailsGPUView_nativeEditReplace
func Java_com_wails_app_WailsGPUView_nativeEditReplace(env *C.JNIEnv, cls C.jclass, seq, field C.jlong, start, end C.jint, text C.jstring) {
	editReplace(int64(seq), uint64(field), int(start), int(end), javaString(env, text))
}

func editReplace(seq int64, field uint64, start, end int, text string) {
	if s := androidHost.Load(); s != nil {
		s.pushEdit(editorOp{kind: editorReplace, seq: seq, field: field, start: start, end: end, text: text})
	}
}

//export Java_com_wails_app_WailsGPUView_nativeEditSelect
func Java_com_wails_app_WailsGPUView_nativeEditSelect(env *C.JNIEnv, cls C.jclass, seq, field C.jlong, anchor, caret C.jint) {
	if s := androidHost.Load(); s != nil {
		s.pushEdit(editorOp{kind: editorSelect, seq: int64(seq), field: uint64(field), start: int(anchor), end: int(caret)})
	}
}

//export Java_com_wails_app_WailsGPUView_nativeEditMark
func Java_com_wails_app_WailsGPUView_nativeEditMark(env *C.JNIEnv, cls C.jclass, seq, field C.jlong, start, end C.jint) {
	if s := androidHost.Load(); s != nil {
		s.pushEdit(editorOp{kind: editorMark, seq: int64(seq), field: uint64(field), start: int(start), end: int(end)})
	}
}

//export Java_com_wails_app_WailsGPUView_nativeEditKey
func Java_com_wails_app_WailsGPUView_nativeEditKey(env *C.JNIEnv, cls C.jclass, seq C.jlong, code C.jint) {
	s := androidHost.Load()
	key, ok := androidKeys[int(code)]
	if s != nil && ok {
		s.pushEdit(editorOp{kind: editorKey, seq: int64(seq), key: key})
	}
}

// cgoLong is a field's ID as Java passes it.
func cgoLong(id uint64) C.jlong { return C.jlong(id) }

// setAndroidEditor gives WailsGPUView the field, or none.
func setAndroidEditor(editor string) {
	units := utf16.Encode([]rune(editor))
	if len(units) == 0 {
		C.wailsuiSetEditor(nil, 0)
		return
	}
	C.wailsuiSetEditor((*C.uint16_t)(unsafe.Pointer(&units[0])), C.int(len(units)))
}
