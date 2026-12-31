package dataobject

import (
	"fmt"
	"testing"
)

// A field that a sample gives a value could not be removed: its value stayed in the
// sample, which then named a field the object no longer had.
func TestRetiringAFieldTakesItOutOfTheSamples(t *testing.T) {
	object := sample()
	object.Samples = []map[string]any{
		{"title": "First", "done": true},
		{"Title": "Second", "Done": false},
		{"title": "Third"},
	}
	if _, err := object.RetireField("Done"); err != nil {
		t.Fatal(err)
	}
	if err := object.Validate(); err != nil {
		t.Fatalf("the object is not valid after a field was retired: %v", err)
	}
	for index, sample := range object.Samples {
		if _, kept := sample["done"]; kept {
			t.Fatalf("sample %d still has done: %v", index+1, sample)
		}
		if _, kept := sample["Done"]; kept {
			t.Fatalf("sample %d still has Done: %v", index+1, sample)
		}
	}
	if object.Samples[0]["title"] != "First" || object.Samples[1]["Title"] != "Second" {
		t.Fatalf("other values were lost: %v", object.Samples)
	}
}

// A sample's key names the field Field finds for it, which may be another field than
// the one retired when a retired field's name is spelled as another field's ID: Code
// has the ID sku, and Sku is the retired field's name.
func TestRetiringAFieldKeepsWhatTheSamplesGiveTheOthers(t *testing.T) {
	for _, c := range []struct {
		name, fields      string
		sample, remaining map[string]any
	}{
		{"Code first", `{"id": "sku", "name": "Code", "type": "string"}, {"id": "legacy", "name": "Sku", "type": "string"}`,
			map[string]any{"id": "p1", "sku": "ABC", "Sku": "old"}, map[string]any{"id": "p1", "sku": "ABC"}},
		{"Sku first", `{"id": "legacy", "name": "Sku", "type": "string"}, {"id": "sku", "name": "Code", "type": "string"}`,
			map[string]any{"id": "p1", "sku": "old", "Code": "ABC"}, map[string]any{"id": "p1", "Code": "ABC"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			object, err := Parse("product", []byte(`{"version": 1, "name": "Product", "table": "product", "fields": [
				{"id": "id", "name": "ID", "type": "string", "key": true}, `+c.fields+`]}`))
			if err != nil {
				t.Fatal(err)
			}
			object.Samples = []map[string]any{c.sample}
			if err := object.Validate(); err != nil {
				t.Fatal(err)
			}
			if _, err := object.RetireField("legacy"); err != nil {
				t.Fatal(err)
			}
			if err := object.Validate(); err != nil {
				t.Fatalf("the object is not valid after a field was retired: %v", err)
			}
			if fmt.Sprint(object.Samples[0]) != fmt.Sprint(c.remaining) {
				t.Fatalf("the sample is %v after Sku was retired, want %v", object.Samples[0], c.remaining)
			}
		})
	}
}
