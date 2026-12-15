package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const quickView = `{
  "version": 1,
  "name": "Notes",
  "theme": {"family": "borealis", "mode": "light"},
  "windows": [{
    "id": "main", "name": "Notes", "title": "Notes", "width": 560, "height": 420,
    "root": {"id": "page", "type": "page", "children": [
      {"id": "save", "type": "button", "props": {"label": "Save"}},
      {"id": "name", "type": "input", "props": {"label": "Display name"}},
      {"id": "wired", "type": "button", "props": {"label": "Wired"}, "events": {"click": "notes.publish"}, "bindings": {"label": {"source": "notes.caption", "mode": "oneWay"}}}
    ]}
  }]
}`

const quickViewNamed = `{"version": 1, "name": %q, "windows": [{"id": "main", "name": "Main", "title": "Main", "width": 320, "height": 240,
  "root": {"id": "page", "type": "page"}}]}`

// fakeCode stands in for wails3: it records the calls and updates the manifest
// the way a sync would.
type fakeCode struct {
	t        *testing.T
	calls    []string
	fail     error
	manifest *ViewManifest
	dir      string
	method   MethodCode
	written  string
	checks   chan struct{}
	checkErr error

	mu      sync.Mutex
	opened  []SourceLocation
	openErr error
	noLine  bool // Open cannot go to a line

	file      FileCode
	removeErr error
	uses      map[string]MemberUse
}

func (f *fakeCode) writeManifest() {
	f.t.Helper()
	data, err := json.Marshal(f.manifest)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.dir, viewdoc.ViewManifestFile), data, 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakeCode) AddProperty(_, name, kind string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "property "+name+" "+kind)
	if f.fail != nil {
		return f.fail
	}
	f.manifest.Properties = append(f.manifest.Properties, ViewProperty{Name: lowerMember(name), Type: kind})
	f.writeManifest()
	return nil
}

func (f *fakeCode) AddAction(_, name, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "action "+name)
	if f.fail != nil {
		return f.fail
	}
	f.manifest.Actions = append(f.manifest.Actions, lowerMember(name))
	f.writeManifest()
	return nil
}

// New makes the file the way wails3 edit new would.
func (f *fakeCode) New(view, kind, name string) (string, error) {
	f.calls = append(f.calls, "new "+kind+" "+name)
	if f.fail != nil {
		return "", f.fail
	}
	folder := filepath.Dir(view)
	path := filepath.Join(folder, name+viewdoc.ViewFileSuffix)
	content := fmt.Sprintf(quickViewNamed, name)
	switch kind {
	case NewComponentFile:
		path, content = filepath.Join(folder, viewdoc.ComponentsDir, name+viewdoc.ComponentExtension), `{"version": 1, "root": {"id": "card", "type": "card"}}`
	case NewThemeFile:
		path, content = filepath.Join(folder, skins.ThemesDir, name+skins.ThemeExtension), `{"extends": "australis"}`
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
	return path, nil
}

func lowerMember(name string) string {
	model, member, _ := strings.Cut(name, ".")
	return model + "." + lowerFirst(member)
}

func (f *fakeCode) ReadMethod(_, name string) (MethodCode, error) {
	f.calls = append(f.calls, "read "+name)
	return f.method, f.fail
}

func (f *fakeCode) WriteMethod(_, name, source, hash string) (MethodCode, error) {
	f.calls = append(f.calls, "write "+name+" "+hash)
	if f.fail != nil {
		return MethodCode{}, f.fail
	}
	f.written = source
	f.method.Source, f.method.Hash = strings.ReplaceAll(source, "    ", "\t"), hash+"+"
	return f.method, nil
}

func (f *fakeCode) Where(_, name string) (SourceLocation, error) {
	return SourceLocation{File: "/p/views/notes.go", Line: 9}, f.fail
}

func (f *fakeCode) Uses(string) ([]MemberUse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var uses []MemberUse
	add := func(name string, property bool) {
		use, ok := f.uses[name]
		if !ok {
			use = MemberUse{Name: name}
		}
		use.Property = property
		uses = append(uses, use)
	}
	for _, property := range f.manifest.Properties {
		add(property.Name, true)
	}
	for _, action := range f.manifest.Actions {
		add(action, false)
	}
	return uses, nil
}

func (f *fakeCode) RemoveProperty(_, name, kind string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, strings.TrimSpace("remove property "+name+" "+kind))
	if f.removeErr != nil {
		return f.removeErr
	}
	f.manifest.Properties = slices.DeleteFunc(f.manifest.Properties, func(p ViewProperty) bool { return p.Name == lowerMember(name) })
	f.writeManifest()
	return nil
}

