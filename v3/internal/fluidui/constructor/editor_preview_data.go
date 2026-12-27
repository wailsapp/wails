package constructor

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Preview runs a view's data. Its data-sources hold their records in memory, starting
// from the samples the canvas shows, and its forms, buttons and row buttons write
// them through the data files' checks and rules, the engine a built application runs
// them with. A refusal shows by its field, and what a rule tells the person shows as a
// toast. Nothing reaches a file: leaving Preview throws the records away, and while it
// runs, Undo and Redo step through what was done in it. What only Go does, such as an
// action of a hand-written model, is said to run in the built app.

// previewSession is the data of one Preview of one view.
type previewSession struct {
	view    string
	memory  *datalogic.Memory
	objects map[string]*dataobject.Object
	// sources are the view's data-sources, by name, and current the record each
	// one's form edits, by field ID: a draft with no key until it is saved.
	sources map[string]datalogic.ViewSource
	current map[string]map[string]any
	// starting are the sources whose current record is the one Preview started on,
	// which fills only the controls that hold nothing yet: one that remembers what it
	// held keeps it.
	starting map[string]bool
	// shown are the sources whose current record changed since the canvas last
	// showed it, so their controls take it in place of what was typed.
	shown map[string]bool
	// rowButtons are what each row button control of the canvas is, by widget ID.
	rowButtons map[string]previewRowButton
	// rows are which row each table and list row of the canvas is, by widget ID, which
	// a row pressed chooses the record of: see editor_preview_details.go.
	rows map[string]previewRow
	// root is the view shown, whose tables and lists choose.
	root *viewdoc.Node
	// done and undone are the changes Undo and Redo step through.
	done, undone []previewChange
	log          []PreviewEntry
	// problem says why the view's data cannot run, and Preview then shows samples.
	problem string
	// The data files' schedules, run on Preview's clock: see editor_preview_schedules.go.
	schedules previewSchedules
	// at is the time Preview's clock stands at, which an agent sets to try the view on
	// another day; while it is zero, the clock is the data logic's, datalogic.Now. See
	// editor_preview_clock.
	at time.Time
	// area is where the window shown is, which its dialogs and sheets lay out over:
	// see editor_preview_overlays.go.
	area fluidui.Rect
}

// now is Preview's clock: the time its writes, rules, computed values and a
// data-source's where read as now.
func (s *previewSession) now() time.Time {
	if !s.at.IsZero() {
		return s.at
	}
	return datalogic.Now()
}

type previewRowButton struct {
	rows   string
	row    map[string]string
	button viewdoc.RowButton
}

type previewChange struct {
	before, after datalogic.Snapshot
	current       map[string]map[string]any
	said          string
}

// PreviewEntry is one thing done in Preview, which editor_preview_log reports.
type PreviewEntry struct {
	// Said is what was done, as Undo names it: "Saved Task Write the report".
	Said    string   `json:"said"`
	Rules   []string `json:"rules,omitempty"`
	Set     []string `json:"set,omitempty"`
	Notices []string `json:"notices,omitempty"`
	Logs    []string `json:"logs,omitempty"`
	Created []string `json:"created,omitempty"`
	// Refused says why a write did not land, which nothing then changed.
	Refused string `json:"refused,omitempty"`
	// Problems are records the rules could not create, and Note what only the
	// built app does, such as a Go action.
	Problems []string `json:"problems,omitempty"`
	Note     string   `json:"note,omitempty"`
}

// previewData is the data of the Preview showing, made when Preview starts on a view,
// or nil when Preview is off or the file is not a view with data files. Leaving
// Preview drops it, so the next one starts from the samples again.
func (e *Editor) previewData(window *viewdoc.Window) *previewSession {
	if !e.Preview || !viewdoc.IsViewFile(e.Path) || window == nil {
		e.previewRun = nil
		return nil
	}
	if e.previewRun != nil && e.previewRun.view == e.Path {
		return e.previewRun
	}
	e.previewRun = newPreviewSession(e.Path, window.Root)
	if e.previewRun != nil && e.previewRun.problem != "" {
		e.Status = "Preview shows the samples: " + e.previewRun.problem
	}
	return e.previewRun
}

