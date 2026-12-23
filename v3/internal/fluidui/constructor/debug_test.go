package constructor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// fakeDebugger stands in for Delve: it records what it is asked and answers with a
// stop in the fixture's notes.go.
type fakeDebugger struct {
	mu          sync.Mutex
	calls       []string
	breakpoints map[string][]Breakpoint
	file        string
	closed      chan struct{}
	once        sync.Once
}

func newFakeDebugger(file string) *fakeDebugger {
	return &fakeDebugger{breakpoints: map[string][]Breakpoint{}, file: file, closed: make(chan struct{})}
}

func (f *fakeDebugger) note(call string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, call)
}

func (f *fakeDebugger) called() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

func (f *fakeDebugger) SetBreakpoints(file string, list []Breakpoint) ([]BreakpointResult, error) {
	f.mu.Lock()
	f.breakpoints[file] = slices.Clone(list)
	f.mu.Unlock()
	var lines []string
	results := make([]BreakpointResult, len(list))
	for i, b := range list {
		lines = append(lines, fmt.Sprint(b.Line))
		results[i] = BreakpointResult{Line: b.Line, Verified: true}
	}
	f.note("breakpoints " + filepath.Base(file) + " " + strings.Join(lines, ","))
	return results, nil
}
func (f *fakeDebugger) SetPanicBreak(on bool) error {
	f.note(fmt.Sprint("panics ", on))
	return nil
}
func (f *fakeDebugger) Start() error { f.note("start"); return nil }
func (f *fakeDebugger) Continue(thread int) error {
	f.note(fmt.Sprint("continue ", thread))
	return nil
}
func (f *fakeDebugger) Next(thread int) error    { f.note(fmt.Sprint("next ", thread)); return nil }
func (f *fakeDebugger) StepIn(thread int) error  { f.note(fmt.Sprint("in ", thread)); return nil }
func (f *fakeDebugger) StepOut(thread int) error { f.note(fmt.Sprint("out ", thread)); return nil }
func (f *fakeDebugger) Pause(thread int) error   { f.note(fmt.Sprint("pause ", thread)); return nil }
func (f *fakeDebugger) Threads() ([]DebugThread, error) {
	return []DebugThread{{ID: 1, Name: "[Go 1] main.main"}, {ID: 7, Name: "[Go 7] runtime.gopark"}}, nil
}
func (f *fakeDebugger) Stack(thread int) ([]DebugFrame, error) {
	if thread == 7 {
		return []DebugFrame{{ID: 2000, Name: "runtime.gopark", File: "/go/src/runtime/proc.go", Line: 435}}, nil
	}
	return []DebugFrame{{ID: 1000, Name: "notes/views.(*Notes).Publish", File: f.file, Line: 9}, {ID: 1001, Name: "runtime.goexit", File: "/go/src/runtime/asm.s", Line: 1}}, nil
}
func (f *fakeDebugger) Scopes(frame int) ([]DebugScope, error) {
	return []DebugScope{{Name: "Locals", Reference: 50}}, nil
}
func (f *fakeDebugger) Variables(reference int) ([]DebugVariable, error) {
	switch reference {
	case 50:
		return []DebugVariable{{Name: "n", Value: "*notes/views.Notes {Count: 2}", Type: "*notes/views.Notes", Reference: 51},
			{Name: "items", Value: "[]int len: 150, cap: 150, [0,1,2]", Type: "[]int", Reference: 60, Indexed: 150}}, nil
	case 60: // the first 64 of 150, as Delve sends a long slice
		var items []DebugVariable
		for i := range 64 {
			items = append(items, DebugVariable{Name: fmt.Sprintf("[%d]", i), Value: fmt.Sprint(i), Type: "int"})
		}
		return items, nil
	case 51: // a pointer: what it points at, unnamed
		return []DebugVariable{{Name: "", Value: "notes/views.Notes {Count: 2}", Type: "notes/views.Notes", Reference: 52}}, nil
	case 52:
		return []DebugVariable{{Name: "Count", Value: "2", Type: "int"}}, nil
	}
	return nil, fmt.Errorf("no variables %d", reference)
}
func (f *fakeDebugger) MoreVariables(reference, start, count int) ([]DebugVariable, error) {
	f.note(fmt.Sprintf("more %d %d %d", reference, start, count))
	var items []DebugVariable
	for i := start; i < min(start+count, 150); i++ {
		items = append(items, DebugVariable{Name: fmt.Sprintf("[%d]", i), Value: fmt.Sprint(i), Type: "int"})
	}
	return items, nil
}

