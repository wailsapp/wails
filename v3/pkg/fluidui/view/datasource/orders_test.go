package datasource_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/hangguard"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// orders is the slice of a Constructor database app whose objects refer to each
// other: a customer, an order that references one, and a line that references an
// order. The orders Table shows each order's customer by name, the customer's tier
// through that reference, and a count and a total of the order's lines; a form adds a
// line to an order chosen from a select of their numbers.
const orders = "testdata/orders"

// The structs views/*_gen.go hold, which a test cannot import from the orders module.
type (
	orderCustomer struct {
		ID   string `data:"id,key"`
		Name string `data:"name"`
		Tier string `data:"tier"`
	}
	orderOrder struct {
		ID       string `data:"id,key"`
		Number   string `data:"number"`
		Customer string `data:"customer"`
	}
	orderLine struct {
		ID      string  `data:"id,key"`
		Order   string  `data:"order"`
		Product string  `data:"product"`
		Qty     float64 `data:"qty"`
		Price   float64 `data:"price"`
	}
)

var ordersGenerated = []string{"views_gen.go", "customer_gen.go", "order_gen.go", "line_gen.go", "views.manifest.json"}

// TestTheOrdersAppIsWhatSyncWrites keeps the app's generated files what wails3 edit
// sync writes. Rewrite them with -update.
func TestTheOrdersAppIsWhatSyncWrites(t *testing.T) {
	root := filepath.Join(t.TempDir(), "orders")
	dir := filepath.Join(root, "views")
	must(t, os.CopyFS(dir, os.DirFS(filepath.Join(orders, "views"))))
	module, err := os.ReadFile(filepath.Join(orders, "go.mod"))
	must(t, err)
	must(t, os.WriteFile(filepath.Join(root, "go.mod"), module, 0o644))
	for _, name := range ordersGenerated {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	if _, err := viewgen.Sync(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range ordersGenerated {
		written, err := os.ReadFile(filepath.Join(dir, name))
		must(t, err)
		path := filepath.Join(orders, "views", name)
		if *update {
			must(t, os.WriteFile(path, written, 0o644))
			continue
		}
		kept, err := os.ReadFile(path)
		must(t, err)
		if !bytes.Equal(kept, written) {
			t.Errorf("%s is not what sync writes; run go test ./pkg/fluidui/view/datasource -run %s -update", name, t.Name())
		}
	}
}

func TestTheOrdersAppUsesOnlyPublicPackages(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(orders, "*.go"))
	must(t, err)
	views, _ := filepath.Glob(filepath.Join(orders, "views", "*.go"))
	if len(views) < 4 {
		t.Fatalf("the orders app has %d generated Go files", len(views))
	}
	for _, file := range append(files, views...) {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		must(t, err)
		for _, spec := range parsed.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if strings.Contains(path, "/internal/") {
				t.Errorf("%s imports %s", file, path)
			}
		}
	}
}

// ordersWindow opens the orders view on a database, the generated structs defined
// or, as in a development run with files ahead of the build, not.
func ordersWindow(t *testing.T, db *data.DB, generated bool) *window {
	t.Helper()
	b := view.NewBindings()
	project := datasource.Open(b, "orders", db)
	if generated {
		datasource.Define[orderCustomer](project, "customer", "customer")
		datasource.Define[orderOrder](project, "order", "orders")
		datasource.Define[orderLine](project, "line", "line")
	}
	project.Connect("lines", "line", datasource.Options{Order: []string{"product"}})
	project.Connect("orders", "order", datasource.Options{Order: []string{"number"}})
	v, err := view.LoadView(os.DirFS(filepath.Join(orders, "views")), "orders.view.json", b)
	must(t, err)
	return show(t, v)
}

// ordersRows reads what the orders Table shows below its heading.
func (w *window) ordersRows() [][]string {
	var rows [][]string
	for slot := 0; ; slot++ {
		var cells []string
		for col := range 5 {
			cell, found := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:cell%d", viewdoc.WidgetID("orders_table"), slot, col))
			if !found {
				return rows
			}
			cells = append(cells, cell.Text)
		}
		rows = append(rows, cells)
	}
}

