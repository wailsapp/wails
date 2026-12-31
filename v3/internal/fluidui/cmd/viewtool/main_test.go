package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

func viewFile(nodes string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(`{"version": 1, "name": "T", "windows": [{"id": "main", "name": "M", "title": "T", "width": 300, "height": 200,
	  "root": {"id": "page", "type": "page", "children": [` + nodes + `]}}]}`)}
}

func TestCheckFailsOnlyOnErrors(t *testing.T) {
	warned := fstest.MapFS{"a.view.json": viewFile(`{"id": "send", "type": "button", "props": {"buttonType": "submit"}}`)}
	if err := runCheck(warned, false); err != nil {
		t.Fatalf("a warning failed the check: %q", err)
	}
	wrong := fstest.MapFS{"a.view.json": viewFile(`{"id": "send", "type": "button", "props": {"buttonType": "submit", "lable": "x"}}`)}
	err := runCheck(wrong, false)
	if err == nil {
		t.Fatal("an error passed the check")
	}
	for _, want := range []string{"a.view.json node send property lable: unknown property; did you mean label?", "warning: a.view.json node send property buttonType:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q lacks %q", err, want)
		}
	}
}

func TestCheckReadsComponentsNoViewUses(t *testing.T) {
	files := fstest.MapFS{"a.view.json": viewFile(``), "components/tile.component.json": {Data: []byte(`{"version": 1,
	  "root": {"id": "box", "type": "button", "props": {"lable": "x"}}}`)}}
	err := runCheck(files, false)
	if err == nil || !strings.Contains(err.Error(), "components/tile.component.json node box property lable") {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckGivesLineAndColumnForEveryKindOfFile(t *testing.T) {
	broken := []byte("{\n  \"version\": 1,\n  }\n")
	files := fstest.MapFS{"a.view.json": {Data: broken}, "components/tile.component.json": {Data: broken}, "themes/brand.theme.json": {Data: broken}}
	err := runCheck(files, false)
	if err == nil {
		t.Fatal("broken files passed")
	}
	if got := strings.Count(err.Error(), "line 3, column 3"); got < 3 {
		t.Fatalf("%d positions in %v", got, err)
	}
}

func TestCheckReportsUnknownKeysOnNodes(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json":                    viewFile(`{"id": "go", "type": "button", "prop": {"label": "x"}}`),
		"components/tile.component.json": {Data: []byte(`{"version": 1, "root": {"id": "box", "type": "row", "childern": []}}`)},
	}
	err := runCheck(files, false)
	if err == nil {
		t.Fatal("a misspelt node key passed")
	}
	for _, want := range []string{`a.view.json node go: "prop" is not a node key; did you mean props?`, `components/tile.component.json node box: "childern" is not a node key; did you mean children?`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q lacks %q", err, want)
		}
	}
}

func TestCheckWarnsAboutFileKeysWithoutFailing(t *testing.T) {
	data := `{"version": 1, "name": "T", "require": [], "windows": [{"id": "main", "name": "M", "title": "T", "width": 300, "height": 200, "titel": "x",
	  "root": {"id": "page", "type": "page"}}]}`
	if err := runCheck(fstest.MapFS{"a.view.json": {Data: []byte(data)}}, false); err != nil {
		t.Fatal(err)
	}
	page, err := view.LoadView(fstest.MapFS{"a.view.json": {Data: []byte(data)}}, "a.view.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, warning := range page.Warnings() {
		lines = append(lines, warning.String())
	}
	got := strings.Join(lines, "\n")
	for _, want := range []string{"did you mean requires?", `window "main": "titel" is not a window key; did you mean title?`} {
		if !strings.Contains(got, want) {
			t.Errorf("%q lacks %q", got, want)
		}
	}
}

