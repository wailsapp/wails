package constructor

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// Every preset an object's fields suggest is one the app's own code accepts, so none
// is kept out of the menu for being wrong.
func TestEveryComputedPresetIsAValidExpression(t *testing.T) {
	object := dataobject.New("booking")
	for _, field := range [][2]string{{"Qty", "int"}, {"Hours", "float64"}, {"Price", "float64"}, {"Rate", "float64"}, {"DueOn", "time"},
		{"DueAt", "time"}, {"BornOn", "time"}, {"JoinedOn", "time"}, {"CreatedAt", "time"}, {"EndsOn", "time"}} {
		if _, _, err := object.AddField(field[0], field[1]); err != nil {
			t.Fatal(err)
		}
	}
	presets := viewgen.ComputedPresets(object)
	if len(presets) < 8 {
		t.Fatalf("only %d presets for a booking: %v", len(presets), presets)
	}
	for _, preset := range presets {
		if problem := computedProblem(object, "", preset.Expression); problem != "" {
			t.Errorf("%s (%s): %s", preset.Label, preset.Expression, problem)
		}
	}
}

// Choosing a suggested computed value adds it with its label, as the command would,
// as one step, and it is offered no more.
func TestTheDataTabAddsASuggestedComputedValue(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "line", []viewgen.FieldSpec{{Name: "Qty", Type: "int"}, {Name: "Price", Type: "float64"}, {Name: "DueOn", Type: "time"}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	before := folderState(t, views)
	menu, ok := e.UI.Lookup("data:object:line:computed-preset")
	if !ok {
		t.Fatal("no suggested computed values")
	}
	if len(menu.Options) != 3 || menu.Options[0].Label != "Total (Qty × price)" || menu.Options[0].Detail != "round(qty * price, 2)" {
		t.Fatalf("the menu offers %+v", menu.Options)
	}
	chooseOption(t, e, "data:object:line:computed-preset", "Total")
	line := readObject(t, views, "line")
	if len(line.Computed) != 1 || line.Computed[0].Name != "Total" || line.Computed[0].Expr != "round(qty * price, 2)" || line.Computed[0].Label != "Total (Qty × price)" {
		t.Fatalf("the preset was not added: %+v; status %q", line.Computed, e.Status)
	}
	label := "Total (Qty × price)"
	mustChange(t)(viewgen.UpdateObject(cli, "line", func(object *dataobject.Object) error {
		return viewgen.ApplyComputed(object, "Total", "round(qty * price, 2)", &label)
	}))
	sameFolders(t, "a suggested computed value", views, cli)
	checkData(t, views)
	if menu, _ := e.UI.Lookup("data:object:line:computed-preset"); len(menu.Options) != 2 {
		t.Fatalf("an added preset is still offered: %+v", menu.Options)
	}
	undoStep(t, e)
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("undo did not take the preset away; status %q", e.Status)
	}
}

// The Data tab offers the totals the records that refer to an object suggest, as
// agents are offered them: a class with bookings is offered its places left and its
// booked bookings, and each compiles among the project's objects.
func TestTheDataTabOffersTotalsOfTheRecordsThatReferToAnObject(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "class", []viewgen.FieldSpec{{Name: "Title", Type: "string"}, {Name: "Capacity", Type: "int"}}))
	mustChange(t)(viewgen.NewObject(views, "booking", []viewgen.FieldSpec{{Name: "Class", Type: "string"}, {Name: "Status", Type: "string"}}))
	mustChange(t)(viewgen.UpdateObject(views, "booking", func(object *dataobject.Object) error {
		class, _ := object.Field("Class")
		class.References = "class"
		status, _ := object.Field("Status")
		status.Choices = []string{"Booked", "Cancelled"}
		return nil
	}))
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	if !e.dataObjects.open["class"] {
		pressWidget(t, e, "data:object:class")
	}
	menu, ok := e.UI.Lookup("data:object:class:computed-preset")
	if !ok {
		t.Fatal("a class is offered no computed values")
	}
	offered := map[string]string{}
	for _, option := range menu.Options {
		offered[option.Detail] = option.Label
	}
	for detail, label := range map[string]string{
		"capacity - count(bookings where status = 'Booked')": "Places left",
		"count(bookings where status = 'Booked')":            "Booked bookings",
	} {
		if offered[detail] != label {
			t.Errorf("the Data tab does not offer %s as %q: %v", detail, label, offered)
		}
	}
}
