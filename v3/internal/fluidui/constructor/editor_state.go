//go:build !production

package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The State panel shows the running app's named properties and lets their values be
// edited. It is a development tool like the Timeline: the registry it reads is in dev
// builds only, and editor_state_production.go takes this file's place in production.

const (
	stateBody = "state:body"
	stateList = "state:rows"

	statePoll  = 500 * time.Millisecond
	stateRowH  = 28.
	stateNoRun = "Run the app to see its state"
	stateNone  = "Properties bound to a control, or named with Named, show here"
)

func statePanels() []workspaces.Panel {
	return []workspaces.Panel{{ID: statePanel, Title: "State", Side: workspaces.Bottom, Beside: consolePanel}}
}

// stateEdit is a value waiting for the app to run again.
type stateEdit struct{ name, value string }

// stateNote is what a row says about its last edit.
type stateNote struct {
	text string
	bad  bool
}

// appState is the panel's state. Everything here is the UI goroutine's; calls to the
// app run in goroutines that hand their answers back through results.
type appState struct {
	results   chan func(*Editor)
	link      *stateLink // the app being followed, or nil when none runs
	rows      []AppProperty
	have      bool   // rows came from this run
	problem   string // why the last call failed
	last      time.Time
	polling   bool
	wasPaused bool
	drafts    map[string]string // what is typed and not yet entered, by property
	pending   []stateEdit       // entered while the app was stopped
	notes     map[string]stateNote
	inputs    map[string]string // a row's input, by widget, to its property
	dirty     bool
}

// stateLink keeps one session with the app open, and makes a new one after a call fails.
type stateLink struct {
	address string
	connect func(string) (AppState, error)
	mu      sync.Mutex
	client  AppState
}

func (l *stateLink) get() (AppState, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.client == nil {
		client, err := l.connect(l.address)
		if err != nil {
			return nil, err
		}
		l.client = client
	}
	return l.client, nil
}

// call runs f on the session. Anything but the app refusing a value ends the session,
// so the next call connects again: the app may have been rebuilt.
func (l *stateLink) call(f func(AppState) error) error {
	client, err := l.get()
	if err != nil {
		return err
	}
	err = f(client)
	var refusal StateRefusal
	if err != nil && !errors.As(err, &refusal) {
		l.mu.Lock()
		if l.client == client {
			l.client = nil
		}
		l.mu.Unlock()
		client.Close()
	}
	return err
}

func (l *stateLink) shut() {
	l.mu.Lock()
	client := l.client
	l.client = nil
	l.mu.Unlock()
	if client != nil {
		client.Close()
	}
}

func (e *Editor) stateReady() *appState {
	s := &e.state
	if s.results == nil {
		s.results = make(chan func(*Editor), 64)
		s.drafts, s.notes, s.inputs = map[string]string{}, map[string]stateNote{}, map[string]string{}
	}
	return s
}

func (e *Editor) mountState() error {
	host := e.Workspace.ContentID(statePanel)
	e.stateReady()
	if err := e.add(&fluidui.Widget{ID: stateBody, Parent: host, Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 200, H: 200}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: stateList, Parent: stateBody, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(200), Padding: fluidui.Edges{Left: 6, Right: 6, Top: 4, Bottom: 10}, Gap: 2}}); err != nil {
		return err
	}
	e.state.dirty = true
	return nil
}

func (e *Editor) layoutState() {
	b, ok := e.Workspace.ContentBounds(statePanel)
	if !ok || e.widgets[stateBody] == nil {
		return
	}
	place(e.widgets[stateBody], 0, 0, max(4, b.W), max(4, b.H))
	e.widgets[stateList].Flex.Width = fluidui.Px(max(100, b.W-10))
}

// stateAddress is where the running app's automation is, or "" with nothing running.
func (e *Editor) stateAddress() string {
	if !e.AppRunning() || e.AppAddress == nil || e.ConnectState == nil {
		return ""
	}
	return e.AppAddress()
}

// stateBusy is whether the panel wants the editor to wake for it.
func (e *Editor) stateBusy() bool {
	return e.state.link != nil && e.Workspace.Showing(statePanel)
}

// clearState forgets the app's state, as leaving the project does.
func (e *Editor) clearState() { e.followState("") }

