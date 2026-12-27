package viewdoc

import (
	"encoding/json"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A data form is a form whose fields edit a data-source's current record and whose
// submit saves it: notes.current.title, and notes.save. It is a plain form in the
// file, with plain fields, so that every part of it can be changed as any other. What
// the compiler adds is what a save that refuses a value needs: a place under each
// field for the reason, and with summary set, a line above the fields listing them.

// DataFormField reports whether a node edits a field of a data-source's record: a
// binding of its value, or a tick box's checked, to name.current.field, two-way.
func DataFormField(n *Node) bool {
	raw, ok := n.Extra["bindings"]
	if !ok {
		return false
	}
	var bindings map[string]struct {
		Source string `json:"source"`
		Mode   string `json:"mode"`
	}
	if json.Unmarshal(raw, &bindings) != nil {
		return false
	}
	for _, target := range []string{"value", "checked"} {
		binding, ok := bindings[target]
		if !ok || binding.Mode != "twoWay" {
			continue
		}
		if parts := strings.Split(binding.Source, "."); len(parts) == 3 && parts[1] == "current" && parts[0] != "" && parts[2] != "" {
			return true
		}
	}
	return false
}

// FormSummaryID is the ID of the line a form with summary set lists a refused
// save's reasons in, from the form's widget ID.
func FormSummaryID(form string) string { return form + "::summary" }

// formSummary adds a form's summary line, empty and hidden until a save is refused.
// It comes before the fields, where it is read first, and it is announced as it
// appears.
func (b *widgetCompiler) formSummary(n *Node) {
	id := FormSummaryID(WidgetID(n.ID))
	summary := fluidui.NewFieldError("").ID(id).Widget
	summary.Parent = WidgetID(n.ID)
	summary.Accessibility = &fluidui.AccessibilityOptions{Live: fluidui.AccessibilityLiveAssertive}
	b.add(summary)
}
