package constructor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func projectFilesFixture(t *testing.T) (*Editor, *fakeCode, string) {
	t.Helper()
	e, code, view := quickFixture(t)
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	return e, code, filepath.Dir(view)
}

func pressNew(t *testing.T, e *Editor, kind string) {
	t.Helper()
	button, ok := e.UI.Lookup("settings:new-" + kind)
	if !ok {
		t.Fatalf("no New %s; status %q", kind, e.Status)
	}
	button.OnEvent(fluidui.Event{Type: fluidui.Click, ID: button.ID})
	e.Tick()
	if dialog, _ := e.UI.Lookup(newFileDialog); !dialog.Open || dialog.Text != "New "+kind {
		t.Fatalf("dialog open=%v title=%q", dialog.Open, dialog.Text)
	}
}

func createNamed(t *testing.T, e *Editor, name string) {
	t.Helper()
	field, _ := e.UI.Lookup(newFileName)
	field.Text = name
	field.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: field.ID, Value: name})
	e.Tick()
}

func TestNewThemeOpensForEditingAndIsOffered(t *testing.T) {
	e, _, _ := projectFilesFixture(t)
	pressNew(t, e, NewThemeFile)
	createNamed(t, e, "brand")
	if _, ok := e.UI.Lookup(fileSource); !ok {
		t.Fatalf("the file did not open; status %q", e.Status)
	}
	family, _ := e.UI.Lookup("settings:family")
	if !strings.Contains(fmt.Sprint(family.Options), "brand") {
		t.Fatalf("Look offers %v", family.Options)
	}
}

func TestNewViewSwitchesToIt(t *testing.T) {
	e, _, dir := projectFilesFixture(t)
	pressNew(t, e, NewViewFile)
	createNamed(t, e, "settings")
	e.Tick()
	if want := filepath.Join(dir, "settings"+viewdoc.ViewFileSuffix); e.Path != want {
		t.Fatalf("open file = %q, want %q", e.Path, want)
	}
}

func TestARefusedNameStaysInTheDialogAndSaysWhy(t *testing.T) {
	e, code, _ := projectFilesFixture(t)
	pressNew(t, e, NewThemeFile)
	code.fail = errors.New(`"Bad" must be lowercase words joined by hyphens, such as stat-tile`)
	createNamed(t, e, "Bad")
	if dialog, _ := e.UI.Lookup(newFileDialog); !dialog.Open {
		t.Fatal("the dialog closed")
	}
	if got := e.widgets[newFileNote].Text; !strings.Contains(got, "must be lowercase") {
		t.Fatalf("note = %q", got)
	}
}

func TestProjectTabListsWhatCanBeEdited(t *testing.T) {
	e, _, dir := projectFilesFixture(t)
	path := filepath.Join(dir, viewdoc.ComponentsDir, "tile"+viewdoc.ComponentExtension)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version": 1, "root": {"id": "card", "type": "card"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	e.inspectorDirty = true
	e.Tick()
	button, ok := e.UI.Lookup("settings:edit:tile" + viewdoc.ComponentExtension)
	if !ok {
		t.Fatal("no Edit button")
	}
	button.OnEvent(fluidui.Event{Type: fluidui.Click, ID: button.ID})
	e.Tick()
	if e.component == nil || e.component.path != path {
		t.Fatalf("component = %+v, status %q", e.component, e.Status)
	}
}

// openedComponent has a component file open as text, which is where a file the Component
// Editor cannot show goes.
func openedComponent(t *testing.T) (*Editor, string) {
	t.Helper()
	e, _, dir := projectFilesFixture(t)
	path := filepath.Join(dir, viewdoc.ComponentsDir, "stat-tile"+viewdoc.ComponentExtension)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version": 1, "root": {"id": "card", "type": "card"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	e.openDataFile(path)
	e.Tick()
	if e.data.panel == nil {
		t.Fatalf("nothing opened; status %q", e.Status)
	}
	return e, e.data.panel.path
}

