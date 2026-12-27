package datalogic

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const productFile = `{"version": 1, "name": "Product", "table": "product", "fields": [
  {"id": "id", "name": "ID", "type": "string", "key": true},
  {"id": "title", "name": "Title", "type": "string"},
  {"id": "unit_price", "name": "UnitPrice", "type": "float64"},
  {"id": "qty", "name": "Qty", "type": "int"}],
  "computed": [{"id": "value", "name": "Value", "expr": "qty * unit_price"}]}`

// sourceView is a view with one data-source over the product file, with props.
func sourceView(t *testing.T, props string) *viewdoc.Project {
	t.Helper()
	var project viewdoc.Project
	err := json.Unmarshal([]byte(`{"version": 1, "name": "Shop", "windows": [{"id": "main", "name": "Main", "title": "Shop", "width": 400, "height": 300,
	  "root": {"id": "page", "type": "page", "children": [{"id": "products", "type": "data-source", "props": `+props+`}]}}]}`), &project)
	if err != nil {
		t.Fatal(err)
	}
	return &project
}

var productData = fstest.MapFS{"data/product.data.json": {Data: []byte(productFile)}}

func sourceProblems(t *testing.T, project *viewdoc.Project) []viewdoc.Problem {
	t.Helper()
	var found []viewdoc.Problem
	for _, p := range viewdoc.CheckDesign(project, viewdoc.DesignOptions{Views: true, Data: productData}) {
		if strings.HasPrefix(p.Code, "data-source.") {
			found = append(found, p)
		}
	}
	return found
}

// A data-source whose order or where names no field used to open its window empty,
// and nothing said why until then. The design checks read them as the application
// connects the data-source, so the Problems panel and wails3 edit check say so, and
// offer the field a misspelling most likely meant.
func TestADataSourceThatCannotBeArrangedIsAProblemWithAFix(t *testing.T) {
	project := sourceView(t, `{"object": "product", "order": "-titel, qty", "where": "unitprice > 2 and qty > 0"}`)
	found := sourceProblems(t, project)
	if len(found) != 2 {
		t.Fatalf("found %+v, want the order and the where", found)
	}
	order, where := found[0], found[1]
	if order.Code != CodeSourceOrder || order.Property != "order" || order.Severity != viewdoc.SeverityError || order.Group != viewdoc.GroupDatabase ||
		!strings.Contains(order.Message, "cannot be ordered by titel") || !strings.Contains(order.Message, "It has id, title, unitPrice, qty, value") {
		t.Fatalf("the order's problem is %+v", order)
	}
	if where.Code != CodeSourceWhere || where.Property != "where" || !strings.Contains(where.Message, `unknown name "unitprice"`) {
		t.Fatalf("the where's problem is %+v", where)
	}
	if len(order.Fixes) != 1 || order.Fixes[0].Title != "Order by title" || len(where.Fixes) != 1 || where.Fixes[0].Title != "Read unitPrice" {
		t.Fatalf("the fixes are %+v and %+v", order.Fixes, where.Fixes)
	}
	options := viewdoc.DesignOptions{Views: true, Data: productData}
	fixed, _, err := viewdoc.ApplyFix(project, options, viewdoc.FixRequest{Problem: order.ID, Fix: FixSourceName})
	if err == nil {
		fixed, _, err = viewdoc.ApplyFix(fixed, options, viewdoc.FixRequest{Problem: sourceProblems(t, fixed)[0].ID, Fix: FixSourceName})
	}
	if err != nil {
		t.Fatal(err)
	}
	props := viewdoc.NodeProps(fixed.Windows[0].Root.Children[0])
	if props["order"] != "-title, qty" || props["where"] != "unitPrice > 2 and qty > 0" {
		t.Fatalf("the fixes left order %q and where %q", props["order"], props["where"])
	}
	if left := sourceProblems(t, fixed); len(left) != 0 {
		t.Fatalf("after the fixes: %+v", left)
	}
	// What the data file has passes, and a name nothing is near has no fix.
	if found := sourceProblems(t, sourceView(t, `{"object": "product", "order": "value, -title", "where": "value > 10"}`)); len(found) != 0 {
		t.Fatalf("a good data-source is a problem: %+v", found)
	}
	if found := sourceProblems(t, sourceView(t, `{"object": "product", "where": "colour = 'red'"}`)); len(found) != 1 || len(found[0].Fixes) != 0 {
		t.Fatalf("a where with no near name gave %+v", found)
	}
	// Without the data folder, as a check of the view alone, nothing is said.
	if found := viewdoc.CheckDesign(project, viewdoc.DesignOptions{Views: true}); len(found) != 0 {
		for _, p := range found {
			if strings.HasPrefix(p.Code, "data-source.") {
				t.Fatalf("a check with no data folder reported %+v", p)
			}
		}
	}
}

