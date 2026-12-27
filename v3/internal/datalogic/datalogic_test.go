package datalogic_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

const productFile = `{
  "version": 1,
  "name": "Product",
  "table": "product",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "name", "name": "Name", "type": "string", "required": true},
    {"id": "qty", "name": "Qty", "type": "float64"},
    {"id": "price", "name": "Price", "type": "float64"}
  ],
  "computed": [
    {"id": "value", "name": "Value", "expr": "round(qty * price, 2)"}
  ],
  "rules": [
    {"id": "added", "on": ["create"], "conditions": [{"type": "truthy", "left": "${event.name}"}],
     "actions": [{"type": "notification.send", "params": {"title": "Product added", "body": "Added ${event.name} (${event.action})."}}]}
  ],
  "samples": [
    {"name": "Cable", "qty": 12, "price": 4.5},
    {"Name": "Mouse", "qty": 3, "price": 19.99}
  ],
  "seed": true
}
`

func product(t *testing.T) *dataobject.Object {
	t.Helper()
	object, err := dataobject.Parse("product", []byte(productFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := object.Validate(); err != nil {
		t.Fatal(err)
	}
	return object
}

// The generated struct, as wails3 edit sync writes it.
type Product struct {
	ID    string  `data:"id,key"`
	Name  string  `data:"name"`
	Qty   float64 `data:"qty"`
	Price float64 `data:"price"`
}

func TestAComputedValueIsTheSameOnEveryShapeOfRecord(t *testing.T) {
	object := product(t)
	logic, err := datalogic.Compile(object)
	if err != nil {
		t.Fatal(err)
	}
	shape, err := object.StructType()
	if err != nil {
		t.Fatal(err)
	}
	madeAtRunTime := reflect.New(shape).Elem()
	madeAtRunTime.FieldByName("Qty").SetFloat(3)
	madeAtRunTime.FieldByName("Price").SetFloat(19.99)
	for name, record := range map[string]any{
		"generated struct":     Product{Qty: 3, Price: 19.99},
		"pointer to it":        &Product{Qty: 3, Price: 19.99},
		"type made from file":  madeAtRunTime.Interface(),
		"map by field ID":      map[string]any{"qty": 3.0, "price": 19.99},
		"held as any in a row": any(Product{Qty: 3, Price: 19.99}),
	} {
		got, known := logic.Value(record, "value")
		if !known || got != "59.97" {
			t.Errorf("%s: value is %q (known %v), want 59.97", name, got, known)
		}
	}
	if _, known := logic.Value(Product{}, "name"); known {
		t.Error("a field is not a computed value")
	}
	if got, _ := logic.Value(Product{}, "value"); got != "0" {
		t.Errorf("an empty record's value is %q, want 0", got)
	}
}

func TestSamplesCarryTheirComputedValues(t *testing.T) {
	logic, err := datalogic.Compile(product(t))
	if err != nil {
		t.Fatal(err)
	}
	got := logic.Samples()
	want := []map[string]string{
		{"name": "Cable", "qty": "12", "price": "4.5", "value": "54"},
		{"name": "Mouse", "qty": "3", "price": "19.99", "value": "59.97"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("samples are %v, want %v", got, want)
	}
}

func TestARuleFollowsTheWritesItNames(t *testing.T) {
	logic, err := datalogic.Compile(product(t))
	if err != nil {
		t.Fatal(err)
	}
	added := Product{ID: "p1", Name: "Stand", Qty: 2, Price: 15.25}
	notices := logic.Written("create", added)
	if len(notices) != 1 || notices[0] != (datalogic.Notice{Title: "Product added", Body: "Added Stand (create)."}) {
		t.Fatalf("a create says %v", notices)
	}
	if notices := logic.Written("update", added); len(notices) != 0 {
		t.Fatalf("an update says %v; the rule follows creates", notices)
	}
	if notices := logic.Written("create", Product{ID: "p2"}); len(notices) != 0 {
		t.Fatalf("a record with no name says %v; the condition wants one", notices)
	}
}

func TestMistakesAreReportedTogether(t *testing.T) {
	object := product(t)
	object.Computed = append(object.Computed,
		dataobject.Computed{ID: "broken", Name: "Broken", Expr: "qty *"},
		dataobject.Computed{ID: "elsewhere", Name: "Elsewhere", Expr: "quantity * 2"})
	object.Rules = append(object.Rules, dataobject.Rule{ID: "window", On: []string{"create"},
		Actions: []json.RawMessage{json.RawMessage(`{"type": "window.show", "params": {"window": "main"}}`)}})
	_, err := datalogic.Compile(object)
	if err == nil {
		t.Fatal("three mistakes, and no error")
	}
	for _, said := range []string{"computed Broken", `computed Elsewhere: unknown name "quantity"`, "by ID: id, name, qty, price", `"window.show" cannot run on a write`} {
		if !strings.Contains(err.Error(), said) {
			t.Errorf("the error does not say %q:\n%v", said, err)
		}
	}
}

func TestValuesReadARecordAsExpressionsDo(t *testing.T) {
	type note struct {
		ID    string    `data:"id,key"`
		Count int       `data:"count"`
		Done  bool      `data:"done"`
		Tags  []string  `data:"tags"`
		Due   time.Time `data:"due"`
		Made  time.Time `data:"made"`
		Plain string
	}
	got := datalogic.Values(note{ID: "n", Count: 2, Done: true, Tags: []string{"a", "b"},
		Due: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), Made: time.Date(2026, 12, 24, 9, 30, 0, 0, time.UTC), Plain: "p"})
	want := map[string]any{"id": "n", "count": 2.0, "done": true, "tags": "a, b", "due": "2026-12-24", "made": "2026-12-24 09:30", "Plain": "p"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("values are %v, want %v", got, want)
	}
}

func TestTextShowsNumbersWithoutNoise(t *testing.T) {
	for value, want := range map[any]string{0.1 + 0.2: "0.3", 54.0: "54", true: "Yes", false: "No", "text": "text"} {
		if got := datalogic.Text(value); got != want {
			t.Errorf("Text(%v) is %q, want %q", value, got, want)
		}
	}
	if got := datalogic.Text(nil); got != "" {
		t.Errorf("Text(nil) is %q", got)
	}
}
