package datasource_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/hangguard"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// stock is the slice of a Constructor database app on wails' data model: a project
// shaped as wails3 init makes one, with a product object in views/data, a Table bound
// to its data-source, a form adding to it, a computed value and a rule.
const stock = "testdata/stock"

// stockProduct is views/product_gen.go's Product, which a test cannot import from the
// stock module.
type stockProduct struct {
	ID    string  `data:"id,key"`
	Name  string  `data:"name"`
	Qty   float64 `data:"qty"`
	Price float64 `data:"price"`
}

// TestTheStockAppIsWhatSyncWrites keeps the app's generated files what wails3 edit
// sync writes. Rewrite them with -update.
func TestTheStockAppIsWhatSyncWrites(t *testing.T) {
	isWhatSyncWrites(t, stock, "product_gen.go")
}

// isWhatSyncWrites checks a slice's generated files against what wails3 edit sync
// writes for its views folder, or with -update rewrites them.
func isWhatSyncWrites(t *testing.T, slice string, structs ...string) {
	t.Helper()
	// The database is named after the module, as in a project.
	root := filepath.Join(t.TempDir(), filepath.Base(slice))
	dir := filepath.Join(root, "views")
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(slice, "views"))); err != nil {
		t.Fatal(err)
	}
	module, err := os.ReadFile(filepath.Join(slice, "go.mod"))
	must(t, err)
	must(t, os.WriteFile(filepath.Join(root, "go.mod"), module, 0o644))
	generated := append([]string{"views_gen.go", "views.manifest.json"}, structs...)
	for _, name := range generated {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !(*update && os.IsNotExist(err)) {
			t.Fatal(err)
		}
	}
	if _, err := viewgen.Sync(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range generated {
		written, err := os.ReadFile(filepath.Join(dir, name))
		must(t, err)
		path := filepath.Join(slice, "views", name)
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

// TestTheStockAppUsesOnlyPublicPackages: what a project is given may not reach past
// the public API, which the compiler enforces again when the app builds on its own.
func TestTheStockAppUsesOnlyPublicPackages(t *testing.T) {
	for _, slice := range []string{stock, members} {
		usesOnlyPublicPackages(t, slice)
	}
}

func usesOnlyPublicPackages(t *testing.T, slice string) {
	files, err := filepath.Glob(filepath.Join(slice, "*.go"))
	must(t, err)
	views, _ := filepath.Glob(filepath.Join(slice, "views", "*.go"))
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

// TestADataObjectAppLeavesTheEditorOut: an application with data files runs the code
// the canvas runs for them, which is not the editor's.
func TestADataObjectAppLeavesTheEditorOut(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skip("go list: ", err)
	}
	deps := strings.Fields(string(output))
	for _, editor := range []string{"github.com/wailsapp/wails/v3/internal/fluidui/constructor", "github.com/wailsapp/wails/v3/internal/fluidui/cmd/constructor"} {
		if slices.Contains(deps, editor) {
			t.Errorf("datasource links %s", editor)
		}
	}
	for _, needed := range []string{"github.com/wailsapp/wails/v3/internal/datalogic", "modernc.org/sqlite"} {
		if !slices.Contains(deps, needed) {
			t.Errorf("datasource does not link %s", needed)
		}
	}
}

// stockWindow opens the stock view on a database, the generated struct defined or,
// as in a development run with a file ahead of the build, not.
func stockWindow(t *testing.T, db *data.DB, generated bool) *window {
	t.Helper()
	b := view.NewBindings()
	project := datasource.Open(b, "stock", db)
	if generated {
		datasource.Define[stockProduct](project, "product", "product")
	}
	project.Connect("products", "product", datasource.Options{Order: []string{"name"}})
	v, err := view.LoadView(os.DirFS(filepath.Join(stock, "views")), "stock.view.json", b)
	must(t, err)
	return show(t, v)
}

// tableRows reads what the stock Table shows below its heading.
func (w *window) tableRows() [][]string {
	var rows [][]string
	for slot := 0; ; slot++ {
		var cells []string
		for col := range 4 {
			cell, found := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:cell%d", viewdoc.WidgetID("products_table"), slot, col))
			if !found {
				return rows
			}
			cells = append(cells, cell.Text)
		}
		rows = append(rows, cells)
	}
}

// toasts reads the toasts the view's toaster shows, title and description.
func (w *window) toasts() []string {
	var shown []string
	for n := 1; ; n++ {
		toast := fmt.Sprintf("%s::toasts::toast:%d", viewdoc.WidgetID("toasts"), n)
		title, found := w.host.Lookup(toast + "::title")
		if !found {
			return shown
		}
		description, _ := w.host.Lookup(toast + "::description")
		shown = append(shown, title.Text+": "+description.Text)
	}
}

// What the canvas shows of the stock Table, compiled as Constructor compiles it: the
// samples, in the formats the data file gives its money.
func canvasRows(t *testing.T) [][]string {
	t.Helper()
	return stockOnCanvas(t, filepath.Join(stock, "views"))
}

// stockOnCanvas is what the canvas shows of the stock Table in the views in dir.
func stockOnCanvas(t *testing.T, dir string) [][]string {
	t.Helper()
	files := os.DirFS(dir)
	content, err := os.ReadFile(filepath.Join(dir, "stock.view.json"))
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	root := project.Windows[0].Root
	byID := canvasWidgets(t, project.Windows[0], viewdoc.RenderOptions{SampleRows: true, Expressions: datalogic.Expressions{},
		BoundRows: datalogic.PreviewRows(files, ".", root), BoundFormats: datalogic.PreviewFormats(files, ".", root)}, "products_table")
	var rows [][]string
	table := viewdoc.WidgetID("products_table")
	for row := 1; byID[fmt.Sprintf("%s::row%d", table, row)] != nil; row++ {
		var cells []string
		for col := range 4 {
			cells = append(cells, byID[fmt.Sprintf("%s::row%d::cell%d", table, row, col)].Text)
		}
		rows = append(rows, cells)
	}
	return rows
}

// The app and Constructor's canvas agree: the app seeds its new table with the
// samples the canvas shows, computes the same values from them, and an Add shows the
// row with its value and the rule's toast, whether the struct is generated or made
// from the file.
func TestTheStockAppShowsWhatTheCanvasShows(t *testing.T) {
	canvas := canvasRows(t)
	if want := [][]string{{"Cable", "12", "£4.50", "£54.00"}, {"Hub", "0", "£32.00", "£0.00"}, {"Mouse", "3", "£19.99", "£59.97"}}; !slices.EqualFunc(canvas, want, slices.Equal) {
		t.Fatalf("the canvas shows %v, want %v", canvas, want)
	}
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated struct", false: "type made from the file"}[generated], func(t *testing.T) {
			db := database(t, filepath.Join(t.TempDir(), "stock.db"))
			w := stockWindow(t, db, generated)
			w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })
			if got := w.tableRows(); !slices.EqualFunc(got, canvas, slices.Equal) {
				t.Fatalf("the app shows %v, and the canvas %v", got, canvas)
			}
			w.typeInto("name", "Stand")
			// A new record's numbers show 0, and typing replaces it.
			w.typeInto("qty", "2")
			w.typeInto("price", "15.25")
			if qty, price := w.value("qty"), w.value("price"); qty != "2" || price != "15.25" {
				t.Fatalf("typing into the new record's numbers shows %q and %q", qty, price)
			}
			w.press("add")
			w.until("the added row", func() bool { return len(w.tableRows()) == 4 })
			want := [][]string{{"Cable", "12", "£4.50", "£54.00"}, {"Hub", "0", "£32.00", "£0.00"}, {"Mouse", "3", "£19.99", "£59.97"}, {"Stand", "2", "£15.25", "£30.50"}}
			if got := w.tableRows(); !slices.EqualFunc(got, want, slices.Equal) {
				t.Fatalf("after Add the app shows %v, want %v", got, want)
			}
			w.until("the rule's toast", func() bool { return len(w.toasts()) > 0 })
			if got := w.toasts(); !slices.Equal(got, []string{"Product added: Added Stand."}) {
				t.Fatalf("the toasts say %q", got)
			}
			// Saving the record again is an update, which adds no row, and the rule
			// follows creates only.
			w.press("add")
			for range 20 {
				w.settle()
				time.Sleep(time.Millisecond)
			}
			if got := len(w.tableRows()); got != 4 {
				t.Fatalf("saving again made %d rows", got)
			}
			if got := w.toasts(); len(got) != 1 {
				t.Fatalf("an update raised a toast: %q", got)
			}
		})
	}
}

