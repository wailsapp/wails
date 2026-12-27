package viewgen

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// shopProject is a project with a customer, an order that references it and shows
// it by its name, and lines that reference the order, which the order adds up.
func shopProject(t *testing.T) string {
	t.Helper()
	dir := dataProject(t)
	if _, err := NewObject(dir, "customer", []FieldSpec{{Name: "Name", Type: "string"}, {Name: "Tier", Type: "string"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewObject(dir, "order", []FieldSpec{{Name: "Number", Type: "string"}, {Name: "Customer", Type: "string"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewObject(dir, "line", []FieldSpec{{Name: "Order", Type: "string"}, {Name: "Qty", Type: "float64"}, {Name: "Price", Type: "float64"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateObject(dir, "line", func(object *dataobject.Object) error {
		order, _ := object.Field("Order")
		order.References = "order"
		return ApplyComputed(object, "Amount", "qty * price", nil)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateObject(dir, "order", func(object *dataobject.Object) error {
		customer, _ := object.Field("Customer")
		customer.References, customer.Display = "customer", "Name"
		if err := ApplyComputed(object, "Total", "sum(lines.amount)", nil); err != nil {
			return err
		}
		if err := ApplyComputed(object, "Several", "count(lines where qty > 1)", nil); err != nil {
			return err
		}
		return ApplyComputed(object, "Tier", "customer.tier", nil)
	}); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A field or computed value another object reads through a reference or a total, or
// shows for a reference, is in use there, and is not removed while it is: the order
// would show nothing for its customer, and total nothing.
func TestRemovingWhatAnotherObjectReadsThroughAReferenceIsRefused(t *testing.T) {
	dir := shopProject(t)
	for _, c := range []struct {
		file, name string
		computed   bool
		want       string
	}{
		{"customer", "Name", false, "data/order.data.json (field Customer, display)"},
		{"customer", "Tier", false, "data/order.data.json (computed Tier, expr)"},
		{"line", "Qty", false, "data/order.data.json (computed Several, expr)"},
		{"line", "Amount", true, "data/order.data.json (computed Total, expr)"},
	} {
		var err error
		if c.computed {
			_, err = RemoveComputed(dir, c.file, c.name, true)
		} else {
			_, err = RemoveField(dir, c.file, c.name, true, nil)
		}
		var inUse *NameInUse
		if !errors.As(err, &inUse) {
			t.Errorf("removing %s's %s gave %v, want it refused as in use", c.file, c.name, err)
			continue
		}
		var places []string
		for _, use := range inUse.Uses {
			places = append(places, use.String())
		}
		if !slices.Contains(places, c.want) {
			t.Errorf("removing %s's %s names %v, want %s among them", c.file, c.name, places, c.want)
		}
	}
	// What nothing else reads goes.
	if _, err := RemoveField(dir, "line", "Price", true, nil); err == nil {
		t.Error("the line's price went though its amount reads it")
	}
	if _, err := RemoveField(dir, "order", "Number", false, nil); err != nil {
		t.Errorf("the order's number, which nothing reads, was kept: %v", err)
	}
}

// A rename follows into the display of a reference that names the field by its name,
// so the order still shows its customer by it; a total reads by ID, which stays.
func TestARenameFollowsIntoAReferencesDisplay(t *testing.T) {
	dir := shopProject(t)
	if _, err := RenameField(dir, "customer", "Name", "Company"); err != nil {
		t.Fatal(err)
	}
	if _, err := RenameField(dir, "line", "Qty", "Quantity"); err != nil {
		t.Fatal(err)
	}
	order, err := LoadObject(dir, "order")
	if err != nil {
		t.Fatal(err)
	}
	customer, _ := order.Field("Customer")
	if customer.Display != "Company" {
		t.Errorf("the order shows its customer by %q, want Company", customer.Display)
	}
	objects, err := readObjects(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := dataobject.Check(objects); err != nil {
		t.Errorf("the project does not check after the renames: %v", err)
	}
}

// A reference shows a field of the object it references, never a computed value, so
// renaming a computed value leaves no reference's display behind: a display that names
// one is refused before it is written.
func TestAReferenceCannotShowAComputedValue(t *testing.T) {
	dir := shopProject(t)
	path := objectPath(dir, "line")
	before := readText(t, path)
	_, err := UpdateObject(dir, "line", func(object *dataobject.Object) error {
		order, _ := object.Field("Order")
		order.Display = "Total"
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), `shows "Total", which is not a field of order`) {
		t.Fatalf("showing the order's total gave %v", err)
	}
	if readText(t, path) != before {
		t.Fatal("a refused display was written")
	}
}
