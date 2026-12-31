package constructor

import (
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// In Preview a row pressed in a table or list whose selected row is bound to its
// data-source's current chooses that record, as the app does: a form bound to the
// source edits it, and a data-source that follows the source shows the records that
// refer to it (datalogic.Memory.ViewRowsFor).

// previewRow is what one row of a table or list on the canvas is: the name its rows
// are bound by, products.rows, and the row as it is shown.
type previewRow struct {
	rows string
	row  map[string]string
}

// previewChoose chooses the record of the row a click is in, if it is a row of a table
// or list that chooses, and reports whether it was.
func (e *Editor) previewChoose(id string) bool {
	s := e.previewRun
	var pressed previewRow
	found := ""
	for widget, row := range s.rows {
		if (id == widget || strings.HasPrefix(id, widget+"::")) && len(widget) > len(found) {
			pressed, found = row, widget
		}
	}
	if found == "" || !choosesRows(s.root, pressed.rows) {
		return false
	}
	source := strings.TrimSuffix(pressed.rows, ".rows")
	object := s.sources[source].Object
	logic, err := s.memory.Logic(object)
	if object == "" || err != nil {
		return false
	}
	record := s.memory.Find(object, logic.Record(pressed.row)[s.objects[object].Key().ID])
	if record == nil {
		return false
	}
	s.current[source], s.shown[source] = record, true
	e.sceneDirty = true
	return true
}

// choosesRows reports whether a table or list under root bound to rows has its
// selected row bound to their source's current record.
func choosesRows(root *viewdoc.Node, rows string) bool {
	if root == nil {
		return false
	}
	chooses := false
	root.Walk(func(n *viewdoc.Node) bool {
		bindings, _ := n.Bindings()
		if bindings["rows"].Source == rows && bindings["selected"].Source == strings.TrimSuffix(rows, ".rows")+".current" {
			chooses = true
		}
		return !chooses
	})
	return chooses
}
