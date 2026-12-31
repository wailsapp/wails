package datalogic_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// An order belongs to a customer, and its lines to it.
const (
	shopCustomerFile = `{"version": 1, "name": "Customer", "table": "customer",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "name", "name": "Name", "type": "string"},
    {"id": "tier", "name": "Tier", "type": "string"}
  ],
  "samples": [{"id": "c1", "name": "Acme", "tier": "Gold"}, {"id": "c2", "name": "Globex", "tier": "Silver"}]}`
	shopOrderFile = `{"version": 1, "name": "Order", "table": "orders",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "number", "name": "Number", "type": "string"},
    {"id": "customer", "name": "Customer", "type": "string", "references": "customer", "display": "name"}
  ],
  "computed": [
    {"id": "items", "name": "Items", "expr": "count(lines)"},
    {"id": "total", "name": "Total", "expr": "sum(lines.amount)"},
    {"id": "tier", "name": "Tier", "expr": "customer.tier"},
    {"id": "several", "name": "Several", "expr": "count(lines where qty > 1)"},
    {"id": "big", "name": "Big", "expr": "if(total > 50, 'Yes', 'No')"}
  ],
  "samples": [{"id": "o1", "number": "A-100", "customer": "c1"}, {"id": "o2", "number": "A-101", "customer": "c2"}, {"id": "o3", "number": "A-102"}]}`
	shopLineFile = `{"version": 1, "name": "Line", "table": "line",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "order", "name": "Order", "type": "string", "references": "order", "display": "number"},
    {"id": "product", "name": "Product", "type": "string"},
    {"id": "qty", "name": "Qty", "type": "float64"},
    {"id": "price", "name": "Price", "type": "float64"}
  ],
  "computed": [
    {"id": "amount", "name": "Amount", "expr": "round(qty * price, 2)"},
    {"id": "buyer", "name": "Buyer", "expr": "order.customer.name"}
  ],
  "samples": [
    {"id": "l1", "order": "o1", "product": "Cable", "qty": 2, "price": 4.5},
    {"id": "l2", "order": "o1", "product": "Hub", "qty": 1, "price": 32},
    {"id": "l3", "order": "o2", "product": "Mouse", "qty": 3, "price": 19.99}
  ]}`
)

