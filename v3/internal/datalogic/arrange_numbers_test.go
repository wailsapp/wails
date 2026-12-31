package datalogic_test

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
)

// A record of the app reaches a query through Values, which reads every Go number as
// a float64, so whole numbers order by size: 2 before 10, not 10 before 2 as their
// text would.
func TestAQueryOrdersTheAppsWholeNumbersBySize(t *testing.T) {
	type line struct {
		ID    int64  `data:"id,key"`
		Name  string `data:"name"`
		Qty   int    `data:"qty"`
		Count int64  `data:"count"`
	}
	logic, err := datalogic.Compile(object(t, "line", `{"version": 1, "name": "Line", "table": "lines", "fields": [
		{"id": "id", "name": "ID", "type": "int", "key": true},
		{"id": "name", "name": "Name", "type": "string"},
		{"id": "qty", "name": "Qty", "type": "int"},
		{"id": "count", "name": "Count", "type": "int"}
	], "computed": [{"id": "double", "name": "Double", "expr": "qty * 2"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	records := []map[string]any{
		datalogic.Values(line{ID: 1, Name: "ten", Qty: 10, Count: 10}),
		datalogic.Values(line{ID: 2, Name: "two", Qty: 2, Count: 2}),
	}
	for _, order := range []string{"qty", "count", "double"} {
		query, err := logic.Query(datalogic.Arrangement{Order: []string{order}, Where: "qty > 0", Limit: 1})
		if err != nil {
			t.Fatal(err)
		}
		if shown := query.ApplyWith(records, nil); len(shown) != 1 || shown[0] != 1 {
			t.Fatalf("ordered by %s, the first is record %v, want the two", order, shown)
		}
	}
}