func TestCheckNamesTheComponentOfAnUnknownBinding(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json":         viewFile(`{"id": "use", "type": "tile", "bindings": {"foo": {"source": "a.b", "mode": "oneWay"}}}`),
		"views.manifest.json": {Data: []byte(`{"version": 1, "properties": [{"name": "a.b", "type": "string"}]}`)},
		"components/tile.component.json": {Data: []byte(`{"version": 1, "props": [{"name": "caption"}],
		  "root": {"id": "box", "type": "row", "children": [{"id": "c", "type": "text", "props": {"text": "{caption}"}}]}}`)},
	}
	err := runCheck(files, false)
	want := `a.view.json node use property foo: component "tile" cannot bind this property; use one of caption, visible`
	if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "a row cannot bind") {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckListsProjectThemesForAnUnknownFamily(t *testing.T) {
	files := fstest.MapFS{
		"a.view.json": {Data: []byte(`{"version": 1, "name": "T", "theme": {"family": "ocen"}, "windows": [{"id": "main", "name": "M", "title": "T", "width": 300, "height": 200,
		  "root": {"id": "page", "type": "page"}}]}`)},
		"themes/ocean.theme.json": {Data: []byte(`{"extends": "borealis"}`)},
	}
	err := runCheck(files, false)
	if err == nil || !strings.Contains(err.Error(), "borealis, australis, ocean") || !strings.Contains(err.Error(), "did you mean ocean?") {
		t.Fatalf("err = %v", err)
	}
}

func TestListGivesEveryNameAToolNeeds(t *testing.T) {
	listed, err := listing(fstest.MapFS{"themes/ocean.theme.json": {Data: []byte(`{}`)},
		"components/tile.component.json": {Data: []byte(`{"version": 1, "props": [{"name": "enabled"}],
		  "root": {"id": "go", "type": "button", "props": {"label": "x", "enabled": "{enabled}"}}}`)}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { viewdoc.UseProjectComponents(nil) })
	icons, _ := listed["icons"].([]string)
	if len(icons) < 1000 || !slices.Contains(icons, "circle-plus") || !slices.Equal(icons, viewdoc.IconNames()) {
		t.Fatalf("%d icons", len(icons))
	}
	styles, _ := listed["styles"].([]string)
	if !slices.Equal(styles, viewdoc.StyleProperties()) || !slices.Contains(styles, "box-shadow") || !slices.Contains(styles, "overflow") {
		t.Fatalf("%v", styles)
	}
	if values, _ := listed["styleValues"].(map[string][]string); !slices.Contains(values["overflow"], "hidden") {
		t.Fatalf("%v", values)
	}
	if tokens, _ := listed["colorTokens"].([]viewdoc.ColorToken); !slices.ContainsFunc(tokens, func(token viewdoc.ColorToken) bool {
		return token.Token == "var(--w-surface-2)" && token.Theme == "muted"
	}) {
		t.Fatalf("%v", tokens)
	}
	if families, _ := listed["families"].([]string); !slices.Contains(families, "ocean") {
		t.Fatalf("%v", families)
	}
	components, _ := listed["components"].([]listedComponent)
	index := slices.IndexFunc(components, func(component listedComponent) bool { return component.Type == "tile" })
	if index < 0 {
		t.Fatal("tile is not listed")
	}
	tile := components[index]
	if tile.Props[0].Type != "bool" || tile.Bindings[0].Kind != "bool" {
		t.Fatalf("property %+v, binding %+v", tile.Props[0], tile.Bindings[0])
	}
}

// A data file's computed values and rules run as the application runs, so check reads
// them as it does, and the slice of a Constructor database app passes.
func TestCheckReadsDataFilesAsTheApplicationDoes(t *testing.T) {
	object := `{"version": 1, "name": "Product", "table": "product", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "qty", "name": "Qty", "type": "float64"}],
	  "computed": [{"id": "double", "name": "Double", "expr": %s}],
	  "rules": [{"id": "added", "on": ["create"], "actions": [%s]}]}`
	file := func(expression, action string) fstest.MapFS {
		return fstest.MapFS{"a.view.json": viewFile(``),
			"data/product.data.json": {Data: []byte(fmt.Sprintf(object, strconv.Quote(expression), action))}}
	}
	if found := checkData(file("qty * 2", `{"type": "notification.send", "params": {"title": "Added"}}`)); len(found) != 0 {
		t.Fatalf("a good data file failed: %v", found)
	}
	err := runCheck(file("quantity * 2", `{"type": "window.show"}`), false)
	for _, want := range []string{`data/product.data.json: product.data.json: computed Double: unknown name "quantity"`, `"window.show" cannot run on a write`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v lacks %q", err, want)
		}
	}
	// What a rule does is checked too, with the other data files: a set needs a
	// field, and a create an object there is.
	err = runCheck(file("qty * 2", `{"type": "record.set", "params": {"field": "colour", "value": 1}}`), false)
	if err == nil || !strings.Contains(err.Error(), `"colour" is not a field of Product`) {
		t.Errorf("a set of a missing field gave %v", err)
	}
	err = runCheck(file("qty * 2", `{"type": "record.create", "params": {"object": "audit", "values": {"note": "x"}}}`), false)
	if err == nil || !strings.Contains(err.Error(), "there is no data file audit.data.json") {
		t.Errorf("a create of a missing object gave %v", err)
	}
	// The tasks slice's rules set, create and refuse, across two data files.
	for _, slice := range []string{"stock", "members", "tasks", "orders"} {
		if err := runCheck(os.DirFS("../../../../pkg/fluidui/view/datasource/testdata/"+slice+"/views"), false); err != nil {
			t.Fatalf("the %s slice fails the check: %v", slice, err)
		}
	}
}

// A rule that creates a record without a field its object requires is a warning, which
// fails no check, that says what to give it.
func TestCheckWarnsOfACreateLeavingOutWhatItsObjectRequires(t *testing.T) {
	files := fstest.MapFS{"a.view.json": viewFile(``),
		"data/task.data.json": {Data: []byte(`{"version": 1, "name": "Task", "table": "tasks", "fields": [
		  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "title", "name": "Title", "type": "string"}],
		  "rules": [{"id": "added", "on": ["create"], "actions": [{"type": "record.create", "params": {"object": "history", "values": {}}}]}]}`)},
		"data/history.data.json": {Data: []byte(`{"version": 1, "name": "History", "table": "history", "fields": [
		  {"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "title", "name": "Title", "type": "string", "required": true}]}`)}}
	found := checkData(files)
	if len(found) != 1 || found[0].Severity != severityWarning || found[0].Code != CodeRuleCreateLeavesOut || found[0].File != "data/task.data.json" ||
		!strings.HasSuffix(found[0].Message, "Give it ${event.title}.") {
		t.Fatalf("check found %+v", found)
	}
}

// A field's choices, default and bounds are checked as the file is read, so one that
// no record could meet is found by check rather than by every Save refusing.
func TestCheckFindsValuesNoRecordCouldHave(t *testing.T) {
	object := `{"version": 1, "name": "Member", "table": "member", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, %s]}`
	for field, want := range map[string]string{
		`{"id": "level", "name": "Level", "type": "string", "choices": ["Adult", "adult"]}`:    `field Level: choices 1 and 2 are both "adult"`,
		`{"id": "visits", "name": "Visits", "type": "int", "default": "often"}`:                `field Visits: its default "often" is not a whole number`,
		`{"id": "joined", "name": "Joined", "type": "time", "default": "12"}`:                  `field Joined: its default "12" is not now, today or a date`,
		`{"id": "name", "name": "Name", "type": "string", "min": 1}`:                           `field Name: min is for an int or float64 field, and this is string`,
		`{"id": "level", "name": "Level", "type": "string", "choices": ["A"], "default": "B"}`: `field Level: its default "B" is refused: it must be one of A`,
	} {
		files := fstest.MapFS{"a.view.json": viewFile(``), "data/member.data.json": {Data: []byte(fmt.Sprintf(object, field))}}
		if err := runCheck(files, false); err == nil || !strings.Contains(err.Error(), "data/member.data.json: ") || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v lacks %q", field, err, want)
		}
	}
}