func parse(t *testing.T, file, content string) *dataobject.Object {
	t.Helper()
	object, err := dataobject.Parse(file, []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	return object
}

func shop(t *testing.T) []*dataobject.Object {
	t.Helper()
	objects := []*dataobject.Object{parse(t, "customer", shopCustomerFile), parse(t, "order", shopOrderFile), parse(t, "line", shopLineFile)}
	if err := dataobject.Check(objects); err != nil {
		t.Fatal(err)
	}
	return objects
}

func compileShop(t *testing.T) *datalogic.Set {
	t.Helper()
	set, err := datalogic.CompileSet(shop(t))
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// The canvas reads other objects' samples as an application reads their records: a
// reference shows what it points at, a value reads through it, and a total reads the
// records that refer to this one, their own computed values included.
func TestSamplesReadEachOtherAsRecordsDo(t *testing.T) {
	set := compileShop(t)
	orders := set.Logic("order").Samples()
	want := []map[string]string{
		{"id": "o1", "number": "A-100", "customer": "Acme", "items": "2", "total": "41", "tier": "Gold", "several": "1", "big": "No"},
		{"id": "o2", "number": "A-101", "customer": "Globex", "items": "1", "total": "59.97", "tier": "Silver", "several": "1", "big": "Yes"},
		{"id": "o3", "number": "A-102", "items": "0", "total": "0", "tier": "", "several": "0", "big": "No"},
	}
	if !reflect.DeepEqual(orders, want) {
		t.Fatalf("the orders' samples are\n%v\nwant\n%v", orders, want)
	}
	lines := set.Logic("line").Samples()
	if got := []string{lines[0]["order"], lines[0]["buyer"], lines[2]["order"], lines[2]["buyer"]}; !reflect.DeepEqual(got, []string{"A-100", "Acme", "A-101", "Globex"}) {
		t.Fatalf("the lines show their orders and buyers as %v", got)
	}
}

// What a data-source reads from its records is what the canvas reads from samples:
// the same Records, filled from elsewhere.
func TestAValueReadsTheRecordsItIsGiven(t *testing.T) {
	objects := shop(t)
	set := compileShop(t)
	byFile := map[string]*dataobject.Object{}
	for _, object := range objects {
		byFile[object.File] = object
	}
	tables := map[string][]map[string]any{
		"customer": {{"id": "c9", "name": "Initech", "tier": "Bronze"}},
		"line":     {{"id": "x", "order": "o9", "qty": 4.0, "price": 2.5}, {"id": "y", "order": "o9", "qty": 1.0, "price": 0.1}, {"id": "z", "order": "other", "qty": 9.0, "price": 9.0}},
	}
	records := datalogic.Indexes(func(file string) *datalogic.Index {
		return datalogic.NewIndex(byFile[file], tables[file])
	})
	order := map[string]any{"id": "o9", "number": "B-1", "customer": "c9"}
	logic := set.Logic("order")
	for name, want := range map[string]string{"customer": "Initech", "tier": "Bronze", "items": "2", "total": "10.1", "several": "1"} {
		if got, known := logic.ValueWith(order, name, records); !known || got != want {
			t.Errorf("%s is %q (known %v), want %q", name, got, known, want)
		}
	}
	// With nothing to read, a reference shows its key and a total is of nothing.
	for name, want := range map[string]string{"customer": "c9", "tier": "", "items": "0", "total": "0"} {
		if got, _ := logic.Value(order, name); got != want {
			t.Errorf("with no records %s is %q, want %q", name, got, want)
		}
	}
	// A reference to a record that has gone shows its key, and reads as nothing.
	order["customer"] = "gone"
	if got, _ := logic.ValueWith(order, "customer", records); got != "gone" {
		t.Errorf("a reference to nothing shows %q", got)
	}
	if got, _ := logic.ValueWith(order, "tier", records); got != "" {
		t.Errorf("a value read through a reference to nothing is %q", got)
	}
}

func TestAnObjectReachesWhatItsValuesRead(t *testing.T) {
	set := compileShop(t)
	for file, want := range map[string][]string{
		"order":    {"customer", "line", "order"}, // its lines' buyers read orders back
		"line":     {"customer", "line", "order"}, // what an order reads is read too
		"customer": {},
	} {
		if got := set.Logic(file).Reaches(); !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
			t.Errorf("%s reaches %v, want %v", file, got, want)
		}
	}
}

func TestTwoReferencesToOneObjectNeedVia(t *testing.T) {
	person := parse(t, "person", `{"version": 1, "name": "Person", "table": "person",
  "fields": [{"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "name", "name": "Name", "type": "string"}],
  "computed": [{"id": "owned", "name": "Owned", "expr": "count(tasks via owner)"}, {"id": "reviewing", "name": "Reviewing", "expr": "count(tasks via reviewer where done = false)"}],
  "samples": [{"id": "p1", "name": "Ann"}, {"id": "p2", "name": "Bo"}]}`)
	task := parse(t, "task", `{"version": 1, "name": "Task", "table": "task",
  "fields": [{"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "done", "name": "Done", "type": "bool"},
    {"id": "owner", "name": "Owner", "type": "string", "references": "person"}, {"id": "reviewer", "name": "Reviewer", "type": "string", "references": "person"}],
  "samples": [{"id": "t1", "owner": "p1", "reviewer": "p2", "done": false}, {"id": "t2", "owner": "p1", "reviewer": "p2", "done": true}]}`)
	set, err := datalogic.CompileSet([]*dataobject.Object{person, task})
	if err != nil {
		t.Fatal(err)
	}
	people := set.Logic("person").Samples()
	if people[0]["owned"] != "2" || people[1]["reviewing"] != "1" || people[1]["owned"] != "0" {
		t.Fatalf("people are %v", people)
	}
	// A reference shows the first string field after the key when it names no display.
	if got := set.Logic("task").Samples()[0]["owner"]; got != "Ann" {
		t.Fatalf("a task's owner shows %q", got)
	}
	person.Computed = []dataobject.Computed{{ID: "all", Name: "All", Expr: "count(tasks)"}}
	_, err = datalogic.CompileSet([]*dataobject.Object{person, task})
	if err == nil || !strings.Contains(err.Error(), "through owner and reviewer") || !strings.Contains(err.Error(), "count(tasks via owner)") {
		t.Fatalf("a total that could mean either reference says %v", err)
	}
}

// What a person gets wrong in a total or a lookup is said in the words of the data
// files, so it can be put right from the message alone.
func TestMistakesInRelatedNamesSayWhatIsThere(t *testing.T) {
	note := parse(t, "note", `{"version": 1, "name": "Note", "table": "note",
  "fields": [{"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "title", "name": "Title", "type": "string"}],
  "computed": [{"id": "count", "name": "Count", "expr": "count(lines)"}, {"id": "through", "name": "Through", "expr": "title.length"}]}`)
	objects := append(shop(t), note)
	objects[1].Computed = append(objects[1].Computed, dataobject.Computed{ID: "misspelt", Name: "Misspelt", Expr: "customer.nmae"},
		dataobject.Computed{ID: "inner", Name: "Inner", Expr: "sum(lines.cost)"},
		dataobject.Computed{ID: "single", Name: "Single", Expr: "count(customer)"})
	_, err := datalogic.CompileSet(objects)
	if err == nil {
		t.Fatal("five mistakes, and no error")
	}
	for _, said := range []string{
		`note.data.json: computed Count: unknown name "lines": no field of line references note`,
		`computed Through: unknown name "title.length": title is a field, and only a field that references another object can be read through`,
		`computed Misspelt: unknown name "customer.nmae": customer references customer, which has no field "nmae"; its fields are id, name, tier`,
		`computed Inner: unknown name "lines.cost": line has no field "cost"; its fields are id, order, product, qty, price, amount, buyer`,
		`computed Single: count(customer) totals one value: customer is not the records of another object. A total reads the records that refer to this one, such as count(lines)`,
	} {
		if !strings.Contains(err.Error(), said) {
			t.Errorf("the error does not say %q:\n%v", said, err)
		}
	}
}

func TestComputedValuesCannotReadEachOtherInACircle(t *testing.T) {
	object := product(t)
	object.Computed = append(object.Computed, dataobject.Computed{ID: "a", Name: "A", Expr: "b + 1"}, dataobject.Computed{ID: "b", Name: "B", Expr: "a + 1"},
		dataobject.Computed{ID: "twice", Name: "Twice", Expr: "value * 2"})
	_, err := datalogic.Compile(object)
	if err == nil || !strings.Contains(err.Error(), "a → b → a") {
		t.Fatalf("a circle says %v", err)
	}
	object.Computed = object.Computed[:1]
	object.Computed = append(object.Computed, dataobject.Computed{ID: "twice", Name: "Twice", Expr: "value * 2"})
	logic, err := datalogic.Compile(object)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := logic.Value(Product{Qty: 2, Price: 1.5}, "twice"); got != "6" {
		t.Fatalf("a value read from another is %q", got)
	}
}

// A reference names the object and field it shows by ID, so renaming either changes
// nothing, and the checks say what is wrong with one that points at nothing.
func TestReferencesPointAtSomething(t *testing.T) {
	objects := shop(t)
	customer, order, line := objects[0], objects[1], objects[2]
	if err := customer.RenameField("name", "Title"); err != nil {
		t.Fatal(err)
	}
	if err := line.RenameField("order", "Purchase"); err != nil {
		t.Fatal(err)
	}
	set, err := datalogic.CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	if got := set.Logic("order").Samples()[0]["customer"]; got != "Acme" {
		t.Fatalf("after renaming, an order's customer shows %q", got)
	}
	if got := set.Logic("line").Samples()[0]["purchase"]; got != "A-100" {
		t.Fatalf("after renaming, a line's order shows %q", got)
	}
	if _, err := customer.RetireField("Title"); err != nil {
		t.Fatal(err)
	}
	customer.Samples = nil // which name the retired field
	order.Fields[2].Type = "int"
	line.Fields[1].References = "purchase"
	err = dataobject.Check(objects)
	if err == nil {
		t.Fatal("three broken references, and no error")
	}
	for _, said := range []string{
		"order.data.json: field Customer references customer, whose key ID is string, so it must be string too, not int",
		"order.data.json: field Customer shows customer's name, which was retired",
		"line.data.json: field Purchase references purchase, and there is no purchase.data.json. The objects are customer, line, order",
	} {
		if !strings.Contains(err.Error(), said) {
			t.Errorf("the error does not say %q:\n%v", said, err)
		}
	}
	lone := parse(t, "thing", `{"version": 1, "name": "Thing", "table": "thing", "fields": [{"id": "id", "name": "ID", "type": "string", "key": true, "references": "thing"}]}`)
	if err := lone.Validate(); err == nil || !strings.Contains(err.Error(), "is the key, which cannot reference another object") {
		t.Fatalf("a key that references says %v", err)
	}
	lone = parse(t, "thing", `{"version": 1, "name": "Thing", "table": "thing", "fields": [{"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "x", "name": "X", "type": "string", "display": "name"}]}`)
	if err := lone.Validate(); err == nil || !strings.Contains(err.Error(), "references nothing") {
		t.Fatalf("a display without a reference says %v", err)
	}
}

// Inside a total, this. reads the record being worked out rather than the related
// one, and a total over an object that does not refer to this one keeps the records
// its where matches to this one's fields.
func TestATotalReadsThisAndMatches(t *testing.T) {
	objects := shop(t)
	objects[1].Computed = append(objects[1].Computed, dataobject.Computed{ID: "own", Name: "Own", Expr: "count(lines where order = this.id)"})
	objects[0].Computed = []dataobject.Computed{{ID: "spent", Name: "Spent", Expr: "sum(lines.amount where order.customer = this.id)"}}
	set, err := datalogic.CompileSet(objects)
	if err != nil {
		t.Fatal(err)
	}
	if got := []string{set.Logic("order").Samples()[0]["own"], set.Logic("order").Samples()[1]["own"]}; !slices.Equal(got, []string{"2", "1"}) {
		t.Fatalf("the orders count %v lines of their own", got)
	}
	if got := []string{set.Logic("customer").Samples()[0]["spent"], set.Logic("customer").Samples()[1]["spent"]}; !slices.Equal(got, []string{"41", "59.97"}) {
		t.Fatalf("the customers spent %v", got)
	}
	// It reads lines and their orders, and what an order's own values read.
	if got := set.Logic("customer").Reaches(); !slices.Equal(got, []string{"customer", "line", "order"}) {
		t.Fatalf("a matched total reaches %v", got)
	}
}

// The canvas lists the records a reference can point at, as the running application's
// select does, from the samples: an order's customer picks among the customers by
// their names, and a line's order among the orders by their numbers.
func TestThePreviewListsTheRecordsAReferenceCanPointAt(t *testing.T) {
	files := fstest.MapFS{
		"data/customer.data.json": {Data: []byte(shopCustomerFile)},
		"data/order.data.json":    {Data: []byte(shopOrderFile)},
		"data/line.data.json":     {Data: []byte(shopLineFile)},
	}
	root := &viewdoc.Node{ID: "root", Type: "page", Children: []*viewdoc.Node{
		{ID: "orders", Type: viewdoc.DataSourceType, Props: map[string]any{"object": "order", "name": "orders"}},
		{ID: "lines", Type: viewdoc.DataSourceType, Props: map[string]any{"object": "line"}},
	}}
	lists := datalogic.PreviewChoices(files, ".", root)
	if got, want := lists["orders.options.customer"], []string{"c1|Acme", "c2|Globex"}; !reflect.DeepEqual(got, want) {
		t.Errorf("an order's customer picks among %q, want %q", got, want)
	}
	if got, want := lists["lines.options.order"], []string{"o1|A-100", "o2|A-101", "o3|A-102"}; !reflect.DeepEqual(got, want) {
		t.Errorf("a line's order picks among %q, want %q", got, want)
	}
}

// The canvas orders a data-source by a total as the running application does, by the
// samples the total adds up: A-101's three mice come to more than A-100's cable and
// hub, and A-102 has no lines.
func TestThePreviewOrdersByATotal(t *testing.T) {
	files := fstest.MapFS{
		"data/customer.data.json": {Data: []byte(shopCustomerFile)},
		"data/order.data.json":    {Data: []byte(shopOrderFile)},
		"data/line.data.json":     {Data: []byte(shopLineFile)},
	}
	root := &viewdoc.Node{ID: "root", Type: "page", Children: []*viewdoc.Node{
		{ID: "orders", Type: viewdoc.DataSourceType, Props: map[string]any{"object": "order", "name": "orders", "order": "-total"}},
	}}
	var numbers []string
	for _, row := range datalogic.PreviewRows(files, ".", root)["orders.rows"] {
		numbers = append(numbers, row["number"])
	}
	if want := []string{"A-101", "A-100", "A-102"}; !reflect.DeepEqual(numbers, want) {
		t.Errorf("the orders by their totals are %v, want %v", numbers, want)
	}
}

// counting is Related that counts the totals read through it.
type counting struct {
	datalogic.Related
	totals int
}

func (c *counting) Referring(object, field, key string) []map[string]any {
	c.totals++
	return c.Related.Referring(object, field, key)
}

// A data-source kept and ordered by a total adds up each record's related records
// once, though its where and its order both read the total.
func TestAWhereAndAnOrderByATotalAddItUpOnceARecord(t *testing.T) {
	objects := shop(t)
	set := compileShop(t)
	byFile := map[string]*dataobject.Object{}
	for _, object := range objects {
		byFile[object.File] = object
	}
	lines := []map[string]any{{"id": "a", "order": "o1", "qty": 1.0, "price": 5.0}, {"id": "b", "order": "o2", "qty": 2.0, "price": 5.0}, {"id": "c", "order": "o3", "qty": 3.0, "price": 5.0}}
	records := &counting{Related: datalogic.Indexes(func(file string) *datalogic.Index {
		if file == "line" {
			return datalogic.NewIndex(byFile[file], lines)
		}
		return nil
	})}
	orders := []map[string]any{{"id": "o1", "number": "A"}, {"id": "o2", "number": "B"}, {"id": "o3", "number": "C"}}
	query, err := set.Logic("order").Query(datalogic.Arrangement{Order: []string{"-total"}, Where: "total > 6"})
	if err != nil {
		t.Fatal(err)
	}
	var shown []string
	for _, index := range query.ApplyWith(orders, records) {
		shown = append(shown, orders[index]["number"].(string))
	}
	if want := []string{"C", "B"}; !reflect.DeepEqual(shown, want) {
		t.Fatalf("the orders over 6 by their totals are %v, want %v", shown, want)
	}
	if records.totals != len(orders) {
		t.Errorf("%d orders added up their lines %d times, want once each", len(orders), records.totals)
	}
}

// A computed value reads another of its record's, and that one another, as far as
// they go: only following a reference or a total counts towards the limit on how far
// a value reads, and a circle is refused when it compiles.
func TestAComputedValueReadsALongChainOfItsOwn(t *testing.T) {
	file := `{"version": 1, "name": "Task", "table": "task", "fields": [
		{"id": "id", "name": "ID", "type": "string", "key": true},
		{"id": "price", "name": "Price", "type": "money", "currency": "GBP"}],
	"computed": [
		{"id": "a", "name": "A", "expr": "'ready'"}, {"id": "b", "name": "B", "expr": "a"}, {"id": "c", "name": "C", "expr": "b"},
		{"id": "d", "name": "D", "expr": "c"}, {"id": "e", "name": "E", "expr": "d"}, {"id": "f", "name": "F", "expr": "e"},
		{"id": "g", "name": "G", "expr": "f"},
		{"id": "p1", "name": "P1", "expr": "price"}, {"id": "p2", "name": "P2", "expr": "p1"}, {"id": "p3", "name": "P3", "expr": "p2"},
		{"id": "p4", "name": "P4", "expr": "p3"}, {"id": "p5", "name": "P5", "expr": "p4"}, {"id": "p6", "name": "P6", "expr": "p5"}]}`
	set, err := datalogic.CompileSet([]*dataobject.Object{parse(t, "task", file)})
	if err != nil {
		t.Fatal(err)
	}
	logic := set.Logic("task")
	if got, _ := logic.Value(map[string]any{"id": "t1", "price": 3.0}, "g"); got != "ready" {
		t.Errorf("the seventh of a chain reads %q, want ready", got)
	}
	if got := logic.Money()["p6"]; got != "GBP" {
		t.Errorf("the sixth of a chain from a price is money in %q, want GBP", got)
	}
}