func newPreviewSession(view string, root *viewdoc.Node) *previewSession {
	folder := filepath.Join(filepath.Dir(view), dataobject.Folder)
	files, _ := filepath.Glob(filepath.Join(folder, "*"+dataobject.Extension))
	if len(files) == 0 {
		return nil
	}
	s := &previewSession{view: view, objects: map[string]*dataobject.Object{}, current: map[string]map[string]any{}, shown: map[string]bool{}, starting: map[string]bool{}, rowButtons: map[string]previewRowButton{}}
	var objects []*dataobject.Object
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), dataobject.Extension)
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		object, err := dataobject.Parse(name, content)
		if err == nil {
			err = object.Validate()
		}
		if err != nil {
			continue // wails3 edit check and the Problems panel say why
		}
		s.objects[name] = object
		objects = append(objects, object)
	}
	memory, err := datalogic.NewSampleMemoryAt(s.now, objects...)
	if err != nil {
		s.problem = err.Error()
		return s
	}
	s.memory = memory
	s.sources = map[string]datalogic.ViewSource{}
	for _, source := range memory.Sources(root) {
		s.sources[source.Name] = source
		// The form shows the record it starts on, with its defaults: today in a date
		// that starts on it, as the built app's does, not an empty field.
		s.current[source.Name], s.shown[source.Name], s.starting[source.Name] = s.draft(source.Object), true, true
	}
	return s
}

// running reports whether the session runs the view's data.
func (s *previewSession) running() bool { return s != nil && s.memory != nil }

// draft is a new record of an object, with its defaults, as a data-source starts one.
// It holds them as memory holds a record, a date as text: a write reads it so.
func (s *previewSession) draft(object string) map[string]any {
	logic, err := s.memory.Logic(object)
	if err != nil {
		return map[string]any{}
	}
	return datalogic.Values(logic.Defaults(s.now()))
}

// field is the field of a source's object a view names, or nil.
func (s *previewSession) field(source, name string) *dataobject.Field {
	object := s.objects[s.sources[source].Object]
	if object == nil {
		return nil
	}
	field, ok := object.Field(name)
	if !ok {
		return nil
	}
	return field
}

// previewOptions has the canvas show the session's records, and tell it what each row
// button is.
func (e *Editor) previewOptions(s *previewSession, window *viewdoc.Window, options *viewdoc.RenderOptions) {
	if !s.running() {
		return
	}
	// A data-source following another shows the records of the one chosen in it.
	options.BoundRows = s.memory.ViewRowsFor(window.Root, s.current)
	options.Waiting = s.memory.ViewWaiting(window.Root, s.current)
	s.rows, s.root = map[string]previewRow{}, window.Root
	options.Rows = func(id, rows string, row map[string]string) { s.rows[id] = previewRow{rows: rows, row: row} }
	options.Expressions = datalogic.Expressions{Now: s.now} // a table's where, highlight and row buttons
	options.BoundFormats = s.memory.ViewFormats(window.Root)
	s.rowButtons = map[string]previewRowButton{}
	options.RowButtons = func(id, rows string, row map[string]string, button viewdoc.RowButton) {
		s.rowButtons[id] = previewRowButton{rows: rows, row: row, button: button}
	}
	forms := fluidui.NewForms(e.UI)
	forms.Submit = e.previewSubmit
	options.Forms = forms
	e.previewForms = forms
}

// previewControl is what a person has typed or chosen in a control of Preview.
type previewControl struct {
	kind    fluidui.Kind
	text    string
	checked bool
	choice  string
}

// previewControls are the values in the canvas's controls, by widget ID, which a
// rebuild of Preview puts back: rows that change must not take what is half typed.
func (e *Editor) previewControls() map[string]previewControl {
	controls := map[string]previewControl{}
	if !e.Preview {
		return controls
	}
	for id := range e.canvasNodes {
		if w, ok := e.UI.Lookup(id); ok && holdsValue(w.Kind) {
			controls[id] = previewControl{kind: w.Kind, text: e.controlText(w), checked: w.Checked, choice: w.Choice}
		}
	}
	return controls
}

func holdsValue(kind fluidui.Kind) bool {
	switch kind {
	case fluidui.InputKind, fluidui.TextareaKind, fluidui.CheckboxKind, fluidui.SwitchKind, fluidui.SelectKind, fluidui.ComboboxKind, fluidui.DatePickerKind:
		return true
	}
	return false
}

