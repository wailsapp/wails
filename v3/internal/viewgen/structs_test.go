package viewgen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const notesSource = `package views

import "github.com/wailsapp/wails/v3/pkg/fluidui"

type Note struct {
	ID    string
	Title string
	Words float64
	Tags  []string
	Done  bool
	Stamp int
	draft string
}

type Notes struct {
	Items   fluidui.Property[[]Note]
	Current fluidui.Property[Note]
	Filter  fluidui.Property[string]
	Other   fluidui.Property[Outside]
}

// Outside is a struct, so it could be bound, were it not an interface.
type Outside interface{ Run() }

func (n *Notes) Reload() error                     { return nil }
func (n *Notes) Remove(note Note) error            { return nil }
func (n *Notes) Rename(note Note, to string) error { return nil }
func (n *Notes) Count(words string) error          { return nil }
func (n *Notes) Save() fluidui.Snapshot            { return fluidui.With(&n.Current, n.Remove) }
func (n *Notes) Plain() string                     { return "" }
`

func notesProject(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "views")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"notes.view.json": "{}", "notes.go": notesSource} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// The Go struct is the truth, read once: the manifest says what it holds, and the
// fields a view can bind by name are listed as properties of their own, as a view
// binds them: an int as a number.
func TestAStructIsReadFromItsGoSource(t *testing.T) {
	dir := notesProject(t)
	data, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	fields := []Field{{Name: "id", Type: "string", Go: "ID"}, {Name: "title", Type: "string"}, {Name: "words", Type: "float64"}, {Name: "tags", Type: "[]string"}, {Name: "done", Type: "bool"}, {Name: "stamp", Type: "int"}}
	want := []Property{
		{Name: "notes.current", Type: "Note", Fields: fields},
		{Name: "notes.current.done", Type: "bool"}, {Name: "notes.current.id", Type: "string"}, {Name: "notes.current.stamp", Type: "float64"},
		{Name: "notes.current.tags", Type: "[]string"}, {Name: "notes.current.title", Type: "string"}, {Name: "notes.current.words", Type: "float64"},
		{Name: "notes.filter", Type: "string"},
		{Name: "notes.items", Type: "[]Note", Fields: fields},
	}
	if !reflect.DeepEqual(manifest.Properties, want) {
		t.Fatalf("properties:\n%+v\nwant\n%+v", manifest.Properties, want)
	}
	if !reflect.DeepEqual(manifest.Actions, []string{"notes.reload", "notes.remove", "notes.save"}) {
		t.Fatalf("actions %v", manifest.Actions)
	}
	if !reflect.DeepEqual(manifest.ActionArgs, map[string]string{"notes.remove": "Note"}) {
		t.Fatalf("action arguments %v", manifest.ActionArgs)
	}
}

func TestRegisterHandlesStructsAndTheirActions(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(notesProject(t), GeneratedFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		`view.BindStruct(b, "notes.current", &notes.Current)`,
		`view.BindRows(b, "notes.items", &notes.Items)`,
		`view.Bind(b, "notes.filter", &notes.Filter)`,
		`b.Action("notes.reload", notes.Reload)`,
		`view.ActionOf(b, "notes.remove", notes.Remove)`,
		`b.ActionWith("notes.save", notes.Save())`,
	} {
		if !strings.Contains(string(data), line) {
			t.Errorf("missing %s in\n%s", line, data)
		}
	}
}

