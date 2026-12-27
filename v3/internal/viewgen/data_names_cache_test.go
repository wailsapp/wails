package viewgen

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// namesProject is lineProject with four more objects, each with a computed value, and
// twenty views, each naming the fields of one of the six objects in every place a
// view can.
func namesProject(t *testing.T) string {
	t.Helper()
	dir := lineProject(t)
	objects := []string{"line", "order", "task", "invoice", "contact", "product"}
	for _, name := range objects[2:] {
		if _, err := NewObject(dir, name, []FieldSpec{{Name: "Name", Type: "string"}, {Name: "Qty", Type: "int"}, {Name: "Price", Type: "float64"}}); err != nil {
			t.Fatal(err)
		}
		if _, err := UpdateObject(dir, name, func(object *dataobject.Object) error {
			return ApplyComputed(object, "Total", "qty * price", nil)
		}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 20 {
		object := objects[i%len(objects)]
		view := strings.ReplaceAll(linesView, `"object": "line"`, `"object": "`+object+`"`)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("view%02d.view.json", i)), []byte(view), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// An index finds, for every field and computed value of every object, what NameUses
// finds.
func TestANameIndexFindsWhatNameUsesFinds(t *testing.T) {
	dir := namesProject(t)
	objects, err := readObjects(dir)
	if err != nil {
		t.Fatal(err)
	}
	index := NewNameIndex(dir)
	asked := 0
	for _, object := range objects {
		var names []string
		for _, field := range object.Fields {
			names = append(names, field.ID, field.Name)
		}
		for _, value := range object.Computed {
			names = append(names, value.ID)
		}
		for _, name := range append(names, "nothing") {
			want, wantErr := NameUses(dir, object, name)
			got, gotErr := index.Uses(object, name)
			if !reflect.DeepEqual(got, want) || fmt.Sprint(gotErr) != fmt.Sprint(wantErr) {
				t.Fatalf("%s %s: the index found %v (%v), NameUses %v (%v)", object.Name, name, got, gotErr, want, wantErr)
			}
			if len(want) > 0 {
				asked++
			}
		}
	}
	if asked < 12 {
		t.Fatalf("only %d names are used anywhere", asked)
	}
}

// An index reads the views and data files once, when it is first asked: it is a
// snapshot of the project, for the build of one page.
func TestANameIndexReadsTheProjectOnce(t *testing.T) {
	dir := lineProject(t)
	objects, err := readObjects(dir)
	if err != nil {
		t.Fatal(err)
	}
	object := objects[slices.IndexFunc(objects, func(o *dataobject.Object) bool { return strings.EqualFold(o.Name, "line") })]
	index := NewNameIndex(dir)
	before, err := index.Uses(object, "Qty")
	if err != nil || len(before) == 0 {
		t.Fatalf("the index found %v (%v)", before, err)
	}
	if err := os.Remove(filepath.Join(dir, "lines.view.json")); err != nil {
		t.Fatal(err)
	}
	if now, _ := NameUses(dir, object, "Qty"); reflect.DeepEqual(now, before) {
		t.Fatal("taking the view away changed nothing")
	}
	if again, err := index.Uses(object, "Qty"); err != nil || !reflect.DeepEqual(again, before) {
		t.Fatalf("the index read the project again: %v (%v)", again, err)
	}
}
