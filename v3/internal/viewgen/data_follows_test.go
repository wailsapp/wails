package viewgen

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// ordersCopy is a copy of the orders slice's views folder, whose orderLines data-source
// follows its orders: the lines of the order chosen.
func ordersCopy(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "views")
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "pkg", "fluidui", "view", "datasource", "testdata", "orders", "views"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A data-source that follows another says so to the shipped app's Connect, and sync
// refuses one that follows no other data-source of its window, or whose object has no
// field, or two, that references the other's object, saying which to name.
func TestSyncCarriesWhatADataSourceFollows(t *testing.T) {
	dir := ordersCopy(t)
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	want := `dataObjects.Connect("orderLines", "line", datasource.Options{Order: []string{"product"}, Follows: "orders"})`
	if generated := readText(t, filepath.Join(dir, GeneratedFile)); !strings.Contains(generated, want) {
		t.Fatalf("%s not in\n%s", want, generated)
	}
	view := filepath.Join(dir, "orders.view.json")
	original := readText(t, view)
	for _, c := range []struct{ name, from, to, want string }{
		{"no such data-source", `"follows": "orders"`, `"follows": "invoices"`, "follows invoices, which is no other data-source of its window. It has orders, lines"},
		{"no reference to it", `"object": "line",
              "name": "orderLines",
              "order": "product",`, `"object": "customer",
              "name": "orderLines",
              "order": "name",`, "Customer has no field that references order, which it would follow"},
		{"by a field that is no reference", `"follows": "orders"`, `"follows": "orders", "followsBy": "product"`, "followsBy is product, which does not reference order"},
		{"by with nothing followed", `"follows": "orders"`, `"followsBy": "order"`, "followsBy says how it follows another data-source, and it has no follows"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(original, c.from) {
				t.Fatalf("the orders view has no %s", c.from)
			}
			put(t, view, strings.Replace(original, c.from, c.to, 1))
			if _, err := Sync(dir); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("sync said %v, want %q", err, c.want)
			}
		})
	}
}

// followsProject is a project whose lines reference an order, with a view whose lines
// data-source follows its orders, as the view says with follows and by.
func followsProject(t *testing.T, by string) string {
	t.Helper()
	dir := dataProject(t)
	if _, err := NewObject(dir, "order", []FieldSpec{{Name: "Number", Type: "string"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewObject(dir, "line", []FieldSpec{{Name: "Order", Type: "string"}, {Name: "Product", Type: "string"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateObject(dir, "line", func(object *dataobject.Object) error {
		order, _ := object.Field("Order")
		order.References = "order"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	followsBy := ""
	if by != "" {
		followsBy = `, "followsBy": "` + by + `"`
	}
	put(t, filepath.Join(dir, "orders.view.json"), `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "orders", "type": "data-source", "props": {"object": "order", "name": "orders"}},
	{"id": "lines", "type": "data-source", "props": {"object": "line", "name": "lines", "follows": "orders"`+followsBy+`}}
]}}]}`)
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// The field a data-source follows another by is in use, whether followsBy names it or
// it is the one reference there is: without it sync cannot make the data-source, so
// even force does not remove it, and the data file stays as it was.
func TestRemovingTheFieldADataSourceFollowsByIsRefused(t *testing.T) {
	for _, by := range []string{"", "order", "Order"} {
		dir := followsProject(t, by)
		path := filepath.Join(dir, dataobject.Folder, "line"+dataobject.Extension)
		before := readText(t, path)
		object, err := LoadObject(dir, "line")
		if err != nil {
			t.Fatal(err)
		}
		if uses, err := NameUses(dir, object, "Order"); err != nil || len(uses) != 1 || uses[0].File != "orders.view.json" || uses[0].Node != "lines" {
			t.Errorf("followsBy %q: the order is used by %v (%v), want the lines data-source", by, uses, err)
		}
		for _, force := range []bool{false, true} {
			var inUse *NameInUse
			if _, err := RemoveField(dir, "line", "Order", force, nil); !errors.As(err, &inUse) {
				t.Errorf("followsBy %q, force %v: removing the order gave %v, want it refused as in use", by, force, err)
			}
		}
		if _, err := UpdateObject(dir, "line", func(object *dataobject.Object) error {
			_, err := object.RetireField("Order")
			return err
		}); err == nil {
			t.Errorf("followsBy %q: a change that retires the order was accepted", by)
		}
		if readText(t, path) != before {
			t.Errorf("followsBy %q: a refused removal was written", by)
		}
		if _, err := Sync(dir); err != nil {
			t.Errorf("followsBy %q: %v", by, err)
		}
	}
}

// A rename follows into the followsBy that names the field, so the data-source still
// follows its orders by it.
func TestARenameFollowsIntoFollowsBy(t *testing.T) {
	dir := followsProject(t, "Order")
	if _, err := RenameField(dir, "line", "Order", "Purchase"); err != nil {
		t.Fatal(err)
	}
	if view := readText(t, filepath.Join(dir, "orders.view.json")); !strings.Contains(view, `"followsBy": "Purchase"`) {
		t.Fatalf("the view became\n%s", view)
	}
}

// A window whose data-source follows another it does not have is refused, though
// another window says the same of the same data-source and has what it follows,
// whichever view comes first.
func TestAFollowEachWindowCannotMakeIsRefusedWhereverItIs(t *testing.T) {
	for _, file := range []string{"a.view.json", "z.view.json"} {
		t.Run(file, func(t *testing.T) {
			dir := ordersCopy(t)
			put(t, filepath.Join(dir, file), `{"version": 1, "windows": [{"id": "lines", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "order_lines", "type": "data-source", "props": {"object": "line", "name": "orderLines", "order": "product", "follows": "orders"}}
]}}]}`)
			if _, err := Sync(dir); err == nil || !strings.Contains(err.Error(), file+" node order_lines follows orders, which is no other data-source of its window") {
				t.Fatalf("sync said %v", err)
			}
		})
	}
}
