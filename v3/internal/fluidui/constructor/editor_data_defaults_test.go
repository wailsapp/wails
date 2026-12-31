package constructor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// What a new record starts with can be chosen as well as typed: now or today for a
// time, each of a field's choices, yes or no. Choosing writes what the command
// writes, as one step, and the menu then shows the choice.
func TestTheDataTabOffersWhatAFieldCanStartAs(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "task", []viewgen.FieldSpec{{Name: "Title", Type: "string"}, {Name: "Stage", Type: "string"},
		{Name: "DueOn", Type: "time"}, {Name: "Done", Type: "bool"}, {Name: "Hours", Type: "int"}}))
	choices := []string{"To do", "Doing", "Done"}
	mustChange(t)(viewgen.UpdateObject(views, "task", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "stage", viewgen.FieldSettings{Choices: &choices})
	}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	before := folderState(t, views)
	const stage = "data:object:task:field:stage:fill:default-of"
	pressWidget(t, e, "data:object:task:field:stage")
	menu, ok := e.UI.Lookup(stage)
	if !ok {
		t.Fatalf("a field with choices offers nothing to start as; status %q", e.Status)
	}
	var labels []string
	for _, option := range menu.Options {
		labels = append(labels, option.Label)
	}
	if want := []string{"Now", "Today", "To do", "Doing", "Done"}; !slices.Equal(labels, want) {
		t.Fatalf("a choice field can start as %v, want %v", labels, want)
	}
	chooseOption(t, e, stage, "To do")
	todo := "To do"
	mustChange(t)(viewgen.UpdateObject(cli, "task", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "stage", viewgen.FieldSettings{Default: &todo})
	}))
	sameFolders(t, "a chosen default", views, cli)
	if menu, _ := e.UI.Lookup(stage); menu.Choice != "To do" {
		t.Fatalf("the menu shows %q", menu.Choice)
	}
	if input, _ := e.UI.Lookup("data:object:task:field:stage:fill:default"); input.Text != "To do" {
		t.Fatalf("the typed default reads %q", input.Text)
	}
	pressWidget(t, e, "data:object:task:field:done")
	if menu, _ := e.UI.Lookup("data:object:task:field:done:fill:default-of"); len(menu.Options) != 2 || menu.Options[0].Label != "Yes" {
		t.Fatalf("a yes or no field offers %+v", menu.Options)
	}
	if options := dataDefaultOptions(dataobject.Field{Type: "string", Choices: []string{"Now", "today", "Later"}}); len(options) != 3 || options[2].Value != "Later" {
		t.Fatalf("a choice spelt now or today is offered twice: %+v", options)
	}
	pressWidget(t, e, "data:object:task:field:hours")
	if _, ok := e.UI.Lookup("data:object:task:field:hours:fill:default-of"); ok {
		t.Fatal("a number offers values to start as")
	}
	checkData(t, views)
	undoStep(t, e)
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("undo did not take the chosen default away; status %q", e.Status)
	}
}
