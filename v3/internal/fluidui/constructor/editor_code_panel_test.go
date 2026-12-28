package constructor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPastedTabsBecomeTheIndentShown(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	source := e.widgets[codeSource]
	e.UI.TextInput("\tif ok {\n\t\tx := \"a\tb\"\n\t}\n")
	e.Tick()
	if strings.Contains(strings.ReplaceAll(source.Text, "a\tb", ""), "\t") {
		t.Fatalf("a tab is left: %q", source.Text)
	}
	if !strings.Contains(source.Text, "        x := \"a\tb\"\n") {
		t.Fatalf("text %q", source.Text)
	}
	_, caret, _ := e.UI.Selection(codeSource)
	before := []rune(source.Text)[:caret]
	if !strings.HasSuffix(string(before), "    }\n") {
		t.Fatalf("the caret moved: ...%q", string(before))
	}
}

func TestTheToolbarOpensTheViewsGoAndTheListOpensTheRest(t *testing.T) {
	e, code, _ := quickFixture(t)
	project := filepath.Dir(e.Path)
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(e.Path), "views_gen.go"), []byte("package views\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if e.widgets[stageID(stageCode)].Hidden {
		t.Fatal("no Code in the toolbar")
	}
	e.ShowStage(stageCode)
	e.Tick()
	if e.code.panel == nil || !e.code.panel.file {
		t.Fatalf("panel %+v, status %q", e.code.panel, e.Status)
	}
	e.Tick()
	var names []string
	for _, option := range e.codeFileOptions(e.code.fileShown()) {
		names = append(names, option.Value)
	}
	if !slices.Contains(names, "main.go") || slices.Contains(names, "views_gen.go") {
		t.Fatalf("listed %v", names)
	}
	if !strings.Contains(e.filesShown, "main.go") {
		t.Fatalf("the Files panel shows %q", e.filesShown)
	}
	e.code.moveTo = "main.go"
	e.Tick()
	if got := code.calls[len(code.calls)-1]; got != "read file main.go" {
		t.Fatalf("calls %q", code.calls)
	}
}

func TestAFileChosenOverUnsavedTextOpensInItsOwnTab(t *testing.T) {
	e, _ := treeFixture(t) // notes.go is open
	shown := e.code.fileShown()
	e.UI.TextInput("// more\n")
	e.code.moveTo = "settings.json"
	e.Tick()
	if e.code.fileShown() != "settings.json" || len(e.code.tabs) != 2 {
		t.Fatalf("shows %q in %d tabs", e.code.fileShown(), len(e.code.tabs))
	}
	if !e.Unsaved() {
		t.Fatal("the other tab's unsaved text is not counted")
	}
	e.activateTab(0)
	if e.code.fileShown() != shown || !strings.Contains(e.widgets[codeSource].Text, "// more") {
		t.Fatalf("back on %q without the text", e.code.fileShown())
	}
}
