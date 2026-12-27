package fluidui

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// ListEdit is a proposed row edit. Move's To is the destination row index after
// removal. The owner applies each action atomically and rebuilds for structural
// edits; cell changes can retain the mounted controls and their text selection.
type ListEdit struct {
	Action      ListEditAction
	Row, Column int
	To          int
	Value       string
}

type ListEditAction string

const (
	ListCellChange ListEditAction = "cell"
	ListRowAdd     ListEditAction = "add"
	ListRowRemove  ListEditAction = "remove"
	ListRowMove    ListEditAction = "move"
)

// ListEditorOptions separates application data from a reusable row editor.
// Rows contain one text value per column; missing cells start empty. OnChange
// runs on the UI goroutine. Queue structural tree edits until input dispatch
// completes, as for UI.Replace. Every action has an ordinary keyboard button.
type ListEditorOptions struct {
	Columns  []string
	Rows     [][]string
	AddLabel string
	Disabled bool
	OnChange func(ListEdit)
}

// ListEditorHeight is the preferred height for ListEditorWidgets.
func ListEditorHeight(rows int) float64 { return float64(max(0, rows))*90 + 32 }

// ListEditorWidgets composes regular flex containers, inputs and buttons. It
// introduces no renderer or host dependency. The first widget owns the tree;
// callers may position it before passing the definitions to AddTree or Replace.
func ListEditorWidgets(id, parent string, options ListEditorOptions) []*Widget {
	root := &Widget{ID: id, Parent: parent, Kind: FlexKind, Disabled: options.Disabled, Flex: &FlexStyle{Direction: Column, Gap: 8, Height: Px(ListEditorHeight(len(options.Rows)))}}
	widgets := []*Widget{root}
	for row, values := range options.Rows {
		widgets = append(widgets, listEditorRow(id, row, values, options)...)
	}
	label := options.AddLabel
	if label == "" {
		label = "Add item"
	}
	widgets = append(widgets, &Widget{ID: id + ":add", Parent: id, Kind: ButtonKind, Text: label, Icons: IconSlots{Leading: lucide.Plus}, Variant: Outline, Flex: &FlexStyle{Height: Px(32), NoShrink: true}, OnEvent: listEditorAction(options, ListEdit{Action: ListRowAdd, Row: len(options.Rows)})})
	return widgets
}

func listEditorRow(id string, row int, values []string, options ListEditorOptions) []*Widget {
	rowID := fmt.Sprintf("%s:row:%d", id, row)
	dragType := id + ":row-drag"
	widgets := []*Widget{{ID: rowID, Parent: id, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 4, Height: Px(82), NoShrink: true}, DropTypes: []string{dragType}, CanDrop: func(d DragEvent) bool {
		from, ok := d.Data.(int)
		return ok && from >= 0 && from < len(options.Rows) && from != row
	}, OnEvent: func(e Event) {
		if d, ok := e.Value.(DragEvent); ok && e.Type == Drop {
			from, valid := d.Data.(int)
			if valid && d.DataType == dragType && from >= 0 && from < len(options.Rows) && from != row && options.OnChange != nil {
				options.OnChange(ListEdit{Action: ListRowMove, Row: from, To: row})
			}
		}
	}}, {ID: rowID + ":actions", Parent: rowID, Kind: FlexKind, Flex: &FlexStyle{Height: Px(24), Direction: Row, Gap: 2, NoShrink: true}}}
	actions := rowID + ":actions"
	handleName := fmt.Sprintf("Drag item %d to reorder", row+1)
	widgets = append(widgets,
		&Widget{ID: rowID + ":handle", Parent: actions, Kind: ButtonKind, Variant: Ghost, Icons: IconSlots{Leading: lucide.GripVertical}, Tooltip: handleName, Accessibility: &AccessibilityOptions{Label: &handleName}, Flex: &FlexStyle{Width: Px(24), Height: Px(24), NoShrink: true}, Draggable: true, DragType: dragType, DragData: row, DragWithin: id},
		&Widget{ID: rowID + ":number", Parent: actions, Kind: TextKind, Text: fmt.Sprintf("%d", row+1), Size: 11, Flex: &FlexStyle{Grow: 1, Height: Px(24)}})
	for _, action := range []struct {
		name, tip, label string
		icon             lucide.Icon
		edit             ListEdit
		disabled         bool
	}{
		{"up", "Move item up", fmt.Sprintf("Move item %d up", row+1), lucide.ChevronUp, ListEdit{Action: ListRowMove, Row: row, To: row - 1}, row == 0},
		{"down", "Move item down", fmt.Sprintf("Move item %d down", row+1), lucide.ChevronDown, ListEdit{Action: ListRowMove, Row: row, To: row + 1}, row == len(options.Rows)-1},
		{"remove", "Remove item", fmt.Sprintf("Remove item %d", row+1), lucide.X, ListEdit{Action: ListRowRemove, Row: row}, false},
	} {
		// The icon buttons are named for the row they act on: every row has
		// a "Remove item" button.
		label := action.label
		widgets = append(widgets, &Widget{ID: rowID + ":" + action.name, Parent: actions, Kind: ButtonKind, Variant: Ghost, Icons: IconSlots{Leading: action.icon}, Tooltip: action.tip, Accessibility: &AccessibilityOptions{Label: &label}, Disabled: action.disabled, Flex: &FlexStyle{Width: Px(24), Height: Px(24), NoShrink: true}, OnEvent: listEditorAction(options, action.edit)})
	}
	fields := rowID + ":fields"
	widgets = append(widgets, &Widget{ID: fields, Parent: rowID, Kind: FlexKind, Flex: &FlexStyle{Direction: Row, Gap: 6, Height: Px(50), NoShrink: true}})
	for column, label := range options.Columns {
		cell := fmt.Sprintf("%s:cell:%d", rowID, column)
		// Every row has a cell under each heading, so a cell is named for its row too:
		// a field's words are its value, never its name.
		name := fmt.Sprintf("Item %d %s", row+1, label)
		value := ""
		if column < len(values) {
			value = values[column]
		}
		widgets = append(widgets,
			&Widget{ID: cell + ":group", Parent: fields, Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 2, Grow: 1, Basis: Px(0)}},
			&Widget{ID: cell + ":label", Parent: cell + ":group", Kind: TextKind, Text: label, Size: 10, Flex: &FlexStyle{Height: Px(14), NoShrink: true}},
			&Widget{ID: cell, Parent: cell + ":group", Kind: InputKind, Text: value, Placeholder: label, Tooltip: name, Accessibility: &AccessibilityOptions{Label: &name}, Flex: &FlexStyle{Height: Px(32), NoShrink: true}, OnEvent: func(e Event) {
				if e.Type == Change && options.OnChange != nil {
					options.OnChange(ListEdit{Action: ListCellChange, Row: row, Column: column, Value: fmt.Sprint(e.Value)})
				}
			}})
	}
	return widgets
}

func listEditorAction(options ListEditorOptions, edit ListEdit) func(Event) {
	return func(e Event) {
		if e.Type == Click && options.OnChange != nil {
			options.OnChange(edit)
		}
	}
}
