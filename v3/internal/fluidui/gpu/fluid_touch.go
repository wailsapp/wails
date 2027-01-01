package gpu

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/hosttouch"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"
)

// TouchEvent is the local browser touch bridge used by fluidui. Ordinary
// Ebitengine touch polling remains unchanged; other hosts produce no events.
type TouchEvent = hosttouch.Event

const (
	TouchStart  = hosttouch.Start
	TouchMove   = hosttouch.Move
	TouchEnd    = hosttouch.End
	TouchCancel = hosttouch.Cancel
)

// AppendFluidUITouchEvents drains ordered touch edges in logical coordinates.
// Consumers must not also dispatch the polled touch snapshot for the same host.
func AppendFluidUITouchEvents(dst []TouchEvent) []TouchEvent {
	return hosttouch.AppendTo(dst)
}

// TouchGestureValid reports an unrevoked trusted visible browser gesture.
func TouchGestureValid(g uint64) bool {
	h, ok := any(ui.Get()).(interface{ TouchGestureValid(uint64) bool })
	return ok && h.TouchGestureValid(g)
}

// TouchEditorFocused reports a gesture-owned browser editor's DOM focus.
func TouchEditorFocused(g uint64) bool {
	h, ok := any(ui.Get()).(interface{ TouchEditorFocused(uint64) bool })
	return ok && h.TouchEditorFocused(g)
}

// BrowserInputEpoch changes when non-touch browser input arrives.
func BrowserInputEpoch() uint64 {
	if h, ok := any(ui.Get()).(interface{ BrowserInputEpoch() uint64 }); ok {
		return h.BrowserInputEpoch()
	}
	return 0
}

// SetTouchEnd registers an optional synchronous browser gesture callback.
// The returned disposer only removes this registration, never a newer owner.
func SetTouchEnd(f func()) func() {
	if h, ok := any(ui.Get()).(interface{ SetTouchEnd(func()) func() }); ok {
		return h.SetTouchEnd(f)
	}
	return func() {}
}

// TakeFluidUICompleteTap atomically takes one complete single-contact gesture.
// Unsupported batches remain queued for ordinary frame polling.
func TakeFluidUICompleteTap(dst []TouchEvent) []TouchEvent {
	return hosttouch.TakeCompleteTap(dst)
}
