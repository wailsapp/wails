package commands

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/csvtool"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// inProcessCSV stands in for viewtool's -export-csv and -import-csv, with the same
// code, and keeps the development database in a folder of the test's own.
func inProcessCSV(t *testing.T) {
	t.Helper()
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("HOME", config)
	t.Setenv("AppData", config)
	before := dataCSVTool
	dataCSVTool = func(root, object, path string, content []byte) ([]byte, error) {
		views := filepath.Join(root, viewsDirectory)
		if path != "" && !strings.HasPrefix(path, config) {
			t.Fatalf("the tool reached a database outside the test: %s", path)
		}
		if content == nil {
			exported, err := csvtool.ExportCSV(views, object, path)
			if err != nil {
				return nil, err
			}
			return json.Marshal(exported)
		}
		imported, err := csvtool.ImportCSV(views, object, content, path)
		if err != nil {
			return nil, err
		}
		return json.Marshal(imported)
	}
	t.Cleanup(func() { dataCSVTool = before })
}

// csvProduct is a product object with a required name, a unique code, a quantity that
// is never below 0, a price, a rule that says each was added and one sample.
func csvProduct(t *testing.T, server *mcpServer) {
	t.Helper()
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, err := newObject(server.root, "product", []viewgen.FieldSpec{{Name: "Name", Type: "string", Required: true}, {Name: "Code", Type: "string"}, {Name: "Qty", Type: "int"}, {Name: "Price", Type: "float64"}})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "code", Unique: boolPtr(true)})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty", Min: floatPtr(0)})
	require.NoError(t, err)
	_, _, err = server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: "qty * price"})
	require.NoError(t, err)
	_, _, err = server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: auth, Object: "product", Rule: mcpDataRule{Name: "Added", On: []string{"create"},
		Actions: []any{map[string]any{"type": "notification.send", "params": map[string]any{"title": "Product added", "body": "Added ${event.name}."}}}}})
	require.NoError(t, err)
	_, _, err = server.dataSetSamples(ctx, nil, mcpDataSamplesInput{mcpAuthInput: auth, Object: "product", Samples: []map[string]any{{"name": "Cable", "code": "C1", "qty": float64(12), "price": 4.5}}, Seed: boolPtr(true)})
	require.NoError(t, err)
}

func floatPtr(number float64) *float64 { return &number }

// With no development database, an agent exports the samples and imports into them,
// each row saved as a form would save it: the rows its checks refuse are skipped with
// their row number and why, the rest are written to the data file as the Data tab
// writes samples, and the CLI writes the same bytes as the tool. A unique value that
// clashes refuses the file, and nothing is written.
func TestAnAgentImportsCSVIntoTheSamples(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	inProcessCSV(t)
	server, root := dataMCPProject(t)
	_, cli := dataMCPProject(t)
	csvProduct(t, server)
	csvProduct(t, &mcpServer{root: cli, token: "test"})
	ctx := context.Background()

	_, exported, err := server.dataExportCSV(ctx, nil, mcpDataExportCSVInput{Object: "product"})
	require.NoError(t, err)
	require.Equal(t, "samples", exported["from"])
	require.Equal(t, 1, exported["rows"])
	require.Equal(t, "Name,Code,Qty,Price,Value\r\nCable,C1,12,4.5,54\r\n", exported["csv"])

	file := "Name;Code;Qty;Price\nPen;P1;5;2\n;P2;1;1\nInk;P3;-2;3\nPad;P4;lots;1\nPad;P5;2;1.5\n"
	before := viewFiles(t, root)
	_, imported, err := server.dataImportCSV(ctx, nil, mcpDataImportCSVInput{mcpAuthInput: mcpAuthInput{Token: "test"}, Object: "product", CSV: file})
	require.NoError(t, err)
	require.Equal(t, "samples", imported["into"])
	require.Equal(t, float64(2), imported["imported"])
	require.Equal(t, "2 imported, 3 skipped: row 3 Name is required; row 4 Qty must be 0 or more; row 5 Qty: lots is not a number", imported["summary"])
	require.Len(t, imported["skipped"], 3)
	require.Equal(t, []any{"Product added: Added Pen."}, imported["notices"])
	require.Contains(t, imported["files"], "data/product.data.json")
	product, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), "product")
	require.NoError(t, err)
	require.Len(t, product.Samples, 3)
	require.Equal(t, map[string]any{"name": "Pen", "code": "P1", "qty": float64(5), "price": float64(2)}, product.Samples[1])
	require.NotEqual(t, before, viewFiles(t, root))

	working, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(working) })
	require.NoError(t, os.Chdir(cli))
	csvFile := filepath.Join(t.TempDir(), "products.csv")
	require.NoError(t, os.WriteFile(csvFile, []byte(file), 0o644))
	require.NoError(t, EditDataImportCSV(&EditDataImportCSVOptions{}, "product", csvFile))
	require.Equal(t, viewFiles(t, root), viewFiles(t, cli), "the CLI and the tool imported different samples")
	out := filepath.Join(t.TempDir(), "out.csv")
	require.NoError(t, EditDataExportCSV(&EditDataExportCSVOptions{Out: out}, "product"))
	_, exported, err = server.dataExportCSV(ctx, nil, mcpDataExportCSVInput{Object: "product"})
	require.NoError(t, err)
	written, err := os.ReadFile(out)
	require.NoError(t, err)
	require.Equal(t, exported["csv"], string(written), "the CLI and the tool exported different files")
	require.Error(t, EditDataExportCSV(&EditDataExportCSVOptions{Out: out}, "product"), "an export replaced a file")

	before = viewFiles(t, root)
	_, _, err = server.dataImportCSV(ctx, nil, mcpDataImportCSVInput{mcpAuthInput: mcpAuthInput{Token: "test"}, Object: "product", CSV: "Name,Code\nLamp,L1\nCord,C1\n"})
	require.EqualError(t, err, "Nothing imported: row 3 Code must be unique; that value is already in use")
	require.Equal(t, before, viewFiles(t, root), "a refused import wrote")
	_, _, err = server.dataImportCSV(ctx, nil, mcpDataImportCSVInput{Object: "product", CSV: "Name\nLamp\n"})
	require.Error(t, err, "an import needs the token")
	_, _, err = server.dataImportCSV(ctx, nil, mcpDataImportCSVInput{mcpAuthInput: mcpAuthInput{Token: "test"}, Object: "product", CSV: "Colour\nRed\n"})
	require.ErrorContains(t, err, "is a field")
	require.Equal(t, before, viewFiles(t, root))
}

