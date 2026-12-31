package datasource_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/hangguard"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// csvViews copies a slice's views to a folder of the test's, with Export and Import
// buttons for source at the top of the page. change, if set, changes each node of
// the page, and object each data file.
func csvViews(t *testing.T, slice, file, source string, change func(node map[string]any) bool, object func(map[string]any)) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "views")
	must(t, os.CopyFS(dir, os.DirFS(filepath.Join(slice, "views"))))
	path := filepath.Join(dir, file)
	content, err := os.ReadFile(path)
	must(t, err)
	var document map[string]any
	must(t, json.Unmarshal(content, &document))
	root := document["windows"].([]any)[0].(map[string]any)["root"].(map[string]any)
	children := []any{}
	for _, child := range root["children"].([]any) {
		node := child.(map[string]any)
		if change != nil && !change(node) {
			continue
		}
		children = append(children, node)
		if node["type"] == viewdoc.DataSourceType {
			children = append(children,
				map[string]any{"id": "export", "type": "button", "props": map[string]any{"label": "Export"}, "events": map[string]any{"click": source + ".exportCSV"}},
				map[string]any{"id": "import", "type": "button", "props": map[string]any{"label": "Import"}, "events": map[string]any{"click": source + ".importCSV"}})
		}
	}
	root["children"] = children
	content, err = json.Marshal(document)
	must(t, err)
	must(t, os.WriteFile(path, content, 0o644))
	if object != nil {
		files, err := filepath.Glob(filepath.Join(dir, "data", "*.data.json"))
		must(t, err)
		for _, path := range files {
			content, err := os.ReadFile(path)
			must(t, err)
			var definition map[string]any
			must(t, json.Unmarshal(content, &definition))
			object(definition)
			content, err = json.Marshal(definition)
			must(t, err)
			must(t, os.WriteFile(path, content, 0o644))
		}
	}
	return dir
}

// csvWindow opens a view of dir on db, its source connected as connect says.
func csvWindow(t *testing.T, dir, file string, db *data.DB, connect func(*datasource.Project)) *window {
	t.Helper()
	b := view.NewBindings()
	connect(datasource.Open(b, strings.TrimSuffix(file, ".view.json"), db))
	v, err := view.LoadView(os.DirFS(dir), file, b)
	must(t, err)
	return show(t, v)
}

func stockSource(generated bool) func(*datasource.Project) {
	return func(project *datasource.Project) {
		if generated {
			datasource.Define[stockProduct](project, "product", "product")
		}
		project.Connect("products", "product", datasource.Options{Order: []string{"name"}})
	}
}

func membersSource(generated bool) func(*datasource.Project) {
	return func(project *datasource.Project) {
		if generated {
			datasource.Define[memberRecord](project, "member", "member")
		}
		project.Connect("members", "member", datasource.Options{Order: []string{"name"}})
	}
}

// chooseFile answers every file chooser with a file of the test's, as a person
// picking it would.
func chooseFile(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	t.Setenv(uihost.ChooseFileEnv, path)
	return path
}

func bothWays(t *testing.T, run func(t *testing.T, generated bool)) {
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated struct", false: "type made from the file"}[generated], func(t *testing.T) {
			run(t, generated)
		})
	}
}

// An export from a view that shows the rows in a table writes what the table shows:
// its columns under its headings, computed values included, and only the rows its
// where keeps, in its order. The person is told where it went.
func TestAnExportWritesWhatTheTableShows(t *testing.T) {
	bothWays(t, func(t *testing.T, generated bool) {
		dir := csvViews(t, stock, "stock.view.json", "products", func(node map[string]any) bool {
			if node["id"] == "products_table" {
				node["props"].(map[string]any)["where"] = "qty > 0"
			}
			return true
		}, nil)
		path := chooseFile(t, "chosen.csv")
		w := csvWindow(t, dir, "stock.view.json", database(t, filepath.Join(t.TempDir(), "stock.db")), stockSource(generated))
		w.until("the seeded rows", func() bool { return len(w.tableRows()) == 2 })
		w.press("export")
		w.until("the export's toast", func() bool { return len(w.toasts()) == 1 })
		written, err := os.ReadFile(path)
		must(t, err)
		if want := "Name,Qty,Price,Value\r\nCable,12,4.5,54\r\nMouse,3,19.99,59.97\r\n"; string(written) != want {
			t.Fatalf("the export wrote %q, want %q", written, want)
		}
		if got, want := w.toasts(), []string{"Exported Products: 2 rows saved to chosen.csv"}; !slices.Equal(got, want) {
			t.Fatalf("the toasts say %q, want %q", got, want)
		}
	})
}