func (f *fakeDebugger) Evaluate(expression string, frame int) (DebugVariable, error) {
	if expression == "n.Count*10" {
		return DebugVariable{Name: expression, Value: "20"}, nil
	}
	return DebugVariable{}, fmt.Errorf("could not find symbol value for %s", expression)
}
func (f *fakeDebugger) Close() {
	f.note("close")
	f.once.Do(func() { close(f.closed) })
}

// debugFixture is the quick fixture as a Go project, with a debugger to run under.
func debugFixture(t *testing.T) (*Editor, *fakeDebugger, chan chan<- DebugEvent, string) {
	t.Helper()
	e, code, view := quickFixture(t)
	dir := filepath.Dir(view)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(code.file.File, []byte(wholeFile), 0o644); err != nil {
		t.Fatal(err)
	}
	file := canonicalPath(code.file.File)
	debugger := newFakeDebugger(file)
	connections := make(chan chan<- DebugEvent, 4)
	e.DebugConnect = func(ctx context.Context, address string, events chan<- DebugEvent) (Debugger, error) {
		if address != "127.0.0.1:4711" {
			t.Errorf("connected to %q", address)
		}
		select {
		case connections <- events:
		default:
		}
		return debugger, nil
	}
	e.OnDebug = func() (string, error) {
		e.StartJob(RunJob, &heldJob{}, "wails3 dev --debug 127.0.0.1:4711")
		return "127.0.0.1:4711", nil
	}
	openPanel(t, e, func() { e.openFile("notes", 0) })
	return e, debugger, connections, file
}

// tickUntil ticks the editor until done says so.
func debugTickUntil(t *testing.T, e *Editor, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("never %s; status %q", what, e.Status)
		}
		e.Tick()
		time.Sleep(5 * time.Millisecond)
	}
}

func gutterClick(e *Editor, line int) {
	source := e.widgets[codeSource]
	source.OnEvent(fluidui.Event{Type: fluidui.GutterClick, ID: codeSource, Value: line})
}

func TestAClickOnALineNumberTogglesABreakpoint(t *testing.T) {
	e, _, _, file := debugFixture(t)
	source := e.widgets[codeSource]
	if source.LineMarks == nil {
		t.Fatal("the editor keeps no room for breakpoints, so clicks on its numbers move the caret")
	}
	gutterClick(e, 9)
	if !e.Workspace.Showing(breakpointsPanelID) {
		t.Fatal("a breakpoint did not bring the Breakpoints tab, where its settings are")
	}
	if got := e.debug.breakpoints[file]; len(got) != 1 || got[0].Line != 9 {
		t.Fatalf("breakpoints = %+v", got)
	}
	if source.LineMarks[9]&fluidui.LineBreakpoint == 0 {
		t.Fatalf("line 9 shows %v", source.LineMarks[9])
	}
	gutterClick(e, 9)
	if len(e.debug.breakpoints[file]) != 0 || source.LineMarks[9] != 0 {
		t.Fatalf("a second click left %+v, mark %v", e.debug.breakpoints[file], source.LineMarks[9])
	}
	if e.Workspace.Showing(breakpointsPanelID) {
		t.Fatal("the debugger's tabs stayed with nothing in them")
	}
}

func TestF9PutsABreakpointOnTheCaretsLine(t *testing.T) {
	e, _, _, file := debugFixture(t)
	line := caretLine(e)
	if !e.key(fluidui.KeyF9, fluidui.Modifiers{}) {
		t.Fatal("F9 did nothing")
	}
	if got := e.debug.breakpoints[file]; len(got) != 1 || got[0].Line != line {
		t.Fatalf("breakpoints = %+v, caret on %d", got, line)
	}
}