// pickOption picks the option of a select that shows label, by keyboard.
func (w *window) pickOption(id, label string) {
	w.t.Helper()
	select_, found := w.host.Lookup(control(id))
	if !found {
		w.t.Fatalf("no select %s", id)
	}
	at := slices.IndexFunc(select_.Options, func(option fluidui.SelectOption) bool { return option.Label == label })
	if at < 0 {
		w.t.Fatalf("%s offers %v, and not %s", id, select_.Options, label)
	}
	must(w.t, w.host.OpenSelect(select_.ID))
	w.settle()
	for range at + 1 {
		w.host.KeyDown(fluidui.KeyDown, false)
	}
	w.host.KeyDown(fluidui.KeyEnter, false)
	w.settle()
	if select_.Choice != select_.Options[at].Value {
		w.t.Fatalf("choosing %s in %s chose %q", label, id, select_.Choice)
	}
}

// What the canvas shows of the orders Table, worked out as Constructor does.
func ordersCanvas(t *testing.T) [][]string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(orders, "views", "orders.view.json"))
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	var rows [][]string
	for _, row := range datalogic.PreviewRows(os.DirFS(filepath.Join(orders, "views")), ".", project.Windows[0].Root)["orders.rows"] {
		rows = append(rows, []string{row["number"], row["customer"], row["tier"], row["items"], row["total"]})
	}
	return rows
}

// The app and the canvas agree on what a reference shows and on what a lookup and a
// total come to, from the same samples. A line added to an order, chosen by its number
// in a select, changes that order's count and total as it is saved: the list of
// orders follows the lines.
func TestTheOrdersAppShowsWhatTheCanvasShows(t *testing.T) {
	canvas := ordersCanvas(t)
	want := [][]string{{"A-100", "Acme", "Gold", "2", "41"}, {"A-101", "Globex", "Silver", "1", "59.97"}}
	if !slices.EqualFunc(canvas, want, slices.Equal) {
		t.Fatalf("the canvas shows %v, want %v", canvas, want)
	}
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated structs", false: "types made from the files"}[generated], func(t *testing.T) {
			db := database(t, filepath.Join(t.TempDir(), "orders.db"))
			w := ordersWindow(t, db, generated)
			w.until("the seeded orders", func() bool { return slices.EqualFunc(w.ordersRows(), canvas, slices.Equal) })

			// The select offers the orders by number, and holds the key of the one chosen.
			w.until("the orders to choose from", func() bool {
				select_, _ := w.host.Lookup(control("order"))
				return select_ != nil && len(select_.Options) == 2
			})
			select_, _ := w.host.Lookup(control("order"))
			if got := []string{select_.Options[0].Value + "|" + select_.Options[0].Label, select_.Options[1].Value + "|" + select_.Options[1].Label}; !slices.Equal(got, []string{"o1|A-100", "o2|A-101"}) {
				t.Fatalf("the select offers %v", got)
			}
			w.pickOption("order", "A-101")
			w.typeInto("product", "Stand")
			w.typeInto("qty", "2")
			w.typeInto("price", "15.25")
			w.press("add")
			after := [][]string{{"A-100", "Acme", "Gold", "2", "41"}, {"A-101", "Globex", "Silver", "2", "90.47"}}
			w.until("the order's new total", func() bool { return slices.EqualFunc(w.ordersRows(), after, slices.Equal) })
			w.until("the rule's toast", func() bool { return len(w.toasts()) > 0 })
			if got := w.toasts(); !slices.Equal(got, []string{"Line added: Added Stand."}) {
				t.Fatalf("the toasts say %q", got)
			}

			if !generated {
				return // the table is on a type made from the file, which only it can open
			}
			lines, err := data.OpenTable[orderLine](db, "line")
			must(t, err)
			added, err := lines.List(data.Where("Product", "=", "Stand"))
			must(t, err)
			if len(added) != 1 || added[0].Order != "o2" {
				t.Fatalf("the line stored is %+v", added)
			}
		})
	}
}