// followState turns to the app at address, or to none.
func (e *Editor) followState(address string) {
	s := e.stateReady()
	if s.link != nil {
		go s.link.shut()
	}
	s.link, s.rows, s.have, s.problem, s.polling, s.wasPaused = nil, nil, false, "", false, false
	s.pending = nil
	clear(s.drafts)
	clear(s.notes)
	s.last = time.Time{}
	if address != "" {
		s.link = &stateLink{address: address, connect: e.ConnectState}
	}
	s.dirty = true
}

// pollState takes in what the calls have learned, and asks the app again when it is time.
func (e *Editor) pollState() bool {
	s := e.stateReady()
	changed := false
drain:
	for {
		select {
		case work := <-s.results:
			work(e)
			changed = true
		default:
			break drain
		}
	}
	address := e.stateAddress()
	if (s.link == nil && address != "") || (s.link != nil && s.link.address != address) {
		e.followState(address)
	}
	if s.link != nil {
		paused := e.DebugPaused()
		if paused != s.wasPaused {
			s.dirty = true
			if s.wasPaused {
				e.sendPending()
			}
			s.wasPaused = paused
		}
		// The app's window thread is stopped while the debugger holds it: a call would hang.
		if !paused && !s.polling && e.Workspace.Showing(statePanel) && time.Since(s.last) >= statePoll {
			e.askState()
		}
	}
	if s.dirty && e.Workspace.Showing(statePanel) && !e.stateTyping() {
		s.dirty = false
		e.showState()
		changed = true
	}
	return changed
}

// stateTyping is whether a value is being typed: a new list would take it away.
func (e *Editor) stateTyping() bool {
	name, ok := e.state.inputs[e.UI.Focused()]
	if !ok {
		return false
	}
	_, drafting := e.state.drafts[name]
	return drafting
}

func (e *Editor) askState() {
	s := &e.state
	link := s.link
	s.polling, s.last = true, time.Now()
	go func() {
		var rows []AppProperty
		err := link.call(func(c AppState) (err error) {
			rows, err = c.Properties()
			return err
		})
		s.results <- func(e *Editor) { e.stateAnswered(link, rows, err) }
	}()
}

func (e *Editor) stateAnswered(link *stateLink, rows []AppProperty, err error) {
	s := &e.state
	if s.link != link {
		return
	}
	s.polling = false
	if err != nil {
		if problem := err.Error(); problem != s.problem {
			s.problem, s.dirty = problem, true
		}
		return
	}
	if s.problem != "" || !s.have || !slices.Equal(rows, s.rows) {
		s.dirty = true
	}
	s.problem, s.have, s.rows = "", true, rows
	for name := range s.notes {
		if !slices.ContainsFunc(rows, func(p AppProperty) bool { return p.Name == name }) {
			delete(s.notes, name)
		}
	}
}

// enterState is a value entered for a property, as JSON. The app is asked at once, or
// when it runs again if the debugger has it stopped.
func (e *Editor) enterState(name, value string) {
	s := &e.state
	if s.link == nil {
		return
	}
	value = strings.TrimSpace(value)
	delete(s.drafts, name)
	s.dirty = true
	if !json.Valid([]byte(value)) {
		s.notes[name] = stateNote{"That is not valid JSON", true}
		return
	}
	if e.DebugPaused() {
		s.pending = append(s.pending, stateEdit{name, value})
		s.notes[name] = stateNote{"Pending: the app is stopped, and takes it when it runs", false}
		return
	}
	delete(s.notes, name)
	link := s.link
	go func() {
		var got AppProperty
		err := link.call(func(c AppState) (err error) {
			got, err = c.SetProperty(name, value)
			return err
		})
		s.results <- func(e *Editor) { e.stateSet(link, name, value, got, err, false) }
	}()
}

