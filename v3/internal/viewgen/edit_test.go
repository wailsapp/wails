package viewgen

import (
	"go/format"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const editModel = `package views

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Store is embedded below; its comment must survive.
type Store struct{}

// Notes keeps the note being written.
type Notes struct {
	Store                               // embedded
	*Other                              // embedded by pointer
	Title    fluidui.Property[string]   // what the note is called
	Archived fluidui.Property[bool]     /* block comment */
	Tags     fluidui.Property[[]string] // kept in order

	// count is private and stays below the state.
	count int
}

// Other is declared after the model.
type Other struct{}

/* A comment nothing owns. */

// Open loads the note.
func (n *Notes) Open() error {
	// a comment inside a body
	fmt.Println("open")
	return nil
}
`

func editProject(t *testing.T, name, source string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "views")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "notes.view.json", "{}")
	if source != "" {
		write(t, dir, name, source)
	}
	return dir
}

func write(t *testing.T, dir, name, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func manifest(t *testing.T, dir string) string { return read(t, dir, ManifestFile) }

func gofmtClean(t *testing.T, text string) {
	t.Helper()
	formatted, err := format.Source([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if string(formatted) != text {
		t.Fatalf("not gofmt-clean:\n%s", text)
	}
}

func contains(t *testing.T, text string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
}

func TestAddPropertyKeepsCommentsAndLayout(t *testing.T) {
	dir := editProject(t, "notes.go", editModel)
	location, err := AddProperty(dir, "notes.Body", "string")
	if err != nil {
		t.Fatal(err)
	}
	if location.Name != "notes.body" || filepath.Base(location.File) != "notes.go" || location.Line != 19 {
		t.Fatalf("location = %+v", location)
	}
	got := read(t, dir, "notes.go")
	gofmtClean(t, got)
	contains(t, got, "// Store is embedded below; its comment must survive.", "// embedded by pointer", "/* block comment */",
		"// kept in order", "// count is private and stays below the state.", "/* A comment nothing owns. */", "// a comment inside a body")
	tags, body, count := strings.Index(got, "Tags "), strings.Index(got, "Body "), strings.Index(got, "count int")
	if !(tags < body && body < count) {
		t.Fatalf("the property is not with the others:\n%s", got)
	}
	contains(t, manifest(t, dir), `"notes.body"`)
	contains(t, read(t, dir, GeneratedFile), `&notes.Body`)
}

func TestAddActionUsesTheModelsReceiverAndSaysWhatTriggersIt(t *testing.T) {
	dir := editProject(t, "notes.go", editModel)
	if _, err := AddAction(dir, "Notes.Save", "runs when the Save button is clicked"); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	gofmtClean(t, got)
	if !strings.HasPrefix(got, editModel) {
		t.Fatalf("existing text changed:\n%s", got)
	}
	want := "\n// Save runs when the Save button is clicked.\nfunc (n *Notes) Save() error {\n\treturn nil\n}\n"
	if !strings.HasSuffix(got, want) {
		t.Fatalf("stub:\n%s", got)
	}
	contains(t, manifest(t, dir), `"notes.save"`)
}

func TestAddActionAtEndOfFileWithoutANewline(t *testing.T) {
	source := "package views\n\ntype Notes struct{}\n\nfunc (n *Notes) Open() error { return nil }"
	dir := editProject(t, "notes.go", source)
	if _, err := AddAction(dir, "notes.Save", ""); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	contains(t, got, source+"\n\n// Save is an action notes.view.json can call.\nfunc (n *Notes) Save() error {")
	gofmtClean(t, got)
}

func TestCRLFFileStaysCRLF(t *testing.T) {
	source := strings.ReplaceAll(editModel, "\n", "\r\n")
	dir := editProject(t, "notes.go", source)
	if _, err := AddProperty(dir, "notes.Body", "bool"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddAction(dir, "notes.Save", ""); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	if strings.Count(got, "\n") != strings.Count(got, "\r\n") {
		t.Fatalf("mixed line endings:\n%q", got)
	}
	contains(t, got, "Body     fluidui.Property[bool]\r\n", "\r\nfunc (n *Notes) Save() error {\r\n\treturn nil\r\n}\r\n", "// a comment inside a body\r\n")
	method, err := ReadMethod(dir, "notes.save")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(method.Source, "\r") {
		t.Fatalf("source = %q", method.Source)
	}
	if _, err := WriteMethod(dir, "notes.save", strings.Replace(method.Source, "return nil", "return n.Open()", 1), method.Hash); err != nil {
		t.Fatal(err)
	}
	got = read(t, dir, "notes.go")
	contains(t, got, "\treturn n.Open()\r\n}\r\n")
	if strings.Count(got, "\n") != strings.Count(got, "\r\n") {
		t.Fatalf("mixed line endings:\n%q", got)
	}
}

func TestAddPropertyAddsTheImportAndOpensUpAOneLineStruct(t *testing.T) {
	for name, source := range map[string]string{
		"no imports":  "package views\n\ntype Notes struct{}\n",
		"block":       "package views\n\nimport (\n\t\"fmt\"\n)\n\ntype Notes struct{ count int }\n\nvar _ = fmt.Sprint\n",
		"one line":    "package views\n\nimport \"fmt\" // kept\n\ntype Notes struct {\n\tcount int\n}\n\nvar _ = fmt.Sprint\n",
		"same line":   "package views\n\nimport (\"fmt\")\n\ntype Notes struct{}\n\nvar _ = fmt.Sprint\n",
		"no newline":  "package views\n\ntype Notes struct{}",
		"has a brace": "package views\n\ntype Notes struct {\n\t// nothing yet\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := editProject(t, "notes.go", source)
			if _, err := AddProperty(dir, "notes.Body", "string"); err != nil {
				t.Fatal(err)
			}
			got := read(t, dir, "notes.go")
			contains(t, got, `"github.com/wailsapp/wails/v3/pkg/fluidui"`, "fluidui.Property[string]\n}")
			contains(t, manifest(t, dir), `"notes.body"`)
		})
	}
}

func TestAddPropertyHonoursAnImportAlias(t *testing.T) {
	dir := editProject(t, "notes.go", "package views\n\nimport views2 \"github.com/wailsapp/wails/v3/pkg/fluidui\"\n\ntype Notes struct {\n\tOld views2.Property[string]\n}\n")
	if _, err := AddProperty(dir, "notes.Body", "[]string"); err != nil {
		t.Fatal(err)
	}
	contains(t, read(t, dir, "notes.go"), "Body views2.Property[[]string]")
}

func TestUntidyFileIsOnlyAddedTo(t *testing.T) {
	source := "package views\nimport \"github.com/wailsapp/wails/v3/pkg/fluidui\"\ntype Notes struct {\n  Title  fluidui.Property[string]   // two spaces\n}\nfunc   (n *Notes)   Open()  error { return nil }\n"
	dir := editProject(t, "notes.go", source)
	if _, err := AddProperty(dir, "notes.Body", "string"); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	if want := strings.Replace(source, "// two spaces\n", "// two spaces\n  Body fluidui.Property[string]\n", 1); got != want {
		t.Fatalf("got:\n%s", got)
	}
}

func TestMissingModelIsCreated(t *testing.T) {
	dir := editProject(t, "", "")
	if _, err := AddAction(dir, "notes.Save", "runs when the Save button is clicked"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddProperty(dir, "notes.Body", "string"); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	gofmtClean(t, got)
	contains(t, got, "package views\n", "// Notes holds the state and actions of notes.view.json.", "Body fluidui.Property[string]", "func (n *Notes) Save() error {")
	contains(t, manifest(t, dir), `"notes.body"`, `"notes.save"`)
}

func TestMissingModelJoinsTheFileNamedAfterTheView(t *testing.T) {
	source := "package views\n\nconst limit = 3\n"
	dir := editProject(t, "notes.go", source)
	if _, err := AddProperty(dir, "notes.Body", "string"); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	gofmtClean(t, got)
	contains(t, got, "const limit = 3\n", "type Notes struct {\n\tBody fluidui.Property[string]\n}\n")
}

func TestRefusalsWriteNothing(t *testing.T) {
	for _, tc := range []struct {
		name, file, source string
		add                func(string) error
		reason             string
	}{
		{"parse failure", "notes.go", "package views\n\ntype Notes struct {\n", addBody, "nothing was written"},
		{"parse failure beside it", "other.go", "package views\nfunc {", addBody, "other.go"},
		{"field taken", "notes.go", editModel, addTitle, "already has a property Title (string)"},
		{"plain field taken", "notes.go", "package views\n\ntype Notes struct{ Title int }\n", addTitle, "already has a field Title"},
		{"embedded field taken", "notes.go", "package views\n\ntype Base struct{}\ntype Notes struct{ *Base }\n", func(d string) error { _, err := AddAction(d, "notes.Base", ""); return err }, "already has a field Base"},
		{"action taken", "notes.go", editModel, func(d string) error { _, err := AddAction(d, "notes.Open", ""); return err }, "already has an action Open"},
		{"method taken", "notes.go", "package views\n\ntype Notes struct{}\n\nfunc (n Notes) Title() string { return \"\" }\n", addTitle, "not func() error"},
		{"generated", "gen.go", "// Code generated by hand. DO NOT EDIT.\n\npackage views\n\ntype Notes struct{}\n", addBody, "generated"},
		{"not a struct", "notes.go", "package views\n\ntype Notes map[string]string\n", addBody, "not a struct"},
		{"an alias", "notes.go", "package views\n\ntype Other struct{}\ntype Notes = Other\n", addBody, "alias"},
		{"generic", "notes.go", "package views\n\ntype Notes[T any] struct{}\n", addBody, "type parameters"},
		{"declared twice", "notes.go", "package views\n\ntype Notes struct{}\n", func(d string) error {
			write(t, d, "notes_darwin.go", "package views\n\ntype Notes struct{}\n")
			return addBody(d)
		}, "declared in both"},
		{"import clash", "notes.go", "package views\n\nimport \"example.com/fluidui\"\n\ntype Notes struct{}\n\nvar _ fluidui.Thing\n", addBody, "as fluidui"},
		{"no view", "notes.go", editModel, func(d string) error { _, err := AddProperty(d, "other.Body", "string"); return err }, "no view pairs with Other"},
		{"bad name", "notes.go", editModel, func(d string) error { _, err := AddProperty(d, "notes.2fast", "string"); return err }, "cannot be a name"},
		{"bad type", "notes.go", editModel, func(d string) error { _, err := AddProperty(d, "notes.Body", "int"); return err }, "not a property type"},
		{"bad ref", "notes.go", editModel, func(d string) error { _, err := AddProperty(d, "Body", "string"); return err }, "must be <model>.<Name>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := editProject(t, tc.file, tc.source)
			before := read(t, dir, tc.file)
			err := tc.add(dir)
			if err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("err = %v", err)
			}
			if read(t, dir, tc.file) != before {
				t.Fatal("the file changed")
			}
			if _, err := os.Stat(filepath.Join(dir, ManifestFile)); err == nil {
				t.Fatal("synced after a refusal")
			}
		})
	}
}

func addBody(dir string) error {
	_, err := AddProperty(dir, "notes.Body", "string")
	return err
}

func addTitle(dir string) error {
	_, err := AddProperty(dir, "notes.Title", "string")
	return err
}

func TestWriteRefusesAFileChangedWhileEditing(t *testing.T) {
	dir := editProject(t, "notes.go", editModel)
	file, err := readSource(filepath.Join(dir, "notes.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := file.splice(0, 0, "// edited\n"); err != nil {
		t.Fatal(err)
	}
	outside := editModel + "\n// outside\n"
	write(t, dir, "notes.go", outside)
	err = file.commit(func(*sourceFile) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "changed since it was read") {
		t.Fatalf("err = %v", err)
	}
	if read(t, dir, "notes.go") != outside {
		t.Fatal("the outside change was overwritten")
	}
}

func TestEditKeepsModeAndSymbolicLink(t *testing.T) {
	dir := editProject(t, "", "")
	real := filepath.Join(filepath.Dir(dir), "real.go")
	if err := os.WriteFile(real, []byte("package views\n\ntype Notes struct{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "notes.go")
	if err := os.Symlink(real, link); err != nil {
		t.Skip(err)
	}
	if err := addBody(dir); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v", err)
	}
	info, err := os.Stat(real)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 { // Windows keeps no permission bits
		t.Fatalf("mode = %v", info.Mode())
	}
	data, _ := os.ReadFile(real)
	contains(t, string(data), "Body")
}

func TestMethodRoundTripTouchesOnlyItsRange(t *testing.T) {
	dir := editProject(t, "notes.go", editModel)
	method, err := ReadMethod(dir, "notes.open")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(method.Source, "// Open loads the note.\nfunc (n *Notes) Open() error {") || !strings.HasSuffix(method.Source, "return nil\n}") {
		t.Fatalf("source = %q", method.Source)
	}
	if method.Line != 29 || method.Name != "notes.open" {
		t.Fatalf("method = %+v", method)
	}
	// Typed without indentation, as a textarea leaves it.
	edit := strings.Replace(method.Source, "\treturn nil", "if n.count > 0 {\nreturn nil\n}\nn.count++\nreturn nil", 1)
	written, err := WriteMethod(dir, "notes.open", edit+"\n\n", method.Hash)
	if err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, "notes.go")
	gofmtClean(t, got)
	contains(t, got, "\tif n.count > 0 {\n\t\treturn nil\n\t}\n\tn.count++\n", "/* A comment nothing owns. */")
	if !strings.HasPrefix(got, editModel[:strings.Index(editModel, "// Open loads")]) {
		t.Fatalf("text before the method changed:\n%s", got)
	}
	if written.Hash == method.Hash || !strings.Contains(written.Source, "\t\treturn nil") {
		t.Fatalf("written = %+v", written)
	}
}

func TestMethodEditDoesNotDisturbAnEndOfFileWithoutNewline(t *testing.T) {
	source := "package views\n\ntype Notes struct{}\n\nfunc (n *Notes) Save() error { return nil }"
	dir := editProject(t, "notes.go", source)
	method, err := ReadMethod(dir, "notes.save")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteMethod(dir, "notes.save", "func (n *Notes) Save() error { return n.Save() }", method.Hash); err != nil {
		t.Fatal(err)
	}
	contains(t, read(t, dir, "notes.go"), "return n.Save()")
}

func TestMethodWriteRefusals(t *testing.T) {
	const open = "// Open loads the note.\nfunc (n *Notes) Open() error {\n"
	for _, tc := range []struct{ name, source, reason string }{
		{"syntax", open + "\tif {\n\treturn nil\n}", "notes.go:31:"},
		{"not closed", open + "\treturn nil\n", "; nothing was written"},
		{"renamed", "func (n *Notes) Load() error { return nil }", "keep the signature"},
		{"signature", "func (n *Notes) Open(path string) error { return nil }", "keep the signature"},
		{"receiver", "func (o *Other) Open() error { return nil }", "keep the signature"},
		{"function", "func Open() error { return nil }", "keep the signature"},
		{"two", "func (n *Notes) Open() error { return nil }\nfunc (n *Notes) Other() error { return nil }", "the one method"},
		{"escape", "func (n *Notes) Open() error { return nil }\n}\nfunc x() {", "; nothing was written"},
		{"import", "import \"os\"\nfunc (n *Notes) Open() error { return nil }", "the one method"},
		{"empty", "  \n", "the one method"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := editProject(t, "notes.go", editModel)
			method, err := ReadMethod(dir, "notes.open")
			if err != nil {
				t.Fatal(err)
			}
			_, err = WriteMethod(dir, "notes.open", tc.source, method.Hash)
			if err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("err = %v", err)
			}
			if read(t, dir, "notes.go") != editModel {
				t.Fatal("the file changed")
			}
		})
	}
	t.Run("stale hash", func(t *testing.T) {
		dir := editProject(t, "notes.go", editModel)
		method, err := ReadMethod(dir, "notes.open")
		if err != nil {
			t.Fatal(err)
		}
		changed := editModel + "// outside\n"
		write(t, dir, "notes.go", changed)
		_, err = WriteMethod(dir, "notes.open", method.Source, method.Hash)
		if err == nil || !strings.Contains(err.Error(), "changed since it was read") {
			t.Fatalf("err = %v", err)
		}
		if read(t, dir, "notes.go") != changed {
			t.Fatal("the file changed")
		}
	})
}

