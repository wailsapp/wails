package fluidui

import "fmt"

type dataGridTransferState struct {
	state               DataGridState
	columns             []DataGridColumnLayout
	cursor, focusColumn int
	editRow, editColumn string
}

func (g *DataGrid) CaptureComponentState() (any, error) {
	state := dataGridTransferState{state: g.State(), columns: g.ColumnLayout(), cursor: g.cursor, focusColumn: g.focusCol}
	if g.editing != nil {
		state.editRow, state.editColumn = g.editing.rowID, g.editing.columnID
	}
	return state, nil
}

func (g *DataGrid) RestoreComponentState(value any) error {
	state, ok := value.(dataGridTransferState)
	if !ok {
		return fmt.Errorf("invalid data grid state")
	}
	g.SetColumnLayout(state.columns)
	g.SetFilter(state.state.Filter)
	g.SetSort(state.state.SortColumn, state.state.Descending)
	g.SetPageSize(state.state.PageSize)
	g.SetPage(state.state.Page)
	g.Select(state.state.Selected)
	g.cursor, g.focusCol = state.cursor, state.focusColumn
	if state.editRow != "" {
		return g.editCell(state.editRow, state.editColumn, false)
	}
	return nil
}