// A change to a data file's computed value reaches a view opened after it, though the
// fields, and so the struct, are as they were.
func TestAChangedComputedValueIsWhatTheViewShows(t *testing.T) {
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated struct", false: "type made from the file"}[generated], func(t *testing.T) {
			b := view.NewBindings()
			project := datasource.Open(b, "stock", database(t, filepath.Join(t.TempDir(), "stock.db")))
			if generated {
				datasource.Define[stockProduct](project, "product", "product")
			}
			project.Connect("products", "product", datasource.Options{Order: []string{"name"}})
			files := fstest.MapFS{}
			must(t, fs.WalkDir(os.DirFS(filepath.Join(stock, "views")), ".", func(name string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				content, err := os.ReadFile(filepath.Join(stock, "views", name))
				files[name] = &fstest.MapFile{Data: content}
				return err
			}))
			first, err := view.LoadView(files, "stock.view.json", b)
			must(t, err)
			w := show(t, first)
			w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })

			file := files["data/product.data.json"]
			changed := bytes.Replace(file.Data, []byte("round(qty * price, 2)"), []byte("qty * price * 2"), 1)
			if bytes.Equal(changed, file.Data) {
				t.Fatal("the stock data file has no round(qty * price, 2)")
			}
			files["data/product.data.json"] = &fstest.MapFile{Data: changed}
			again, err := view.LoadView(files, "stock.view.json", b)
			must(t, err)
			next := show(t, again)
			next.until("the rows", func() bool { return len(next.tableRows()) == 3 })
			if got := next.tableRows()[0]; got[0] != "Cable" || got[3] != "£108.00" {
				t.Fatalf("after the change Cable shows %v, want a value of £108.00", got)
			}
		})
	}
}

