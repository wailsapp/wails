package viewgen

import (
	"encoding/json"
	"errors"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// UpdateObject writes a change as the commands write theirs, and syncs what is
// generated from it.
func TestUpdateObjectWritesAndSyncs(t *testing.T) {
	dir := dataProject(t)
	newNote(t, dir)
	change, err := UpdateObject(dir, "note", func(object *dataobject.Object) error {
		field, _ := object.Field("Done")
		field.Label = "Finished"
		object.Computed = append(object.Computed, dataobject.Computed{ID: "shout", Name: "Shout", Expr: "upper(title)"})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if change.Object != "note" || change.Why != whyLive {
		t.Fatalf("change = %+v", change)
	}
	object, err := LoadObject(dir, "note")
	if err != nil {
		t.Fatal(err)
	}
	if field, _ := object.Field("Done"); field.Label != "Finished" || len(object.Computed) != 1 {
		t.Fatalf("not written: %+v", object)
	}
	data, err := dataobject.Marshal(object)
	if err != nil || readText(t, filepath.Join(dir, dataobject.Folder, "note"+dataobject.Extension)) != string(data) {
		t.Fatalf("not written as Marshal writes it: %v", err)
	}
	if !strings.Contains(readText(t, filepath.Join(dir, GeneratedFile)), "Note") {
		t.Fatal("views_gen.go was not synced")
	}
}

// A change that fails, or leaves the object invalid, writes nothing.
func TestUpdateObjectWritesNothingThatDoesNotCheck(t *testing.T) {
	dir := dataProject(t)
	newNote(t, dir)
	path := filepath.Join(dir, dataobject.Folder, "note"+dataobject.Extension)
	before := readText(t, path)
	if _, err := UpdateObject(dir, "note", func(*dataobject.Object) error { return errors.New("no") }); err == nil {
		t.Fatal("a failed change was not reported")
	}
	if _, err := UpdateObject(dir, "note", func(object *dataobject.Object) error {
		object.Fields[1].Name = "lower"
		return nil
	}); err == nil {
		t.Fatal("an invalid object was accepted")
	}
	if _, err := UpdateObject(dir, "missing", func(*dataobject.Object) error { return nil }); !errors.Is(err, ErrNoObject) {
		t.Fatalf("a missing object: %v", err)
	}
	if readText(t, path) != before {
		t.Fatal("a refused change was written")
	}
}

// Renames made in one change are followed together: each name a view wrote is the
// thing it named before the change, so a chain of renames, or a swap, does not run two
// names into one.
func TestRenamesInOneChangeAreFollowedTogether(t *testing.T) {
	for _, c := range []struct {
		name     string
		renames  map[string]string // field or computed value, before and after
		bindings map[string]string // the input, and what it binds after the change
		columns  string
	}{
		{"a chain", map[string]string{"Content": "Headline", "Headline": "Summary", "Quiet": "Loud", "Loud": "Calm"},
			map[string]string{"content": "notes.current.headline", "headline": "notes.current.summary"}, `"columns": ["calm", "loud"]`},
		{"a swap", map[string]string{"Content": "Headline", "Headline": "Content", "Quiet": "Loud", "Loud": "Quiet"},
			map[string]string{"content": "notes.current.headline", "headline": "notes.current.content"}, `"columns": ["quiet", "loud"]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := dataProject(t)
			newNote(t, dir)
			if _, err := UpdateObject(dir, "note", func(object *dataobject.Object) error {
				if err := ApplyComputed(object, "Shout", "upper(title)", nil); err != nil {
					return err
				}
				return ApplyComputed(object, "Whisper", "lower(title)", nil)
			}); err != nil {
				t.Fatal(err)
			}
			// Names that are not their IDs, so that only a rename's own names are read.
			for _, rename := range [][2]string{{"Title", "Headline"}, {"Body", "Content"}} {
				if _, err := RenameField(dir, "note", rename[0], rename[1]); err != nil {
					t.Fatal(err)
				}
			}
			for _, rename := range [][2]string{{"Shout", "Loud"}, {"Whisper", "Quiet"}} {
				if _, err := RenameComputed(dir, "note", rename[0], rename[1]); err != nil {
					t.Fatal(err)
				}
			}
			view := filepath.Join(dir, "notes.view.json")
			put(t, view, `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "note", "name": "notes"}},
	{"id": "content", "type": "input", "bindings": {"value": {"source": "notes.current.content", "mode": "twoWay"}}},
	{"id": "headline", "type": "input", "bindings": {"value": {"source": "notes.current.headline", "mode": "twoWay"}}},
	{"id": "table", "type": "table", "props": {"columns": ["loud", "quiet"]}, "bindings": {"rows": {"source": "notes.rows", "mode": "oneWay"}}}
]}}]}`)
			if _, err := UpdateObject(dir, "note", func(object *dataobject.Object) error {
				for i := range object.Fields {
					if to, ok := c.renames[object.Fields[i].Name]; ok {
						object.Fields[i].Name = to
					}
				}
				for i := range object.Computed {
					if to, ok := c.renames[object.Computed[i].Name]; ok {
						object.Computed[i].Name = to
					}
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			got := readText(t, view)
			// Each input is read by its ID: after a swap the view still holds both names,
			// so only which input holds which shows that the fields' renames were followed.
			var project viewdoc.Project
			if err := json.Unmarshal([]byte(got), &project); err != nil {
				t.Fatal(err)
			}
			bound := map[string]string{}
			project.Windows[0].Root.Walk(func(node *viewdoc.Node) bool {
				if bindings, _ := node.Bindings(); bindings["value"].Source != "" {
					bound[node.ID] = bindings["value"].Source
				}
				return true
			})
			if !maps.Equal(bound, c.bindings) {
				t.Errorf("the inputs bind %v, want %v", bound, c.bindings)
			}
			if !strings.Contains(got, c.columns) {
				t.Errorf("%s not in the view", c.columns)
			}
			if t.Failed() {
				t.Log(got)
			}
		})
	}
}
