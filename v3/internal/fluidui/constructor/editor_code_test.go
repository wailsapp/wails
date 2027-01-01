package constructor

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const wholeFile = "package views\n\nimport \"os\"\n\ntype Notes struct{}\n\n// Publish runs.\nfunc (n *Notes) Publish() error {\n\treturn nil\n}\n"

func openPanel(t *testing.T, e *Editor, open func()) {
	t.Helper()
	open()
	e.Tick()
	if e.code.panel == nil {
		t.Fatalf("no panel; status %q", e.Status)
	}
}

func caretLine(e *Editor) int {
	location := e.caretLocation()
	return location.Line
}

// waitOpened lets a system-editor launch report back.
func waitOpened(t *testing.T, e *Editor) {
	t.Helper()
	select {
	case opened := <-e.code.opens:
		e.showOpened(opened)
	case <-time.After(5 * time.Second):
		t.Fatal("the launch never reported")
	}
}

func TestEditFileShowsTheFileWithTheCaretAtTheMethod(t *testing.T) {
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.editWholeFile(0)
	e.Tick()
	panel, source := e.code.panel, e.widgets[codeSource]
	if !panel.file || !strings.Contains(source.Text, "package views\n") {
		t.Fatalf("panel = %+v, text = %q", panel, source.Text)
	}
	if e.widgets[codeTitle].Text != "notes.go" || !e.widgets[codeFile].Hidden || source.LineNumberStart != 0 {
		t.Fatalf("title %q, button hidden %v, first line %d", e.widgets[codeTitle].Text, e.widgets[codeFile].Hidden, source.LineNumberStart)
	}
	if e.code.dirty() {
		t.Fatal("nothing was typed")
	}
	if got := caretLine(e); got != 9 {
		t.Fatalf("caret on line %d", got)
	}
	e.UI.TextInput("x := 1\n")
	e.saveCode()
	if got := code.calls[len(code.calls)-1]; got != "write file notes.publish f1" {
		t.Fatalf("calls = %q", code.calls)
	}
	if !strings.Contains(code.written, "\n\tx := 1\n") {
		t.Fatalf("written %q", code.written)
	}
	<-code.checks
}

func TestEditFileFromTheMenu(t *testing.T) {
	e, code, _ := quickFixture(t)
	if _, ok := option(e.quickOptions("save"), quickFile); !ok {
		t.Fatal("the menu has no Edit file")
	}
	openPanel(t, e, func() { e.contextAction("save", quickFile) })
	if !e.code.panel.file || e.code.panel.target != "notes" {
		t.Fatalf("panel = %+v, calls = %q", e.code.panel, code.calls)
	}
}

func TestEditFileCarriesUnsavedText(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("if {")
	e.editWholeFile(0)
	text := e.widgets[codeSource].Text
	if !strings.Contains(text, "package views") || !strings.Contains(text, "    if {return nil\n") {
		t.Fatalf("text = %q", text)
	}
	if !e.code.dirty() {
		t.Fatal("the carried text reads as saved")
	}
	e.UI.TextInput("y")
	if !strings.Contains(e.widgets[codeSource].Text, "    if {yreturn nil\n") {
		t.Fatalf("the caret was lost: %q", e.widgets[codeSource].Text)
	}
}

func TestABrokenFileStillOpens(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.file.Source = "package views\n\nfunc (n *Notes) Publish() error {\n"
	code.file.Problem = "views/notes.go:3:40: expected '}'"
	code.file.Line = 3
	readFile := code.file
	code.fail = errors.New("nothing was written: views/notes.go:3:40: expected '}'")
	withoutFail := &failingMethods{fakeCode: code, file: readFile}
	e.Code = withoutFail
	e.openCode("notes.publish")
	e.Tick()
	if e.code.panel == nil || !e.code.panel.file {
		t.Fatalf("panel = %+v, status %q", e.code.panel, e.Status)
	}
	if e.codeMessageText() != code.file.Problem || !strings.Contains(e.widgets[codeSource].Text, "Publish") {
		t.Fatalf("message %q", e.codeMessageText())
	}
}

// failingMethods is a project whose Go does not parse: nothing can be found in it,
// and its files can still be read.
type failingMethods struct {
	*fakeCode
	file FileCode
}

func (f *failingMethods) ReadFile(string, string) (FileCode, error) { return f.file, nil }

func TestSavingAFileThatDoesNotParseSaysSoAndKeepsItOpen(t *testing.T) {
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openFile("notes", 0) })
	code.file.Problem = "views/notes.go:9:4: expected '}'"
	e.UI.TextInput("if {")
	e.saveCode()
	if !strings.Contains(e.codeMessageText(), "does not parse") || !strings.Contains(e.codeMessageText(), "9:4") {
		t.Fatalf("message = %q", e.codeMessageText())
	}
	if e.code.dirty() {
		t.Fatal("the text was saved")
	}
	select {
	case <-code.checks:
		t.Fatal("no compile can say more than that")
	case <-time.After(20 * time.Millisecond):
	}
}