// A table that already exists is not seeded again, even when it is empty: what a
// person deleted stays deleted.
func TestSamplesSeedOnlyANewTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stock.db")
	db := database(t, path)
	w := stockWindow(t, db, true)
	w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })
	products, err := data.OpenTable[stockProduct](db, "product")
	must(t, err)
	all, err := products.List()
	must(t, err)
	for _, product := range all {
		must(t, products.Delete(product))
	}
	again := stockWindow(t, db, true)
	again.settle()
	if got := again.tableRows(); len(got) != 0 {
		t.Fatalf("an emptied table was seeded again: %v", got)
	}
}

// TestTheStockAppBuildsAndRuns builds the slice as its own module against this
// checkout and runs it as wails3 shot does: its window drawing to a PNG and ending.
// Then it runs it again for a tool to read its window, as a development run serves
// one, to see the table show the prices as the canvas does, in pounds. It takes a
// minute and a display, so it runs when FLUIDUI_BUILD_APPS=1; give it a headless
// one, such as a compositor's headless backend, to keep the window off any desktop.
func TestTheStockAppBuildsAndRuns(t *testing.T) {
	db := buildAndRun(t, stock)
	products, err := data.OpenTable[stockProduct](db, "product")
	must(t, err)
	if count, err := products.Count(); err != nil || count != 3 {
		t.Fatalf("the stock app's table holds %d products (%v), want the 3 samples", count, err)
	}
	program, project := buildSlice(t, stock)
	want := canvasRows(t)
	shown := runningTable(t, program, project, "products_table", 4)
	if !slices.EqualFunc(shown, want, slices.Equal) {
		t.Fatalf("the running app shows %v, and the canvas %v", shown, want)
	}
	if shown[0][2] != "£4.50" {
		t.Fatalf("the running app shows Cable's price as %q, not £4.50", shown[0][2])
	}
}

