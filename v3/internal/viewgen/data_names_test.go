package viewgen

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// linesView names the fields of a line in every place a view can, and has a list of
// another object's rows that names the same fields, which a rename leaves alone. Its
// layout is a person's, and stays.
const linesView = `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "line", "name": "lines", "order": "-qty,  name", "where": "qty > 0 and name != 'qty'"}},
	{"id": "other", "type": "data-source", "props": {"object": "order", "name": "orders", "order": "qty"}},
	{"id": "table", "type": "table",
	 "props": {"columns": ["Name", "Qty", "Unit price"], "sortBy": "qty", "filterBy": "Qty", "where": "row.qty >= 1 and round(price) > 0",
	           "columnFormats": "{\"qty\": \"number\",   \"price\": \"currency\"}",
	           "highlight": [{"where": "qty = 0", "tone": "danger", "label": "Out of qty"}],
	           "rowActionsSet": {"more": {"qty": "qty + 1"}}, "rowActionsShowWhen": {"more": "qty < 10"}},
	 "bindings": {"rows": {"source": "lines.rows", "mode": "oneWay"}}},
	{"id": "list", "type": "list", "props": {"itemColumn": "qty", "rowKey": "id"},
	 "bindings": {"rows": {"source": "lines.rows", "mode": "oneWay"}},
	 "children": [{"id": "row", "type": "text", "props": {"text": "{row.qty} of {row.name}"}}]},
	{"id": "stat", "type": "stat", "props": {"aggregate": "sum", "column": "qty", "expression": "qty * price", "where": "qty > 1"},
	 "bindings": {"rows": {"source": "lines.rows", "mode": "oneWay"}}},
	{"id": "chart", "type": "chart", "props": {"x": "name", "series": [{"label": "Qty", "aggregate": "sum", "column": "qty", "where": "qty > 0"}, {"label": "Value", "aggregate": "sum", "expression": "qty * price"}]},
	 "bindings": {"rows": {"source": "lines.rows", "mode": "oneWay"}}},
	{"id": "qty", "type": "input", "bindings": {"value": {"source": "lines.current.qty", "mode": "twoWay"}}},
	{"id": "pick", "type": "select", "bindings": {"options": {"source": "lines.choices.qty", "mode": "oneWay"}}},
	{"id": "orders", "type": "table", "props": {"columns": ["Qty"], "sortBy": "qty", "where": "qty > 0"},
	 "bindings": {"rows": {"source": "orders.rows", "mode": "oneWay"}},
	 "children": [{"id": "order", "type": "text", "props": {"text": "{row.qty}"}}]}
]}}]}`

