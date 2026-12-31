package datasource_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// ordersWindowWith shows the orders view with props added to its nodes, by ID, over
// the generated structs, as ordersWindow does. Nodes in added, as JSON, go at the end
// of the page, before its toaster.
func ordersWindowWith(t *testing.T, db *data.DB, props map[string]map[string]any, added ...string) *window {
	t.Helper()
	views := filepath.Join(orders, "views")
	files := fstest.MapFS{}
	must(t, fs.WalkDir(os.DirFS(views), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(filepath.Join(views, name))
		files[name] = &fstest.MapFile{Data: content}
		return err
	}))
	var project map[string]any
	must(t, json.Unmarshal(files["orders.view.json"].Data, &project))
	var visit func(node map[string]any)
	visit = func(node map[string]any) {
		if extra, ok := props[node["id"].(string)]; ok {
			own, _ := node["props"].(map[string]any)
			if own == nil {
				own = map[string]any{}
			}
			for key, value := range extra {
				own[key] = value
			}
			node["props"] = own
		}
		children, _ := node["children"].([]any)
		for _, child := range children {
			visit(child.(map[string]any))
		}
	}
	root := project["windows"].([]any)[0].(map[string]any)["root"].(map[string]any)
	visit(root)
	children := root["children"].([]any)
	for _, text := range added {
		var node map[string]any
		must(t, json.Unmarshal([]byte(text), &node))
		children = append(children[:len(children)-1], node, children[len(children)-1])
	}
	root["children"] = children
	content, err := json.Marshal(project)
	must(t, err)
	files["orders.view.json"] = &fstest.MapFile{Data: content}
	b := view.NewBindings()
	opened := datasource.Open(b, "orders", db)
	datasource.Define[orderCustomer](opened, "customer", "customer")
	datasource.Define[orderOrder](opened, "order", "orders")
	datasource.Define[orderLine](opened, "line", "line")
	v, err := view.LoadView(files, "orders.view.json", b)
	must(t, err)
	return show(t, v)
}

