package constructor

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Debugger is one connection to the Delve a debug run starts the application under.
// Its calls talk to another process, so they run off the UI goroutine.
type Debugger interface {
	// SetBreakpoints replaces a file's breakpoints, as the protocol does.
	SetBreakpoints(file string, breakpoints []Breakpoint) ([]BreakpointResult, error)
	SetPanicBreak(on bool) error
	// Start lets the application run, once its breakpoints are set.
	Start() error
	Continue(thread int) error
	Next(thread int) error
	StepIn(thread int) error
	StepOut(thread int) error
	Pause(thread int) error
	Threads() ([]DebugThread, error)
	Stack(thread int) ([]DebugFrame, error)
	Scopes(frame int) ([]DebugScope, error)
	Variables(reference int) ([]DebugVariable, error)
	// MoreVariables pages through a long slice's or map's items, from start.
	MoreVariables(reference, start, count int) ([]DebugVariable, error)
	Evaluate(expression string, frame int) (DebugVariable, error)
	// Close ends the application and the debugger with the session.
	Close()
}

// DebugConnect reaches the debugger a debug run serves at address. Its events go to
// events until it closes, which it says with a DebugClosed.
type DebugConnect func(ctx context.Context, address string, events chan<- DebugEvent) (Debugger, error)

// Breakpoint is where the application stops, by its line in a file. A condition makes
// it stop only when that is true, a hit condition (such as "> 5") only after so many
// passes, and a log message makes it write the message and go on.
type Breakpoint struct {
	Line         int
	Condition    string
	HitCondition string
	LogMessage   string
	Disabled     bool
}

// BreakpointResult is whether the debugger could place a breakpoint, and where.
type BreakpointResult struct {
	Line     int
	Verified bool
	Message  string
}

type DebugThread struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// DebugFrame is a call on a goroutine's stack. Subtle frames are the runtime's.
type DebugFrame struct {
	ID     int
	Name   string
	File   string
	Line   int
	Subtle bool
}

type DebugScope struct {
	Name      string
	Reference int
}

// DebugVariable is a value; one with a Reference has members to show.
type DebugVariable struct {
	Name, Value, Type string
	Reference         int
	// Indexed and Named count its members: a slice's or map's items, and the rest,
	// such as a map's len(). The debugger sends the first items only.
	Indexed, Named int
}

type DebugEventKind int

const (
	DebugStopped DebugEventKind = iota + 1
	DebugContinued
	DebugOutput
	DebugExited
	DebugTerminated
	// DebugClosed is the connection gone: the application ended, or is being rebuilt.
	DebugClosed
)

type DebugEvent struct {
	Kind     DebugEventKind
	Thread   int
	Reason   string
	Text     string
	Category string
	File     string
	Line     int
	ExitCode int
	Err      error
}

// debugState is the debugger as the editor sees it. Everything here is the UI
// goroutine's; the session's goroutines hand it work through posts.
type debugState struct {
	// e is the editor this debugs for, which the panel's methods reach through it.
	e *Editor
	// breakpoints are by file, as Delve names files: the path the build compiled.
	breakpoints map[string][]*Breakpoint
	results     map[string]map[int]BreakpointResult
	panics      bool // stop at a panic nothing recovers
	watches     []string

	session     *debugSession
	debugger    Debugger
	connected   bool
	paused      bool
	released    bool // the app was let run for a rebuild, with its breakpoints off Delve until the next connection
	thread      int
	reason      string
	threads     []DebugThread
	frames      []DebugFrame
	frame       int // the shown frame's index in frames
	scopes      []DebugScope
	values      map[int][]DebugVariable // members by reference
	expanded    map[string]bool         // variable rows open, by path
	watched     map[string]watchValue
	problem     string // the last thing the debugger refused
	selected    string // the breakpoint whose settings show, as file:line
	stopFile    string
	stopLine    int
	posts       chan func(*Editor)
	installed   chan error
	install     bool // Delve is being installed
	missing     bool // Debug found no Delve, and offers to install it
	dirty       bool
	couldStart  bool // Debug could be pressed, when the panel was last shown
	showRuntime bool // the runtime's own goroutines are listed

	tab                        string // the panel's view, or "" for what applies
	frameTree, varTree, goTree *fluidui.TreeView
	nodeRefs                   map[string]int           // a variable row's members, by row
	nodeValues                 map[string]DebugVariable // a variable row's value, by row
	pages                      map[string]variablePage  // the "more" rows of long collections
	hover                      hoverState               // the value under the pointer in the editor
	focusCondition             bool                     // the chosen breakpoint's condition takes the keyboard when shown
	places                     map[int]goroutinePlace   // where each goroutine is
	placesLoading              bool
}

