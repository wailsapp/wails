package fluidui

import (
	"reflect"
	"testing"
)

func TestDataGridComponentStateRestoresPresentationAndDraft(t *testing.T) {
	source, grid := newGrid(t, 134, DataGridOptions{})
	grid.cols[1].Editor = DataGridTextEditor
	grid.SetSort("index", true)
	grid.SetPageSize(50)
	grid.Select("r72")
	grid.SetColumnLayout([]DataGridColumnLayout{{ID: "name", Width: 160}, {ID: "index", Width: 50}, {ID: "n", Width: 80}})
	if err := grid.EditCell("r72", "name"); err != nil {
		t.Fatal(err)
	}
	field := grid.editing.widgetID
	if err := source.SetSelection(field, 0, 100); err != nil {
		t.Fatal(err)
	}
	source.TextInput("unsaved cell")
	state, err := source.CaptureComponentState("grid")
	if err != nil {
		t.Fatal(err)
	}
	dest, copy := newGrid(t, 134, DataGridOptions{})
	copy.cols[1].Editor = DataGridTextEditor
	events := 0
	dest.OnEvent = func(Event) { events++ }
	if err := dest.RestoreComponentState("grid", state); err != nil {
		t.Fatal(err)
	}
	if events != 0 || dest.Focused() != "" {
		t.Fatal("restoration emitted actions or stole focus")
	}
	if !reflect.DeepEqual(copy.State(), grid.State()) || !reflect.DeepEqual(copy.ColumnLayout(), grid.ColumnLayout()) {
		t.Fatal("grid presentation was lost")
	}
	w, ok := dest.Lookup(field)
	if !ok || w.Text != "unsaved cell" {
		t.Fatal("in-progress cell draft was lost")
	}
	if !dest.Undo(field) || w.Text == "unsaved cell" {
		t.Fatal("cell editor history was lost")
	}
	if original, _ := source.Lookup(field); original.Text != "unsaved cell" {
		t.Fatal("destination mutated source cell")
	}
}
