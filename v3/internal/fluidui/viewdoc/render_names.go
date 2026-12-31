package viewdoc

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// nameControls gives assistive technology the names a person sees. A field is drawn
// as its control with its label beside it, as two widgets, and a screen reader is
// told the label is the control's name. An icon button shows only its icon, and its
// title, which the tooltip shows, is its name. A control already named keeps its name.
func nameControls(widgets []*fluidui.Widget) {
	byID := make(map[string]*fluidui.Widget, len(widgets))
	for _, w := range widgets {
		byID[w.ID] = w
	}
	for _, w := range widgets {
		if named(w) {
			continue
		}
		if outer, ok := strings.CutSuffix(w.ID, "::control"); ok {
			if label := byID[outer+"::label"]; label != nil && strings.TrimSpace(label.Text) != "" {
				accessibility(w).LabelledBy = []string{label.ID}
			}
			continue
		}
		if w.Kind == fluidui.ButtonKind && strings.TrimSpace(w.Text) == "" && strings.TrimSpace(w.Tooltip) != "" {
			name := w.Tooltip
			accessibility(w).Label = &name
		}
	}
}

func named(w *fluidui.Widget) bool {
	a := w.Accessibility
	return a != nil && (a.Label != nil || len(a.LabelledBy) > 0)
}

func accessibility(w *fluidui.Widget) *fluidui.AccessibilityOptions {
	if w.Accessibility == nil {
		w.Accessibility = &fluidui.AccessibilityOptions{}
	}
	return w.Accessibility
}
