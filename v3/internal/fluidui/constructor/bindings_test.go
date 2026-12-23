package constructor

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func writeBindingsProject(t *testing.T, view, manifest string) string {
	t.Helper()
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "preferences.view.json"), []byte(view), 0644); err != nil {
		t.Fatal(err)
	}
	if manifest != "" {
		if err := os.WriteFile(filepath.Join(directory, viewdoc.ViewManifestFile), []byte(manifest), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(directory, "preferences.view.json")
}

func bindingsEditor(t *testing.T, view, manifest, selected string) *Editor {
	t.Helper()
	path := writeBindingsProject(t, view, manifest)
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.Path = path
	e.RecentProjectsFile = filepath.Join(filepath.Dir(path), "recent.json")
	e.LoadViewManifest(filepath.Dir(path))
	selectForBinding(t, e, selected)
	return e
}

func selectForBinding(t *testing.T, e *Editor, id string) {
	t.Helper()
	e.Document.Select(id, false)
	e.refresh()
	e.Tick()
}

func changeSelect(t *testing.T, e *Editor, id, value string) {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("%s is not in the Inspector", id)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: value})
	e.Tick()
}

func hasWidget(e *Editor, prefix string) bool {
	return slices.ContainsFunc(e.UI.Inspect(), func(w fluidui.WidgetInfo) bool { return strings.HasPrefix(w.ID, prefix) })
}

func widgetText(t *testing.T, e *Editor, prefix string) string {
	t.Helper()
	var text []string
	for _, w := range e.UI.Inspect() {
		if strings.HasPrefix(w.ID, prefix) {
			text = append(text, w.Text)
		}
	}
	return strings.Join(text, " | ")
}

func extraField(t *testing.T, doc *Document, id, field string) string {
	t.Helper()
	n := doc.Node(id)
	if n == nil {
		t.Fatalf("no node %s", id)
	}
	return string(n.Extra[field])
}

