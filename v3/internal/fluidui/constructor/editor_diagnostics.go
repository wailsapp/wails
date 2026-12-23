package constructor

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Diagnostic is a problem the language server finds in the code as the editor holds
// it, saved or not.
type Diagnostic struct {
	File    string // an absolute path
	Line    int    // from 1, in the whole file
	Message string
	Warning bool
}

// CodeDiagnoser is what GoCode can do when its language server checks code as it is
// typed. The Problems panel shows what it finds beside the compile errors of a run or
// a save.
type CodeDiagnoser interface {
	// SyncText gives the server a whole file's text, off the UI goroutine.
	SyncText(view, file, text string) error
	// DropText lets the server read the file from the disk again, off the UI
	// goroutine.
	DropText(view, file string) error
	// Diagnostics is everything the server found for view's project. stamp changes
	// whenever that does, and an unchanged since returns changed false and no copy,
	// so it is cheap enough for every tick.
	Diagnostics(view string, since uint64) (stamp uint64, found []Diagnostic, changed bool)
}

// diagnoseWait is the pause in typing before the server is given the text, and
// diagnoseFollow how long after that the editor keeps looking for what it finds,
// which comes when the server has checked it.
const (
	diagnoseWait   = 300 * time.Millisecond
	diagnoseFollow = 10 * time.Second
)

// diagnosticState is what the server has been given and what it found.
type diagnosticState struct {
	view    string            // the view the rest is about
	sent    map[string]string // file → the text given for it, as a key
	waiting string            // the text that goes once typing pauses, as a key
	due     time.Time
	sentAt  time.Time // when text was last given, for following what the server says
	stamp   uint64
	found   []Diagnostic
	errors  chan error
	failed  string // the last error said, which is said once
}

func (e *Editor) diagnoser() CodeDiagnoser {
	if !e.goCode() {
		return nil
	}
	d, _ := e.Code.(CodeDiagnoser)
	return d
}

// tickDiagnostics gives the server what the editor shows once typing pauses, hands
// back what it no longer shows, and takes what the server found. It says whether the
// problems changed.
func (cs *codeState) tickDiagnostics() bool {
	e := cs.e
	state := &cs.diagnostics
	d := e.diagnoser()
	if d == nil || state.view != e.Path {
		changed := len(state.found) > 0
		if d != nil || state.view != "" {
			cs.dropAllText()
		}
		*state = diagnosticState{view: e.Path, errors: state.errors}
		if d == nil {
			state.view = ""
			return changed
		}
	}
	if state.sent == nil {
		state.sent = map[string]string{}
	}
	if state.errors == nil {
		state.errors = make(chan error, 4)
	}
	cs.giveText(d)
	cs.dropClosedText(d)
	select {
	case err := <-state.errors:
		// gopls missing is completion's to offer; anything else is said once.
		if !errors.Is(err, ErrNoCompletion) && err.Error() != state.failed {
			state.failed = err.Error()
			e.Status = "Checking code: " + err.Error()
		}
	default:
	}
	stamp, found, changed := d.Diagnostics(e.Path, state.stamp)
	if !changed {
		return false
	}
	state.stamp, state.found = stamp, found
	return true
}

// diagnosticsWait is how long until the editor must look again: when typing has
// paused long enough to give the server the text, or while what it finds may still be
// coming. Negative is never.
func (cs *codeState) diagnosticsWait(now time.Time) time.Duration {
	state := &cs.diagnostics
	switch {
	case state.waiting != "":
		return max(state.due.Sub(now), time.Millisecond)
	case !state.sentAt.IsZero() && now.Sub(state.sentAt) < diagnoseFollow:
		return consolePoll
	}
	return -1
}

// giveText sends the panel's text once it has stopped changing for a moment. A method
// on its own is not a file, so it goes back into its file first, as for completion.
func (cs *codeState) giveText(d CodeDiagnoser) {
	e := cs.e
	state := &cs.diagnostics
	panel, source := cs.panel, e.widgets[codeSource]
	if panel == nil || source == nil || panel.plain || panel.image != nil || !strings.HasSuffix(panel.method.File, ".go") {
		state.waiting = ""
		return
	}
	method := ""
	if !panel.file {
		method = panel.method.Source
	}
	file, shown := panel.method.File, source.Text
	key := method + "\x00" + shown
	if state.sent[file] == key {
		state.waiting = ""
		return
	}
	now := time.Now()
	if state.waiting != key {
		state.waiting, state.due = key, now.Add(diagnoseWait)
		return
	}
	if now.Before(state.due) {
		return
	}
	state.sent[file], state.waiting, state.sentAt = key, "", now
	view, read, errs := e.Path, e.Code, state.errors
	go func() {
		whole, err := completionSource(read, view, file, method, shown)
		if err == nil {
			err = d.SyncText(view, file, whole)
		}
		if err != nil {
			select {
			case errs <- err:
			default:
			}
		}
	}()
}

// dropClosedText hands back the files of tabs that have closed, so that text which
// was never saved stops being checked.
func (cs *codeState) dropClosedText(d CodeDiagnoser) {
	e := cs.e
	state := &cs.diagnostics
	if len(state.sent) == 0 {
		return
	}
	open := map[string]bool{}
	if cs.panel != nil {
		open[cs.panel.method.File] = true
	}
	for _, tab := range cs.tabs {
		open[tab.panel.method.File] = true
	}
	view := e.Path
	for file := range state.sent {
		if !open[file] {
			delete(state.sent, file)
			go func() { _ = d.DropText(view, file) }()
		}
	}
}

// dropAllText hands back everything given for the view the editor has left.
func (cs *codeState) dropAllText() {
	e := cs.e
	state := &cs.diagnostics
	d, _ := e.Code.(CodeDiagnoser)
	if d == nil || state.view == "" {
		return
	}
	view := state.view
	for file := range state.sent {
		go func() { _ = d.DropText(view, file) }()
	}
}

// problems are the compile errors of the last run or save, then what the language
// server finds that they do not already say, in the project's own files.
func (e *Editor) problems() []compileIssue {
	issues := e.console.issues
	found := e.code.diagnostics.found
	if len(found) == 0 {
		return issues
	}
	directory, err := ProjectDirectory(e.Path)
	if err != nil {
		return issues
	}
	said := map[string]bool{}
	for _, issue := range issues {
		said[problemKey(directory, issue.file, issue.line)] = true
	}
	all := append([]compileIssue(nil), issues...)
	for _, d := range found {
		relative, err := filepath.Rel(directory, d.File)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			continue
		}
		if said[problemKey(directory, relative, d.Line)] || len(all) >= maxIssues {
			continue
		}
		message := d.Message
		if d.Warning {
			message = "warning: " + message
		}
		all = append(all, compileIssue{file: filepath.ToSlash(relative), line: d.Line, message: message})
	}
	return all
}

// problemKey names a line of a file the same way whether the path came relative or
// whole.
func problemKey(directory, file string, line int) string {
	if !filepath.IsAbs(file) {
		file = filepath.Join(directory, filepath.FromSlash(file))
	}
	return filepath.Clean(file) + ":" + strconv.Itoa(line)
}
