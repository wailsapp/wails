package viewgen

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const plainModel = `package views

// Notes keeps the note being written.
type Notes struct{}

// Save writes the note.
func (n *Notes) Save() error {
	return nil
}
`

func saveBody(t *testing.T, dir, body string) string {
	t.Helper()
	method, err := ReadMethod(dir, "notes.save")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteMethod(dir, "notes.save", "func (n *Notes) Save() error {\n"+body+"\n}", method.Hash); err != nil {
		t.Fatal(err)
	}
	return read(t, dir, "notes.go")
}

func TestMethodGetsTheImportsItUsesAndCompiles(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	got := saveBody(t, dir, "data, err := os.ReadFile(filepath.Join(\"a\", \"b\"))\n_ = data\nreturn err")
	contains(t, got, "\t\"os\"\n", "\t\"path/filepath\"\n")
	gofmtClean(t, got)
	build := exec.Command("go", "build", "notes.go")
	build.Dir = dir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s\n%s", err, output, got)
	}
}

func TestMethodThatStopsUsingAnImportLosesIt(t *testing.T) {
	source := strings.Replace(plainModel, "return nil", "fmt.Println(\"saved\")\n\treturn nil", 1)
	source = strings.Replace(source, "package views\n", "package views\n\nimport \"fmt\"\n", 1)
	dir := editProject(t, "notes.go", source)
	got := saveBody(t, dir, "return nil")
	if strings.Contains(got, "fmt") {
		t.Fatalf("the orphaned import stayed:\n%s", got)
	}
}

func TestProjectImportThatCannotBeResolvedStaysAsWritten(t *testing.T) {
	source := `package views

import (
	"strings"

	"example.com/missing/other-name"
)

type Notes struct{}

func (n *Notes) Save() error {
	_ = strings.ToUpper("")
	return qq.Save()
}
`
	dir := editProject(t, "notes.go", source)
	t.Setenv("GOPROXY", "off")
	got := saveBody(t, dir, "return qq.Save()")
	contains(t, got, `"strings"`, `"example.com/missing/other-name"`, "return qq.Save()")
}

func TestAnOrphanGoesBesideANameFromAnotherFile(t *testing.T) {
	source := strings.Replace(plainModel, "return nil", "_ = strings.ToUpper(\"\")\n\treturn nil", 1)
	dir := editProject(t, "notes.go", strings.Replace(source, "package views\n", "package views\n\nimport \"strings\"\n", 1))
	write(t, dir, "store.go", "package views\n\ntype keeper struct{}\n\nfunc (keeper) Put() error { return nil }\n\nvar store keeper\n")
	if got := saveBody(t, dir, "return store.Put()"); strings.Contains(got, "strings") {
		t.Fatalf("store looked like a package that could not be found:\n%s", got)
	}
}

func TestNoGoCommandLeavesTheFileAsWritten(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	method, err := ReadMethod(dir, "notes.save")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := WriteMethod(dir, "notes.save", "func (n *Notes) Save() error {\n_, err := os.ReadFile(\"a\")\nreturn err\n}", method.Hash); err != nil {
		t.Fatalf("a missing go command refused the save: %v", err)
	}
	got := read(t, dir, "notes.go")
	contains(t, got, "os.ReadFile")
	if strings.Contains(got, `"os"`) {
		t.Fatalf("imports ran without a go command:\n%s", got)
	}
}

func TestUntidyFileOnlyChangesItsImports(t *testing.T) {
	source := "package views\n\ntype Notes struct{ a   int }\n\nvar  odd=1\n\nfunc (n *Notes) Save() error {\n\treturn nil\n}\n"
	dir := editProject(t, "notes.go", source)
	got := saveBody(t, dir, "_, err := os.ReadFile(\"a\")\nreturn err")
	contains(t, got, "type Notes struct{ a   int }\n", "var  odd=1\n", `"os"`)
}

func TestStandardLibraryImportsAskTheGoCommandNothingElse(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell wrapper")
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "log")
	wrapper := "#!/bin/sh\necho \"$1\" >> " + log + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(wrapper), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GOPROXY", "http://127.0.0.1:9") // nothing listens: reaching for it would be slow or fail
	dir := editProject(t, "notes.go", plainModel)
	contains(t, saveBody(t, dir, "_, err := os.ReadFile(\"a\")\nreturn err"), `"os"`)
	used, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(used)); got != "env" {
		t.Fatalf("go was run for: %q", got)
	}
}

func TestReadFileFindsAModelOrMemberEvenWithASyntaxError(t *testing.T) {
	broken := strings.Replace(plainModel, "return nil\n}", "return nil", 1)
	dir := editProject(t, "notes.go", broken)
	for target, line := range map[string]int{"notes": 4, "notes.save": 7, "notes.Save": 7, "notes.go": 1} {
		got, err := ReadFile(dir, target)
		if err != nil {
			t.Fatal(target, err)
		}
		if got.Source != broken || got.Line != line || !strings.Contains(got.Problem, "notes.go:") || got.Hash == "" {
			t.Fatalf("%s: %+v", target, got)
		}
	}
	if _, err := ReadMethod(dir, "notes.save"); err == nil {
		t.Fatal("ReadMethod is the strict form")
	}
}