type watchValue struct {
	value DebugVariable
	err   string
}

// debugSession follows one debug run: it connects to Delve, again after every rebuild
// starts a new one, until the run ends.
type debugSession struct {
	address string
	cancel  context.CancelFunc
	posts   chan func(*Editor)
	// The breakpoints as last given, for each new connection to start from.
	mu          sync.Mutex
	breakpoints map[string][]Breakpoint
	panics      bool
}

// debugRetry is how often a session looks for Delve, which a rebuild starts again.
const debugRetry = 200 * time.Millisecond

func (d *debugState) ready() *debugState {
	if d.posts == nil {
		d.posts = make(chan func(*Editor), 64)
		d.breakpoints = map[string][]*Breakpoint{}
		d.results = map[string]map[int]BreakpointResult{}
		d.values = map[int][]DebugVariable{}
		d.expanded = map[string]bool{}
		d.watched = map[string]watchValue{}
		d.places = map[int]goroutinePlace{}
	}
	return d
}

// post hands work to the UI goroutine, from any goroutine.
func (d *debugState) post(work func(*Editor)) {
	d.posts <- work
}

// Debugging reports whether a debug run is going.
func (e *Editor) Debugging() bool { return e.debug.session != nil }

// DebugPaused reports whether the application is stopped in the debugger.
func (e *Editor) DebugPaused() bool { return e.debug.session != nil && e.debug.paused }

// click is the toolbar's Debug: Run with the debugger.
func (d *debugState) click() {
	e := d.e
	if e.OnDebug == nil || e.DebugConnect == nil {
		return
	}
	if !e.console.ended.IsZero() && time.Since(e.console.ended) < runGuard {
		return
	}
	e.startJob(e.debug.startRun)
}

// startRun starts the app under the debugger and follows it.
func (d *debugState) startRun() {
	e := d.e
	address, err := e.OnDebug()
	if err != nil {
		e.debug.debugProblem(err)
		return
	}
	if address == "" {
		return
	}
	e.debug.startSession(address)
}

// debugProblem says what stopped a debug run from starting, with the install offer
// when it was Delve missing.
func (d *debugState) debugProblem(err error) {
	e := d.e
	d = d.ready()
	d.missing = e.InstallDebugger != nil && strings.Contains(err.Error(), "not installed")
	if d.missing {
		e.ConsoleOffer("Debug needs Delve, the Go debugger", "Install Delve", e.debug.installDelve)
	}
	e.Status = err.Error()
	d.dirty = true
	e.debug.showPanel()
}

func (d *debugState) installDelve() {
	e := d.e
	d = d.ready()
	if d.install || e.InstallDebugger == nil {
		return
	}
	d.install, d.installed = true, make(chan error, 1)
	e.Status = "Running go install for Delve"
	e.ConsolePrint("$ go install github.com/go-delve/delve/cmd/dlv@latest")
	done := d.installed
	go func() { done <- e.InstallDebugger() }()
}

// startSession follows the debug run the host has started, whose Delve serves
// debuggers at address.
func (d *debugState) startSession(address string) {
	e := d.e
	d = d.ready()
	if d.session != nil {
		d.session.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &debugSession{address: address, cancel: cancel, posts: d.posts, breakpoints: d.breakpointsGiven(), panics: d.panics}
	d.session, d.connected, d.paused, d.released, d.problem, d.missing = s, false, false, false, "", false
	d.clearStop()
	d.dirty = true
	e.debug.showPanel()
	go s.follow(ctx, e.DebugConnect)
}

// follow connects to each Delve the run starts and gives it the breakpoints, until
// the run ends.
func (s *debugSession) follow(ctx context.Context, connect DebugConnect) {
	for ctx.Err() == nil {
		events := make(chan DebugEvent, 64)
		debugger, err := connect(ctx, s.address, events)
		if err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(debugRetry):
				continue
			}
		}
		s.mu.Lock()
		breakpoints, panics := s.breakpoints, s.panics
		s.mu.Unlock()
		results := map[string][]BreakpointResult{}
		for file, list := range breakpoints {
			if found, err := debugger.SetBreakpoints(file, list); err == nil {
				results[file] = found
			}
		}
		_ = debugger.SetPanicBreak(panics)
		s.posts <- func(e *Editor) { e.debug.debugConnected(s, debugger, breakpoints, results) }
		if err := debugger.Start(); err != nil {
			debugger.Close()
			continue
		}
		closed := false
		for !closed {
			select {
			case <-ctx.Done():
				debugger.Close()
				return
			case event := <-events:
				closed = event.Kind == DebugClosed
				if event.Kind == DebugTerminated {
					// The application has ended: Delve goes too, so the run sees it end.
					debugger.Close()
				}
				s.posts <- func(e *Editor) { e.debug.event(s, debugger, event) }
			}
		}
	}
}