// stateSet takes in the app's answer to a value, from an edit now or one that waited.
func (e *Editor) stateSet(link *stateLink, name, value string, got AppProperty, err error, waited bool) {
	s := &e.state
	if s.link != link {
		return
	}
	s.dirty = true
	var refusal StateRefusal
	switch {
	case err == nil:
		i := slices.IndexFunc(s.rows, func(p AppProperty) bool { return p.Name == name })
		if i >= 0 {
			s.rows = slices.Clone(s.rows)
			s.rows[i] = got
		}
		s.notes[name] = stateNote{"Set", false}
	case errors.As(err, &refusal):
		s.notes[name] = stateNote{string(refusal), true}
		if waited {
			e.ConsolePrint(fmt.Sprintf("State: the app refused %s: %s", name, refusal))
		}
	case e.DebugPaused():
		// It stopped again before it could answer: the value waits for the next run.
		s.pending = append(s.pending, stateEdit{name, value})
		s.notes[name] = stateNote{"Pending: the app is stopped, and takes it when it runs", false}
	default:
		s.notes[name] = stateNote{"The app did not answer: " + err.Error(), true}
	}
}

// sendPending gives the app what was entered while it was stopped, in order.
func (e *Editor) sendPending() {
	s := &e.state
	edits, link := s.pending, s.link
	s.pending = nil
	if len(edits) == 0 {
		return
	}
	for _, edit := range edits {
		s.notes[edit.name] = stateNote{"Sending…", false}
	}
	go func() {
		for i, edit := range edits {
			var got AppProperty
			err := link.call(func(c AppState) (err error) {
				got, err = c.SetProperty(edit.name, edit.value)
				return err
			})
			var refusal StateRefusal
			if err != nil && !errors.As(err, &refusal) {
				// The app is not there to answer: this one and the rest stay in order.
				rest := edits[i:]
				s.results <- func(e *Editor) { e.stateUnsent(link, rest, err) }
				return
			}
			s.results <- func(e *Editor) { e.stateSet(link, edit.name, edit.value, got, err, true) }
		}
	}()
}

func (e *Editor) stateUnsent(link *stateLink, edits []stateEdit, err error) {
	s := &e.state
	if s.link != link {
		return
	}
	s.dirty = true
	for _, edit := range edits {
		if e.DebugPaused() {
			s.pending = append(s.pending, edit)
			s.notes[edit.name] = stateNote{"Pending: the app is stopped, and takes it when it runs", false}
			continue
		}
		s.notes[edit.name] = stateNote{"The app did not answer: " + err.Error(), true}
		e.ConsolePrint(fmt.Sprintf("State: %s was not given to the app: %v", edit.name, err))
	}
}

// stateHeadline says what the panel is showing, or why it has nothing.
func (e *Editor) stateHeadline() string {
	s := &e.state
	switch {
	case s.link == nil:
		return stateNoRun
	case e.DebugPaused() && s.have:
		return "The app is stopped. These values are from before it stopped"
	case e.DebugPaused():
		return "The app is stopped, so its state cannot be read"
	case s.problem != "" && s.have:
		return "The app is not answering, so these values may be old: " + s.problem
	case s.problem != "":
		return "Waiting for the app: " + s.problem
	case !s.have:
		return "Reading the app's state…"
	case len(s.rows) == 0:
		return stateNone
	}
	return ""
}

// stateShown is the text a row's value box starts with: what was entered and waits,
// what was typed and not entered, which stays until it is entered so that a click on
// Set finds it, or what the app has.
func (s *appState) stateShown(p AppProperty) string {
	for i := len(s.pending) - 1; i >= 0; i-- {
		if s.pending[i].name == p.Name {
			return s.pending[i].value
		}
	}
	if draft, ok := s.drafts[p.Name]; ok {
		return draft
	}
	return p.Value
}

