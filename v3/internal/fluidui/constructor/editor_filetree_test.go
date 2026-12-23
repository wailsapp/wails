package constructor

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
	"golang.org/x/image/bmp"
)

// treeFixture is the quick fixture as a Go project with other files in it.
func treeFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	e, _, view := quickFixture(t)
	dir := filepath.Dir(view)
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module notes\n")
	write("settings.json", "{\n  \"name\": \"Ada\"\n}\n")
	write("Makefile", "build:\n\tgo build\n")
	write(".git/HEAD", "ref: refs/heads/main\n")
	picture := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	picture.Set(0, 0, color.NRGBA{R: 255, A: 255})
	file, err := os.Create(filepath.Join(dir, "logo.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, picture); err != nil {
		t.Fatal(err)
	}
	file.Close()
	if err := os.MkdirAll(filepath.Join(dir, "assets", "icons"), 0o755); err != nil {
		t.Fatal(err)
	}
	write("assets/icons/app.svg", "<svg/>")
	e.ShowStage(stageCode)
	e.Tick()
	return e, dir
}

func TestTheFilesPanelIsTheWholeProjectAsATree(t *testing.T) {
	e, _ := treeFixture(t)
	e.syncFilesTree()
	listed := strings.Split(strings.Split(e.filesShown, "\x01")[0], "\x00")
	for _, name := range []string{"settings.json", "Makefile", "logo.png", "go.mod", "notes.view.json"} {
		if !strings.Contains(e.filesShown, name) {
			t.Errorf("%s is not listed: %q", name, listed)
		}
	}
	if strings.Contains(e.filesShown, ".git") || strings.Contains(e.filesShown, "app.svg") {
		t.Fatalf("listed the tools' folder, or a closed folder's file: %q", listed)
	}
	// A folder opens to its files.
	e.code.tree.expanded["assets"], e.code.tree.expanded["assets/icons"] = true, true
	e.code.tree.listed = e.code.tree.listed.AddDate(-1, 0, 0)
	e.syncFilesTree()
	if !strings.Contains(e.filesShown, "assets/icons/app.svg") {
		t.Fatalf("an open folder's files are missing: %q", e.filesShown)
	}
}

func TestTextThatIsNotGoOpensAndSavesAsTyped(t *testing.T) {
	e, dir := treeFixture(t)
	e.code.moveTo = "settings.json"
	e.Tick()
	panel, source := e.code.panel, e.widgets[codeSource]
	if panel == nil || !panel.plain || source.Syntax != syntax.JSON || source.LineMarks != nil {
		t.Fatalf("panel %+v, syntax %v, marks %v; status %q", panel, source.Syntax, source.LineMarks, e.Status)
	}
	source.Text = "{\n  \"name\": \"Lea\"\n}\n"
	if !e.code.dirty() {
		t.Fatal("an edit is not unsaved")
	}
	e.saveCode()
	data, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
	if string(data) != "{\n  \"name\": \"Lea\"\n}\n" {
		t.Fatalf("saved %q: JSON's spaces must stay spaces", data)
	}
	if e.code.dirty() {
		t.Fatal("still unsaved after Save")
	}
	// A change on disk is followed while nothing is unsaved.
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.syncCodePanel()
	if source.Text != "{}\n" {
		t.Fatalf("the editor shows %q after the file changed", source.Text)
	}
	// Gutter clicks put no breakpoint in a file the debugger cannot stop in.
	e.debug.toggleBreakpoint(1)
	if len(e.debug.breakpoints) != 0 {
		t.Fatalf("a breakpoint in JSON: %+v", e.debug.breakpoints)
	}
}

func TestAFileIndentedWithTabsKeepsItsTabs(t *testing.T) {
	e, dir := treeFixture(t)
	e.code.moveTo = "Makefile"
	e.Tick()
	source := e.widgets[codeSource]
	if source.Text != "build:\n    go build\n" {
		t.Fatalf("shows %q", source.Text)
	}
	source.Text = "build:\n    go build\n    go vet\n"
	e.saveCode()
	if data, _ := os.ReadFile(filepath.Join(dir, "Makefile")); string(data) != "build:\n\tgo build\n\tgo vet\n" {
		t.Fatalf("saved %q", data)
	}
}

func TestAnImageOpensAsAPicture(t *testing.T) {
	e, _ := treeFixture(t)
	e.code.moveTo = "logo.png"
	e.Tick()
	panel := e.code.panel
	if panel == nil || panel.image == nil {
		t.Fatalf("no picture; status %q", e.Status)
	}
	e.Tick() // laid out
	if !e.widgets[codeSource].Hidden || e.widgets[codeImage].Hidden {
		t.Fatal("the text editor shows for a picture")
	}
	if title := e.widgets[codeTitle].Text; !strings.Contains(title, "3 × 2") {
		t.Fatalf("title %q", title)
	}
	if e.code.dirty() {
		t.Fatal("a picture has unsaved text")
	}
}

func TestABitmapOpensAsAPicture(t *testing.T) {
	e, dir := treeFixture(t)
	picture := image.NewNRGBA(image.Rect(0, 0, 5, 4))
	file, err := os.Create(filepath.Join(dir, "icon.bmp"))
	if err != nil {
		t.Fatal(err)
	}
	if err := bmp.Encode(file, picture); err != nil {
		t.Fatal(err)
	}
	file.Close()
	e.code.moveTo = "icon.bmp"
	e.Tick()
	if e.code.panel == nil || e.code.panel.image == nil || !strings.Contains(e.code.panel.title(), "5 × 4") {
		t.Fatalf("no picture; status %q", e.Status)
	}
}

func TestOpeningFileAfterFileKeepsEveryPart(t *testing.T) {
	e, _ := treeFixture(t)
	for _, name := range []string{"settings.json", "logo.png", "Makefile", "logo.png"} {
		e.code.moveTo = name
		e.Tick()
		e.Tick()
		if e.code.panel == nil || filepath.Base(e.code.panel.method.File) != name {
			t.Fatalf("%s did not open; status %q", name, e.Status)
		}
		for _, id := range []string{codeSource, codeImage, codeHoverValue} {
			if _, ok := e.UI.Lookup(id); !ok {
				t.Fatalf("after opening %s, %s is missing; status %q", name, id, e.Status)
			}
		}
	}
}
