//go:build !production

package fluidui

import (
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
	"weak"

	"github.com/wailsapp/wails/v3/internal/devstate"
)

// Keeping a window's widgets across a rebuild under wails3 dev: where each scroll
// area was scrolled, which widget had the focus, the caret and selection of a text
// field, and the value of a control bound to nothing. A widget is known by its ID.
//
// A control's value comes back only if the code gave it the same starting value in
// both builds: change a default in code and the new default shows; leave it and what
// the user typed shows. A bound control's value is its property's, which comes back
// by the property's name. A password field keeps nothing.
//
// A widget the window adds after it was made, such as a tab's content or a row that
// loads later, is kept the same way: its starting value is what it had when it was
// added, and its state comes back when the new build adds it.

// widgetWait bounds how long collecting a window's widgets waits for the UI thread.
const widgetWait = 500 * time.Millisecond

// restoreTries bounds how many updates a window is given to lay itself out before
// its widgets are put back.
const restoreTries = 120

func init() {
	devstate.SetKeepWindow(func(view any, window string) {
		if ui, ok := view.(*UI); ok && ui != nil {
			ui.keepAcrossRebuild(window)
		}
	})
}

// keptWindow is what is known of one kept window. Its maps are used on the window's
// UI thread only.
type keptWindow struct {
	key     string
	view    weak.Pointer[UI]
	starts  map[string]devstate.Fields // what the code gave each control
	pending map[string]devstate.Widget // handed over for widgets not yet added
	focus   string                     // the focus, for a widget not yet added
}

var (
	keptWindowsMu sync.Mutex
	keptWindows   []*keptWindow
	// keptWindowCount lets a window's Add skip the lookup when nothing is kept.
	keptWindowCount atomic.Int32
)

// keepAcrossRebuild has this UI's widgets kept across a rebuild under wails3 dev, as
// the window named window. The window package asks for it, through devstate, as a
// window's view is made, on the UI thread, before the first frame.
func (ui *UI) keepAcrossRebuild(window string) {
	client := rebuildClient()
	if client == nil {
		return
	}
	kept := &keptWindow{view: weak.Make(ui), starts: ui.widgetStarts(), pending: map[string]devstate.Widget{}}
	addWindow(window, kept)
	rebuild.also(client, func(snapshot *devstate.Snapshot) {
		view := kept.open()
		if view == nil {
			return
		}
		state, ok := view.collectWidgets(kept)
		if !ok {
			snapshot.Dropped = append(snapshot.Dropped, "window "+kept.key+": it was busy, so its widgets were not kept")
			return
		}
		if len(state.Widgets) == 0 && state.Focused == "" {
			return
		}
		if snapshot.Windows == nil {
			snapshot.Windows = map[string]devstate.Window{}
		}
		snapshot.Windows[kept.key] = state
	})
	if state := rebuild.state(client); state != nil {
		if saved, ok := state.Windows[kept.key]; ok {
			ui.restoreWidgets(saved, kept, 0)
		}
	}
}

// addWindow lists a window under the key it is kept by: its name, or, for a second
// open window with that name, "name (2)", and so on, in the order they open. A window
// with no name or title is "window".
func addWindow(name string, kept *keptWindow) {
	if name == "" {
		name = "window"
	}
	keptWindowsMu.Lock()
	defer keptWindowsMu.Unlock()
	taken := map[string]bool{}
	open := keptWindows[:0]
	for _, other := range keptWindows {
		if other.open() != nil {
			open = append(open, other)
			taken[other.key] = true
		}
	}
	keptWindows = open
	key := name
	for n := 2; taken[key]; n++ {
		key = name + " (" + strconv.Itoa(n) + ")"
	}
	kept.key = key
	keptWindows = append(keptWindows, kept)
	keptWindowCount.Store(int32(len(keptWindows)))
}

// open is the window's UI while the window is open, or nil once it has closed.
func (kept *keptWindow) open() *UI {
	view := kept.view.Value()
	if view == nil {
		return nil
	}
	shared := view.shared()
	shared.mu.Lock()
	defer shared.mu.Unlock()
	if shared.closed {
		return nil
	}
	return view
}

// keptWindowOf is the kept window ui is, or nil.
func keptWindowOf(ui *UI) *keptWindow {
	if keptWindowCount.Load() == 0 {
		return nil
	}
	keptWindowsMu.Lock()
	defer keptWindowsMu.Unlock()
	for _, kept := range keptWindows {
		if kept.view.Value() == ui {
			return kept
		}
	}
	return nil
}