const stockFile = `{"version": 1, "name": "Stock", "table": "stock", "fields": [
  {"id": "id", "name": "ID", "type": "string", "key": true},
  {"id": "code", "name": "Code", "type": "string", "unique": true, "maxLength": 4},
  {"id": "size", "name": "Size", "type": "string", "choices": ["Small", "Large"]},
  {"id": "qty", "name": "Qty", "type": "int", "min": 0, "max": 50}],
  "samples": [{"code": "A1", "size": "Small", "qty": 3}, {"code": "A1", "size": "Large", "qty": 4},
    {"code": "B2", "size": "Medium", "qty": 5}, {"code": "TOOLONG", "qty": 1}, {"code": "C3", "qty": 80}]}`

func stockProblems(t *testing.T, nodes string) []viewdoc.Problem {
	t.Helper()
	var project viewdoc.Project
	err := json.Unmarshal([]byte(`{"version": 1, "name": "Stock", "windows": [{"id": "main", "name": "Main", "title": "Stock", "width": 400, "height": 300,
	  "root": {"id": "page", "type": "page", "children": [{"id": "stock", "type": "data-source", "props": {"object": "stock", "name": "items"}}, `+nodes+`]}}]}`), &project)
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"data/stock.data.json": {Data: []byte(stockFile)}}
	var found []viewdoc.Problem
	for _, p := range viewdoc.CheckDesign(&project, viewdoc.DesignOptions{Views: true, Data: files}) {
		if p.Code == CodeSourceSamples || p.Code == CodeSliderBounds {
			found = append(found, p)
		}
	}
	return found
}

// A sample that breaks its field's choices, bounds or length, or repeats a unique
// value, shows on the canvas as no record of the app could: each is a warning.
func TestASampleTheAppWouldRefuseIsAWarning(t *testing.T) {
	var messages []string
	for _, p := range stockProblems(t, `{"id": "note", "type": "text"}`) {
		if p.Code != CodeSourceSamples || p.Severity != viewdoc.SeverityWarning || p.Node != "stock" {
			t.Errorf("unexpected %+v", p)
		}
		messages = append(messages, p.Message)
	}
	got := strings.Join(messages, "\n")
	for _, want := range []string{
		`samples 1 and 2 have the same Code, "A1", which must be unique`,
		`sample 3's Size must be one of Small or Large`,
		`sample 4's Code must be at most 4 characters`,
		`sample 5's Qty must be 50 or less`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the warnings lack %q:\n%s", want, got)
		}
	}
	if len(messages) != 4 {
		t.Errorf("%d warnings, want 4:\n%s", len(messages), got)
	}
}

// A slider bound to a number field that can go below its min, above its max, or to
// fractions of an int lets someone choose what Save refuses: each is a warning, and
// the field's bound is the fix.
func TestASliderThatGoesWhereItsFieldCannotIsAWarning(t *testing.T) {
	slider := `{"id": "qty", "type": "slider", "props": %s, "bindings": {"value": {"source": "items.current.qty", "mode": "twoWay"}}}`
	found := stockProblems(t, fmt.Sprintf(slider, `{"min": -5, "max": 100, "step": 0.5}`))
	byProperty := map[string]viewdoc.Problem{}
	for _, p := range found {
		if p.Code == CodeSliderBounds {
			byProperty[p.Property] = p
		}
	}
	if len(byProperty) != 3 || !strings.Contains(byProperty["min"].Message, "goes down to -5, and Qty must be 0 or more") ||
		!strings.Contains(byProperty["max"].Message, "goes up to 100, and Qty must be 50 or less") || !strings.Contains(byProperty["step"].Message, "fractions") {
		t.Fatalf("the slider's warnings are %+v", byProperty)
	}
	if fixes := byProperty["max"].Fixes; len(fixes) != 1 || fixes[0].Title != "Use Qty's max, 50" {
		t.Fatalf("the max's fixes are %+v", fixes)
	}
	for _, p := range stockProblems(t, fmt.Sprintf(slider, `{"min": 0, "max": 50, "step": 1}`)) {
		if p.Code == CodeSliderBounds {
			t.Fatalf("a slider within its field is %+v", p)
		}
	}
}