// A manifest with no structs in it has none of the new keys, so nothing a project
// has already generated changes.
func TestAManifestWithoutStructsStaysAsItWas(t *testing.T) {
	data, err := manifestFor([]*model{{name: "Home", properties: []member{{"message", "Message"}}, kinds: map[string]string{"Message": "string"}, actions: []action{{member: member{"greet", "Greet"}}}}}, dataPlan{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "fields") || strings.Contains(string(data), "actionArgs") {
		t.Fatalf("manifest changed:\n%s", data)
	}
}

func TestAddPropertyHoldsAStructAndWritesOneThatIsMissing(t *testing.T) {
	dir := editProject(t, "notes.go", "package views\n\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui\"\n\ntype Notes struct {\n\tTitle fluidui.Property[string]\n}\n")
	if _, err := AddProperty(dir, "notes.Items", "[]Note"); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	gofmtClean(t, got)
	contains(t, got, "Items fluidui.Property[[]Note]", "type Note struct {", "ID    string", "Title string")
	if _, err := AddProperty(dir, "notes.Current", "Note"); err != nil {
		t.Fatal(err)
	}
	contains(t, read(t, dir, "notes.go"), "Current fluidui.Property[Note]")
	if strings.Count(read(t, dir, "notes.go"), "type Note struct") != 1 {
		t.Fatal("the struct was written twice")
	}
	var manifest Manifest
	if err := json.Unmarshal([]byte(read(t, dir, ManifestFile)), &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Structs) != 1 || manifest.Structs[0].Name != "Note" {
		t.Fatalf("structs = %+v", manifest.Structs)
	}
	if !strings.Contains(read(t, dir, GeneratedFile), "view.BindRows(b") {
		t.Fatalf("not registered:\n%s", read(t, dir, GeneratedFile))
	}
}

func TestAddPropertyRefusesWhatCannotBeARow(t *testing.T) {
	dir := editProject(t, "notes.go", "package views\n\ntype Notes struct{}\n\ntype Kind int\n")
	for kind, want := range map[string]string{"[]Notes": "state of a view", "Kind": "not a struct", "map[string]int": "not a property type"} {
		if _, err := AddProperty(dir, "notes.Items", kind); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v", kind, err)
		}
	}
	if strings.Contains(read(t, dir, "notes.go"), "Items") {
		t.Fatal("a refusal wrote something")
	}
}

func TestRemovePropertyTakesTheStructItBrought(t *testing.T) {
	original := "package views\n\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui\"\n\ntype Notes struct {\n\tTitle fluidui.Property[string]\n}\n"
	dir := editProject(t, "notes.go", original)
	if _, err := AddProperty(dir, "notes.Items", "[]Note"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveProperty(dir, "notes.Items", "[]Note"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "notes.go"); got != original {
		t.Fatalf("not as it was:\n%s", got)
	}
}

func TestRemovePropertyKeepsAStructSomeoneChangedOrUses(t *testing.T) {
	for name, change := range map[string]func(string) string{
		"changed": func(text string) string {
			return strings.Replace(text, "\tTitle string\n", "\tTitle string\n\tBody  string\n", 1)
		},
		"used": func(text string) string { return text + "\nfunc first(notes []Note) Note { return notes[0] }\n" },
	} {
		t.Run(name, func(t *testing.T) {
			dir := editProject(t, "notes.go", "package views\n\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui\"\n\ntype Notes struct {\n\tTitle fluidui.Property[string]\n}\n")
			if _, err := AddProperty(dir, "notes.Items", "[]Note"); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "notes.go")
			if err := os.WriteFile(path, []byte(change(read(t, dir, "notes.go"))), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := RemoveProperty(dir, "notes.Items", "[]Note"); err != nil {
				t.Fatal(err)
			}
			got := read(t, dir, "notes.go")
			if strings.Contains(got, "Items") || !strings.Contains(got, "type Note struct") {
				t.Fatalf("got:\n%s", got)
			}
		})
	}
}

func TestAnActionThatTakesARowIsWrittenReadAndKept(t *testing.T) {
	dir := notesProject(t)
	if _, err := AddActionTaking(dir, "notes.Pick", "", "Note"); err != nil {
		t.Fatal(err)
	}
	contains(t, read(t, dir, "notes.go"), "// Pick runs with the row a person chose.", "func (n *Notes) Pick(row Note) error {")
	if _, err := AddActionTaking(dir, "notes.Lost", "", "Missing"); err == nil {
		t.Fatal("an action took a struct that is not there")
	}
	method, err := ReadMethod(dir, "notes.Pick")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteMethod(dir, "notes.Pick", strings.Replace(method.Source, "row Note", "row string", 1), method.Hash); err == nil || !strings.Contains(err.Error(), "keep the signature") {
		t.Fatalf("a changed signature gave %v", err)
	}
	written, err := WriteMethod(dir, "notes.Pick", strings.Replace(method.Source, "return nil", "_ = row\n\treturn nil", 1), method.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(written.Source, "_ = row") {
		t.Fatalf("source = %s", written.Source)
	}
	if _, err := AddActionTaking(dir, "notes.Stub", "", "Note"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveAction(dir, "notes.Stub"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveAction(dir, "notes.Pick"); err == nil {
		t.Fatal("removed an action with code in it")
	}
}