// controlText is what a control holds as text: what is typed in a field, and the day
// a date picker holds, as 2027-01-15, which it keeps apart from its text.
func (e *Editor) controlText(w *fluidui.Widget) string {
	if w.Kind != fluidui.DatePickerKind {
		return w.Text
	}
	selection, err := e.UI.DatePickerSelection(w.ID)
	if err != nil {
		return ""
	}
	return viewdoc.DateValue(selection)
}

// showText puts text in a control: a field's text, or for a date picker the day it
// names, or none for text that names no day.
func (e *Editor) showText(w *fluidui.Widget, text string) {
	if w.Kind != fluidui.DatePickerKind {
		w.Text = text
		return
	}
	day, err := time.Parse(time.DateOnly, text[:min(len(text), len(time.DateOnly))])
	if err != nil {
		_ = e.UI.SetDatePickerSelection(w.ID)
		return
	}
	_ = e.UI.SetDatePickerSelection(w.ID, day)
}

// restorePreviewControls puts back what was in Preview's controls before a rebuild,
// and then shows each current record that changed in the controls bound to it.
func (e *Editor) restorePreviewControls(controls map[string]previewControl, window *viewdoc.Window) {
	for id, was := range controls {
		if w, ok := e.UI.Lookup(id); ok && w.Kind == was.kind {
			e.showText(w, was.text)
			w.Checked, w.Choice = was.checked, was.choice
		}
	}
	s := e.previewRun
	if !s.running() || window == nil {
		return
	}
	for _, bound := range previewBoundControls(window.Root) {
		if !s.shown[bound.source] {
			continue
		}
		field := s.field(bound.source, bound.field)
		w := e.previewControl(bound.node)
		if field == nil || w == nil {
			continue
		}
		value := s.current[bound.source][field.ID]
		if s.starting[bound.source] && (value == nil || e.controlText(w) != "" || w.Checked || w.Choice != "") {
			continue
		}
		switch w.Kind {
		case fluidui.CheckboxKind, fluidui.SwitchKind:
			w.Checked = value == true
		case fluidui.SelectKind, fluidui.ComboboxKind:
			w.Choice = datalogic.Text(value)
		default:
			e.showText(w, previewText(*field, value))
		}
	}
	e.showPreviewPicks(window)
	clear(s.shown)
	clear(s.starting)
}

// previewText is a value as a control shows it to be edited: a number as typed, and
// nothing for no value.
func previewText(field dataobject.Field, value any) string {
	if value == nil {
		return ""
	}
	if field.Type == "bool" {
		return datalogic.Text(value)
	}
	if number, ok := value.(float64); ok {
		return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%f", number), "0"), ".")
	}
	return fmt.Sprint(value)
}

// previewControl is the control a node's value is in.
func (e *Editor) previewControl(node string) *fluidui.Widget {
	for _, id := range []string{viewdoc.WidgetID(node) + "::control", viewdoc.WidgetID(node)} {
		if w, ok := e.UI.Lookup(id); ok && holdsValue(w.Kind) {
			return w
		}
	}
	return nil
}

// boundControl is a control bound to a field of a source's current record.
type boundControl struct {
	node, source, field string
}

// previewBoundControls are the controls of a view bound to a source's current record,
// tasks.current.title, in the view's order.
func previewBoundControls(root *viewdoc.Node) []boundControl {
	var bound []boundControl
	root.Walk(func(n *viewdoc.Node) bool {
		bindings, _ := n.Bindings()
		for _, target := range []string{"value", "checked", "selected"} {
			name := bindings[target].Source
			source, field, ok := strings.Cut(name, ".current.")
			if ok && source != "" && field != "" && !strings.Contains(field, ".") {
				bound = append(bound, boundControl{node: n.ID, source: source, field: field})
			}
		}
		return true
	})
	return bound
}