// give records a file's breakpoints for the next connection.
func (s *debugSession) give(file string, breakpoints []Breakpoint, panics bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if file != "" {
		if len(breakpoints) == 0 {
			delete(s.breakpoints, file)
		} else {
			s.breakpoints[file] = breakpoints
		}
	}
	s.panics = panics
}

// breakpointsGiven is what Delve is told: those that are on.
func (d *debugState) breakpointsGiven() map[string][]Breakpoint {
	given := map[string][]Breakpoint{}
	for file := range d.breakpoints {
		if list := d.given(file); len(list) > 0 {
			given[file] = list
		}
	}
	return given
}

func (d *debugState) given(file string) []Breakpoint {
	var list []Breakpoint
	for _, b := range d.breakpoints[file] {
		if !b.Disabled {
			list = append(list, *b)
		}
	}
	return list
}

// endSession stops following the run, which has ended.
func (d *debugState) endSession() {
	e := d.e
	if d.session == nil {
		return
	}
	d.session.cancel()
	d.session, d.debugger, d.connected, d.paused, d.released = nil, nil, false, false, false
	d.clearStop()
	d.dirty = true
	e.debug.syncCodeMarks()
	e.syncStagePanels()
}

func (d *debugState) clearStop() {
	d.hover = hoverState{}
	d.threads, d.frames, d.scopes, d.frame, d.thread, d.reason = nil, nil, nil, 0, 0, ""
	d.stopFile, d.stopLine = "", 0
	clear(d.values)
	clear(d.places)
	clear(d.expanded)
}

func (d *debugState) debugConnected(s *debugSession, debugger Debugger, given map[string][]Breakpoint, results map[string][]BreakpointResult) {
	e := d.e
	if d.session != s {
		go debugger.Close()
		return
	}
	d.debugger, d.connected, d.released = debugger, true, false
	for file, found := range results {
		d.noteResults(file, given[file], found)
	}
	d.dirty = true
	e.debug.syncCodeMarks()
}

func (d *debugState) noteResults(file string, given []Breakpoint, found []BreakpointResult) {
	results := map[int]BreakpointResult{}
	for i, result := range found {
		if i < len(given) {
			results[given[i].Line] = result
		}
	}
	d.results[file] = results
}

func (d *debugState) event(s *debugSession, debugger Debugger, event DebugEvent) {
	e := d.e
	if d.session != s {
		return
	}
	d.dirty = true
	switch event.Kind {
	case DebugStopped:
		d.paused, d.thread, d.reason = true, event.Thread, cmp.Or(event.Text, event.Reason)
		e.Status = "Paused: " + d.stopReason()
		d.loadStop(debugger, event.Thread)
	case DebugContinued:
		d.paused = false
		d.clearStop()
		e.debug.syncCodeMarks()
	case DebugOutput:
		// Delve's own words are for its terminal; a logpoint's are the program's.
		if event.Category != "console" {
			text := strings.TrimRight(event.Text, "\n")
			if event.File != "" && event.Line > 0 {
				text = fmt.Sprintf("%s  (%s:%d)", text, filepath.Base(event.File), event.Line)
			}
			e.ConsolePrint(text)
		}
	case DebugExited, DebugTerminated:
		d.paused = false
		d.clearStop()
		e.debug.syncCodeMarks()
	case DebugClosed:
		d.debugger, d.connected, d.paused, d.released = nil, false, false, false
		d.clearStop()
		e.debug.syncCodeMarks()
	}
}

