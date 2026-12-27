package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const constructorProject = `{"version": 1, "name": "Desk", "theme": {"accent": "#0f766e"},
  "database": {"tables": [{"name": "tickets", "columns": [{"name": "title", "type": "text"}]}]},
  "windows": [
    {"id": "main", "name": "Desk", "title": "Desk", "width": 640, "height": 480, "main": true, "minWidth": 320,
     "root": {"id": "page", "type": "page", "children": [
       {"id": "title", "type": "heading", "templateName": "Heading", "props": {"text": "Tickets", "level": 1}},
       {"id": "tickets", "type": "table", "props": {"source": "tickets", "columns": ["Title=title"]}},
       {"id": "add", "type": "database-form", "props": {"source": "tickets"}}]}},
    {"id": "about", "name": "About", "title": "About", "width": 300, "height": 200, "root": {"id": "about-page", "type": "page"}}]}`

func constructorFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "constructor.json"), []byte(constructorProject), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "logo.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestImportWritesViewsThatPassTheCheckAndSaysWhatStayedBehind(t *testing.T) {
	source, views := constructorFolder(t), t.TempDir()
	var out bytes.Buffer
	if err := runImport(source, views, false, &out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"main.view.json", "about.view.json", "assets/logo.png", "data/ticket.data.json"} {
		if _, err := os.Stat(filepath.Join(views, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	report := out.String()
	for _, want := range []string{
		"Came across in another form (1):",
		"main.view.json tickets table.source:",
		"Set in Go or build/config.yml instead (1):",
		"main.view.json minWidth: minWidth is 320 here",
		`The main window is main.view.json. Show it from main.go with view.LoadView(views.Files, "main.view.json", bindings).`,
	} {
		if !strings.Contains(report, want) {
			t.Errorf("the report lacks %q:\n%s", want, report)
		}
	}
	// The Database form is a form on the tickets data-source, which wails3 edit
	// import constructor gives Go with wails3 edit sync before it checks the views.
	main, err := os.ReadFile(filepath.Join(views, "main.view.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"type": "data-source"`, `"submit": "tickets.save"`, `"source": "tickets.current.title"`} {
		if !strings.Contains(string(main), want) {
			t.Errorf("main.view.json lacks %s", want)
		}
	}
	if err := runCheck(os.DirFS(views), false); err == nil || !strings.Contains(err.Error(), "wails3 edit sync") {
		t.Fatalf("before a sync the check says %v", err)
	}
}

func TestImportWritesNothingOverAViewThatIsThere(t *testing.T) {
	source, views := constructorFolder(t), t.TempDir()
	if err := os.WriteFile(filepath.Join(views, "about.view.json"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := runImport(source, views, false, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "about.view.json") {
		t.Fatalf("err = %v", err)
	}
	if data, _ := os.ReadFile(filepath.Join(views, "about.view.json")); string(data) != "mine" {
		t.Fatal("a person's view was replaced")
	}
	if _, err := os.Stat(filepath.Join(views, "main.view.json")); err == nil {
		t.Fatal("part of the project was written")
	}
}

func TestImportReportsAsJSONForTools(t *testing.T) {
	var out bytes.Buffer
	if err := runImport(constructorFolder(t), t.TempDir(), true, &out); err != nil {
		t.Fatal(err)
	}
	var report struct {
		Views []string
		Files []string
		Notes []struct{ Kind, View, Node, Component, Property, Reason string }
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if len(report.Views) != 2 || report.Views[0] != "main.view.json" || len(report.Files) != 4 || len(report.Notes) == 0 {
		t.Fatalf("report %+v", report)
	}
}

// A write that fails part way takes back what it wrote, and only that.
func TestWriteNewTakesBackWhatItWroteWhenAWriteFails(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "b"), []byte("theirs"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"a.view.json": []byte("a"), "b/c.png": []byte("c")}
	if err := writeNew(folder, []string{"a.view.json", "b/c.png"}, files); err == nil {
		t.Fatal("wrote into a file")
	}
	if _, err := os.Stat(filepath.Join(folder, "a.view.json")); err == nil {
		t.Error("a.view.json was left behind")
	}
	if data, _ := os.ReadFile(filepath.Join(folder, "b")); string(data) != "theirs" {
		t.Error("a file that was there was changed")
	}
	if err := os.WriteFile(filepath.Join(folder, "d.view.json"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(folder, []string{"d.view.json"}, map[string][]byte{"d.view.json": []byte("new")}); err == nil {
		t.Fatal("wrote over a file that appeared after the check")
	}
	if data, _ := os.ReadFile(filepath.Join(folder, "d.view.json")); string(data) != "mine" {
		t.Error("a file that appeared after the check was replaced or removed")
	}
}

// A failed import leaves nothing behind, so a second attempt, once the obstruction
// has gone, finds nothing of the first in its way.
func TestAFailedImportLeavesNothingBehind(t *testing.T) {
	source, views := constructorFolder(t), t.TempDir()
	if err := os.WriteFile(filepath.Join(views, "assets"), []byte("a file where the folder goes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runImport(source, views, false, &bytes.Buffer{}); err == nil {
		t.Fatal("the import wrote into a file")
	}
	for _, name := range []string{"about.view.json", "main.view.json"} {
		if _, err := os.Stat(filepath.Join(views, name)); err == nil {
			t.Errorf("%s was left behind", name)
		}
	}
	if err := os.Remove(filepath.Join(views, "assets")); err != nil {
		t.Fatal(err)
	}
	if err := runImport(source, views, false, &bytes.Buffer{}); err != nil {
		t.Fatalf("the second attempt: %v", err)
	}
}