func TestADebugRunStopsAtABreakpointAndSteps(t *testing.T) {
	e, debugger, connections, _ := debugFixture(t)
	if e.Workspace.Showing(debugPanelID) {
		t.Fatal("the Debug panel takes the editor's room before there is anything to debug")
	}
	gutterClick(e, 9)
	if !e.widgets["editor:debug-app"].Hidden && e.widgets["editor:debug-app"].Disabled {
		t.Fatal("Debug is not offered")
	}
	e.debug.click()
	if !e.Debugging() {
		t.Fatalf("no debug session; status %q", e.Status)
	}
	if !e.Workspace.Showing(debugPanelID) {
		t.Fatal("a debug run did not show the Debug panel")
	}
	var events chan<- DebugEvent
	select {
	case events = <-connections:
	case <-time.After(5 * time.Second):
		t.Fatal("the session never connected")
	}
	debugTickUntil(t, e, "connected", func() bool { return e.debug.connected })
	calls := debugger.called()
	if i, j := slices.Index(calls, "breakpoints notes.go 9"), slices.Index(calls, "start"); i < 0 || j < i {
		t.Fatalf("the app was let run before its breakpoints were given: %q", calls)
	}

	events <- DebugEvent{Kind: DebugStopped, Thread: 1, Reason: "breakpoint"}
	debugTickUntil(t, e, "showed the stop", func() bool { return e.debug.paused && len(e.debug.values) > 0 })
	source := e.widgets[codeSource]
	if source.LineMarks[9]&fluidui.LineStopped == 0 {
		t.Fatalf("line 9 shows %v, not the stop", source.LineMarks[9])
	}
	if !strings.Contains(e.Status, "Paused: at a breakpoint") {
		t.Fatalf("the status says %q", e.Status)
	}
	if pick := e.widgets[debugThreadPick]; pick.Disabled || pick.Choice != "1" || len(pick.Options) != 2 {
		t.Fatalf("the goroutine picker: disabled %v, choice %q, %d options", pick.Disabled, pick.Choice, len(pick.Options))
	}
	node := func(id string) (fluidui.TreeNode, bool) {
		nodes, _ := e.debug.variableNodes()
		i := slices.IndexFunc(nodes, func(n fluidui.TreeNode) bool { return n.ID == id })
		if i < 0 {
			return fluidui.TreeNode{}, false
		}
		return nodes[i], true
	}
	n, ok := node("v:Locals/n")
	if !ok || !n.Branch || n.Detail != "= {*views.Notes}" {
		t.Fatalf("n shows as %+v", n)
	}
	if frames := e.debug.frameTree.State(); frames.Selected != "f:0" {
		t.Fatalf("the stopped frame is not chosen: %+v", frames)
	}
	// The value sits beside the line that set it: the receiver, on the func line.
	if note := source.LineNotes[8]; note != "n: {*views.Notes}" {
		t.Fatalf("line 8 says %q; notes %v", note, source.LineNotes)
	}

	// A variable opens to its members.
	e.debug.expandVariable(fluidui.TreeExpansion{ID: "v:Locals/n", Expanded: true})
	debugTickUntil(t, e, "opened n", func() bool {
		member, ok := node("v:Locals/n/Count")
		return ok && member.Detail == "= {int} 2"
	})

	// A long slice opens to its first items, then pages.
	e.debug.expandVariable(fluidui.TreeExpansion{ID: "v:Locals/items", Expanded: true})
	debugTickUntil(t, e, "opened items", func() bool {
		more, ok := node("v:Locals/items/…more")
		return ok && more.Text == "… 86 more"
	})
	e.debug.showMoreVariables("v:Locals/items/…more")
	debugTickUntil(t, e, "showed the rest", func() bool {
		_, last := node("v:Locals/items/[149]")
		_, more := node("v:Locals/items/…more")
		return last && !more
	})
	if !slices.Contains(debugger.called(), "more 60 64 100") {
		t.Fatalf("paged as %q", debugger.called())
	}

	// The goroutines: the stopped one's group first, the runtime's hidden.
	e.reportBuild(e.Workspace.Activate(goroutinesPanelID))
	e.debug.loadGoroutinePlaces()
	debugTickUntil(t, e, "found where the goroutines are", func() bool { return len(e.debug.places) == 2 })
	groups, _ := e.debug.goroutineNodes()
	if len(groups) < 2 || groups[0].Text != "views.(*Notes).Publish" || groups[1].ID != "t:1" || !strings.Contains(groups[len(groups)-1].Text, "hidden") {
		t.Fatalf("goroutines %+v", groups)
	}
	e.reportBuild(e.Workspace.Activate(debugPanelID))

	// A watch is worked out in the frame shown.
	e.debug.addWatch("n.Count*10")
	debugTickUntil(t, e, "watched", func() bool { return e.debug.watched["n.Count*10"].value.Value == "20" })

	if !e.key(fluidui.KeyF10, fluidui.Modifiers{}) {
		t.Fatal("F10 did not step while paused")
	}
	debugTickUntil(t, e, "stepped", func() bool { return slices.Contains(debugger.called(), "next 1") })
	if e.debug.paused || source.LineMarks[9]&fluidui.LineStopped != 0 {
		t.Fatal("the stop is still shown after stepping on")
	}
	if e.key(fluidui.KeyF10, fluidui.Modifiers{}) {
		t.Fatal("F10 stepped a running app")
	}

	// Breakpoints changed while running are given at once.
	gutterClick(e, 8)
	debugTickUntil(t, e, "gave the new breakpoint", func() bool { return slices.Contains(debugger.called(), "breakpoints notes.go 8,9") })

	// The run ending ends the session, and the app with it.
	e.console.job.(*heldJob).failed = fmt.Errorf("stopped")
	debugTickUntil(t, e, "ended", func() bool { return !e.Debugging() })
	if !e.Workspace.Showing(debugPanelID) {
		t.Fatal("the Debug panel went with the run, and its breakpoints with it")
	}
	select {
	case <-debugger.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("the debugger was left connected")
	}
}

