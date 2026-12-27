package viewdoc

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// ConditionRuntime keeps a view's widgets in step with their visibleWhen and
// enabledWhen. Preview and a running application each hold one over the same widgets
// BuildWidgetsWithOptions makes. It reads component values from the live widgets on
// every Tick, row counts from the rows given to SetRows, and window state from
// WindowOpen, and changes a widget only when its condition's result changes. It
// shows and hides through the toolkit's own visible and enabled bindings, so motion,
// tabs and labelled fields go with them. Use it on the UI thread.
type ConditionRuntime struct {
	ui *fluidui.UI
	// Eval works out a count condition's where. Without it every row passes.
	Eval Expressions
	// WindowOpen reports whether a view's window is open, by the view's name. When
	// nil only this view's own window is: see SetView.
	WindowOpen func(view string) bool
	// Trace, when set, hears each change: the node, what became of it and why.
	Trace func(node, result, why string)

	self  string
	items []conditionItem
	rows  map[string]RowReader
	// counted is false while rows have changed since the counts were made.
	counted bool
}

type conditionItem struct {
	NodeCondition
	count  int
	status int8 // 0 not applied yet, 1 holds, -1 does not
	shown  *fluidui.Property[bool]
	unbind func()
	// detached are an enabledWhen's parts outside its component's root, once found:
	// see detachedParts.
	detached []string
	found    bool
}

// NewConditionRuntime returns the runtime for a window's conditions, whose widgets are
// in ui. It applies nothing until Tick.
func NewConditionRuntime(ui *fluidui.UI, window *Window, eval Expressions) *ConditionRuntime {
	r := &ConditionRuntime{ui: ui, Eval: eval, rows: map[string]RowReader{}}
	if window != nil {
		r.self = window.ID
	}
	for _, item := range NodeConditions(window) {
		if item.Node.Hidden {
			continue // hidden whatever its condition says
		}
		r.items = append(r.items, conditionItem{NodeCondition: item})
	}
	return r
}

// SetView names the view the runtime's window shows, settings for
// settings.view.json, as a window condition names it. Until it is set the window goes
// by its ID.
func (r *ConditionRuntime) SetView(name string) {
	if r != nil && name != "" {
		r.self = name
	}
}

// Len is how many conditions the runtime keeps.
func (r *ConditionRuntime) Len() int {
	if r == nil {
		return 0
	}
	return len(r.items)
}

