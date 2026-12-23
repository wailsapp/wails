package viewgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// outsideViews is a model with one of each kind of member a removal treats
// differently.
const outsideViews = `package views

import "github.com/wailsapp/wails/v3/pkg/fluidui"

type Notes struct {
	Message fluidui.Property[string]
	Name    fluidui.Property[string]
	Spare   fluidui.Property[string]
	Noted   fluidui.Property[string] // why it matters
}

// Unused is an action notes.view.json can call.
func (n *Notes) Unused() error {
	return nil
}

// Written saves.
func (n *Notes) Written() error {
	println("saving")
	return nil
}
`

// outsideProject lays the views out as a project: main.go is not in their package,
// and that is where the blank template used to set a property.
func outsideProject(t *testing.T, main string) string {
	t.Helper()
	dir := editProject(t, "notes.go", outsideViews)
	root := filepath.Dir(dir)
	write(t, root, "go.mod", "module example\n")
	write(t, root, "main.go", main)
	return dir
}

func TestRemoveLooksAtTheWholeProject(t *testing.T) {
	dir := outsideProject(t, `package main

func main() {
	notes := &views.Notes{}
	notes.Message.Set("Hello")
}
`)
	err := RemoveProperty(dir, "notes.Message", "")
	if err == nil || !strings.Contains(err.Error(), "main.go:5 uses Message") {
		t.Fatalf("removing what main.go sets gave %v", err)
	}
	if !strings.Contains(read(t, dir, "notes.go"), "Message") {
		t.Fatal("the property went anyway")
	}
}

func TestRemoveCountsOnlyTheModelsOwnKeys(t *testing.T) {
	dir := outsideProject(t, `package main

func main() {
	application.New(application.Options{Name: "notes"})
}
`)
	if err := RemoveProperty(dir, "notes.Name", ""); err != nil {
		t.Fatalf("another struct's key kept it: %v", err)
	}
	dir = outsideProject(t, `package main

var notes = views.Notes{Name: "x"}
`)
	if err := RemoveProperty(dir, "notes.Name", ""); err == nil {
		t.Fatal("removed a field the model's literal sets")
	}
}

func TestRemoveIgnoresPackagingAndReadsWhatDoesNotParse(t *testing.T) {
	dir := outsideProject(t, "package main\n")
	root := filepath.Dir(dir)
	build := filepath.Join(root, "build", "ios")
	if err := os.MkdirAll(build, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, build, "main.go", "package main\n\nvar _ = options.Spare\n")
	if err := RemoveProperty(dir, "notes.Spare", ""); err != nil {
		t.Fatalf("packaging kept it: %v", err)
	}
	write(t, root, "broken.go", "package main\n\nfunc main( { home.Message.Set(\"x\") }\n")
	if err := RemoveProperty(dir, "notes.Message", ""); err == nil || !strings.Contains(err.Error(), "broken.go does not parse") {
		t.Fatalf("a file that does not parse gave %v", err)
	}
}

func TestRemoveLooksAtTheViewsTests(t *testing.T) {
	dir := outsideProject(t, "package main\n")
	write(t, dir, "notes_test.go", "package views\n\nvar _ = (&Notes{}).Spare\n")
	if err := RemoveProperty(dir, "notes.Spare", ""); err == nil || !strings.Contains(err.Error(), "notes_test.go") {
		t.Fatalf("a test that would stop compiling gave %v", err)
	}
}

func TestAWrittenActionThatMainCallsIsUsed(t *testing.T) {
	dir := outsideProject(t, `package main

func main() {
	notes := &views.Notes{}
	_ = notes.Written()
}
`)
	uses, err := Uses(dir, "notes.view.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, use := range uses {
		if use.Name == "notes.written" && !use.Used {
			t.Fatalf("what main.go calls reads as unused: %+v", use)
		}
	}
}

func TestUsesAgreesWithRemove(t *testing.T) {
	dir := outsideProject(t, `package main

func main() {
	notes := &views.Notes{}
	notes.Message.Set("Hello")
}
`)
	write(t, dir, "notes.view.json", `{"bindings": {"value": {"source": "notes.name"}}}`)
	write(t, dir, "other.view.json", `{"bindings": {"value": {"source": "notes.spare"}}}`)
	uses, err := Uses(dir, "notes.view.json")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]MemberUse{}
	for _, use := range uses {
		got[use.Name] = use
	}
	for name, want := range map[string]struct{ used, refused bool }{
		"notes.message": {used: true, refused: true},
		"notes.name":    {}, // Only the view being edited uses it, and that is not read.
		"notes.spare":   {used: true, refused: true},
		"notes.noted":   {refused: true},
		"notes.unused":  {},
		"notes.written": {refused: true},
	} {
		use, ok := got[name]
		if !ok || use.Used != want.used || (use.Refusal != "") != want.refused {
			t.Errorf("%s = %+v, want %+v", name, use, want)
		}
	}
	if !got["notes.message"].Property || got["notes.unused"].Property {
		t.Fatalf("kinds are wrong: %+v", got)
	}
	// What it calls removable is removed; what it refuses is refused the same way.
	if err := RemoveAction(dir, "notes.Unused"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveAction(dir, "notes.Written"); err == nil || err.Error() != got["notes.written"].Refusal {
		t.Fatalf("refused with %v, Uses said %q", err, got["notes.written"].Refusal)
	}
}
