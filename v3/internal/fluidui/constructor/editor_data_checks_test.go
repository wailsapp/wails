package constructor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// What a field's value may be is set in the Data tab, written as wails3 edit data
// set-field writes it, and taken away again by emptying its box.
func TestTheDataTabSetsWhatAFieldsValueMayBe(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "task", []viewgen.FieldSpec{{Name: "Title", Type: "string"}, {Name: "Status", Type: "string"}, {Name: "Hours", Type: "int"}, {Name: "Code", Type: "string"}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	before := folderState(t, views)
	for _, id := range []string{"status", "title", "hours", "code"} {
		pressWidget(t, e, "data:object:task:field:"+id)
	}
	if problem := typeText(t, e, "data:object:task:field:status:checks:choices", "Open, Done, open"); problem != "open is there twice" {
		t.Fatalf("a choice given twice says %q", problem)
	}
	commitText(t, e, "data:object:task:field:status:checks:choices", "Open, Doing, Done")
	commitText(t, e, "data:object:task:field:title:checks:maxLength", "80")
	if problem := typeText(t, e, "data:object:task:field:hours:checks:min", "1.5"); problem == "" {
		t.Fatal("a fraction for an int field's bound says nothing")
	}
	if problem := typeText(t, e, "data:object:task:field:hours:checks:max", "lots"); problem == "" {
		t.Fatal("a bound that isn't a number says nothing")
	}
	commitText(t, e, "data:object:task:field:hours:checks:min", "0")
	commitText(t, e, "data:object:task:field:hours:checks:max", "40")
	flip(t, e, "data:object:task:field:code:checks:unique", true)

	object := readObject(t, views, "task")
	status, _ := object.Field("status")
	title, _ := object.Field("title")
	hours, _ := object.Field("hours")
	code, _ := object.Field("code")
	switch {
	case !slices.Equal(status.Choices, []string{"Open", "Doing", "Done"}):
		t.Fatalf("choices not written: %+v; status %q", status, e.Status)
	case title.MaxLength == nil || *title.MaxLength != 80:
		t.Fatalf("maxLength not written: %+v", title)
	case hours.Min == nil || *hours.Min != 0 || hours.Max == nil || *hours.Max != 40:
		t.Fatalf("bounds not written: %+v", hours)
	case !code.Unique:
		t.Fatalf("unique not written: %+v", code)
	}

	// The command's code writes the same bytes for the same settings.
	choices, length, low, high, unique := []string{"Open", "Doing", "Done"}, 80, 0.0, 40.0, true
	for _, change := range []struct {
		field    string
		settings viewgen.FieldSettings
	}{
		{"status", viewgen.FieldSettings{Choices: &choices}},
		{"title", viewgen.FieldSettings{MaxLength: &length}},
		{"hours", viewgen.FieldSettings{Min: &low}},
		{"hours", viewgen.FieldSettings{Max: &high}},
		{"code", viewgen.FieldSettings{Unique: &unique}},
	} {
		mustChange(t)(viewgen.UpdateObject(cli, "task", func(object *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(object, change.field, change.settings)
		}))
	}
	sameFolders(t, "value settings", views, cli)
	sameAsWriter(t, views, "task")
	checkData(t, views)

	// An empty box takes its setting away.
	commitText(t, e, "data:object:task:field:status:checks:choices", "")
	commitText(t, e, "data:object:task:field:hours:checks:max", "")
	object = readObject(t, views, "task")
	status, _ = object.Field("status")
	hours, _ = object.Field("hours")
	if status.Choices != nil || hours.Max != nil || hours.Min == nil {
		t.Fatalf("emptying a box did not take only its setting away: %+v %+v", status, hours)
	}
	for range 7 {
		undoStep(t, e)
	}
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("seven undos did not take the settings back; status %q", e.Status)
	}
}

// A setting no record could meet is refused, as the command refuses it, and nothing is
// written.
func TestTheDataTabRefusesBoundsNoValueMeets(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "booking", []viewgen.FieldSpec{{Name: "Places", Type: "int"}}))
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	pressWidget(t, e, "data:object:booking:field:places")
	commitText(t, e, "data:object:booking:field:places:checks:min", "10")
	before := folderState(t, views)
	commitText(t, e, "data:object:booking:field:places:checks:max", "5")
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatal("a maximum below the minimum was written")
	}
	if e.Status == "" {
		t.Fatal("the refusal says nothing")
	}
}

// Only the settings that mean something for a field's type are offered.
func TestTheDataTabOffersOnlyTheChecksAFieldCanHave(t *testing.T) {
	skipSlow(t)
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "item", []viewgen.FieldSpec{{Name: "Name", Type: "string"}, {Name: "Price", Type: "float64"}, {Name: "Sold", Type: "bool"}}))
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	for _, id := range []string{"name", "price", "sold", "id"} {
		pressWidget(t, e, "data:object:item:field:"+id)
	}
	for id, want := range map[string]bool{
		"name:checks:choices":   true,
		"name:checks:maxLength": true,
		"name:checks:min":       false,
		"price:checks:min":      true,
		"price:checks:choices":  false,
		"price:checks:unique":   true,
		"sold:checks:unique":    false,
		"id:checks:unique":      false, // the key is unique already
	} {
		if _, shown := e.UI.Lookup("data:object:item:field:" + id); shown != want {
			t.Errorf("%s shown %v, want %v", id, shown, want)
		}
	}
}