// Sources are the names rows are bound by that the conditions count: tasks.rows.
func (r *ConditionRuntime) Sources() []string {
	var names []string
	for _, item := range r.items {
		if item.Condition.Kind == ConditionRowCount {
			if name := ConditionRows(item.Condition.Source); !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

// SetRows gives the runtime the rows bound by name, tasks.rows, after they change.
// The next Tick counts them.
func (r *ConditionRuntime) SetRows(name string, rows RowReader) {
	if r == nil {
		return
	}
	r.rows[name] = rows
	r.counted = false
}

// SetBoundRows gives the runtime the rows it counts as RenderOptions.BoundRows holds
// them: the samples Preview shows.
func (r *ConditionRuntime) SetBoundRows(rows map[string][]map[string]string) {
	for _, name := range r.Sources() {
		r.SetRows(name, mapRows(rows[name]))
	}
}

// Tick works out every condition and applies those whose result changed, reporting
// whether any did.
func (r *ConditionRuntime) Tick() bool {
	if r == nil || r.ui == nil {
		return false
	}
	if !r.counted {
		r.counted = true
		for i := range r.items {
			if c := r.items[i].Condition; c.Kind == ConditionRowCount {
				r.items[i].count = c.CountRows(r.rows[ConditionRows(c.Source)], r.Eval)
			}
		}
	}
	changed := false
	for i := range r.items {
		item := &r.items[i]
		holds := item.Condition.Holds(item.count, ReadConditionValue(r.ui, item.Condition.Node), r.open(item.Condition.Window))
		status := int8(-1)
		if holds {
			status = 1
		}
		if status == item.status {
			continue
		}
		item.status = status
		if r.apply(item, holds) {
			changed = true
		} else {
			item.status = 0 // its widget is not there yet: try again next time
		}
	}
	return changed
}

func (r *ConditionRuntime) open(view string) bool {
	if r.WindowOpen != nil {
		return r.WindowOpen(view)
	}
	return view == r.self
}

// apply shows, hides, enables or disables a component as its condition says.
func (r *ConditionRuntime) apply(item *conditionItem, holds bool) bool {
	if item.shown != nil {
		item.shown.Set(holds)
	} else {
		id, target := WidgetID(item.Node.ID), "visible"
		if item.Property == PropEnabledWhen {
			target = "enabled"
			if _, ok := r.ui.Lookup(id + "::control"); ok {
				id += "::control"
			}
		}
		if _, ok := r.ui.Lookup(id); !ok {
			return false
		}
		shown := fluidui.NewProperty(holds)
		unbind, err := fluidui.Bind[bool](r.ui, id, shown, fluidui.Target[bool]{Name: target, Node: item.Node.ID, OneWay: true})
		if err != nil {
			return false
		}
		item.shown, item.unbind = shown, unbind
	}
	if item.Property == PropEnabledWhen {
		// The build disabled the component's root and its parts outside it. The
		// toolkit's enabled is its control's, or the triggers of tabs and an accordion,
		// so those go with it.
		root := WidgetID(item.Node.ID)
		if !item.found {
			item.found = true
			var ids []string
			for _, info := range r.ui.Inspect() {
				ids = append(ids, info.ID)
			}
			item.detached = detachedParts(root, ids, func(id string) *fluidui.Widget { w, _ := r.ui.Lookup(id); return w })
		}
		for _, id := range append([]string{root}, item.detached...) {
			if w, ok := r.ui.Lookup(id); ok {
				w.Disabled = !holds
			}
		}
	}
	if r.Trace != nil {
		r.Trace(item.Node.ID, conditionResult(item.Property == PropEnabledWhen, holds), item.Property+" "+item.Condition.Describe())
	}
	return true
}

// Close lets go of the widgets.
func (r *ConditionRuntime) Close() {
	if r == nil {
		return
	}
	for i := range r.items {
		if r.items[i].unbind != nil {
			r.items[i].unbind()
			r.items[i].unbind, r.items[i].shown = nil, nil
		}
	}
}

// States are the conditions and what each gives now, after the last Tick.
func (r *ConditionRuntime) States() []ConditionState {
	if r == nil {
		return nil
	}
	states := make([]ConditionState, 0, len(r.items))
	for _, item := range r.items {
		states = append(states, ConditionState{Node: item.Node.ID, Property: item.Property, Condition: item.Condition, Holds: item.status >= 0})
	}
	return states
}

func conditionResult(enabled, holds bool) string {
	switch {
	case enabled && holds:
		return "enabled"
	case enabled:
		return "disabled"
	case holds:
		return "shown"
	}
	return "hidden"
}

// ConditionState is one component's condition and what it gives now.
type ConditionState struct {
	Node      string
	Property  string // visibleWhen or enabledWhen
	Condition Condition
	Holds     bool
}

// Badge is the canvas's note for a condition that does not hold.
func (s ConditionState) Badge() string {
	return ConditionBadge(s.Condition, s.Property == PropEnabledWhen)
}

// ReadConditionValue reads a component's value as a value or checked condition does:
// the ticked state of a checkbox, switch or toggle, a slider's number, a select's or a
// group's choice, and otherwise its text. checked is also true of a value that is not
// empty.
func ReadConditionValue(ui *fluidui.UI, node string) ControlValue {
	if ui == nil || node == "" {
		return ControlValue{}
	}
	root := WidgetID(node)
	w, ok := ui.Lookup(root + "::control")
	if !ok {
		if w, ok = ui.Lookup(root); !ok {
			return ControlValue{}
		}
	}
	return widgetConditionValue(ui, root, w)
}

func widgetConditionValue(ui *fluidui.UI, root string, w *fluidui.Widget) ControlValue {
	switch w.Kind {
	case fluidui.CheckboxKind, fluidui.SwitchKind, fluidui.ToggleKind:
		text := "false"
		if w.Checked {
			text = "true"
		}
		return ControlValue{Text: text, Checked: w.Checked}
	case fluidui.SliderKind, fluidui.ProgressKind:
		return ControlValue{Text: strconv.FormatFloat(w.Value, 'f', -1, 64), Number: w.Value, Numeric: true, Checked: w.Value != 0}
	case fluidui.SelectKind, fluidui.ComboboxKind:
		choice := w.Choice
		if ui != nil {
			if value, ok := ui.SelectValue(w.ID); ok {
				choice = value
			}
		}
		return ControlValue{Text: choice, Checked: strings.TrimSpace(choice) != ""}
	case fluidui.FlexKind, fluidui.TabsKind:
		if ui == nil {
			break
		}
		// A group's choices are its own, or its control's when it has a label.
		for _, group := range []string{w.ID, root} {
			if values := ui.ToggleValues(group); len(values) > 0 {
				value := strings.Join(values, ",")
				return ControlValue{Text: value, Checked: true}
			}
			if value, ok := ui.GroupValue(group); ok {
				return ControlValue{Text: value, Checked: value != ""}
			}
		}
		return ControlValue{}
	}
	return ControlValue{Text: w.Text, Checked: strings.TrimSpace(w.Text) != ""}
}
