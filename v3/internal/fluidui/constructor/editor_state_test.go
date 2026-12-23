//go:build !production

package constructor

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// fakeApp stands in for the running app's automation.
type fakeApp struct {
	mu       sync.Mutex
	props    []AppProperty
	calls    []string
	refuse   map[string]string // a refusal for each name
	down     error             // what every call fails with, while set
	closed   int
	connects int
}

func (f *fakeApp) connect(address string) (AppState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.connects++
	if f.down != nil {
		return nil, f.down
	}
	return f, nil
}

func (f *fakeApp) Properties() ([]AppProperty, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down != nil {
		return nil, f.down
	}
	f.calls = append(f.calls, "list")
	return slices.Clone(f.props), nil
}

func (f *fakeApp) SetProperty(name, value string) (AppProperty, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down != nil {
		return AppProperty{}, f.down
	}
	f.calls = append(f.calls, "set "+name+" "+value)
	if why, ok := f.refuse[name]; ok {
		return AppProperty{}, StateRefusal(why)
	}
	for i := range f.props {
		if f.props[i].Name == name {
			f.props[i].Value = value
			return f.props[i], nil
		}
	}
	return AppProperty{}, StateRefusal("no property is named " + name)
}

func (f *fakeApp) Close() {
	f.mu.Lock()
	f.closed++
	f.mu.Unlock()
}

func (f *fakeApp) called() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

func (f *fakeApp) count(prefix string) int {
	n := 0
	for _, call := range f.called() {
		if strings.HasPrefix(call, prefix) {
			n++
		}
	}
	return n
}

// stateEditor is a Console editor with a running app that has the fake's properties,
// and the State panel in front.
func stateEditor(t *testing.T, app *fakeApp) (*Editor, *fakeJob) {
	t.Helper()
	e := consoleEditor(t)
	e.AppAddress = func() string { return "127.0.0.1:9" }
	e.ConnectState = app.connect
	job := running(e, RunJob, "task: [run] ./bin/x-dev")
	if err := e.Workspace.Activate(statePanel); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	return e, job
}

// stateTickUntil ticks, as often as the panel polls, until done says so.
func stateTickUntil(t *testing.T, e *Editor, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("never %s; headline %q", what, e.stateHeadline())
		}
		e.state.last = time.Time{}
		e.Tick()
		time.Sleep(2 * time.Millisecond)
	}
}

func stateRowID(name string) string {
	return "state:p:" + strconv.Itoa(len(name)) + ":" + sanitizeID(name)
}

func stateInputText(t *testing.T, e *Editor, name string) string {
	t.Helper()
	w, ok := e.UI.Lookup(stateRowID(name) + ":value")
	if !ok {
		t.Fatalf("no value box for %s", name)
	}
	return w.Text
}

func stateMessage(e *Editor, name string) string {
	if w, ok := e.UI.Lookup(stateRowID(name) + ":message"); ok {
		return w.Text
	}
	return ""
}

// enter types into a row's box and presses Enter.
func stateEnter(t *testing.T, e *Editor, name, text string) {
	t.Helper()
	w, ok := e.UI.Lookup(stateRowID(name) + ":value")
	if !ok {
		t.Fatalf("no value box for %s", name)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: w.ID, Value: text})
	w.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: w.ID, Value: text})
}

func twoProperties() *fakeApp {
	return &fakeApp{props: []AppProperty{
		{Name: "name.value", Type: "string", Value: `"Ada"`},
		{Name: "count", Type: "int", Value: "3"},
	}, refuse: map[string]string{}}
}

func TestStatePanelSaysWhenNothingRuns(t *testing.T) {
	e := consoleEditor(t)
	e.AppAddress = func() string { return "127.0.0.1:9" }
	e.ConnectState = twoProperties().connect
	if err := e.Workspace.Activate(statePanel); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if got := e.stateHeadline(); got != stateNoRun {
		t.Fatalf("headline %q", got)
	}
	if w, ok := e.UI.Lookup("state:headline"); !ok || w.Text != stateNoRun {
		t.Fatalf("the panel shows %+v", w)
	}
}

