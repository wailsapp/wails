package viewdoc

import (
	"path"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// conditionProperties gives every component but a window's root its visibleWhen and
// enabledWhen. A data-source and a toaster show nothing of their own to hide.
func conditionProperties(components []ComponentSpec) []ComponentSpec {
	for i := range components {
		if components[i].RootOnly || components[i].Type == "data-source" || components[i].Type == "toaster" {
			continue
		}
		components[i].Props = append(components[i].Props,
			PropertySpec{Key: PropVisibleWhen, Label: "Visible when", Type: "json", Group: "Behaviour", Default: nil,
				Help: `Show this only while a condition holds, worked out again as rows and values change: {"source": "tasks", "count": "== 0"} for when a data-source has no rows, {"node": "search", "value": "!= ''"} for another component's value, {"node": "agree", "checked": true} for a ticked box, or {"window": "settings", "open": true}. A count can filter with filterBy, filterOp and filterValue, or where. The canvas dims it while the condition does not hold.`},
			PropertySpec{Key: PropEnabledWhen, Label: "Enabled when", Type: "json", Group: "Behaviour", Default: nil,
				Help: `Let this be used only while a condition holds, in the same form as Visible when: {"node": "agree", "checked": true}.`},
		)
	}
	return components
}

// conditionProblem says what is wrong with a visibleWhen or enabledWhen, and whether
// key is one.
func conditionProblem(key string, value any) (string, bool) {
	if key != PropVisibleWhen && key != PropEnabledWhen {
		return "", false
	}
	if _, _, err := ParseCondition(value); err != nil {
		return err.Error(), true
	}
	return "", true
}

// conditionIssues are what is wrong with a window's conditions that only the window
// shows: one on its root, or one that reads the component itself.
func conditionIssues(window *Window) []Issue {
	if window == nil || window.Root == nil {
		return nil
	}
	// A component the window does not have is the conditions check's, which offers
	// the one it most likely meant: conditions_check.go.
	var issues []Issue
	window.Root.Walk(func(n *Node) bool {
		for _, key := range []string{PropVisibleWhen, PropEnabledWhen} {
			c, set, err := ParseCondition(n.Props[key])
			switch {
			case !set, err != nil: // validation reports one that does not read
			case n == window.Root:
				issues = append(issues, Issue{NodeID: n.ID, Property: key, Message: key + ": the window's root is always shown"})
			case c.Node == n.ID:
				issues = append(issues, Issue{NodeID: n.ID, Property: key, Message: key + ": a component's condition cannot read the component itself"})
			}
		}
		return true
	})
	return issues
}

// applyConditions sets what a window's conditions give on the widgets just built,
// from the rows and values they were built with: hidden or disabled in Preview and an
// application, and on the canvas a component whose visibleWhen does not hold is dimmed
// instead, with a note of why. ConditionRuntime takes over from there.
func (b *widgetCompiler) applyConditions(window *Window) {
	b.issues = append(b.issues, conditionIssues(window)...)
	b.issues = append(b.issues, rememberIssues(window)...) // remembered.go
	states := EvaluateConditions(window, b.widgets, b.options)
	if len(states) == 0 {
		return
	}
	byID := make(map[string]*fluidui.Widget, len(b.widgets))
	ids := make([]string, len(b.widgets))
	for i, w := range b.widgets {
		byID[w.ID], ids[i] = w, w.ID
	}
	lookup := func(id string) *fluidui.Widget { return byID[id] }
	for _, state := range states {
		if state.Holds {
			continue
		}
		id := WidgetID(state.Node)
		w := byID[id]
		if w == nil {
			continue
		}
		if state.Property == PropEnabledWhen {
			if b.design {
				continue // the canvas's controls are inert anyway
			}
			// The root, which disables every part inside it, and the parts outside it,
			// which ConditionRuntime enables again: a part inside disabled in its own
			// right stays so.
			w.Disabled = true
			for _, part := range detachedParts(id, ids, lookup) {
				byID[part].Disabled = true
			}
			continue
		}
		if b.design {
			opacity := .35
			w.Opacity = &opacity
			if w.Tooltip == "" {
				w.Tooltip = state.Badge()
			}
			continue
		}
		w.Hidden = true
	}
}

// detachedParts are the parts named after the component whose root is id that sit
// outside it, such as a tab's button in its strip: disabling the root does not disable
// them, so an enabledWhen disables and enables them with it.
func detachedParts(id string, ids []string, lookup func(string) *fluidui.Widget) []string {
	var parts []string
	for _, part := range ids {
		if !strings.HasPrefix(part, id+"::") {
			continue
		}
		inside := false
		for w, depth := lookup(part), 0; w != nil && !inside && depth <= len(ids); w, depth = lookup(w.Parent), depth+1 {
			inside = w.Parent == id
		}
		if !inside {
			parts = append(parts, part)
		}
	}
	return parts
}

// EvaluateConditions works out a window's conditions over the widgets built from it
// with options, as the canvas and the first frame of Preview and an application show
// them: rows from options.BoundRows, values from the widgets as built.
func EvaluateConditions(window *Window, widgets []*fluidui.Widget, options RenderOptions) []ConditionState {
	items := NodeConditions(window)
	if len(items) == 0 {
		return nil
	}
	byID := make(map[string]*fluidui.Widget, len(widgets))
	for _, w := range widgets {
		byID[w.ID] = w
	}
	states := make([]ConditionState, 0, len(items))
	for _, item := range items {
		c := item.Condition
		count := 0
		if c.Kind == ConditionRowCount {
			count = c.CountRows(mapRows(options.BoundRows[ConditionRows(c.Source)]), options.Expressions)
		}
		value := builtConditionValue(byID, widgets, c.Node)
		open := c.Window == conditionSelf(window, options.View)
		states = append(states, ConditionState{Node: item.Node.ID, Property: item.Property, Condition: c, Holds: c.Holds(count, value, open)})
	}
	return states
}

// builtConditionValue reads a component's value from widgets not yet in a UI.
func builtConditionValue(byID map[string]*fluidui.Widget, widgets []*fluidui.Widget, node string) ControlValue {
	if node == "" {
		return ControlValue{}
	}
	root := WidgetID(node)
	w := byID[root+"::control"]
	if w == nil {
		if w = byID[root]; w == nil {
			return ControlValue{}
		}
	}
	if w.Kind == fluidui.FlexKind {
		var chosen []string
		for _, member := range widgets {
			if (member.Group == w.ID || member.Group == root) && member.Checked && member.Choice != "" {
				chosen = append(chosen, member.Choice)
			}
		}
		value := strings.Join(chosen, ",")
		return ControlValue{Text: value, Checked: value != ""}
	}
	return widgetConditionValue(nil, root, w)
}

// conditionSelf is the name a window condition gives the window being built: its
// view's name, or the window's ID where it has no view of its own.
func conditionSelf(window *Window, view string) string {
	if view != "" {
		return view
	}
	return window.ID
}

// ViewOfFile is the name a view goes by in open: actions and window conditions:
// settings for views/settings.view.json.
func ViewOfFile(file string) string {
	return strings.TrimSuffix(path.Base(strings.ReplaceAll(file, "\\", "/")), ViewFileSuffix)
}