// widgetAdded notes what the code gave a widget added to a kept window, and puts
// back what was handed over for it. Add calls it, on the UI thread.
func widgetAdded(ui *UI, w *Widget) {
	kept := keptWindowOf(ui)
	if kept == nil {
		return
	}
	if fields, ok := keptFields(w); ok {
		kept.starts[w.ID] = fields
	}
	saved, ok := kept.pending[w.ID]
	focus := kept.focus == w.ID
	if !ok && !focus {
		return
	}
	delete(kept.pending, w.ID)
	window := devstate.Window{Widgets: map[string]devstate.Widget{}}
	if ok {
		window.Widgets[w.ID] = saved
	}
	if focus {
		window.Focused, kept.focus = w.ID, ""
	}
	ui.restoreLate(window, kept, 0)
}

// widgetStarts is what the code gave each control that holds a value of its own.
func (ui *UI) widgetStarts() map[string]devstate.Fields {
	starts := map[string]devstate.Fields{}
	for id, w := range ui.byID {
		if fields, ok := keptFields(w); ok {
			starts[id] = fields
		}
	}
	return starts
}

// keptFields is the value a control holds of its own, if it is one that does.
func keptFields(w *Widget) (devstate.Fields, bool) {
	if w == nil || w.Password {
		return devstate.Fields{}, false
	}
	switch w.Kind {
	case InputKind, TextareaKind:
		return devstate.Fields{Text: w.Text}, true
	case CheckboxKind, SwitchKind, ToggleKind, RadioKind, PaginationKind:
		return devstate.Fields{Checked: w.Checked}, true
	case SliderKind:
		return devstate.Fields{Number: w.Value}, true
	case SelectKind:
		return devstate.Fields{Choice: w.Choice}, true
	case TabsKind:
		if w.Tabs == nil {
			return devstate.Fields{}, false
		}
		return devstate.Fields{Choice: w.Tabs.Value}, true
	case CollapsibleKind:
		return devstate.Fields{Open: w.Open}, true
	case AccordionKind:
		// An accordion item is open when it is checked.
		return devstate.Fields{Open: w.Checked}, true
	}
	return devstate.Fields{}, false
}

// restoreFields gives a control back its value the way the person would have set
// it, so the app hears the control's own event: a search box filters again, a
// switch's handler runs, a tab's content shows.
func (ui *UI) restoreFields(w *Widget, fields devstate.Fields) {
	switch w.Kind {
	case InputKind, TextareaKind:
		w.Text = fields.Text
		ui.Dispatch(Event{Type: Change, ID: w.ID, Value: w.Text})
	case CheckboxKind, SwitchKind, ToggleKind:
		w.Checked = fields.Checked
		ui.Dispatch(Event{Type: Change, ID: w.ID, Value: w.Checked})
	case RadioKind, PaginationKind:
		// One of a group: choosing it unchecks the others.
		if fields.Checked && !w.Checked {
			ui.pick(w)
		}
	case SliderKind:
		w.Value = fields.Number
		ui.Dispatch(Event{Type: Change, ID: w.ID, Value: w.Value})
	case SelectKind:
		w.Choice = fields.Choice
		ui.Dispatch(Event{Type: Change, ID: w.ID, Value: w.Choice})
	case TabsKind:
		_ = ui.SetTabsValue(w.ID, fields.Choice)
	case CollapsibleKind:
		_ = ui.SetCollapsibleOpen(w.ID, fields.Open)
	case AccordionKind:
		if w.Checked != fields.Open {
			ui.expand(w)
		}
	}
}

// collectWidgets reads the window's widgets on the UI thread.
func (ui *UI) collectWidgets(kept *keptWindow) (devstate.Window, bool) {
	done := make(chan devstate.Window, 1)
	if !ui.Post(func() { done <- ui.widgetState(kept) }) {
		return devstate.Window{}, false
	}
	select {
	case state := <-done:
		return state, true
	case <-time.After(widgetWait):
		return devstate.Window{}, false
	}
}

