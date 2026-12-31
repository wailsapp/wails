package importer

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// A Database form becomes a form on its table's data-source: a heading with its
// title, a field for each column it asks for, and a submit button with its label.
// Each field binds source.current.<field> two-way and the form submits to
// source.save, as wails3 edit data scaffold writes one, so it is a plain form that
// can be changed as any other. It clears after it submits, which on a data-source
// starts a new record, as a Database form went back to adding one, and it lists
// what a save refuses above its fields.

// formField is an entry of a Database form's fields.
type formField struct {
	Column      string   `json:"column"`
	Label       string   `json:"label"`
	Control     string   `json:"control"`
	Placeholder string   `json:"placeholder"`
	Help        string   `json:"help"`
	Required    *bool    `json:"required"`
	Hidden      bool     `json:"hidden"`
	Auto        string   `json:"auto"`
	Options     []any    `json:"options"`
	Min         *float64 `json:"min"`
	Max         *float64 `json:"max"`
	Step        *float64 `json:"step"`
	Link        string   `json:"link"`
}

// formProps are the Database form's own properties, which the form carries over or
// says why not.
var formProps = []string{"source", "title", "submitLabel", "updateLabel", "gap", "fields", "hideSelfFilling", "prefill", "checks"}

// form turns a Database form into a form on its table's data-source.
func (o *Objects) form(view string, n *viewdoc.Node) []Note {
	t := o.table(n.Props["source"])
	if t == nil {
		return nil // the converter reports it as a Database form it cannot show
	}
	note := func(property, reason string) Note {
		return Note{Kind: NeedsData, View: view, Node: n.ID, Component: "database-form", Property: property, Reason: reason}
	}
	var notes []Note
	props := n.Props
	fields, err := formFields(props["fields"])
	if err != nil {
		notes = append(notes, note("fields", "its fields cannot be read, so the form asks for every column: "+err.Error()))
	}
	if len(fields) == 0 {
		for _, c := range t.Columns {
			if flag(props["hideSelfFilling"]) && fillsItself(c) {
				continue
			}
			fields = append(fields, formField{Column: c.Name})
		}
	}
	o.use(view, t)
	children := []*viewdoc.Node{}
	if title := text(props["title"]); title != "" {
		children = append(children, o.add(&viewdoc.Node{ID: n.ID + "-heading", Type: "heading", Props: map[string]any{"text": title, "level": 3.}}))
	}
	prefills := false
	for _, field := range fields {
		control, why := o.formControl(n.ID, t, field)
		if why != "" {
			notes = append(notes, note("fields "+field.Column, why))
		}
		if control != nil {
			children = append(children, o.add(control))
			c := t.column(field.Column)
			prefills = prefills || control.Type == "date" || control.Type == "select" && c != nil && c.Required
		}
	}
	submit := text(props["submitLabel"])
	if submit == "" {
		submit = "Create"
	}
	children = append(children, o.add(&viewdoc.Node{ID: n.ID + "-submit", Type: "button", Props: map[string]any{"label": submit, "buttonType": "submit"}}))
	if text(props["updateLabel"]) != "" {
		notes = append(notes, note("updateLabel", "a form on a data-source has one submit button, which saves the record it shows, new or not"))
	}
	if flag(props["prefill"]) && prefills {
		notes = append(notes, note("prefill", "a field starting on today or its first choice needs its default in the data file, which data files cannot give yet"))
	}
	if checks, ok := props["checks"].([]any); ok && len(checks) > 0 {
		notes = append(notes, note("checks", fmt.Sprintf("%d checks across fields or rows: a save refuses what these refuse once data files have checks", len(checks))))
	}
	gap := "12px"
	if value, ok := props["gap"].(float64); ok {
		gap = strconv.FormatFloat(value, 'f', -1, 64) + "px"
	} else if value := text(props["gap"]); value != "" {
		gap = value
	}
	for _, key := range formProps {
		delete(n.Props, key)
	}
	n.Type = "form"
	n.Props["gap"], n.Props["reset"], n.Props["summary"] = gap, true, true
	if n.Extra == nil {
		n.Extra = map[string]json.RawMessage{}
	}
	n.Extra["events"] = json.RawMessage(`{"submit":` + strconv.Quote(t.source+".save") + `}`)
	n.Children = append(children, n.Children...)
	return notes
}