func (f *fakeCode) RemoveAction(_, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "remove action "+name)
	if f.removeErr != nil {
		return f.removeErr
	}
	f.manifest.Actions = slices.DeleteFunc(f.manifest.Actions, func(a string) bool { return a == lowerMember(name) })
	f.writeManifest()
	return nil
}

func (f *fakeCode) ReadFile(_, target string) (FileCode, error) {
	f.calls = append(f.calls, "read file "+target)
	return f.file, f.fail
}

func (f *fakeCode) WriteFile(_, target, source, hash string) (FileCode, error) {
	f.calls = append(f.calls, "write file "+target+" "+hash)
	if f.fail != nil {
		return FileCode{}, f.fail
	}
	f.written = source
	f.file.Source, f.file.Hash = source, hash+"+"
	return f.file, nil
}

func (f *fakeCode) Open(location SourceLocation) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opened = append(f.opened, location)
	return !f.noLine, f.openErr
}

func (f *fakeCode) Check(string) error {
	f.checks <- struct{}{}
	return f.checkErr
}

func quickFixture(t *testing.T) (*Editor, *fakeCode, string) {
	t.Helper()
	dir := t.TempDir()
	view := filepath.Join(dir, "notes"+viewdoc.ViewFileSuffix)
	if err := os.WriteFile(view, []byte(quickView), 0o644); err != nil {
		t.Fatal(err)
	}
	code := &fakeCode{t: t, dir: dir, checks: make(chan struct{}, 8), manifest: &ViewManifest{
		Properties: []ViewProperty{{Name: "notes.caption", Type: viewdoc.KindString}, {Name: "other.title", Type: viewdoc.KindString}, {Name: "notes.flag", Type: viewdoc.KindBool}},
		Actions:    []string{"notes.publish", "other.load"},
	}, method: MethodCode{SourceLocation: SourceLocation{File: filepath.Join(dir, "notes.go"), Line: 7}, Source: "// Publish runs.\nfunc (n *Notes) Publish() error {\n\treturn nil\n}", Hash: "h1"}}
	code.file = FileCode{MethodCode: MethodCode{SourceLocation: SourceLocation{File: code.method.File, Line: 8}, Source: wholeFile, Hash: "f1"}}
	code.writeManifest()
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
	e.SetCode(code)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.Tick()
	return e, code, view
}

func option(options []fluidui.SelectOption, value string) (fluidui.SelectOption, bool) {
	i := slices.IndexFunc(options, func(o fluidui.SelectOption) bool { return o.Value == value })
	if i < 0 {
		return fluidui.SelectOption{}, false
	}
	return options[i], true
}

