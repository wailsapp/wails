package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// wails3 edit data export-csv and import-csv, and wails_data_export_csv and
// wails_data_import_csv, do what a data-source's exportCSV and importCSV do in the
// application, on the project's development database, the one wails3 dev runs on, or
// on the samples when it has none yet. An import saves each row as a new record would
// be saved, through the defaults, rules and checks; a row they refuse is skipped, by
// its row number and why, and a unique value that clashes refuses the file. An import
// of the samples writes the records it made to the data file, as the Data tab writes
// samples. Both run in the project through viewtool, as the CLI links no data logic.

// EditDataExportCSVOptions say what to export, and where to.
type EditDataExportCSVOptions struct {
	Samples bool   `name:"samples" description:"Export the samples, even when the project has a development database"`
	Out     string `name:"out" description:"Write the CSV to this new file, which must not be there yet, rather than in the result"`
}

// EditDataImportCSVOptions say what to import into.
type EditDataImportCSVOptions struct {
	Samples bool `name:"samples" description:"Import into the samples, even when the project has a development database"`
}

// CSVExport is a CSV file of an object's records, from the database or the samples.
type CSVExport struct {
	Object string `json:"object"`
	From   string `json:"from"`
	Rows   int    `json:"rows"`
	CSV    string `json:"csv,omitempty"`
	File   string `json:"file,omitempty"`
}

// CSVSkip is a row an import refused, by its row number in the file, the header row 1.
type CSVSkip struct {
	Row     int    `json:"row"`
	Problem string `json:"problem"`
}

// CSVImport is what an import did: how many records it imported, into the database or
// the samples, the rows it skipped and why, and what the rules said. An import of the
// samples also says what it wrote, as a data change does.
type CSVImport struct {
	Object   string    `json:"object"`
	Into     string    `json:"into"`
	Imported int       `json:"imported"`
	Skipped  []CSVSkip `json:"skipped"`
	Refused  string    `json:"refused,omitempty"`
	Summary  string    `json:"summary"`
	Notices  []string  `json:"notices"`
	// Samples are the records an import of the samples made, as the data file keeps
	// them. They are written there.
	Samples []map[string]any `json:"samples,omitempty"`
	Files   []string         `json:"files,omitempty"`
	Rebuild bool             `json:"rebuild,omitempty"`
	Why     string           `json:"why,omitempty"`
}

// csvDatabase is the development database an object's records are in, or "" to use
// the samples: when asked to, or when there is none. Tests replace it.
var csvDatabase = func(root string, samples bool) (string, error) {
	if samples {
		return "", nil
	}
	path, err := viewgen.DatabasePath(filepath.Join(root, viewsDirectory))
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return path, nil
}

// dataCSVTool runs viewtool's -export-csv, or with content -import-csv, in the project:
// on the database at path, or on the samples when path is empty. Tests replace it.
var dataCSVTool = func(root, object, path string, content []byte) ([]byte, error) {
	modules, err := toolModuleFlags(root)
	if err != nil {
		return nil, err
	}
	backend, environment := toolBackend(root)
	args := []string{viewToolMain, "-dir", viewsDirectory, "-export-csv", object}
	if content != nil {
		args = []string{viewToolMain, "-dir", viewsDirectory, "-import-csv", object, "-csv", "-"}
	}
	if path != "" {
		args = append(args, "-db", path)
	}
	command := exec.Command("go", slices.Concat([]string{"run"}, modules, backend, args)...)
	command.Dir = root
	command.Env = slices.Concat(os.Environ(), toolTarget(runtime.GOOS), environment)
	if content != nil {
		command.Stdin = bytes.NewReader(content)
	}
	var output, failure bytes.Buffer
	command.Stdout, command.Stderr = &output, &failure
	if err := command.Run(); err != nil {
		var said []string
		for _, line := range strings.Split(failure.String(), "\n") {
			if !toolNoise(line) {
				said = append(said, line)
			}
		}
		if len(said) == 0 {
			return nil, err
		}
		return nil, errors.New(strings.TrimSpace(strings.Join(said, "\n")))
	}
	return output.Bytes(), nil
}

// exportCSV is a CSV file of an object's records.
func exportCSV(root, object string, samples bool) (CSVExport, error) {
	if _, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), object); err != nil {
		return CSVExport{}, err
	}
	path, err := csvDatabase(root, samples)
	if err != nil {
		return CSVExport{}, err
	}
	output, err := dataCSVTool(root, object, path, nil)
	if err != nil {
		return CSVExport{}, err
	}
	var exported CSVExport
	if err := json.Unmarshal(output, &exported); err != nil {
		return CSVExport{}, fmt.Errorf("the export said something unexpected: %w: %s", err, bytes.TrimSpace(output))
	}
	return exported, nil
}