func TestReadFilePrefersTheFileNamedAfterTheModel(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	write(t, dir, "a_other.go", "package views\n\ntype Other struct{}\n")
	got, err := ReadFile(dir, "notes")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(got.File) != "notes.go" || got.Problem != "" {
		t.Fatalf("%+v", got)
	}
	if _, err := ReadFile(dir, "notes.title"); err != nil {
		t.Fatalf("a missing member still has a file: %v", err)
	}
	if _, err := ReadFile(dir, "stranger"); err == nil {
		t.Fatal("no view pairs with stranger")
	}
}

func TestWriteFileFormatsImportsAndSyncs(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	file, err := ReadFile(dir, "notes")
	if err != nil {
		t.Fatal(err)
	}
	edit := strings.Replace(file.Source, "return nil", "_, err := os.ReadFile(\"a\")\n    return err", 1)
	edit = strings.ReplaceAll(edit, "type Notes struct{}", "type Notes struct {\n    Title fluidui.Property[string]\n}")
	edit = strings.Replace(edit, "package views\n", "package views\n\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui\"\n", 1)
	got, err := WriteFile(dir, "notes", edit+"\n\n", file.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if got.Problem != "" || got.Hash == file.Hash {
		t.Fatalf("%+v", got)
	}
	text := read(t, dir, "notes.go")
	gofmtClean(t, text)
	contains(t, text, `"os"`, "\treturn err\n")
	contains(t, manifest(t, dir), `"notes.title"`)
}

func TestWriteFileLeavesTheImportsAsTyped(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	file, err := ReadFile(dir, "notes")
	if err != nil {
		t.Fatal(err)
	}
	const typed = "import (\n\t\"strings\"\n\t// Paths.\n\t\"path/filepath\"\n\n\t\"os\"\n)\n"
	edit := strings.Replace(file.Source, "package views\n", "package views\n\n"+typed, 1)
	edit = strings.Replace(edit, "return nil", "_, _ = os.Stat(filepath.Base(strings.ToLower(\"a\")))\n    return nil", 1)
	saved, err := WriteFile(dir, "notes", edit, file.Hash)
	if err != nil {
		t.Fatal(err)
	}
	contains(t, read(t, dir, "notes.go"), typed, "\t_, _ = os.Stat")

	// A new import is reason to change the block, and then goimports decides.
	edit = strings.Replace(saved.Source, "return nil", "_ = errors.New(\"a\")\n    return nil", 1)
	if _, err := WriteFile(dir, "notes", edit, saved.Hash); err != nil {
		t.Fatal(err)
	}
	contains(t, read(t, dir, "notes.go"), `"errors"`)
}

func TestWriteFileSavesTextThatDoesNotParse(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	before := manifest2(t, dir)
	file, err := ReadFile(dir, "notes")
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(file.Source, "return nil\n}", "return nil", 1)
	got, err := WriteFile(dir, "notes", broken, file.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Problem, "notes.go:") || read(t, dir, "notes.go") != broken {
		t.Fatalf("%+v", got)
	}
	if manifest2(t, dir) != before {
		t.Fatal("sync ran on a file that does not parse")
	}
	fixed, err := WriteFile(dir, "notes", file.Source, got.Hash)
	if err != nil || fixed.Problem != "" {
		t.Fatalf("%+v, %v", fixed, err)
	}
}

func manifest2(t *testing.T, dir string) string {
	t.Helper()
	data, _ := os.ReadFile(filepath.Join(dir, ManifestFile))
	return string(data)
}

func TestWriteFileRefusesAFileChangedSinceItWasRead(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	file, err := ReadFile(dir, "notes")
	if err != nil {
		t.Fatal(err)
	}
	theirs := plainModel + "\n// theirs\n"
	write(t, dir, "notes.go", theirs)
	if _, err := WriteFile(dir, "notes", file.Source, file.Hash); err == nil || !strings.Contains(err.Error(), "changed since") {
		t.Fatalf("err = %v", err)
	}
	if read(t, dir, "notes.go") != theirs {
		t.Fatal("the other program's version was replaced")
	}
}

func TestFilesOutsideTheProjectAreRefused(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	outside := filepath.Join(filepath.Dir(filepath.Dir(dir)), "outside.go")
	if err := os.WriteFile(outside, []byte("package outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "linked.go")); err != nil {
		t.Skip(err)
	}
	inside := filepath.Join(filepath.Dir(dir), "main.go")
	if err := os.WriteFile(inside, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"../outside.go", outside, "linked.go"} {
		if _, err := ReadFile(dir, target); err == nil || !strings.Contains(err.Error(), "outside the project") {
			t.Fatalf("%s read: %v", target, err)
		}
		if _, err := WriteFile(dir, target, "package stolen\n", "any"); err == nil || !strings.Contains(err.Error(), "outside the project") {
			t.Fatalf("%s write: %v", target, err)
		}
	}
	if data, _ := os.ReadFile(outside); string(data) != "package outside\n" {
		t.Fatal("a file outside the project changed")
	}
	got, err := ReadFile(dir, "main.go")
	if err != nil || got.Source != "package main\n" {
		t.Fatalf("a file of the project: %+v, %v", got, err)
	}
}

func TestGeneratedFilesCanBeReadButNotWritten(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
	file, err := ReadFile(dir, GeneratedFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteFile(dir, GeneratedFile, file.Source, file.Hash); err == nil || !strings.Contains(err.Error(), "generated") {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteFileKeepsCRLF(t *testing.T) {
	dir := editProject(t, "notes.go", strings.ReplaceAll(plainModel, "\n", "\r\n"))
	file, err := ReadFile(dir, "notes")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(file.Source, "\r") {
		t.Fatalf("source = %q", file.Source)
	}
	if _, err := WriteFile(dir, "notes", file.Source, file.Hash); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "notes.go"); strings.Count(got, "\r\n") != strings.Count(got, "\n") {
		t.Fatalf("got %q", got)
	}
}

func TestRemovePropertyUndoesAddPropertyWhole(t *testing.T) {
	dir := editProject(t, "notes.go", editModel)
	before := read(t, dir, "notes.go")
	if _, err := AddProperty(dir, "notes.Draft", "string"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveProperty(dir, "notes.draft", "bool"); err == nil {
		t.Fatal("its type changed since")
	}
	if err := RemoveProperty(dir, "notes.draft", "string"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "notes.go"); got != before {
		t.Fatalf("got:\n%s", got)
	}
	if strings.Contains(manifest(t, dir), "draft") || strings.Contains(read(t, dir, GeneratedFile), "Draft") {
		t.Fatal("the generated files still name it")
	}
	if _, err := AddProperty(dir, "notes.Draft", "string"); err != nil {
		t.Fatalf("the name stayed taken: %v", err)
	}
}

func TestRemovingTheLastPropertyTakesTheImportToo(t *testing.T) {
	dir := editProject(t, "notes.go", "")
	if _, err := AddProperty(dir, "notes.Title", "string"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveProperty(dir, "notes.Title", ""); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	if strings.Contains(got, "wails") || strings.Contains(got, "Title") {
		t.Fatalf("got:\n%s", got)
	}
	gofmtClean(t, got)
}

func TestRemoveKeepsWhatAPersonChanged(t *testing.T) {
	model := `package views

import "github.com/wailsapp/wails/v3/pkg/fluidui"

type Notes struct {
	Plain     fluidui.Property[string]
	Commented fluidui.Property[string] // why it matters
	A, B      fluidui.Property[string]
	Used      fluidui.Property[string]
	Viewed    fluidui.Property[string]
	count     int
}

// Stub is an action notes.view.json can call.
func (n *Notes) Stub() error {
	return nil
}

// Written saves.
func (n *Notes) Written() error {
	n.Used.Set("x")
	return nil
}

// Noted is an action notes.view.json can call.
func (n *Notes) Noted() error {
	// TODO think about this
	return nil
}

// Called is an action notes.view.json can call.
func (n *Notes) Called() error {
	return nil
}

// Wired is an action notes.view.json can call.
func (n *Notes) Wired() error {
	return nil
}

// Caller keeps Called alive.
func (n *Notes) Caller() { _ = n.Called() }

// Renamed says something a person wrote,
// over two lines.
func (n *Notes) Renamed() error {
	return nil
}
`
	dir := editProject(t, "notes.go", model)
	write(t, dir, "notes.view.json", `{"bindings": {"value": {"source": "notes.viewed"}}, "events": {"click": "notes.wired"}}`)
	removeProperty := func(dir, ref string) error { return RemoveProperty(dir, ref, "") }
	for name, remove := range map[string]func(string, string) error{
		"notes.Commented": removeProperty, "notes.A": removeProperty, "notes.Used": removeProperty, "notes.Viewed": removeProperty,
		"notes.Count": removeProperty, "notes.Missing": removeProperty,
		"notes.Written": RemoveAction, "notes.Noted": RemoveAction, "notes.Called": RemoveAction, "notes.Wired": RemoveAction, "notes.Renamed": RemoveAction,
	} {
		if err := remove(dir, name); err == nil {
			t.Errorf("%s was removed", name)
		}
	}
	if got := read(t, dir, "notes.go"); got != model {
		t.Fatalf("a refusal wrote:\n%s", got)
	}
	if err := RemoveProperty(dir, "notes.Plain", ""); err != nil {
		t.Fatal(err)
	}
	if err := RemoveAction(dir, "notes.Stub"); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	gofmtClean(t, got)
	if strings.Contains(got, "Plain") || strings.Contains(got, "Stub") {
		t.Fatalf("got:\n%s", got)
	}
	contains(t, got, "Commented fluidui.Property[string] // why it matters", "// Written saves.")
}

func TestRemoveActionUndoesAddActionWhole(t *testing.T) {
	dir := editProject(t, "notes.go", plainModel)
	if _, err := AddAction(dir, "notes.Publish", ""); err != nil {
		t.Fatal(err)
	}
	if err := RemoveAction(dir, "notes.publish"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "notes.go"); got != plainModel {
		t.Fatalf("got:\n%s", got)
	}
}
