package viewdoc

import (
	"encoding/json"
	"go/format"
	"strings"
	"testing"
)

const tabsToolbarView = `{"id": "page", "type": "page", "children": [
  {"id": "debugger", "type": "tabs", "props": {"active": 1}, "children": [
    {"id": "tools", "type": "toolbar", "children": [
      {"id": "resume", "type": "iconbutton", "props": {"icon": "play", "title": "Resume"}},
      {"id": "stop", "type": "iconbutton", "props": {"icon": "square", "title": "Stop"}}
    ]},
    {"id": "threads", "type": "tab", "props": {"label": "Threads"}, "children": [{"id": "a", "type": "text", "props": {"text": "Frames"}}]},
    {"id": "console", "type": "tab", "props": {"label": "Console"}, "children": [{"id": "b", "type": "text", "props": {"text": "Output"}}]}
  ]}
]}`

func TestTabsCarryAToolbarInTheirStrip(t *testing.T) {
	if !CanContain("tabs", "toolbar") || !CanContain("tabs", "tab") || CanContain("tabs", "button") {
		t.Fatal("tabs take tabs and a toolbar, and nothing else")
	}
	var root Node
	if err := json.Unmarshal([]byte(tabsToolbarView), &root); err != nil {
		t.Fatal(err)
	}
	tabs := root.Children[0]
	if panes := Panes(tabs); len(panes) != 2 || panes[0].ID != "threads" {
		t.Fatalf("panes %v", panes)
	}
	// active counts tabs: the toolbar before them is not one.
	if active := ActivePane(tabs, NodeProps(tabs), nil); Panes(tabs)[active].ID != "console" {
		t.Fatalf("active is %s", Panes(tabs)[active].ID)
	}
	widgets, issues, err := BuildWidgets(&Window{Root: &root, Width: 640, Height: 400}, "", false)
	if err != nil {
		t.Fatal(err)
	}
	parent := map[string]string{}
	for _, w := range widgets {
		parent[w.ID] = w.Parent
	}
	strip := WidgetID("debugger") + "::tabs"
	if parent[WidgetID("tools")] != strip {
		t.Fatalf("the toolbar is in %q, not the strip %q; issues %v", parent[WidgetID("tools")], strip, issues)
	}
	if _, ok := parent[WidgetID("tools")+"::tab"]; ok {
		t.Fatal("the toolbar became a tab")
	}
	for _, id := range []string{"threads", "console"} {
		if parent[WidgetID(id)+"::tab"] != strip {
			t.Fatalf("tab %s has no button in the strip", id)
		}
	}

	code, _, err := Eject(&Window{Root: &root}, "debug.view.json", "views", "Debug", ejectFixture())
	if err != nil {
		t.Fatal(err)
	}
	if code, err = format.Source(code); err != nil {
		t.Fatal(err)
	}
	text := string(code)
	if !strings.Contains(text, "TabsToolbar(") || strings.Contains(text, `Tab("tools"`) {
		t.Fatalf("the Go does not put the toolbar in the strip:\n%s", text)
	}
}
