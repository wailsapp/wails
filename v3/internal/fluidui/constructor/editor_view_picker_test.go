package constructor

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (f *followed) pickLastChoice() {
	f.t.Helper()
	f.e.Tick()
	editorClick(f.t, f.e, "editor:window")
	f.e.UI.KeyDown(fluidui.KeyEnd, false)
	f.e.UI.KeyDown(fluidui.KeyEnter, false)
	f.e.Tick()
}

func TestPickerListsTheOtherViews(t *testing.T) {
	f := followProject(t)
	f.write("billing"+viewdoc.ViewFileSuffix, theirView("Billing"))
	f.settle()
	options := f.e.widgets["editor:window"].Options
	windows := len(f.e.Document.Project.Windows)
	if len(options) != windows+1 || options[0].Value != "main" || options[windows].Label != "billing"+viewdoc.ViewFileSuffix {
		t.Fatalf("options %+v", options)
	}
}

func TestPickerSwitchesView(t *testing.T) {
	f := followProject(t)
	billing := filepath.Join(f.directory, "billing"+viewdoc.ViewFileSuffix)
	f.write("billing"+viewdoc.ViewFileSuffix, theirView("Billing"))
	f.settle()
	f.pickLastChoice()
	if f.e.Path != billing || f.e.Document.Node("title").Props["text"] != "Billing" {
		t.Fatalf("open %s, title %v", f.e.Path, f.e.Document.Node("title").Props["text"])
	}
	options := f.e.widgets["editor:window"].Options
	if last := options[len(options)-1]; last.Label != "stats"+viewdoc.ViewFileSuffix {
		t.Fatalf("the view just left is not offered: %+v", options)
	}
}

func TestPickerAsksAboutUnsavedChanges(t *testing.T) {
	f := followProject(t)
	f.write("billing"+viewdoc.ViewFileSuffix, theirView("Billing"))
	f.settle()
	f.edit()
	f.pickLastChoice()
	if f.e.Path != f.view || !f.e.widgets["editor:dirty-dialog"].Open {
		t.Fatalf("open %s, dialog %v", f.e.Path, f.e.widgets["editor:dirty-dialog"].Open)
	}
	f.e.resolvePendingOpen("cancel")
	f.e.Tick()
	if f.e.Path != f.view || f.e.widgets["editor:window"].Choice != f.e.Document.WindowID {
		t.Fatalf("Cancel left open %s, picker on %q", f.e.Path, f.e.widgets["editor:window"].Choice)
	}
}

func TestConstructorProjectsListNoViews(t *testing.T) {
	f := followProject(t)
	f.write("billing"+viewdoc.ViewFileSuffix, theirView("Billing"))
	f.e.SetPath(filepath.Join(f.directory, "constructor.json"))
	if got := len(f.e.widgets["editor:window"].Options); got != len(f.e.Document.Project.Windows) {
		t.Fatalf("a project file offers views: %d options", got)
	}
}

func TestPickerIsOnlyAChoiceWhenThereIsOne(t *testing.T) {
	e := editorFixture(t)
	picker := e.widgets["editor:window"]
	if len(e.Document.Project.Windows) != 1 {
		t.Fatalf("fixture has %d windows", len(e.Document.Project.Windows))
	}
	e.refreshPicker()
	if picker.Kind != fluidui.TextKind || picker.Text == "" {
		t.Fatalf("one window: kind %v, text %q", picker.Kind, picker.Text)
	}
	e.Document.Project.Windows = append(e.Document.Project.Windows, &viewdoc.Window{ID: "second", Title: "Second"})
	e.refreshPicker()
	if picker.Kind != fluidui.SelectKind || picker.Text != "" || len(picker.Options) != 2 {
		t.Fatalf("two windows: kind %v, text %q, %d options", picker.Kind, picker.Text, len(picker.Options))
	}
}