func TestStatePanelListsTheAppsPropertiesAndFollowsThem(t *testing.T) {
	app := twoProperties()
	e, job := stateEditor(t, app)
	stateTickUntil(t, e, "listed", func() bool { return len(e.state.rows) == 2 && stateInputText2(e, "count") == "3" })
	if got := stateInputText(t, e, "name.value"); got != `"Ada"` {
		t.Fatalf("name.value shows %q", got)
	}
	if w, _ := e.UI.Lookup(stateRowID("count") + ":type"); w == nil || w.Text != "int" {
		t.Fatalf("type shows %+v", w)
	}
	// What the app changes shows up on a later poll.
	app.mu.Lock()
	app.props[1].Value = "4"
	app.mu.Unlock()
	stateTickUntil(t, e, "followed the app", func() bool { return stateInputText2(e, "count") == "4" })
	if got := app.connects; got != 1 {
		t.Fatalf("connected %d times: one session is kept open", got)
	}
	// Ending the run puts the panel back to saying so, and closes the session.
	job.end(e, nil)
	e.Tick()
	if e.state.link != nil || e.stateHeadline() != stateNoRun {
		t.Fatalf("after the run: headline %q", e.stateHeadline())
	}
	stateTickUntil(t, e, "closed the session", func() bool { app.mu.Lock(); defer app.mu.Unlock(); return app.closed == 1 })
}

// stateInputText2 is stateInputText that says "" instead of failing.
func stateInputText2(e *Editor, name string) string {
	if w, ok := e.UI.Lookup(stateRowID(name) + ":value"); ok {
		return w.Text
	}
	return ""
}

func TestStatePanelSaysHowToGetRows(t *testing.T) {
	app := &fakeApp{}
	e, _ := stateEditor(t, app)
	stateTickUntil(t, e, "said so", func() bool { return e.stateHeadline() == stateNone })
}

func TestStatePanelDoesNotPollWhileHidden(t *testing.T) {
	app := twoProperties()
	e, _ := stateEditor(t, app)
	stateTickUntil(t, e, "listed", func() bool { return len(e.state.rows) == 2 })
	if err := e.Workspace.Activate(consolePanel); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	before := app.count("list")
	for range 5 {
		e.state.last = time.Time{}
		e.Tick()
		time.Sleep(2 * time.Millisecond)
	}
	if after := app.count("list"); after != before {
		t.Fatalf("polled %d more times with the panel hidden", after-before)
	}
}

func TestStateValueIsSetAndRefusalsShowBesideTheRow(t *testing.T) {
	app := twoProperties()
	app.refuse["count"] = "count is an int, not a string"
	e, _ := stateEditor(t, app)
	stateTickUntil(t, e, "listed", func() bool { return len(e.state.rows) == 2 && stateInputText2(e, "name.value") != "" })

	stateEnter(t, e, "name.value", `"Grace"`)
	stateTickUntil(t, e, "set", func() bool {
		return stateMessage(e, "name.value") == "Set" && stateInputText2(e, "name.value") == `"Grace"`
	})
	if !slices.Contains(app.called(), `set name.value "Grace"`) {
		t.Fatalf("calls %q", app.called())
	}

	stateEnter(t, e, "count", `"many"`)
	stateTickUntil(t, e, "refused", func() bool { return stateMessage(e, "count") == "count is an int, not a string" })
	if w, _ := e.UI.Lookup(stateRowID("count") + ":value"); w == nil || !w.Invalid {
		t.Fatal("the refused row is not marked")
	}

	// Text that is not JSON never leaves the editor.
	stateEnter(t, e, "count", `three`)
	stateTickUntil(t, e, "said so", func() bool { return stateMessage(e, "count") == "That is not valid JSON" })
	if app.count("set count three") != 0 {
		t.Fatalf("invalid JSON was sent: %q", app.called())
	}
}

func TestStateSecretsAndNotesAreNotEditable(t *testing.T) {
	app := &fakeApp{props: []AppProperty{
		{Name: "token", Type: "string", Secret: true},
		{Name: "handle", Type: "*os.File", Note: "cannot be encoded as JSON"},
	}}
	e, _ := stateEditor(t, app)
	stateTickUntil(t, e, "listed", func() bool { _, ok := e.UI.Lookup(stateRowID("token") + ":secret"); return ok })
	if _, ok := e.UI.Lookup(stateRowID("token") + ":value"); ok {
		t.Fatal("a secret has a box to type in")
	}
	if w, ok := e.UI.Lookup(stateRowID("handle") + ":note"); !ok || w.Text != "cannot be encoded as JSON" {
		t.Fatalf("the note row shows %+v", w)
	}
	if _, ok := e.UI.Lookup(stateRowID("handle") + ":value"); ok {
		t.Fatal("a value that cannot be shown has a box to type in")
	}
}

