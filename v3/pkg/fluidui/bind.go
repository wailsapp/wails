package fluidui

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
)

// Target says how a Ref reaches one property of a control. BindValue and the other
// Bind methods cover what the toolkit's own controls do; use it with Bind for a
// control of your own, or to change one part of what those do.
type Target[T any] struct {
	// Name is the property: value, checked, text, label, enabled, visible, open,
	// items, options (a menu's SelectOptions) or src (an image's source), or any
	// name of your own, which then needs Apply. The toolkit supplies what is left
	// out of the rest. A float64 "value" is what BindNumber binds.
	Name string
	// Node is what recordings call the control. Empty uses the widget's ID.
	Node string
	// Apply shows a value on the control. It runs on the UI thread. What it changes
	// raises no events the application hears, and if it replaces the control under
	// the same ID, the binding follows the replacement.
	Apply func(view *UI, control *Widget, value T) error
	// Show turns a value into what the control displays: a share of a maximum, or a
	// stand-in for an empty value. The Ref and any recording keep the value itself.
	Show func(T) T
	// After runs on the UI thread each time a value has been shown.
	After func(view *UI, control *Widget)
	// Read returns the value an event writes back, if it writes one. Returning
	// false declines the event and must not change any control: the layout may be
	// kept for the scroll that raised it.
	Read func(view *UI, control *Widget, event Event) (T, bool)
	// OneWay stops the control writing back, even where it can.
	OneWay bool
	// Later waits for the next Flush to show the first value, which is what an
	// overlay needs: it lays itself out as it opens, using the window's size.
	Later bool
	// Parts names other widgets whose events belong to this binding. A widget's
	// parts are named id::part, and need no entry.
	Parts []string
}

// EventName is how a recording describes an event. See UI.NameEvents.
type EventName struct {
	// Node is the control the event belongs to.
	Node string
	// Value is what the event reports, if it differs from Event.Reported.
	Value any
	// Secret keeps the value out of the recording.
	Secret bool
}

// NameEvents says how this UI appears in development recordings: source is the
// file it came from, and name describes an event, returning false for one that
// should not be recorded. Without it an event is recorded under its widget's ID.
// Production builds record nothing.
func (ui *UI) NameEvents(source string, name func(Event) (EventName, bool)) {
	ui.trace.nameEvents(source, name)
}

// Reported returns the value an event carries, in the plain form a binding or a
// recording uses: a string, bool or float64. Dates are YYYY-MM-DD, several are
// comma-separated, as a multiple selection is. It reports false for an event that
// carries no such value.
func (e Event) Reported() (any, bool) {
	switch value := e.Value.(type) {
	case CommandSelection:
		return value.ID, e.Type == Commit
	case ComboboxSelection:
		return value.Value, e.Type == Change
	case CarouselState:
		return float64(value.Index), e.Type == Change
	case TimeOfDay:
		return value.String(), e.Type == Change
	case SidebarState:
		return value.Active, e.Type == Change
	case TagInputState:
		return strings.Join(value.Tags, ","), e.Type == Change
	}
	if e.Type != Change {
		return nil, false
	}
	switch value := e.Value.(type) {
	case string, bool, float64:
		return value, true
	case []string:
		return strings.Join(value, ","), true
	case CalendarSelection:
		return formatDates(value), true
	}
	return nil, false
}

// boundEntry listens to the events of a control.
type boundEntry interface {
	handle(Event)
	reshow(name string)
	isAction() bool
	isSecret() bool
	close()
}

// binding carries one Ref to and from one control.
type binding[T any] struct {
	view   *UI
	id     string
	ref    Ref[T]
	target Target[T]
	owners []string
	cancel func()
	// forget stops observing the control's removal.
	forget func()
	closed atomic.Bool
	// shared is how a watcher reaches the UI thread from another goroutine.
	shared *sharedState
	// queued means a refresh is on its way, so another adds nothing: the refresh
	// reads the latest value. A busy goroutine cannot flood the UI thread.
	queued atomic.Bool
	// heard counts changes to the Ref that did not come from this control, as they
	// happen, and shown is how many of those the control has shown, on the UI thread.
	// They differ while a refresh is on its way, and while a focused field holds on to
	// what the user is typing. An edit made from that text would be older than the Ref.
	heard atomic.Uint64
	shown uint64
	// writing means this control is writing to the Ref, so what the Ref reports back
	// is its own doing, however a Mapped Ref has changed it.
	writing atomic.Bool
}