// showState rebuilds the list from what is known.
func (e *Editor) showState() {
	s := &e.state
	clear(s.inputs)
	container := &fluidui.Widget{ID: stateList, Parent: stateBody, Kind: fluidui.FlexKind, Flex: e.widgets[stateList].Flex}
	list := []*fluidui.Widget{container}
	add := func(w *fluidui.Widget) {
		if w.Parent == "" {
			w.Parent = stateList
		}
		list = append(list, w)
	}
	stretch := func(height float64) *fluidui.FlexStyle {
		return &fluidui.FlexStyle{AlignSelf: fluidui.AlignStretch, Height: fluidui.Px(height), NoShrink: true}
	}
	if line := e.stateHeadline(); line != "" {
		add(&fluidui.Widget{ID: "state:headline", Kind: fluidui.TextKind, Text: line, Size: 12, Flex: &fluidui.FlexStyle{AlignSelf: fluidui.AlignStretch, Padding: fluidui.Edges{Left: 4, Top: 4, Bottom: 4}, NoShrink: true}})
	}
	for _, p := range s.rows {
		id := "state:p:" + strconv.Itoa(len(p.Name)) + ":" + sanitizeID(p.Name)
		note, hasNote := s.notes[p.Name]
		row := stretch(stateRowH)
		row.Direction, row.AlignItems, row.Gap = fluidui.Row, fluidui.AlignCenter, 6
		add(&fluidui.Widget{ID: id, Kind: fluidui.FlexKind, Flex: row})
		add(&fluidui.Widget{ID: id + ":name", Parent: id, Kind: fluidui.TextKind, Text: p.Name, Size: 12, Weight: 600, FontFamily: fluidui.MonospaceFont, Tooltip: p.Name, Flex: &fluidui.FlexStyle{Width: fluidui.Px(200), NoShrink: true, Padding: fluidui.Edges{Left: 4}}})
		add(&fluidui.Widget{ID: id + ":type", Parent: id, Kind: fluidui.TextKind, Text: p.Type, Size: 11, Tooltip: p.Type, Flex: &fluidui.FlexStyle{Width: fluidui.Px(110), NoShrink: true}})
		name := p.Name
		switch {
		case p.Secret:
			add(&fluidui.Widget{ID: id + ":secret", Parent: id, Kind: fluidui.TextKind, Text: "Secret: not shown, and not editable", Size: 12, Flex: &fluidui.FlexStyle{Grow: 1, Shrink: 1}})
		case p.Note != "" && p.Value == "":
			add(&fluidui.Widget{ID: id + ":note", Parent: id, Kind: fluidui.TextKind, Text: p.Note, Size: 12, Tooltip: p.Note, Flex: &fluidui.FlexStyle{Grow: 1, Shrink: 1}})
		default:
			text := s.stateShown(p)
			input := id + ":value"
			s.inputs[input] = name
			add(&fluidui.Widget{ID: input, Parent: id, Kind: fluidui.InputKind, Text: text, Size: 12, FontFamily: fluidui.MonospaceFont, Invalid: hasNote && note.bad, Tooltip: "A JSON value. Enter sets it", Flex: &fluidui.FlexStyle{Grow: 1, Shrink: 1, Height: fluidui.Px(stateRowH - 2)}, OnEvent: func(ev fluidui.Event) {
				switch ev.Type {
				case fluidui.Change:
					if text, ok := ev.Value.(string); ok {
						e.state.drafts[name] = text
					}
				case fluidui.Commit:
					if text, ok := ev.Value.(string); ok {
						e.enterState(name, text)
					}
				}
			}})
			add(&fluidui.Widget{ID: id + ":set", Parent: id, Kind: fluidui.ButtonKind, Text: "Set", Variant: fluidui.Outline, Tooltip: "Give the app this value", Flex: &fluidui.FlexStyle{Width: fluidui.Px(52), Height: fluidui.Px(stateRowH - 2), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
				if ev.Type != fluidui.Click {
					return
				}
				text := e.state.stateShown(p)
				if w, ok := e.UI.Lookup(input); ok {
					text = w.Text
				}
				e.enterState(name, text)
			}})
		}
		if hasNote {
			e.stateNoteRow(add, id, note)
		}
	}
	e.reportBuild(e.UI.Replace(stateList, list...))
	e.widgets[stateList] = list[0]
}

func (e *Editor) stateNoteRow(add func(*fluidui.Widget), id string, note stateNote) {
	const size = 11
	flex := &fluidui.FlexStyle{AlignSelf: fluidui.AlignStretch, Height: fluidui.Px(18), NoShrink: true, Margin: fluidui.Edges{Left: 4}}
	if !note.bad {
		add(&fluidui.Widget{ID: id + ":message", Kind: fluidui.TextKind, Text: note.text, Size: size, Flex: flex})
		return
	}
	// An error is in the theme's destructive colour, which the text widget cannot take.
	add(&fluidui.Widget{ID: id + ":message", Kind: fluidui.CustomKind, Text: note.text, Size: size, Flex: flex, Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Text(b, note.text, size, 500, r.Theme.Destructive, false)
	}})
}
