package viewdoc

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A view's heading is a heading at its level, as the document check expects,
// so a screen reader's heading navigation finds it. Other text is not.
func TestHeadingsAreHeadingsToAScreenReader(t *testing.T) {
	window := &Window{ID: "main", Width: 480, Height: 360, Root: &Node{ID: "page", Type: "page", Children: []*Node{
		{ID: "title", Type: "heading", Props: map[string]any{"text": "Invoices", "level": 1}},
		{ID: "section", Type: "heading", Props: map[string]any{"text": "Overdue", "level": 3}},
		{ID: "unset", Type: "heading", Props: map[string]any{"text": "Notes"}},
		{ID: "body", Type: "text", Props: map[string]any{"text": "Three are late."}},
	}}}
	widgets, _, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	ui := fluidui.NewUI()
	for _, w := range widgets {
		if err := ui.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	nodes := map[string]fluidui.AccessibilityNode{}
	for _, n := range ui.AccessibilityTree() {
		nodes[n.WidgetID] = n
	}
	for id, want := range map[string]struct {
		role  fluidui.AccessibilityRole
		name  string
		level int
	}{
		"title": {fluidui.AccessibilityHeading, "Invoices", 1}, "section": {fluidui.AccessibilityHeading, "Overdue", 3},
		"unset": {fluidui.AccessibilityHeading, "Notes", 2},
	} {
		if n := nodes[WidgetID(id)]; n.Role != want.role || n.Name != want.name || n.Level != want.level {
			t.Fatalf("%s: %+v", id, n)
		}
	}
	if n := nodes[WidgetID("body")]; n.Role == fluidui.AccessibilityHeading {
		t.Fatalf("body text is a heading: %+v", n)
	}
}

// A menu bar's title is a menu bar item now, not a button, and the compiled
// window's check still finds one with no name.
func TestAnUnnamedMenuBarTitleIsReported(t *testing.T) {
	project := accessProject(heading(), node("bar", "menubar", map[string]any{"items": []any{"File: Open, Save", ": Copy"}}))
	p := onlyProblem(t, CheckDesign(project, DesignOptions{Views: true}), "bar", CodeExposedName)
	if !strings.Contains(p.Message, "a menu with no name") {
		t.Fatalf("message %q", p.Message)
	}
}
