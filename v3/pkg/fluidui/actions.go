package fluidui

import (
	"errors"
	"fmt"
	"log"
	"time"
)

const (
	// actionLimit is how many actions can wait in one window. A stuck action cannot
	// be stopped, so without a limit every further click would wait for it too.
	actionLimit = 256
	// actionStallAfter is how long an action runs before anyone is told.
	actionStallAfter = 10 * time.Second
	// errorToasterID names the toaster that shows action errors by default.
	errorToasterID = "wails:action-errors"
	// errorToastLimit is how much of an error a toast shows.
	errorToastLimit = 240
)

var (
	// ErrActionStalled reports an action still running after several seconds. It
	// goes on running, and later actions wait for it, because Go cannot stop it and
	// running them alongside would break their order.
	ErrActionStalled = errors.New("still running")
	// ErrActionQueueFull reports an action that was refused, because too many were
	// already waiting.
	ErrActionQueueFull = errors.New("too many actions are waiting")
)

// Action is work a control starts, for UI.Enqueue. It is what Element.Do queues.
type Action struct {
	// Name is what errors and recordings call it. An action with no name is not
	// recorded, for work that is not the application's own action.
	Name string
	// Run does the work, off the UI thread. With nothing to do, the action only
	// marks a place in the queue, for Done.
	Run func() error
	// With does the work instead of Run, with its value read when the action is
	// queued. See With.
	With Snapshot
	// Done, if set, runs on the UI thread once Run has finished, after whatever Run
	// posted to the UI thread. It receives Run's error, or the reason it never ran.
	Done func(error)
}

// ActionError says that an action did not finish cleanly.
type ActionError struct {
	Action string
	Err    error
	// Panic is what the action panicked with, if it did.
	Panic any
}

func (e *ActionError) Error() string { return fmt.Sprintf("action %s: %v", e.Action, e.Err) }

func (e *ActionError) Unwrap() error { return e.Err }

// capturedAction is an action with its argument read, ready to run.
type capturedAction struct {
	run func() error
	// in is the argument; arg names the Ref it came from, in recordings.
	in     any
	arg    string
	secret bool
}

// queuedAction is an action waiting for the queue's goroutine. Nothing here reads
// through the UI: see sharedState.
type queuedAction struct {
	Action
	captured capturedAction
	cause    uint64
	source   string
	stall    time.Duration
	report   func(*ActionError)
}

// Snapshot is an action that takes its argument when it is queued, from With. It
// has two steps: the queue captures the value on the UI thread, and runs the action
// with that value on its own goroutine. It is not a function, so nothing can call it
// by accident, on any thread. Pass it to Element.DoWith, or to Action.With or
// view.Bindings.ActionWith.
type Snapshot struct {
	capture func() capturedAction
}

// With returns an action that calls f with r's value at the moment the action was
// queued, which is what the user was looking at, however long it waits behind
// others. Two quick clicks each save what they saw:
//
//	fluidui.Button("Save").DoWith(fluidui.With(title, save))
func With[T any](r Ref[T], f func(T) error) Snapshot {
	return Snapshot{capture: func() capturedAction {
		value := r.Get()
		captured := capturedAction{run: func() error { return f(value) }, in: value}
		if recording := recordingOf(r); recording != nil {
			captured.secret, captured.arg = recording.Secret(), recording.labelled()
		}
		return captured
	}}
}

// Filtered is s with each error its action returns passed through filter, on the
// action's own goroutine. What filter returns is the action's error, so nil says the
// error has been dealt with and nothing reports it. A view's form uses it to put a
// *FieldError on its field rather than in a toast.
func (s Snapshot) Filtered(filter func(error) error) Snapshot {
	if s.capture == nil || filter == nil {
		return s
	}
	return Snapshot{capture: func() capturedAction {
		captured := s.capture()
		if run := captured.run; run != nil {
			captured.run = func() error { return filter(run()) }
		}
		return captured
	}}
}

// captured reads the action's argument, if it has one, on the UI thread.
func (action Action) captured() capturedAction {
	if action.With.capture != nil {
		return action.With.capture()
	}
	return capturedAction{run: action.Run}
}

