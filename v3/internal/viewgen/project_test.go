package viewgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// movedProject is a project whose go.mod is the one a template writes, with a
// toolkit that has gone. The checkout it can be pointed at sits beside it.
func movedProject(t *testing.T) (project, checkout string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	project, checkout = filepath.Join(base, "moved", "hello"), filepath.Join(base, "toolkit")
	for _, folder := range []string{"v3", toolkitEngine} {
		if err := os.MkdirAll(filepath.Join(checkout, filepath.FromSlash(folder)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(project, viewsFolder), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, viewsFolder, "home.view.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	module := `module hello

go 1.26.0

require github.com/wailsapp/wails/v3 v3.0.0-dev

// wails-fluidui is a local checkout, so this project builds against it.
replace github.com/wailsapp/wails/v3 => ../wails-fluidui/v3
replace github.com/hajimehoshi/ebiten/v2 => ../wails-fluidui/v3/internal/fluidui/native/ebiten
replace github.com/go-text/typesetting => ../wails-fluidui/v3/internal/fluidui/native/typesetting
replace example.com/mine => ../mine
`
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte(module), 0o644); err != nil {
		t.Fatal(err)
	}
	return project, checkout
}

func TestAMovedProjectIsTold(t *testing.T) {
	project, _ := movedProject(t)
	found := Locate(project)
	if found.Root != "" || found.Moved != project {
		t.Fatalf("found %+v", found)
	}
	for _, toolkit := range toolkitModules {
		if !strings.Contains(found.Note, toolkit.module) {
			t.Errorf("the note leaves out %s: %s", toolkit.module, found.Note)
		}
	}
	for _, fix := range []string{"Point at this toolkit", "wails3 edit toolkit"} {
		if !strings.Contains(found.Note, fix) {
			t.Errorf("the note does not offer %q: %s", fix, found.Note)
		}
	}
}

func TestPointAtToolkitDropsTheRetiredModules(t *testing.T) {
	project, checkout := movedProject(t)
	if _, err := PointAtToolkit(project, checkout); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, retired := range retiredToolkitModules {
		if strings.Contains(string(source), retired) {
			t.Fatalf("%s is part of the v3 module now, and its replace line stayed:\n%s", retired, source)
		}
	}
}

func TestPointAtToolkitRewritesEveryLine(t *testing.T) {
	project, checkout := movedProject(t)
	if _, err := PointAtToolkit(project, checkout); err != nil {
		t.Fatal(err)
	}
	found := Locate(project)
	if found.Root != project || found.Note != "" {
		t.Fatalf("found %+v", found)
	}
	target, err := ToolkitTarget(project)
	if err != nil {
		t.Fatal(err)
	}
	if target != filepath.Join(checkout, "v3") {
		t.Fatalf("target = %q", target)
	}
	source, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	if strings.Contains(text, "wails-fluidui/v3") {
		t.Fatalf("an old line survived:\n%s", text)
	}
	for _, kept := range []string{"example.com/mine => ../mine", "// wails-fluidui is a local checkout", "require github.com/wailsapp/wails/v3 v3.0.0-dev"} {
		if !strings.Contains(text, kept) {
			t.Fatalf("%q was lost:\n%s", kept, text)
		}
	}
	for _, toolkit := range toolkitModules {
		if want := toolkit.module + " => ../../toolkit/" + toolkit.folder; !strings.Contains(text, want) {
			t.Fatalf("no %q:\n%s", want, text)
		}
	}
}

func TestPointAtToolkitNeedsThePreparedToolkit(t *testing.T) {
	project, checkout := movedProject(t)
	if err := os.RemoveAll(filepath.Join(checkout, "v3", "internal")); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PointAtToolkit(project, checkout); err == nil {
		t.Fatal("pointed at a toolkit with no renderer")
	}
	after, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("a refused change altered go.mod")
	}
}

func TestReplacePathMatchesWhatGoAccepts(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(base, "project", "toolkit")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := replacePath(filepath.Join(base, "project"), inside); got != "./toolkit" {
		t.Fatalf("got %q", got)
	}
	if got := replacePath(filepath.Join(base, "project"), base); got != ".." {
		t.Fatalf("got %q", got)
	}
}

// The template writes the lines PointAtToolkit rewrites.
func TestToolkitModulesMatchTheTemplate(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "templates", "_views", "go.mod.tmpl"))
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(string(source), "\n") {
		if strings.HasPrefix(line, "replace ") {
			lines = append(lines, line)
		}
	}
	if len(lines) != len(toolkitModules) {
		t.Fatalf("the template has %d replace lines, and viewgen knows %d", len(lines), len(toolkitModules))
	}
	for i, toolkit := range toolkitModules {
		if !strings.HasPrefix(lines[i], "replace "+toolkit.module+" => ") || !strings.Contains(lines[i], `"%s`+toolkit.folder+`"`) {
			t.Errorf("%q does not match %+v", lines[i], toolkit)
		}
	}
}

func goProject(t *testing.T, toolkit string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "notes")
	if err := os.MkdirAll(filepath.Join(root, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	module := "module notes\n\ngo 1.26.0\n\nreplace " + wailsModule + " => " + toolkit + "\n"
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(module), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "build", "config.yml"), []byte("version: '3'\nnative: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// Constructor shows this note, so it has to be true of a project with no views.
func TestLocateSaysWhatAGoProjectIs(t *testing.T) {
	found := Locate(goProject(t, t.TempDir()))
	if found.Root != "" || found.Moved != "" || !strings.Contains(found.Note, "written in Go") {
		t.Fatalf("%+v", found)
	}
}

func TestLocateFindsAMovedGoProject(t *testing.T) {
	root := goProject(t, filepath.Join(t.TempDir(), "gone"))
	found := Locate(root)
	if found.Moved != root || !strings.Contains(found.Note, "Point at this toolkit") {
		t.Fatalf("%+v", found)
	}
}

func TestPointAtToolkitRequiresWhatItReplaces(t *testing.T) {
	project, checkout := movedProject(t)
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module example.com/mine\n\ngo 1.26.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	added, err := PointAtToolkit(project, checkout)
	if err != nil || !added {
		t.Fatalf("added %v, %v", added, err)
	}
	source, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "require github.com/wailsapp/wails/v3 v3.0.0-dev") {
		t.Fatalf("go.mod:\n%s", source)
	}
	if added, err := PointAtToolkit(project, checkout); err != nil || added {
		t.Fatalf("a second time: added %v, %v", added, err)
	}
}
