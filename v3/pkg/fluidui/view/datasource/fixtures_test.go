package datasource_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

var update = flag.Bool("update", false, "write the generated fixtures")

// beforeObject is a note. Its generated struct is in internal/before.
func beforeObject(t *testing.T) *dataobject.Object {
	t.Helper()
	object := dataobject.New("note")
	for _, field := range [][2]string{{"Title", "string"}, {"Body", "text"}, {"Done", "bool"}, {"Tags", "[]string"}, {"Made", "time"}} {
		if _, _, err := object.AddField(field[0], field[1]); err != nil {
			t.Fatal(err)
		}
	}
	return object
}

// afterObject is the same note after three changes: Title renamed, Body removed and
// Mood added. Its generated struct is in internal/after.
func afterObject(t *testing.T) *dataobject.Object {
	t.Helper()
	object := beforeObject(t)
	if err := object.RenameField("Title", "Heading"); err != nil {
		t.Fatal(err)
	}
	if _, err := object.RetireField("Body"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := object.AddField("Mood", "string"); err != nil {
		t.Fatal(err)
	}
	return object
}

func hookedObject(t *testing.T) *dataobject.Object {
	t.Helper()
	object := dataobject.New("note")
	for _, name := range []string{"Title", "Stamp"} {
		if _, _, err := object.AddField(name, "string"); err != nil {
			t.Fatal(err)
		}
	}
	return object
}

// The generated structs these tests compile are what viewgen writes now. Regenerate
// them with go test ./pkg/fluidui/view/datasource -run TestFixturesAreWhatSyncWrites -update.
func TestFixturesAreWhatSyncWrites(t *testing.T) {
	for name, object := range map[string]*dataobject.Object{"before": beforeObject(t), "after": afterObject(t), "hooked": hookedObject(t)} {
		source, err := viewgen.ObjectSource(name, object)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join("internal", name, "note_gen.go")
		if *update {
			if err := os.WriteFile(path, source, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		existing, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(existing) != string(source) {
			t.Fatalf("%s is not what viewgen writes:\n%s", path, source)
		}
	}
}