// importCSV imports a CSV file's rows into an object's records, and writes what an
// import of the samples made to the data file. A file refused as a whole is an error,
// saying why, and nothing is imported.
func importCSV(root, object string, content []byte, samples bool) (CSVImport, error) {
	if _, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), object); err != nil {
		return CSVImport{}, err
	}
	if len(bytes.TrimSpace(content)) == 0 {
		return CSVImport{}, errors.New("the CSV file is empty: give a header row of field names or labels, and a row for each record")
	}
	path, err := csvDatabase(root, samples)
	if err != nil {
		return CSVImport{}, err
	}
	output, err := dataCSVTool(root, object, path, content)
	if err != nil {
		return CSVImport{}, err
	}
	var imported CSVImport
	if err := json.Unmarshal(output, &imported); err != nil {
		return CSVImport{}, fmt.Errorf("the import said something unexpected: %w: %s", err, bytes.TrimSpace(output))
	}
	if imported.Skipped == nil {
		imported.Skipped = []CSVSkip{}
	}
	if imported.Notices == nil {
		imported.Notices = []string{}
	}
	if imported.Refused != "" {
		return imported, errors.New(imported.Summary)
	}
	if imported.Into == "samples" && len(imported.Samples) > 0 {
		change, err := updateData(root, object, false, func(o *dataobject.Object) error {
			return viewgen.ApplySamples(o, append(slices.Clone(o.Samples), imported.Samples...), nil)
		})
		if err != nil {
			return CSVImport{}, err
		}
		imported.Files, imported.Rebuild, imported.Why = change.Files, change.Rebuild, change.Why
	}
	return imported, nil
}

// EditDataExportCSV prints a CSV file of an object's records, or writes it to a new
// file.
func EditDataExportCSV(options *EditDataExportCSVOptions, object string) error {
	return editCodeCommand(func() error {
		exported, err := exportCSV(".", object, options.Samples)
		if err != nil {
			return err
		}
		if options.Out != "" {
			if err := writeNewFile(options.Out, []byte(exported.CSV)); err != nil {
				return err
			}
			exported.CSV, exported.File = "", options.Out
		}
		return printJSON(exported)
	})
}

// writeNewFile writes a file that must not be there yet, as an export never replaces a
// file it was not asked to.
func writeNewFile(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s is there already, and an export does not replace a file: give a new name", path)
	}
	if err != nil {
		return err
	}
	if _, err := file.Write(content); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// EditDataImportCSV imports the rows of a CSV file, or of standard input for -, into
// an object's records.
func EditDataImportCSV(options *EditDataImportCSVOptions, object, file string) error {
	return editCodeCommand(func() error {
		var content []byte
		var err error
		if file == "-" {
			content, err = io.ReadAll(os.Stdin)
		} else {
			content, err = os.ReadFile(file)
		}
		if err != nil {
			return err
		}
		imported, err := importCSV(".", object, content, options.Samples)
		if printed := printJSON(imported); err == nil {
			err = printed
		}
		return err
	})
}

type mcpDataExportCSVInput struct {
	Path    string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object  string `json:"object" jsonschema:"The data file's name, such as product"`
	Samples bool   `json:"samples,omitempty" jsonschema:"Export the samples, even when the project has a development database"`
}

type mcpDataImportCSVInput struct {
	mcpAuthInput
	Path    string `json:"path,omitempty" jsonschema:"Project directory within the allowed root"`
	Object  string `json:"object" jsonschema:"The data file's name, such as product"`
	CSV     string `json:"csv" jsonschema:"The CSV file's text: a header row of field names or labels, then a row for each record. Commas, semicolons or tabs separate the cells"`
	Samples bool   `json:"samples,omitempty" jsonschema:"Import into the samples, even when the project has a development database"`
}

func (s *mcpServer) addDataCSVTools(server *mcp.Server, readOnly, changing *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_export_csv", Description: "Export a data object's records as CSV text, as an Export CSV button does in the application: every field but the key, then every computed value, each cell as a view shows it. The records are those of the project's development database, the one wails3 dev runs on, or the samples when there is none yet (from says which). It runs in the project, so the first call compiles for a minute.", Annotations: readOnly}, s.dataExportCSV)
	mcp.AddTool(server, &mcp.Tool{Name: "wails_data_import_csv", Description: "Import CSV text into a data object's records, as an Import CSV button does in the application: each row is saved as a new record would be, so the defaults fill what it leaves empty, the rules run and the field checks judge it. A row they refuse is skipped, and the answer gives its row number and why; a unique value that clashes refuses the whole file. The records go into the project's development database, the one wails3 dev runs on, or into the samples when there is none yet (into says which), and then the data file is written. It runs in the project, so the first call compiles for a minute.", Annotations: changing}, s.dataImportCSV)
}

func (s *mcpServer) dataExportCSV(_ context.Context, _ *mcp.CallToolRequest, in mcpDataExportCSVInput) (*mcp.CallToolResult, map[string]any, error) {
	root, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	exported, err := exportCSV(root, in.Object, in.Samples)
	if err != nil {
		return nil, nil, err
	}
	return nil, map[string]any{"object": exported.Object, "from": exported.From, "rows": exported.Rows, "csv": exported.CSV}, nil
}

func (s *mcpServer) dataImportCSV(_ context.Context, _ *mcp.CallToolRequest, in mcpDataImportCSVInput) (*mcp.CallToolResult, map[string]any, error) {
	if err := s.authorize(in.Token); err != nil {
		return nil, nil, err
	}
	root, err := s.viewProject(in.Path)
	if err != nil {
		return nil, nil, err
	}
	imported, err := importCSV(root, in.Object, []byte(in.CSV), in.Samples)
	if err != nil {
		return nil, nil, err
	}
	var result map[string]any
	encoded, err := json.Marshal(imported)
	if err == nil {
		err = json.Unmarshal(encoded, &result)
	}
	return nil, result, err
}
