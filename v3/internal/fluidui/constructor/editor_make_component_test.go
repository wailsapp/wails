package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

func wired(events, bindings string) map[string]json.RawMessage {
	extra := map[string]json.RawMessage{}
	if events != "" {
		extra["events"] = json.RawMessage(events)
	}
	if bindings != "" {
		extra["bindings"] = json.RawMessage(bindings)
	}
	return extra
}

func actionRow() *viewdoc.Node {
	return &viewdoc.Node{ID: "row_2", Type: "row", Children: []*viewdoc.Node{
		{ID: "button_1", Type: "button", Props: map[string]any{"label": "New note"}, Extra: wired(`{"click":"home.add"}`, "")},
		{ID: "button_2", Type: "button", Props: map[string]any{"label": "Delete"}, Extra: wired(`{"click":"home.remove"}`, `{"enabled":{"source":"home.selected","mode":"oneWay"}}`)},
	}}
}

func TestAControlBecomesAComponent(t *testing.T) {
	node := &viewdoc.Node{ID: "tile", Type: "row", Children: []*viewdoc.Node{
		{ID: "caption", Type: "text", Props: map[string]any{"text": "Total", "muted": true}},
		{ID: "value", Type: "text", Props: map[string]any{"text": "0"}, Extra: wired("", `{"text":{"source":"a.total","mode":"oneWay"}}`)},
	}}
	component, use, err := componentFrom(node)
	if err != nil {
		t.Fatal(err)
	}
	if len(component.Props) != 2 || component.Props[0].Name != "total" || component.Props[0].Default != "Total" {
		t.Fatalf("props %+v", component.Props)
	}
	if got := component.Root.Children[0].Props["text"]; got != "{total}" {
		t.Fatalf("text %v", got)
	}
	if got := component.Root.Children[1].Props["text"]; got != "{total-2}" || component.Props[1].Default != "0" {
		t.Fatalf("bound text %v, %+v", got, component.Props[1])
	}
	if strings.Contains(string(use.Extra["bindings"]), "value") || !strings.Contains(string(use.Extra["bindings"]), "a.total") {
		t.Fatalf("use %s", use.Extra["bindings"])
	}
	if component.Root.Children[1].Extra["bindings"] != nil {
		t.Fatal("the component kept the binding its use now supplies")
	}
}

func TestNamesComeFromWhatTheControlSays(t *testing.T) {
	for _, test := range []struct{ text, role, want string }{
		{"New note", "label", "new-note"},
		{"Delete", "label", "delete"},
		{"Save & close", "label", "save-close"},
		{"Press the button to hear from Go.", "text", "text"},
		{"2 items", "label", "label"},
		{"Löschen", "label", "label"},
		{"", "label", "label"},
	} {
		if got := nameFrom(test.text, test.role); got != test.want {
			t.Errorf("%q: %q, want %q", test.text, got, test.want)
		}
	}
}

// The use of the component is what runs: expanded, it must be wired as the control was.
func TestAComponentKeepsWhatItsControlWasWiredTo(t *testing.T) {
	component, use, err := componentFrom(actionRow())
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(component)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := viewdoc.ParseProjectComponent("note-actions", data)
	if err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	if !slices.Equal(parsed.Events, []string{"add", "remove"}) {
		t.Fatalf("events %v", parsed.Events)
	}
	for _, p := range parsed.Props {
		if strings.Contains(p.Name, "button") {
			t.Fatalf("a name a person did not choose: %q", p.Name)
		}
	}
	use.ID, use.Type = "row_2", "note-actions"
	expanded, err := viewdoc.ProjectComponents{"note-actions": parsed}.Expand(use)
	if err != nil {
		t.Fatal(err)
	}
	add, remove := expanded.Children[0], expanded.Children[1]
	if add.Props["label"] != "New note" || remove.Props["label"] != "Delete" {
		t.Fatalf("labels %v %v", add.Props, remove.Props)
	}
	if got, _ := add.Events(); got["click"] != "home.add" {
		t.Fatalf("New note: %v", got)
	}
	if got, _ := remove.Events(); got["click"] != "home.remove" {
		t.Fatalf("Delete: %v", got)
	}
	bindings, err := remove.Bindings()
	if err != nil || bindings["enabled"].Source != "home.selected" {
		t.Fatalf("bindings %v %v", bindings, err)
	}
}