// A change to another object's records reaches a list that shows a value read from
// them, though nothing of its own changed: a customer renamed in Go is the name the
// orders show, and a line deleted leaves its order's total.
func TestAnOrderFollowsItsCustomerAndLines(t *testing.T) {
	db := database(t, filepath.Join(t.TempDir(), "orders.db"))
	w := ordersWindow(t, db, true)
	w.until("the seeded orders", func() bool { return len(w.ordersRows()) == 2 })
	customers, err := data.OpenTable[orderCustomer](db, "customer")
	must(t, err)
	acme, err := customers.Get("c1")
	must(t, err)
	acme.Name, acme.Tier = "Acme Ltd", "Platinum"
	_, err = customers.Save(acme)
	must(t, err)
	w.until("the renamed customer", func() bool {
		rows := w.ordersRows()
		return len(rows) == 2 && rows[0][1] == "Acme Ltd" && rows[0][2] == "Platinum"
	})
	lines, err := data.OpenTable[orderLine](db, "line")
	must(t, err)
	hub, err := lines.Get("l2")
	must(t, err)
	must(t, lines.Delete(hub))
	w.until("the order without its hub", func() bool {
		rows := w.ordersRows()
		return len(rows) == 2 && rows[0][3] == "1" && rows[0][4] == "9"
	})
}

// TestTheOrdersAppBuildsAndRuns builds the slice as its own module and runs it as
// wails3 shot does, as TestTheStockAppBuildsAndRuns does the stock app.
func TestTheOrdersAppBuildsAndRuns(t *testing.T) {
	if os.Getenv("FLUIDUI_BUILD_APPS") != "1" {
		t.Skip("set FLUIDUI_BUILD_APPS=1 to build and run the orders app")
	}
	checkout, err := filepath.Abs("../../../..")
	must(t, err)
	project := t.TempDir()
	must(t, os.CopyFS(project, os.DirFS(orders)))
	module, err := os.ReadFile(filepath.Join(project, "go.mod"))
	must(t, err)
	module = bytes.Replace(module, []byte("=> ../../../../../.."), []byte("=> "+strconv.Quote(checkout)), 1)
	must(t, os.WriteFile(filepath.Join(project, "go.mod"), module, 0o644))
	sum, err := os.ReadFile(filepath.Join(checkout, "go.sum"))
	must(t, err)
	must(t, os.WriteFile(filepath.Join(project, "go.sum"), sum, 0o644))
	program := filepath.Join(project, "orders")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	build := exec.Command("go", "build", "-mod=mod", "-o", program, ".")
	build.Dir = project
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("the orders app does not build: %v\n%s", err, output)
	}
	shot := filepath.Join(project, "shot.png")
	run := exec.Command(program)
	run.Dir = project
	home := filepath.Join(project, "home")
	run.Env = append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "HOME="+home, "AppData="+filepath.Join(home, "AppData"))
	run.Env = append(run.Env, uihost.Shot{Path: shot}.Environment()...)
	output, err := hangguard.CombinedOutput(run, hangguard.Limit)
	if err != nil {
		t.Fatalf("the orders app did not run: %v\n%s", err, output)
	}
	// Its view reports what goes wrong as it runs, as a lines data-source that cannot
	// follow the orders would: it runs its master and details saying nothing.
	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, "orders.view.json") || strings.Contains(line, "follows") {
			t.Errorf("the orders app says %s", line)
		}
	}
	t.Logf("the orders app said:\n%s", output)
	file, err := os.Open(shot)
	if err != nil {
		t.Fatalf("the orders app drew nothing: %v", err)
	}
	defer file.Close()
	picture, err := png.Decode(file)
	if err != nil || picture.Bounds().Dx() == 0 {
		t.Fatalf("the orders app's picture: %v", err)
	}
	config := map[string]string{"darwin": filepath.Join(home, "Library", "Application Support"), "windows": filepath.Join(home, "AppData")}[runtime.GOOS]
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	db, err := data.OpenFile(filepath.Join(config, "orders", "data.db"))
	if err != nil {
		t.Fatalf("the orders app made no database: %v", err)
	}
	defer db.Close()
	for table, want := range map[string]int{"customer": 2, "orders": 2, "line": 3} {
		var count int
		switch table {
		case "customer":
			store, err := data.OpenTable[orderCustomer](db, table)
			must(t, err)
			count, err = store.Count()
			must(t, err)
		case "orders":
			store, err := data.OpenTable[orderOrder](db, table)
			must(t, err)
			count, err = store.Count()
			must(t, err)
		case "line":
			store, err := data.OpenTable[orderLine](db, table)
			must(t, err)
			count, err = store.Count()
			must(t, err)
		}
		if count != want {
			t.Errorf("the orders app's %s table holds %d records, want the %d samples", table, count, want)
		}
	}
}