// Enqueue adds an action to this window's queue. Actions run one at a time, in the
// order they were queued, on a goroutine of their own, so a slow one never holds
// up the UI thread. It captures Action.With's value now, and never waits. Call it
// on the UI thread.
//
// A stuck action holds the queue: later actions wait behind it and the UI stays
// live. After several seconds that is reported as ErrActionStalled, once. When
// too many are waiting, a new action is refused with ErrActionQueueFull.
func (ui *UI) Enqueue(action Action) {
	ui.noteUsed()
	shared := ui.shared()
	item := queuedAction{Action: action, captured: action.captured(), cause: ui.trace.current(), source: ui.trace.sourceName(),
		stall: ui.actionStall, report: ui.actionReporter()}
	if item.stall == 0 {
		item.stall = actionStallAfter
	}
	shared.mu.Lock()
	if len(shared.pending) >= actionLimit {
		told := shared.refusing
		shared.refusing = true
		shared.mu.Unlock()
		if !told {
			item.report(&ActionError{Action: action.Name, Err: ErrActionQueueFull})
		}
		shared.finish(item, ErrActionQueueFull)
		return
	}
	shared.pending = append(shared.pending, item)
	start := !shared.working
	shared.working = true
	shared.mu.Unlock()
	if start {
		go shared.serve()
	}
}

// serve runs the queue dry, so an idle window holds no goroutine. An action that
// ended its goroutine with runtime.Goexit leaves the rest to a new one.
func (s *sharedState) serve() {
	drained := false
	defer func() {
		if !drained {
			go s.serve()
		}
	}()
	for {
		s.mu.Lock()
		if len(s.pending) == 0 {
			s.working, drained = false, true
			s.mu.Unlock()
			return
		}
		item := s.pending[0]
		s.pending[0] = queuedAction{}
		s.pending = s.pending[1:]
		s.refusing = false
		s.mu.Unlock()
		s.perform(item)
	}
}

func (s *sharedState) waiting() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.pending)
}

// perform runs one action, and says how it ended whatever way it ended.
func (s *sharedState) perform(item queuedAction) {
	if item.captured.run == nil {
		s.finish(item, nil)
		return
	}
	stalled := time.AfterFunc(item.stall, func() {
		item.report(&ActionError{Action: item.Name, Err: fmt.Errorf("%w; %d later actions are waiting", ErrActionStalled, s.waiting())})
	})
	var failure *ActionError
	var err error
	returned := false
	defer func() {
		stalled.Stop()
		if !returned {
			failure = &ActionError{Action: item.Name, Panic: recover()}
			if failure.Panic != nil {
				failure.Err = fmt.Errorf("panicked: %v", failure.Panic)
			} else {
				failure.Err = errors.New("it ended its goroutine")
			}
			err = failure
		}
		if failure != nil {
			item.report(failure)
		}
		s.finish(item, err)
	}()
	err = runRecorded(item, item.captured.run)
	returned = true
	if err != nil {
		failure = &ActionError{Action: item.Name, Err: err}
	}
}

// finish hands the outcome to the UI thread. What the action posted is ahead of it
// in the queue, so Done sees it.
func (s *sharedState) finish(item queuedAction, err error) {
	if item.Done != nil {
		s.post(func() { item.Done(err) })
	}
}

// ReportError tells the user about err as a failed action named name would be told:
// OnActionError hears it, and if that does not say it has dealt with it, a toast
// shows it. It is for work that is not an action, such as a goroutine of your own,
// and is safe to call from any goroutine. A nil err does nothing. It returns false,
// and logs err, when the window has closed and nobody can be told.
func (ui *UI) ReportError(name string, err error) bool {
	if err == nil {
		return true
	}
	failure := &ActionError{Action: name, Err: err}
	// The reporter reads the UI, so it is made on the UI thread, and it runs the
	// application's handler off it, as it does for an action.
	if !ui.shared().post(func() { go ui.actionReporter()(failure) }) {
		log.Printf("ui: %v", failure)
		return false
	}
	return true
}

// actionReporter returns what reports a failure from any goroutine. It is built on
// the UI thread because reading OnActionError later would read through the UI.
func (ui *UI) actionReporter() func(*ActionError) {
	handler, shared := ui.OnActionError, ui.shared()
	return func(failure *ActionError) {
		if handler != nil && heard(handler, failure) {
			return
		}
		if !shared.post(func() { ui.showActionError(failure) }) {
			log.Printf("ui: %v", failure)
		}
	}
}

// heard calls the application's handler. One that panics has not dealt with it.
func heard(handler func(*ActionError) bool, failure *ActionError) (handled bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			handled = false
			log.Printf("ui: OnActionError panicked: %v", recovered)
		}
	}()
	return handler(failure)
}