// lineProject is a project with a line, which has a computed value and rules, an
// order, whose rule makes lines, and linesView.
func lineProject(t *testing.T) string {
	t.Helper()
	dir := dataProject(t)
	if _, err := NewObject(dir, "line", []FieldSpec{{Name: "Name", Type: "string"}, {Name: "Qty", Type: "int"}, {Name: "Price", Type: "float64"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewObject(dir, "order", []FieldSpec{{Name: "Qty", Type: "int"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateObject(dir, "line", func(object *dataobject.Object) error {
		object.Rules = []dataobject.Rule{{ID: "start", On: []string{"create"},
			Conditions: []json.RawMessage{json.RawMessage(`{"type": "equals", "left": "${event.qty}", "right": "0"}`)},
			Actions: []json.RawMessage{
				json.RawMessage(`{"type": "record.set", "params": {"field": "Qty", "value": "1"}}`),
				json.RawMessage(`{"type": "record.refuse", "params": {"field": "name", "message": "No name"}}`),
			}}}
		return ApplyComputed(object, "Total", "qty * price", nil)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateObject(dir, "order", func(object *dataobject.Object) error {
		object.Rules = []dataobject.Rule{{ID: "line", On: []string{"create"}, Actions: []json.RawMessage{
			json.RawMessage(`{"type": "record.create", "params": {"object": "line", "values": {"qty": "${event.qty}", "name": "From an order"}}}`),
		}}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "lines.view.json"), linesView)
	return dir
}

func TestARenameFollowsEveryPlaceAViewNamesTheField(t *testing.T) {
	dir := lineProject(t)
	change, err := RenameField(dir, "line", "Qty", "Quantity")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(change.Files, "lines.view.json") || len(change.Problems) != 0 {
		t.Fatal(change.Files, change.Problems)
	}
	view := readText(t, filepath.Join(dir, "lines.view.json"))
	for _, want := range []string{
		`"order": "-quantity,  name"`, `"where": "quantity > 0 and name != 'qty'"`,
		`"columns": ["Name", "Quantity", "Unit price"]`, `"sortBy": "quantity", "filterBy": "Quantity"`,
		`"where": "row.quantity >= 1 and round(price) > 0"`,
		`"columnFormats": "{\"quantity\": \"number\",   \"price\": \"currency\"}"`,
		`[{"where": "quantity = 0", "tone": "danger", "label": "Out of qty"}]`,
		`"rowActionsSet": {"more": {"quantity": "quantity + 1"}}, "rowActionsShowWhen": {"more": "quantity < 10"}`,
		`"itemColumn": "quantity", "rowKey": "id"`, `"text": "{row.quantity} of {row.name}"`,
		`"column": "quantity", "expression": "quantity * price", "where": "quantity > 1"`,
		`{"label": "Qty", "aggregate": "sum", "column": "quantity", "where": "quantity > 0"}, {"label": "Value", "aggregate": "sum", "expression": "quantity * price"}`,
		`"lines.current.quantity"`, `"lines.choices.quantity"`,
		// The order's own, which are another object's fields.
		`"props": {"object": "order", "name": "orders", "order": "qty"}`,
		`"props": {"columns": ["Qty"], "sortBy": "qty", "where": "qty > 0"}`, `"text": "{row.qty}"`,
	} {
		if !strings.Contains(view, want) {
			t.Errorf("%s not in the view", want)
		}
	}
	if t.Failed() {
		t.Log(view)
	}
	object, err := LoadObject(dir, "line")
	if err != nil {
		t.Fatal(err)
	}
	if field, _ := object.Field("Quantity"); field.ID != "qty" {
		t.Fatal(*field)
	}
	// The computed value reads the field by its ID, which stays.
	if object.Computed[0].Expr != "qty * price" {
		t.Fatal(object.Computed[0].Expr)
	}
	// The views still compile, against the renamed field.
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
}

func TestARenameFollowsIntoTheRulesThatNameTheField(t *testing.T) {
	dir := lineProject(t)
	change, err := RenameField(dir, "line", "Qty", "Quantity")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(change.Files, "data/order.data.json") {
		t.Fatal(change.Files)
	}
	line := readText(t, filepath.Join(dir, "data", "line.data.json"))
	// A rule that names the field by its Go name keeps naming it so; ${event.qty} is
	// the ID, which stays.
	if !strings.Contains(line, `"field": "Quantity"`) || !strings.Contains(line, `"${event.qty}"`) || !strings.Contains(line, `"field": "name"`) {
		t.Fatal(line)
	}
	order := readText(t, filepath.Join(dir, "data", "order.data.json"))
	if !strings.Contains(order, `"quantity": "${event.qty}"`) || !strings.Contains(order, `"name": "From an order"`) {
		t.Fatal(order)
	}
	// Renaming name follows the refusal's view spelling.
	if _, err := RenameField(dir, "line", "name", "Title"); err != nil {
		t.Fatal(err)
	}
	if line := readText(t, filepath.Join(dir, "data", "line.data.json")); !strings.Contains(line, `"field": "title"`) {
		t.Fatal(line)
	}
	if order := readText(t, filepath.Join(dir, "data", "order.data.json")); !strings.Contains(order, `"title": "From an order"`) {
		t.Fatal(order)
	}
}

func TestRemovingAFieldNamesEveryPlaceThatUsesIt(t *testing.T) {
	dir := lineProject(t)
	object, err := LoadObject(dir, "line")
	if err != nil {
		t.Fatal(err)
	}
	uses, err := NameUses(dir, object, "Qty")
	if err != nil {
		t.Fatal(err)
	}
	var places []string
	for _, use := range uses {
		places = append(places, use.String())
	}
	for _, want := range []string{
		"lines.view.json (data, order)", "lines.view.json (data, where)", "lines.view.json (table, columns)",
		"lines.view.json (table, columnFormats)", "lines.view.json (table, highlight.where)", "lines.view.json (table, rowActionsSet)",
		"lines.view.json (table, rowActionsShowWhen)", "lines.view.json (list, itemColumn)", "lines.view.json (row, text)",
		"lines.view.json (stat, expression)", "lines.view.json (chart, series.column)", "lines.view.json (chart, series.expression)",
		"lines.view.json (qty, bindings.value)", "lines.view.json (pick, bindings.options)",
		"data/line.data.json (computed Total, expr)", "data/line.data.json (rule start, action 1 (record.set) field)",
		"data/line.data.json (rule start, condition 1)", "data/order.data.json (rule line, action 1 (record.create) values)",
	} {
		if !slices.Contains(places, want) {
			t.Errorf("%s is not among the uses", want)
		}
	}
	for _, place := range places {
		if strings.Contains(place, "orders") || strings.Contains(place, "(other,") || strings.Contains(place, "(order,") {
			t.Errorf("%s is another object's", place)
		}
	}
	if t.Failed() {
		t.Log(strings.Join(places, "\n"))
	}
	_, err = RemoveField(dir, "line", "Qty", false, nil)
	var used *NameInUse
	if !errors.As(err, &used) || len(used.Uses) != len(uses) || !strings.Contains(err.Error(), "lines.view.json (data, order)") {
		t.Fatal(err)
	}
	// Force passes what a view shows, and not a data-source's order, which sync
	// needs, or what a computed value or a rule reads, which the application does.
	_, err = RemoveField(dir, "line", "Qty", true, nil)
	if !errors.As(err, &used) || strings.Contains(err.Error(), "(table,") || !strings.Contains(err.Error(), "computed Total") || !strings.Contains(err.Error(), "(data, order)") {
		t.Fatal(err)
	}
	if object, _ := LoadObject(dir, "line"); len(object.Retired) != 0 {
		t.Fatal("a refused removal removed the field")
	}
	// Price is read by a computed value and by the views' expressions alone.
	if _, err := RemoveComputed(dir, "line", "Total", false); err != nil {
		t.Fatal(err)
	}
	if _, err := RemoveField(dir, "line", "Price", false, nil); err == nil || !strings.Contains(err.Error(), "(stat, expression)") {
		t.Fatal(err)
	}
	change, err := RemoveField(dir, "line", "Price", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(change.Problems) == 0 || !strings.Contains(strings.Join(change.Problems, "\n"), "lines.view.json (stat, expression) still names Price") {
		t.Fatal(change.Problems)
	}
}

func TestARenamedComputedValueFollowsIntoTheViews(t *testing.T) {
	dir := lineProject(t)
	view := strings.Replace(linesView, `"columns": ["Name", "Qty", "Unit price"], "sortBy": "qty"`, `"columns": ["Name", "Total"], "sortBy": "total"`, 1)
	view = strings.Replace(view, `"order": "-qty,  name"`, `"order": "-total"`, 1)
	view = strings.Replace(view, `"where": "qty > 1"`, `"where": "total > 1"`, 1)
	put(t, filepath.Join(dir, "lines.view.json"), view)
	if _, err := RenameComputed(dir, "line", "Total", "Cost"); err != nil {
		t.Fatal(err)
	}
	got := readText(t, filepath.Join(dir, "lines.view.json"))
	for _, want := range []string{`"columns": ["Name", "Cost"], "sortBy": "cost"`, `"order": "-cost"`, `"where": "cost > 1"`} {
		if !strings.Contains(got, want) {
			t.Errorf("%s not in\n%s", want, got)
		}
	}
	object, err := LoadObject(dir, "line")
	if err != nil {
		t.Fatal(err)
	}
	if object.Computed[0].Name != "Cost" || object.Computed[0].ID != "total" {
		t.Fatal(object.Computed)
	}
	if _, err := RenameComputed(dir, "line", "Cost", "Qty"); err == nil || !strings.Contains(err.Error(), "already has a field") {
		t.Fatal(err)
	}
	if _, err := RemoveComputed(dir, "line", "Cost", false); err == nil || !strings.Contains(err.Error(), "lines.view.json (data, order)") {
		t.Fatal(err)
	}
	if _, err := RemoveComputed(dir, "line", "Cost", true); err == nil || !strings.Contains(err.Error(), "(data, order)") || strings.Contains(err.Error(), "(table,") {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "lines.view.json"), strings.Replace(got, `"order": "-cost"`, `"order": "name"`, 1))
	change, err := RemoveComputed(dir, "line", "Cost", true)
	if err != nil || !strings.Contains(strings.Join(change.Problems, "\n"), "lines.view.json (table, columns) still names Cost") {
		t.Fatal(change.Problems, err)
	}
}

func TestARenameKeepsTheRestOfTheFileAsItWas(t *testing.T) {
	dir := lineProject(t)
	before := readText(t, filepath.Join(dir, "lines.view.json"))
	if _, err := RenameField(dir, "line", "Qty", "Quantity"); err != nil {
		t.Fatal(err)
	}
	if _, err := RenameField(dir, "line", "Quantity", "Qty"); err != nil {
		t.Fatal(err)
	}
	// Back again, every byte is where it was, the order's fields and the text in
	// quotes included.
	if after := readText(t, filepath.Join(dir, "lines.view.json")); after != before {
		t.Fatalf("the view became\n%s", after)
	}
}

func TestEveryPropertyThatNamesAFieldIsKnown(t *testing.T) {
	// The properties of a node bound to rows that are not names of the row's fields.
	notNames := map[string]bool{
		"sortDesc": true, "filterOp": true, "filterValue": true, "filterValueFrom": true, "filterEmpty": true,
		"filterEmptyText": true, "searchBox": true, "rowLimit": true, "rowDelete": true, "rowEdit": true,
		"rowToggle": true, "rowActions": true, "aggregate": true, "format": true, "currency": true, "decimals": true,
		"bucket": true, "sort": true, "limit": true, "showTable": true, "emptyText": true, "groupByPeriod": true, "rowActionIcons": true,
	}
	for kind, props := range map[string][]string{
		"table": viewdoc.TableViewProps, "list": viewdoc.ListViewProps, "stat": viewdoc.StatViewProps, "chart": viewdoc.ChartViewProps,
	} {
		for _, prop := range props {
			known := slices.ContainsFunc(rowNameSites[kind], func(site nameSite) bool { return site.prop == prop })
			if known == notNames[prop] {
				t.Errorf("%s's %s: say whether it names fields, in rowNameSites or here", kind, prop)
			}
		}
	}
	// columns is a table's own, and not one an importer carries across.
	if !slices.ContainsFunc(rowNameSites["table"], func(site nameSite) bool { return site.prop == "columns" }) {
		t.Error("a table's columns name its fields")
	}
}

func TestAChangeThroughUpdateObjectIsFollowedAndChecked(t *testing.T) {
	dir := lineProject(t)
	change, err := UpdateObject(dir, "line", func(object *dataobject.Object) error {
		return object.RenameField("Qty", "Quantity")
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(change.Files, "lines.view.json") || !slices.Contains(change.Files, "data/order.data.json") {
		t.Fatal(change.Files)
	}
	if view := readText(t, filepath.Join(dir, "lines.view.json")); !strings.Contains(view, `"sortBy": "quantity", "filterBy": "Quantity"`) {
		t.Fatal(view)
	}
	before := readText(t, filepath.Join(dir, "data", "line.data.json"))
	_, err = UpdateObject(dir, "line", func(object *dataobject.Object) error {
		_, err := object.RetireField("Price")
		return err
	})
	var used *NameInUse
	if !errors.As(err, &used) || !strings.Contains(err.Error(), "(stat, expression)") {
		t.Fatal(err)
	}
	if after := readText(t, filepath.Join(dir, "data", "line.data.json")); after != before {
		t.Fatal("a refused change was written")
	}
}

func TestAnExpressionThatDoesNotParseIsLeftAndSaid(t *testing.T) {
	dir := lineProject(t)
	put(t, filepath.Join(dir, "lines.view.json"), strings.Replace(linesView, `"where": "qty > 1"`, `"where": "qty >"`, 1))
	change, err := RenameField(dir, "line", "Qty", "Quantity")
	if err != nil {
		t.Fatal(err)
	}
	if len(change.Problems) != 1 || !strings.Contains(change.Problems[0], "where in stat does not parse") || !strings.Contains(change.Problems[0], "quantity") {
		t.Fatal(change.Problems)
	}
	if view := readText(t, filepath.Join(dir, "lines.view.json")); !strings.Contains(view, `"where": "qty >"`) {
		t.Fatal(view)
	}
	object, _ := LoadObject(dir, "line")
	put(t, filepath.Join(dir, "lines.view.json"), `{"version": 1, "windows": [{"id": "main", "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "line", "name": "lines", "where": "price >"}}]}}]}`)
	if uses, err := NameUses(dir, object, "Price"); err != nil || !slices.ContainsFunc(uses, func(use Use) bool { return use.Property == "where" }) {
		t.Fatal(uses, err)
	}
}

func TestAFieldNamedAsAFunctionIsRenamedAndTheFunctionIsNot(t *testing.T) {
	dir := dataProject(t)
	if _, err := NewObject(dir, "sum", []FieldSpec{{Name: "Round", Type: "float64"}}); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "sums.view.json"), `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "data", "type": "data-source", "props": {"object": "sum", "name": "sums", "where": "round(round) > 'round'"}}]}}]}`)
	if _, err := RenameField(dir, "sum", "Round", "Whole"); err != nil {
		t.Fatal(err)
	}
	if view := readText(t, filepath.Join(dir, "sums.view.json")); !strings.Contains(view, `"where": "round(whole) > 'round'"`) {
		t.Fatal(view)
	}
}

func TestAViewSpellsAFieldAsTheViewsRead(t *testing.T) {
	for _, written := range []string{"Unit price", "unit_price", "unit-price", "unitPrice", "UnitPrice", "qty", "Qty", "ID", "id", "  spaced out  ", "HTTPCode"} {
		if got, want := viewSpelling(written), viewdoc.FieldOf(written); got != want {
			t.Errorf("%q: viewgen reads %q, and a view %q", written, got, want)
		}
	}
	for _, field := range []string{"unitPrice", "qty", "madeAt"} {
		if got := viewdoc.FieldOf(headingSpelling(field)); got != field {
			t.Errorf("%s's heading %q reads back as %q", field, headingSpelling(field), got)
		}
	}
}

// A reference's select is given its choices as options of the field's name, which a
// rename follows as it follows the value the select writes.
func TestARenameFollowsIntoAReferencesOptions(t *testing.T) {
	dir := dataProject(t)
	for _, object := range []struct{ file, field string }{{"student", "Name"}, {"course", "Title"}} {
		if _, err := NewObject(dir, object.file, []FieldSpec{{Name: object.field, Type: "string", Required: true}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := NewLink(dir, "enrolment", "student", "course"); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"enrolment", "student"} {
		if _, err := Scaffold(dir, file, "", false); err != nil {
			t.Fatal(err)
		}
	}
	students := readText(t, filepath.Join(dir, "students.view.json"))
	if _, err := RenameField(dir, "enrolment", "Student", "Learner"); err != nil {
		t.Fatal(err)
	}
	view := readText(t, filepath.Join(dir, "enrolments.view.json"))
	for _, want := range []string{`"enrolments.options.learner"`, `"enrolments.current.learner"`} {
		if !strings.Contains(view, want) {
			t.Errorf("%s not in the view", want)
		}
	}
	if strings.Contains(view, "enrolments.options.student") {
		t.Errorf("the select still has the student's options:\n%s", view)
	}
	// A student's view picks courses through the link, which is no field of a student.
	if after := readText(t, filepath.Join(dir, "students.view.json")); after != students {
		t.Errorf("the students' view became\n%s", after)
	}
	if _, err := Sync(dir); err != nil {
		t.Fatal(err)
	}
}

// {row.qty} in quotes in an expression is text the expression compares, which a rename
// leaves as it is while it follows the names the expression reads, and {row.qty} in a
// highlight's label is a field the label shows, which it follows.
func TestARenameLeavesRowTextQuotedInAnExpression(t *testing.T) {
	dir := lineProject(t)
	path := filepath.Join(dir, "quoted.view.json")
	put(t, path, `{"version": 1, "windows": [{"id": "main", "width": 400, "height": 300, "root": {"id": "root", "type": "page", "children": [
	{"id": "table", "type": "table",
	 "props": {"where": "qty > 0 and name != '{row.qty}'", "highlight": [{"where": "name = '{row.qty}'", "tone": "danger", "label": "{row.qty} left"}],
	           "rowActionsSet": {"more": {"name": "'{row.qty}'"}}, "rowActionsShowWhen": {"more": "name != '{row.qty}'"}},
	 "bindings": {"rows": {"source": "lines.rows", "mode": "oneWay"}}},
	{"id": "text", "type": "table", "props": {"highlight": "[{\"where\": \"qty = 0 or name = '{row.qty}'\", \"label\": \"{row.qty} left\"}]"},
	 "bindings": {"rows": {"source": "lines.rows", "mode": "oneWay"}}}
]}}]}`)
	if _, err := RenameField(dir, "line", "Qty", "Quantity"); err != nil {
		t.Fatal(err)
	}
	view := readText(t, path)
	for _, want := range []string{
		`"where": "quantity > 0 and name != '{row.qty}'"`,
		`[{"where": "name = '{row.qty}'", "tone": "danger", "label": "{row.quantity} left"}]`,
		`"rowActionsSet": {"more": {"name": "'{row.qty}'"}}, "rowActionsShowWhen": {"more": "name != '{row.qty}'"}`,
		`"highlight": "[{\"where\": \"quantity = 0 or name = '{row.qty}'\", \"label\": \"{row.quantity} left\"}]"`,
	} {
		if !strings.Contains(view, want) {
			t.Errorf("%s not in the view", want)
		}
	}
	if t.Failed() {
		t.Log(view)
	}
}