// With a development database that holds the object's table, an agent's import lands
// there, through the data-source's own import, and the data file is not touched; an
// export reads the records there.
func TestAnAgentImportsCSVIntoTheDevelopmentDatabase(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	inProcessCSV(t)
	server, root := dataMCPProject(t)
	csvProduct(t, server)
	ctx := context.Background()
	path, err := viewgen.DatabasePath(filepath.Join(root, viewsDirectory))
	require.NoError(t, err)
	// The application's first run makes its table, with the samples.
	db, err := data.OpenFile(path)
	require.NoError(t, err)
	_, _, err = datasource.ExportCSV(db, os.DirFS(filepath.Join(root, viewsDirectory)), ".", "product")
	require.NoError(t, err)
	require.NoError(t, db.Close())

	before := viewFiles(t, root)
	_, imported, err := server.dataImportCSV(ctx, nil, mcpDataImportCSVInput{mcpAuthInput: mcpAuthInput{Token: "test"}, Object: "product", CSV: "Name,Code,Qty,Price\nPen,P1,5,2\n,P2,1,1\n"})
	require.NoError(t, err)
	require.Equal(t, "database", imported["into"])
	require.Equal(t, "1 imported, 1 skipped: row 3 Name is required", imported["summary"])
	require.Equal(t, []any{"Product added: Added Pen."}, imported["notices"])
	require.Equal(t, before, viewFiles(t, root), "an import into the database wrote the data file")
	_, exported, err := server.dataExportCSV(ctx, nil, mcpDataExportCSVInput{Object: "product"})
	require.NoError(t, err)
	require.Equal(t, "database", exported["from"])
	require.Equal(t, "Name,Code,Qty,Price,Value\r\nCable,C1,12,4.5,54\r\nPen,P1,5,2,10\r\n", exported["csv"])
	_, samples, err := server.dataExportCSV(ctx, nil, mcpDataExportCSVInput{Object: "product", Samples: true})
	require.NoError(t, err)
	require.Equal(t, "samples", samples["from"])
	require.Equal(t, 1, samples["rows"])
	_, _, err = server.dataImportCSV(ctx, nil, mcpDataImportCSVInput{mcpAuthInput: mcpAuthInput{Token: "test"}, Object: "product", CSV: "Name,Code\nLamp,P1\n"})
	require.EqualError(t, err, "Nothing imported: row 2 Code must be unique; that value is already in use")
}

// In a real project, export-csv and import-csv run viewtool through the project's
// go.mod: on the samples, and then on the development database once there is one.
func TestCSVRunsInTheProject(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	// The go this runs keeps its settings, modules and cache where they are as HOME
	// and XDG_CONFIG_HOME move.
	kept := []string{"GOENV", "GOPATH", "GOMODCACHE", "GOCACHE"}
	goenv, err := exec.Command("go", append([]string{"env"}, kept...)...).Output()
	require.NoError(t, err)
	values := strings.Split(strings.TrimSpace(string(goenv)), "\n")
	require.Len(t, values, len(kept))
	for i, name := range kept {
		t.Setenv(name, strings.TrimSpace(values[i]))
	}
	cleanGit(t)
	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("HOME", config) // macOS keeps a user's config under HOME, not XDG_CONFIG_HOME
	t.Setenv("AppData", config)
	root := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.SkipGoModTidy, options.NoGit = "fluid-views", false, true
	})
	require.NoError(t, os.Chdir(root))
	require.NoError(t, EditDataNew(&EditDataNewOptions{Fields: "name!,qty:int"}, "product"))
	require.NoError(t, EditDataSamples(&EditDataSamplesOptions{Seed: true}, "product", `[{"name": "Cable", "qty": 12}]`))
	exported, err := exportCSV(".", "product", false)
	require.NoError(t, err)
	require.Equal(t, CSVExport{Object: "product", From: "samples", Rows: 1, CSV: "Name,Qty\r\nCable,12\r\n"}, exported)
	imported, err := importCSV(".", "product", []byte("Name,Qty\nPen,5\n,2\n"), false)
	require.NoError(t, err)
	require.Equal(t, "1 imported, 1 skipped: row 3 Name is required", imported.Summary)
	require.Equal(t, "samples", imported.Into)

	path, err := viewgen.DatabasePath(viewsDirectory)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(path, config), "the database is the test's: %s", path)
	db, err := data.OpenFile(path)
	require.NoError(t, err)
	_, _, err = datasource.ExportCSV(db, os.DirFS(viewsDirectory), ".", "product")
	require.NoError(t, err)
	require.NoError(t, db.Close())
	imported, err = importCSV(".", "product", []byte("Name,Qty\nInk,1\n"), false)
	require.NoError(t, err)
	require.Equal(t, "database", imported.Into)
	exported, err = exportCSV(".", "product", false)
	require.NoError(t, err)
	require.Equal(t, "Name,Qty\r\nCable,12\r\nPen,5\r\nInk,1\r\n", exported.CSV)
}
