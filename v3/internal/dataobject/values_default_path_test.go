package dataobject_test

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A default written as a value read from another record, item.price, is not one a
// default can be: it says how to keep that value when the record is added instead.
func TestADefaultReadFromAReferenceSaysToKeepItWithARule(t *testing.T) {
	parse := func(content string) error {
		object, err := dataobject.Parse("line", []byte(content))
		if err != nil {
			return err
		}
		return object.Validate()
	}
	err := parse(`{"version": 1, "name": "Line", "table": "line", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "item", "name": "Item", "type": "string", "references": "item"},
	  {"id": "price", "name": "Price", "type": "money", "default": "item.price"}]}`)
	want := `give the object a rule on create that sets it, {"type": "record.set", "params": {"field": "price", "expr": "item.price"}}`
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("a default of item.price says %v, want %q", err, want)
	}
	if err := parse(`{"version": 1, "name": "Line", "table": "line", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true},
	  {"id": "price", "name": "Price", "type": "money", "default": "lots"}]}`); err == nil || strings.Contains(err.Error(), "record.set") {
		t.Fatalf("a default that is no amount says %v, with no rule to give", err)
	}
}