func TestOutsideChangeOffersTheChoiceForAMethod(t *testing.T) {
	theirs := "// Publish runs.\nfunc (n *Notes) Publish() error {\n\treturn nil // theirs\n}"
	for _, tc := range []struct {
		choice, want string
		writes       int
	}{
		{"replace", "mine", 1},
		{"load", "theirs", 0},
		{"cancel", "mine", 0},
	} {
		t.Run(tc.choice, func(t *testing.T) {
			e, code, _ := quickFixture(t)
			openPanel(t, e, func() { e.openCode("notes.publish") })
			e.UI.TextInput("mine()\n")
			code.method.Source, code.method.Hash = theirs, "h2"
			e.saveCode()
			if !editorInfo(e, "editor:disk-dialog").Open {
				t.Fatalf("no dialog; status %q", e.Status)
			}
			if strings.Contains(e.widgets["editor:disk-dialog"].Content, "design") {
				t.Fatalf("the dialog talks about the design: %q", e.widgets["editor:disk-dialog"].Content)
			}
			if slices.Contains(code.calls, "write notes.publish h1") {
				t.Fatal("the save went ahead")
			}
			e.resolveFileChange(tc.choice)
			if !strings.Contains(e.widgets[codeSource].Text, tc.want) {
				t.Fatalf("text = %q", e.widgets[codeSource].Text)
			}
			writes := 0
			for _, call := range code.calls {
				if call == "write notes.publish h2" {
					writes++
				}
			}
			if writes != tc.writes {
				t.Fatalf("calls = %q", code.calls)
			}
			if tc.choice == "load" && e.code.dirty() {
				t.Fatal("loaded text reads as unsaved")
			}
			if e.code.conflict {
				t.Fatal("the next dialog would be taken for the panel's")
			}
		})
	}
}

func TestOutsideChangeOffersTheChoiceForAFile(t *testing.T) {
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openFile("notes", 0) })
	e.UI.TextInput("mine()\n")
	code.file.Source, code.file.Hash = "package views // theirs\n", "f2"
	e.saveCode()
	if !editorInfo(e, "editor:disk-dialog").Open {
		t.Fatalf("no dialog; status %q", e.Status)
	}
	e.resolveFileChange("replace")
	if got := code.calls[len(code.calls)-1]; got != "write file notes f2" {
		t.Fatalf("calls = %q", code.calls)
	}
}

func TestAChangeElsewhereInTheFileIsNoConflictForAMethod(t *testing.T) {
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("mine()\n")
	code.method.Hash = "h2"
	e.saveCode()
	if editorInfo(e, "editor:disk-dialog").Open {
		t.Fatal("asked about a method nobody changed")
	}
	if got := code.calls[len(code.calls)-1]; got != "write notes.publish h2" {
		t.Fatalf("calls = %q", code.calls)
	}
	<-code.checks
}

func TestTheDiskDialogStillAsksAboutTheDesign(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.code.conflict = true
	e.askAboutFileChange()
	if e.code.conflict || !strings.Contains(e.widgets["editor:disk-dialog"].Content, "design") {
		t.Fatalf("conflict %v, content %q", e.code.conflict, e.widgets["editor:disk-dialog"].Content)
	}
}

func TestUnsavedDialogSavesThePanel(t *testing.T) {
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("mine()\n")
	if !e.Unsaved() {
		t.Fatal("text in the panel is unsaved work")
	}
	e.RequestClose()
	if e.Closing() || !editorInfo(e, "editor:dirty-dialog").Open {
		t.Fatal("closing did not ask")
	}
	e.resolvePendingOpen("save")
	if !strings.Contains(code.written, "mine()") || !e.Closing() {
		t.Fatalf("written %q, closing %v", code.written, e.Closing())
	}
}

func TestUnsavedDialogSavesBothOrSaysWhy(t *testing.T) {
	e, code, view := quickFixture(t)
	before, err := os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("if {")
	if err := e.Document.SetEvent("save", "click", "notes.publish"); err != nil {
		t.Fatal(err)
	}
	e.RequestClose()
	code.fail = errors.New("views/notes.go:9:5: missing condition; nothing was written")
	e.resolvePendingOpen("save")
	dialog := e.widgets["editor:dirty-dialog"]
	if e.Closing() || !editorInfo(e, "editor:dirty-dialog").Open || !strings.Contains(dialog.Content, "missing condition") {
		t.Fatalf("closing %v, content %q", e.Closing(), dialog.Content)
	}
	// One part failing is no reason to hold the other back.
	if after, _ := os.ReadFile(view); string(after) == string(before) || e.Document.Dirty() {
		t.Fatal("the design was held back by the code")
	}
	if !strings.Contains(e.widgets[codeSource].Text, "if {") {
		t.Fatal("the text was lost")
	}
	code.fail = nil
	e.resolvePendingOpen("save")
	if !e.Closing() {
		t.Fatal("the second attempt worked and should close")
	}
}

