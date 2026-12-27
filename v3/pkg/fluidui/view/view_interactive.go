package view

import (
	"errors"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Toast is a notification for View.Toast. It needs a title or a description.
type Toast struct {
	Title, Description string
	// Destructive shows it as an error.
	Destructive bool
}

// Toast shows a notification in the view's toaster component. It may be called
// from any goroutine once the view is in a window; a view without a toaster
// reports that to OnError.
func (v *View) Toast(toast Toast) error {
	if toast.Title == "" && toast.Description == "" {
		return errors.New("a toast needs a title or a description")
	}
	v.mu.Lock()
	scope, native := v.scope, v.native
	v.mu.Unlock()
	if scope == nil {
		return errors.New("the view is not in a window")
	}
	if scope.Post(func() { v.raiseToast(toast) }) {
		v.wake(native)
	}
	return nil
}

// toastIfShown is Bindings.Toast for one view: a view with no toaster component
// leaves the toast to those that have one.
func (v *View) toastIfShown(toast Toast) {
	v.mu.Lock()
	scope, native := v.scope, v.native
	v.mu.Unlock()
	if scope != nil && scope.Post(func() {
		if v.toasterNode() != nil {
			v.raiseToast(toast)
		}
	}) {
		v.wake(native)
	}
}

// toasterNode finds the view's toaster component, if it has one.
func (v *View) toasterNode() *viewdoc.Node {
	var node *viewdoc.Node
	v.window.Root.Walk(func(candidate *viewdoc.Node) bool {
		if candidate.Type == "toaster" {
			node = candidate
		}
		return node == nil
	})
	return node
}

// showToaster makes the toaster exist, which is the first toast's job.
func (v *View) showToaster(options fluidui.ToasterOptions) bool {
	if v.toaster != nil {
		return true
	}
	toaster, err := v.native.UI.AddToaster(options)
	if err != nil {
		v.report(err)
		return false
	}
	v.toaster = toaster
	return true
}

// raiseToast runs on the render thread, which is where a reload swaps the document.
func (v *View) raiseToast(toast Toast) {
	node := v.toasterNode()
	if node == nil {
		v.report(errors.New("the view has no toaster component"))
		return
	}
	options, duration := viewdoc.ToasterOf(node)
	if !v.showToaster(options) {
		return
	}
	shown := fluidui.ToastOptions{Title: toast.Title, Description: toast.Description, Duration: duration}
	if toast.Destructive {
		shown.Variant = fluidui.Destructive
	}
	if _, err := v.toaster.Add(shown); err != nil {
		v.report(err)
	}
}

// raiseFailure shows a failed action in the view's toaster, or one made for the
// purpose. It runs on the render thread.
func (v *View) raiseFailure(failure *fluidui.ActionError) {
	options := fluidui.ToasterOptions{ID: "wails:view-errors", Position: fluidui.ToastBottomRight}
	if node := v.toasterNode(); node != nil {
		options, _ = viewdoc.ToasterOf(node)
	}
	if !v.showToaster(options) {
		return
	}
	if _, err := v.toaster.Add(fluidui.ActionToast(failure)); err != nil {
		v.report(err)
	}
}

// dropToaster removes the toaster before a reload, which may move it and which
// adds the page again above it.
func (v *View) dropToaster() {
	if v.toaster != nil {
		_ = v.native.UI.RemoveTree(v.toaster.Root().ID)
		v.toaster = nil
	}
}
