package datasamples

import (
	"reflect"
	"testing"
)

// tasksSchema has one column of most types, so formatting and validation see
// each of them.
func sampleTasksSchema() DatabaseSchema {
	return DatabaseSchema{Tables: []*DatabaseTable{{ID: "tasks", Columns: []*DatabaseColumn{
		{Name: "title", Type: "text", Required: true, Unique: true},
		{Name: "done", Type: "boolean"},
		{Name: "due", Type: "date"},
		{Name: "points", Type: "integer"},
		{Name: "hours", Type: "real"},
		{Name: "meta", Type: "json"},
	}, SampleRows: []map[string]any{
		{"title": "Buy milk", "done": false, "due": "2026-01-05", "points": 3.0, "hours": 1.5, "meta": map[string]any{"tag": "home"}},
		{"title": "Call Sam", "done": true},
	}}}}
}

func TestParseSampleInputUsesTheColumnType(t *testing.T) {
	cases := []struct {
		columnType, text string
		want             any
	}{
		{"integer", " 42 ", 42.0},
		{"integer", "4.5", "4.5"},
		{"real", "2.5", 2.5},
		{"boolean", "Yes", true},
		{"boolean", "0", false},
		{"json", `{"a":1}`, map[string]any{"a": 1.0}},
		{"json", "plain", "plain"},
		{"text", "  keep spaces ", "  keep spaces "},
		{"date", "", nil},
	}
	for _, tc := range cases {
		column := &DatabaseColumn{Name: "c", Type: tc.columnType}
		if got := ParseSampleInput(column, tc.text); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s %q = %#v, want %#v", tc.columnType, tc.text, got, tc.want)
		}
	}
}