// stopReason says why the application stopped, as a person would.
func (d *debugState) stopReason() string {
	switch d.reason {
	case "breakpoint", "function breakpoint":
		return "at a breakpoint"
	case "step":
		return "after a step"
	case "pause":
		return "where it was"
	case "exception", "panic":
		return "at a panic"
	case "":
		return "stopped"
	}
	return d.reason
}

// loadStop asks for where the application stopped: its goroutines, the stopped one's
// stack and the top frame's variables.
func (d *debugState) loadStop(debugger Debugger, thread int) {
	go func() {
		threads, _ := debugger.Threads()
		frames, err := debugger.Stack(thread)
		d.post(func(e *Editor) {
			if e.debug.debugger != debugger || !e.debug.paused || e.debug.thread != thread {
				return
			}
			e.debug.threads, e.debug.frames = threads, frames
			if e.Workspace.Showing(goroutinesPanelID) {
				defer e.debug.loadGoroutinePlaces()
			}
			if err != nil {
				e.debug.problem = err.Error()
			}
			e.debug.dirty = true
			e.debug.selectFrame(e.debug.firstOwnFrame(), true)
		})
	}()
}

// firstOwnFrame is the first frame in the project's code: a stop in the runtime, at a
// panic or a pause, is shown where the project called it.
func (d *debugState) firstOwnFrame() int {
	e := d.e
	frames := e.debug.frames
	if len(frames) == 0 || e.debug.reason == "breakpoint" || e.debug.reason == "step" {
		return 0
	}
	project, err := ProjectDirectory(e.Path)
	if err != nil {
		return 0
	}
	for i, frame := range frames {
		if within(project, frame.File) {
			return i
		}
	}
	return 0
}

func within(folder, file string) bool {
	if file == "" {
		return false
	}
	rel, err := filepath.Rel(canonicalPath(folder), canonicalPath(file))
	return err == nil && !strings.HasPrefix(rel, "..")
}

