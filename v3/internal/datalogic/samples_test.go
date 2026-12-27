package datalogic

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/datasamples"
)

func samplesProduct() *dataobject.Object {
	low := 1.0
	return &dataobject.Object{Version: 1, File: "product", Name: "Product", Table: "products", Fields: []dataobject.Field{
		{ID: "id", Name: "ID", Type: "int", Key: true},
		{ID: "name", Name: "Name", Type: "string", Required: true},
		{ID: "qty", Name: "Qty", Type: "int", Min: &low},
		{ID: "price", Name: "Price", Type: "float64"},
	}, Computed: []dataobject.Computed{{ID: "value", Name: "Value", Expr: "qty * price"}}}
}

// SampleOptions works computed values out as a view shows them, and refuses what a
// save refuses, so generated samples are ones the application keeps.
func TestSampleOptionsFollowTheApplicationsLogic(t *testing.T) {
	product := samplesProduct()
	options := SampleOptions("Shop")
	if options.Domain != "Shop" {
		t.Fatalf("domain = %q", options.Domain)
	}
	values := options.Computed(product, []map[string]any{{"Name": "Cable", "Qty": 3.0, "Price": 2.5}})
	if len(values) != 1 || values[0]["Value"] != 7.5 {
		t.Fatalf("computed = %v", values)
	}
	for record, refused := range map[*map[string]any]bool{
		{"Name": "Cable", "Qty": 3.0}: false,
		{"Qty": 3.0}:                  true, // Name is required
		{"Name": "Cable", "Qty": 0.0}: true, // below Qty's minimum
	} {
		if got := options.Refuses(product, *record, nil); got != refused {
			t.Errorf("%v refused = %v, want %v", *record, got, refused)
		}
	}
	records := datasamples.Generate([]*dataobject.Object{product}, product, 6, options)
	if len(records) != 6 {
		t.Fatalf("made %d records", len(records))
	}
	for _, record := range records {
		if options.Refuses(product, record, nil) {
			t.Errorf("made a record the application refuses: %v", record)
		}
	}
}
