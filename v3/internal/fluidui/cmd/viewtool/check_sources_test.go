package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

// wails3 edit check reads a data-source's order and where as the application connects
// it: one that names no field fails the check, where it used to pass and open the
// window empty.
func TestCheckFailsADataSourceWhoseWhereCannotRun(t *testing.T) {
	object := `{"version": 1, "name": "Product", "table": "product", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "qty", "name": "Qty", "type": "int"}]}`
	files := func(props string) fstest.MapFS {
		return fstest.MapFS{
			"a.view.json":            viewFile(`{"id": "products", "type": "data-source", "props": ` + props + `}`),
			"data/product.data.json": {Data: []byte(object)},
		}
	}
	// Outside a module the check also says the data files have no Go yet, which is
	// not what this is about.
	if err := runCheck(files(`{"object": "product", "order": "-qty", "where": "qty > 0"}`), false); err != nil && strings.Contains(err.Error(), "data-source") {
		t.Fatalf("a good data-source fails the check: %v", err)
	}
	err := runCheck(files(`{"object": "product", "where": "quantity > 0"}`), false)
	if err == nil || !strings.Contains(err.Error(), "a.view.json node products property where") || !strings.Contains(err.Error(), `unknown name "quantity"`) {
		t.Fatalf("a where naming no field gave %v", err)
	}
}

// wails3 edit check reads a table's columns against its data-source's data file: a
// column naming no field fails the check, where it used to pass and the app refused
// the view.
func TestCheckFailsATableColumnThatNamesNoField(t *testing.T) {
	object := `{"version": 1, "name": "Product", "table": "product", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "qty", "name": "Qty", "type": "int"}]}`
	files := func(columns string) fstest.MapFS {
		return fstest.MapFS{
			"a.view.json": viewFile(`{"id": "products", "type": "data-source", "props": {"object": "product"}},
			  {"id": "grid", "type": "table", "props": {"columns": ` + columns + `}, "bindings": {"rows": {"mode": "oneWay", "source": "products.rows"}}}`),
			"data/product.data.json": {Data: []byte(object)},
		}
	}
	if err := runCheck(files(`["ID", "Qty"]`), false); err != nil && strings.Contains(err.Error(), "Column") {
		t.Fatalf("good columns fail the check: %v", err)
	}
	err := runCheck(files(`["ID", "Qyt"]`), false)
	if err == nil || !strings.Contains(err.Error(), "a.view.json node grid property columns") || !strings.Contains(err.Error(), `Column "Qyt" shows the field qyt`) {
		t.Fatalf("a column naming no field gave %v", err)
	}
}