func TestTheMenuPausesWhenAnEventFires(t *testing.T) {
	e, _, _, _ := debugFixture(t)
	choice, ok := option(e.quickOptions("wired"), quickPause+"notes.publish")
	if !ok || choice.Label != "Pause when click fires" {
		t.Fatalf("the wired button's menu has %+v", e.quickOptions("wired"))
	}
	if _, ok := option(e.quickOptions("save"), quickPause+"notes.publish"); ok {
		t.Fatal("a button wired to nothing offers to pause")
	}
	e.contextAction("wired", quickPause+"notes.publish")
	// The fake's Where says notes.publish starts at /p/views/notes.go:9.
	if got := e.debug.breakpoints[canonicalPath("/p/views/notes.go")]; len(got) != 1 || got[0].Line != 9 {
		t.Fatalf("breakpoints = %+v; status %q", e.debug.breakpoints, e.Status)
	}
}

func TestDebugOffersDelveWhenItIsMissing(t *testing.T) {
	e, _, _, _ := debugFixture(t)
	installed := make(chan struct{}, 1)
	e.InstallDebugger = func() error { installed <- struct{}{}; return nil }
	e.OnDebug = func() (string, error) { return "", fmt.Errorf("Delve, the Go debugger, is not installed") }
	e.debug.click()
	e.Tick()
	if !e.debug.missing || e.widgets[debugInstall].Hidden {
		t.Fatal("no offer to install Delve")
	}
	e.debug.installDelve()
	select {
	case <-installed:
	case <-time.After(5 * time.Second):
		t.Fatal("the install never ran")
	}
	debugTickUntil(t, e, "said Delve is installed", func() bool { return !e.debug.missing && !e.debug.install })
}

func TestValuesReadAsGoLandShowsThem(t *testing.T) {
	for _, c := range []struct {
		v    DebugVariable
		want string
	}{
		{DebugVariable{Value: "*prefs2/views.Preferences {Name: fluidui.Property[string] {value: \"Ada\"}}", Type: "*prefs2/views.Preferences", Reference: 3}, "{*views.Preferences}"},
		{DebugVariable{Value: "github.com/wailsapp/wails/v3/pkg/fluidui.Property[string] {mu: sync.Mutex {}, value: \"Ada, \\\"Lea\\\"\", nextID: 1}", Type: "github.com/wailsapp/wails/v3/pkg/fluidui.Property[string]", Reference: 4}, `"Ada, \"Lea\""`},
		{DebugVariable{Value: "fluidui.Property[bool] {mu: sync.Mutex {state: 0}, value: true, nextID: 0}", Type: "github.com/wailsapp/wails/v3/pkg/fluidui.Property[bool]", Reference: 6}, "true"},
		{DebugVariable{Value: "fluidui.Property[main.Note] {mu: sync.Mutex {}, value: main.Note {Title: \"a\", Tags: []string len: 1, cap: 1, [\"x\"]}, nextID: 2}", Type: "github.com/wailsapp/wails/v3/pkg/fluidui.Property[main.Note]", Reference: 7}, `main.Note {Title: "a", Tags: []string len: 1, cap: 1, ["x"]}`},
		{DebugVariable{Value: "[]string len: 2, cap: 2, [\"a\",\"b\"]", Type: "[]string", Reference: 5}, `{[]string} len 2  ["a","b"]`},
		{DebugVariable{Value: "3", Type: "int"}, "{int} 3"},
		{DebugVariable{Value: "\"hello\"", Type: "string"}, `{string} "hello"`},
		{DebugVariable{Value: "error nil", Type: "error"}, "{error} nil"},
	} {
		if got := variableDetail(c.v); got != c.want {
			t.Errorf("%s shows %q, want %q", c.v.Value, got, c.want)
		}
	}
}