func TestGoName(t *testing.T) {
	for text, want := range map[string]string{
		"Save":            "Save",
		"Display name":    "DisplayName",
		"save changes…":   "SaveChanges",
		"e-mail address":  "EMailAddress",
		"3 items":         "Items",
		"saveNow":         "SaveNow",
		"Crème brûlée":    "CrèmeBrûlée",
		"…":               "",
		"123":             "",
		"日本語":             "",
		"  spaced   out ": "SpacedOut",
	} {
		if got := goName(text); got != want {
			t.Errorf("goName(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestSuggestedNamesComeFromTheControl(t *testing.T) {
	e, _, _ := quickFixture(t)
	for _, tc := range []struct {
		node, target string
		event        bool
		kind, want   string
	}{
		{"save", "click", true, "", "Save"},
		{"name", "value", false, viewdoc.KindString, "DisplayName"},
		{"name", "change", true, "", "DisplayNameChanged"},
		{"save", "enabled", false, viewdoc.KindBool, "SaveEnabled"},
		{"save", "label", false, viewdoc.KindString, "SaveLabel"},
	} {
		q := &quickBind{nodeID: tc.node, target: tc.target, event: tc.event, kind: tc.kind}
		if got := e.suggestedName(q); got != tc.want {
			t.Errorf("%s %s: %q, want %q", tc.node, tc.target, got, tc.want)
		}
	}
	// The input's own label is a bool elsewhere, so the suggestion moves on.
	e.manifest.Properties = append(e.manifest.Properties, ViewProperty{Name: "notes.displayName", Type: viewdoc.KindBool})
	if got := e.suggestedName(&quickBind{nodeID: "name", target: "value", kind: viewdoc.KindString}); got != "DisplayName2" {
		t.Fatalf("suggestion = %q", got)
	}
	// Published already means an action, and a string cannot be that.
	e.Document.Node("save").Props["label"] = "Publish"
	if got := e.suggestedName(&quickBind{nodeID: "save", target: "text", kind: viewdoc.KindString}); got != "Publish2" {
		t.Fatalf("suggestion = %q", got)
	}
}

func TestMenuOffersWhatTheControlCanDo(t *testing.T) {
	e, _, _ := quickFixture(t)
	options := e.contextOptions("save")
	if options[0].Label != "On click…" {
		t.Fatalf("first item = %+v", options[0])
	}
	if _, ok := option(options, quickBinding+"label"); !ok {
		t.Fatal("no Bind label")
	}
	if _, ok := option(options, "properties"); !ok {
		t.Fatal("the existing items went")
	}
	if _, ok := option(e.contextOptions("name"), quickBinding+"value"); !ok {
		t.Fatal("no Bind value")
	}
	wired := e.contextOptions("wired")
	click, _ := option(wired, quickEvent+"click")
	if click.Shortcut != "publish" {
		t.Fatalf("mapped action = %+v", click)
	}
	if edit, ok := option(wired, quickCode+"notes.publish"); !ok || edit.Label != "Edit code" {
		t.Fatalf("Edit code = %+v", edit)
	}
	if definition, ok := option(wired, quickDefinition+"notes.caption"); !ok || definition.Label != "Go to definition" {
		t.Fatalf("Go to definition = %+v", definition)
	}
	e.Code = nil
	if _, ok := option(e.contextOptions("wired"), quickCode+"notes.publish"); ok {
		t.Fatal("Edit code without a way to read it")
	}
}

// menuRows is the menu as positions: wiring a control must not move anything in it,
// as one opened near the foot of the window grows upwards.
func menuRows(options []fluidui.SelectOption) []string {
	var rows []string
	for _, o := range options {
		rows = append(rows, o.Label)
	}
	return rows
}

func TestWiringAControlDoesNotMoveItsMenu(t *testing.T) {
	e, _, _ := quickFixture(t)
	before := menuRows(e.contextOptions("save"))
	if edit, _ := option(e.contextOptions("save"), quickCode); !edit.Disabled || edit.Label != "Edit code" {
		t.Fatalf("Edit code with nothing to edit = %+v", edit)
	}
	if definition, _ := option(e.contextOptions("save"), quickDefinition); !definition.Disabled {
		t.Fatalf("Go to definition with nothing bound = %+v", definition)
	}
	if err := e.Document.SetBinding("save", "label", "notes.caption", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	if err := e.Document.SetBinding("save", "enabled", "notes.flag", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	wired := e.contextOptions("save")
	if got := menuRows(wired); !slices.Equal(got, before) {
		t.Fatalf("the menu moved:\n%q\n%q", before, got)
	}
	several, ok := option(wired, quickDefinition)
	if !ok || several.Disabled || len(several.Children) != 2 {
		t.Fatalf("two bindings give %+v", several)
	}
	if several.Children[0].Value != quickDefinition+"notes.caption" {
		t.Fatalf("submenu %+v", several.Children)
	}
}

func TestMenuStaysOutOfPlainProjects(t *testing.T) {
	e := editorFixture(t)
	if options := e.contextOptions("page"); options[0].Value != "properties" {
		t.Fatalf("first item = %+v", options[0])
	}
}

func openFor(t *testing.T, e *Editor, id, action string) {
	t.Helper()
	e.contextAction(id, action)
	e.Tick()
	if !editorInfo(e, quickPopover).Open {
		t.Fatalf("popover did not open; status %s", e.Status)
	}
	if e.focusedWidget().ID != quickCommand+"::input" {
		t.Fatalf("focus = %q", e.focusedWidget().ID)
	}
}

func TestEnterCreatesTheSuggestedAction(t *testing.T) {
	e, code, view := quickFixture(t)
	openFor(t, e, "save", quickEvent+"click")
	state, err := e.UI.CommandState(quickCommand)
	if err != nil {
		t.Fatal(err)
	}
	if state.VisibleIDs[0] != quickNew || state.Selected != quickNew {
		t.Fatalf("New is not first: %+v", state)
	}
	wanted := slices.Index(state.VisibleIDs, quickName+"notes.publish")
	if other := slices.Index(state.VisibleIDs, quickName+"other.load"); wanted < 0 || other < wanted {
		t.Fatalf("own names come first: %v", state.VisibleIDs)
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if want := "action notes.Save"; len(code.calls) == 0 || code.calls[0] != want {
		t.Fatalf("calls = %q", code.calls)
	}
	if events, _ := e.Document.Node("save").Events(); events["click"] != "notes.save" {
		t.Fatalf("events = %v", events)
	}
	if e.manifest == nil || !slices.Contains(e.manifest.Actions, "notes.save") {
		t.Fatal("the manifest was not reread")
	}
	if editorInfo(e, quickPopover).Open {
		t.Fatal("popover stayed open")
	}
	if !strings.Contains(e.Status, "Added notes.Save") {
		t.Fatalf("status = %q", e.Status)
	}
	data, err := os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"click": "notes.save"`) {
		t.Fatalf("the view was not saved:\n%s", data)
	}
	if !e.Document.Undo() {
		t.Fatal("no undo")
	}
	if events, _ := e.Document.Node("save").Events(); len(events) != 0 {
		t.Fatalf("undo left %v", events)
	}
}

// The startup hook is the same gesture as a button: right-click, Enter.
func TestOnLoadIsOfferedOnThePageAndCreatesLoad(t *testing.T) {
	e, code, _ := quickFixture(t)
	options := e.quickOptions("page")
	if !slices.ContainsFunc(options, func(o fluidui.SelectOption) bool { return o.Value == quickEvent+"load" && o.Label == "On load…" }) {
		t.Fatalf("the page's menu is %+v", options)
	}
	if slices.ContainsFunc(e.quickOptions("save"), func(o fluidui.SelectOption) bool { return o.Value == quickEvent+"load" }) {
		t.Fatal("a button offered load")
	}
	e.quickAction("page", quickEvent+"load")
	e.Tick()
	q := e.code.quick
	if q == nil || q.suggested != "Load" {
		t.Fatalf("popover = %+v", q)
	}
	e.quickCommit(q, quickNew)
	if len(code.calls) == 0 || code.calls[0] != "action notes.Load" {
		t.Fatalf("calls = %q", code.calls)
	}
	events, err := e.Document.Node("page").Events()
	if err != nil || events["load"] != "notes.load" {
		t.Fatalf("events = %v %v", events, err)
	}
}

func TestBindNewPicksTheTypeAndTwoWay(t *testing.T) {
	e, code, _ := quickFixture(t)
	openFor(t, e, "name", quickBinding+"value")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if len(code.calls) != 1 || code.calls[0] != "property notes.DisplayName string" {
		t.Fatalf("calls = %q", code.calls)
	}
	bindings, _ := e.Document.Node("name").Bindings()
	if bindings["value"] != (viewdoc.Binding{Source: "notes.displayName", Mode: viewdoc.BindingTwoWay}) {
		t.Fatalf("bindings = %v", bindings)
	}
	openFor(t, e, "save", quickBinding+"enabled")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if code.calls[1] != "property notes.SaveEnabled bool" {
		t.Fatalf("calls = %q", code.calls)
	}
	if bindings, _ := e.Document.Node("save").Bindings(); bindings["enabled"].Mode != viewdoc.BindingOneWay {
		t.Fatalf("bindings = %v", bindings)
	}
}

func TestTypingNamesTheNewOneAndFilters(t *testing.T) {
	e, code, _ := quickFixture(t)
	openFor(t, e, "save", quickEvent+"click")
	e.UI.TextInput("pub")
	state, _ := e.UI.CommandState(quickCommand)
	if len(state.VisibleIDs) != 2 || state.VisibleIDs[0] != quickNew || state.VisibleIDs[1] != quickName+"notes.publish" {
		t.Fatalf("visible = %v", state.VisibleIDs)
	}
	e.UI.TextInput("lish it")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if len(code.calls) == 0 || code.calls[0] != "action notes.PublishIt" {
		t.Fatalf("calls = %q", code.calls)
	}
}

func TestACollisionOffersTheExistingName(t *testing.T) {
	e, code, _ := quickFixture(t)
	e.Document.Node("save").Props["label"] = "Publish"
	openFor(t, e, "save", quickEvent+"click")
	w, _ := e.UI.Lookup(quickCommand)
	if item := w.Command.Items[0]; item.Text != "Use existing" || item.Shortcut != "notes.publish" {
		t.Fatalf("offer = %+v", item)
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if len(code.calls) != 0 {
		t.Fatalf("wrote Go: %q", code.calls)
	}
	if events, _ := e.Document.Node("save").Events(); events["click"] != "notes.publish" {
		t.Fatalf("events = %v", events)
	}
}

func TestANameOfTheWrongKindCannotBeCreated(t *testing.T) {
	e, code, _ := quickFixture(t)
	openFor(t, e, "name", quickBinding+"value")
	e.UI.TextInput("flag")
	w, _ := e.UI.Lookup(quickCommand)
	if item := w.Command.Items[0]; !item.Disabled || !strings.Contains(item.Shortcut, "in use") {
		t.Fatalf("New = %+v", item)
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if len(code.calls) != 0 {
		t.Fatalf("wrote Go: %q", code.calls)
	}
}

func TestARefusalLeavesTheDocumentAndSaysWhy(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.fail = errors.New("views/notes.go:3:1: expected declaration; nothing was written")
	openFor(t, e, "save", quickEvent+"click")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if events, _ := e.Document.Node("save").Events(); len(events) != 0 {
		t.Fatalf("events = %v", events)
	}
	if !editorInfo(e, quickPopover).Open {
		t.Fatal("the reason went with the popover")
	}
	if got := editorInfo(e, quickNote).Text; got != code.fail.Error() {
		t.Fatalf("note = %q", got)
	}
	if e.Document.Dirty() {
		t.Fatal("the document changed")
	}
}

func TestMappedShowsAndClears(t *testing.T) {
	e, _, _ := quickFixture(t)
	openFor(t, e, "wired", quickEvent+"click")
	if got := editorInfo(e, quickNote).Text; got != "Now notes.publish" {
		t.Fatalf("note = %q", got)
	}
	if err := e.UI.SetCommandSelected(quickCommand, quickClear); err != nil {
		t.Fatal(err)
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if events, _ := e.Document.Node("wired").Events(); len(events) != 0 {
		t.Fatalf("events = %v", events)
	}
}

func TestInspectorDropdownsOfferNew(t *testing.T) {
	e, code, _ := quickFixture(t)
	e.selectNode("save")
	e.Tick()
	w, ok := e.UI.Lookup("inspector:event:click")
	if !ok {
		t.Fatal("no event row")
	}
	if w.Options[0].Value != newChoice || w.Options[0].Label != "New…" {
		t.Fatalf("options = %+v", w.Options)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Change, Value: newChoice})
	e.Tick()
	if events, _ := e.Document.Node("save").Events(); len(events) != 0 {
		t.Fatalf("events = %v", events)
	}
	if !editorInfo(e, quickPopover).Open {
		t.Fatal("popover did not open")
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if len(code.calls) == 0 || code.calls[0] != "action notes.Save" {
		t.Fatalf("calls = %q", code.calls)
	}
	e.Code = nil
	e.inspectorDirty = true
	e.Tick()
	w, _ = e.UI.Lookup("inspector:event:click")
	if w.Options[0].Value == newChoice {
		t.Fatal("New with no way to write Go")
	}
}

func TestGoToDefinitionOpensTheField(t *testing.T) {
	e, code, _ := quickFixture(t)
	e.contextAction("wired", quickDefinition+"notes.caption")
	waitOpened(t, e)
	if len(code.opened) != 1 || code.opened[0].Line != 9 {
		t.Fatalf("opened = %+v", code.opened)
	}
}

func TestEditCodeReadsWritesAndChecks(t *testing.T) {
	e, code, _ := quickFixture(t)
	e.contextAction("wired", quickCode+"notes.publish")
	e.Tick()
	source, ok := e.UI.Lookup(codeSource)
	if !ok {
		t.Fatalf("no panel; status %s", e.Status)
	}
	if !strings.Contains(source.Text, "\n    return nil\n") {
		t.Fatalf("source = %q", source.Text)
	}
	if e.focusedWidget().ID != codeSource {
		t.Fatalf("focus = %q", e.focusedWidget().ID)
	}
	e.UI.TextInput(`n.Title.Set("x")`)
	if !strings.Contains(source.Text, "    n.Title.Set(\"x\")return nil") {
		t.Fatalf("typing went elsewhere: %q", source.Text)
	}
	e.UI.KeyDown(fluidui.Key("s"), false) // no modifier: a letter, not Save
	if len(code.calls) != 1 {
		t.Fatalf("calls = %q", code.calls)
	}
	if !e.codeKey(fluidui.KeyS, fluidui.Modifiers{Meta: true}) {
		t.Fatal("Cmd+S went past the panel")
	}
	if got := code.calls[len(code.calls)-1]; got != "write notes.publish h1" {
		t.Fatalf("calls = %q", code.calls)
	}
	<-code.checks
	if !strings.Contains(e.Status, "compiling") {
		t.Fatalf("status = %q", e.Status)
	}
	if e.code.dirty() {
		t.Fatal("saved text reads as unsaved")
	}
	e.saveCode()
	if got := code.calls[len(code.calls)-1]; got != "write notes.publish h1+" {
		t.Fatalf("the new hash was not kept: %q", code.calls)
	}
}

func TestARefusedSaveKeepsTheTextAndSaysWhy(t *testing.T) {
	e, code, _ := quickFixture(t)
	e.openCode("notes.publish")
	e.Tick()
	e.UI.TextInput("if {")
	text := e.widgets[codeSource].Text
	code.fail = errors.New("views/notes.go:14:5: missing condition; nothing was written")
	e.saveCode()
	if e.widgets[codeSource].Text != text {
		t.Fatal("the text changed")
	}
	if e.codeMessageText() != code.fail.Error() || e.Status != "Code not saved: "+code.fail.Error() {
		t.Fatalf("message = %q, status = %q", e.codeMessageText(), e.Status)
	}
	if e.focusedWidget().ID != codeSource {
		t.Fatal("focus left the text")
	}
}

func TestAMethodThatCannotBeFoundIsReported(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.fail = errors.New("Notes has no method Publish in views")
	e.openCode("notes.publish")
	if e.code.panel != nil || e.Status != code.fail.Error() {
		t.Fatalf("panel = %+v, status = %q", e.code.panel, e.Status)
	}
}

func TestCloseAsksBeforeDiscarding(t *testing.T) {
	e, _, _ := quickFixture(t)
	full, _ := e.UI.Bounds("editor:canvas-scroll")
	e.openCode("notes.publish")
	e.Tick()
	e.UI.TextInput("x")
	e.code.requestClose()
	if e.code.panel == nil || !strings.Contains(e.codeMessageText(), "unsaved") {
		t.Fatalf("message = %q", e.codeMessageText())
	}
	e.code.requestClose()
	e.Tick()
	if e.code.panel != nil {
		t.Fatal("still open")
	}
	if _, ok := e.UI.Lookup(codeSource); ok {
		t.Fatal("the widgets stayed")
	}
	if canvas, _ := e.UI.Bounds("editor:canvas-scroll"); canvas.H != full.H {
		t.Fatalf("the canvas did not recover: %+v, was %+v", canvas, full)
	}
}

func TestOwnEditsDoNotReadAsOutsideChanges(t *testing.T) {
	e, code, _ := quickFixture(t)
	e.openCode("notes.publish")
	e.Tick()
	code.method.Hash = "h2" // adding a property changes the file
	openFor(t, e, "name", quickBinding+"value")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if got := e.code.panel.method.Hash; got != "h2" {
		t.Fatalf("hash = %q", got)
	}
}

func TestCodeKeysIndent(t *testing.T) {
	e, _, _ := quickFixture(t)
	e.openCode("notes.publish")
	e.Tick()
	if !e.codeKey(fluidui.KeyTab, fluidui.Modifiers{}) {
		t.Fatal("Tab left the field")
	}
	if !strings.Contains(e.widgets[codeSource].Text, "\n        return nil") {
		t.Fatalf("source = %q", e.widgets[codeSource].Text)
	}
}

func TestNextIndent(t *testing.T) {
	text := "func x() {\n    if y {\n        z()"
	for caret, want := range map[int]string{
		len("func x() {"):             "    ",
		len("func x() {\n    if y {"): "        ",
		len(text):                     "        ",
		0:                             "",
	} {
		if got := nextIndent(text, caret); got != want {
			t.Errorf("caret %d: %q, want %q", caret, got, want)
		}
	}
}

func TestNextIndentKeepsTabs(t *testing.T) {
	text := "x := `\n\t\ta\n\tb {"
	for caret, want := range map[int]string{
		len("x := `\n\t\ta"): "\t\t",
		len(text):            "\t" + codeIndent,
	} {
		if got := nextIndent(text, caret); got != want {
			t.Errorf("caret %d: %q, want %q", caret, got, want)
		}
	}
}

func TestShownSourceLeavesStringsAlone(t *testing.T) {
	source := "func x() {\n\ty := `a\n\tb`\n\tz := \"\t\"\n\t// note\tthing\n}"
	want := "func x() {\n    y := `a\n\tb`\n    z := \"\t\"\n    // note    thing\n}"
	if got := shownSource(source); got != want {
		t.Fatalf("got %q", got)
	}
	if got := shownSource("func x() {\n\t`open"); got != "func x() {\n    `open" {
		t.Fatalf("an unfinished string lost its text: %q", got)
	}
}

func TestFirstBodyPositionIsInsideTheBody(t *testing.T) {
	source := "// Save {\n// runs.\nfunc (m *N) Save() error {\n    return nil\n}"
	if got := source[:firstBodyPosition(source)]; !strings.HasSuffix(got, "error {\n    ") {
		t.Fatalf("got %q", got)
	}
}

func TestSwitchingViewsClosesThePanel(t *testing.T) {
	e, _, view := quickFixture(t)
	e.openCode("notes.publish")
	e.Tick()
	e.SetPath(filepath.Join(filepath.Dir(view), "other"+viewdoc.ViewFileSuffix))
	e.Tick()
	if e.code.panel != nil {
		t.Fatal("the panel outlived its view")
	}
}

func TestEnterInTheMiddleOfAnIndentedLineKeepsTheIndent(t *testing.T) {
	e, _, _ := quickFixture(t)
	e.openCode("notes.publish")
	e.Tick()
	text := e.widgets[codeSource].Text
	at := strings.Index(text, "    return nil") + len("    ret")
	if at < len("    ret") {
		t.Fatalf("source = %q", text)
	}
	if err := e.UI.Focus(codeSource); err != nil {
		t.Fatal(err)
	}
	if err := e.UI.SetSelection(codeSource, len([]rune(text[:at])), len([]rune(text[:at]))); err != nil {
		t.Fatal(err)
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	if got := e.widgets[codeSource].Text; !strings.Contains(got, "    ret\n    urn nil") {
		t.Fatalf("source = %q", got)
	}
}