func TestUnsavedDialogHandsAnOutsideChangeToTheDiskDialog(t *testing.T) {
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("mine()\n")
	e.RequestClose()
	code.method.Source = "// Publish runs.\nfunc (n *Notes) Publish() error {\n\treturn nil // theirs\n}"
	e.resolvePendingOpen("save")
	if e.Closing() || editorInfo(e, "editor:dirty-dialog").Open || !editorInfo(e, "editor:disk-dialog").Open || !e.code.conflict {
		t.Fatalf("closing %v, status %q", e.Closing(), e.Status)
	}
}

func TestSwitchingViewsWithUnsavedPanelTextAsksFirst(t *testing.T) {
	e, code, view := quickFixture(t)
	other := filepath.Join(filepath.Dir(view), "other"+viewdoc.ViewFileSuffix)
	if err := os.WriteFile(other, []byte(quickView), 0o644); err != nil {
		t.Fatal(err)
	}
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("mine()\n")
	if err := e.OpenProject(other); err != nil {
		t.Fatal(err)
	}
	if e.Path != view || !editorInfo(e, "editor:dirty-dialog").Open {
		t.Fatal("the switch did not ask")
	}
	e.resolvePendingOpen("discard")
	e.Tick()
	if e.Path != other || e.code.panel != nil || code.written != "" {
		t.Fatalf("path %q, panel %+v, written %q", e.Path, e.code.panel, code.written)
	}
}

func TestSaveAsKeepsUnsavedPanelText(t *testing.T) {
	e, code, view := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("mine()\n")
	e.SetPath(filepath.Join(filepath.Dir(view), "copy"+viewdoc.ViewFileSuffix))
	e.Tick()
	if e.code.panel == nil || !strings.Contains(e.widgets[codeSource].Text, "mine()") {
		t.Fatal("the text went with the old path")
	}
	e.saveCode()
	if !strings.Contains(code.written, "mine()") {
		t.Fatalf("written %q", code.written)
	}
	<-code.checks
}

func TestOpeningAnotherMethodKeepsTheTextInItsTab(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("mine()\n")
	e.openCode("notes.other")
	e.Tick()
	if e.code.panel.name != "notes.other" || strings.Contains(e.widgets[codeSource].Text, "mine()") || len(e.code.tabs) != 2 {
		t.Fatalf("panel %q in %d tabs", e.code.panel.name, len(e.code.tabs))
	}
	e.openCode("notes.publish") // its tab, with its text
	if e.code.panel.name != "notes.publish" || !strings.Contains(e.widgets[codeSource].Text, "mine()") {
		t.Fatalf("panel %q, text %q", e.code.panel.name, e.widgets[codeSource].Text)
	}
}

// A method only looked at gives its tab to the next.
func TestAMethodLookedAtGivesUpItsTab(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.openCode("notes.other")
	if len(e.code.tabs) != 1 || e.code.panel.name != "notes.other" {
		t.Fatalf("%d tabs, showing %q", len(e.code.tabs), e.code.panel.name)
	}
}

func TestOpeningTheSameMethodKeepsItsText(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("mine()\n")
	e.openCode("notes.publish")
	e.openCode("notes.publish")
	if !strings.Contains(e.widgets[codeSource].Text, "mine()") || e.codeMessageText() != "" {
		t.Fatalf("text %q, message %q", e.widgets[codeSource].Text, e.codeMessageText())
	}
}

func TestMethodLinesAreTheFilesLines(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.method.Line = 40
	openPanel(t, e, func() { e.openCode("notes.publish") })
	if got := e.widgets[codeSource].LineNumberStart; got != 40 {
		t.Fatalf("first line %d", got)
	}
	if got := caretLine(e); got != 42 {
		t.Fatalf("caret on line %d", got)
	}
	code.method.Line = 44 // an import went in above it
	e.UI.TextInput("mine()\n")
	e.saveCode()
	<-code.checks
	if got := e.widgets[codeSource].LineNumberStart; got != 44 {
		t.Fatalf("first line %d", got)
	}
}

func TestACompileErrorIsALineToGoTo(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.checkErr = errors.New("views/notes.go:9:2: undefined: x · views/notes.go:30:2: undefined: y")
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.saveCode()
	<-code.checks
	waitForCheck(t, e)
	if !strings.HasPrefix(e.codeMessageText(), "Does not compile") {
		t.Fatalf("message = %q", e.codeMessageText())
	}
	if e.widgets[codeMessage].Kind != fluidui.ButtonKind {
		t.Fatal("the message cannot be clicked")
	}
	e.code.visitProblem()
	if got := caretLine(e); got != 9 || e.code.panel.file {
		t.Fatalf("caret on %d, panel %+v", got, e.code.panel)
	}
	// Past the method is past what the panel shows.
	e.code.visitProblem()
	if !e.code.panel.file {
		t.Fatal("the panel did not widen to the file")
	}
	if got := caretLine(e); got != 11 { // the file ends before line 30
		t.Fatalf("caret on %d", got)
	}
}

