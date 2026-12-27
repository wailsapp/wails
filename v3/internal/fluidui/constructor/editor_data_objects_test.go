package constructor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// homeView is a view with nothing bound, in a project that has no data yet.
const homeView = `{
  "version": 1,
  "name": "Home",
  "requires": ["wails.native-views/1"],
  "windows": [
    {
      "id": "main",
      "name": "Home",
      "title": "Home",
      "width": 560,
      "height": 360,
      "root": {"id": "content", "type": "page", "children": [{"id": "title", "type": "heading", "props": {"level": 2, "text": "Hello"}}]}
    }
  ]
}
`

// viewsProject writes a project shaped as wails3 init makes one, with one view and
// no data objects, and returns its views folder.
func viewsProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	views := filepath.Join(root, "views")
	if err := os.MkdirAll(views, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		filepath.Join(root, "go.mod"):          "module example.com/app\n\ngo 1.26\n",
		filepath.Join(views, "home.view.json"): homeView,
		filepath.Join(views, "home.go"):        "package views\n\n// Home is the home view's model.\ntype Home struct{}\n",
	} {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := viewgen.Sync(views); err != nil {
		t.Fatal(err)
	}
	return views
}

// copyFolder copies a views folder with its project, whose go.mod names the app, and
// returns the copy's views folder.
func copyFolder(t *testing.T, from string) string {
	t.Helper()
	to := filepath.Join(t.TempDir(), "views")
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
	if module, err := os.ReadFile(filepath.Join(filepath.Dir(from), "go.mod")); err == nil {
		if err := os.WriteFile(filepath.Join(filepath.Dir(to), "go.mod"), module, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return to
}

// openDataTab opens a view in a headless editor, on its Data tab.
func openDataTab(t *testing.T, view string) *Editor {
	t.Helper()
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(t.TempDir(), "recent.json")); err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	e.LoadViewManifest(filepath.Dir(view))
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if labels := e.inspectorTabLabels(); !slices.Contains(labels, dataTabLabel) || slices.Contains(labels, "Database") {
		t.Fatalf("a views project's Inspector has no Data tab, or the constructor.json one: %v", labels)
	}
	e.inspectorTab = dataTabLabel
	e.inspectorDirty = true
	e.Tick()
	if _, ok := e.UI.Lookup("data:new"); !ok {
		t.Fatalf("the Data tab was not built; status %q", e.Status)
	}
	return e
}

// commitText types text into a field and presses Return.
func commitText(t *testing.T, e *Editor, id, text string) {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("no %s; status %q", id, e.Status)
	}
	w.Text = text
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: text})
	if w, ok = e.UI.Lookup(id); !ok {
		t.Fatalf("%s went as it was typed in", id)
	}
	w.Text = text
	w.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: id, Value: text})
	e.Tick()
}

// typeText types text into a field without committing it, and returns what shows
// under it.
func typeText(t *testing.T, e *Editor, id, text string) string {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("no %s; status %q", id, e.Status)
	}
	w.Text = text
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: text})
	e.Tick()
	problem, ok := e.UI.Lookup(id + ":problem")
	if !ok || problem.Hidden {
		return ""
	}
	return problem.Text
}

func flip(t *testing.T, e *Editor, id string, on bool) {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("no %s; status %q", id, e.Status)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: on})
	e.Tick()
}

func chooseOption(t *testing.T, e *Editor, id, value string) {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok {
		t.Fatalf("no %s; status %q", id, e.Status)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: id, Value: value})
	e.Tick()
}

func undoStep(t *testing.T, e *Editor) {
	t.Helper()
	if !e.undo() {
		t.Fatalf("nothing to undo; status %q", e.Status)
	}
	e.Tick()
}

