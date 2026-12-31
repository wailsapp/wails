package constructor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

const ordersViews = "../../../pkg/fluidui/view/datasource/testdata/orders/views"

// The Data tab says which object a field holds a record of, and which of its fields
// shows for it, and writes both as wails3 edit data set-field --references and
// --display write them: an order's customer shows by tier.
func TestTheDataTabSetsWhatAReferenceHoldsAndShows(t *testing.T) {
	views := copyFolder(t, ordersViews)
	cli := copyFolder(t, ordersViews)
	e := openDataTab(t, filepath.Join(views, "orders"+viewdoc.ViewFileSuffix))
	openDataObject(t, e, "order")
	pressWidget(t, e, "data:object:order:field:customer")
	holds, ok := e.UI.Lookup("data:object:order:field:customer:reference:object")
	if !ok || holds.Choice != "customer" {
		t.Fatalf("order's customer field says it holds %+v", holds)
	}
	shows, ok := e.UI.Lookup("data:object:order:field:customer:reference:display")
	if !ok || shows.Choice != "name" {
		t.Fatalf("order's customer field shows %+v", shows)
	}
	if _, ok := e.UI.Lookup("data:object:order:field:number:reference:display"); ok {
		t.Fatal("a plain field offers what its record shows")
	}
	if _, ok := e.UI.Lookup("data:object:order:field:id:reference:object"); ok {
		t.Fatal("the key offers to hold another object's record")
	}

	chooseOption(t, e, "data:object:order:field:customer:reference:display", "tier")
	customer, tier := "customer", "Tier"
	settings, err := viewgen.FieldSettings{References: &customer, Display: &tier}.WithReferenceTarget(objectsIn(t, cli))
	if err != nil {
		t.Fatal(err)
	}
	mustChange(t)(viewgen.UpdateObject(cli, "order", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "customer", settings)
	}))
	sameFolders(t, "a reference's display", views, cli)
	if field, _ := readObject(t, views, "order").Field("customer"); field.Display != "tier" {
		t.Fatalf("the display is %q, not tier", field.Display)
	}

	// The order's tier reads customer.tier, which a customer field of its own would not
	// have, so it stays a reference, and nothing is written.
	before := folderState(t, views)
	chooseOption(t, e, "data:object:order:field:customer:reference:object", dataNoReference)
	if got := folderState(t, views); !mapsEqual(got, before) {
		t.Fatalf("a change the order's tier cannot read was written; status %q", e.Status)
	}
	if !strings.Contains(e.Status, "tier") {
		t.Fatalf("the refusal does not name what reads the reference: %q", e.Status)
	}
	undoStep(t, e)
	if field, _ := readObject(t, views, "order").Field("customer"); field.Display != "name" {
		t.Fatalf("undo left the display %q", field.Display)
	}

}

// A plain field named after another object, such as a line's customer, is offered as
// a reference to it in one press, as the suggestion's holds would have made it, and
// the field takes the type of that object's key.
func TestAFieldNamedAfterAnObjectBecomesAReferenceInOnePress(t *testing.T) {
	skipSlow(t)
	views := copyFolder(t, ordersViews)
	mustChange(t)(viewgen.AddField(views, "line", viewgen.FieldSpec{Name: "Customer", Type: "int"}))
	mustChange(t)(viewgen.NewObject(views, "supplier", []viewgen.FieldSpec{{Name: "Name", Type: "string"}}))
	cli := copyFolder(t, views)
	e := openDataTab(t, filepath.Join(views, "orders"+viewdoc.ViewFileSuffix))
	openDataObject(t, e, "line")
	pressWidget(t, e, "data:object:line:field:customer")
	offer, ok := e.UI.Lookup("data:object:line:field:customer:reference:suggested")
	if !ok || offer.Text != "Make it a reference to Customer" {
		t.Fatalf("a line's customer field offers %+v", offer)
	}
	if _, ok := e.UI.Lookup("data:object:line:field:product:reference:suggested"); ok {
		t.Fatal("a field no object is named after is offered as a reference")
	}
	pressWidget(t, e, "data:object:line:field:customer:reference:suggested")
	if field, _ := readObject(t, views, "line").Field("customer"); field.References != "customer" || field.Type != "string" {
		t.Fatalf("the field became %+v; status %q", field, e.Status)
	}
	customer := "customer"
	settings, err := viewgen.FieldSettings{References: &customer}.WithReferenceTarget(objectsIn(t, cli))
	if err != nil {
		t.Fatal(err)
	}
	mustChange(t)(viewgen.UpdateObject(cli, "line", func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, "customer", settings)
	}))
	sameFolders(t, "a suggested reference", views, cli)
	if _, ok := e.UI.Lookup("data:object:line:field:customer:reference:suggested"); ok {
		t.Fatal("a reference is still offered as one")
	}

	// Shown by a customer's tier, then pointed at suppliers, it shows a supplier as
	// suppliers show, not by a tier field suppliers do not have.
	chooseOption(t, e, "data:object:line:field:customer:reference:display", "tier")
	chooseOption(t, e, "data:object:line:field:customer:reference:object", "supplier")
	if field, _ := readObject(t, views, "line").Field("customer"); field.References != "supplier" || field.Display != "" {
		t.Fatalf("the line's customer became %+v; status %q", field, e.Status)
	}
	undoStep(t, e)
	if field, _ := readObject(t, views, "line").Field("customer"); field.References != "customer" || field.Display != "tier" {
		t.Fatalf("one undo left the line's customer %+v", field)
	}
}

// openDataObject opens an object's page in the Data tab, if it is folded.
func openDataObject(t *testing.T, e *Editor, file string) {
	t.Helper()
	if !e.dataObjects.open[file] {
		pressWidget(t, e, "data:object:"+file)
	}
	if _, ok := e.UI.Lookup("data:object:" + file + ":add-field"); !ok {
		t.Fatalf("%s did not open; status %q", file, e.Status)
	}
}

func objectsIn(t *testing.T, dir string) []*dataobject.Object {
	t.Helper()
	objects, err := viewgen.Objects(dir)
	if err != nil {
		t.Fatal(err)
	}
	return objects
}
