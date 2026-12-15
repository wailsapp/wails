package fluidui

import (
	"fmt"
	"reflect"
	"strings"
)

// ComponentStateProvider transfers state owned by a compound or custom control.
// Capture must return an independent value snapshot, without changing the source
// or retaining UI/renderer resources. Restore must copy mutable data, update only
// the destination component, and emit no application action callbacks. It may
// reject incompatible state. Both methods run on the UI goroutine.
//
// Set Widget.StateProvider for a controller. CustomElement implementations may
// implement this interface directly. A recreation factory still supplies the
// component's configuration, callbacks and application-owned services.
type ComponentStateProvider interface {
	CaptureComponentState() (any, error)
	RestoreComponentState(any) error
}

// ComponentState is an independent snapshot of a retained component subtree.
// It preserves values, selection, scroll and component-owned state, not transient
// gestures, popup ownership, focus, animation clocks or native/GPU resources.
// It can be restored repeatedly into equivalent trees with stable widget IDs.
type ComponentState struct {
	root    string
	widgets []componentWidgetState
}

type componentWidgetState struct {
	id            string
	kind          Kind
	apply         func(*UI, *Widget) error
	providerType  reflect.Type
	providerState any
}

func componentStateProvider(w *Widget) ComponentStateProvider {
	if w.StateProvider != nil {
		return w.StateProvider
	}
	if w.custom != nil {
		provider, _ := w.custom.element.(ComponentStateProvider)
		return provider
	}
	return nil
}

// CaptureComponentState captures root and its descendants, including inactive
// tabs and closed content. Capturing does not cancel input or emit action events.
func (ui *UI) CaptureComponentState(root string) (ComponentState, error) {
	if ui.byID[root] == nil {
		return ComponentState{}, fmt.Errorf("unknown component %q", root)
	}
	state := ComponentState{root: root}
	for _, w := range ui.widgets {
		if !ui.descendant(w, root) {
			continue
		}
		item := componentWidgetState{id: w.ID, kind: w.Kind, apply: captureWidgetState(w)}
		if provider := componentStateProvider(w); provider != nil {
			var err error
			item.providerType = reflect.TypeOf(provider)
			item.providerState, err = provider.CaptureComponentState()
			if err != nil {
				return ComponentState{}, fmt.Errorf("capture component %q: %w", w.ID, err)
			}
		}
		state.widgets = append(state.widgets, item)
	}
	return state, nil
}

// RestoreComponentState restores into a newly mounted equivalent subtree.
// The root may be renamed; IDs prefixed with root+"::" are remapped with it.
// Other descendant IDs must remain stable. Missing widgets, changed kinds and
// incompatible state providers are errors, never silent state loss.
//
// Restore does not change focus or call application action handlers. A provider
// error can leave this destination partly initialized; callers must discard it.
// Native docking does so transactionally and leaves the source untouched.
func (ui *UI) RestoreComponentState(root string, state ComponentState) error {
	if state.root == "" || len(state.widgets) == 0 || ui.byID[root] == nil {
		return fmt.Errorf("invalid component snapshot or destination %q", root)
	}
	for _, item := range state.widgets {
		id := componentStateID(item.id, state.root, root)
		w := ui.byID[id]
		if w == nil || !ui.descendant(w, root) || w.Kind != item.kind {
			return fmt.Errorf("component state does not match widget %q", id)
		}
		if item.providerType != nil {
			provider := componentStateProvider(w)
			if reflect.TypeOf(provider) != item.providerType {
				return fmt.Errorf("component %q has a different state provider", id)
			}
			if err := provider.RestoreComponentState(item.providerState); err != nil {
				return fmt.Errorf("restore component %q: %w", id, err)
			}
			if ui.byID[id] != w {
				return fmt.Errorf("component %q replaced itself while restoring", id)
			}
		}
		if err := item.apply(ui, w); err != nil {
			return fmt.Errorf("restore widget %q: %w", id, err)
		}
	}
	return nil
}

func componentStateID(id, from, to string) string {
	if id == from {
		return to
	}
	if strings.HasPrefix(id, from+"::") {
		return to + strings.TrimPrefix(id, from)
	}
	return id
}

func captureWidgetState(w *Widget) func(*UI, *Widget) error {
	text, choice := w.Text, w.Choice
	checked, mixed, value := w.Checked, w.Indeterminate, w.Value
	hidden, disabled, invalid := w.Hidden, w.Disabled, w.Invalid
	scrollX, scrollY, open := w.ScrollX, w.ScrollY, w.Open
	checks := captureMenuChecks(w.Options)
	var editor *textEditorState
	if isTextEditor(w) {
		state := captureTextEditorState(w)
		editor = &state
	}
	control := captureControlState(w)
	return func(ui *UI, target *Widget) error {
		target.Text, target.Choice = text, choice
		target.Checked, target.Indeterminate, target.Value = checked, mixed, value
		target.Hidden, target.Disabled, target.Invalid = hidden, disabled, invalid
		target.ScrollX, target.ScrollY = scrollX, scrollY
		target.scrollMotion = nil
		restoreMenuChecks(target.Options, checks)
		// Popup/drag lifetimes belong to the new window. Disclosures are values.
		if target.Kind == CollapsibleKind || target.Kind == AccordionKind {
			target.Open = open
		}
		if editor != nil {
			ui.restoreTextEditorState(target, *editor)
		}
		return control(target)
	}
}

func captureMenuChecks(options []SelectOption) map[string]bool {
	checks := make(map[string]bool)
	var visit func([]SelectOption)
	visit = func(items []SelectOption) {
		for _, item := range items {
			checks[item.Value] = item.Checked
			visit(item.Children)
		}
	}
	visit(options)
	return checks
}

func restoreMenuChecks(options []SelectOption, checks map[string]bool) {
	for i := range options {
		if checked, ok := checks[options[i].Value]; ok {
			options[i].Checked = checked
		}
		restoreMenuChecks(options[i].Children, checks)
	}
}