// showActionError is the default: an error stays where the user can see it, rather
// than only where a developer might. It runs on the UI thread.
func (ui *UI) showActionError(failure *ActionError) {
	if ui.errorToaster == nil || ui.byID[errorToasterID] == nil {
		toaster, err := ui.AddToaster(ToasterOptions{ID: errorToasterID, Position: ToastBottomRight})
		if err != nil {
			log.Printf("ui: %v: %v", failure, err)
			return
		}
		ui.errorToaster = toaster
	}
	if _, err := ui.errorToaster.Add(ActionToast(failure)); err != nil {
		log.Printf("ui: %v: %v", failure, err)
	}
}

// ActionToast is how a failed action appears to the user. A host with a toaster of
// its own can show the same thing.
func ActionToast(failure *ActionError) ToastOptions {
	toast := ToastOptions{Title: "That did not work", Variant: Destructive, Duration: 8 * time.Second}
	if errors.Is(failure, ErrActionStalled) {
		toast.Title, toast.Variant = "Still working", Default
	}
	// Formatting survives an Error method that panics.
	text := []rune(fmt.Sprintf("%v", failure.Err))
	if len(text) > errorToastLimit {
		text = append(text[:errorToastLimit], '…')
	}
	toast.Description = string(text)
	return toast
}

// doEntry is an action connected to a control.
type doEntry struct {
	view   *UI
	action Action
	event  EventType
	forget func()
}

func (d *doEntry) handle(event Event) {
	if event.Type == d.event {
		d.view.Enqueue(d.action)
	}
}

func (d *doEntry) reshow(string) {}

func (d *doEntry) isAction() bool { return true }
func (d *doEntry) isSecret() bool { return false }

func (d *doEntry) close() {
	d.forget()
	d.view.dropBound(d, []string{d.action.Name})
}

// actionEvent is the event that means "go" on a kind of control.
func actionEvent(e Element) (EventType, bool) {
	switch e.Widget.Kind {
	case ButtonKind, BreadcrumbKind, PaginationKind, ItemKind:
		return Click, true
	case InputKind, TextareaKind, SliderKind, CommandKind:
		return Commit, true
	case CheckboxKind, SwitchKind, ToggleKind, SelectKind, TabsKind, DatePickerKind, TimePickerKind, CalendarKind, ComboboxKind, CarouselKind, InputOTPKind:
		return Change, true
	}
	switch elementGroupKind(e) {
	case "":
		return "", false
	case BreadcrumbKind:
		return Click, true
	}
	return Change, true
}

// Do runs action through the window's queue when the control is used: a button's
// click, Enter in a text field, a slider let go, and a change on anything else that
// holds a value. A bound value is written first, so an action sees it. Further Do
// and DoWith calls add further actions, in order.
//
// The action reads what it needs when it runs, which may be after the user has
// moved on. Use DoWith to give it the value on screen when the control was used.
// Errors are shown to the user: see UI.OnActionError.
func (e Element) Do(action func() error) Element { return e.connectAction(Action{Run: action}) }

// DoWith is Do for an action from With, which is given the value when the control
// was used.
func (e Element) DoWith(action Snapshot) Element { return e.connectAction(Action{With: action}) }

// connectAction records an action for when the element is registered. A compound
// element is checked once it is built, because its shell's error would not last.
func (e Element) connectAction(action Action) Element {
	if build := e.build; build != nil {
		e.build = func(shell Element) Element { return build(shell).connectAction(action) }
		return e
	}
	if e.Widget == nil {
		return e
	}
	event, ok := actionEvent(e)
	switch {
	case action.Run == nil && action.With.capture == nil:
		e.err = errors.Join(e.err, errors.New("Do needs an action"))
	case !ok:
		e.err = errors.Join(e.err, fmt.Errorf("a %s has no event to act on", e.Widget.Kind))
	default:
		e.Widget.pendingBinds = append(e.Widget.pendingBinds, func(view *UI, id string) error {
			action.Name = id
			entry := &doEntry{view: view, action: action, event: event}
			var err error
			if entry.forget, err = view.OnRemove(id, func() { entry.close() }); err != nil {
				return err
			}
			view.trace.attached()
			view.addBound(entry, []string{id})
			return nil
		})
	}
	return e
}