// folderState is every file in a views folder and its data folder, by name.
func folderState(t *testing.T, dir string) map[string]string {
	t.Helper()
	state := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, _ := filepath.Rel(dir, path)
		if filepath.Dir(relative) != "." && filepath.Dir(relative) != dataobject.Folder {
			return nil
		}
		data, err := os.ReadFile(path)
		state[filepath.ToSlash(relative)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return state
}

// sameFolders fails when two views folders differ in any file.
func sameFolders(t *testing.T, what, got, want string) {
	t.Helper()
	g, w := folderState(t, got), folderState(t, want)
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		seen := map[string]bool{}
		for name := range g {
			seen[name] = true
		}
		for name := range w {
			seen[name] = true
		}
		for name := range seen {
			if !yield(name) {
				return
			}
		}
	}) {
		if g[name] != w[name] {
			t.Fatalf("%s: %s differs from what wails3 edit data writes.\ngot:\n%s\nwant:\n%s", what, name, g[name], w[name])
		}
	}
}

// checkData is what wails3 edit check asks of a project's data files, and that what
// wails3 edit sync writes is up to date with them.
func checkData(t *testing.T, dir string) {
	t.Helper()
	objects, err := viewgen.Objects(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, object := range objects {
		if _, err := datalogic.Compile(object); err != nil {
			t.Fatal(err)
		}
	}
	if written, err := viewgen.Sync(dir); err != nil || len(written) > 0 {
		t.Fatalf("the project was not in sync with its data files: wrote %v, %v", written, err)
	}
}

// sameAsWriter fails unless a data file is byte for byte what dataobject.Marshal writes
// for what it holds, the form every command leaves it in.
func sameAsWriter(t *testing.T, dir, file string) {
	t.Helper()
	path := filepath.Join(dir, dataobject.Folder, file+dataobject.Extension)
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	object, err := dataobject.Parse(path, written)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := dataobject.Marshal(object)
	if err != nil || !bytes.Equal(written, canonical) {
		t.Fatalf("%s is not as the data file writer writes it: %v\n%s", file, err, written)
	}
}

func readObject(t *testing.T, dir, file string) *dataobject.Object {
	t.Helper()
	object, err := viewgen.LoadObject(dir, file)
	if err != nil {
		t.Fatal(err)
	}
	return object
}

func mustChange(t *testing.T) func(viewgen.Change, error) {
	return func(_ viewgen.Change, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
}

// A person makes a data object in the Data tab, gives it fields, renames and
// removes one, and undoes it all. Each change writes what the wails3 edit data command
// for it writes, byte for byte, and leaves a project wails3 edit check passes.
func TestTheDataTabMakesAndChangesDataObjectsAsTheCommandDoes(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	if _, ok := e.UI.Lookup("data:empty"); !ok {
		t.Fatal("an empty project's Data tab does not say how to make an object")
	}
	steps := []map[string]string{folderState(t, views)}

	// wails3 edit data new contact --fields "name!, email, notes:text"
	commitText(t, e, "data:new", "contact: name!, email, notes:text")
	fields, err := parseDataFields("name!, email, notes:text")
	if err != nil {
		t.Fatal(err)
	}
	mustChange(t)(viewgen.NewObject(cli, "contact", fields))
	sameFolders(t, "new object", views, cli)
	checkData(t, views)
	if _, ok := e.UI.Lookup("data:object:contact:field:email"); !ok {
		t.Fatalf("the new object is not open in the tab; status %q", e.Status)
	}
	steps = append(steps, folderState(t, views))

	// wails3 edit data add-field contact phone, then age:int, as one step here.
	commitText(t, e, "data:object:contact:add-field", "phone, age:int")
	for _, field := range []string{"phone", "age:int"} {
		spec, err := viewgen.ParseFieldSpec(field)
		if err != nil {
			t.Fatal(err)
		}
		mustChange(t)(viewgen.AddField(cli, "contact", spec))
	}
	sameFolders(t, "added fields", views, cli)
	checkData(t, views)
	steps = append(steps, folderState(t, views))

	// wails3 edit data rename-field contact Email "work email"
	pressWidget(t, e, "data:object:contact:field:email")
	commitText(t, e, "data:object:contact:field:email:name", "work email")
	mustChange(t)(viewgen.RenameField(cli, "contact", "Email", dataobject.GoName("work email")))
	sameFolders(t, "renamed field", views, cli)
	checkData(t, views)
	// The field losing the keyboard after its Return writes nothing more.
	if w, ok := e.UI.Lookup("data:object:contact:field:email:name"); ok {
		w.OnEvent(fluidui.Event{Type: fluidui.Blur, ID: w.ID})
		e.Tick()
	}
	sameFolders(t, "renamed field, then blurred", views, cli)
	renamed, _ := readObject(t, views, "contact").Field("email")
	if renamed == nil || renamed.Name != "WorkEmail" || !slices.Equal(renamed.Was, []string{"Email"}) {
		t.Fatalf("a rename keeps the ID and remembers the name: %+v", renamed)
	}
	steps = append(steps, folderState(t, views))

	// wails3 edit data remove-field contact Phone
	pressWidget(t, e, "data:object:contact:field:phone")
	pressWidget(t, e, "data:object:contact:field:phone:remove")
	mustChange(t)(viewgen.RemoveField(cli, "contact", "Phone", false, nil))
	sameFolders(t, "removed field", views, cli)
	checkData(t, views)
	object := readObject(t, views, "contact")
	if _, still := object.Field("phone"); still || !slices.ContainsFunc(object.Retired, func(f dataobject.Field) bool { return f.ID == "phone" }) {
		t.Fatalf("a removed field is retired, its ID kept: %+v", object)
	}
	if !strings.Contains(e.Status, "Its values stay in the database") {
		t.Fatalf("removing a field does not say its values stay: %q", e.Status)
	}
	steps = append(steps, folderState(t, views))

	for i := len(steps) - 2; i >= 0; i-- {
		undoStep(t, e)
		if got := folderState(t, views); !mapsEqual(got, steps[i]) {
			t.Fatalf("undoing to step %d left the files at %v; status %q", i, keys(got), e.Status)
		}
	}
	if e.Document.Dirty() {
		t.Fatal("undoing data changes left the view unsaved")
	}
	if e.redo(); true {
		e.Tick()
	}
	if got := folderState(t, views); !mapsEqual(got, steps[1]) {
		t.Fatalf("redo did not bring the object back; status %q", e.Status)
	}
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if other, ok := b[key]; !ok || other != value {
			return false
		}
	}
	return true
}

func keys(m map[string]string) []string {
	var names []string
	for name := range m {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// A field's label, type, required flag and key are set in its settings, each one
// step: the file is the one the data file writer gives for that object.
func TestTheDataTabSetsAFieldsSettings(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "task", []viewgen.FieldSpec{{Name: "Title", Type: "string"}, {Name: "Done", Type: "string"}, {Name: "Code", Type: "string"}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	before := folderState(t, views)
	pressWidget(t, e, "data:object:task:field:done")
	commitText(t, e, "data:object:task:field:done:label", "Finished")
	chooseOption(t, e, "data:object:task:field:done:type", "bool")
	pressWidget(t, e, "data:object:task:field:title")
	flip(t, e, "data:object:task:field:title:required", true)
	pressWidget(t, e, "data:object:task:field:code")
	flip(t, e, "data:object:task:field:code:key", true)
	object := readObject(t, views, "task")
	done, _ := object.Field("done")
	title, _ := object.Field("title")
	code, _ := object.Field("code")
	id, _ := object.Field("id")
	if done.Label != "Finished" || done.Type != "bool" || !title.Required || !code.Key || id.Key {
		t.Fatalf("settings not written: %+v", object.Fields)
	}
	// No command sets these, so the same change through viewgen.UpdateObject, which
	// checks, writes and syncs as the commands do, is what the files should be.
	mustChange(t)(viewgen.UpdateObject(cli, "task", func(object *dataobject.Object) error {
		done, _ := object.Field("done")
		done.Label, done.Type = "Finished", "bool"
		title, _ := object.Field("title")
		title.Required = true
		for i := range object.Fields {
			object.Fields[i].Key = object.Fields[i].ID == "code"
		}
		return nil
	}))
	sameFolders(t, "field settings", views, cli)
	sameAsWriter(t, views, "task")
	checkData(t, views)
	for range 4 {
		undoStep(t, e)
	}
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("four undos did not take the settings back; status %q", e.Status)
	}
}

// A computed value's expression is checked by the code the app runs as it is typed:
// what is wrong shows under the field, nothing is written until it is right, and then
// the canvas's rows have it.
func TestTheDataTabChecksAComputedValueAsItIsTyped(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "line", []viewgen.FieldSpec{{Name: "Qty", Type: "float64"}, {Name: "Price", Type: "float64"}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	before := folderState(t, views)
	commitText(t, e, "data:object:line:computed-new:name", "Total")
	if problem := typeText(t, e, "data:object:line:computed-new:expr", "qty * cost"); !strings.Contains(problem, "cost") {
		t.Fatalf("an expression naming no field shows no problem: %q", problem)
	}
	pressWidget(t, e, "data:object:line:computed-new:add")
	if len(readObject(t, views, "line").Computed) != 0 {
		t.Fatal("a computed value that does not check was written")
	}
	if problem := typeText(t, e, "data:object:line:computed-new:expr", "round(qty * price, 2)"); problem != "" {
		t.Fatalf("a good expression still shows a problem: %q", problem)
	}
	pressWidget(t, e, "data:object:line:computed-new:add")
	object := readObject(t, views, "line")
	if len(object.Computed) != 1 || object.Computed[0].Name != "Total" || object.Computed[0].ID != "total" || object.Computed[0].Expr != "round(qty * price, 2)" {
		t.Fatalf("computed value not written: %+v; status %q", object.Computed, e.Status)
	}
	mustChange(t)(viewgen.UpdateObject(cli, "line", func(object *dataobject.Object) error {
		object.Computed = append(object.Computed, dataobject.Computed{ID: "total", Name: "Total", Expr: "round(qty * price, 2)"})
		return nil
	}))
	sameFolders(t, "computed value", views, cli)
	sameAsWriter(t, views, "line")
	checkData(t, views)
	// Changing it to something wrong writes nothing, and says why.
	commitText(t, e, "data:object:line:computed:total:expr", "qty *")
	if readObject(t, views, "line").Computed[0].Expr != "round(qty * price, 2)" {
		t.Fatal("a broken expression replaced a good one")
	}
	if w, ok := e.UI.Lookup("data:object:line:computed:total:expr:problem"); !ok || w.Hidden || w.Text == "" {
		t.Fatal("a broken expression shows nothing under its field")
	}
	undoStep(t, e)
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("undo did not take the computed value away; status %q", e.Status)
	}
}

// Sample rows are typed into a grid of the object's fields, checked against each
// field's type, and can be put in the table when the app makes it.
func TestTheDataTabEditsSampleRows(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "person", []viewgen.FieldSpec{{Name: "Name", Type: "string"}, {Name: "Age", Type: "int"}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	before := folderState(t, views)
	pressWidget(t, e, "data:object:person:sample-add")
	commitText(t, e, "data:object:person:sample:0:name", "Ada")
	commitText(t, e, "data:object:person:sample:0:age", "thirty")
	if w, ok := e.UI.Lookup("data:object:person:sample:0:age:problem"); !ok || w.Hidden || !strings.Contains(w.Text, "whole number") {
		t.Fatal("a sample that is not the field's type shows nothing")
	}
	commitText(t, e, "data:object:person:sample:0:age", "36")
	flip(t, e, "data:object:person:samples-seed", true)
	object := readObject(t, views, "person")
	if !object.Seed || len(object.Samples) != 1 {
		t.Fatalf("samples not written: %+v", object)
	}
	data, _ := json.Marshal(object.Samples[0])
	if string(data) != `{"age":36,"name":"Ada"}` {
		t.Fatalf("sample is %s", data)
	}
	logic, err := datalogic.Compile(object)
	if err != nil {
		t.Fatal(err)
	}
	if rows := logic.Samples(); len(rows) != 1 || rows[0]["name"] != "Ada" || rows[0]["age"] != "36" {
		t.Fatalf("the app reads the sample as %v", rows)
	}
	mustChange(t)(viewgen.UpdateObject(cli, "person", func(object *dataobject.Object) error {
		object.Samples = []map[string]any{{"name": "Ada", "age": int64(36)}}
		object.Seed = true
		return nil
	}))
	sameFolders(t, "samples", views, cli)
	sameAsWriter(t, views, "person")
	checkData(t, views)
	for range 4 {
		undoStep(t, e)
	}
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("undo did not take the samples away; status %q", e.Status)
	}
}

// Renaming a field a view shows changes the view too, in the same step, and the open
// view follows without its history starting again.
func TestRenamingAFieldTheOpenViewShowsKeepsItsHistory(t *testing.T) {
	views := copyFolder(t, stockViews)
	view := filepath.Join(views, "stock"+viewdoc.ViewFileSuffix)
	e := openDataTab(t, view)
	viewBefore, _ := os.ReadFile(view)
	pressWidget(t, e, "data:object:product:field:qty")
	if w, ok := e.UI.Lookup("data:object:product:field:qty:remove"); !ok || !w.Disabled {
		t.Fatal("a field the view shows can be removed from under it")
	}
	commitText(t, e, "data:object:product:field:qty:name", "Quantity")
	viewAfter, _ := os.ReadFile(view)
	if bytes.Equal(viewBefore, viewAfter) || !bytes.Contains(viewAfter, []byte("quantity")) {
		t.Fatalf("the view was not changed with the field; status %q", e.Status)
	}
	if e.Document.Dirty() || e.fileChanged() {
		t.Fatal("the open view does not match its file after the rename")
	}
	if !e.Document.CanUndo() {
		t.Fatal("the rename is not a step of history")
	}
	undoStep(t, e)
	if now, _ := os.ReadFile(view); !bytes.Equal(now, viewBefore) {
		t.Fatalf("undo did not put the view back; status %q", e.Status)
	}
	if e.Document.Dirty() || e.fileChanged() {
		t.Fatal("after undo the open view does not match its file")
	}
	field, _ := readObject(t, views, "product").Field("qty")
	if field == nil || field.Name != "Qty" {
		t.Fatalf("undo did not put the field's name back: %+v", field)
	}
}

// A feature adds its own settings to a field, and its changes are written and undone
// as the tab's own are.
func TestAFieldSectionAddsSettingsFromItsOwnFile(t *testing.T) {
	remove := registerDataFieldSection(dataFieldSection{
		Name:    "shout",
		Offered: func(_ *dataobject.Object, field dataobject.Field) bool { return field.Type == "string" },
		Widgets: func(e *Editor, place dataSectionPlace, y *float64) []*fluidui.Widget {
			w := &fluidui.Widget{ID: place.Prefix, Parent: place.Parent, Kind: fluidui.ButtonKind, Text: "Shout", Flex: absolute(0, *y, place.Width, 28), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					place.Update("Shout", func(object *dataobject.Object) error {
						field, _ := object.Field(place.Field)
						field.Label = strings.ToUpper(field.Name)
						return nil
					})
				}
			}}
			*y += 32
			return []*fluidui.Widget{w}
		},
	})
	defer remove()
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "note", []viewgen.FieldSpec{{Name: "Title", Type: "string"}, {Name: "Count", Type: "int"}}))
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	pressWidget(t, e, "data:object:note:field:count")
	if _, offered := e.UI.Lookup("data:object:note:field:count:shout"); offered {
		t.Fatal("a section is shown on a field it is not offered for")
	}
	pressWidget(t, e, "data:object:note:field:title")
	pressWidget(t, e, "data:object:note:field:title:shout")
	if field, _ := readObject(t, views, "note").Field("title"); field.Label != "TITLE" {
		t.Fatalf("the section's change was not written: %+v; status %q", field, e.Status)
	}
	undoStep(t, e)
	if field, _ := readObject(t, views, "note").Field("title"); field.Label != "" {
		t.Fatalf("the section's change was not undone: %+v", field)
	}
}

