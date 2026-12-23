// Package binding connects optional reactive state to retained FluidUI widgets.
package binding

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Widget binds the currently registered widget to an effect. Apply reads
// signals/memos, updates the widget, and returns whether it changed anything.
// Invalidate normally names Game.Invalidate; it runs only when apply reports a
// change. The child scope is disposed when the widget is removed or replaced,
// or when its parent is disposed. No renderer or Wails dependency is needed.
func Widget(parent *reactive.Scope, view *fluidui.UI, id string, invalidate func(), apply func(*fluidui.Widget) bool) (*reactive.Scope, error) {
	if parent == nil || parent.Closed() || view == nil || apply == nil || invalidate == nil {
		return nil, fmt.Errorf("binding: live scope, UI, apply and invalidation callback required")
	}
	w, ok := view.Lookup(id)
	if !ok {
		return nil, fmt.Errorf("binding: unknown widget %q", id)
	}
	s := parent.Child()
	cancel, err := view.OnRemove(id, s.Dispose)
	if err != nil {
		s.Dispose()
		return nil, err
	}
	s.Cleanup(cancel)
	s.Effect(func() {
		if current, ok := view.Lookup(id); !ok || current != w {
			s.Dispose()
			return
		}
		if apply(w) {
			invalidate()
		}
	})
	return s, nil
}

// Text binds a non-editable label. For editable controls use their editing API
// in Widget's apply callback so selection and undo state remain coherent.
func Text(parent *reactive.Scope, view *fluidui.UI, id string, invalidate func(), value func() string) (*reactive.Scope, error) {
	if value == nil || view == nil {
		return nil, fmt.Errorf("binding: UI and text value required")
	}
	w, ok := view.Lookup(id)
	if !ok || w.Kind != fluidui.TextKind {
		return nil, fmt.Errorf("binding: %q is not a text widget", id)
	}
	return Widget(parent, view, id, invalidate, func(w *fluidui.Widget) bool {
		next := value()
		if w.Text == next {
			return false
		}
		w.Text = next
		return true
	})
}