// Bind connects a registered widget to r, and shows r's value on it. It is what the
// Element methods do when their element is registered. Call it on the UI thread.
//
// Changes to r reach the control on the UI thread, from any goroutine. Changes
// the user makes reach r, where the target can write back. The binding ends when
// the widget is removed or replaced, when the UI closes, or by calling unbind.
func Bind[T any](view *UI, id string, r Ref[T], target Target[T]) (unbind func(), err error) {
	if view == nil || r == nil {
		return nil, errors.New("binding needs a UI and a Ref")
	}
	control := view.byID[id]
	if control == nil {
		return nil, fmt.Errorf("unknown widget %q", id)
	}
	builtIn := target.Apply == nil
	if field := valueField(control, target.Name); field != nil && builtIn && view.byID[field.ID] == field {
		id, control = field.ID, field
	}
	if err := target.complete(); err != nil {
		return nil, fmt.Errorf("widget %q: %w", id, err)
	}
	if needs := target.capability(); builtIn && !bindable(needs, control) && !bindableGroup(needs, view.groupKind(id)) {
		return nil, fmt.Errorf("widget %q: a %s cannot bind %s", id, kindName(control), needs)
	}
	b := &binding[T]{view: view, id: id, ref: r, target: target, owners: append(slices.Clone(target.Parts), id), shared: view.shared()}
	if b.forget, err = view.OnRemove(id, b.removed); err != nil {
		return nil, err
	}
	if recording := recordingOf(r); recording != nil {
		// Secret first: a named property is kept across a rebuild, and a password never is.
		if control.Password {
			recording.MarkSecret()
		}
		recording.label(b.node() + "." + target.Name)
	}
	noteShown(r, view)
	view.trace.attached()
	view.addBound(b, b.owners)
	b.cancel = watchChanges(r, b.changed)
	if target.Later {
		b.shared.post(func() { b.refresh(0) })
	} else {
		b.refresh(0)
	}
	return b.close, nil
}

// changed runs on whichever goroutine set the Ref. A recorded change always gets
// its own refresh, which is what records it reaching the control.
func (b *binding[T]) changed(_ T, change uint64) {
	if !b.writing.Load() {
		b.heard.Add(1)
	}
	if b.closed.Load() || change == 0 && b.queued.Swap(true) {
		return
	}
	b.shared.post(func() {
		if change == 0 {
			b.queued.Store(false)
		}
		b.refresh(change)
	})
}

func (b *binding[T]) node() string {
	if b.target.Node != "" {
		return b.target.Node
	}
	return b.id
}

// refresh shows the Ref's current value, on the UI thread. It reads the value
// rather than taking it from the change, because two goroutines' Sets can reach
// their watchers in either order, and the control must end up showing the last.
func (b *binding[T]) refresh(change uint64) {
	if b.closed.Load() {
		return
	}
	heard := b.heard.Load()
	b.show(b.ref.Get())
	control := b.view.byID[b.id]
	held := control != nil && b.target.Name == "value" && isTextEntry(control) && b.view.Focused() == control.ID
	if !held {
		b.shown = heard
	}
	if change != 0 && control != nil {
		b.view.trace.applied(b.recordedName(), b.node(), b.target.Name, change, held)
	}
}

// reshow shows the Ref's value again if this is the named target.
func (b *binding[T]) reshow(name string) {
	if b.target.Name == name {
		b.show(b.ref.Get())
	}
}

// behind reports whether the Ref has changed since a text field last showed it.
func (b *binding[T]) behind() bool {
	return b.target.Name == "value" && b.heard.Load() != b.shown
}

// land shows the Ref's value on a field that was holding on to older text.
func (b *binding[T]) land() {
	view := b.view
	heard := b.heard.Load()
	view.landing = true
	defer func() { view.landing = false }()
	b.show(b.ref.Get())
	b.shown = heard
}

func (b *binding[T]) recordedName() string {
	if recording := recordingOf(b.ref); recording != nil {
		return recording.labelled()
	}
	return ""
}