// An export writes the rows the table shows as the person searched it.
func TestAnExportWritesTheRowsASearchKeeps(t *testing.T) {
	dir := csvViews(t, stock, "stock.view.json", "products", func(node map[string]any) bool {
		if node["id"] == "products_table" {
			node["props"].(map[string]any)["searchBox"] = "search"
		}
		if node["id"] == "title" {
			node["type"], node["props"] = "search", map[string]any{"placeholder": "Search"}
			node["id"] = "search"
		}
		return true
	}, nil)
	path := chooseFile(t, "found.csv")
	w := csvWindow(t, dir, "stock.view.json", database(t, filepath.Join(t.TempDir(), "stock.db")), stockSource(true))
	w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })
	w.choose("search", "mou")
	w.until("the search", func() bool { rows := w.tableRows(); return len(rows) > 0 && rows[0][0] == "Mouse" })
	w.press("export")
	w.until("the export's toast", func() bool { return len(w.toasts()) == 1 })
	written, err := os.ReadFile(path)
	must(t, err)
	if want := "Name,Qty,Price,Value\r\nMouse,3,19.99,59.97\r\n"; string(written) != want {
		t.Fatalf("the export wrote %q, want %q", written, want)
	}
}

// An export from a view with no table of the rows writes every field but the key,
// under its label, and every computed value.
func TestAnExportWithNoTableWritesEveryField(t *testing.T) {
	dir := csvViews(t, members, "members.view.json", "members", func(node map[string]any) bool { return node["id"] != "members_table" }, nil)
	path := chooseFile(t, "members.csv")
	w := csvWindow(t, dir, "members.view.json", database(t, filepath.Join(t.TempDir(), "members.db")), membersSource(true))
	w.press("export")
	w.until("the export's toast", func() bool { return len(w.toasts()) == 1 })
	written, err := os.ReadFile(path)
	must(t, err)
	today := time.Now().Format(time.DateOnly)
	want := "Name,Email,Level,Visits,Joined,Last seen\r\nAda,ada@example.com,Senior,12,2024-03-01,\r\nGrace,grace@example.com,Junior,0," + today + ",\r\n"
	if string(written) != want {
		t.Fatalf("the export wrote %q, want %q", written, want)
	}
}

// With no file chooser to ask, an export writes a new file in the Downloads folder,
// numbering its name rather than replacing one that is there.
func TestAnExportWithNoChooserNeverReplacesAFile(t *testing.T) {
	t.Setenv(uihost.ChooseFileEnv, "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	downloads := filepath.Join(home, "Downloads")
	must(t, os.MkdirAll(downloads, 0o755))
	kept := filepath.Join(downloads, "Products.csv")
	must(t, os.WriteFile(kept, []byte("keep me"), 0o644))
	dir := csvViews(t, stock, "stock.view.json", "products", nil, nil)
	w := csvWindow(t, dir, "stock.view.json", database(t, filepath.Join(t.TempDir(), "stock.db")), stockSource(true))
	w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })
	w.press("export")
	w.until("the export's toast", func() bool { return len(w.toasts()) == 1 })
	if got, _ := os.ReadFile(kept); string(got) != "keep me" {
		t.Fatalf("the file there now holds %q", got)
	}
	written, err := os.ReadFile(filepath.Join(downloads, "Products (2).csv"))
	must(t, err)
	if !strings.HasPrefix(string(written), "Name,Qty,Price,Value\r\nCable,") {
		t.Fatalf("the new file holds %q", written)
	}
	if got := w.toasts(); len(got) != 1 || got[0] != "Exported Products: 3 rows saved to Products (2).csv" {
		t.Fatalf("the toasts say %q", got)
	}
}

