package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/debug"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/modulename"
	"github.com/wailsapp/wails/v3/internal/templates"
)

func TestCreateStagesMatchWhatInitPrints(t *testing.T) {
	want := []string{templates.StagePrepare, templates.StageCopy, templates.StageModules, templates.StageGit}
	if !slices.Equal(createStages, want) {
		t.Fatalf("stages = %q, want %q", createStages, want)
	}
}

func TestModuleNameMatchesTheBinaryName(t *testing.T) {
	for _, name := range []string{"hello", "Hello World", "my_app.2", "  spaced  ", "ÄÖ app", "a--b"} {
		if got, want := modulename.FromName(name), templates.NormalizeBinaryName(name); got != want {
			t.Errorf("%q: module %q, binary %q", name, got, want)
		}
	}
}

func TestInitArguments(t *testing.T) {
	got := initArguments(constructor.ProjectRequest{Name: "Hello World", Folder: "/work", Template: "views-blank", Look: "australis", Git: true})
	want := []string{"init", "-n", "Hello World", "-d", "/work", "-t", "views-blank", "-mod", "hello-world", "-productname", "Hello World", "--look", "australis"}
	if !slices.Equal(got, want) {
		t.Fatalf("arguments = %q", got)
	}
	if got := initArguments(constructor.ProjectRequest{Name: "x", Folder: "/work", Template: "views-blank"}); !slices.Contains(got, "--no-git") {
		t.Fatalf("arguments = %q", got)
	}
}