func TestSameActionTwiceIsOneEvent(t *testing.T) {
	node := &viewdoc.Node{ID: "r", Type: "row", Children: []*viewdoc.Node{
		{ID: "a", Type: "button", Props: map[string]any{"label": "Go"}, Extra: wired(`{"click":"home.go"}`, "")},
		{ID: "b", Type: "button", Props: map[string]any{"label": "Go"}, Extra: wired(`{"click":"home.go"}`, "")},
		{ID: "c", Type: "button", Props: map[string]any{"label": "Go"}, Extra: wired(`{"click":"other.go"}`, "")},
	}}
	component, _, err := componentFrom(node)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(component.Events, []string{"go", "go-2"}) {
		t.Fatalf("events %v", component.Events)
	}
	if names := []string{component.Props[0].Name, component.Props[1].Name, component.Props[2].Name}; !slices.Equal(names, []string{"go", "go-2", "go-3"}) {
		t.Fatalf("properties %v", names)
	}
}

func TestMakeComponentReplacesTheControlAndUndoRestoresIt(t *testing.T) {
	f := followProject(t)
	e := f.e
	window := e.Document.CurrentWindow()
	row := actionRow()
	window.Root.Children = append(window.Root.Children, row)
	e.Document.Select(row.ID, false)
	before, _ := json.Marshal(e.Document.Project)
	index := len(window.Root.Children) - 1
	path := filepath.Join(f.directory, viewdoc.ComponentsDir, "note-actions"+viewdoc.ComponentExtension)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := e.makeComponent(path, e.Document.Node(row.ID), &viewdoc.ProjectComponent{}); err != nil {
		t.Fatal(err)
	}
	node := e.Document.CurrentWindow().Root.Children[index]
	if node.ID != row.ID || node.Type != "note-actions" || len(node.Children) != 0 {
		t.Fatalf("in its place: %+v", node)
	}
	events, err := node.Events()
	if err != nil || events["add"] != "home.add" || events["remove"] != "home.remove" {
		t.Fatalf("events %v %v", events, err)
	}
	if e.Document.Selected != row.ID {
		t.Fatalf("selected %q", e.Document.Selected)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if viewdoc.CurrentProjectComponents()["note-actions"] == nil {
		t.Fatal("the editor does not know the new component")
	}
	e.Tick()
	if !e.Document.Undo() {
		t.Fatal("nothing to undo")
	}
	after, _ := json.Marshal(e.Document.Project)
	if string(after) != string(before) {
		t.Fatalf("undo left\n%s\nnot\n%s", after, before)
	}
}

// A component the project could not load must leave the design as it was.
func TestMakeComponentThatCannotLoadChangesNothing(t *testing.T) {
	f := followProject(t)
	e := f.e
	row := &viewdoc.Node{ID: "broken", Type: "row", Children: []*viewdoc.Node{{ID: "t", Type: "text", Props: map[string]any{"text": "ok", "href": "{unknown}"}}}}
	e.Document.CurrentWindow().Root.Children = append(e.Document.CurrentWindow().Root.Children, row)
	path := filepath.Join(f.directory, viewdoc.ComponentsDir, "broken"+viewdoc.ComponentExtension)
	if err := e.makeComponent(path, e.Document.Node(row.ID), &viewdoc.ProjectComponent{}); err == nil {
		t.Fatal("wrote a component that does not load")
	}
	if e.Document.Node(row.ID).Type != "row" {
		t.Fatal("the control changed")
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("left a file behind")
	}
}