func TestStateWaitsForTheAppAndConnectsAgain(t *testing.T) {
	app := twoProperties()
	e, _ := stateEditor(t, app)
	stateTickUntil(t, e, "listed", func() bool { return len(e.state.rows) == 2 })
	app.mu.Lock()
	app.down = errors.New("connection refused")
	app.mu.Unlock()
	stateTickUntil(t, e, "noticed", func() bool { return e.state.problem != "" })
	if !strings.Contains(e.stateHeadline(), "may be old") || len(e.state.rows) != 2 {
		t.Fatalf("headline %q with %d rows", e.stateHeadline(), len(e.state.rows))
	}
	app.mu.Lock()
	app.down = nil
	app.mu.Unlock()
	stateTickUntil(t, e, "recovered", func() bool { return e.state.problem == "" && e.stateHeadline() == "" })
	if app.connects < 2 {
		t.Fatalf("connected %d times: a failed session must be replaced", app.connects)
	}
}

// pauseApp makes the editor see a debug session stopped at a breakpoint.
func pauseApp(e *Editor, paused bool) {
	d := e.debug.ready()
	if d.session == nil {
		d.session = &debugSession{}
	}
	d.paused = paused
}

func TestStateIsNotAskedWhileStoppedAndEditsWaitForTheRun(t *testing.T) {
	app := twoProperties()
	app.refuse["count"] = "count may not be changed now"
	e, _ := stateEditor(t, app)
	stateTickUntil(t, e, "listed", func() bool { return len(e.state.rows) == 2 && stateInputText2(e, "count") == "3" })

	pauseApp(e, true)
	e.Tick()
	time.Sleep(20 * time.Millisecond)
	e.Tick()
	if !strings.Contains(e.stateHeadline(), "from before it stopped") {
		t.Fatalf("headline %q", e.stateHeadline())
	}
	before := len(app.called())
	for range 5 {
		e.state.last = time.Time{}
		e.Tick()
		time.Sleep(2 * time.Millisecond)
	}
	if got := len(app.called()); got != before {
		t.Fatalf("the app was asked %d times while stopped", got-before)
	}

	stateEnter(t, e, "name.value", `"Grace"`)
	stateEnter(t, e, "count", `9`)
	stateEnter(t, e, "name.value", `"Hopper"`)
	e.Tick()
	if len(app.called()) != before {
		t.Fatal("an edit reached the stopped app")
	}
	if got := stateInputText(t, e, "name.value"); got != `"Hopper"` {
		t.Fatalf("a waiting edit shows %q", got)
	}
	if got := stateMessage(e, "count"); !strings.HasPrefix(got, "Pending") {
		t.Fatalf("a waiting edit says %q", got)
	}

	// Running again sends them, in the order they were entered, and says what was refused.
	pauseApp(e, false)
	stateTickUntil(t, e, "sent them", func() bool { return strings.Contains(stateMessage(e, "count"), "may not be changed") })
	sets := slices.DeleteFunc(app.called(), func(c string) bool { return !strings.HasPrefix(c, "set ") })
	if want := []string{`set name.value "Grace"`, `set count 9`, `set name.value "Hopper"`}; !slices.Equal(sets, want) {
		t.Fatalf("sent %q, want %q", sets, want)
	}
	if len(e.state.pending) != 0 {
		t.Fatalf("still pending: %+v", e.state.pending)
	}
	if !strings.Contains(consoleText(e), "State: the app refused count: count may not be changed now") {
		t.Fatalf("the refusal is not in the Console:\n%s", consoleText(e))
	}
	stateTickUntil(t, e, "showed the new value", func() bool { return stateInputText2(e, "name.value") == `"Hopper"` })
	if strings.HasPrefix(stateMessage(e, "name.value"), "Pending") {
		t.Fatal("the pending mark stayed after the edit was sent")
	}
}

func TestRestartFreshStopsTheRunAndRunsAgain(t *testing.T) {
	e := consoleEditor(t)
	runs, stops := 0, 0
	e.OnRun = func() { runs++ }
	e.OnStop = func() { stops++ }
	if e.RestartFresh(); stops != 0 {
		t.Fatal("restarted with nothing running")
	}
	job := running(e, RunJob, "task: [run] ./bin/x-dev")
	if item := e.widgets["editor:restart-app"]; item.Hidden || item.Disabled {
		t.Fatalf("Restart fresh is %+v while the app runs", item)
	}
	e.RestartFresh()
	if stops != 1 || !e.console.stopping {
		t.Fatalf("stops %d, stopping %v", stops, e.console.stopping)
	}
	if runs != 0 {
		t.Fatal("ran again before the old run ended")
	}
	job.end(e, nil)
	if runs != 1 {
		t.Fatalf("ran %d times after the old run ended", runs)
	}
	if !strings.Contains(consoleText(e), "Restarting the app with its state cleared") {
		t.Fatalf("the Console does not say: %s", consoleText(e))
	}
}