func TestMethodThatCannotBeEditedSaysSo(t *testing.T) {
	dir := editProject(t, "notes.go", "package views\n\ntype Notes struct{}\n\nfunc (n *Notes) Label() string { return \"\" }\n")
	write(t, dir, "gen.go", "// Code generated by a tool. DO NOT EDIT.\n\npackage views\n\nfunc (n *Notes) Made() error { return nil }\n")
	for ref, reason := range map[string]string{
		"notes.missing": "has no method Missing",
		"notes.label":   "not func() error",
		"notes.made":    "which is generated",
	} {
		if _, err := ReadMethod(dir, ref); err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("%s: err = %v", ref, err)
		}
	}
}

func TestLocateFindsFieldsAndMethods(t *testing.T) {
	dir := editProject(t, "notes.go", editModel)
	for ref, line := range map[string]int{"notes.title": 16, "notes.Tags": 18, "notes.open": 30} {
		location, err := LocateMember(dir, ref)
		if err != nil {
			t.Fatal(err)
		}
		if location.Line != line {
			t.Fatalf("%s: %+v", ref, location)
		}
	}
	if _, err := LocateMember(dir, "notes.nothing"); err == nil || !strings.Contains(err.Error(), "no property or action") {
		t.Fatalf("err = %v", err)
	}
}
