package atspi

import (
	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"slices"
)

const tableInterface = "org.a11y.atspi.Table"
const tableCellInterface = "org.a11y.atspi.TableCell"

type tableObject struct {
	a    *Adapter
	path dbus.ObjectPath
}
type tableCellObject struct {
	a    *Adapter
	path dbus.ObjectPath
}

func tableRole(role fluidui.AccessibilityRole) bool {
	return role == fluidui.AccessibilityTable || role == fluidui.AccessibilityGrid
}

// Caller holds a.mu. Row wrappers are traversed without crossing nested tables.
func (a *Adapter) tableParent(path dbus.ObjectPath) dbus.ObjectPath {
	for parent := a.entries[path].parent; parent != ""; parent = a.entries[parent].parent {
		if tableRole(a.entries[parent].node.Role) {
			return parent
		}
	}
	return ""
}
func (o *tableObject) cell(row, column int32) (dbus.ObjectPath, *dbus.Error) {
	e, err := o.a.lookup(o.path)
	if err != nil {
		return "", err
	}
	if !tableRole(e.node.Role) {
		return "", unsupported()
	}
	if row < 0 || column < 0 || int(row) >= e.node.RowCount || int(column) >= e.node.ColumnCount {
		return "", invalidArgument()
	}
	for _, path := range o.a.order {
		n := o.a.entries[path].node
		if n.Role == fluidui.AccessibilityCell && n.RowIndex == int(row) && n.ColumnIndex == int(column) && o.a.tableParent(path) == o.path {
			return path, nil
		}
	}
	return "", nil
}
func (o *tableObject) GetAccessibleAt(row, column int32) (reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	path, err := o.cell(row, column)
	if path == "" {
		return nullReference, err
	}
	return o.a.ref(path), err
}
func (o *tableObject) GetIndexAt(row, column int32) (int32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	path, err := o.cell(row, column)
	if err != nil {
		return -1, err
	}
	return int32(slices.Index(o.cellPaths(), path)), nil
}