// previewEvent does what a click on the canvas does in Preview: a row button's, or a
// button's click event. It reports whether it was one.
func (e *Editor) previewEvent(ev fluidui.Event) bool {
	s := e.previewRun
	if !e.Preview || ev.Type != fluidui.Click || !strings.HasPrefix(ev.ID, viewdoc.WidgetID("")) || !s.running() {
		return false
	}
	if pressed, ok := s.rowButtons[ev.ID]; ok {
		e.previewRowButton(pressed)
		return true
	}
	if e.previewChoose(ev.ID) {
		return true
	}
	id, rest, _ := strings.Cut(strings.TrimPrefix(ev.ID, viewdoc.WidgetID("")), "::")
	node := e.Document.Node(id)
	if node == nil || rest != "" {
		return false
	}
	events, _ := node.Events()
	if action := events["click"]; action != "" {
		e.previewAction(action, node)
		return true
	}
	return false
}

// previewAction runs what a view names an event's action: a data-source's new, save,
// delete or remove, or else something only the built app's Go has.
func (e *Editor) previewAction(action string, within *viewdoc.Node) {
	s := e.previewRun
	dot := strings.LastIndex(action, ".")
	source, verb := "", action
	if dot > 0 {
		source, verb = action[:dot], action[dot+1:]
	}
	if _, ok := s.sources[source]; !ok {
		e.previewNote(action)
		return
	}
	switch verb {
	case "new":
		s.current[source], s.shown[source] = s.draft(s.sources[source].Object), true
		e.sceneDirty = true
	case "save":
		e.previewSave(source, within)
	case "delete", "remove":
		e.previewDelete(source, s.current[source])
	case "exportCSV":
		e.previewExportCSV(source) // editor_preview_csv.go
	case "importCSV":
		e.previewImportCSV(source)
	default:
		e.previewNote(action)
	}
}

// previewNote says that an action is one only the built app does.
func (e *Editor) previewNote(action string) {
	note := fmt.Sprintf("%s runs in the built app: Preview has only the view's data-sources", action)
	e.previewRun.log = append(e.previewRun.log, PreviewEntry{Said: "Pressed " + action, Note: note})
	e.Status = note
}

// previewSubmit is a form's submit in Preview: what its submit event names.
func (e *Editor) previewSubmit(form string, done func(ok bool) (reset bool)) {
	s := e.previewRun
	node := e.Document.Node(strings.TrimPrefix(form, viewdoc.WidgetID("")))
	if node == nil || !s.running() {
		done(true)
		return
	}
	events, _ := node.Events()
	action := events["submit"]
	if action == "" {
		done(true)
		return
	}
	source, verb, _ := strings.Cut(action, ".")
	if verb != "save" || s.sources[source].Object == "" {
		e.previewAction(action, node)
		done(true)
		return
	}
	ok := e.previewSave(source, node)
	if reset := done(ok); reset && ok {
		s.current[source], s.shown[source] = s.draft(s.sources[source].Object), true
	}
}

// previewSave saves a source's current record with what the controls within hold, as
// a form's save does, and reports whether it landed.
func (e *Editor) previewSave(source string, within *viewdoc.Node) bool {
	s := e.previewRun
	object := s.sources[source].Object
	record := maps.Clone(s.current[source])
	scope := within
	if scope == nil || scope.Type == "button" {
		scope = e.Document.CurrentWindow().Root
	}
	controls := map[string]string{} // field ID → its control's node
	for _, bound := range previewBoundControls(scope) {
		field := s.field(bound.source, bound.field)
		w := e.previewControl(bound.node)
		if bound.source != source || field == nil || w == nil {
			continue
		}
		controls[field.ID] = bound.node
		var value any
		var err error
		switch w.Kind {
		case fluidui.CheckboxKind, fluidui.SwitchKind:
			value = w.Checked
		case fluidui.SelectKind, fluidui.ComboboxKind:
			value, err = datalogic.FromText(*field, w.Choice)
		default:
			value, err = datalogic.FromText(*field, e.controlText(w))
		}
		if err != nil {
			e.previewRefused(source, fmt.Sprintf("%s: %v", field.Title(), err), field.ID, controls)
			return false
		}
		record[field.ID] = value
	}
	before := s.memory.Snapshot()
	var outcome datalogic.Outcome
	var err error
	if picks := e.previewPicks(source, scope); len(picks) > 0 {
		// What the form picks lands with the record, as in the built app.
		outcome, err = s.memory.SaveLinked(object, record, picks)
	} else {
		outcome, err = s.memory.Write(object, "save", record)
	}
	if err != nil {
		e.previewWriteFailed(source, err, controls)
		return false
	}
	said := "Saved " + previewRecordName(s.objects[object], outcome.Stored)
	if outcome.Before == nil {
		said = "Added " + previewRecordName(s.objects[object], outcome.Stored)
	}
	s.current[source], s.shown[source] = outcome.Stored, true
	e.previewLanded(said, before, outcome)
	return true
}