func TestInlineValuesGoWhereTheValueWasSet(t *testing.T) {
	lines := strings.Split("func (p *Prefs) Save() error {\n\tpath, err := where()\n\tif err != nil {\n\t\treturn err\n\t}\n\tcount++\n\tdata := 1", "\n")
	for name, want := range map[string]int{"p": 0, "path": 1, "err": 1, "count": 5, "data": 6} {
		if got, ok := settingLine(lines, name); !ok || got != want {
			t.Errorf("%s set on line %d (%v), want %d", name, got, ok, want)
		}
	}
	if _, ok := settingLine(lines, "missing"); ok {
		t.Error("a name that is not there was placed")
	}
}

func TestConstructorsPanelsScrollWithoutElasticBounce(t *testing.T) {
	e, _, _ := quickFixture(t)
	firm := 0
	for id, w := range e.widgets {
		if w.Kind != fluidui.ScrollAreaKind {
			continue
		}
		if w.ScrollArea == nil || w.ScrollArea.VerticalElasticity != fluidui.ScrollElasticNone || w.ScrollArea.HorizontalElasticity != fluidui.ScrollElasticNone {
			t.Errorf("%s bounces", id)
		}
		firm++
	}
	for _, panel := range []string{"library", "inspector", codePanelID, debugPanelID} {
		host, ok := e.UI.Lookup(e.Workspace.ContentID(panel))
		if !ok || host.ScrollArea == nil || host.ScrollArea.VerticalElasticity != fluidui.ScrollElasticNone {
			t.Errorf("panel %s bounces", panel)
		}
	}
	if firm == 0 {
		t.Fatal("no scroll areas were looked at")
	}
	if layers := e.layers.tree.Root(); layers.ScrollArea == nil || layers.ScrollArea.VerticalElasticity != fluidui.ScrollElasticNone {
		t.Error("the Layers tree bounces")
	}
}

func TestTheExpressionUnderThePointer(t *testing.T) {
	text := []rune("\tp.Name.Set(\"Ada\") // p.Status\n\tcount := len(items)\n")
	for at, want := range map[int]string{1: "p", 4: "p.Name", 8: "p.Name.Set", 14: "", 25: "", 34: "count", 43: "len", 48: "items"} {
		if got := expressionAt(text, at); got != want {
			t.Errorf("at %d (%q): %q, want %q", at, string(text[max(0, at-2):min(len(text), at+2)]), got, want)
		}
	}
}

func TestRestingOnANameShowsItsValue(t *testing.T) {
	e, _, connections, _ := debugFixture(t)
	gutterClick(e, 9)
	e.debug.click()
	events := <-connections
	debugTickUntil(t, e, "connected", func() bool { return e.debug.connected })
	events <- DebugEvent{Kind: DebugStopped, Thread: 1, Reason: "breakpoint"}
	debugTickUntil(t, e, "paused", func() bool { return e.debug.paused && len(e.debug.frames) > 0 })
	source := e.widgets[codeSource]
	// The pointer on "n" in "func (n *Notes) Publish() error {", line 8.
	text := []rune(source.Text)
	at := strings.Index(string(text), "func (n *Notes)") + len("func (")
	point := func() (float64, float64) {
		for x := source.Bounds.X; x < source.Bounds.X+source.Bounds.W; x++ {
			for y := source.Bounds.Y; y < source.Bounds.Y+source.Bounds.H; y += 2 {
				if offset, ok := e.UI.TextOffsetAt(codeSource, x, y); ok && offset == at {
					return x + 2, y
				}
			}
		}
		t.Fatal("no point is over n")
		return 0, 0
	}
	x, y := point()
	e.UI.PointerMove(x, y)
	e.debug.debugger = &evaluating{Debugger: e.debug.debugger}
	e.Tick()
	e.debug.hover.since = e.debug.hover.since.Add(-time.Second)
	debugTickUntil(t, e, "showed n", func() bool { return !e.widgets[codeHoverValue].Hidden })
	if e.debug.hover.shown != "n" || hoverText("n", e.debug.hover.value) != "n = {*views.Notes}" {
		t.Fatalf("shows %q = %+v", e.debug.hover.shown, e.debug.hover.value)
	}
}