// Table indexing is over cells in logical order, independent of row wrappers.
func (o *tableObject) cellPaths() []dbus.ObjectPath {
	var paths []dbus.ObjectPath
	for _, path := range o.a.order {
		if o.a.entries[path].node.Role == fluidui.AccessibilityCell && o.a.tableParent(path) == o.path {
			paths = append(paths, path)
		}
	}
	return paths
}
func (o *tableObject) at(index int32) (fluidui.AccessibilityNode, *dbus.Error) {
	if _, err := o.a.lookup(o.path); err != nil {
		return fluidui.AccessibilityNode{}, err
	}
	cells := o.cellPaths()
	if index < 0 || int(index) >= len(cells) {
		return fluidui.AccessibilityNode{}, invalidArgument()
	}
	return o.a.entries[cells[index]].node, nil
}
func (o *tableObject) GetRowAtIndex(index int32) (int32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	n, err := o.at(index)
	return int32(n.RowIndex), err
}
func (o *tableObject) GetColumnAtIndex(index int32) (int32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	n, err := o.at(index)
	return int32(n.ColumnIndex), err
}
func (o *tableObject) header(index int32, column bool) (dbus.ObjectPath, *dbus.Error) {
	e, err := o.a.lookup(o.path)
	if err != nil {
		return "", err
	}
	limit := e.node.RowCount
	if column {
		limit = e.node.ColumnCount
	}
	if index < 0 || int(index) >= limit {
		return "", invalidArgument()
	}
	for _, path := range e.children {
		n := o.a.entries[path].node
		if column && n.Role == fluidui.AccessibilityColumnHeader && n.ColumnIndex == int(index) {
			return path, nil
		}
	}
	return "", nil
}
func (o *tableObject) GetColumnHeader(column int32) (reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	path, err := o.header(column, true)
	if path == "" {
		return nullReference, err
	}
	return o.a.ref(path), err
}
func (o *tableObject) GetRowHeader(row int32) (reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	_, err := o.header(row, false)
	return nullReference, err
}
func (o *tableObject) GetRowDescription(row int32) (string, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	_, err := o.header(row, false)
	return "", err
}
func (o *tableObject) GetColumnDescription(column int32) (string, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	path, err := o.header(column, true)
	return o.a.entries[path].node.Name, err
}
func (o *tableObject) GetRowExtentAt(row, column int32) (int32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	path, err := o.cell(row, column)
	if path == "" {
		return 0, err
	}
	return 1, nil
}
func (o *tableObject) GetColumnExtentAt(row, column int32) (int32, *dbus.Error) {
	return o.GetRowExtentAt(row, column)
}
func (o *tableObject) GetSelectedRows() ([]int32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return nil, err
	}
	var result []int32
	for _, path := range e.children {
		n := o.a.entries[path].node
		if n.Role == fluidui.AccessibilityRow && n.Selected == fluidui.AccessibilityTrue {
			result = append(result, int32(n.RowIndex))
		}
	}
	return result, nil
}
func (o *tableObject) GetSelectedColumns() ([]int32, *dbus.Error) { return []int32{}, nil }
func (o *tableObject) IsRowSelected(row int32) (bool, *dbus.Error) {
	rows, err := o.GetSelectedRows()
	return slices.Contains(rows, row), err
}
func (o *tableObject) IsColumnSelected(column int32) (bool, *dbus.Error) {
	_, err := o.GetColumnHeader(column)
	return false, err
}
func (o *tableObject) IsSelected(row, column int32) (bool, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	path, err := o.cell(row, column)
	return o.a.entries[path].node.Selected == fluidui.AccessibilityTrue, err
}
func (o *tableObject) AddRowSelection(row int32) (bool, *dbus.Error) {
	o.a.mu.RLock()
	e, err := o.a.lookup(o.path)
	path := dbus.ObjectPath("")
	if err == nil {
		for _, child := range e.children {
			n := o.a.entries[child].node
			if n.Role == fluidui.AccessibilityRow && n.RowIndex == int(row) {
				path = child
				break
			}
		}
	}
	o.a.mu.RUnlock()
	if err != nil {
		return false, err
	}
	if path == "" {
		return false, nil
	}
	return o.a.enqueueRequest(path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySelect})
}
func (o *tableObject) AddColumnSelection(int32) (bool, *dbus.Error)    { return false, nil }
func (o *tableObject) RemoveRowSelection(int32) (bool, *dbus.Error)    { return false, nil }
func (o *tableObject) RemoveColumnSelection(int32) (bool, *dbus.Error) { return false, nil }
func (o *tableObject) GetRowColumnExtentsAtIndex(index int32) (bool, int32, int32, int32, int32, bool, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	n, err := o.at(index)
	if err != nil {
		return false, 0, 0, 0, 0, false, err
	}
	return n.Role == fluidui.AccessibilityCell, int32(n.RowIndex), int32(n.ColumnIndex), 1, 1, n.Selected == fluidui.AccessibilityTrue, nil
}
func (o *tableCellObject) GetRowColumnSpan() (bool, int32, int32, int32, int32, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return false, 0, 0, 0, 0, err
	}
	return true, int32(e.node.RowIndex), int32(e.node.ColumnIndex), 1, 1, nil
}
func (o *tableCellObject) GetColumnHeaderCells() ([]reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return nil, err
	}
	table := o.a.tableParent(o.path)
	var result []reference
	for _, path := range o.a.entries[table].children {
		n := o.a.entries[path].node
		if n.Role == fluidui.AccessibilityColumnHeader && n.ColumnIndex == e.node.ColumnIndex {
			result = append(result, o.a.ref(path))
		}
	}
	return result, nil
}
func (o *tableCellObject) GetRowHeaderCells() ([]reference, *dbus.Error) { return []reference{}, nil }