func (b *binding[T]) show(value T) {
	view := b.view
	control := view.byID[b.id]
	if control == nil {
		return
	}
	view.quiet++
	defer func() { view.quiet-- }()
	if err := b.target.Apply(view, control, value); err != nil {
		view.failed(b.node()+"."+b.target.Name, err)
		return
	}
	if b.target.After != nil {
		if control = view.byID[b.id]; control != nil {
			b.target.After(view, control)
		}
	}
}

func (b *binding[T]) handle(event Event) {
	control := b.view.byID[b.id]
	if control == nil {
		return
	}
	// The user owns a focused field, so the latest value lands when it blurs.
	if event.Type == Blur && event.ID == b.id && b.target.Name == "value" && isTextEntry(control) {
		heard := b.heard.Load()
		b.show(b.ref.Get())
		b.shown = heard
		return
	}
	if b.target.OneWay || b.target.Read == nil {
		return
	}
	if value, ok := b.target.Read(b.view, control, event); ok {
		b.view.scrollHeard = true
		b.writing.Store(true)
		defer b.writing.Store(false)
		setFrom(b.ref, value, b.view.trace.current())
	}
}

// heldText is a binding that can leave a focused text field behind its Ref.
type heldText interface {
	behind() bool
	land()
}

// textBehind reports whether a field's text is older than the value bound to it.
func (ui *UI) textBehind(w *Widget) bool {
	if w.Kind != InputKind && w.Kind != TextareaKind {
		return false
	}
	for _, entry := range ui.bound[w.ID] {
		if held, ok := entry.(heldText); ok && held.behind() {
			return true
		}
	}
	return false
}

// settleText brings a field up to its bound value before an edit. A focused field
// keeps what the user is typing, but what they do next starts from the value, because
// a change made from older text would write that text over it. The application may
// have set the value on another goroutine a moment ago, with the refresh still on its
// way: the binding hears a change as it happens, so this needs no Flush.
func (ui *UI) settleText(w *Widget) {
	if !ui.textBehind(w) {
		return
	}
	for _, entry := range slices.Clone(ui.bound[w.ID]) {
		if held, ok := entry.(heldText); ok && held.behind() {
			held.land()
		}
	}
}

func (b *binding[T]) isAction() bool { return false }

func (b *binding[T]) isSecret() bool {
	recording := recordingOf(b.ref)
	return recording != nil && recording.Secret()
}

// removed ends the binding with its control, unless applying its own value is what
// replaced it, as compiling a list again from its items does.
func (b *binding[T]) removed() {
	if view := b.view; view.quiet > 0 && view.byID[b.id] != nil {
		if forget, err := view.OnRemove(b.id, b.removed); err == nil {
			b.forget = forget
			return
		}
	}
	b.close()
}

func (b *binding[T]) close() {
	if b.closed.Swap(true) {
		return
	}
	b.forget()
	if b.cancel != nil {
		b.cancel()
	}
	b.view.dropBound(b, b.owners)
}

func (ui *UI) addBound(entry boundEntry, owners []string) {
	if ui.bound == nil {
		ui.bound = map[string][]boundEntry{}
	}
	for _, owner := range owners {
		ui.bound[owner] = append(ui.bound[owner], entry)
	}
}

func (ui *UI) dropBound(entry boundEntry, owners []string) {
	for _, owner := range owners {
		entries := slices.DeleteFunc(ui.bound[owner], func(held boundEntry) bool { return held == entry })
		if len(entries) == 0 {
			delete(ui.bound, owner)
		} else {
			ui.bound[owner] = entries
		}
	}
}

func (ui *UI) closeBound() {
	var entries []boundEntry
	for _, held := range ui.bound {
		entries = append(entries, held...)
	}
	for _, entry := range entries {
		entry.close()
	}
}

// boundTo walks from a widget through the widgets whose parts it is, and returns
// each entry listening to them once. Parts are named id::part, however deep.
func (ui *UI) boundTo(id string) (owner string, entries []boundEntry) {
	if len(ui.bound) == 0 {
		return "", nil
	}
	for {
		for _, entry := range ui.bound[id] {
			if owner == "" {
				owner = id
			}
			if !slices.Contains(entries, entry) {
				entries = append(entries, entry)
			}
		}
		cut := strings.LastIndex(id, "::")
		if cut < 0 {
			return owner, entries
		}
		id = id[:cut]
	}
}

