package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func viewProject(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	if err := os.WriteFile("go.mod", []byte("module example\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("views", 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestNewViewPairsAViewWithAGoType(t *testing.T) {
	viewProject(t)
	if err := EditNewView("about"); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join("views", "about.go"))
	if err != nil || !strings.Contains(string(source), "type About struct") {
		t.Fatalf("%s %v", source, err)
	}
	manifest, err := os.ReadFile(filepath.Join("views", "views.manifest.json"))
	if err != nil || !strings.Contains(string(manifest), "about.message") || !strings.Contains(string(manifest), "about.refresh") {
		t.Fatalf("the new names should already be usable: %s %v", manifest, err)
	}
}

// wails3 dev rebuilds when Go changes, so these must change none.
func TestNewComponentAndThemeChangeNoGo(t *testing.T) {
	viewProject(t)
	if err := EditNewView("home"); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join("views", "views_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := EditNewComponent("stat-tile"); err != nil {
		t.Fatal(err)
	}
	if err := EditNewTheme("brand"); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join("views", "views_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("views_gen.go changed:\n%s", after)
	}
}

// An agent writes through MCP and then checks, and the check syncs: the write is
// only safe if neither step changes Go.
func TestMCPWriteOfANewComponentChangesNoGo(t *testing.T) {
	viewProject(t)
	if err := EditNewView("home"); err != nil {
		t.Fatal(err)
	}
	working, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(working)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join("views", "views_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	server := &mcpServer{root: root, token: "secret", editCheck: checksFine}
	input := mcpViewWriteInput{mcpAuthInput: mcpAuthInput{Token: "secret"}, File: "views/components/tile.component.json", Content: newComponentTemplate}
	if _, _, err := server.viewWrite(t.Context(), nil, input); err != nil {
		t.Fatal(err)
	}
	if err := syncViewsQuietly(); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join("views", "views_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("views_gen.go changed:\n%s", after)
	}
}

func TestNewFilesNeverReplaceWork(t *testing.T) {
	viewProject(t)
	if err := EditNewView("about"); err != nil {
		t.Fatal(err)
	}
	if err := EditNewComponent("stat-tile"); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join("views", "components", "stat-tile.component.json")
	if err := os.WriteFile(file, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EditNewComponent("stat-tile"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("err = %v", err)
	}
	if data, _ := os.ReadFile(file); string(data) != "mine" {
		t.Fatal("existing file was replaced")
	}
}

func TestNewChecksNamesAndProject(t *testing.T) {
	viewProject(t)
	for _, name := range []string{"Bad", "a b", "../up", ""} {
		if err := EditNewTheme(name); err == nil {
			t.Fatalf("%q was accepted", name)
		}
	}
	if err := EditNewView("two-words"); err == nil || !strings.Contains(err.Error(), "one word") {
		t.Fatalf("err = %v", err)
	}
	t.Chdir(t.TempDir())
	if err := EditNewTheme("brand"); err == nil || !strings.Contains(err.Error(), "project directory") {
		t.Fatalf("err = %v", err)
	}
}

func TestImportThemeWritesAThemeFile(t *testing.T) {
	viewProject(t)
	if err := EditNewView("about"); err != nil {
		t.Fatal(err)
	}
	css := filepath.Join(t.TempDir(), "globals.css")
	if err := os.WriteFile(css, []byte(`:root { --primary: oklch(0.205 0 0); --font-sans: Inter; }`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EditImportTheme(css, "imported"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join("views", "themes", "imported.theme.json"))
	if err != nil || !strings.Contains(string(data), `"primary": "#171717"`) {
		t.Fatalf("%s %v", data, err)
	}
}

func TestSelectViewPrefersWhatMainOpensFirst(t *testing.T) {
	viewProject(t)
	for _, name := range []string{"about", "preferences"} {
		if err := EditNewView(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile("main.go", []byte(`package main
var a = "preferences.view.json"
var b = "about.view.json"
`), 0o644); err != nil {
		t.Fatal(err)
	}
	view, err := selectView("")
	if err != nil || filepath.Base(view) != "preferences.view.json" {
		t.Fatalf("view = %q, err = %v", view, err)
	}
}