const choreFile = `{"version": 1, "name": "Chore", "table": "chore", "fields": [
  {"id": "id", "name": "ID", "type": "string", "key": true},
  {"id": "title", "name": "Title", "type": "string"},
  {"id": "urgent", "name": "Urgent", "type": "bool"},
  {"id": "last_done", "name": "LastDone", "type": "time"}],
  "computed": [{"id": "idle", "name": "Idle", "expr": "days(last_done, now.date)"}]}`

// A where that reads a date through days(…) drops, or keeps, every record with no
// date without saying so. The note says which, and its fix says it in the where
// (last_done and (…), or not last_done or (…)) without changing what it keeps: through
// a computed value too, and under or, not, = and !=. A guarded where, the fix's own
// included, is not noted.
func TestAWhereThatReadsADateUnguardedIsNotedWithAGuard(t *testing.T) {
	files := fstest.MapFS{"data/chore.data.json": {Data: []byte(choreFile)}}
	check := func(where string) []viewdoc.Problem {
		t.Helper()
		var project viewdoc.Project
		props, _ := json.Marshal(map[string]any{"object": "chore", "where": where})
		if err := json.Unmarshal([]byte(`{"version": 1, "name": "Chores", "windows": [{"id": "main", "name": "Main", "title": "Chores", "width": 400, "height": 300,
		  "root": {"id": "page", "type": "page", "children": [{"id": "chores", "type": "data-source", "props": `+string(props)+`}]}}]}`), &project); err != nil {
			t.Fatal(err)
		}
		var found []viewdoc.Problem
		for _, p := range viewdoc.CheckDesign(&project, viewdoc.DesignOptions{Views: true, Data: files}) {
			if p.Code == CodeUnguardedDate {
				found = append(found, p)
			}
		}
		return found
	}
	for where, fixed := range map[string]string{
		"days(last_done, now.date) > 30":          "last_done and (days(last_done, now.date) > 30)",
		"idle > 30":                               "last_done and (idle > 30)",
		"urgent or days(last_done, now.date) = 3": "",
		"days(last_done, now.date) != 3":          "not last_done or (days(last_done, now.date) != 3)",
		"not (idle < 7)":                          "not last_done or (not (idle < 7))",
	} {
		found := check(where)
		if len(found) != 1 || found[0].Severity != viewdoc.SeverityInfo || !strings.Contains(found[0].Message, "Last done through days(…)") {
			t.Errorf("%s: noted %+v", where, found)
			continue
		}
		switch {
		case fixed == "" && len(found[0].Fixes) != 0:
			t.Errorf("%s: a where the rest decides has the fix %+v", where, found[0].Fixes)
		case fixed != "" && (len(found[0].Fixes) != 1 || found[0].Fixes[0].ID != FixGuardDate):
			t.Errorf("%s: fixes %+v", where, found[0].Fixes)
		case fixed != "":
			if left := check(fixed); len(left) != 0 {
				t.Errorf("%s: the fix's %q is noted again: %+v", where, fixed, left)
			}
		}
	}
	for _, where := range []string{"last_done and days(last_done, now.date) > 30", "not last_done or idle > 30", "urgent", "title = 'Bins'"} {
		if found := check(where); len(found) != 0 {
			t.Errorf("%s is noted: %+v", where, found)
		}
	}
}

// tableView is sourceView with a table of columns bound to the products' rows.
func tableView(t *testing.T, columns string) *viewdoc.Project {
	t.Helper()
	var project viewdoc.Project
	err := json.Unmarshal([]byte(`{"version": 1, "name": "Shop", "windows": [{"id": "main", "name": "Main", "title": "Shop", "width": 400, "height": 300,
	  "root": {"id": "page", "type": "page", "children": [{"id": "products", "type": "data-source", "props": {"object": "product"}},
	    {"id": "grid", "type": "table", "props": {"columns": `+columns+`}, "bindings": {"rows": {"mode": "oneWay", "source": "products.rows"}}}]}}]}`), &project)
	if err != nil {
		t.Fatal(err)
	}
	return &project
}

func columnProblems(t *testing.T, project *viewdoc.Project) []viewdoc.Problem {
	t.Helper()
	var found []viewdoc.Problem
	for _, p := range viewdoc.CheckDesign(project, viewdoc.DesignOptions{Views: true, Data: productData}) {
		if p.Code == CodeTableColumn {
			found = append(found, p)
		}
	}
	return found
}

