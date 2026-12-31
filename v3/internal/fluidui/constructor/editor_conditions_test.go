package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// conditionsEditor opens the stock example with an empty state, a note of what is out
// of stock, a button a ticked box lets someone use and a note shown while the form's
// name holds text.
func conditionsEditor(t *testing.T) *Editor {
	t.Helper()
	return conditionsEditorWith(t,
		`{"id": "none", "type": "text", "props": {"text": "No products", "visibleWhen": {"source": "products", "count": "== 0"}}}`,
		`{"id": "out", "type": "badge", "props": {"text": "Out of stock", "visibleWhen": {"source": "products", "where": "qty == 0", "count": "> 0"}}}`,
		`{"id": "sure", "type": "checkbox", "props": {"label": "I am sure"}}`,
		`{"id": "go", "type": "button", "props": {"label": "Go", "enabledWhen": {"node": "sure", "checked": true}}}`,
		`{"id": "naming", "type": "text", "props": {"text": "Naming", "visibleWhen": {"node": "name", "value": "!= ''"}}}`,
	)
}

// conditionsEditorWith opens the stock example with nodes put first in its page.
func conditionsEditorWith(t *testing.T, nodes ...string) *Editor {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(stockViews)); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(dir, "stock"+viewdoc.ViewFileSuffix)
	raw, err := os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	var project map[string]any
	if err := json.Unmarshal(raw, &project); err != nil {
		t.Fatal(err)
	}
	root := project["windows"].([]any)[0].(map[string]any)["root"].(map[string]any)
	var added []any
	for _, node := range nodes {
		var parsed any
		if err := json.Unmarshal([]byte(node), &parsed); err != nil {
			t.Fatal(err)
		}
		added = append(added, parsed)
	}
	root["children"] = append(added, root["children"].([]any)...)
	raw, err = json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(view, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(dir, "recent.json")); err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	e.LoadViewManifest(dir)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.Tick()
	return e
}

func TestTheDesignCanvasDimsWhatAConditionHides(t *testing.T) {
	e := conditionsEditor(t)
	for _, issue := range e.Issues {
		t.Errorf("the canvas has a note: %s %s: %s", issue.NodeID, issue.Property, issue.Message)
	}
	none := e.canvasNodes[viewdoc.WidgetID("none")]
	if none == nil || none.Opacity == nil || *none.Opacity > .5 || none.Hidden {
		t.Fatalf("the empty state, with three products, is not dimmed: %+v", none)
	}
	if none.Tooltip != "Hidden when products row count != 0" {
		t.Errorf("the empty state's note = %q", none.Tooltip)
	}
	if out := e.canvasNodes[viewdoc.WidgetID("out")]; out == nil || out.Opacity != nil {
		t.Errorf("Hub is out of stock, yet the canvas dims the note of it")
	}
	if naming := e.canvasNodes[viewdoc.WidgetID("naming")]; naming == nil || naming.Opacity == nil {
		t.Errorf("the name is empty, yet the canvas shows the note of it as it is")
	}
}

func TestPreviewFollowsItsControlsAsTheAppDoes(t *testing.T) {
	e := conditionsEditor(t)
	e.Preview = true
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	settle := func() {
		e.Tick()
		e.UI.Flush()
	}
	settle()
	shown := func(id string) bool { return e.UI.Visible(viewdoc.WidgetID(id)) }
	goEnabled := func() bool { return e.UI.Enabled(viewdoc.WidgetID("go")) }
	if shown("none") || !shown("out") || shown("naming") || goEnabled() {
		t.Fatalf("Preview at first: none %v, out %v, naming %v, go enabled %v", shown("none"), shown("out"), shown("naming"), goEnabled())
	}
	sure, ok := e.UI.Lookup(viewdoc.WidgetID("sure") + "::control")
	if !ok {
		sure, ok = e.UI.Lookup(viewdoc.WidgetID("sure"))
	}
	name, found := e.UI.Lookup(viewdoc.WidgetID("name") + "::control")
	if !ok || !found {
		t.Fatalf("Preview has no box or name field: %v %v", ok, found)
	}
	sure.Checked, name.Text = true, "Plug"
	settle()
	if !goEnabled() || !shown("naming") {
		t.Errorf("ticked and named: go enabled %v, naming %v", goEnabled(), shown("naming"))
	}
	// A rebuild, as an edit makes, keeps what the controls hold and what that shows.
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	settle()
	if !goEnabled() || !shown("naming") {
		t.Errorf("after a rebuild: go enabled %v, naming %v", goEnabled(), shown("naming"))
	}
	// Leaving Preview stops following: the canvas dims again.
	e.Preview = false
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	if e.previewConditions != nil {
		t.Errorf("the design canvas still follows Preview's conditions")
	}
}

// TestPreviewRemembersValuesForTheSession: a remembered field keeps what it held when
// Preview closes, and the next Preview starts from it; one without remember does not.
func TestPreviewRemembersValuesForTheSession(t *testing.T) {
	e := conditionsEditor(t)
	window := e.Document.CurrentWindow()
	var name *viewdoc.Node
	window.Root.Walk(func(n *viewdoc.Node) bool {
		if n.ID == "name" {
			name = n
		}
		return name == nil
	})
	name.Props[viewdoc.PropRemember] = true
	e.Preview = true
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	field, ok := e.UI.Lookup(viewdoc.WidgetID("name") + "::control")
	if !ok {
		t.Fatal("Preview has no name field")
	}
	field.Text = "Plug"
	e.Tick()
	e.Preview = false
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	e.Tick() // the design canvas notes nothing
	e.Preview = true
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	if field, _ = e.UI.Lookup(viewdoc.WidgetID("name") + "::control"); field == nil || field.Text != "Plug" {
		t.Fatalf("the next Preview starts the name at %v, want Plug", field)
	}
	if !e.UI.Visible(viewdoc.WidgetID("naming")) {
		t.Errorf("the remembered name does not show Naming from the first frame")
	}
}

// TestPreviewNamesItsWindowAsTheAppDoes: Preview shows one view, so the window
// conditions it follows are of that view's window, named as the application names it:
// stock for stock.view.json. Any other view's window is closed, as when the
// application starts, and the window's ID, main in every view file, names no view.
func TestPreviewNamesItsWindowAsTheAppDoes(t *testing.T) {
	e := conditionsEditorWith(t,
		`{"id": "here", "type": "text", "props": {"text": "Here", "visibleWhen": {"window": "stock", "open": true}}}`,
		`{"id": "tip", "type": "text", "props": {"text": "Settings are open", "visibleWhen": {"window": "settings", "open": true}}}`,
		`{"id": "main-named", "type": "text", "props": {"text": "Main", "visibleWhen": {"window": "main", "open": true}}}`,
	)
	dimmed := func(id string) bool {
		w := e.canvasNodes[viewdoc.WidgetID(id)]
		return w == nil || w.Opacity != nil
	}
	if dimmed("here") || !dimmed("tip") || !dimmed("main-named") {
		t.Errorf("the canvas dims here %v, tip %v, main %v; want tip and main", dimmed("here"), dimmed("tip"), dimmed("main-named"))
	}
	e.Preview = true
	if err := e.buildCanvas(); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	e.UI.Flush()
	shown := func(id string) bool { return e.UI.Visible(viewdoc.WidgetID(id)) }
	if !shown("here") || shown("tip") || shown("main-named") {
		t.Errorf("Preview shows here %v, tip %v, main %v; want only here", shown("here"), shown("tip"), shown("main-named"))
	}
}