// buildAndRun builds a slice as its own module against this checkout, runs it as
// wails3 shot does, and opens the database it made, which the test closes.
func buildAndRun(t *testing.T, slice string) *data.DB {
	t.Helper()
	db, _ := buildAndRunIn(t, slice)
	return db
}

// buildAndRunIn is buildAndRun, and the folder the app keeps its data in.
func buildAndRunIn(t *testing.T, slice string) (*data.DB, string) {
	t.Helper()
	program, project := buildSlice(t, slice)
	name := filepath.Base(slice)
	shot := filepath.Join(project, "shot.png")
	run := exec.Command(program)
	run.Dir = project
	home := filepath.Join(project, "home")
	run.Env = append(append(os.Environ(), homeEnvironment(home)...), uihost.Shot{Path: shot}.Environment()...)
	if output, err := hangguard.CombinedOutput(run, hangguard.Limit); err != nil {
		t.Fatalf("the %s app did not run: %v\n%s", name, err, output)
	}
	file, err := os.Open(shot)
	if err != nil {
		t.Fatalf("the %s app drew nothing: %v", name, err)
	}
	defer file.Close()
	picture, err := png.Decode(file)
	if err != nil || picture.Bounds().Dx() == 0 {
		t.Fatalf("the %s app's picture: %v", name, err)
	}
	config := map[string]string{"darwin": filepath.Join(home, "Library", "Application Support"), "windows": filepath.Join(home, "AppData")}[runtime.GOOS]
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	db, err := data.OpenFile(filepath.Join(config, name, "data.db"))
	if err != nil {
		t.Fatalf("the %s app made no database: %v", name, err)
	}
	t.Cleanup(func() { db.Close() })
	return db, filepath.Join(config, name)
}

// buildSlice builds a slice as its own module against this checkout, in a project
// folder of its own, and gives the program and the folder.
func buildSlice(t *testing.T, slice string) (program, project string) {
	t.Helper()
	if os.Getenv("FLUIDUI_BUILD_APPS") != "1" {
		t.Skip("set FLUIDUI_BUILD_APPS=1 to build and run the slice's app")
	}
	name := filepath.Base(slice)
	checkout, err := filepath.Abs("../../../..")
	must(t, err)
	project = t.TempDir()
	must(t, os.CopyFS(project, os.DirFS(slice)))
	module, err := os.ReadFile(filepath.Join(project, "go.mod"))
	must(t, err)
	module = bytes.Replace(module, []byte("=> ../../../../../.."), []byte("=> "+strconv.Quote(checkout)), 1)
	must(t, os.WriteFile(filepath.Join(project, "go.mod"), module, 0o644))
	sum, err := os.ReadFile(filepath.Join(checkout, "go.sum"))
	must(t, err)
	must(t, os.WriteFile(filepath.Join(project, "go.sum"), sum, 0o644))
	program = filepath.Join(project, name)
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	build := exec.Command("go", "build", "-mod=mod", "-o", program, ".")
	build.Dir = project
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("the %s app does not build: %v\n%s", name, err, output)
	}
	return program, project
}

// homeEnvironment makes home the configuration folder, which data.OpenApp uses, on
// every platform: XDG_CONFIG_HOME on Linux, HOME on macOS and AppData on Windows.
func homeEnvironment(home string) []string {
	return []string{"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"), "HOME=" + home, "AppData=" + filepath.Join(home, "AppData")}
}
