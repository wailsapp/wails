package datalogic

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// The orders slice's objects: a line references an order, which references a customer.
func ordersSet(lineRule string) []*dataobject.Object {
	customer := &dataobject.Object{File: "customer", Version: 1, Name: "Customer", Table: "customer", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "name", Name: "Name", Type: "string"}, {ID: "tier", Name: "Tier", Type: "string"}},
		Computed: []dataobject.Computed{{ID: "placed", Name: "Placed", Expr: "count(orders)"}}}
	order := &dataobject.Object{File: "order", Version: 1, Name: "Order", Table: "orders", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "number", Name: "Number", Type: "string"}, {ID: "customer", Name: "Customer", Type: "string", References: "customer"}}}
	line := &dataobject.Object{File: "line", Version: 1, Name: "Line", Table: "line", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "order", Name: "Order", Type: "string", References: "order"}, {ID: "product", Name: "Product", Type: "string"}}}
	if lineRule != "" {
		line.Rules = []dataobject.Rule{{ID: "r", On: []string{"create"}, Actions: []json.RawMessage{json.RawMessage(`{"type": "log", "params": {"message": "` + lineRule + `"}}`)}}}
	}
	return []*dataobject.Object{customer, order, line}
}

// A rule reads through a reference to the record it points at, and on through that
// one's: what it names there is checked against that record's fields and computed
// values when its file is read, with what was most likely meant, as a name of its own
// record's is.
func TestARuleReadsThroughAReferenceByTheFieldsItPointsAt(t *testing.T) {
	for _, ok := range []string{"${event.order.number}", "${event.order.customer.tier}", "${event.order.customer.placed}", "${event.order}", "${event.product}"} {
		if _, err := CompileSet(ordersSet(ok)); err != nil {
			t.Errorf("%s does not compile: %v", ok, err)
		}
	}
	for _, c := range []struct{ text, want string }{
		{"${event.order.numbr}", "${event.order.numbr} reads nothing: did you mean ${event.order.number}?"},
		{"${event.order.Number}", "${event.order.Number} reads nothing, because a rule reads a field by its ID: ${event.order.number}"},
		{"${event.order.customer.tierr}", "${event.order.customer.tierr} reads nothing: did you mean ${event.order.customer.tier}?"},
		{"${event.order.customer.weather}", "${event.order.customer.weather} reads nothing: Customer has no field weather. It has id, name, tier, placed"},
	} {
		_, err := CompileSet(ordersSet(c.text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s compiles with %v, want %q", c.text, err, c.want)
		}
	}
}

// A total's where reads the records it adds up: a name they do not have is refused
// with the fields they do, rather than read from the record the total is of.
func TestATotalsWhereReadsTheRecordsItAddsUp(t *testing.T) {
	objects := ordersSet("")
	objects[1].Computed = []dataobject.Computed{{ID: "n", Name: "N", Expr: "count(lines where number = this.number)"}}
	_, err := CompileSet(objects)
	if err == nil || !strings.Contains(err.Error(), `unknown name "number": line has no field "number"; its fields are id, order, product`) {
		t.Fatalf("a where reading the order's own number compiles with %v", err)
	}
	objects[1].Computed = []dataobject.Computed{{ID: "n", Name: "N", Expr: "count(lines where product = 'Hub')"}}
	if _, err := CompileSet(objects); err != nil {
		t.Fatalf("a where reading the lines' own field: %v", err)
	}
}

// A rule that reads a computed value through references reaches the records that value
// reads, so a data-source, which holds only what an object reaches, holds them: a line
// that stores its customer's invoice count counts the customer's invoices.
func TestARuleReadingAValueThroughAReferenceReachesWhatTheValueReads(t *testing.T) {
	objects := ordersSet("")
	customer, line := objects[0], objects[2]
	customer.Computed = append(customer.Computed, dataobject.Computed{ID: "invoice_count", Name: "InvoiceCount", Expr: "count(invoices)"})
	invoice := &dataobject.Object{File: "invoice", Version: 1, Name: "Invoice", Table: "invoices", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "string", Key: true}, {ID: "customer", Name: "Customer", Type: "string", References: "customer"}}}
	line.Fields = append(line.Fields, dataobject.Field{ID: "count", Name: "Count", Type: "float64"})
	line.Rules = []dataobject.Rule{{ID: "r", On: []string{"create"}, Actions: []json.RawMessage{
		json.RawMessage(`{"type": "record.set", "params": {"field": "count", "value": "${event.order.customer.invoice_count}"}}`)}}}
	objects = append(objects, invoice)
	set, err := CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	logic := set.Logic("line")
	reached := logic.Reaches()
	if !slices.Contains(reached, "invoice") {
		t.Fatalf("a line reaches %v, without the invoices its rule counts", reached)
	}
	// What a data-source holds: the records of the objects reached, and no others.
	tables := map[string][]map[string]any{
		"customer": {{"id": "c1", "name": "Acme"}},
		"order":    {{"id": "o1", "customer": "c1"}},
		"invoice":  {{"id": "i1", "customer": "c1"}},
	}
	byFile := map[string]*dataobject.Object{}
	for _, object := range objects {
		byFile[object.File] = object
	}
	held := Indexes(func(file string) *Index {
		if !slices.Contains(reached, file) {
			return nil
		}
		return NewIndex(byFile[file], tables[file])
	})
	w, err := logic.BeginWith("create", map[string]any{"id": "l1", "order": "o1"}, nil, held)
	if err != nil {
		t.Fatal(err)
	}
	if w.Values["count"] != 1.0 {
		t.Errorf("the line stores its customer's invoice count as %v, want 1", w.Values["count"])
	}
}
