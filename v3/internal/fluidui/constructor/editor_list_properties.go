package constructor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"maps"
	"slices"
	"strings"
)

func (e *Editor) listPropertyWidgets(parent string, node *viewdoc.Node, spec viewdoc.PropertySpec, value any, y *float64, width float64) []*fluidui.Widget {
	id := "property:" + spec.Key
	items := propertyList(value)
	columns := []string{"Text"}
	options := spec.Key == "options"
	if options {
		columns = []string{"Label", "Value"}
	}
	rows := make([][]string, len(items))
	for i, item := range items {
		rows[i] = listPropertyCells(item, options)
	}
	defs := []*fluidui.Widget{{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: fmt.Sprintf("%s · %d", spec.Label, len(items)), Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}}
	*y += 21
	nodeID := node.ID
	fields := fluidui.ListEditorWidgets(id, parent, fluidui.ListEditorOptions{Columns: columns, Rows: rows, Disabled: e.Document.IsLocked(nodeID), OnChange: func(edit fluidui.ListEdit) {
		e.editListProperty(nodeID, spec, edit)
	}})
	for _, field := range fields {
		if field.ID == id+":add" {
			// A component can have more than one list, each with its own Add item.
			named(field, field.Text+" to "+spec.Label)
		}
	}
	fields[0].Flex = absolute(0, *y, width, fluidui.ListEditorHeight(len(items)))
	fields[0].Flex.Direction = fluidui.Column
	fields[0].Flex.Gap = 8
	defs = append(defs, fields...)
	*y += fluidui.ListEditorHeight(len(items)) + 14
	return defs
}

func propertyList(value any) []any {
	if list, ok := value.([]any); ok {
		return slices.Clone(list)
	}
	list := viewdoc.RenderList(value)
	out := make([]any, len(list))
	for i, item := range list {
		out[i] = item
	}
	return out
}

func listPropertyCells(item any, options bool) []string {
	if !options {
		return []string{fmt.Sprint(item)}
	}
	if object, ok := item.(map[string]any); ok {
		value := propertyText(object["value"])
		label := value
		if object["label"] != nil {
			label = propertyText(object["label"])
		}
		return []string{label, value}
	}
	value, label := viewdoc.OptionParts(fmt.Sprint(item))
	return []string{label, value}
}

func changeListCell(item any, column int, value string, options bool) any {
	if !options {
		return value
	}
	cells := listPropertyCells(item, true)
	cells[column] = value
	if object, ok := item.(map[string]any); ok {
		next := maps.Clone(object)
		key := "label"
		if column == 1 {
			key = "value"
		}
		next[key] = value
		return next
	}
	if cells[0] == cells[1] && !strings.Contains(cells[1], "|") {
		return cells[1]
	}
	return cells[1] + "|" + cells[0]
}

func editPropertyList(items []any, options bool, edit fluidui.ListEdit) ([]any, int, error) {
	if edit.Action == fluidui.ListRowAdd {
		return append(items, ""), len(items), nil
	}
	if edit.Row < 0 || edit.Row >= len(items) {
		return nil, 0, fmt.Errorf("item no longer exists")
	}
	switch edit.Action {
	case fluidui.ListCellChange:
		if edit.Column < 0 || edit.Column > 1 || !options && edit.Column != 0 {
			return nil, 0, fmt.Errorf("unknown item field")
		}
		if options && edit.Column == 1 && strings.Contains(edit.Value, "|") {
			return nil, 0, fmt.Errorf("option values cannot contain |")
		}
		items[edit.Row] = changeListCell(items[edit.Row], edit.Column, edit.Value, options)
		return items, edit.Row, nil
	case fluidui.ListRowRemove:
		items = slices.Delete(items, edit.Row, edit.Row+1)
		return items, min(edit.Row, len(items)-1), nil
	case fluidui.ListRowMove:
		if edit.To < 0 || edit.To >= len(items) {
			return nil, 0, fmt.Errorf("item destination is out of range")
		}
		item := items[edit.Row]
		items = slices.Delete(items, edit.Row, edit.Row+1)
		items = slices.Insert(items, edit.To, item)
		return items, edit.To, nil
	default:
		return nil, 0, fmt.Errorf("unknown list edit")
	}
}

func (e *Editor) editListProperty(nodeID string, spec viewdoc.PropertySpec, edit fluidui.ListEdit) {
	node := e.Document.Node(nodeID)
	if node == nil {
		return
	}
	value, found := node.Props[spec.Key]
	if !found {
		value = spec.Default
	}
	items, focus, err := editPropertyList(propertyList(value), spec.Key == "options", edit)
	if err == nil {
		err = e.Document.Update(nodeID, "Edit "+spec.Label, func(n *viewdoc.Node) {
			if n.Props == nil {
				n.Props = map[string]any{}
			}
			n.Props[spec.Key] = items
		})
	}
	e.report(err)
	if err != nil || edit.Action == fluidui.ListCellChange {
		return
	}
	e.inspectorFocus = fmt.Sprintf("property:%s:row:%d:cell:0", spec.Key, focus)
	if focus < 0 {
		e.inspectorFocus = "property:" + spec.Key + ":add"
	}
	e.inspectorDirty = true
}