// previewRowButton does what a row button does on its row, as the built app's table
// does: Edit makes the row the one its form edits, Delete deletes it, a button that
// sets fields writes them, and any other runs the Go of the built app.
func (e *Editor) previewRowButton(pressed previewRowButton) {
	s := e.previewRun
	source := strings.TrimSuffix(pressed.rows, ".rows")
	object := s.sources[source].Object
	logic, err := s.memory.Logic(object)
	if object == "" || err != nil {
		e.previewNote(pressed.rows + " " + pressed.button.Label)
		return
	}
	record := s.memory.Find(object, logic.Record(pressed.row)[s.objects[object].Key().ID])
	if record == nil {
		return
	}
	button := pressed.button
	switch {
	case button.Kind == viewdoc.RowEdit:
		s.current[source], s.shown[source] = record, true
		e.sceneDirty = true
	case button.Kind == viewdoc.RowDelete:
		e.previewDelete(source, record)
	case len(button.Set) > 0:
		writes, err := button.Writes(func(name string) (string, bool) { value, ok := pressed.row[name]; return value, ok }, datalogic.Expressions{Now: s.now})
		if err != nil {
			e.previewRefused(source, err.Error(), "", nil)
			return
		}
		for name, value := range writes {
			if field := s.field(source, name); field != nil {
				record[field.ID] = value
			}
		}
		before := s.memory.Snapshot()
		outcome, err := s.memory.Write(object, "update", record)
		if err != nil {
			e.previewWriteFailed(source, err, nil)
			return
		}
		e.previewLanded(button.Label+": "+previewRecordName(s.objects[object], outcome.Stored), before, outcome)
	default:
		e.previewNote(source + "." + button.ID)
	}
}

// previewDelete deletes a record through its object's rules.
func (e *Editor) previewDelete(source string, record map[string]any) {
	s := e.previewRun
	object := s.objects[s.sources[source].Object]
	key := record[object.Key().ID]
	if key == nil || s.memory.Find(object.File, key) == nil {
		e.Status = "Nothing to delete: the form holds a new " + object.Name
		return
	}
	before := s.memory.Snapshot()
	outcome, err := s.memory.Write(object.File, "delete", map[string]any{object.Key().ID: key})
	if err != nil {
		e.previewWriteFailed(source, err, nil)
		return
	}
	if current := s.current[source]; datalogic.Text(current[object.Key().ID]) == datalogic.Text(key) {
		s.current[source], s.shown[source] = s.draft(object.File), true
	}
	e.previewLanded("Deleted "+previewRecordName(object, outcome.Before), before, outcome)
}

// previewLanded keeps a write for Undo, says what its rules did, and shows the rows as
// they are now.
func (e *Editor) previewLanded(said string, before datalogic.Snapshot, outcome datalogic.Outcome) {
	s := e.previewRun
	said += previewAdded(s.objects, outcome.Effects.Created)
	s.done = append(s.done, previewChange{before: before, after: s.memory.Snapshot(), current: cloneCurrent(s.current), said: said})
	s.undone = nil
	entry := PreviewEntry{Said: said}
	effects := outcome.Effects
	for _, ran := range effects.Ran {
		entry.Rules = append(entry.Rules, ran.Object+": "+ran.Rule)
	}
	for _, id := range slices.Sorted(maps.Keys(effects.Set)) {
		entry.Set = append(entry.Set, id+" = "+datalogic.Text(effects.Set[id]))
	}
	for _, log := range effects.Logs {
		entry.Logs = append(entry.Logs, log.Object+": "+log.Message)
	}
	for _, created := range effects.Created {
		entry.Created = append(entry.Created, previewRecordName(s.objects[created.Object], created.Record))
	}
	for _, problem := range effects.Problems {
		entry.Problems = append(entry.Problems, problem.Error())
	}
	for _, notice := range effects.Notices {
		entry.Notices = append(entry.Notices, strings.TrimSpace(notice.Title+": "+notice.Body))
		e.previewToast(fluidui.ToastOptions{Title: notice.Title, Description: notice.Body, Duration: 4 * time.Second})
	}
	if len(effects.Problems) > 0 {
		e.previewToast(fluidui.ToastOptions{Title: "A rule could not finish", Description: effects.Problems[0].Error(), Variant: fluidui.Destructive, Duration: 6 * time.Second})
	}
	s.log = append(s.log, entry)
	e.Status = said
	e.sceneDirty = true
}