// A constructor.json project keeps the Database tab it had.
func TestAConstructorProjectKeepsItsDatabaseTab(t *testing.T) {
	doc := testDocument(t)
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(e.inspectorTabLabels(), dataTabLabel) {
		t.Fatal("a constructor.json project has a Data tab")
	}
	e.inspectorTab = "Database"
	if err := e.buildInspector(); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.UI.Lookup("database:add-table"); !ok {
		t.Fatal("a constructor.json project lost its table editor")
	}
	if _, ok := e.UI.Lookup("data:new"); ok {
		t.Fatal("a constructor.json project shows the data object editor")
	}
}

// An object's view is made as wails3 edit data scaffold makes it, and then opened.
func TestTheDataTabMakesAViewOfAnObject(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "contact", []viewgen.FieldSpec{{Name: "Name", Type: "string"}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	pressWidget(t, e, "data:object:contact:view")
	mustChange(t)(viewgen.Scaffold(cli, "contact", "", false))
	sameFolders(t, "scaffold", views, cli)
	checkData(t, views)
	pressWidget(t, e, "data:object:contact:view-open")
	if want := filepath.Join(views, "contacts"+viewdoc.ViewFileSuffix); e.Path != want {
		t.Fatalf("the made view was not opened: %s; status %q", e.Path, e.Status)
	}
}

// With an object and all its fields open, at two widths of the panel, no two of the
// Data tab's controls share any space, and no words run under one.
func TestTheDataTabsControlsNeverOverlap(t *testing.T) {
	views := copyFolder(t, stockViews)
	e := openDataTab(t, filepath.Join(views, "stock"+viewdoc.ViewFileSuffix))
	for _, id := range []string{"id", "name", "qty", "price"} {
		pressWidget(t, e, "data:object:product:field:"+id)
	}
	commitText(t, e, "data:object:product:sample:0:qty", "twelve") // a problem shows under its field
	for _, window := range []float64{1100, 1700} {
		layoutEditor(t, e, fluidui.Rect{W: window, H: 900})
		e.inspectorDirty = true
		e.Tick()
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		if found := inspectorOverlaps(e); len(found) > 0 {
			t.Fatalf("at %v wide:\n%s", window, strings.Join(found, "\n"))
		}
	}
}

// A list sample whose items have commas of their own reads back as the same items.
func TestListSamplesKeepTheirItems(t *testing.T) {
	object := &dataobject.Object{Fields: []dataobject.Field{{ID: "tags", Name: "Tags", Type: "[]string"}}}
	field := object.Fields[0]
	for _, items := range [][]any{{"ACME, Inc.", "Other"}, {"red", "green"}} {
		shown := sampleValue(object, map[string]any{"tags": items}, field)
		parsed, problem := sampleParse(field, shown)
		if problem != "" || !slices.Equal(parsed.([]any), items) {
			t.Fatalf("%v shows as %q and reads back as %v (%s)", items, shown, parsed, problem)
		}
	}
}

// A change that fails part way is put back whole, and is no step of history.
func TestADataChangeThatFailsIsPutBack(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "note", []viewgen.FieldSpec{{Name: "Title", Type: "string"}}))
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	before := folderState(t, views)
	path := filepath.Join(views, dataobject.Folder, "note"+dataobject.Extension)
	_, err := e.recordData("Break", false, func(string) (viewgen.Change, error) {
		if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		return viewgen.Change{}, errors.New("the sync failed")
	})
	if err == nil {
		t.Fatal("the failure was not passed on")
	}
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatal("a failed change was left half made")
	}
	if e.Document.CanUndo() {
		t.Fatal("a failed change is a step of history")
	}
}