func TestSavingAComponentChecksItWithTheLoader(t *testing.T) {
	e, path := openedComponent(t)
	before, _ := os.ReadFile(path)
	source := e.widgets[fileSource]
	source.Text = `{"version": 1, "root": {"id": "card", "type": "card", "props": {"text": "{nope}"}}}`
	e.saveFile()
	if got := e.widgets[fileMessage].Text; !strings.Contains(got, "{nope}") {
		t.Fatalf("message = %q", got)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("a file that would not load was written")
	}
	source.Text = `{"version": 1, "label": "Better", "root": {"id": "card", "type": "card"}}`
	e.saveFile()
	if got := e.widgets[fileMessage].Text; got != "" {
		t.Fatalf("message = %q", got)
	}
	if after, _ := os.ReadFile(path); string(after) != source.Text {
		t.Fatalf("file = %s", after)
	}
}

func TestSavingAThemeChecksItWithTheLoader(t *testing.T) {
	e, _, _ := projectFilesFixture(t)
	pressNew(t, e, NewThemeFile)
	createNamed(t, e, "brand")
	e.widgets[fileSource].Text = `{"extends": "australis", "tokens": {"primry": "#000000"}}`
	e.saveFile()
	if got := e.widgets[fileMessage].Text; !strings.Contains(got, "primry") {
		t.Fatalf("message = %q", got)
	}
}

func TestSavingWarnsOnceAboutAFileChangedOnDisk(t *testing.T) {
	e, path := openedComponent(t)
	theirs := `{"version": 1, "label": "Theirs", "root": {"id": "card", "type": "card"}}`
	if err := os.WriteFile(path, []byte(theirs), 0o644); err != nil {
		t.Fatal(err)
	}
	mine := `{"version": 1, "label": "Mine", "root": {"id": "card", "type": "card"}}`
	e.widgets[fileSource].Text = mine
	e.saveFile()
	if data, _ := os.ReadFile(path); string(data) != theirs {
		t.Fatal("replaced without warning")
	}
	e.saveFile()
	if data, _ := os.ReadFile(path); string(data) != mine {
		t.Fatal("the second Save did not replace it")
	}
}

func TestClosingAsksBeforeDiscardingAFile(t *testing.T) {
	e, _ := openedComponent(t)
	e.widgets[fileSource].Text = "changed"
	e.requestCloseFile()
	if e.data.panel == nil {
		t.Fatal("closed without warning")
	}
	e.requestCloseFile()
	if e.data.panel != nil {
		t.Fatal("the second Close did not close")
	}
	if _, ok := e.UI.Lookup(fileSource); ok {
		t.Fatal("the field stayed")
	}
}

func TestNextFileIndent(t *testing.T) {
	for text, want := range map[string]string{"": "", "  a": "  ", "  a {": "    ", "[": "  ", "x\n    y": "    "} {
		if got := nextFileIndent(text, len([]rune(text))); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

func TestClickOffersOtherViewsAndLoadDoesNot(t *testing.T) {
	e, _, dir := projectFilesFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "settings"+viewdoc.ViewFileSuffix), []byte(fmt.Sprintf(quickViewNamed, "settings")), 0o644); err != nil {
		t.Fatal(err)
	}
	click := e.quickNames(&quickBind{event: true, target: "click"})
	if !slices.Contains(click, "open:settings") || slices.Contains(click, "open:notes") {
		t.Fatalf("click offers %q", click)
	}
	if load := e.quickNames(&quickBind{event: true, target: "load"}); slices.Contains(load, "open:settings") {
		t.Fatalf("load offers %q", load)
	}
	node := e.Document.Node("save")
	if err := e.Document.SetEvent("save", "click", "open:settings"); err != nil {
		t.Fatal(err)
	}
	node = e.Document.Node("save")
	if issues := bindingIssues(node, e.manifest, e.viewNames(), false); len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	if err := e.Document.SetEvent("save", "click", "open:nowhere"); err != nil {
		t.Fatal(err)
	}
	if issues := bindingIssues(e.Document.Node("save"), e.manifest, e.viewNames(), false); len(issues) != 1 || !strings.Contains(issues[0].Message, "nowhere") {
		t.Fatalf("issues = %+v", issues)
	}
	for _, option := range e.quickOptions("save") {
		if option.Value == quickCode+"open:nowhere" {
			t.Fatal("offered code for a built-in action")
		}
	}
}