// previewWriteFailed shows why a write was refused: by the field it is about, when the
// form has a control for it, or else in the corner.
func (e *Editor) previewWriteFailed(source string, err error, controls map[string]string) {
	var refusal *datalogic.Refusal
	var ruled *datalogic.RuleRefusal
	var linked *datalogic.LinkRefusal
	switch {
	case errors.As(err, &linked):
		// Said by the record picked, which a form's choice of many shows by name.
		e.previewRefused(source, linked.Error(), "", controls)
	case errors.As(err, &refusal):
		e.previewRefused(source, refusal.Error(), refusal.Field.ID, controls)
	case errors.As(err, &ruled):
		e.previewRefused(source, ruled.Message, ruled.Field, controls)
	default:
		e.previewRefused(source, err.Error(), "", controls)
	}
}

func (e *Editor) previewRefused(source, message, field string, controls map[string]string) {
	e.previewRun.log = append(e.previewRun.log, PreviewEntry{Said: "Refused a write of " + source, Refused: message})
	// By the field, as the built app shows it, when the field has a line for messages.
	if node := controls[field]; node != "" && e.previewForms != nil {
		_, lined := e.UI.Lookup(viewdoc.WidgetID(node) + "::error")
		if control := e.previewControl(node); control != nil && lined {
			e.previewForms.SetFieldMessage(control.ID, message)
			return
		}
	}
	e.previewToast(fluidui.ToastOptions{Title: "Not saved", Description: message, Variant: fluidui.Destructive, Duration: 6 * time.Second})
}

// previewToast shows a toast of the view's in the editor's corner, as the built app
// shows it in its own.
func (e *Editor) previewToast(options fluidui.ToastOptions) {
	if e.notices.toaster != nil {
		_, _ = e.notices.toaster.Add(options)
	}
}

// previewRecordName names a record for Undo and the log: its object, then its first
// text field, or its key.
func previewRecordName(object *dataobject.Object, record map[string]any) string {
	if object == nil {
		return "a record"
	}
	for _, field := range object.Fields {
		if text, ok := record[field.ID].(string); ok && !field.Key && field.Type == "string" && strings.TrimSpace(text) != "" {
			return object.Name + " " + text
		}
	}
	return object.Name + " " + datalogic.Text(record[object.Key().ID])
}

