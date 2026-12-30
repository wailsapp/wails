package viewgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const source = `package views

import "github.com/wailsapp/wails/v3/pkg/fluidui"

type Preferences struct {
	Name   fluidui.Property[string]
	Dark   fluidui.Property[bool]
	Count  int
	hidden fluidui.Property[string]
}

func (p *Preferences) Save() error            { return nil }
func (p *Preferences) load() error            { return nil }
func (p *Preferences) Path(name string) error { return nil }
func (p *Preferences) Label() string          { return "" }

type Other struct{ Name fluidui.Property[string] }

func (o *Other) Run() error { return nil }
`

func project(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "views")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"preferences.view.json": "{}", "preferences.go": source} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSyncFollowsConvention(t *testing.T) {
	dir := project(t)
	written, err := Sync(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 2 {
		t.Fatalf("wrote %v", written)
	}
	data, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Properties) != 2 || manifest.Properties[0].Name != "preferences.dark" || manifest.Properties[0].Type != "bool" || manifest.Properties[1].Name != "preferences.name" || manifest.Properties[1].Type != "string" {
		t.Fatalf("properties = %+v", manifest.Properties)
	}
	if len(manifest.Actions) != 1 || manifest.Actions[0] != "preferences.save" {
		t.Fatalf("actions = %v", manifest.Actions)
	}
	generated, err := os.ReadFile(filepath.Join(dir, GeneratedFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"DO NOT EDIT", `view.Bind(b, "preferences.name", &preferences.Name)`, `b.Action("preferences.save", preferences.Save)`, "//go:embed *.view.json views.manifest.json all:components all:themes all:assets\n"} {
		if !strings.Contains(string(generated), want) {
			t.Fatalf("missing %q in:\n%s", want, generated)
		}
	}
	if strings.Contains(string(generated), "Other") {
		t.Fatalf("a type without a view was registered:\n%s", generated)
	}
}

// A checkout with CRLF line endings (git's autocrlf on Windows) holds the same files.
func TestSyncLeavesAProjectWithCRLFLineEndings(t *testing.T) {
	dir := project(t)
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"preferences.go", "preferences.view.json", GeneratedFile, ManifestFile} {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	written, err := Sync(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 0 {
		t.Fatalf("rewrote %v, which differ only in their line endings", written)
	}
}

func readManifest(t *testing.T, dir string) Manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	return manifest
}

func TestSyncFindsEveryValueType(t *testing.T) {
	dir := project(t)
	const typed = `package views

import "github.com/wailsapp/wails/v3/pkg/fluidui"

type Preferences struct {
	Name   fluidui.Property[string]
	Dark   fluidui.Property[bool]
	Volume fluidui.Property[float64]
	Themes fluidui.Property[[]string]
	Sizes  fluidui.Property[[]int]
	Fixed  fluidui.Property[[2]string]
	Count  fluidui.Property[int]
	Note   fluidui.Property[Note]
	Notes  fluidui.Property[[]Note]
	ByID   fluidui.Property[map[string]Note]
}

// Note is a record no view can bind, which a Property may still hold.
type Note struct{ Title string }
`
	if err := os.WriteFile(filepath.Join(dir, "preferences.go"), []byte(typed), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	want := []Property{
		{Name: "preferences.dark", Type: "bool"}, {Name: "preferences.name", Type: "string"},
		{Name: "preferences.note", Type: "Note", Fields: []Field{{Name: "title", Type: "string"}}}, {Name: "preferences.note.title", Type: "string"},
		{Name: "preferences.notes", Type: "[]Note", Fields: []Field{{Name: "title", Type: "string"}}},
		{Name: "preferences.themes", Type: "[]string"}, {Name: "preferences.volume", Type: "float64"},
	}
	if got := readManifest(t, dir).Properties; !reflect.DeepEqual(got, want) {
		t.Fatalf("properties = %+v", got)
	}
	generated, err := os.ReadFile(filepath.Join(dir, GeneratedFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{`view.Bind(b, "preferences.volume", &preferences.Volume)`, `view.Bind(b, "preferences.themes", &preferences.Themes)`} {
		if !strings.Contains(string(generated), line) {
			t.Fatalf("missing %q in:\n%s", line, generated)
		}
	}
}

func TestSyncEmbedsImagesBesideTheViews(t *testing.T) {
	dir := project(t)
	for _, name := range []string{"logo.png", "photo.jpg"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, assetsDirectory), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, GeneratedFile))
	if err != nil {
		t.Fatal(err)
	}
	if want := "//go:embed *.view.json views.manifest.json all:components all:themes all:assets *.png *.jpg\n"; !strings.Contains(string(generated), want) {
		t.Fatalf("missing %q in:\n%s", want, generated)
	}
}

func TestSyncIsStableAndLeavesHandwrittenCode(t *testing.T) {
	dir := project(t)
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	written, err := Sync(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 0 {
		t.Fatalf("second sync rewrote %v", written)
	}
	data, err := os.ReadFile(filepath.Join(dir, "preferences.go"))
	if err != nil || string(data) != source {
		t.Fatalf("handwritten source changed: %v", err)
	}
}

func TestSyncRefusesBrokenSource(t *testing.T) {
	dir := project(t)
	if err := os.WriteFile(filepath.Join(dir, "preferences.go"), []byte("package views\nfunc {"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(dir); err == nil {
		t.Fatal("broken source was accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, GeneratedFile)); !os.IsNotExist(err) {
		t.Fatal("generated output was written for broken source")
	}
}

func TestSyncNeedsAView(t *testing.T) {
	if _, err := Sync(t.TempDir()); err == nil {
		t.Fatal("a directory without views was accepted")
	}
}

// Rewriting the generated file is what rebuilds a running application, so data
// that needs no compile must leave it alone.
func TestNewDataFilesLeaveTheGeneratedFileAlone(t *testing.T) {
	dir := project(t)
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, GeneratedFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"components/tile.component.json", "themes/brand.theme.json", "assets/logo.png", "extra.view.json"} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(file)), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		written, err := Sync(dir)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(written, GeneratedFile) {
			t.Fatalf("%s rewrote %s", file, GeneratedFile)
		}
	}
	after, err := os.ReadFile(filepath.Join(dir, GeneratedFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("the generated file changed:\n%s", after)
	}
}

// go:embed refuses a pattern that matches nothing, which only a compile can prove.
func TestGeneratedFileCompilesWithItsFoldersEmpty(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	views := filepath.Join(dir, "views")
	if err := os.Mkdir(views, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(views, "home.view.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EnsureFolders(views); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(views, ManifestFile), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := fmt.Sprintf("package views\n\nimport \"embed\"\n\n//go:embed %s\nvar Files embed.FS\n", embedPatterns(views))
	if err := os.WriteFile(filepath.Join(views, "embed.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "build", "./views/")
	command.Dir = dir
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
}

func TestSyncRestoresAMissingFolder(t *testing.T) {
	dir := project(t)
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "themes")); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "themes", keepFile)); err != nil {
		t.Fatal(err)
	}
}