func TestRestartFreshIsOfferedOnlyWhileTheAppRuns(t *testing.T) {
	e := consoleEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if w := e.widgets["editor:restart-app"]; !w.Hidden {
		t.Fatal("Restart fresh shows with nothing running")
	}
	running(e, BuildJob, "task: build")
	e.Tick()
	if w := e.widgets["editor:restart-app"]; !w.Hidden {
		t.Fatal("Restart fresh shows during a build")
	}
}

func TestRestartFreshKeepsDebugging(t *testing.T) {
	e, _, _, _ := debugFixture(t)
	e.debug.click()
	if !e.Debugging() {
		t.Fatal("no debug session")
	}
	debugs := 0
	start := e.OnDebug
	e.OnDebug = func() (string, error) { debugs++; return start() }
	job := e.console.job.(*heldJob)
	e.OnStop = func() { job.failed = errors.New("stopped") }
	e.RestartFresh()
	debugTickUntil(t, e, "debugged again", func() bool { return debugs == 1 })
}

// TestSavingGoWhileStoppedLetsTheAppRun is the rebuild that wails3 dev does on a saved
// Go file: the app has to run for its state to be handed over.
func TestSavingGoWhileStoppedLetsTheAppRun(t *testing.T) {
	e, debugger, connections, file := debugFixture(t)
	gutterClick(e, 9)
	e.debug.setPanicBreak(true)
	e.debug.click()
	var events chan<- DebugEvent
	select {
	case events = <-connections:
	case <-time.After(5 * time.Second):
		t.Fatal("the session never connected")
	}
	debugTickUntil(t, e, "connected", func() bool { return e.debug.connected })
	events <- DebugEvent{Kind: DebugStopped, Thread: 1, Reason: "breakpoint"}
	debugTickUntil(t, e, "stopped", func() bool { return e.debug.paused && len(e.debug.frames) > 0 })

	e.widgets[codeSource].Text += "\n// changed\n"
	if !e.code.dirty() {
		t.Fatal("the edit did not make the code dirty")
	}
	e.saveAll()
	debugTickUntil(t, e, "let the app run", func() bool { return slices.Contains(debugger.called(), "continue 1") })
	calls := debugger.called()
	cleared, resumed := slices.Index(calls, "breakpoints notes.go "), slices.Index(calls, "continue 1")
	if cleared < 0 || resumed < cleared {
		t.Fatalf("calls %q: the breakpoints must come off before the app runs", calls)
	}
	if !slices.Contains(calls[cleared:], "panics false") {
		t.Fatalf("panic stops stayed on: %q", calls)
	}
	if e.debug.paused {
		t.Fatal("the editor still shows a stop")
	}
	if len(e.debug.breakpoints[file]) != 1 {
		t.Fatalf("the editor lost its breakpoints: %+v", e.debug.breakpoints)
	}
	if !strings.Contains(consoleText(e), "Let the app run so its state could be kept") {
		t.Fatalf("the Console does not say:\n%s", consoleText(e))
	}
	// The next Delve, which the rebuilt app starts, is given them again.
	if got := e.debug.session.breakpoints[file]; len(got) != 1 || got[0].Line != 9 {
		t.Fatalf("the session would give the next connection %+v", e.debug.session.breakpoints)
	}
	// Until then a change of breakpoints stays with the editor: the old app is handing over.
	gutterClick(e, 8)
	time.Sleep(50 * time.Millisecond)
	if slices.Contains(debugger.called(), "breakpoints notes.go 8,9") {
		t.Fatal("a breakpoint was given to the old app while it was handing over")
	}
	if got := e.debug.session.breakpoints[file]; len(got) != 2 {
		t.Fatalf("the session lost the new breakpoint: %+v", got)
	}
	events <- DebugEvent{Kind: DebugClosed}
	// The rebuilt app's Delve is given every breakpoint, the one added meanwhile too.
	debugTickUntil(t, e, "gave the next app its breakpoints", func() bool { return slices.Contains(debugger.called(), "breakpoints notes.go 8,9") })
	debugTickUntil(t, e, "took the next app", func() bool { return !e.debug.released && e.debug.connected })
}

func TestSavingGoWhileRunningLeavesTheDebuggerAlone(t *testing.T) {
	e, debugger, connections, _ := debugFixture(t)
	gutterClick(e, 9)
	e.debug.click()
	select {
	case <-connections:
	case <-time.After(5 * time.Second):
		t.Fatal("the session never connected")
	}
	debugTickUntil(t, e, "connected", func() bool { return e.debug.connected })
	e.widgets[codeSource].Text += "\n// changed\n"
	e.saveAll()
	time.Sleep(50 * time.Millisecond)
	if calls := debugger.called(); slices.ContainsFunc(calls, func(c string) bool { return strings.HasPrefix(c, "continue") }) {
		t.Fatalf("calls %q", calls)
	}
}