func TestParseTemplatesKeepsStartersWithAPreview(t *testing.T) {
	listed, err := parseTemplates(`[
		{"name": "vanilla", "description": "web"},
		{"name": "fluid-views", "title": "Settings", "description": "d", "preview": "views/a.view.json", "native": true},
		{"name": "plain-native", "title": "None", "description": "d", "native": true},
		{"name": "views-blank", "title": "Blank", "description": "d", "preview": "views/b.view.json", "native": true}
	]`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, template := range listed {
		names = append(names, template.Name)
	}
	if !slices.Equal(names, []string{"views-blank", "fluid-views"}) {
		t.Fatalf("names = %q", names)
	}
}

func TestParseTemplatesPutsLayoutsBetween(t *testing.T) {
	listed, err := parseTemplates(`[
		{"name": "demo-chat", "title": "Chat", "description": "d", "preview": "views/a.view.json", "native": true, "example": true},
		{"name": "fluid-sidebar", "title": "Another", "description": "d", "preview": "a.view.json", "native": true, "layout": true},
		{"name": "views-blank", "title": "Blank", "description": "d", "preview": "views/b.view.json", "native": true},
		{"name": "fluid-views", "title": "Settings", "description": "d", "preview": "views/a.view.json", "native": true}
	]`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, template := range listed {
		names = append(names, template.Name)
	}
	if got := strings.Join(names, " "); got != "views-blank fluid-views fluid-sidebar demo-chat" {
		t.Fatalf("order: %s", got)
	}
}

func TestParseTemplatesPutsExamplesLast(t *testing.T) {
	listed, err := parseTemplates(`[
		{"name": "demo-chat", "title": "Chat", "description": "d", "preview": "views/a.view.json", "native": true, "example": true},
		{"name": "fluid-views", "title": "Settings", "description": "d", "preview": "views/a.view.json", "native": true},
		{"name": "views-blank", "title": "Blank", "description": "d", "preview": "views/b.view.json", "native": true}
	]`)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 3 || listed[0].Name != "views-blank" || listed[1].Name != "fluid-views" || !listed[2].Example {
		t.Fatalf("listed = %+v", listed)
	}
}

func TestAPreviewOutsideTheTemplateCarriesItsPictures(t *testing.T) {
	base := t.TempDir()
	for name, content := range map[string]string{
		"_previews/demo/gallery.view.json": "{}",
		"demo/views/assets/one.jpg":        "picture",
		"demo/views/gallery.go.tmpl":       "package views",
	} {
		path := filepath.Join(base, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	view, err := copyPreview(filepath.Join(base, "demo"), "../_previews/demo/gallery.view.json", filepath.Join(t.TempDir(), "ui"))
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(filepath.Dir(view), "assets", "one.jpg")); err != nil || string(data) != "picture" {
		t.Fatalf("no picture beside %s: %q, %v", view, data, err)
	}
}

func TestCopyPreviewLeavesOutEverythingThatNeedsACompile(t *testing.T) {
	base := t.TempDir()
	template := filepath.Join(base, "template")
	for name, content := range map[string]string{
		"views/home.view.json":                 "{}",
		"views/views.manifest.json":            "{}",
		"views/home.go.tmpl":                   "package views",
		"views/views_gen.go.tmpl":              "package views",
		"views/themes/brand.theme.json":        "{}",
		"views/components/stat.component.json": "{}",
		"main.go.tmpl":                         "package main",
	} {
		path := filepath.Join(template, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(base, "cache", "starter")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(target, "stale")
	if err := os.WriteFile(stale, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	view, err := copyPreview(template, "views/home.view.json", target)
	if err != nil {
		t.Fatal(err)
	}
	if view != filepath.Join(target, "views", "home.view.json") {
		t.Fatalf("view = %q", view)
	}
	for _, name := range []string{"views/home.view.json", "views/views.manifest.json", "views/themes/brand.theme.json", "views/components/stat.component.json"} {
		if _, err := os.Stat(filepath.Join(target, filepath.FromSlash(name))); err != nil {
			t.Error(err)
		}
	}
	for _, name := range []string{"views/home.go", "views/home.go.tmpl", "views/views_gen.go.tmpl", "main.go.tmpl", "stale"} {
		if _, err := os.Stat(filepath.Join(target, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("%s was copied: %v", name, err)
		}
	}
}

func TestTerminalCodesAreRemoved(t *testing.T) {
	line := "\x1b[30;46m INFO \x1b[0m \x1b]8;;https://example.com\x1b\\Copying\x1b]8;;\x1b\\"
	if got := terminalCodes.ReplaceAllString(line, ""); got != " INFO  Copying" {
		t.Fatalf("line = %q", got)
	}
}

func TestSameFolderSeesThroughLinks(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	if !sameFolder(real, link) {
		t.Fatal("a link is the same folder")
	}
	if sameFolder(real, base) || sameFolder("", real) || sameFolder(filepath.Join(base, "gone"), real) {
		t.Fatal("different folders matched")
	}
}

func TestStartNeedsWails3(t *testing.T) {
	opt := options{start: true}
	if _, err := prepareStart(&opt); err == nil || !strings.Contains(err.Error(), "-wails3") {
		t.Fatalf("err = %v", err)
	}
	opt = options{}
	if session, err := prepareStart(&opt); session != nil || err != nil {
		t.Fatalf("a project needs no Start screen: %v, %v", session, err)
	}
}

// A Go template has no views of its own, so its picture is kept outside it, and each
// one has to load.
func TestGoTemplatesHaveAPreview(t *testing.T) {
	if debug.LocalModulePath == "" {
		t.Skip("needs a checkout")
	}
	root := filepath.Join(debug.LocalModulePath, "v3", "internal", "templates")
	manifests, err := filepath.Glob(filepath.Join(root, "fluid-*", "template.yaml"))
	if err != nil || len(manifests) < 8 {
		t.Fatalf("Go templates: %d, %v", len(manifests), err)
	}
	for _, manifest := range manifests {
		template := filepath.Dir(manifest)
		data, err := os.ReadFile(manifest)
		if err != nil {
			t.Fatal(err)
		}
		preview := regexp.MustCompile(`(?m)^preview: (\S+)$`).FindSubmatch(data)
		if preview == nil {
			t.Errorf("%s has no preview", filepath.Base(template))
			continue
		}
		view, err := copyPreview(template, string(preview[1]), filepath.Join(t.TempDir(), "ui"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := constructor.Load(view); err != nil {
			t.Errorf("%s: %v", filepath.Base(template), err)
		}
	}
}

func TestTheStartScreenOpensBesideTheProjectWithWhatThisSessionHad(t *testing.T) {
	got := strings.Join(startScreenArguments("/work/app", "/state", "dark", "", true), " ")
	if want := "constructor --start /work/app -- -state=/state -appearance=dark -examples"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := strings.Join(startScreenArguments("/work/app", "", "", "", false), " "); got != "constructor --start /work/app" {
		t.Fatalf("got %q", got)
	}
}