// An import saves each row as the form would: the defaults fill what a row leaves
// empty, and the checks refuse a row a save would. A row its own checks refuse is
// skipped, and said by its row number and why; the rest land together.
func TestAnImportSavesEachRowAsAFormWould(t *testing.T) {
	bothWays(t, func(t *testing.T, generated bool) {
		out := logged(t)
		path := chooseFile(t, "members.csv")
		must(t, os.WriteFile(path, []byte(strings.Join([]string{
			"Name;E-mail;Level;Visits;Joined",
			"Lin;lin@example.com;;3;2026-01-05",
			";nobody@example.com;Adult;1;",
			"Pat;pat@example.com;Adult;-2;",
			"Sam;sam@example.com;Adult;lots;",
			strings.Repeat("n", 41) + ";;Adult;;",
			"Pat;pat@example.com;Adult;2;",
			"Jo;;Junior;;",
			"Al;;Senior;;",
		}, "\r\n")+"\r\n"), 0o644))
		dir := csvViews(t, members, "members.view.json", "members", nil, nil)
		w := csvWindow(t, dir, "members.view.json", database(t, filepath.Join(t.TempDir(), "members.db")), membersSource(generated))
		w.until("the seeded rows", func() bool { return len(w.memberRows()) == 2 })
		w.press("import")
		w.until("the import's toast", func() bool { return len(w.toasts()) == 1 })
		toasts := w.toasts()
		if want := "Imported Members: 4 imported, 4 skipped: row 3 Name is required; row 4 Visits must be 0 or more; row 5 Visits: lots is not a number; and 1 more"; toasts[0] != want {
			t.Fatalf("the toast says %q, want %q", toasts[0], want)
		}
		for _, said := range []string{
			"row 6 Name must be at most 40 characters",
		} {
			if !strings.Contains(out.String(), said) {
				t.Errorf("the log does not say %q:\n%s", said, out)
			}
		}
		w.until("the imported rows", func() bool { return len(w.memberRows()) == 6 })
		today := time.Now().Format(time.DateOnly)
		want := [][]string{
			{"Ada", "ada@example.com", "Senior", "12", "2024-03-01"},
			{"Al", "", "Senior", "0", today},
			{"Grace", "grace@example.com", "Junior", "0", today},
			{"Jo", "", "Junior", "0", today},
			{"Lin", "lin@example.com", "Adult", "3", "2026-01-05"},
			{"Pat", "pat@example.com", "Adult", "2", today},
		}
		if got := w.memberRows(); !slices.EqualFunc(got, want, slices.Equal) {
			t.Fatalf("after the import the table shows %v, want %v", got, want)
		}
	})
}

// What an export writes, an import reads back: a new database that imports a file
// another exported shows the same rows, dates and whole numbers included.
func TestAnExportImportsBackAsItWas(t *testing.T) {
	bothWays(t, func(t *testing.T, generated bool) {
		chooseFile(t, "members.csv")
		from := csvWindow(t, csvViews(t, members, "members.view.json", "members", nil, nil), "members.view.json",
			database(t, filepath.Join(t.TempDir(), "from.db")), membersSource(generated))
		from.until("the seeded rows", func() bool { return len(from.memberRows()) == 2 })
		from.press("export")
		from.until("the export's toast", func() bool { return len(from.toasts()) == 1 })

		unseeded := csvViews(t, members, "members.view.json", "members", nil, func(object map[string]any) { object["seed"] = false })
		to := csvWindow(t, unseeded, "members.view.json", database(t, filepath.Join(t.TempDir(), "to.db")), membersSource(generated))
		if got := to.memberRows(); len(got) != 0 {
			t.Fatalf("the new database starts with %v", got)
		}
		to.press("import")
		to.until("the import's toast", func() bool { return len(to.toasts()) == 1 })
		if got := to.toasts(); got[0] != "Imported Members: 2 imported" {
			t.Fatalf("the import says %q", got)
		}
		to.until("the imported rows", func() bool { return len(to.memberRows()) == 2 })
		if got, want := to.memberRows(), from.memberRows(); !slices.EqualFunc(got, want, slices.Equal) {
			t.Fatalf("imported %v from an export of %v", got, want)
		}
	})
}

// The rules that follow a create run for each imported row, as they do for a save,
// and a toast they show is shown once, saying how many more rows set it off.
func TestAnImportRunsTheRulesOfACreate(t *testing.T) {
	path := chooseFile(t, "products.csv")
	must(t, os.WriteFile(path, []byte("Name,Qty,Price\nPen,5,2\nInk,1,3\nPad,2,1\n"), 0o644))
	w := csvWindow(t, csvViews(t, stock, "stock.view.json", "products", nil, nil), "stock.view.json",
		database(t, filepath.Join(t.TempDir(), "stock.db")), stockSource(true))
	w.until("the seeded rows", func() bool { return len(w.tableRows()) == 3 })
	w.press("import")
	w.until("the import's toasts", func() bool { return len(w.toasts()) == 2 })
	if got, want := w.toasts(), []string{"Product added: Added Pen. (and 2 more)", "Imported Products: 3 imported"}; !slices.Equal(got, want) {
		t.Fatalf("the toasts say %q, want %q", got, want)
	}
	if got := w.tableRows(); len(got) != 6 || !slices.Equal(got[5], []string{"Pen", "5", "£2.00", "£10.00"}) {
		t.Fatalf("after the import the table shows %v", got)
	}
}

