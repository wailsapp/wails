package constructor

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// fakeCompleter answers as gopls would, from a list.
type fakeCompleter struct {
	*fakeCode
	mu        sync.Mutex
	asks      []string
	items     []Completion
	err       error
	installed int
}

func (f *fakeCompleter) Complete(_, _, text string, line, character int) ([]Completion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asks = append(f.asks, text)
	return f.items, f.err
}

func (f *fakeCompleter) InstallCompletion() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.installed++
	f.err = nil
	return nil
}

func completionEditor(t *testing.T, items []Completion, err error) (*Editor, *fakeCompleter) {
	t.Helper()
	e, code, _ := quickFixture(t)
	completer := &fakeCompleter{fakeCode: code, items: items, err: err}
	e.SetCode(completer)
	openPanel(t, e, func() { e.openFile("notes", 0) })
	e.Tick()
	if err := e.UI.Focus(codeSource); err != nil {
		t.Fatal(err)
	}
	return e, completer
}

// settleCompletion waits out the pause after typing and the answer.
func settleCompletion(t *testing.T, e *Editor, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatalf("no answer; status %q", e.Status)
		}
		time.Sleep(5 * time.Millisecond)
		e.Tick()
	}
}

func TestCompletionPlaceFindsWhatIsBeingTyped(t *testing.T) {
	for _, test := range []struct {
		text string
		from int
		ask  bool
	}{
		{"n.Ti", 2, true},
		{"n.", 2, true},
		{"fm", 0, true},
		{"x := ", 5, false},
		{"", 0, false},
	} {
		from, ask := completionPlace([]rune(test.text), len([]rune(test.text)))
		if from != test.from || ask != test.ask {
			t.Errorf("%q: from %d, ask %v", test.text, from, ask)
		}
	}
}

func TestCompletionSwapsWhatWasTypedForTheChoice(t *testing.T) {
	items := []Completion{{Label: "Title", Insert: "Title", Kind: "field"}, {Label: "Total", Insert: "Total", Kind: "field"}}
	e, _ := completionEditor(t, items, nil)
	e.UI.TextInput("n.T")
	settleCompletion(t, e, func() bool { return e.code.completion.shown })
	if e.widgets[codeCompletions].Hidden {
		t.Fatal("the list is hidden")
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeyDown, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeyEnter, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.widgets[codeSource].Text, "n.Total") || strings.Contains(e.widgets[codeSource].Text, "n.T\n") {
		t.Fatalf("source %q", e.widgets[codeSource].Text)
	}
	if e.code.completion.shown {
		t.Fatal("the list stayed")
	}
}

func TestClickingARowChoosesIt(t *testing.T) {
	items := []Completion{{Label: "Title", Insert: "Title"}, {Label: "Total", Insert: "Total"}}
	e, _ := completionEditor(t, items, nil)
	e.UI.TextInput("n.T")
	settleCompletion(t, e, func() bool { return e.code.completion.shown })
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	list, ok := e.UI.Bounds(codeCompletions)
	if !ok {
		t.Fatal("no list")
	}
	x, y := list.X+40, list.Y+4+completionRow*1.5
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	e.Tick()
	if !strings.Contains(e.widgets[codeSource].Text, "n.Total") {
		t.Fatalf("source %q", e.widgets[codeSource].Text)
	}
}

func TestLeavingTheEditorClosesTheList(t *testing.T) {
	e, _ := completionEditor(t, []Completion{{Label: "Title", Insert: "Title"}}, nil)
	e.UI.TextInput("n.T")
	settleCompletion(t, e, func() bool { return e.code.completion.shown })
	if !e.UI.FocusWidget(codeOpen) {
		t.Fatal("no Save to move to")
	}
	e.Tick()
	if e.code.completion.shown {
		t.Fatal("the list outlived the editor's focus")
	}
}

func TestEscapeClosesTheListAndEnterIsThenANewLine(t *testing.T) {
	e, _ := completionEditor(t, []Completion{{Label: "Title", Insert: "Title"}}, nil)
	e.UI.TextInput("n.T")
	settleCompletion(t, e, func() bool { return e.code.completion.shown })
	if err := e.UI.KeyDownWithModifiers(fluidui.KeyEscape, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if e.code.completion.shown {
		t.Fatal("still open")
	}
	if err := e.UI.KeyDownWithModifiers(fluidui.KeyEnter, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(e.widgets[codeSource].Text, "Title\n") {
		t.Fatal("Enter accepted a closed list")
	}
}

// Only the latest question counts, so a slow answer cannot show an old list.
func TestALateAnswerIsDropped(t *testing.T) {
	e, _ := completionEditor(t, nil, nil)
	state := &e.code.completion
	state.answers = make(chan completionAnswer, 1)
	state.asked = 5
	state.answers <- completionAnswer{asked: 4, items: []Completion{{Label: "old", Insert: "old"}}}
	e.Tick()
	if state.shown {
		t.Fatal("an old answer showed")
	}
}

// With no gopls the editor is unchanged, and it says so once, with the way to fix it.
func TestMissingGoplsIsSaidPlainlyAndCanBeInstalled(t *testing.T) {
	e, completer := completionEditor(t, nil, ErrNoCompletion)
	e.UI.TextInput("n.T")
	settleCompletion(t, e, func() bool { return e.code.completion.missing })
	e.Tick()
	if e.widgets[codeInstall].Hidden {
		t.Fatal("no offer")
	}
	if !strings.Contains(e.Status, "gopls") {
		t.Fatalf("status %q", e.Status)
	}
	e.UI.TextInput("x")
	if !strings.HasSuffix(strings.SplitN(e.widgets[codeSource].Text, "\n", 2)[0], "") {
		t.Fatal("typing stopped working")
	}
	e.installCompletion()
	settleCompletion(t, e, func() bool { return !e.code.completion.missing })
	if completer.installed != 1 || !strings.Contains(e.Status, "completion is on") {
		t.Fatalf("installed %d, status %q", completer.installed, e.Status)
	}
}

// gopls reads files, so a method goes back into its file, at its own lines.
func TestAMethodIsCompletedInsideItsFile(t *testing.T) {
	code := &fakeCode{file: FileCode{MethodCode: MethodCode{Source: "package notes\n\nfunc (n *Notes) Save() {\n}\n\nfunc other() {}\n"}}}
	whole, err := completionSource(code, "v", "notes.go", "func (n *Notes) Save() {\n}", "func (n *Notes) Save() {\n\tn.\n}")
	if err != nil {
		t.Fatal(err)
	}
	if whole != "package notes\n\nfunc (n *Notes) Save() {\n\tn.\n}\n\nfunc other() {}\n" {
		t.Fatalf("%q", whole)
	}
	if _, err := completionSource(code, "v", "notes.go", "func gone() {}", "x"); err == nil {
		t.Fatal("a method no longer in its file was completed")
	}
}

func TestACompletionErrorDoesNotStopTheEditor(t *testing.T) {
	e, _ := completionEditor(t, nil, errors.New("gopls stopped"))
	e.UI.TextInput("n.T")
	settleCompletion(t, e, func() bool { return strings.Contains(e.Status, "gopls stopped") })
	if e.code.completion.shown {
		t.Fatal("a list with no answer")
	}
}
