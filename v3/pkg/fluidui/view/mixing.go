package view

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Slot names a place for Go in a view: a go-element node with this name shows what
// build returns. build runs each time the view is built, on the UI thread, and a
// reload during development runs it again. A row is built from its value, so a
// go-element in a row template shows nothing. The generated Register calls it for a
// method func() fluidui.Element.
func (b *Bindings) Slot(name string, build func() fluidui.Element) { b.slots[name] = build }

// mountSlots puts each go-element's Element inside the widget its node compiled to.
func (v *View) mountSlots() error {
	var failure error
	inTemplate := inRowTemplate(v.window.Root)
	v.window.Root.Walk(func(node *viewdoc.Node) bool {
		if node.Type != "go-element" || inTemplate[node.ID] || failure != nil {
			return failure == nil
		}
		name, _ := viewdoc.NodeProps(node)["slot"].(string)
		build := v.source.bindings.slots[name]
		if build == nil {
			return true
		}
		if err := v.native.UI.AddChildTree(viewdoc.WidgetID(node.ID), build()); err != nil {
			failure = fmt.Errorf("go-element %s: %w", node.ID, err)
		}
		return true
	})
	return failure
}

// Element shows a loaded view inside a tree built in Go:
//
//	notes, err := view.LoadView(views.Files, "notes.view.json", bindings)
//	...
//	fluidui.FlexRow(sidebar, notes.Element("notes"))
//
// It takes the skin and theme of the UI around it, and fills what it is given. Its
// bindings and actions work as in a window of its own, on the same queue as the Go
// around it, and its node IDs share that UI, so two views in one UI need different
// ones. It may be used once, like a view in a window. A view's window settings, its
// titlebar and following files during development belong to a window, and do nothing
// here.
func (v *View) Element(id string) fluidui.Element {
	holder := fluidui.FlexColumn().ID(id).Width(fluidui.Percent(100)).Grow(1)
	return fluidui.WhenReady(uihost.Key{}, holder, func(host *fluidui.UI) error { return v.embed(host, id) })
}

// embed builds the view into a UI it does not own.
func (v *View) embed(host *fluidui.UI, parent string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.native != nil {
		return fmt.Errorf("view %s is already showing", v.name)
	}
	theme := v.themeFor(v.appearance)
	scope := reactive.New()
	v.native, v.scope = &window.View{UI: host, Theme: theme}, scope
	v.embedded = parent
	// The handlers hold the view only while it shows: the UI outlives it, and a view
	// that has gone neither hears its events nor stays in memory through them.
	var showing atomic.Pointer[View]
	showing.Store(v)
	v.unhook = func() { showing.Store(nil) }
	around := host.OnEvent
	host.OnEvent = func(event fluidui.Event) {
		if around != nil {
			around(event)
		}
		if v := showing.Load(); v != nil {
			owner, _, _ := strings.Cut(event.ID, "::")
			v.deliver(owner, event)
		}
	}
	// A refusal a form of the view's shows by its field, as in a window of its own;
	// every other failure is the host's to show.
	aroundFailure := host.OnActionError
	host.OnActionError = func(failure *fluidui.ActionError) bool {
		if v := showing.Load(); v != nil && v.refuseField(failure) {
			return true
		}
		return aroundFailure != nil && aroundFailure(failure)
	}
	host.AddFlush(uihost.Key{}, func() bool { return !scope.Closed() && scope.Flush() > 0 })
	if err := v.populate(theme); err != nil {
		v.native, v.scope = nil, nil
		return err
	}
	root, ok := host.Lookup(v.rootID)
	if !ok {
		return fmt.Errorf("view root %q is missing", v.rootID)
	}
	root.Flex.Width, root.Flex.Height, root.Flex.Grow = fluidui.Percent(100), fluidui.Length{}, 1
	root.Surface, root.SurfaceParts = nil, 0
	v.unsubscribe = v.source.bindings.subscribeToasts(v.toastIfShown)
	_, err := host.OnRemove(parent, v.dispose)
	return err
}

// wake gets a sleeping window up for what was just posted.
func (v *View) wake(native *window.View) {
	if v.embedded != "" {
		native.UI.Post(func() {})
		return
	}
	native.Invalidate()
}
