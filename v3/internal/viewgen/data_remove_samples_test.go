package viewgen

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A field that a sample gives a value could be neither removed nor forced out: its
// value stayed behind in the sample, and the object no longer checked.
func TestAFieldWithSampleValuesCanBeRemoved(t *testing.T) {
	dir := dataProject(t)
	newNote(t, dir)
	if _, err := UpdateObject(dir, "note", func(object *dataobject.Object) error {
		return ApplySamples(object, []map[string]any{
			{"Title": "First", "Body": "Some words"},
			{"Title": "Second", "Body": "More words"},
		}, nil)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := RemoveField(dir, "note", "Body", false, nil); err != nil {
		t.Fatalf("a field with sample values could not be removed: %v", err)
	}
	object, err := LoadObject(dir, "note")
	if err != nil {
		t.Fatal(err)
	}
	if len(object.Samples) != 2 {
		t.Fatalf("the samples went: %v", object.Samples)
	}
	for _, sample := range object.Samples {
		if _, kept := sample["body"]; kept {
			t.Fatalf("a sample kept the removed field: %v", sample)
		}
		if sample["title"] == nil {
			t.Fatalf("a sample lost its title: %v", sample)
		}
	}
}