// Saved views must keep the shapes the runtime reads, byte for byte.
func TestBindingsRoundTripExactShapes(t *testing.T) {
	path := writeBindingsProject(t, bindingsView, "")
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	untouched := extraField(t, doc, "updates", "bindings")
	if err := doc.SetBinding("plain", "value", "preferences.name", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if err := doc.SetEvent("save", "click", "preferences.open"); err != nil {
		t.Fatal(err)
	}
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	reloaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := extraField(t, reloaded, "plain", "bindings"), `{"value":{"source":"preferences.name","mode":"oneWay"}}`; got != want {
		t.Fatalf("bindings = %s, want %s", got, want)
	}
	if got, want := extraField(t, reloaded, "save", "events"), `{"click":"preferences.open"}`; got != want {
		t.Fatalf("events = %s, want %s", got, want)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(extraField(t, reloaded, "updates", "bindings"))); err != nil {
		t.Fatal(err)
	}
	var original bytes.Buffer
	if err := json.Compact(&original, []byte(untouched)); err != nil {
		t.Fatal(err)
	}
	if compact.String() != original.String() {
		t.Fatalf("untouched node changed: %s -> %s", original.String(), compact.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Requires any `json:"requires"`
		Theme    struct{ Family, Mode string }
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if file.Theme.Family != "borealis" {
		t.Fatalf("project fields were lost: %s", data)
	}
}

func TestBindingEditsUndoAndRedo(t *testing.T) {
	doc, err := Load(writeBindingsProject(t, bindingsView, ""))
	if err != nil {
		t.Fatal(err)
	}
	before, err := json.Marshal(doc.Project)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.SetBinding("plain", "value", "preferences.name", viewdoc.BindingTwoWay); err != nil {
		t.Fatal(err)
	}
	if err := doc.SetEvent("save", "click", ""); err != nil {
		t.Fatal(err)
	}
	after, err := json.Marshal(doc.Project)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Undo() || !doc.Undo() {
		t.Fatal("binding edits were not undoable")
	}
	if restored, _ := json.Marshal(doc.Project); !bytes.Equal(restored, before) {
		t.Fatalf("undo did not restore the document:\n%s\n%s", before, restored)
	}
	if !doc.Redo() || !doc.Redo() {
		t.Fatal("binding edits were not redoable")
	}
	if restored, _ := json.Marshal(doc.Project); !bytes.Equal(restored, after) {
		t.Fatalf("redo did not restore the edits:\n%s\n%s", after, restored)
	}
}

func TestClearingTheLastEntryRemovesTheField(t *testing.T) {
	doc, err := Load(writeBindingsProject(t, bindingsView, ""))
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.SetBinding("name", "value", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := doc.SetEvent("save", "click", ""); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(doc.Project)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"id":"name"`, `"id":"save"`} {
		if !bytes.Contains(data, []byte(key)) {
			t.Fatalf("lost node %s", key)
		}
	}
	if bytes.Contains(data, []byte(`"bindings":{"value"`)) || bytes.Contains(data, []byte(`"events"`)) || bytes.Contains(data, []byte(`{}`)) {
		t.Fatalf("empty fields left behind: %s", data)
	}
}

func TestSetBindingRejectsWhatTheRuntimeWould(t *testing.T) {
	doc, err := Load(writeBindingsProject(t, bindingsView, ""))
	if err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{
		"one-way target":  doc.SetBinding("title", "text", "preferences.name", viewdoc.BindingTwoWay),
		"unknown target":  doc.SetBinding("title", "value", "preferences.name", viewdoc.BindingOneWay),
		"unknown mode":    doc.SetBinding("plain", "value", "preferences.name", "sync"),
		"unknown event":   doc.SetEvent("title", "click", "preferences.save"),
		"unknown node":    doc.SetBinding("nope", "value", "preferences.name", viewdoc.BindingOneWay),
		"event on nobody": doc.SetEvent("nope", "click", "preferences.save"),
	} {
		if err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if doc.CanUndo() {
		t.Fatal("a rejected edit reached the history")
	}
}

func TestSetBindingHonoursLocks(t *testing.T) {
	doc, err := Load(writeBindingsProject(t, bindingsView, ""))
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Update("plain", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	if err := doc.SetBinding("plain", "value", "preferences.name", viewdoc.BindingTwoWay); err == nil {
		t.Fatal("a locked component was bound")
	}
}

func TestUnreadableFieldsAreNotOverwritten(t *testing.T) {
	view := strings.Replace(bindingsView, `{"id": "plain", "type": "input"}`, `{"id": "plain", "type": "input", "bindings": ["hand", "written"]}`, 1)
	doc, err := Load(writeBindingsProject(t, view, ""))
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.SetBinding("plain", "value", "preferences.name", viewdoc.BindingOneWay); err == nil {
		t.Fatal("replaced an unreadable bindings field")
	}
	if got := extraField(t, doc, "plain", "bindings"); !strings.Contains(got, "hand") {
		t.Fatalf("bindings = %s", got)
	}
	if doc.CanUndo() {
		t.Fatal("a refused edit reached the history")
	}
}

func TestNullFieldsAreEditable(t *testing.T) {
	view := strings.Replace(bindingsView, `{"id": "plain", "type": "input"}`, `{"id": "plain", "type": "input", "bindings": null}`, 1)
	doc, err := Load(writeBindingsProject(t, view, ""))
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.SetBinding("plain", "value", "preferences.name", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if got, want := extraField(t, doc, "plain", "bindings"), `{"value":{"source":"preferences.name","mode":"oneWay"}}`; got != want {
		t.Fatalf("bindings = %s", got)
	}
}

func TestMissingManifestHidesTheSections(t *testing.T) {
	e := bindingsEditor(t, bindingsView, "", "name")
	if got := widgetText(t, e, "inspector:type"); !strings.Contains(got, "input") {
		t.Fatalf("Inspector did not rebuild: %q (%s)", got, e.Status)
	}
	if hasWidget(e, "inspector:binding") || hasWidget(e, "inspector:event") {
		t.Fatal("bindings were shown without a manifest")
	}
	if extraField(t, e.Document, "name", "bindings") == "" {
		t.Fatal("hiding the section dropped the binding")
	}
}

func TestInvalidManifestIsReported(t *testing.T) {
	e := bindingsEditor(t, bindingsView, "{", "name")
	if got := widgetText(t, e, "inspector:bindings:manifest"); !strings.Contains(got, viewdoc.ViewManifestFile) {
		t.Fatalf("manifest error = %q", got)
	}
	if hasWidget(e, "inspector:binding:value") {
		t.Fatal("offered names from an unreadable manifest")
	}
}

func TestInspectorOffersCompatibleNames(t *testing.T) {
	e := bindingsEditor(t, bindingsView, bindingsManifest, "updates")
	checked, ok := e.UI.Lookup("inspector:binding:checked")
	if !ok {
		t.Fatal("no checked binding")
	}
	var values []string
	for _, option := range checked.Options {
		values = append(values, option.Value)
	}
	if want := []string{noChoice, "preferences.dark", "preferences.updates"}; !slices.Equal(values, want) {
		t.Fatalf("checked options = %q, want %q", values, want)
	}
	if !hasWidget(e, "inspector:binding:enabled") || hasWidget(e, "inspector:binding:value") {
		t.Fatal("wrong targets for a checkbox")
	}
	selectForBinding(t, e, "title")
	if !hasWidget(e, "inspector:binding:text") || hasWidget(e, "inspector:binding:enabled") {
		t.Fatal("wrong targets for a heading")
	}
	selectForBinding(t, e, "content")
	if hasWidget(e, "inspector:bindings:title") || !hasWidget(e, "inspector:event:load") {
		t.Fatal("a page has nothing to bind, and load is its one event")
	}
}

func TestInspectorEditsBindingsAndEvents(t *testing.T) {
	e := bindingsEditor(t, bindingsView, bindingsManifest, "plain")
	changeSelect(t, e, "inspector:binding:value", "preferences.name")
	if got, want := extraField(t, e.Document, "plain", "bindings"), `{"value":{"source":"preferences.name","mode":"twoWay"}}`; got != want {
		t.Fatalf("bindings = %s, want %s", got, want)
	}
	changeSelect(t, e, "inspector:binding:value:mode", viewdoc.BindingOneWay)
	if got, want := extraField(t, e.Document, "plain", "bindings"), `{"value":{"source":"preferences.name","mode":"oneWay"}}`; got != want {
		t.Fatalf("bindings = %s, want %s", got, want)
	}
	if !e.Document.Undo() {
		t.Fatal("mode change was not undoable")
	}
	e.refresh()
	e.Tick()
	if w, _ := e.UI.Lookup("inspector:binding:value:mode"); w.Choice != viewdoc.BindingTwoWay {
		t.Fatalf("Inspector kept mode %q after undo", w.Choice)
	}
	changeSelect(t, e, "inspector:binding:value", noChoice)
	if got := extraField(t, e.Document, "plain", "bindings"); got != "" {
		t.Fatalf("unbound node kept %s", got)
	}
	if hasWidget(e, "inspector:binding:value:mode") {
		t.Fatal("an unbound target offered a mode")
	}
	selectForBinding(t, e, "title")
	if hasWidget(e, "inspector:binding:text:mode") {
		t.Fatal("offered a mode before binding")
	}
	changeSelect(t, e, "inspector:binding:text", "preferences.name")
	if got, want := extraField(t, e.Document, "title", "bindings"), `{"text":{"source":"preferences.name","mode":"oneWay"}}`; got != want {
		t.Fatalf("bindings = %s, want %s", got, want)
	}
	if hasWidget(e, "inspector:binding:text:mode") {
		t.Fatal("offered two-way on a one-way target")
	}
	selectForBinding(t, e, "save")
	changeSelect(t, e, "inspector:event:click", "preferences.open")
	if got, want := extraField(t, e.Document, "save", "events"), `{"click":"preferences.open"}`; got != want {
		t.Fatalf("events = %s, want %s", got, want)
	}
}

// A name that left the manifest stays in the file and on screen, even as the
// Inspector rebuilds.
func TestMissingNamesStayVisibleAndIntact(t *testing.T) {
	manifest := `{"properties":[{"name":"preferences.updates","type":"bool"}],"actions":["preferences.open"]}`
	e := bindingsEditor(t, bindingsView, manifest, "name")
	before := extraField(t, e.Document, "name", "bindings")
	if got := widgetText(t, e, "inspector:binding:value:issue"); !strings.Contains(got, "preferences.name") {
		t.Fatalf("missing property error = %q", got)
	}
	w, ok := e.UI.Lookup("inspector:binding:value")
	if !ok || w.Choice != "preferences.name" {
		t.Fatalf("missing property was not selected: %+v", w)
	}
	if !slices.ContainsFunc(w.Options, func(o fluidui.SelectOption) bool { return o.Value == "preferences.name" }) {
		t.Fatal("missing property is not an option")
	}
	selectForBinding(t, e, "save")
	if got := widgetText(t, e, "inspector:event:click:issue"); !strings.Contains(got, "preferences.save") {
		t.Fatalf("missing action error = %q", got)
	}
	selectForBinding(t, e, "name")
	if e.Document.Dirty() || extraField(t, e.Document, "name", "bindings") != before {
		t.Fatal("showing a missing name changed the document")
	}
}

func TestInspectorReportsBindingsTheRuntimeRejects(t *testing.T) {
	view := strings.Replace(bindingsView, `{"id": "title", "type": "heading"}`, `{"id": "title", "type": "heading", "bindings": {"text": {"source": "preferences.dark", "mode": "twoWay"}, "checked": {"source": "preferences.dark", "mode": "oneWay"}}, "events": {"click": "preferences.save"}}`, 1)
	e := bindingsEditor(t, view, bindingsManifest, "title")
	got := widgetText(t, e, "inspector:binding:text:issue")
	if !strings.Contains(got, "needs a string") || !strings.Contains(got, "one-way") {
		t.Fatalf("issues = %q (%s)", got, e.Status)
	}
	if text := widgetText(t, e, "inspector:bindings:unlisted"); !strings.Contains(text, `cannot bind "checked"`) {
		t.Fatalf("unlisted binding = %q", text)
	}
	if text := widgetText(t, e, "inspector:events:unlisted"); !strings.Contains(text, "no click event") {
		t.Fatalf("unlisted event = %q", text)
	}
	// The one-way-only mode control is how a hand-written two-way gets fixed.
	changeSelect(t, e, "inspector:binding:text:mode", viewdoc.BindingOneWay)
	if got := extraField(t, e.Document, "title", "bindings"); !strings.Contains(got, `"text":{"source":"preferences.dark","mode":"oneWay"}`) || !strings.Contains(got, `"checked"`) {
		t.Fatalf("bindings = %s", got)
	}
}

// A Select must hold its value, so a mode the Inspector does not offer could
// otherwise fail the whole rebuild and hide the error meant to explain it.
func TestInvalidModesDoNotBreakTheInspector(t *testing.T) {
	for name, binding := range map[string]string{
		"unknown": `{"source": "preferences.name", "mode": "sync"}`,
		"absent":  `{"source": "preferences.name"}`,
	} {
		t.Run(name, func(t *testing.T) {
			view := strings.Replace(bindingsView, `{"id": "plain", "type": "input"}`, `{"id": "plain", "type": "input", "bindings": {"value": `+binding+`}}`, 1)
			e := bindingsEditor(t, view, bindingsManifest, "plain")
			if got := widgetText(t, e, "inspector:binding:value:issue"); !strings.Contains(got, "Mode must be") {
				t.Fatalf("issues = %q (%s)", got, e.Status)
			}
			changeSelect(t, e, "inspector:binding:value:mode", viewdoc.BindingTwoWay)
			if got, want := extraField(t, e.Document, "plain", "bindings"), `{"value":{"source":"preferences.name","mode":"twoWay"}}`; got != want {
				t.Fatalf("bindings = %s, want %s", got, want)
			}
			if hasWidget(e, "inspector:binding:value:issue") {
				t.Fatal("the fixed mode is still reported")
			}
		})
	}
}

// The sections lead the Inspector: a long component must not bury its errors.
func TestBindingsLeadTheProperties(t *testing.T) {
	e := bindingsEditor(t, bindingsView, bindingsManifest, "plain")
	if e.Status != "" && strings.Contains(e.Status, "select") {
		t.Fatal(e.Status)
	}
	title, name := editorBounds(t, e, "inspector:bindings:title"), editorBounds(t, e, "property:$name:label")
	if title.Y >= name.Y {
		t.Fatalf("Bindings %+v is below Name %+v", title, name)
	}
}

func TestLongErrorsReserveTheirLines(t *testing.T) {
	e := bindingsEditor(t, bindingsView, bindingsManifest, "plain")
	var defs []*fluidui.Widget
	y := 0.
	e.addBindingError(&defs, "editor:inspector", "short", "Short", 260, &y)
	short := y
	y = 0
	e.addBindingError(&defs, "editor:inspector", "long", strings.Repeat("A long message ", 12), 260, &y)
	if y <= short {
		t.Fatalf("long error took %v, short took %v", y, short)
	}
}

func TestLockedComponentsCannotBeBound(t *testing.T) {
	e := bindingsEditor(t, bindingsView, bindingsManifest, "plain")
	if err := e.Document.Update("plain", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	e.refresh()
	e.Tick()
	if w, ok := e.UI.Lookup("inspector:binding:value"); !ok || !w.Disabled {
		t.Fatal("a locked component's binding stayed editable")
	}
}

func TestInspectorOffersWhatAComponentPropertyTakes(t *testing.T) {
	component, err := viewdoc.ParseProjectComponent("save-button", []byte(`{"version": 1, "props": [{"name": "enabled"}],
	  "root": {"id": "go", "type": "button", "props": {"label": "Save", "enabled": "{enabled}"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	useComponents(t, viewdoc.ProjectComponents{"save-button": component})
	view := strings.Replace(bindingsView, `{"id": "plain", "type": "input"}`, `{"id": "use", "type": "save-button"}`, 1)
	e := bindingsEditor(t, view, bindingsManifest, "use")
	if got := widgetText(t, e, "inspector:binding:enabled"); !strings.Contains(got, "Enabled · bool") {
		t.Fatalf("labelled %q", got)
	}
	enabled, ok := e.UI.Lookup("inspector:binding:enabled")
	if !ok {
		t.Fatal("no enabled binding")
	}
	var values []string
	for _, option := range enabled.Options {
		values = append(values, option.Value)
	}
	if want := []string{noChoice, "preferences.dark", "preferences.updates"}; !slices.Equal(values, want) {
		t.Fatalf("offered %v", values)
	}
}

const bindingsView = `{
  "version": 1,
  "name": "Preferences",
  "theme": {"family": "borealis", "mode": "light"},
  "windows": [{
    "id": "main", "name": "Preferences", "title": "Preferences", "width": 560, "height": 480,
    "root": {"id": "content", "type": "page", "children": [
      {"id": "name", "type": "input", "bindings": {"value": {"source": "preferences.name", "mode": "twoWay"}}},
      {"id": "plain", "type": "input"},
      {"id": "updates", "type": "checkbox", "bindings": {"checked": {"source": "preferences.updates", "mode": "twoWay"}}},
      {"id": "title", "type": "heading"},
      {"id": "save", "type": "button", "events": {"click": "preferences.save"}}
    ]}
  }]
}`

const bindingsManifest = `{
  "version": 1,
  "properties": [
    {"name": "preferences.dark", "type": "bool"},
    {"name": "preferences.name", "type": "string"},
    {"name": "preferences.updates", "type": "bool"}
  ],
  "actions": ["preferences.open", "preferences.save"]
}`

// Quick-bind offers what the manifest lists for a kind, and a struct's plain fields
// are listed as properties of their own.
func TestAStructsFieldsAreOfferedByKind(t *testing.T) {
	manifest := &ViewManifest{Properties: []ViewProperty{{Name: "notes.current", Type: "Note"}, {Name: "notes.current.title", Type: "string"}, {Name: "notes.items", Type: "[]Note"}}}
	if got := manifest.propertiesOf(viewdoc.KindString); len(got) != 1 || got[0] != "notes.current.title" {
		t.Errorf("strings: %v", got)
	}
	if got := manifest.propertiesOf(viewdoc.KindRows); len(got) != 1 || got[0] != "notes.items" {
		t.Errorf("rows: %v", got)
	}
	if got := manifest.propertiesOf(viewdoc.KindRow); len(got) != 1 || got[0] != "notes.current" {
		t.Errorf("a row: %v", got)
	}
}
