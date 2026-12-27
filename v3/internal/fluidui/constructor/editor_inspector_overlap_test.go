package constructor

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// inspectorControls are the kinds a pointer can operate.
var inspectorControls = map[fluidui.Kind]bool{
	fluidui.ButtonKind: true, fluidui.CheckboxKind: true, fluidui.SwitchKind: true, fluidui.InputKind: true,
	fluidui.SliderKind: true, fluidui.ToggleKind: true, fluidui.RadioKind: true, fluidui.TextareaKind: true,
	fluidui.SelectKind: true, fluidui.DropdownKind: true, fluidui.ComboboxKind: true,
	fluidui.TabKind: true,
}

func boxesMeet(a, b fluidui.Rect) bool {
	const slack = .5 // a shared edge is not a meeting
	return a.X+slack < b.X+b.W && b.X+slack < a.X+a.W && a.Y+slack < b.Y+b.H && b.Y+slack < a.Y+a.H
}

// inspectorOverlaps lists the controls on the Inspector's page that share space with
// another control, or with words, which they would hide and take the pointer from.
func inspectorOverlaps(e *Editor) []string {
	var controls, words []fluidui.WidgetInfo
	under := map[string]bool{}
	for _, w := range e.UI.Inspect() {
		under[w.ID] = w.Parent == "editor:inspector" || w.Parent == inspectorHeadRoot || under[w.Parent]
		if !under[w.ID] || w.Hidden || w.Bounds.W <= 0 || w.Bounds.H <= 0 {
			continue
		}
		switch {
		case inspectorControls[w.Kind]:
			controls = append(controls, w)
		case w.Kind == fluidui.TextKind:
			words = append(words, w)
		}
	}
	var found []string
	for i, a := range controls {
		for _, b := range controls[i+1:] {
			if boxesMeet(a.Bounds, b.Bounds) && b.Parent != a.ID && a.Parent != b.ID {
				found = append(found, fmt.Sprintf("%s %v meets %s %v", a.ID, a.Bounds, b.ID, b.Bounds))
			}
		}
		for _, b := range words {
			if boxesMeet(a.Bounds, b.Bounds) && b.Parent != a.ID {
				found = append(found, fmt.Sprintf("%s %v runs under %s %v", b.ID, b.Bounds, a.ID, a.Bounds))
			}
		}
	}
	return found
}

// TestInspectorControlsNeverOverlap opens the Properties, Style and Motion pages of a
// component of every kind, at two widths of the panel, and requires that no two controls
// share any space, and that no words run under one.
func TestInspectorControlsNeverOverlap(t *testing.T) {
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
				for _, overlap := range inspectorOverlaps(e) {
					problems[overlap] = append(problems[overlap], fmt.Sprintf("%s %s at %.0f", n.Type, tab, e.panelWidth("inspector")))
				}
			}
		}
	}
	var lines []string
	for overlap, pages := range problems {
		lines = append(lines, fmt.Sprintf("%s (%d pages, first %s)", overlap, len(pages), pages[0]))
	}
	sort.Strings(lines)
	if len(lines) > 0 {
		t.Fatalf("%d overlaps:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}