// deliver hands an event to everything listening, in the order the application
// can rely on: the control's own callback, bindings, actions, then UI.OnEvent, so a
// handler sees a bound value already written. current, when given, stops delivery
// if the control's callback has made the event stale. While a binding writes to a
// control, its events are not the user's, and only the control's callback hears.
func (ui *UI) deliver(w *Widget, event Event, current func() bool) {
	internal := w != nil && w.component != nil && sameHandler(w.OnEvent, w.component.ownEvent)
	if ui.OnEvent != nil && !ui.ownEvents || w != nil && w.OnEvent != nil && !internal {
		ui.scrollHeard = true
	}
	if ui.quiet > 0 || ui.staging {
		if w != nil && w.OnEvent != nil {
			w.OnEvent(event)
		}
		return
	}
	defer ui.trace.end(ui.trace.begin(ui, event))
	if w != nil && w.OnEvent != nil {
		w.OnEvent(event)
	}
	if current != nil && !current() {
		return
	}
	if _, entries := ui.boundTo(event.ID); len(entries) > 0 {
		for _, entry := range entries {
			if !entry.isAction() {
				entry.handle(event)
			}
		}
		for _, entry := range entries {
			if entry.isAction() {
				entry.handle(event)
			}
		}
	}
	if ui.OnEvent != nil {
		ui.OnEvent(event)
	}
}

func sameHandler(a, b func(Event)) bool {
	return a != nil && b != nil && reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}

// Dispatch delivers an event as if its control had raised it, to the control's
// callback, its bindings and actions, and UI.OnEvent. Call it on the UI thread.
func (ui *UI) Dispatch(event Event) { ui.deliver(ui.byID[event.ID], event, nil) }

// Quietly runs fn so that what it does to controls is not the user's doing: the
// events it raises reach only their controls' own callbacks, so no binding writes
// back and UI.OnEvent does not hear. Call it on the UI thread.
func (ui *UI) Quietly(fn func()) {
	ui.quiet++
	defer func() { ui.quiet-- }()
	fn()
}

// failed reports what went wrong applying a value, as a failed action is.
func (ui *UI) failed(name string, err error) {
	ui.raise(ui.actionReporter(), &ActionError{Action: name, Err: err})
}

// raise reports a failure found on the UI thread. The application's handler runs
// off it, so it may take a lock that the caller of whatever failed is holding, or
// wait for the UI thread. With no handler the toast is queued at once.
func (ui *UI) raise(report func(*ActionError), failure *ActionError) {
	if ui.OnActionError == nil {
		report(failure)
		return
	}
	go report(failure)
}

// startBinds connects what an element asked for, now it is registered.
func (ui *UI) startBinds(w *Widget) error {
	pending := w.pendingBinds
	w.pendingBinds = nil
	var failure error
	for _, start := range pending {
		failure = errors.Join(failure, start(ui, w.ID))
	}
	return failure
}

// startBindsOf is startBinds for a widget added on its own, once Add has returned.
func (ui *UI) startBindsOf(w *Widget) {
	if ui.byID[w.ID] != w {
		return // Add refused it, and has said why
	}
	if err := ui.startBinds(w); err != nil {
		ui.failed(w.ID, err)
	}
}

// valueFielder is a stateful widget whose value is the text of a field inside
// it, as a PromptInput's is. Binding its value binds that field, which keeps
// what a focused field is typing as any text field does.
type valueFielder interface{ valueField() *Widget }

func valueField(w *Widget, name string) *Widget {
	if fielder, ok := controllerOf(w).(valueFielder); ok && name == "value" {
		return fielder.valueField()
	}
	return nil
}

// bindElement records a binding for when the element is registered.
func bindElement[T any](e Element, r Ref[T], target Target[T]) Element {
	if build := e.build; build != nil {
		e.build = func(shell Element) Element { return bindElement(build(shell), r, target) }
		return e
	}
	if e.Widget == nil {
		return e
	}
	needs := target.capability()
	holder := e.Widget
	if field := valueField(e.Widget, target.Name); field != nil && target.Apply == nil {
		holder = field
	}
	switch {
	case r == nil:
		e.err = errors.Join(e.err, fmt.Errorf("Bind %s needs a Ref", needs))
	case !bindable(needs, holder) && !bindableGroup(needs, elementGroupKind(e)):
		e.err = errors.Join(e.err, fmt.Errorf("a %s cannot bind %s", kindName(e.Widget), needs))
	default:
		holder.pendingBinds = append(holder.pendingBinds, func(view *UI, id string) error {
			_, err := Bind(view, id, r, target)
			return err
		})
	}
	return e
}