// canonicalPath is a file's path with its links followed, which is how two names for
// one file compare: /home is a link to /var/home on some systems, and Delve names files
// as the build saw them.
func canonicalPath(path string) string {
	if path == "" {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return filepath.Clean(path)
}

// selectFrame shows a frame: its line in the editor, and its variables.
func (d *debugState) selectFrame(index int, follow bool) {
	e := d.e
	if index < 0 || index >= len(d.frames) {
		e.debug.syncCodeMarks()
		return
	}
	d.frame = index
	frame := d.frames[index]
	d.stopFile, d.stopLine = frame.File, frame.Line
	d.scopes = nil
	clear(d.values)
	d.dirty = true
	if follow && frame.File != "" {
		e.debug.showLine(frame.File, frame.Line)
		if d.paused {
			e.Status = fmt.Sprintf("Paused: %s · %s:%d", d.stopReason(), filepath.Base(frame.File), frame.Line)
		}
	}
	e.debug.syncCodeMarks()
	debugger := d.debugger
	if debugger == nil {
		return
	}
	go func() {
		scopes, err := debugger.Scopes(frame.ID)
		values := map[int][]DebugVariable{}
		for _, scope := range scopes {
			if strings.EqualFold(scope.Name, "Locals") || strings.EqualFold(scope.Name, "Arguments") {
				values[scope.Reference], _ = debugger.Variables(scope.Reference)
			}
		}
		d.post(func(e *Editor) {
			if e.debug.debugger != debugger || e.debug.frame != index || !e.debug.paused {
				return
			}
			e.debug.scopes = scopes
			for reference, list := range values {
				e.debug.values[reference] = list
			}
			if err != nil {
				e.debug.problem = err.Error()
			}
			e.debug.dirty = true
		})
		e.debug.evaluateWatches(debugger, frame.ID, index)
	}()
}

// evaluateWatches works out each watch in a frame, off the UI goroutine.
func (d *debugState) evaluateWatches(debugger Debugger, frameID, index int) {
	done := make(chan []string, 1)
	d.post(func(e *Editor) { done <- slices.Clone(e.debug.watches) })
	watches := <-done
	results := map[string]watchValue{}
	for _, watch := range watches {
		value, err := debugger.Evaluate(watch, frameID)
		result := watchValue{value: value}
		if err != nil {
			result.err = err.Error()
		}
		results[watch] = result
	}
	d.post(func(e *Editor) {
		if e.debug.debugger != debugger || e.debug.frame != index {
			return
		}
		e.debug.watched = results
		e.debug.dirty = true
	})
}

// showLine brings a stop's line into the editor.
func (d *debugState) showLine(file string, line int) {
	e := d.e
	project, err := ProjectDirectory(e.Path)
	if err != nil || !within(project, file) {
		e.Status = fmt.Sprintf("Paused in %s:%d, outside the project", filepath.Base(file), line)
		return
	}
	target := e.projectPath(canonicalPathIn(project, file))
	if e.code.panel != nil && canonicalPath(e.code.panel.method.File) == canonicalPath(file) {
		e.goToLine(e.code.panel.method.File, line, "the debugger")
		return
	}
	if e.code.panel != nil && e.code.dirty() {
		e.Status = fmt.Sprintf("Paused at %s:%d: save or undo the editor's changes to go there", filepath.Base(file), line)
		return
	}
	e.moveToFile(target, line, "the debugger")
}

// canonicalPathIn is file under project's own spelling, so that the editor names it as
// it names the project's other files.
func canonicalPathIn(project, file string) string {
	rel, err := filepath.Rel(canonicalPath(project), canonicalPath(file))
	if err != nil {
		return file
	}
	return filepath.Join(project, rel)
}

// step runs one of the stepping commands on the stopped goroutine.
func (d *debugState) step(command string) {
	e := d.e
	debugger := d.debugger
	if debugger == nil {
		return
	}
	if command != "pause" && !d.paused {
		return
	}
	if command == "pause" && d.paused {
		return
	}
	thread := d.steppingThread()
	step := map[string]func(int) error{"continue": debugger.Continue, "next": debugger.Next, "stepIn": debugger.StepIn, "stepOut": debugger.StepOut, "pause": debugger.Pause}[command]
	if command != "pause" {
		// It moves on now; the stop it comes to says where.
		d.paused = false
		d.clearStop()
		e.debug.syncCodeMarks()
	}
	d.dirty = true
	go func() {
		if err := step(thread); err != nil {
			d.post(func(e *Editor) {
				e.debug.problem = err.Error()
				e.debug.dirty = true
			})
		}
	}()
}

// steppingThread is the goroutine the stepping commands act on.
func (d *debugState) steppingThread() int {
	thread := d.thread
	if thread == 0 && len(d.threads) > 0 {
		thread = d.threads[0].ID
	}
	if thread == 0 {
		thread = 1
	}
	return thread
}

// letAppRun is for a save that makes wails3 dev rebuild while the app is stopped. The
// old app hands its state to the new one only when it can run, so this takes the
// breakpoints off Delve, which the editor keeps and gives to the next connection, and
// lets the app go.
func (d *debugState) letAppRun() {
	e := d.e
	debugger := d.debugger
	if debugger == nil || !d.paused {
		return
	}
	files := slices.Sorted(maps.Keys(d.breakpointsGiven()))
	panics, thread := d.panics, d.steppingThread()
	d.paused, d.released = false, true
	d.clearStop()
	d.dirty = true
	e.debug.syncCodeMarks()
	e.ConsolePrint("Let the app run so its state could be kept: its breakpoints are off until the rebuilt app starts")
	go func() {
		for _, file := range files {
			_, _ = debugger.SetBreakpoints(file, nil)
		}
		if panics {
			_ = debugger.SetPanicBreak(false)
		}
		if err := debugger.Continue(thread); err != nil {
			d.post(func(e *Editor) {
				e.debug.problem = err.Error()
				e.debug.dirty = true
			})
		}
	}()
}

// file is how Delve names the file the editor shows.
func (d *debugState) file() string {
	e := d.e
	if e.code.panel == nil {
		return ""
	}
	return canonicalPath(e.code.panel.method.File)
}

// toggleBreakpoint adds a breakpoint at a line of the editor's file, or takes it away.
func (d *debugState) toggleBreakpoint(line int) {
	e := d.e
	file := e.debug.file()
	if file == "" || line <= 0 || !strings.HasSuffix(file, ".go") {
		return
	}
	d = d.ready()
	// The first breakpoint brings the debugger's tabs, and Breakpoints, where its
	// settings are, forward.
	if !e.debug.wanted() {
		defer func() {
			if e.debug.wanted() && e.stage == stageCode {
				e.reportBuild(e.Workspace.Activate(breakpointsPanelID))
			}
		}()
	}
	list := d.breakpoints[file]
	if i := slices.IndexFunc(list, func(b *Breakpoint) bool { return b.Line == line }); i >= 0 {
		d.breakpoints[file] = slices.Delete(list, i, i+1)
		if d.selected == breakpointKey(file, line) {
			d.selected = ""
		}
		e.Status = fmt.Sprintf("Removed the breakpoint at %s:%d", filepath.Base(file), line)
	} else {
		d.breakpoints[file] = append(list, &Breakpoint{Line: line})
		slices.SortFunc(d.breakpoints[file], func(a, b *Breakpoint) int { return a.Line - b.Line })
		e.Status = fmt.Sprintf("Breakpoint at %s:%d", filepath.Base(file), line)
	}
	if len(d.breakpoints[file]) == 0 {
		delete(d.breakpoints, file)
	}
	e.debug.sendBreakpoints(file)
	e.syncStagePanels()
}

func breakpointKey(file string, line int) string { return fmt.Sprintf("%s:%d", file, line) }

// sendBreakpoints tells Delve a file's breakpoints, now if it is there, and the session
// for the next Delve a rebuild starts.
func (d *debugState) sendBreakpoints(file string) {
	e := d.e
	d = d.ready()
	d.dirty = true
	e.debug.syncCodeMarks()
	given := d.given(file)
	if d.session != nil {
		d.session.give(file, given, d.panics)
	}
	debugger := d.debugger
	if debugger == nil || d.released {
		return
	}
	go func() {
		found, err := debugger.SetBreakpoints(file, given)
		d.post(func(e *Editor) {
			if err != nil {
				e.debug.problem = err.Error()
			} else {
				e.debug.noteResults(file, given, found)
			}
			e.debug.dirty = true
			e.debug.syncCodeMarks()
		})
	}()
}

// setPanicBreak turns stopping at panics on or off.
func (d *debugState) setPanicBreak(on bool) {
	d = d.ready()
	d.panics = on
	if d.session != nil {
		d.session.give("", nil, on)
	}
	if debugger := d.debugger; debugger != nil && !d.released {
		go func() { _ = debugger.SetPanicBreak(on) }()
	}
	d.dirty = true
}

// tick applies what the session's goroutines have learned.
func (d *debugState) tick() bool {
	e := d.e
	d = d.ready()
	changed := false
	for {
		select {
		case work := <-d.posts:
			work(e)
			changed = true
			continue
		default:
		}
		break
	}
	changed = e.debug.tickHover(time.Now()) || changed
	if d.installed != nil {
		select {
		case err := <-d.installed:
			d.install, d.installed = false, nil
			if err != nil {
				e.Status = err.Error()
				e.ConsolePrint(err.Error())
			} else {
				d.missing = false
				e.Status = "Delve is installed: press Debug"
				e.ConsolePrint("Delve is installed")
				e.ConsoleOffer("", "", nil)
			}
			d.dirty, changed = true, true
		default:
		}
	}
	// The run ending ends the session; Stop and closing the app both come here.
	if d.session != nil && e.console.job == nil {
		e.debug.endSession()
		changed = true
	}
	// The goroutines are asked about when their tab is looked at.
	if d.paused && !d.placesLoading && len(d.places) < len(d.threads) && e.Workspace.Showing(goroutinesPanelID) {
		e.debug.loadGoroutinePlaces()
	}
	// Whether Debug can be pressed follows the runner and the Console's command.
	if can := e.OnDebug != nil && e.console.job == nil; can != d.couldStart {
		d.couldStart, d.dirty = can, true
	}
	if d.dirty {
		d.dirty = false
		e.debug.syncPanel()
		changed = true
	}
	return changed
}

// busy is whether Tick must keep looking for the session's news.
func (d *debugState) busy() bool { return d.session != nil || d.installed != nil }

// syncCodeMarks shows the editor's file's breakpoints and the line stopped at.
func (d *debugState) syncCodeMarks() {
	e := d.e
	source := e.widgets[codeSource]
	if source == nil || e.code.panel == nil {
		return
	}
	if e.code.panel.plain || e.code.panel.image != nil {
		source.LineMarks = nil // no breakpoints outside Go
		return
	}
	marks := map[int]fluidui.LineMark{}
	file := e.debug.file()
	for _, b := range d.breakpoints[file] {
		mark := fluidui.LineBreakpoint
		result, placed := d.results[file][b.Line]
		switch {
		case b.Disabled || (d.connected && placed && !result.Verified):
			mark = fluidui.LineBreakpointOff
		case b.LogMessage != "":
			mark = fluidui.LineLog
		case b.Condition != "" || b.HitCondition != "":
			mark = fluidui.LineCondition
		}
		if b.Disabled && b.LogMessage != "" {
			mark = fluidui.LineLog | fluidui.LineBreakpointOff
		}
		marks[b.Line] |= mark
	}
	if d.paused && d.stopLine > 0 && canonicalPath(d.stopFile) == file {
		marks[d.stopLine] |= fluidui.LineStopped
	}
	source.LineMarks = marks
}

// key is the debugger's keys, as in other editors: F5 to debug or continue,
// Shift+F5 to stop, F6 to pause, F9 for a breakpoint on the caret's line, F10 to step
// over, F11 to step into and Shift+F11 to step out.
func (d *debugState) key(key fluidui.Key, mods fluidui.Modifiers) bool {
	e := d.e
	if mods.Control || mods.Meta || mods.Alt {
		return false
	}
	switch {
	case key == fluidui.KeyF5 && mods.Shift:
		if d.session == nil {
			return false
		}
		e.StopJob()
	case key == fluidui.KeyF5:
		switch {
		case d.session == nil && e.console.job == nil:
			e.debug.click()
		case d.paused:
			e.debug.step("continue")
		default:
			return false
		}
	case key == fluidui.KeyF6 && !mods.Shift:
		if d.session == nil || d.paused {
			return false
		}
		e.debug.step("pause")
	case key == fluidui.KeyF9 && !mods.Shift:
		if e.code.panel == nil || e.stage != stageCode {
			return false
		}
		e.debug.toggleBreakpoint(e.caretLocation().Line)
	case key == fluidui.KeyF10 && !mods.Shift:
		if !d.paused {
			return false
		}
		e.debug.step("next")
	case key == fluidui.KeyF11:
		if !d.paused {
			return false
		}
		if mods.Shift {
			e.debug.step("stepOut")
		} else {
			e.debug.step("stepIn")
		}
	default:
		return false
	}
	return true
}

// pauseOnAction puts a breakpoint where an action's Go starts, so the application
// stops when an event runs it: "pause when this is clicked".
func (d *debugState) pauseOnAction(action string) {
	e := d.e
	if !e.goCode() {
		return
	}
	location, err := e.Code.Where(e.Path, action)
	if err != nil {
		e.Status = err.Error()
		return
	}
	file := canonicalPath(location.File)
	d = d.ready()
	if slices.ContainsFunc(d.breakpoints[file], func(b *Breakpoint) bool { return b.Line == location.Line }) {
		e.Status = fmt.Sprintf("%s already pauses the app, at %s:%d", e.shortName(action), filepath.Base(file), location.Line)
		return
	}
	d.breakpoints[file] = append(d.breakpoints[file], &Breakpoint{Line: location.Line})
	slices.SortFunc(d.breakpoints[file], func(a, b *Breakpoint) int { return a.Line - b.Line })
	e.debug.sendBreakpoints(file)
	e.Status = fmt.Sprintf("The app pauses when %s runs (%s:%d). Debug to try it.", e.shortName(action), filepath.Base(file), location.Line)
	if d.session == nil {
		e.debug.showPanel()
	}
}

// editBreakpoint is a secondary click on a line number: the line's breakpoint, made if
// it has none, chosen in Breakpoints with the keyboard in its condition, as GoLand's
// breakpoint dialog opens over its gutter.
func (d *debugState) editBreakpoint(line int) {
	e := d.e
	file := e.debug.file()
	if file == "" || line <= 0 || !strings.HasSuffix(file, ".go") {
		return
	}
	d = d.ready()
	if !slices.ContainsFunc(d.breakpoints[file], func(b *Breakpoint) bool { return b.Line == line }) {
		e.debug.toggleBreakpoint(line)
	}
	d.selected, d.focusCondition, d.dirty = breakpointKey(file, line), true, true
	e.syncStagePanels()
	e.reportBuild(e.Workspace.Activate(breakpointsPanelID))
	e.Status = fmt.Sprintf("Breakpoint at %s:%d: give it a condition, a hit count or a message to log", filepath.Base(file), line)
}