// widgetState is what the user did to this UI's widgets, with what was handed over
// for widgets this build has not added yet. It runs on the UI thread.
func (ui *UI) widgetState(kept *keptWindow) devstate.Window {
	state := devstate.Window{Widgets: map[string]devstate.Widget{}}
	if focused := ui.Focused(); focused != "" {
		state.Focused = focused
	} else if kept.focus != "" {
		state.Focused = kept.focus
	}
	ids := make([]string, 0, len(ui.byID))
	for id := range ui.byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		w := ui.byID[id]
		var widget devstate.Widget
		if w.Kind == ScrollAreaKind && (w.ScrollX != 0 || w.ScrollY != 0) {
			widget.Scroll = &[2]float64{w.ScrollX, w.ScrollY}
		}
		if isTextEditor(w) && !w.Password {
			if anchor, caret, ok := ui.Selection(id); ok && (anchor != caret || caret != 0 || id == state.Focused) {
				widget.Selection = &[2]int{anchor, caret}
			}
		}
		if current, ok := keptFields(w); ok && !ui.boundControl(w) {
			if start, known := kept.starts[id]; known && current != start {
				widget.Value, widget.Start = &current, &start
			}
		}
		if widget.Scroll != nil || widget.Selection != nil || widget.Value != nil {
			state.Widgets[id] = widget
		}
	}
	// A widget the build before had and this one has not added yet keeps what it had.
	for id, widget := range kept.pending {
		if _, there := state.Widgets[id]; !there && ui.byID[id] == nil {
			state.Widgets[id] = widget
		}
	}
	return state
}

// restoreWidgets puts widgets back once the window has been laid out, which a scroll
// position needs. It runs on the UI thread, at each update until then. What is
// handed over for a widget not there yet waits for it to be added.
func (ui *UI) restoreWidgets(saved devstate.Window, kept *keptWindow, tries int) {
	ui.Post(func() {
		if !ui.laidOut() && tries < restoreTries {
			ui.restoreWidgets(saved, kept, tries+1)
			return
		}
		here := map[string]devstate.Widget{}
		for _, id := range sortedIDs(saved.Widgets) {
			if ui.byID[id] == nil {
				kept.pending[id] = saved.Widgets[id]
			} else {
				here[id] = saved.Widgets[id]
			}
		}
		ui.restoreAll(here, kept)
		if saved.Focused != "" {
			if ui.byID[saved.Focused] != nil {
				_ = ui.Focus(saved.Focused)
			} else {
				kept.focus = saved.Focused
			}
		}
	})
}

// restoreLate puts back a widget added after the window was made, once it has been
// laid out.
func (ui *UI) restoreLate(saved devstate.Window, kept *keptWindow, tries int) {
	ui.Post(func() {
		ready := true
		for id := range saved.Widgets {
			if w := ui.byID[id]; w != nil && w.Bounds.W == 0 && w.Bounds.H == 0 {
				ready = false
			}
		}
		if !ready && tries < restoreTries {
			ui.restoreLate(saved, kept, tries+1)
			return
		}
		ui.restoreAll(saved.Widgets, kept)
		if saved.Focused != "" && ui.byID[saved.Focused] != nil {
			_ = ui.Focus(saved.Focused)
		}
	})
}

// restoreAll puts back widgets' values first, then their carets and scroll
// positions: a tab, collapsible or accordion item has to be open, and laid out,
// before what is inside it can be scrolled.
func (ui *UI) restoreAll(widgets map[string]devstate.Widget, kept *keptWindow) {
	ids := sortedIDs(widgets)
	changed := false
	for _, id := range ids {
		widget, w := widgets[id], ui.byID[id]
		if w == nil || w.Password || widget.Value == nil || widget.Start == nil || ui.boundControl(w) {
			continue
		}
		if start, ok := kept.starts[id]; ok && start == *widget.Start {
			ui.restoreFields(w, *widget.Value)
			changed = true
		}
	}
	if changed && ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		_ = ui.Layout(ui.Viewport)
	}
	for _, id := range ids {
		widget, w := widgets[id], ui.byID[id]
		if w == nil || w.Password {
			continue
		}
		if widget.Selection != nil && isTextEditor(w) {
			_ = ui.SetSelection(id, widget.Selection[0], widget.Selection[1])
		}
		if widget.Scroll != nil && w.Kind == ScrollAreaKind {
			_ = ui.ScrollTo(id, widget.Scroll[0], widget.Scroll[1])
		}
	}
}

// boundControl reports a control whose value a binding sets: its own, or, for one
// choice of a radio group, pagination or accordion, its group's.
func (ui *UI) boundControl(w *Widget) bool {
	if len(ui.bound[w.ID]) > 0 {
		return true
	}
	switch w.Kind {
	case RadioKind, PaginationKind, AccordionKind:
		return w.Group != "" && len(ui.bound[w.Group]) > 0
	}
	return false
}

func sortedIDs(widgets map[string]devstate.Widget) []string {
	ids := make([]string, 0, len(widgets))
	for id := range widgets {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// laidOut reports whether the UI has been laid out at least once.
func (ui *UI) laidOut() bool {
	for _, w := range ui.byID {
		if w.Bounds.W > 0 || w.Bounds.H > 0 {
			return true
		}
	}
	return false
}