// BindValue connects the element's value to r, both ways: the text of an input or
// textarea, or the choice of a select, radio group, toggle group, tabs, combobox,
// command, input OTP, pagination, breadcrumb, tree view or sidebar. A date picker or
// calendar holds YYYY-MM-DD and a time picker HH:MM:SS. An accordion holds its open
// sections. Several dates, toggles or sections are comma-separated. A focused text
// field keeps what the user is typing, and takes the latest value when it loses focus
// or at the next edit, which then starts from that value. So a change the user makes
// is never built from text older than r. A PromptInput binds its field's text. A
// dropdown or context menu shows no selection: it writes each pick to r, and
// setting r shows nothing. For a colour picker, see ColorPicker.BindValue.
func (e Element) BindValue(r Ref[string]) Element {
	return bindElement(e, r, Target[string]{Name: "value"})
}

// BindChecked connects a checkbox, switch or toggle to r, both ways.
func (e Element) BindChecked(r Ref[bool]) Element {
	return bindElement(e, r, Target[bool]{Name: "checked"})
}

// BindNumber connects a slider or carousel to r, both ways, or a progress bar to
// r from 0 to 1, one way. A slider keeps the value within its range.
func (e Element) BindNumber(r Ref[float64]) Element {
	return bindElement(e, r, Target[float64]{Name: "value"})
}

// BindText shows r as the element's text, one way. It suits anything with fixed
// text: text, typography, labels, badges, buttons, alerts, toggles, dropdown
// triggers, keyboard keys, a text area's text, and the text of a text view or
// markdown view.
func (e Element) BindText(r Ref[string]) Element {
	return bindElement(e, r, Target[string]{Name: "text"})
}

// BindTitle shows r as the title of a dialog, alert dialog, sheet, popover or hover
// card, one way, so "Remove gaming-pc?" can follow a Property. It updates the title
// while the overlay is open too.
func (e Element) BindTitle(r Ref[string]) Element {
	return bindElement(e, r, Target[string]{Name: "title"})
}

// BindDescription shows r as the description under the title of a dialog, alert
// dialog, sheet, popover or hover card, one way.
func (e Element) BindDescription(r Ref[string]) Element {
	return bindElement(e, r, Target[string]{Name: "description"})
}

// BindError shows r as the field's own error message, one way, as Forms.SetFieldMessage
// would. It suits a control of a form: empty clears it.
func (e Element) BindError(r Ref[string]) Element {
	return bindElement(e, r, Target[string]{Name: "error"})
}

// BindItems shows r as the entries of a select, dropdown, context menu, combobox or
// command, one way. A select whose choice has gone takes the first entry. A tag input
// edits its entries, so that way round it goes both ways.
func (e Element) BindItems(r Ref[[]string]) Element {
	return bindElement(e, r, Target[[]string]{Name: "items"})
}

// BindOptions shows r as the entries of a select, dropdown menu or context menu, one
// way, as Options would: each keeps its icons, kind, group and check, which BindItems
// cannot give. A select whose choice has gone takes the first entry it can choose.
// An open menu closes first.
func (e Element) BindOptions(r Ref[[]SelectOption]) Element {
	return bindElement(e, r, Target[[]SelectOption]{Name: "options"})
}

// BindEnabled enables or disables the element from r, one way. Tabs and accordions
// disable their headers, leaving what the panels hold to the application.
func (e Element) BindEnabled(r Ref[bool]) Element {
	return bindElement(e, r, Target[bool]{Name: "enabled"})
}

// BindVisible shows or hides the element from r, one way. An overlay opens or closes.
func (e Element) BindVisible(r Ref[bool]) Element {
	return bindElement(e, r, Target[bool]{Name: "visible"})
}

// BindOpen opens or closes a dialog, sheet, drawer, alert dialog, popover, hover card
// or collapsible from r, both ways. An accordion has several sections: true opens the
// first unless one is open, false closes them all, and r is true while any is open.
// To say which, use BindValue.
func (e Element) BindOpen(r Ref[bool]) Element {
	return bindElement(e, r, Target[bool]{Name: "open"})
}
