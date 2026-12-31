package importer

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// A Database form's field of money, a time of day or a reference, and its Pick many,
// take the control a made view's form gives them (internal/viewgen's FormControl and
// PickManyControl), with the form's own label and help, the money's currency and a time
// of day's time mode:
//
//	Constructor field                 form control
//	money, in the project's currency  input, with the currency's placeholder: £0.00
//	time                              date in its time mode, HH:MM
//	reference to customers            select of <source>.options.customer
//	link: enrolments (Pick many)      toggle-group of many, <source>.picks.enrolment

// sharedControl is the control a made view's form gives field, with the form entry's
// label, help and placeholder, for a field of money, a time of day or a reference, or
// nil for any other, which formControl makes as Constructor's form had it.
func sharedControl(t *table, field dataobject.Field, entry formField, id, label string, required bool) *viewdoc.Node {
	if field.References == "" && field.Type != dataobject.TypeMoney && field.Type != dataobject.TypeTimeOfDay {
		return nil
	}
	control := decodeControl(viewgen.FormControl(t.source, field))
	if control == nil {
		return nil
	}
	control.ID = id
	control.Props["label"] = label
	switch field.Type {
	case dataobject.TypeMoney:
		// The amount is typed, as 4.50 or £4.50, and its placeholder gives the
		// currency, £0.00 or ¥0. It is no number input, which would refuse the symbol
		// and a locale's 4,50, both of which the field reads.
		control.Props["placeholder"] = dataobject.FormatMoney(0, field.Currency, "", "")
	case dataobject.TypeTimeOfDay:
		// A time of day is typed HH:MM in a date field's time mode, as Constructor's
		// time field was.
		control.Type = "date"
		delete(control.Props, "placeholder")
		control.Props["mode"] = "time"
	}
	if entry.Placeholder != "" && control.Type == "input" {
		control.Props["placeholder"] = entry.Placeholder
	}
	if entry.Help != "" && control.Type == "input" {
		control.Props["helpText"] = entry.Help
	}
	if (required || entry.Required != nil && *entry.Required) && control.Type != "select" {
		// A select has no required property: a save refuses an empty one.
		control.Props["required"] = true
	}
	return control
}

// linkControl is a Pick many's control: the records a form's record picks through the
// link table entry names.
func (o *Objects) linkControl(form string, t *table, entry formField) (*viewdoc.Node, string) {
	through := o.table(entry.Link)
	if through == nil || through.object == nil {
		return nil, "Pick many keeps rows of " + entry.Link + ", which became no data object, so the form leaves it out"
	}
	var objects []*dataobject.Object
	for _, other := range o.sorted() {
		objects = append(objects, other.object)
	}
	links := slices.DeleteFunc(dataobject.Links(objects, t.object.File), func(link dataobject.Link) bool { return link.Object != through.object })
	if len(links) != 1 {
		return nil, "Pick many keeps rows of " + entry.Link + ", which does not link " + t.object.File + " to one other object by its references, so the form leaves it out"
	}
	link := links[0]
	label := entry.Label
	if label == "" {
		if picked := o.table(link.Picked); picked != nil {
			label = columnLabel(column{Name: cmp(picked.ID, picked.Name)})
		}
	}
	control := decodeControl(viewgen.PickManyControl(t.source, link, nil))
	if control == nil {
		return nil, "Pick many's control could not be made"
	}
	if label != "" {
		control.Props["label"] = label
	}
	control.ID = form + "-" + strings.ReplaceAll(link.Name, ".", "-")
	if entry.Required != nil && *entry.Required {
		return control, "Constructor refused a record that picked none; a toggle-group has no required, so the form saves one that picks none"
	}
	return control, ""
}

// decodeControl reads a control made as a view's JSON.
func decodeControl(encoded json.RawMessage) *viewdoc.Node {
	if encoded == nil {
		return nil
	}
	var control viewdoc.Node
	if json.Unmarshal(encoded, &control) != nil {
		return nil
	}
	if control.Props == nil {
		control.Props = map[string]any{}
	}
	return &control
}