// previewAdded says the records a write's rules created, for Undo's words: "Finish:
// Task Book the venue and added History Book the venue is done". Undoing the write
// takes them away too, so Undo names them.
func previewAdded(objects map[string]*dataobject.Object, created []datalogic.Created) string {
	if len(created) == 0 {
		return ""
	}
	var names []string
	for i, made := range created {
		if i == 2 && len(created) > 3 {
			names = append(names, fmt.Sprintf("%d more records", len(created)-i))
			break
		}
		names = append(names, previewRecordName(objects[made.Object], made.Record))
	}
	if len(names) == 1 {
		return " and added " + names[0]
	}
	return " and added " + strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func cloneCurrent(current map[string]map[string]any) map[string]map[string]any {
	cloned := make(map[string]map[string]any, len(current))
	for name, record := range current {
		cloned[name] = maps.Clone(record)
	}
	return cloned
}

// previewCanUndo and previewCanRedo say whether Undo and Redo have a change of
// Preview's to step through, which they do while it runs in place of the design's.
func (e *Editor) previewCanUndo() bool {
	return e.Preview && e.previewRun != nil && len(e.previewRun.done) > 0
}
func (e *Editor) previewCanRedo() bool {
	return e.Preview && e.previewRun != nil && len(e.previewRun.undone) > 0
}

// undoTooltips are what the canvas's Undo and Redo buttons say they do: while Preview
// runs a view's data, they step through its changes, as the menu says.
func (e *Editor) undoTooltips() (undo, redo string) {
	keys := " (" + keyName(fluidui.KeyZ) + ")"
	if e.Preview && e.previewRun.running() {
		return "Undo in Preview" + keys, "Redo in Preview"
	}
	return "Undo" + keys, "Redo"
}

// previewUndo puts the records back as they were before the last change in Preview.
func (e *Editor) previewUndo() bool {
	if !e.previewCanUndo() {
		e.Status = "Nothing to undo in Preview: Undo steps through what is done in it"
		return false
	}
	s := e.previewRun
	change := s.done[len(s.done)-1]
	s.done, s.undone = s.done[:len(s.done)-1], append(s.undone, change)
	s.memory.Restore(change.before)
	if len(s.done) > 0 {
		s.current = cloneCurrent(s.done[len(s.done)-1].current)
	} else {
		for name, source := range s.sources {
			s.current[name] = s.draft(source.Object)
		}
	}
	e.previewShowAll()
	e.Status = "Undo: " + change.said
	e.previewToast(fluidui.ToastOptions{Description: e.Status, Duration: 4 * time.Second})
	return true
}

func (e *Editor) previewRedo() bool {
	if !e.previewCanRedo() {
		e.Status = "Nothing to redo in Preview"
		return false
	}
	s := e.previewRun
	change := s.undone[len(s.undone)-1]
	s.undone, s.done = s.undone[:len(s.undone)-1], append(s.done, change)
	s.memory.Restore(change.after)
	s.current = cloneCurrent(change.current)
	e.previewShowAll()
	e.Status = "Redo: " + change.said
	e.previewToast(fluidui.ToastOptions{Description: e.Status, Duration: 4 * time.Second})
	return true
}

func (e *Editor) previewShowAll() {
	for name := range e.previewRun.sources {
		e.previewRun.shown[name] = true
	}
	e.sceneDirty = true
}

// PreviewReport is what editor_preview_log answers: whether Preview runs the view's
// data, what was done in it, and the rows each data-source holds now.
type PreviewReport struct {
	Preview bool   `json:"preview"`
	Running bool   `json:"running"`
	Problem string `json:"problem,omitempty"`
	// Now is the time Preview's clock stands at, when one was set.
	Now     string                         `json:"now,omitempty"`
	Log     []PreviewEntry                 `json:"log"`
	Rows    map[string][]map[string]string `json:"rows,omitempty"`
	CanUndo bool                           `json:"canUndo"`
	CanRedo bool                           `json:"canRedo"`
}

// PreviewLog reports Preview's data.
func (e *Editor) PreviewLog() PreviewReport {
	report := PreviewReport{Preview: e.Preview, Log: []PreviewEntry{}}
	s := e.previewRun
	if !e.Preview || s == nil {
		return report
	}
	report.Running, report.Problem, report.CanUndo, report.CanRedo = s.running(), s.problem, e.previewCanUndo(), e.previewCanRedo()
	report.Now = dataobject.FormatTime(s.at)
	report.Log = append(report.Log, s.log...)
	if s.running() {
		report.Rows = s.memory.ViewRows(e.Document.CurrentWindow().Root)
	}
	return report
}

// SetPreviewClock stands Preview's clock at a time, so the view can be tried on
// another day than today: a write's defaults and stamps are made at it, and its rules,
// its computed values and a table's where and highlights read it as now. The zero
// time puts the clock back to the time of day. The records Preview holds stay as
// they are, and a later write is a step of Undo as any is. A form's new record takes
// its defaults again, on the new day, and what is typed in it stays.
func (e *Editor) SetPreviewClock(at time.Time) error {
	s := e.previewRun
	if !e.Preview || !s.running() {
		return errors.New("Preview is not running a view's data: turn it on with the preview command on a view with data files")
	}
	s.at = at
	for name, source := range s.sources {
		key := s.objects[source.Object].Key().ID
		if s.memory.Find(source.Object, s.current[name][key]) == nil {
			s.current[name] = s.draft(source.Object)
		}
	}
	if at.IsZero() {
		e.Status = "Preview's clock is the time of day"
	} else {
		e.Status = "Preview's clock stands at " + dataobject.FormatTime(at)
	}
	e.sceneDirty = true
	return nil
}