// formFields reads a Database form's fields, which it may not have.
func formFields(raw any) ([]formField, error) {
	if raw == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var fields []formField
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

// formControl is the control that edits a field, or nil, with why, for one a form on
// a data-source does not ask for.
func (o *Objects) formControl(form string, t *table, entry formField) (*viewdoc.Node, string) {
	why := ""
	c := t.column(entry.Column)
	if entry.Link != "" {
		return o.linkControl(form, t, entry)
	}
	if c == nil {
		return nil, "the form asks for a column its table does not have"
	}
	field, ok := t.object.Field(c.Name)
	if !ok {
		return nil, "the column did not come across as a field"
	}
	if !entry.Hidden && !editable(field.Type) {
		return nil, fmt.Sprintf("a form cannot enter a %s field of a data-source's record yet, so it leaves the field out", typeWords[field.Type])
	}
	switch {
	case entry.Hidden && entry.Auto != "":
		return nil, fmt.Sprintf("a hidden field filled with %q needs its default in the data file, which data files cannot give yet", entry.Auto)
	case entry.Hidden:
		return nil, ""
	case c.References != "" && field.References == "":
		return nil, "choosing a row of " + c.References + " needs the reference, which did not come across; until then the form leaves it out"
	case entry.Auto != "":
		why = fmt.Sprintf("the field starts empty: filling it with %q needs its default in the data file, which data files cannot give yet", entry.Auto)
	}
	id := form + "-" + strings.ReplaceAll(field.ID, "_", "-")
	source := t.source + ".current." + dataobject.ViewName(field.Name)
	label := entry.Label
	if label == "" {
		label = columnLabel(*c)
	}
	if shared := sharedControl(t, *field, entry, id, label, c.Required); shared != nil {
		return shared, why
	}
	props := map[string]any{"label": label}
	required := c.Required || entry.Required != nil && *entry.Required
	target := "value"
	kind := "input"
	switch {
	case entry.Control == "textarea" || field.Type == "text":
		kind = "textarea"
	case len(c.Choices) > 0 || len(entry.Options) > 0:
		kind = "select"
		options := entry.Options
		if len(options) == 0 {
			options = c.Choices
		}
		var choices []any
		for _, option := range options {
			switch typed := option.(type) {
			case string:
				choices = append(choices, typed)
			case map[string]any:
				value := text(typed["value"])
				choices = append(choices, map[string]any{"value": value, "label": cmp(text(typed["label"]), value)})
			}
		}
		props["options"] = choices
		props["placeholder"] = "Choose " + strings.ToLower(label)
		required = false // a select has no such property; a save refuses an empty one
	case field.Type == "bool":
		kind, target = "checkbox", "checked"
		if entry.Control == "switch" {
			kind = "switch"
		}
		required = false
	case c.Type == "date" || c.Type == "datetime":
		kind = "date"
		props["mode"] = "date"
		if c.Type == "datetime" && why == "" {
			why = "the field takes a date; a time of day with it needs a date and time field, which views do not have yet"
		}
	case c.Type == "time":
		kind = "date"
		props["mode"] = "time"
	case field.Type == "int" || field.Type == "float64" || field.Type == dataobject.TypeMoney:
		// An amount of money is typed as a number, and written in its currency's
		// decimals.
		props["inputType"] = "number"
		if field.Type == "int" {
			props["step"] = "1"
		}
		for key, bound := range map[string]*float64{"min": firstBound(entry.Min, c.Min), "max": firstBound(entry.Max, c.Max)} {
			if bound != nil {
				props[key] = strconv.FormatFloat(*bound, 'f', -1, 64)
			}
		}
		if entry.Step != nil {
			props["step"] = strconv.FormatFloat(*entry.Step, 'f', -1, 64)
		}
	}
	if kind == "input" || kind == "textarea" {
		if entry.Placeholder != "" && kind == "input" {
			props["placeholder"] = entry.Placeholder
		}
		if c.MaxLength > 0 {
			props["maxlength"] = float64(c.MaxLength)
		}
	}
	if entry.Help != "" && kind == "input" {
		props["helpText"] = entry.Help
	}
	if required {
		props["required"] = true
	}
	bindings, _ := json.Marshal(map[string]any{target: map[string]string{"source": source, "mode": "twoWay"}})
	return &viewdoc.Node{ID: id, Type: kind, Props: props, Extra: map[string]json.RawMessage{"bindings": bindings}}, why
}

// add notes a node the converter made.
func (o *Objects) add(n *viewdoc.Node) *viewdoc.Node {
	o.made[n] = true
	return n
}

// typeWords say what a field's type holds.
var typeWords = map[string]string{"int": "whole number", "time": "date or time", "string": "text", "text": "text", "float64": "number", "bool": "yes-or-no",
	dataobject.TypeMoney: "money", dataobject.TypeTimeOfDay: "time of day"}

// editable reports whether a form's field can edit a record's field of a type: the
// views runtime binds a record's fields of some Go types and not, yet, others. It
// asks the runtime rather than keeping a list, so a field it learns to bind comes
// across without a change here.
func editable(kind string) bool {
	editableOnce.Do(func() { editableTypes = probeEditable() })
	return editableTypes[kind]
}

// probeEditable loads a form over a record with a field of each type, one field at a
// time, and reports the types whose field the form loads with.
func probeEditable() map[string]bool {
	object := &dataobject.Object{File: "probe", Version: dataobject.Version, Name: "Probe", Table: "probe",
		Fields: []dataobject.Field{{ID: "id", Name: "ID", Type: "string", Key: true}}}
	for _, name := range dataobject.TypeNames() {
		object.Fields = append(object.Fields, dataobject.Field{ID: "f" + strconv.Itoa(len(object.Fields)), Name: "F" + strconv.Itoa(len(object.Fields)), Type: name})
	}
	shape, err := object.StructType()
	if err != nil {
		return nil
	}
	types := map[string]bool{}
	for _, field := range object.Fields[1:] {
		b := view.NewBindings()
		view.BindSource(b, view.Source[any]{Name: "probe", Kind: "Probe", Shape: shape,
			Rows: fluidui.NewProperty[[]any](nil), Current: fluidui.NewProperty[any](reflect.New(shape).Elem().Interface()),
			New: func() error { return nil }, Save: func(any) error { return nil }, Delete: func(any) error { return nil }})
		kind, target := "input", "value"
		if field.Type == "bool" {
			kind, target = "checkbox", "checked"
		}
		page := fmt.Sprintf(`{"version": %d, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "page", "type": "page", "children": [`+
			`{"id": "form", "type": "form", "children": [{"id": "field", "type": %q, "bindings": {%q: {"source": "probe.current.%s", "mode": "twoWay"}}}]}]}}]}`,
			viewdoc.SchemaVersion, kind, target, dataobject.ViewName(field.Name))
		_, err := view.LoadView(fstest.MapFS{"probe.view.json": {Data: []byte(page)}}, "probe.view.json", b)
		types[field.Type] = err == nil
	}
	return types
}

var (
	editableOnce  sync.Once
	editableTypes map[string]bool
)

// column finds a table's column by name.
func (t *table) column(name string) *column {
	for i := range t.Columns {
		if strings.EqualFold(t.Columns[i].Name, name) {
			return &t.Columns[i]
		}
	}
	return nil
}

// firstBound is the form's own bound, or else its column's.
func firstBound(own, column *float64) *float64 {
	if own != nil {
		return own
	}
	return column
}

// fillsItself reports a column a new row fills itself, which a form that leaves out
// such fields does not ask for, as Constructor's did: one stamped when a row is saved,
// a status with a default that the application moves on, and a tick box that a row
// gets later, such as Paid.
func fillsItself(c column) bool {
	def := strings.TrimSpace(text(c.Default))
	if c.Required && def == "" {
		return false
	}
	switch {
	case strings.EqualFold(def, "now") || c.OnUpdate != "":
		return true
	case def != "" && len(c.Choices) > 0 && statusName(c.Name):
		return true
	case c.Type == "boolean" && doneWord(c.Name):
		return true
	}
	return false
}

// statusName reports a column that reads as where a row has got to.
func statusName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "status", "state", "stage", "phase", "decision":
		return true
	}
	return false
}

// doneWord reports a tick box named for something that happens to a row after it is
// added.
func doneWord(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "done", "paid", "thanked", "completed", "complete", "resolved", "closed", "archived", "sent", "returned",
		"delivered", "approved", "invoiced", "shipped", "received", "cancelled", "refunded", "settled", "reconciled":
		return true
	}
	return false
}

// text is a property as text, or empty.
func text(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case nil:
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

// flag is a property as yes or no.
func flag(value any) bool {
	truth, _ := value.(bool)
	return truth
}