// shows waits for a table of the running view to show want.
func (w *window) shows(table, what, want string) {
	w.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		w.settle()
		got := w.table(table).String()
		if got == want {
			return
		}
		if time.Now().After(deadline) {
			w.t.Fatalf("timed out waiting for %s: %s shows\n%s\nwant\n%s", what, table, got, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A grouped table of orders keeps showing what each order reads of other records:
// a line deleted changes its order's count and total, and its group's, though
// nothing of the order changed; a customer moved to another tier moves its order to
// that tier's group.
func TestAGroupedTableFollowsTheRecordsItsRowsRead(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	w := ordersWindowWith(t, db, map[string]map[string]any{"orders_table": {"groupBy": "tier", "groupTotal": "total"}})
	w.shows("orders_table", "the seeded orders",
		"## Gold · 1 order · 41\nA-100 | Acme | Gold | 2 | 41\n## Silver · 1 order · 59.97\nA-101 | Globex | Silver | 1 | 59.97\n")

	lines, err := data.OpenTable[orderLine](db, "line")
	must(t, err)
	hub, err := lines.Get("l2")
	must(t, err)
	must(t, lines.Delete(hub))
	w.shows("orders_table", "the order without its hub",
		"## Gold · 1 order · 9\nA-100 | Acme | Gold | 1 | 9\n## Silver · 1 order · 59.97\nA-101 | Globex | Silver | 1 | 59.97\n")

	customers, err := data.OpenTable[orderCustomer](db, "customer")
	must(t, err)
	globex, err := customers.Get("c2")
	must(t, err)
	globex.Tier = "Gold"
	_, err = customers.Save(globex)
	must(t, err)
	w.shows("orders_table", "Globex's order in the Gold group",
		"## Gold · 2 orders · 68.97\nA-100 | Acme | Gold | 1 | 9\nA-101 | Globex | Gold | 1 | 59.97\n")
}

// A grouped table of the lines following the order chosen keeps showing what each
// line reads through its reference: the order renamed is the number its lines show.
func TestAGroupedTableOfFollowingRecordsFollowsWhatTheyRead(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	w := ordersWindowWith(t, db, map[string]map[string]any{"lines_table": {"columns": []string{"Product", "Order", "Amount"}, "groupBy": "order"}})
	w.until("the seeded orders", func() bool { return len(w.ordersRows()) == 2 })
	w.pressCell("orders_table", 0, 0)
	w.shows("lines_table", "A-100's lines", "## A-100 · 2 order lines\nCable | A-100 | 9\nHub | A-100 | 32\n")

	numbers, err := data.OpenTable[orderOrder](db, "orders")
	must(t, err)
	order, err := numbers.Get("o1")
	must(t, err)
	order.Number = "B-200"
	_, err = numbers.Save(order)
	must(t, err)
	w.shows("lines_table", "the lines of the order renamed", "## B-200 · 2 order lines\nCable | B-200 | 9\nHub | B-200 | 32\n")
}

// A grouped table of students keeps counting the courses each picks through
// enrolment, which a form's save writes beside the student: a course unpicked moves
// the student to the group of the count it leaves, though the student's own record
// is as it was.
func TestAGroupedTableFollowsWhatItsRowsPickThroughALink(t *testing.T) {
	path := filepath.Join(t.TempDir(), "school.db")
	b := view.NewBindings()
	datasource.Open(b, "school", database(t, path))
	counted := strings.Replace(schoolStudent, `]}`, `], "computed": [{"id": "courses", "name": "Courses", "expr": "count(enrolments)"}]}`, 1)
	roll := `{"id": "roll", "type": "table", "props": {"columns": ["Name", "Courses"], "groupBy": "courses"}, "bindings": {"rows": {"source": "students.rows", "mode": "oneWay"}}},
	    {"id": "enrol"`
	files := viewFiles(strings.Replace(schoolView, `{"id": "enrol"`, roll, 1), map[string]string{"student": counted, "course": schoolCourse, "enrolment": schoolEnrolment})
	v, err := view.LoadView(files, "app.view.json", b)
	must(t, err)
	w := show(t, v)
	option := func(i int) string { return viewdoc.WidgetID("courses") + "::option" + string(rune('0'+i)) }
	tick := func(i int) {
		t.Helper()
		w.reveal(option(i))
		must(t, w.app.Press(context.Background(), option(i)))
		w.settle()
	}
	w.until("the courses to pick from", func() bool { _, found := w.host.Lookup(option(2)); return found })
	w.typeInto("name", "Lin")
	tick(0) // Art
	tick(1) // Maths
	w.press("save")
	w.shows("roll", "Lin with two courses", "## 2 · 1 student\nLin | 2\n")
	tick(0)
	w.press("save")
	w.shows("roll", "Lin with one course", "## 1 · 1 student\nLin | 1\n")
}

// A table sorted by a total its rows read sorts them again when what they read
// changes, and still chooses the record a row is pressed on: the lines following the
// order chosen stay that order's, and pressing a row in its new place chooses it. (A
// table whose selected row is bound needs a row key, so there is no unkeyed case.)
func TestASortedTableChoosesByRowAfterItSortsAgain(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	w := ordersWindowWith(t, db, map[string]map[string]any{"orders_table": {"sortBy": "total", "sortDesc": true}})
	w.shows("orders_table", "the orders by total", "A-101 | Globex | Silver | 1 | 59.97\nA-100 | Acme | Gold | 2 | 41\n")
	w.pressCell("orders_table", 0, 0)
	w.until("A-101's lines", func() bool { return slices.Equal(w.linesShown(), []string{"Mouse"}) })

	lines, err := data.OpenTable[orderLine](db, "line")
	must(t, err)
	_, err = lines.Save(orderLine{ID: "l9", Order: "o1", Product: "Desk", Qty: 1, Price: 100})
	must(t, err)
	w.shows("orders_table", "A-100 sorted first", "A-100 | Acme | Gold | 3 | 141\nA-101 | Globex | Silver | 1 | 59.97\n")
	if shown := w.linesShown(); !slices.Equal(shown, []string{"Mouse"}) {
		t.Fatalf("after the orders sort again the lines shown are %v, want A-101's", shown)
	}
	w.pressCell("orders_table", 0, 0)
	w.until("A-100's lines", func() bool { return slices.Equal(w.linesShown(), []string{"Cable", "Desk", "Hub"}) })
	w.pressCell("orders_table", 1, 0)
	w.until("A-101's lines again", func() bool { return slices.Equal(w.linesShown(), []string{"Mouse"}) })
}