// A reference names another data file, so the check reads them together, and puts
// what is wrong on the file that says it.
func TestCheckFollowsReferences(t *testing.T) {
	order := `{"version": 1, "name": "Order", "table": "orders", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "number", "name": "Number", "type": "string"}],
	  "computed": [{"id": "total", "name": "Total", "expr": %q}]}`
	line := `{"version": 1, "name": "Line", "table": "line", "fields": [
	  {"id": "id", "name": "ID", "type": "string", "key": true}, {"id": "price", "name": "Price", "type": "float64"},
	  {"id": "order", "name": "Order", "type": "string", "references": %q, "display": %q}]}`
	files := func(total, references, display string) fstest.MapFS {
		return fstest.MapFS{"a.view.json": viewFile(``),
			"data/order.data.json": {Data: []byte(fmt.Sprintf(order, total))},
			"data/line.data.json":  {Data: []byte(fmt.Sprintf(line, references, display))}}
	}
	if found := checkData(files("sum(lines.price)", "order", "number")); len(found) != 0 {
		t.Fatalf("good references failed: %v", found)
	}
	for _, c := range []struct{ total, references, display, want string }{
		{"sum(lines.price)", "purchase", "number", `data/line.data.json: line.data.json: field Order references purchase, and there is no purchase.data.json. The objects are line, order`},
		{"sum(lines.price)", "order", "title", `data/line.data.json: line.data.json: field Order shows "title", which is not a field of order`},
		{"sum(number)", "order", "number", `data/order.data.json: order.data.json: computed Total: sum(number) totals one value: number is not the records of another object`},
		{"sum(lines.cost)", "order", "number", `data/order.data.json: order.data.json: computed Total: unknown name "lines.cost": line has no field "cost"; its fields are id, price, order`},
	} {
		err := runCheck(files(c.total, c.references, c.display), false)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v lacks %q", err, c.want)
		}
	}
}
