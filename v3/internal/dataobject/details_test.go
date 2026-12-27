package dataobject

import (
	"strings"
	"testing"
)

// A details object follows a master's records by the one field that references the
// master's object, or the one followsBy names when it has two; and a view of it says
// what to choose in the master's own words.
func TestADetailsObjectFollowsByItsReference(t *testing.T) {
	order := &Object{File: "order", Name: "Order", Fields: []Field{{ID: "id", Name: "ID", Type: "string", Key: true}}}
	line := &Object{File: "line", Name: "Line", Fields: []Field{
		{ID: "id", Name: "ID", Type: "string", Key: true},
		{ID: "order", Name: "Order", Type: "string", References: "order"},
		{ID: "product", Name: "Product", Type: "string"},
	}}
	if field, err := FollowField(line, order, ""); err != nil || field.ID != "order" {
		t.Fatalf("a line follows an order by %q: %v", field.ID, err)
	}
	moved := *line
	moved.Fields = append(append([]Field{}, line.Fields...), Field{ID: "replaces", Name: "Replaces", Type: "string", References: "order"})
	for _, c := range []struct {
		object   *Object
		by, want string
	}{
		{&moved, "", "Line has 2 fields that reference order, order and replaces: say which one it follows by with followsBy"},
		{&moved, "replaces", ""},
		{line, "product", "followsBy is product, which does not reference order"},
		{line, "colour", "followsBy is colour, and Line has no such field. It has id, order, product"},
		{order, "", `Order has no field that references order, which it would follow: give it one, such as {"id": "order", "name": "Order", "type": "string", "references": "order"}`},
	} {
		_, err := FollowField(c.object, order, c.by)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("following by %q says %v, want %q", c.by, err, c.want)
		}
	}
	for name, want := range map[string]string{"Order": "Choose an order", "PurchaseOrder": "Choose a purchase order", "Invoice": "Choose an invoice", "": "Choose a row"} {
		if got := ChoosePrompt(&Object{Name: name}); got != want {
			t.Errorf("ChoosePrompt(%q) = %q, want %q", name, got, want)
		}
	}
	if Chosen("") || Chosen("0") || !Chosen("o1") || !Chosen("12") {
		t.Error("Chosen tells a stored key from no key wrongly")
	}
}
