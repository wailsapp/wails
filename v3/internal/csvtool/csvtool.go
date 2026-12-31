// Package csvtool is wails3 edit data export-csv and import-csv, which need the code an
// application runs its data with, which the CLI does not link: viewtool's -export-csv
// and -import-csv run them in the project. On a development database that holds the
// object's table they run through a data-source's own export and import, as the
// application does; otherwise on the samples, as Constructor's Preview holds them,
// through Preview's import. What an import of the samples made is returned for the CLI
// to write to the data file, through the viewgen function the Data tab writes samples
// with.
package csvtool

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// From the database, or the samples.
const (
	Database = "database"
	Samples  = "samples"
)

// Export is a CSV file of an object's records.
type Export struct {
	Object string `json:"object"`
	From   string `json:"from"`
	Rows   int    `json:"rows"`
	CSV    string `json:"csv"`
}

// Import is what an import did. Samples are the records an import of the samples made,
// as a data file keeps them, to follow the samples it has.
type Import struct {
	Object   string               `json:"object"`
	Into     string               `json:"into"`
	Imported int                  `json:"imported"`
	Skipped  []datasource.CSVSkip `json:"skipped"`
	Refused  string               `json:"refused,omitempty"`
	Summary  string               `json:"summary"`
	Notices  []string             `json:"notices"`
	Samples  []map[string]any     `json:"samples,omitempty"`
}

// ExportCSV is a CSV file of object's records: those of the database at path, or the
// samples when path is empty or its database has no table for the object yet. folder
// is the views folder.
func ExportCSV(folder, object, path string) (Export, error) {
	definition, objects, err := readObjects(folder, object)
	if err != nil {
		return Export{}, err
	}
	db, err := openTable(path, definition.Table)
	if err != nil {
		return Export{}, err
	}
	if db != nil {
		defer db.Close()
		content, rows, err := datasource.ExportCSV(db, os.DirFS(folder), ".", object)
		if err != nil {
			return Export{}, err
		}
		return Export{Object: object, From: Database, Rows: rows, CSV: string(content)}, nil
	}
	memory, err := datalogic.NewSampleMemory(objects...)
	if err != nil {
		return Export{}, err
	}
	logic, err := memory.Logic(object)
	if err != nil {
		return Export{}, err
	}
	var headers, names []string
	for _, field := range definition.Fields {
		if !field.Key {
			headers, names = append(headers, field.Title()), append(names, dataobject.ViewName(field.Name))
		}
	}
	for _, computed := range definition.Computed {
		label := computed.Label
		if label == "" {
			label = computed.Name
		}
		headers, names = append(headers, label), append(names, dataobject.ViewName(computed.Name))
	}
	records := [][]string{}
	for _, record := range memory.Rows(object) {
		shown := logic.Row(record)
		cells := make([]string, len(names))
		for i, name := range names {
			cells[i] = shown[name]
		}
		records = append(records, cells)
	}
	return Export{Object: object, From: Samples, Rows: len(records), CSV: string(datacsv.Encode(headers, records))}, nil
}

// ImportCSV imports the rows of content, a CSV file, into object's records: those of
// the database at path, or the samples when path is empty or its database has no table
// for the object yet. folder is the views folder.
func ImportCSV(folder, object string, content []byte, path string) (Import, error) {
	definition, objects, err := readObjects(folder, object)
	if err != nil {
		return Import{}, err
	}
	db, err := openTable(path, definition.Table)
	if err != nil {
		return Import{}, err
	}
	if db != nil {
		defer db.Close()
		done, err := datasource.ImportCSV(db, os.DirFS(folder), ".", object, content)
		if err != nil {
			return Import{}, err
		}
		notices := done.Notices
		if notices == nil {
			notices = []string{}
		}
		return Import{Object: object, Into: Database, Imported: done.Imported, Skipped: done.Skipped, Refused: done.Refused,
			Summary: done.Summary(), Notices: notices}, nil
	}
	file, err := datacsv.Parse(content)
	if err != nil {
		return Import{}, err
	}
	memory, err := datalogic.NewSampleMemory(objects...)
	if err != nil {
		return Import{}, err
	}
	had := len(memory.Rows(object))
	report, outcome, err := memory.ImportCSV(object, label(object), file)
	if err != nil {
		return Import{}, err
	}
	done := Import{Object: object, Into: Samples, Imported: report.Imported, Refused: report.Failed, Summary: report.Summary(), Notices: []string{}}
	if report.Failed != "" {
		done.Summary = "Nothing imported: " + report.Failed
	}
	for _, problem := range report.Problems {
		done.Skipped = append(done.Skipped, datasource.CSVSkip{Row: problem.Line, Problem: problem.Problem})
	}
	for _, notice := range outcome.Effects.Notices {
		done.Notices = append(done.Notices, strings.TrimSuffix(notice.Title+": "+notice.Body, ": "))
	}
	if report.Failed == "" {
		for _, record := range memory.Rows(object)[had:] {
			done.Samples = append(done.Samples, asSample(definition, record))
		}
	}
	return done, nil
}

// asSample is a record as a data file's sample holds it: its fields by ID, without the
// key memory gave it, which the application gives a seeded record itself.
func asSample(object *dataobject.Object, record map[string]any) map[string]any {
	sample := map[string]any{}
	for _, field := range object.Fields {
		if value, given := record[field.ID]; given && !field.Key && value != nil {
			sample[field.ID] = value
		}
	}
	return sample
}

// readObjects reads every data file of the views folder, and finds the one asked for.
func readObjects(folder, object string) (*dataobject.Object, []*dataobject.Object, error) {
	dir := filepath.Join(folder, dataobject.Folder)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	var found *dataobject.Object
	var objects []*dataobject.Object
	for _, entry := range entries {
		file, ok := strings.CutSuffix(entry.Name(), dataobject.Extension)
		if !ok || entry.IsDir() {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, nil, err
		}
		parsed, err := dataobject.Parse(file, content)
		if err == nil {
			err = parsed.Validate()
		}
		if err != nil {
			return nil, nil, err
		}
		objects = append(objects, parsed)
		if file == object {
			found = parsed
		}
	}
	if found == nil {
		return nil, nil, fmt.Errorf("there is no data object %s in %s", object, dir)
	}
	return found, objects, nil
}

// openTable opens the database at path when it is there and holds table, and is nil
// otherwise: it never makes a database, nor a table, which only the application does.
func openTable(path, table string) (*data.DB, error) {
	if path == "" {
		return nil, nil
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	db, err := data.OpenFile(path)
	if err != nil {
		return nil, err
	}
	has, err := db.Has(table)
	if err != nil || !has {
		db.Close()
		return nil, err
	}
	return db, nil
}

// label is what a report calls an object's records, as a data-source's are called.
func label(object string) string {
	if object == "" {
		return "Rows"
	}
	return strings.ToUpper(object[:1]) + object[1:]
}
