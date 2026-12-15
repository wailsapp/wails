package fluidui

import (
	"fmt"
	"reflect"
)

// A stateful widget (DataTable, Sidebar, Terminal and the like) is an Element
// whose root widget carries a controller. Its constructor builds the real
// widgets without a UI. Registration then does what only a live UI can:
//
//	bind  hands the controller its UI, before the tree is validated, because
//	      validation can measure and measuring reads the UI.
//	ready runs after the whole tree is registered, for children the widget adds
//	      itself. A failure removes everything that AddTree call registered.
//
// UI.AddDataTable and the other Add methods are the same construction followed
// by AddTree, so there is one path through each widget.
type elementMount struct {
	controller any
	bind       func(*UI)
	ready      func(*UI) error
}

// unmounted is the UI of a controller whose element is not registered yet. It
// holds no widgets, so a controller's registered check fails with its usual
// error instead of a nil dereference. Nothing may be added to it.
var unmounted = NewUI()

func mounted(e Element, controller any, bind func(*UI), ready func(*UI) error) Element {
	e.Widget.mount = &elementMount{controller: controller, bind: bind, ready: ready}
	return e
}

// failedElement reports a constructor's error from AddTree.
func failedElement(id string, err error) Element {
	return Element{Widget: &Widget{ID: id, Kind: FlexKind}, err: err}
}

func addMounted[T any](ui *UI, e Element) (T, error) {
	var zero T
	if err := ui.AddTree(e); err != nil {
		return zero, err
	}
	return e.Widget.mount.controller.(T), nil
}

// Err reports why a constructor or modifier could not produce a usable element.
// AddTree reports the same error.
func (e Element) Err() error { return e.err }

// Into stores the controller of a widget that has one, so that code outside the
// tree can drive it. target is a pointer to the controller's pointer type:
//
//	var table *fluidui.DataTable
//	fluidui.NewDataTable("orders", options).Into(&table)
//
// The controller is set at once, and is for use after the element is registered.
// Before that its methods have nothing to act on: most report that the widget is
// not registered, and what they do change is replaced when it is. An element whose
// constructor failed leaves target nil, and AddTree reports why. Any other misuse
// panics at construction, as OnChange does.
func (e Element) Into(target any) Element {
	if e.err != nil {
		return e
	}
	id := ""
	if e.Widget != nil {
		id = e.Widget.ID
	}
	if e.Widget == nil || e.Widget.mount == nil {
		panic(fmt.Sprintf("ui: element %q has no controller for Into", id))
	}
	value := reflect.ValueOf(e.Widget.mount.controller)
	pointer := reflect.ValueOf(target)
	if pointer.Kind() != reflect.Pointer || pointer.IsNil() || !value.Type().AssignableTo(pointer.Type().Elem()) {
		panic(fmt.Sprintf("ui: Into for element %q needs a %s, not %T", id, reflect.PointerTo(value.Type()), target))
	}
	pointer.Elem().Set(value)
	return e
}

func bindElements(ui *UI, entries []elementEntry) {
	for _, entry := range entries {
		if m := entry.widget.mount; m != nil && m.bind != nil {
			m.bind(ui)
		}
	}
}

func (ui *UI) finishElements(entries []elementEntry) error {
	for _, entry := range entries {
		m := entry.widget.mount
		if m == nil || m.ready == nil {
			continue
		}
		if err := m.ready(ui); err != nil {
			ui.removeElements(entries)
			return fmt.Errorf("element %q: %w", entry.widget.ID, err)
		}
	}
	return nil
}

// removeElements takes back what one AddTree call registered: each entry whose
// parent is not itself an entry heads a tree that the call added.
func (ui *UI) removeElements(entries []elementEntry) {
	added := make(map[string]bool, len(entries))
	for _, entry := range entries {
		added[entry.widget.ID] = true
	}
	for _, entry := range entries {
		if !added[entry.parent] && ui.byID[entry.widget.ID] == entry.widget {
			_ = ui.Remove(entry.widget.ID)
		}
	}
}

// builtOn makes e, a stateful element, the root of an outer widget whose controller is
// controller: Into and Add reach the outer one, and e's own mount still runs first.
func builtOn(e Element, controller any, bind func(*UI), ready func(*UI) error) Element {
	if e.err != nil {
		return e
	}
	inner := e.Widget.mount
	return mounted(e, controller, func(ui *UI) {
		if inner != nil && inner.bind != nil {
			inner.bind(ui)
		}
		if bind != nil {
			bind(ui)
		}
	}, func(ui *UI) error {
		if inner != nil && inner.ready != nil {
			if err := inner.ready(ui); err != nil {
				return err
			}
		}
		if ready != nil {
			return ready(ui)
		}
		return nil
	})
}
