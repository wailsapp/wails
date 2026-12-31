package importer

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// A reference column becomes a field that references the object its table became,
// and a computed value that reads other objects comes across once they reference
// each other:
//
//	Constructor column                      data file field
//	type reference, references: items       int, references: item
//	display: name                           display: name
//
//	computed                                computed value, compiled with every object
//	item.daily_rate                         read through the reference item
//	sum(order_lines.line_total)             a total of the order lines that refer to it
//
// The key the importer gives each object is a whole number, numbered as Constructor
// numbered its rows, so a reference's samples still find their records. A reference
// to a table that made no object stays a whole number with a note, and so does a
// computed value that still does not compile, which says why.

// laterValue is a computed value that did not compile on its own object.
type laterValue struct {
	value    dataobject.Computed
	format   string
	decimals *int
}

// references sets each reference field's object and display, then keeps each
// computed value that reads other objects and compiles with all of them.
func (o *Objects) references(tables []*table) []Note {
	var notes []Note
	var made []*table
	for _, t := range tables {
		if t.object != nil {
			made = append(made, t)
		}
	}
	for _, t := range made {
		where := "table " + cmp(t.ID, t.Name)
		for _, c := range t.Columns {
			if c.References == "" {
				continue
			}
			at := t.fieldIndex(c.Name)
			if at < 0 {
				continue
			}
			target := o.table(c.References)
			if target == nil || target.object == nil {
				notes = append(notes, Note{Kind: NeedsData, Property: where + " column " + c.Name + " references",
					Reason: fmt.Sprintf("it references %s, which became no data object: the field keeps the related row's key, a whole number", c.References)})
				continue
			}
			field := &t.object.Fields[at]
			field.References = target.object.File
			if c.Display == "" {
				continue
			}
			if shown := target.fieldIndex(c.Display); shown >= 0 && target.object.Fields[shown].References == "" {
				field.Display = target.object.Fields[shown].ID
			} else {
				notes = append(notes, Note{Kind: NeedsData, Property: where + " column " + c.Name + " display",
					Reason: fmt.Sprintf("it shows %s, which is no field of %s that holds a value of its own: it shows %s's first text field", c.Display, target.object.File, target.object.File)})
			}
		}
	}
	objects := make([]*dataobject.Object, len(made))
	for i, t := range made {
		objects[i] = t.object
	}
	if err := dataobject.Check(objects); err != nil {
		// A reference a data file refuses would cost every object its check: drop them
		// all, and say why.
		for _, t := range made {
			for i := range t.object.Fields {
				t.object.Fields[i].References, t.object.Fields[i].Display = "", ""
			}
			t.later = nil
		}
		return append(notes, Note{Kind: NeedsData, Property: "database references", Reason: "the references between the tables do not check: " + err.Error()})
	}
	notes = append(notes, deleteNotes(made)...) // on_delete.go
	for progress := true; progress; {
		progress = false
		for _, t := range made {
			var still []laterValue
			for _, later := range t.later {
				kept := t.object.Computed
				t.object.Computed = append(kept[:len(kept):len(kept)], later.value)
				set, _ := datalogic.CompileSet(objects)
				if set.Problem(t.object.File) != nil || t.object.Validate() != nil {
					t.object.Computed = kept
					still = append(still, later)
					continue
				}
				t.formatComputed(later.value.ID, later.format, later.decimals)
				progress = true
			}
			t.later = still
		}
	}
	for _, t := range made {
		for _, later := range t.later {
			reason := "a computed value data files cannot work out yet: " + later.value.Expr
			trial := *t.object
			trial.Computed = append(append([]dataobject.Computed(nil), t.object.Computed...), later.value)
			others := make([]*dataobject.Object, 0, len(objects))
			for _, object := range objects {
				if object == t.object {
					object = &trial
				}
				others = append(others, object)
			}
			if _, err := datalogic.CompileSet(others); err != nil {
				reason += ": " + strings.TrimPrefix(err.Error(), t.object.File+dataobject.Extension+": ")
			}
			notes = append(notes, Note{Kind: NeedsData, Property: "table " + cmp(t.ID, t.Name) + " computed " + later.value.ID, Reason: reason})
		}
	}
	return notes
}

// fieldIndex is the index of the field a column names, by its name or label, or -1.
func (t *table) fieldIndex(name string) int {
	for i, field := range t.object.Fields {
		if strings.EqualFold(field.ID, name) || field.Label != "" && strings.EqualFold(field.Label, name) {
			return i
		}
	}
	return -1
}

// formatComputed notes how a table shows a computed value: money in the project's
// currency, a share as a percentage.
func (t *table) formatComputed(id, format string, decimals *int) {
	switch strings.ToLower(format) {
	case "money":
		t.formats[id] = moneyFormat
	case "percent":
		if decimals != nil {
			t.formats[id] = map[string]any{"format": "percent", "decimals": float64(*decimals)}
		} else {
			t.formats[id] = "percent"
		}
	}
}
