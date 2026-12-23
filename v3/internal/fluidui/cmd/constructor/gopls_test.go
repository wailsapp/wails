package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
)

func TestFileURIsOnEachSystem(t *testing.T) {
	for path, want := range map[string]string{
		"/Users/a/views/notes.go":   "file:///Users/a/views/notes.go",
		"C:/Users/a/views/notes.go": "file:///C:/Users/a/views/notes.go",
		"/Users/a b/notes.go":       "file:///Users/a%20b/notes.go",
	} {
		if got := slashedURI(path); got != want {
			t.Errorf("%s: %s", path, got)
		}
	}
	if goplsBinary("windows") != "gopls.exe" || goplsBinary("darwin") != "gopls" {
		t.Fatal("the name go install gives it")
	}
}

func labels(items []constructor.Completion) string {
	var names []string
	for _, item := range items {
		names = append(names, item.Label)
	}
	return strings.Join(names, " ")
}

// TestGoplsCompletesTheProjectAndTheToolkit runs the real gopls on a project of unsaved
// text. Set FLUIDUI_GOPLS: a first load reads the whole toolkit.
func TestGoplsCompletesTheProjectAndTheToolkit(t *testing.T) {
	if os.Getenv("FLUIDUI_GOPLS") == "" {
		t.Skip("set FLUIDUI_GOPLS to run the real gopls")
	}
	if _, err := findGopls(); err != nil {
		t.Skip(err)
	}
	checkout, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	sum, err := os.ReadFile(filepath.Join(checkout, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	module, err := os.ReadFile(filepath.Join(checkout, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	// The toolkit's own requirements, so that nothing has to be fetched.
	_, requirements, _ := strings.Cut(string(module), "\n")
	requirements = strings.ReplaceAll(requirements, "=> ./", "=> "+checkout+"/")
	write := func(name, text string) string {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("go.mod", "module example.com/notes\n"+requirements+"\nrequire github.com/wailsapp/wails/v3 v3.0.0\n\nreplace github.com/wailsapp/wails/v3 => "+checkout+"\n")
	write("go.sum", string(sum))
	file := write("notes.go", "package notes\n\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui\"\n\ntype Note struct {\n\tTitle fluidui.Property[string]\n}\n")
	session, err := goplsFor(root)
	if err != nil {
		t.Fatal(err)
	}
	defer closeGopls()
	// Unsaved text: the file on disk has neither of these functions.
	own := "package notes\n\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui\"\n\ntype Note struct {\n\tTitle fluidui.Property[string]\n}\n\nfunc use(n Note) {\n\tn.\n}\n"
	items, err := session.complete(file, own, 9, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(labels(items), "Title") {
		t.Fatalf("the project's own field is missing: %s", labels(items))
	}
	toolkit := strings.Replace(own, "n.\n", "_ = fluidui.Bu\n", 1)
	items, err = session.complete(file, toolkit, 9, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(labels(items), "Button") {
		t.Fatalf("the toolkit is missing: %s", labels(items))
	}
}

func TestWindowsURIsGoBackToPaths(t *testing.T) {
	if got := slashedPath("/C:/Users/a/notes.go", "windows"); got != `C:\Users\a\notes.go` {
		t.Fatalf("windows: %s", got)
	}
	if got := slashedPath("/Users/a/notes.go", "darwin"); got != "/Users/a/notes.go" {
		t.Fatalf("darwin: %s", got)
	}
}

// What gopls publishes is kept per document: errors and warnings, not hints, and an
// empty publication clears a document. Each change has a new stamp.
func TestPublishedDiagnosticsAreKeptPerDocument(t *testing.T) {
	s := &goplsSession{diagnostics: map[string][]constructor.Diagnostic{}}
	dir := t.TempDir()
	notes, main := filepath.Join(dir, "notes.go"), filepath.Join(dir, "main.go")
	publish := func(file, diagnostics string) {
		s.publish([]byte(`{"uri":"` + fileURI(file) + `","diagnostics":[` + diagnostics + `]}`))
	}
	publish(notes, `{"range":{"start":{"line":8}},"severity":1,"message":"undefined: z"},{"range":{"start":{"line":2}},"severity":4,"message":"hint"}`)
	publish(main, `{"range":{"start":{"line":0}},"severity":2,"message":"unused"}`)
	stamp, found, changed := s.found(0)
	if !changed || len(found) != 2 {
		t.Fatalf("found %+v", found)
	}
	if found[0].File != main || !found[0].Warning || found[1].Line != 9 || found[1].Message != "undefined: z" {
		t.Fatalf("found %+v", found)
	}
	if _, _, changed := s.found(stamp); changed {
		t.Fatal("nothing new, but changed")
	}
	publish(notes, ``)
	if _, found, changed := s.found(stamp); !changed || len(found) != 1 || found[0].File != main {
		t.Fatalf("after clearing notes.go: %+v", found)
	}
}

// TestGoplsChecksUnsavedText runs the real gopls on text that was never saved, and on
// the file again once that text is handed back. Set FLUIDUI_GOPLS.
func TestGoplsChecksUnsavedText(t *testing.T) {
	if os.Getenv("FLUIDUI_GOPLS") == "" {
		t.Skip("set FLUIDUI_GOPLS to run the real gopls")
	}
	if _, err := findGopls(); err != nil {
		t.Skip(err)
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/notes\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "notes.go")
	if err := os.WriteFile(file, []byte("package notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	session, err := goplsFor(root)
	if err != nil {
		t.Fatal(err)
	}
	defer closeGopls()
	if err := session.waitReady(); err != nil {
		t.Fatal(err)
	}
	wait := func(what string, ok func([]constructor.Diagnostic) bool) {
		t.Helper()
		deadline := time.Now().Add(goplsStartLimit)
		for {
			if _, found, _ := session.found(0); ok(found) {
				return
			}
			if time.Now().After(deadline) {
				_, found, _ := session.found(0)
				t.Fatalf("%s: %+v", what, found)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	if err := session.sync(file, "package notes\n\nfunc broken() int {\n\treturn missing\n}\n"); err != nil {
		t.Fatal(err)
	}
	wait("the unsaved error", func(found []constructor.Diagnostic) bool {
		return len(found) == 1 && found[0].Line == 4 && strings.Contains(found[0].Message, "missing") && found[0].File == file
	})
	if err := session.drop(file); err != nil {
		t.Fatal(err)
	}
	wait("the file on disk, which is fine", func(found []constructor.Diagnostic) bool { return len(found) == 0 })
}