// A table column whose heading names no field passed the design checks: the canvas
// showed it empty and only the running app, refusing the view, said why. The design
// checks read the columns against the data file, so the Problems panel and wails3
// edit check say so, and offer the field a misspelling most likely meant.
func TestATableColumnNamingNoFieldIsAProblemWithAFix(t *testing.T) {
	project := tableView(t, `["Titel", "Unit price", "Quantity", "Value", "Colour"]`)
	found := columnProblems(t, project)
	if len(found) != 3 {
		t.Fatalf("found %+v, want Titel, Quantity and Colour", found)
	}
	titel, quantity, colour := found[0], found[1], found[2]
	if titel.Node != "grid" || titel.Property != "columns" || titel.Severity != viewdoc.SeverityError || titel.Group != viewdoc.GroupDatabase ||
		!strings.Contains(titel.Message, `Column "Titel" shows the field titel`) || !strings.Contains(titel.Message, "It has id, title, unitPrice, qty, value") {
		t.Fatalf("Titel's problem is %+v", titel)
	}
	if len(titel.Fixes) != 1 || titel.Fixes[0].Title != "Show title" || len(quantity.Fixes) != 0 || len(colour.Fixes) != 0 {
		t.Fatalf("the fixes are %+v, %+v and %+v", titel.Fixes, quantity.Fixes, colour.Fixes)
	}
	fixed, _, err := viewdoc.ApplyFix(project, viewdoc.DesignOptions{Views: true, Data: productData}, viewdoc.FixRequest{Problem: titel.ID, Fix: FixColumnField})
	if err != nil {
		t.Fatal(err)
	}
	if columns := viewdoc.RenderList(viewdoc.NodeProps(fixed.Windows[0].Root.Children[1])["columns"]); strings.Join(columns, "|") != "Title|Unit price|Quantity|Value|Colour" {
		t.Fatalf("the fix left the columns %q", columns)
	}
	if left := columnProblems(t, fixed); len(left) != 2 {
		t.Fatalf("after the fix: %+v", left)
	}
	// A field is read in any case, as the app reads it, and a two-word field's fix
	// gives it a heading in words.
	if found := columnProblems(t, tableView(t, `["ID", "Unit Price", "QTY", "value"]`)); len(found) != 0 {
		t.Fatalf("good columns are a problem: %+v", found)
	}
	found = columnProblems(t, tableView(t, `["Unit prise"]`))
	if len(found) != 1 || len(found[0].Fixes) != 1 {
		t.Fatalf("Unit prise gave %+v", found)
	}
	fixed, _, err = viewdoc.ApplyFix(tableView(t, `["Unit prise"]`), viewdoc.DesignOptions{Views: true, Data: productData}, viewdoc.FixRequest{Problem: found[0].ID, Fix: FixColumnField})
	if err != nil {
		t.Fatal(err)
	}
	if columns := viewdoc.RenderList(viewdoc.NodeProps(fixed.Windows[0].Root.Children[1])["columns"]); len(columns) != 1 || columns[0] != "Unit price" {
		t.Fatalf("the fix gave %q", columns)
	}
	// Two misspelt columns of one table are two problems, each fixed by its own ID.
	two := tableView(t, `["Titel", "Unit prise"]`)
	found = columnProblems(t, two)
	if len(found) != 2 || found[0].ID == found[1].ID {
		t.Fatalf("two misspelt columns gave %+v", found)
	}
	fixed, _, err = viewdoc.ApplyFix(two, viewdoc.DesignOptions{Views: true, Data: productData}, viewdoc.FixRequest{Problem: found[1].ID, Fix: FixColumnField})
	if err != nil {
		t.Fatal(err)
	}
	if columns := viewdoc.RenderList(viewdoc.NodeProps(fixed.Windows[0].Root.Children[1])["columns"]); strings.Join(columns, "|") != "Titel|Unit price" {
		t.Fatalf("the second column's fix gave %q", columns)
	}
	// Without the data folder, or with the table bound to no data-source, nothing.
	if found := viewdoc.CheckDesign(project, viewdoc.DesignOptions{Views: true}); slices.ContainsFunc(found, func(p viewdoc.Problem) bool { return p.Code == CodeTableColumn }) {
		t.Fatalf("a check of the view alone gave %+v", found)
	}
}
