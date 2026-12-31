package constructor

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// inspectorNameProblems lists the controls on the Inspector's page that a screen
// reader or an agent cannot tell apart: a control a person can focus that has no
// name, a choice named only by its value, or two controls of one kind with one name.
func inspectorNameProblems(e *Editor) []string {
	under := map[string]bool{}
	shown := map[string]string{}
	for _, w := range e.UI.Inspect() {
		under[w.ID] = w.Parent == "editor:inspector" || w.Parent == inspectorHeadRoot || under[w.Parent]
		shown[w.ID] = strings.TrimSpace(w.Text)
	}
	var found []string
	named := map[string][]string{}
	for _, n := range e.UI.AccessibilityTree() {
		if !under[n.WidgetID] || n.Actions&fluidui.AccessibilityFocus == 0 {
			continue
		}
		name := strings.Join(strings.Fields(n.Name), " ")
		if name == "" {
			found = append(found, fmt.Sprintf("%s (%s) has no name", n.WidgetID, n.Role))
			continue
		}
		// A choice shows its value where a button shows its words: named by that, a
		// select reads as "Default" and no more.
		if n.Role == fluidui.AccessibilityComboBox && name == shown[n.WidgetID] {
			found = append(found, fmt.Sprintf("%s (%s) is named only by its value %q", n.WidgetID, n.Role, name))
		}
		// The same words on two kinds of control still tell them apart: a screen
		// reader says what each is, and an agent reads its role.
		key := name + " · " + string(n.Role)
		named[key] = append(named[key], n.WidgetID)
	}
	for name, ids := range named {
		if len(ids) > 1 {
			sort.Strings(ids)
			found = append(found, fmt.Sprintf("%q names %d controls: %s", name, len(ids), strings.Join(ids, ", ")))
		}
	}
	return found
}

// TestInspectorControlsHaveTheirOwnNames opens the Properties, Style and Motion pages
// of a component of every kind, at two widths of the panel, and requires every control
// there that takes focus to have a name that is not just its value, and no two controls
// of one kind to have the same one. A screen reader reads a control by its name, and an
// agent finds it by its name.
func TestInspectorControlsHaveTheirOwnNames(t *testing.T) {
	skipSlow(t)
	var nodes []*viewdoc.Node
	for _, spec := range viewdoc.Components() {
		if spec.RootOnly || len(spec.AllowedParents) > 0 {
			continue
		}
		nodes = append(nodes, &viewdoc.Node{ID: "probe-" + spec.Type, Type: spec.Type, Props: map[string]any{}})
	}
	e := editorWith(t, nodes...)
	problems := map[string][]string{}
	for _, window := range []float64{1100, 1700} {
		layoutEditor(t, e, fluidui.Rect{W: window, H: 900})
		for _, n := range nodes {
			e.selectNode(n.ID)
			for _, tab := range []string{"Properties", "Style", "Motion"} {
				e.inspectorTab, e.inspectorDirty = tab, true
				e.Tick()
				if err := e.UI.Layout(e.bounds); err != nil {
					t.Fatal(err)
				}
				for _, problem := range inspectorNameProblems(e) {
					problems[problem] = append(problems[problem], fmt.Sprintf("%s %s at %.0f", n.Type, tab, e.panelWidth("inspector")))
				}
			}
		}
	}
	var lines []string
	for problem, pages := range problems {
		lines = append(lines, fmt.Sprintf("%s (%d pages, first %s)", problem, len(pages), pages[0]))
	}
	sort.Strings(lines)
	if len(lines) > 0 {
		t.Fatalf("%d controls without a name of their own:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}