// evaluating answers expressions as the fake's variables do.
type evaluating struct{ Debugger }

func (evaluating) Evaluate(expression string, frame int) (DebugVariable, error) {
	if expression == "n" {
		return DebugVariable{Name: "n", Value: "*notes/views.Notes {Count: 2}", Type: "*notes/views.Notes", Reference: 51}, nil
	}
	return DebugVariable{}, fmt.Errorf("could not find symbol value for %s", expression)
}

func TestASecondaryClickOnALineNumberOpensItsBreakpoint(t *testing.T) {
	e, _, _, file := debugFixture(t)
	source := e.widgets[codeSource]
	source.OnEvent(fluidui.Event{Type: fluidui.GutterMenu, ID: codeSource, Value: 9})
	e.Tick()
	if got := e.debug.breakpoints[file]; len(got) != 1 || got[0].Line != 9 {
		t.Fatalf("breakpoints %+v", got)
	}
	if !e.Workspace.Showing(breakpointsPanelID) || e.debug.selected != breakpointKey(file, 9) {
		t.Fatalf("Breakpoints showing %v, chosen %q", e.Workspace.Showing(breakpointsPanelID), e.debug.selected)
	}
	if focused := e.UI.Focused(); !strings.HasSuffix(focused, ":condition") {
		t.Fatalf("the keyboard is in %q, not the condition", focused)
	}
}

func TestAPausedDebuggerIsQuietBetweenEvents(t *testing.T) {
	e, _, connections, _ := debugFixture(t)
	gutterClick(e, 9)
	e.debug.click()
	events := <-connections
	debugTickUntil(t, e, "connected", func() bool { return e.debug.connected })
	events <- DebugEvent{Kind: DebugStopped, Thread: 1, Reason: "breakpoint"}
	debugTickUntil(t, e, "paused", func() bool { return e.debug.paused && len(e.debug.values) > 0 })
	e.debug.expandVariable(fluidui.TreeExpansion{ID: "v:Locals/n", Expanded: true})
	for range 20 {
		e.Tick()
		time.Sleep(5 * time.Millisecond)
	}
	busy := 0
	for range 30 {
		if e.Tick(); e.relaid {
			busy++
		}
	}
	if busy > 0 {
		t.Fatalf("%d of 30 idle ticks changed something: each lays the window out again, and scrolling stutters", busy)
	}
}

// propertyDebugger answers for a fluidui.Property[Note]: its fields, and the Note's.
type propertyDebugger struct{ fakeDebugger }

func (*propertyDebugger) Variables(reference int) ([]DebugVariable, error) {
	switch reference {
	case 70:
		return []DebugVariable{{Name: "mu", Value: "sync.Mutex {}", Reference: 72}, {Name: "value", Value: "main.Note {Title: \"a\"}", Type: "main.Note", Reference: 71}, {Name: "nextID", Value: "2", Type: "int"}}, nil
	case 71:
		return []DebugVariable{{Name: "Title", Value: "\"a\"", Type: "string"}}, nil
	}
	return nil, nil
}

func TestAPropertyOpensToWhatItHolds(t *testing.T) {
	debugger := &propertyDebugger{}
	members, err := membersOf(debugger, 70)
	if err == nil {
		members, err = propertyMembers(debugger, members)
	}
	if err != nil || len(members) != 1 || members[0].Name != "Title" {
		t.Fatalf("a Property[Note] opens to %+v, %v: its Note's fields, not its mutex", members, err)
	}
	if !composite("main.Note {Title: \"a\"}") || composite("\"Ada\"") || composite("true") {
		t.Fatal("which values open is wrong")
	}
}