func TestAnErrorInAnotherFileOpensIt(t *testing.T) {
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.setCodeMessage("Does not compile: views/store.go:3:1: undefined: x")
	e.code.visitProblem()
	e.Tick()
	if !e.code.panel.file || e.code.panel.target != "views/store.go" || !slices.Contains(code.calls, "read file views/store.go") {
		t.Fatalf("panel %+v, calls %q", e.code.panel, code.calls)
	}
}

func waitForCheck(t *testing.T, e *Editor) {
	t.Helper()
	select {
	case check := <-e.code.checks:
		e.showCheck(check)
	case <-time.After(5 * time.Second):
		t.Fatal("the check never reported")
	}
}

func TestAProblemFixedOutsideClears(t *testing.T) {
	e, code, view := quickFixture(t)
	source := filepath.Join(filepath.Dir(view), "notes.go")
	write := func(text string) {
		if err := os.WriteFile(source, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("package views\n")
	e.code.follow() // the baseline
	openPanel(t, e, func() { e.openFile("notes", 0) })
	e.setCodeMessage("Saved, but it does not parse yet: views/notes.go:3:1: expected '}'")
	e.ConsoleProblem("views/notes.go:3:1: expected '}'")
	if e.console.banner.kind != compileBanner {
		t.Fatalf("banner %+v", e.console.banner)
	}
	write("package views // fixed elsewhere\n")
	code.file.Source, code.file.Hash = "package views // fixed elsewhere\n", "f2"
	e.code.follow()
	if e.codeMessageText() != "" || !strings.Contains(e.widgets[codeSource].Text, "fixed elsewhere") {
		t.Fatalf("message %q", e.codeMessageText())
	}
	<-code.checks
	waitForCheck(t, e)
	if e.console.banner.kind != noBanner || e.console.headline != consoleIdle {
		t.Fatalf("banner %+v, headline %q", e.console.banner, e.console.headline)
	}
}

func TestAStillBrokenProjectKeepsItsError(t *testing.T) {
	e, code, view := quickFixture(t)
	source := filepath.Join(filepath.Dir(view), "notes.go")
	if err := os.WriteFile(source, []byte("package views\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.code.follow()
	e.ConsoleProblem("views/notes.go:3:1: expected '}'")
	if err := os.WriteFile(source, []byte("package views // half fixed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code.checkErr = errors.New("views/notes.go:9:2: undefined: x")
	e.code.follow()
	<-code.checks
	waitForCheck(t, e)
	if !strings.Contains(e.console.banner.text, "undefined: x") || e.console.failures != 1 {
		t.Fatalf("banner %+v", e.console.banner)
	}
}

func TestNoProblemMeansNoCompileOnEveryChange(t *testing.T) {
	e, code, view := quickFixture(t)
	source := filepath.Join(filepath.Dir(view), "notes.go")
	if err := os.WriteFile(source, []byte("package views\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.code.follow()
	if err := os.WriteFile(source, []byte("package views // edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.code.follow()
	select {
	case <-code.checks:
		t.Fatal("compiled with nothing to clear")
	case <-time.After(20 * time.Millisecond):
	}
}

func TestAnOutsideChangeFollowsCleanTextAndWarnsDirtyText(t *testing.T) {
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openFile("notes", 0) })
	code.file.Source, code.file.Hash = "package views // theirs\n", "f2"
	e.syncCodePanel()
	if !strings.Contains(e.widgets[codeSource].Text, "theirs") || e.code.dirty() {
		t.Fatalf("text %q", e.widgets[codeSource].Text)
	}
	e.UI.TextInput("mine ")
	code.file.Source, code.file.Hash = "package views // theirs again\n", "f3"
	e.syncCodePanel()
	if strings.Contains(e.widgets[codeSource].Text, "again") || !strings.Contains(e.codeMessageText(), "changed on disk") {
		t.Fatalf("text %q, message %q", e.widgets[codeSource].Text, e.codeMessageText())
	}
}

// A check takes seconds, and the file can change on disk while it runs. Its answer says
// whether the code compiles, and has nothing to say about which version to keep.
func TestACheckLeavesTheWarningThatTheFileChanged(t *testing.T) {
	for name, err := range map[string]error{"compiles": nil, "does not": errors.New("views/notes.go:3:1: undefined: x")} {
		t.Run(name, func(t *testing.T) {
			e, code, _ := quickFixture(t)
			openPanel(t, e, func() { e.openFile("notes", 0) })
			e.UI.TextInput("mine ")
			code.file.Source, code.file.Hash = "package views // theirs\n", "f2"
			e.syncCodePanel()
			warning := e.codeMessageText()
			if !strings.Contains(warning, "changed on disk") {
				t.Fatalf("message %q", warning)
			}
			e.showCheck(codeCheck{err: err})
			if e.codeMessageText() != warning {
				t.Fatalf("the check replaced the warning with %q", e.codeMessageText())
			}
		})
	}
}

func createdProperty(t *testing.T, e *Editor) {
	t.Helper()
	openFor(t, e, "name", quickBinding+"value")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if !slices.ContainsFunc(e.manifest.Properties, func(p ViewProperty) bool { return p.Name == "notes.displayName" }) {
		t.Fatalf("the property was not added; status %q", e.Status)
	}
}

func TestUndoRemovesTheGoAGestureAdded(t *testing.T) {
	e, code, view := quickFixture(t)
	createdProperty(t, e)
	e.Document.Undo()
	e.Tick()
	if !slices.Contains(code.calls, "remove property notes.DisplayName string") {
		t.Fatalf("calls = %q, status %q", code.calls, e.Status)
	}
	if slices.ContainsFunc(e.manifest.Properties, func(p ViewProperty) bool { return p.Name == "notes.displayName" }) {
		t.Fatal("the manifest was not reread")
	}
	if data, _ := os.ReadFile(view); strings.Contains(string(data), "notes.displayName") {
		t.Fatal("the view still binds it")
	}
	if compatible, taken := e.nameState(&quickBind{kind: viewdoc.KindString}, "DisplayName"); compatible || taken {
		t.Fatal("the name is still in use")
	}
	e.Document.Redo()
	e.Tick()
	if !slices.ContainsFunc(e.manifest.Properties, func(p ViewProperty) bool { return p.Name == "notes.displayName" }) {
		t.Fatalf("redo left it missing; calls %q", code.calls)
	}
	if data, _ := os.ReadFile(view); !strings.Contains(string(data), "notes.displayName") {
		t.Fatal("redo did not save the view")
	}
}

func TestHistoryButtonsAndTravelUndoTheGoToo(t *testing.T) {
	e, code, _ := quickFixture(t)
	createdProperty(t, e)
	if !e.Document.TravelHistory(0) {
		t.Fatal("no travel")
	}
	e.Tick()
	if !slices.Contains(code.calls, "remove property notes.DisplayName string") {
		t.Fatalf("calls = %q", code.calls)
	}
}

func TestUndoKeepsAnActionSomeoneWrote(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.method.Source = "// Save is a stub.\nfunc (n *Notes) Save() error {\n\treturn nil\n}"
	openFor(t, e, "save", quickEvent+"click")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	code.method.Source = "// Save is a stub.\nfunc (n *Notes) Save() error {\n\treturn n.work()\n}"
	e.Document.Undo()
	e.Tick()
	for _, call := range code.calls {
		if strings.HasPrefix(call, "remove") {
			t.Fatalf("calls = %q", code.calls)
		}
	}
	if !strings.Contains(e.Status, "kept") {
		t.Fatalf("status %q", e.Status)
	}
	e.Document.Redo()
	e.Tick()
	if strings.Count(strings.Join(code.calls, "\n"), "action notes.Save") != 1 {
		t.Fatalf("redo added what was never removed: %q", code.calls)
	}
}

func TestUndoRemovesAnUnchangedActionAndItsPanel(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.method.Source = "// Save is a stub.\nfunc (n *Notes) Save() error {\n\treturn nil\n}"
	openFor(t, e, "save", quickEvent+"click")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	openPanel(t, e, func() { e.openCode("notes.save") })
	e.Document.Undo()
	e.Tick()
	if !slices.Contains(code.calls, "remove action notes.Save") || e.code.panel != nil {
		t.Fatalf("calls = %q, panel %+v", code.calls, e.code.panel)
	}
}

func TestUndoKeepsTheGoWhenItIsRefused(t *testing.T) {
	e, code, _ := quickFixture(t)
	createdProperty(t, e)
	code.removeErr = errors.New("views/notes.go:12 uses DisplayName, so it was kept")
	e.Document.Undo()
	e.Tick()
	if !strings.Contains(e.Status, "uses DisplayName") {
		t.Fatalf("status %q", e.Status)
	}
	code.removeErr = nil
	calls := len(code.calls)
	e.Document.Redo()
	e.Tick()
	if len(code.calls) != calls {
		t.Fatalf("redo re-added what stayed: %q", code.calls[calls:])
	}
}

func TestUndoLeavesGoAloneWhileThePanelHasUnsavedText(t *testing.T) {
	e, code, _ := quickFixture(t)
	createdProperty(t, e)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	e.UI.TextInput("mine()\n")
	e.Document.Undo()
	e.Tick()
	if slices.Contains(code.calls, "remove property notes.DisplayName string") || !strings.Contains(e.Status, "kept") {
		t.Fatalf("calls %q, status %q", code.calls, e.Status)
	}
}

func TestUnusedMembersCanBeDeleted(t *testing.T) {
	e, code, _ := quickFixture(t)
	unused := waitUses(t, e)
	if !slices.Contains(unused, unusedMember{name: "notes.flag", property: true}) || slices.ContainsFunc(unused, func(m unusedMember) bool {
		return m.name == "notes.caption" || m.name == "notes.publish" || strings.HasPrefix(m.name, "other.")
	}) {
		t.Fatalf("unused = %+v", unused)
	}
	e.selectNode("save")
	e.Tick()
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	if _, ok := e.UI.Lookup("inspector:unused:notes.flag"); !ok {
		t.Fatal("the Inspector does not offer it")
	}
	e.deleteMember(unusedMember{name: "notes.flag", property: true})
	if !slices.Contains(code.calls, "remove property notes.flag") {
		t.Fatalf("calls = %q", code.calls)
	}
	if slices.ContainsFunc(waitUses(t, e), func(m unusedMember) bool { return m.name == "notes.flag" }) {
		t.Fatal("the list did not follow")
	}
}

// waitUses lets the answer about the project arrive, and returns what it leaves.
func waitUses(t *testing.T, e *Editor) []unusedMember {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !e.usesAnswered() && time.Now().Before(deadline) {
		e.Tick()
		time.Sleep(time.Millisecond)
	}
	e.Tick()
	return e.unusedMembers()
}

func TestNothingIsOfferedThatWouldBeRefused(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.mu.Lock()
	code.uses = map[string]MemberUse{
		"notes.flag":    {Name: "notes.flag", Used: true, Refusal: "main.go:13 uses Flag, so it was kept"},
		"notes.publish": {Name: "notes.publish", Refusal: "Publish has been written in views/notes.go, so it was kept"},
	}
	code.manifest.Actions = append(code.manifest.Actions, "notes.spare")
	code.uses["notes.spare"] = MemberUse{Name: "notes.spare", Refusal: "Spare has been written in views/notes.go, so it was kept"}
	code.mu.Unlock()
	code.writeManifest()
	e.LoadViewManifest(filepath.Dir(e.Path))
	if unused := waitUses(t, e); len(unused) != 1 || unused[0].name != "notes.spare" || unused[0].kept != "Spare has been written in views/notes.go" {
		t.Fatalf("unused = %+v", unused)
	}
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	kept, ok := e.UI.Lookup("inspector:unused:notes.spare")
	if !ok || kept.Kind != fluidui.TextKind || kept.Text != "Spare has been written in views/notes.go" {
		t.Fatalf("what stays is shown as %+v", kept)
	}
	if _, ok := e.UI.Lookup("inspector:unused:notes.flag"); ok {
		t.Fatal("what main.go uses is listed as unused")
	}
}

func TestNothingIsOfferedBeforeTheProjectAnswers(t *testing.T) {
	e, _, _ := quickFixture(t)
	e.code.uses, e.code.usesFor = nil, ""
	if unused := e.unusedMembers(); unused != nil {
		t.Fatalf("offered %+v with no answer", unused)
	}
}

func TestSystemEditorFailureSaysSoAndShowsTheFile(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.openErr = errors.New("No editor is registered for .go files.")
	e.goToDefinition("notes.caption")
	if strings.Contains(e.Status, "Opened") {
		t.Fatalf("status %q before it is known", e.Status)
	}
	waitOpened(t, e)
	e.Tick()
	if e.code.panel == nil || !e.code.panel.file {
		t.Fatalf("no panel; status %q", e.Status)
	}
	if !strings.Contains(e.codeMessageText(), "No editor") || !strings.Contains(e.codeMessageText(), "here instead") {
		t.Fatalf("message %q", e.codeMessageText())
	}
	if got := caretLine(e); got != 9 {
		t.Fatalf("caret on line %d", got)
	}
}

func TestSystemEditorFailureInThePanelOffersEditFile(t *testing.T) {
	e, code, _ := quickFixture(t)
	code.openErr = errors.New("No editor is registered for .go files.")
	openPanel(t, e, func() { e.openCode("notes.publish") })
	b := editorBounds(t, e, codeOpen)
	e.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	waitOpened(t, e)
	if !strings.Contains(e.codeMessageText(), "Edit file") {
		t.Fatalf("message %q", e.codeMessageText())
	}
	if len(code.opened) != 1 || code.opened[0].Line != 9 {
		t.Fatalf("opened %+v", code.opened)
	}
}

func TestSystemEditorSuccessIsSaidAfterItHappened(t *testing.T) {
	e, _, _ := quickFixture(t)
	e.goToDefinition("notes.caption")
	waitOpened(t, e)
	if !strings.Contains(e.Status, "Opened notes.go · line 9") {
		t.Fatalf("status %q", e.Status)
	}
}

// With no panel open, Open file opens the panel: a file that does not compile may not
// parse either, and the panel is where the person already is. TextEdit would start at
// the top of the file, whatever the status said.
func TestConsoleOpenFileOpensThePanelAtTheLine(t *testing.T) {
	e, code, view := quickFixture(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(view), "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mainFile(e, code)
	code.file.Problem = "main.go:3: expected operand"
	e.console.banner = consoleBanner{kind: compileBanner, action: "Open file", file: "main.go", line: 3}
	called := false
	e.OnOpenFile = func(string) { called = true }
	e.bannerAction()
	e.Tick()
	if called || len(code.opened) != 0 {
		t.Fatalf("went outside Constructor: %+v", code.opened)
	}
	panel := e.code.panel
	if panel == nil || filepath.Base(panel.method.File) != "main.go" {
		t.Fatalf("panel %+v, status %q", panel, e.Status)
	}
	if got := caretLine(e); got != 3 { // the func line, which an error is on, not its body
		t.Fatalf("caret on line %d", got)
	}
}

// What cannot be read goes to the system's editor, and the panel says if that failed.
func TestConsoleOpenFileFallsBackToTheSystemEditor(t *testing.T) {
	e, code, view := quickFixture(t)
	code.fail = errors.New("outside the project")
	code.openErr = errors.New("No editor is registered for .go files.")
	if err := os.WriteFile(filepath.Join(filepath.Dir(view), "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	elsewhere := filepath.Join(t.TempDir(), "elsewhere", "notes.go") // absolute on every system
	e.console.banner = consoleBanner{kind: compileBanner, action: "Open file", file: elsewhere, line: 3}
	e.bannerAction()
	waitOpened(t, e)
	if len(code.opened) != 1 || code.opened[0].File != elsewhere || code.opened[0].Line != 3 {
		t.Fatalf("opened %+v", code.opened)
	}
}

// The status says what happened, which for the system's own editor is not a line.
func TestStatusClaimsOnlyWhatTheEditorDid(t *testing.T) {
	e, _, _ := quickFixture(t)
	place := SourceLocation{File: "/p/home.go", Line: 149}
	e.showOpened(codeOpened{location: place, atLine: true})
	if e.Status != "Opened home.go · line 149" {
		t.Fatalf("status %q", e.Status)
	}
	e.showOpened(codeOpened{location: place})
	if strings.Contains(e.Status, "· line") || !strings.Contains(e.Status, "cannot go to line 149") {
		t.Fatalf("status %q", e.Status)
	}
}

func TestStoredSourcePutsBackIndentTabs(t *testing.T) {
	text := "func x() {\n    y := `a\n    b`\n        if {\n  odd\n}\n"
	want := "func x() {\n\ty := `a\n    b`\n\t\tif {\n  odd\n}\n"
	if got := storedSource(text); got != want {
		t.Fatalf("got %q", got)
	}
	file := "package views\n\nfunc x() {\n\tif {\n\t\ty()\n"
	if got := storedSource(shownSource(file)); got != file {
		t.Fatalf("round trip %q", got)
	}
}

func TestLinePositionGoesInsideAFunction(t *testing.T) {
	source := "package views\n\nfunc x() {\n    y()\n}\nvar z\n"
	if got := source[:linePosition(source, 3)]; !strings.HasSuffix(got, "{\n    ") {
		t.Fatalf("got %q", got)
	}
	if got := source[:linePosition(source, 6)]; !strings.HasSuffix(got, "}\n") {
		t.Fatalf("got %q", got)
	}
	if got := linePosition(source, 99); got != len(source) {
		t.Fatalf("got %d", got)
	}
}

// mainFile is a compile error's file, which is not the one the panel is showing.
func mainFile(e *Editor, code *fakeCode) {
	path := filepath.Join(filepath.Dir(e.Path), "main.go")
	code.file = FileCode{MethodCode: MethodCode{SourceLocation: SourceLocation{File: path, Line: 1}, Source: "package main\n\nfunc main() {\n\tbroken()\n}\n", Hash: "m1"}}
}

func openFileFixture(t *testing.T) (*Editor, *fakeCode) {
	t.Helper()
	e, code, view := quickFixture(t)
	code.openErr = errors.New("No editor is registered for .go files.")
	if err := os.WriteFile(filepath.Join(filepath.Dir(view), "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	openPanel(t, e, func() { e.openFile("notes", 0) })
	e.console.banner = consoleBanner{kind: compileBanner, action: "Open file", file: "./main.go", line: 4}
	mainFile(e, code)
	return e, code
}

func TestConsoleOpenFileMovesThePanelToAnotherFile(t *testing.T) {
	e, code := openFileFixture(t)
	e.bannerAction()
	panel := e.code.panel
	if panel == nil || filepath.Base(panel.method.File) != "main.go" {
		t.Fatalf("panel %+v", panel)
	}
	if got := caretLine(e); got != 4 {
		t.Fatalf("caret on line %d", got)
	}
	if len(code.opened) != 0 {
		t.Fatalf("went to the system editor as well: %+v", code.opened)
	}
}

func TestConsoleOpenFileKeepsUnsavedTextInItsTab(t *testing.T) {
	e, _ := openFileFixture(t)
	e.UI.TextInput("mine()\n")
	e.bannerAction()
	if filepath.Base(e.code.panel.method.File) != "main.go" {
		t.Fatalf("stayed; message %q", e.codeMessageText())
	}
	if dirty := e.code.dirtyTabs(); len(dirty) != 1 || filepath.Base(e.code.tabs[dirty[0]].panel.method.File) != "notes.go" {
		t.Fatalf("unsaved tabs %v", dirty)
	}
}

func TestClosingATabWithUnsavedTextAsksFirst(t *testing.T) {
	e, _ := openFileFixture(t)
	e.UI.TextInput("mine()\n")
	e.bannerAction()
	e.code.requestClose() // main.go, with nothing to lose
	if e.code.panel == nil || filepath.Base(e.code.panel.method.File) != "notes.go" {
		t.Fatal("closing main.go did not go back to notes.go")
	}
	e.code.requestClose()
	if e.code.panel == nil {
		t.Fatal("Close discarded text without a warning")
	}
	if !strings.Contains(e.codeMessageText(), "Close again") {
		t.Fatalf("message %q", e.codeMessageText())
	}
	e.code.requestClose()
	if e.code.panel != nil || len(e.code.tabs) != 0 {
		t.Fatal("the second Close kept it")
	}
}

func TestPressingAProblemInAnotherFileGoesThere(t *testing.T) {
	e, code := openFileFixture(t)
	e.UI.TextInput("mine()\n")
	e.setCodeMessage("Does not compile: ./main.go:4:2: undefined: broken")
	mainFile(e, code)
	e.code.visitProblem()
	if filepath.Base(e.code.panel.method.File) != "main.go" || caretLine(e) != 4 {
		t.Fatalf("on %s line %d, message %q", e.code.panel.method.File, caretLine(e), e.codeMessageText())
	}
	if len(e.code.dirtyTabs()) != 1 {
		t.Fatal("notes.go's text was not kept in its tab")
	}
}

// A check still running from an earlier save answers for text that is gone.
func TestALateCheckDoesNotClearAParseProblem(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openFile("notes", 0) })
	stale := e.code.generation + 1
	e.code.generation = stale
	e.code.generation++ // what saving text that does not parse does
	e.setCodeMessage("Saved, but it does not parse yet: notes.go:3")
	if e.code.checks == nil {
		e.code.checks = make(chan codeCheck, 4)
	}
	e.code.checks <- codeCheck{generation: stale}
	e.Tick()
	if !strings.Contains(e.codeMessageText(), "does not parse") {
		t.Fatalf("message %q", e.codeMessageText())
	}
}

func TestReturnAfterABraceOpensTheBlock(t *testing.T) {
	cases := []struct {
		text  string
		caret int
		typed string
		back  int
	}{
		// After an unclosed {, the } goes below at the line's indent and the caret inside.
		{"func f() {", 10, "\n    \n}", 2},
		{"    if ok {", 11, "\n        \n    }", 6},
		// Between { and }, the } moves down.
		{"x := T{}", 7, "\n    \n", 1},
		{"call()", 5, "\n    \n", 1},
		// A { already closed further on gets no second }.
		{"func f() {\n}", 10, "\n    ", 0},
		// Elsewhere the line's indent carries on.
		{"    x := 1", 10, "\n    ", 0},
		// A brace in a string is not one.
		{`s := "{"`, 8, "\n", 0},
	}
	for _, c := range cases {
		typed, back := enterText(c.text, c.caret)
		if typed != c.typed || back != c.back {
			t.Errorf("Return in %q at %d types %q back %d, want %q back %d", c.text, c.caret, typed, back, c.typed, c.back)
		}
	}
}

func TestReturnLeavesTheCaretInsideTheNewBlock(t *testing.T) {
	e, _, _ := quickFixture(t)
	openPanel(t, e, func() { e.openCode("notes.publish") })
	source := e.widgets[codeSource]
	end := len([]rune(source.Text))
	source.Text += "\nfunc more() {"
	at := end + len([]rune("\nfunc more() {"))
	e.report(e.UI.SetSelection(codeSource, at, at))
	e.codeKey(fluidui.KeyEnter, fluidui.Modifiers{})
	e.UI.TextInput("x := 1")
	if !strings.HasSuffix(source.Text, "func more() {\n    x := 1\n}") {
		t.Fatalf("text ends %q", source.Text[max(0, len(source.Text)-40):])
	}
}
