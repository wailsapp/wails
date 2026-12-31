package constructor

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Every control in the Inspector has a name of its own: it is what a screen reader
// reads out, and what an agent finds the control by. Most fields are a label over a
// control, the label's ID being the control's with ":label" after it, and a slider
// beside a number shares the number's label. The toolkit cannot know that the two
// belong together, so nameInspectorControls says so as a page goes in.

// namedControls are the kinds a person can operate, and so must be able to name.
var namedControls = map[fluidui.Kind]bool{
	fluidui.ButtonKind: true, fluidui.CheckboxKind: true, fluidui.SwitchKind: true, fluidui.InputKind: true,
	fluidui.SliderKind: true, fluidui.ToggleKind: true, fluidui.RadioKind: true, fluidui.TextareaKind: true,
	fluidui.SelectKind: true, fluidui.DropdownKind: true, fluidui.ComboboxKind: true,
}

// valueControls show their value where other controls show their words, so what
// they say is never their name.
var valueControls = map[fluidui.Kind]bool{
	fluidui.InputKind: true, fluidui.TextareaKind: true, fluidui.SliderKind: true,
	fluidui.SelectKind: true, fluidui.DropdownKind: true, fluidui.ComboboxKind: true,
}

// nameInspectorControls names each control of an Inspector page that has no name of
// its own by the label shown for it, and an icon-only button by its tooltip, which is
// the words a person sees for it.
func nameInspectorControls(defs []*fluidui.Widget) {
	labels := map[string]string{}
	for _, w := range defs {
		if w.Kind == fluidui.TextKind && strings.HasSuffix(w.ID, ":label") && strings.TrimSpace(w.Text) != "" {
			labels[strings.TrimSuffix(w.ID, ":label")] = w.ID
		}
	}
	for _, w := range defs {
		if !namedControls[w.Kind] || hasOwnName(w) {
			continue
		}
		words := strings.TrimSpace(w.Text) != "" && !valueControls[w.Kind]
		if words {
			continue
		}
		if label, ok := labels[w.ID]; ok {
			labelledBy(w, label)
		} else if label, ok := labels[strings.TrimSuffix(w.ID, ":slider")]; ok && strings.HasSuffix(w.ID, ":slider") {
			labelledBy(w, label)
		} else if w.Tooltip != "" && !valueControls[w.Kind] {
			named(w, w.Tooltip)
		}
	}
}

// hasOwnName reports whether a control was given its name where it was built.
func hasOwnName(w *fluidui.Widget) bool {
	a := w.Accessibility
	return a != nil && (a.Label != nil || len(a.LabelledBy) > 0)
}

// labelledBy names a control by the words of another widget, its label.
func labelledBy(w *fluidui.Widget, label string) {
	a := fluidui.AccessibilityOptions{}
	if w.Accessibility != nil {
		a = *w.Accessibility
	}
	a.LabelledBy = []string{label}
	w.Accessibility = &a
}

// named gives a control a name of its own.
func named(w *fluidui.Widget, name string) {
	a := fluidui.AccessibilityOptions{}
	if w.Accessibility != nil {
		a = *w.Accessibility
	}
	a.Label = &name
	w.Accessibility = &a
}