// A unique value taken by a record, or by an earlier row of the same file, refuses the
// import as a whole, as the store would, and says which row: the checks read the
// records once, not once a row, and nothing lands.
func TestAnImportClashRefusesTheWholeFile(t *testing.T) {
	for _, tc := range []struct{ name, file, said string }{
		{"a record's value", "Name,Email\nLin,lin@example.com\n,bad@example.com\nMo,ada@example.com\n", "row 4 Email must be unique; that value is already in use"},
		{"an earlier row's value", "Name,Email\nLin,lin@example.com\nJo,jo@example.com\nLin again,lin@example.com\n", "row 4 Email must be unique; that value is already in use"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := chooseFile(t, "members.csv")
			must(t, os.WriteFile(path, []byte(tc.file), 0o644))
			w := csvWindow(t, csvViews(t, members, "members.view.json", "members", nil, nil), "members.view.json",
				database(t, filepath.Join(t.TempDir(), "members.db")), membersSource(true))
			w.until("the seeded rows", func() bool { return len(w.memberRows()) == 2 })
			w.press("import")
			w.until("the import's toast", func() bool { return len(w.toasts()) == 1 })
			if got, want := w.toasts()[0], "Nothing imported into Members: "+tc.said; got != want {
				t.Fatalf("the toast says %q, want %q", got, want)
			}
			if got := w.memberRows(); len(got) != 2 {
				t.Fatalf("a refused import left %v", got)
			}
		})
	}
}

// TestTheStockAppExportsAndImportsCSV builds the stock app as its own module and runs
// it headless twice, as TestTheStockAppBuildsAndRuns does, its page's load event
// exporting the products to the file WAILS_CHOOSE_FILE names and then importing them
// back into the same database. It runs when FLUIDUI_BUILD_APPS=1.
func TestTheStockAppExportsAndImportsCSV(t *testing.T) {
	if os.Getenv("FLUIDUI_BUILD_APPS") != "1" {
		t.Skip("set FLUIDUI_BUILD_APPS=1 to build and run the slice's app")
	}
	home := t.TempDir()
	path := filepath.Join(t.TempDir(), "products.csv")
	t.Setenv(uihost.ChooseFileEnv, path)
	runStockOnLoad(t, "products.exportCSV", home)
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the built app exported nothing: %v", err)
	}
	if want := "Name,Qty,Price,Value\r\nCable,12,4.5,54\r\nHub,0,32,0\r\nMouse,3,19.99,59.97\r\n"; string(written) != want {
		t.Fatalf("the built app exported %q, want %q", written, want)
	}
	runStockOnLoad(t, "products.importCSV", home)
	config := map[string]string{"darwin": filepath.Join(home, "Library", "Application Support"), "windows": filepath.Join(home, "AppData")}[runtime.GOOS]
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	db := database(t, filepath.Join(config, "stock", "data.db"))
	products, err := data.OpenTable[stockProduct](db, "product")
	must(t, err)
	all, err := products.List()
	must(t, err)
	names := map[string]int{}
	for _, product := range all {
		names[product.Name]++
	}
	if len(all) != 6 || names["Cable"] != 2 || names["Hub"] != 2 || names["Mouse"] != 2 {
		t.Fatalf("after the import the database holds %+v, want the 3 samples twice", all)
	}
}

// runStockOnLoad builds the stock app with its page's load event running action, and
// runs it headless with home as its configuration folder.
func runStockOnLoad(t *testing.T, action, home string) {
	t.Helper()
	checkout, err := filepath.Abs("../../../..")
	must(t, err)
	project := filepath.Join(t.TempDir(), "stock")
	must(t, os.CopyFS(project, os.DirFS(stock)))
	view := filepath.Join(project, "views", "stock.view.json")
	content, err := os.ReadFile(view)
	must(t, err)
	var document map[string]any
	must(t, json.Unmarshal(content, &document))
	document["windows"].([]any)[0].(map[string]any)["root"].(map[string]any)["events"] = map[string]any{"load": action}
	content, err = json.Marshal(document)
	must(t, err)
	must(t, os.WriteFile(view, content, 0o644))
	module, err := os.ReadFile(filepath.Join(project, "go.mod"))
	must(t, err)
	module = bytes.Replace(module, []byte("=> ../../../../../.."), []byte("=> "+strconv.Quote(checkout)), 1)
	must(t, os.WriteFile(filepath.Join(project, "go.mod"), module, 0o644))
	sum, err := os.ReadFile(filepath.Join(checkout, "go.sum"))
	must(t, err)
	must(t, os.WriteFile(filepath.Join(project, "go.sum"), sum, 0o644))
	program := filepath.Join(project, "stock")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	build := exec.Command("go", "build", "-mod=mod", "-o", program, ".")
	build.Dir = project
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("the stock app does not build: %v\n%s", err, output)
	}
	run := exec.Command(program)
	run.Dir = project
	run.Env = append(os.Environ(), "XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "HOME="+home, "AppData="+filepath.Join(home, "AppData"))
	run.Env = append(run.Env, uihost.Shot{Path: filepath.Join(project, "shot.png")}.Environment()...)
	if output, err := hangguard.CombinedOutput(run, hangguard.Limit); err != nil {
		t.Fatalf("the stock app did not run %s: %v\n%s", action, err, output)
	}
}
