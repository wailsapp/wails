package datasource

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// ImportCSV and ExportCSV do what a data-source's importCSV and exportCSV do, with no
// window: on an application's database, for a tool such as wails3 edit data import-csv.
// The data files are read from a views folder, and each object runs on a type made
// from its file, as wails3 dev runs one the build is behind. No schedule runs, and
// nothing is shown: what the rules would show is returned.

// CSVImport is what an import did.
type CSVImport struct {
	// Object is what the rows were imported into, as a person reads it.
	Object   string
	Imported int
	// Skipped are the rows the import refused, each by its row number in the file,
	// counting the header as row 1, and why.
	Skipped []CSVSkip
	// Refused is set when nothing was imported because the file as a whole was
	// refused, as when a unique value clashes, and says why.
	Refused string
	// Notices are what the rules that ran would have shown, once each.
	Notices []string
}

// CSVSkip is a row an import refused.
type CSVSkip struct {
	Row     int
	Problem string
}

// Summary says what an import did, as the toast an application shows does: "4
// imported, 2 skipped: row 3 Name is required; row 5 Visits must be 0 or more".
func (i CSVImport) Summary() string {
	if i.Refused != "" {
		return "Nothing imported: " + i.Refused
	}
	return i.report().Summary()
}

func (i CSVImport) report() datacsv.Report {
	report := datacsv.Report{Object: i.Object, Imported: i.Imported, Failed: i.Refused}
	for _, skip := range i.Skipped {
		report.Problems = append(report.Problems, datacsv.RowProblem{Line: skip.Row, Problem: skip.Problem})
	}
	return report
}

// ImportCSV adds a record of object to db for each row of content, a CSV file, as a
// data-source's importCSV does: each row is saved as a new record, its defaults, rules
// and checks and all, and a row they refuse is skipped with why. A unique value that
// clashes refuses the file as a whole. The rows that pass land together. files holds
// the views folder, folder, with its data files.
func ImportCSV(db *data.DB, files fs.FS, folder, object string, content []byte) (CSVImport, error) {
	source, stop, err := csvSource(db, files, folder, object)
	if err != nil {
		return CSVImport{}, err
	}
	defer stop()
	file, err := datacsv.Parse(content)
	if err != nil {
		return CSVImport{}, err
	}
	var notices []string
	source.notify = func(toast view.Toast) {
		notices = append(notices, strings.TrimSuffix(toast.Title+": "+toast.Description, ": "))
	}
	report := source.importRows(file)
	done := CSVImport{Object: report.Object, Imported: report.Imported, Refused: report.Failed, Notices: notices}
	for _, problem := range report.Problems {
		done.Skipped = append(done.Skipped, CSVSkip{Row: problem.Line, Problem: problem.Problem})
	}
	if done.Refused != "" {
		done.Imported, done.Notices = 0, nil
	}
	return done, nil
}

// ExportCSV is a CSV file of object's records in db, as a data-source's exportCSV
// writes them from a view with no table of them: every field but the key, then every
// computed value, each cell as a view shows it. It returns how many records it holds.
func ExportCSV(db *data.DB, files fs.FS, folder, object string) ([]byte, int, error) {
	source, stop, err := csvSource(db, files, folder, object)
	if err != nil {
		return nil, 0, err
	}
	defer stop()
	content, count := source.csvContent(view.CSVExport{})
	return content, count, nil
}

// csvSource is a data-source of name on db, as a project connects one with no generated
// struct, but with no view and no schedules, and what stops it following the records
// its values read. Every data file is read, as a rule may create a record of another
// object and a value may read one. A table the application has not made yet is made,
// and takes the samples if its file seeds it, as the application's first run would.
func csvSource(db *data.DB, files fs.FS, folder, name string) (*Source[any], func(), error) {
	definitions, problems := readDefinitions(files, folder)
	if len(problems) > 0 {
		return nil, nil, errors.Join(problems...)
	}
	if definitions[name] == nil {
		return nil, nil, fmt.Errorf("there is no data file %s", path.Join(folder, dataobject.Folder, name+dataobject.Extension))
	}
	p := &Project{bindings: view.NewBindings(), db: db, objects: map[string]*object{}, connections: map[string]*connection{}, warned: map[string]bool{}}
	set := p.compile(definitions)
	for _, file := range sortedKeys(definitions) {
		if err := p.settle(file, definitions[file], set, false); err != nil {
			return nil, nil, err
		}
	}
	known := p.objects[name]
	has, err := db.Has(known.table)
	if err != nil {
		return nil, nil, err
	}
	store, err := data.OpenType(db, known.table, known.shape)
	if err != nil {
		return nil, nil, err
	}
	if err := store.Unique(goNames(store.RowType(), known.logic.Unique())...); err != nil {
		return nil, nil, err
	}
	if !has && known.definition.Seed {
		if err := seed(store, known.definition, known.logic); err != nil {
			return nil, nil, err
		}
	}
	// What its values read of the other objects.
	related, version, options, stop, err := p.reading(known.logic, known.definition)
	if err != nil {
		return nil, nil, err
	}
	source, err := New(store)
	if err != nil {
		stop()
		return nil, nil, err
	}
	source.logic, source.records, source.definition = known.logic, &records{p: p}, known.definition
	source.related, source.version, source.options = related, version, options
	return source, stop, nil
}
