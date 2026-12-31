package datasource

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// A data-source's exportCSV writes the rows it shows to a CSV file the person chooses,
// as the view shows them (see view/csv.go), and importCSV adds a row for each record of
// one. An import is a save of each row: the data file's defaults fill it, its rules
// run before and after the write, and its checks judge it, so a file cannot put in
// what a form could not. A row they refuse is skipped, with its row number and why;
// the rest land together, in one transaction, and the person is told how many.

// errNoChooser is chooseFile's answer where there is no file chooser to show.
var errNoChooser = errors.New("there is no file chooser to show")

// chooseFile asks for a file: one to save, suggesting a name, or one to open. "" is a
// cancel. The file uihost.ChooseFileEnv names answers without asking, for a test or a
// tool driving the application headless.
func chooseFile(save bool, suggested string) (string, error) {
	if path, ok := uihost.ChosenFile(); ok {
		return path, nil
	}
	app := application.Get()
	if app == nil || app.Dialog == nil {
		return "", errNoChooser
	}
	if save {
		return app.Dialog.SaveFile().SetFilename(suggested).AddFilter("CSV files", "*.csv").CanCreateDirectories(true).PromptForSingleSelection()
	}
	return app.Dialog.OpenFile().SetTitle("Import CSV").AddFilter("CSV files", "*.csv").CanChooseFiles(true).PromptForSingleSelection()
}

// label is what the person calls the records: the data-source's name, as a heading.
func (s *Source[T]) label() string {
	name := s.name
	if name == "" && s.definition != nil {
		name = s.definition.File
	}
	if name == "" {
		return "rows"
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// shownRows are the rows the data-source shows, in its order.
func (s *Source[T]) shownRows() []T {
	if s.shown != nil {
		return s.shown.Get()
	}
	return s.Rows.Get()
}

// csvColumns are the columns an export writes: those the view asks for, or else every
// field but the key and then every computed value.
func (s *Source[T]) csvColumns(asked []view.CSVColumn) []view.CSVColumn {
	if len(asked) > 0 || s.definition == nil {
		return asked
	}
	var columns []view.CSVColumn
	for _, field := range s.definition.Fields {
		if !field.Key {
			columns = append(columns, view.CSVColumn{Field: dataobject.ViewName(field.Name), Label: fieldLabel(field)})
		}
	}
	for _, computed := range s.definition.Computed {
		label := computed.Label
		if label == "" {
			label = computed.Name
		}
		columns = append(columns, view.CSVColumn{Field: dataobject.ViewName(computed.Name), Label: label})
	}
	return columns
}

func fieldLabel(field dataobject.Field) string {
	if field.Label != "" {
		return field.Label
	}
	return field.Name
}

// csvField is the data file's field a view names, if it is one.
func (s *Source[T]) csvField(name string) (dataobject.Field, bool) {
	if s.definition == nil {
		return dataobject.Field{}, false
	}
	for _, field := range s.definition.Fields {
		if dataobject.ViewName(field.Name) == name {
			return field, true
		}
	}
	return dataobject.Field{}, false
}

// csvCell is what a row gives a column of a file: a field's value as a view shows it,
// as Preview writes it too, or the text of a computed value or anything else the row
// shows. shown is the row's fields as a view shows them, when the source has a data
// file's logic.
func (s *Source[T]) csvCell(row T, shown map[string]string, column string) string {
	if text, ok := shown[column]; ok {
		return text
	}
	if field, ok := s.csvField(column); ok {
		if value, found := fieldValue(row, field.ID); found {
			return datacsv.Cell(value)
		}
	}
	if text, ok := viewdoc.RowField(row, column); ok {
		return text
	}
	if s.logic != nil {
		if text, ok := s.computed(row, column); ok {
			return text
		}
	}
	return ""
}

// fieldValue is a record's field by its ID.
func fieldValue(record any, id string) (any, bool) {
	held := reflect.ValueOf(record)
	for held.Kind() == reflect.Interface || held.Kind() == reflect.Pointer {
		if held.IsNil() {
			return nil, false
		}
		held = held.Elem()
	}
	if held.Kind() != reflect.Struct {
		return nil, false
	}
	for i := range held.NumField() {
		if fieldID(held.Type().Field(i)) == id {
			return held.Field(i).Interface(), true
		}
	}
	return nil, false
}

// exportCSV writes what the view shows of the rows to a file the person chooses. With
// no chooser to ask, it writes a new file in their Downloads folder, never replacing
// one.
func (s *Source[T]) exportCSV(shown view.CSVExport) error {
	content, count := s.csvContent(shown)
	name := datacsv.SafeFileName("", s.label()+".csv")
	path, err := chooseFile(true, name)
	switch {
	case errors.Is(err, errNoChooser):
		dir, err := datacsv.FallbackDir()
		if err != nil {
			return err
		}
		if path, err = datacsv.WriteNew(dir, name, content); err != nil {
			return err
		}
	case err != nil:
		return err
	case path == "":
		return nil // the person cancelled
	default:
		// The chooser asked before a file was replaced. It is replaced whole.
		if err := datacsv.WriteWhole(path, content); err != nil {
			return err
		}
	}
	said := fmt.Sprintf("%d rows saved to %s", count, filepath.Base(path))
	if count == 1 {
		said = "1 row saved to " + filepath.Base(path)
	}
	s.showToast(view.Toast{Title: "Exported " + s.label(), Description: said})
	return nil
}

// csvContent is a CSV file of what the view shows of the rows, and how many rows it
// holds.
func (s *Source[T]) csvContent(shown view.CSVExport) ([]byte, int) {
	rows := s.shownRows()
	indexes := make([]int, len(rows))
	for i := range indexes {
		indexes[i] = i
	}
	if shown.Pick != nil {
		indexes = shown.Pick(len(rows), func(row int, name string) (string, bool) {
			if text, ok := viewdoc.RowField(rows[row], name); ok {
				return text, true
			}
			if s.logic != nil {
				return s.computed(rows[row], name)
			}
			return "", false
		})
	}
	columns := s.csvColumns(shown.Columns)
	headers := make([]string, len(columns))
	for i, column := range columns {
		headers[i] = column.Label
	}
	records := make([][]string, 0, len(indexes))
	for _, at := range indexes {
		var shown map[string]string
		if s.logic != nil {
			shown = s.logic.Row(datalogic.Values(rows[at]))
		}
		record := make([]string, len(columns))
		for i, column := range columns {
			record[i] = s.csvCell(rows[at], shown, column.Field)
		}
		records = append(records, record)
	}
	return datacsv.Encode(headers, records), len(records)
}

// showToast shows the person a toast, where the source has somewhere to show one.
func (s *Source[T]) showToast(toast view.Toast) {
	if s.notify != nil {
		s.notify(toast)
	}
}

// importCSV adds a row for each record of a CSV file the person chooses, and says how
// many it added and why it skipped the rest.
func (s *Source[T]) importCSV() error {
	path, err := chooseFile(false, "")
	switch {
	case errors.Is(err, errNoChooser):
		return errors.New("importing a CSV file needs a file chooser, and there is none here")
	case err != nil || path == "":
		return err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	file, err := datacsv.Parse(content)
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	report := s.importRows(file)
	title := "Imported " + s.label()
	if report.Imported == 0 {
		title = "Nothing imported into " + s.label()
	}
	toast := view.Toast{Title: title, Description: report.Summary()}
	if report.Failed != "" {
		toast.Description = report.Failed
	}
	if len(report.Problems) > 0 {
		what := "skipped"
		if report.Failed != "" {
			what = "was refused for"
		}
		log.Printf("import of %s into %s %s:\n%s", filepath.Base(path), s.label(), what, report.Details())
	}
	s.showToast(toast)
	return nil
}

// importRows is an import of a file's records, as importCSV reports it.
func (s *Source[T]) importRows(file datacsv.File) datacsv.Report {
	report := datacsv.Report{Object: s.label()}
	if s.definition == nil {
		report.Failed = "the rows have no data file to say what they hold"
		return report
	}
	var columns []datacsv.Column
	for _, field := range s.definition.Fields {
		if !field.Key {
			columns = append(columns, datacsv.Column{Name: dataobject.ViewName(field.Name), Label: fieldLabel(field)})
		}
	}
	mapping := datacsv.Match(columns, file.Headers)
	if !matchesAny(mapping) {
		report.Failed = fmt.Sprintf("no column of the file (%s) is a field of %s", strings.Join(file.Headers, ", "), s.label())
		return report
	}
	values, lines := datacsv.Values(file, mapping)
	now := datalogic.Now()
	// Each row is saved as a form saves a record, in one transaction for the file: the
	// rules before a create read the records as the rows before it and what their rules
	// created leave them, and a row its rules or checks refuse is skipped before any of
	// it is written. A unique value taken by a record or an earlier row refuses the
	// import as a whole, as the store would: rows that clash with each other or with a
	// record are not the person's to pick between, and nothing lands. Every row that
	// clashes is reported, for the log.
	var told []datalogic.Effects
	var clashes []datacsv.RowProblem
	err := s.inside(func(store *data.Store[T], records *records) error {
		for i, row := range values {
			record, w, err := s.importRecord(row, now, s.reading(records))
			if err != nil {
				report.Problems = append(report.Problems, datacsv.RowProblem{Line: lines[i], Problem: importProblem(err)})
				continue
			}
			stored, err := store.Add(record)
			if err != nil {
				refused := s.takenRefusal(err)
				var field *fluidui.FieldError
				if !errors.As(refused, &field) {
					return refused
				}
				clashes = append(clashes, datacsv.RowProblem{Line: lines[i], Problem: importProblem(refused)})
				continue
			}
			report.Imported++
			if w == nil {
				continue
			}
			// A record the rules could not create is logged, once the rows have landed:
			// the row lands whatever its rules do.
			if records == nil {
				told = append(told, w.Landed(stored, nil))
				continue
			}
			records.wrote(s.definition)
			told = append(told, w.Landed(stored, records))
		}
		if len(clashes) > 0 {
			return errors.New(clashes[0].String())
		}
		return nil
	})
	switch {
	case len(clashes) > 0:
		return datacsv.Report{Object: report.Object, Problems: clashes, Failed: clashes[0].String()}
	case err != nil:
		return datacsv.Report{Object: report.Object, Failed: importProblem(err)}
	}
	s.toldAll(told)
	return report
}

func matchesAny(mapping []string) bool {
	for _, column := range mapping {
		if column != datacsv.Skip {
			return true
		}
	}
	return false
}

// importRecord is a new record from a file's row, by field name in a view, as a save
// would store it: the defaults fill what the row leaves empty, the rules before a
// create run, and the checks judge it.
func (s *Source[T]) importRecord(row map[string]string, now time.Time, related datalogic.Related) (T, *datalogic.Write, error) {
	record := s.draft()
	values := map[string]any{}
	for name, text := range row {
		field, ok := s.csvField(name)
		if !ok {
			continue
		}
		value, err := datalogic.FromTextIn(field, text, s.definition.Locale)
		if err != nil {
			return record, nil, fmt.Errorf("%s: %w", fieldLabel(field), err)
		}
		if value != nil {
			values[field.ID] = value
		}
	}
	record, err := withValues(record, values)
	if err != nil {
		return record, nil, err
	}
	if s.logic == nil {
		return record, nil, nil
	}
	if record, err = setValues(record, s.logic.Fill(record, now)); err != nil {
		return record, nil, err
	}
	record, w, err := s.begin("create", record, nil, related)
	if err != nil {
		return record, nil, err
	}
	record, err = s.checked(record, "create")
	return record, w, err
}

// importProblem is why a row was refused, as a report says it: a field's own refusal
// is already worded for the person.
func importProblem(err error) string {
	var field *fluidui.FieldError
	if errors.As(err, &field) {
		return datacsv.Problem(errors.New(field.Message))
	}
	return datacsv.Problem(err)
}

// storedText is a record's fields by ID, as text the store compares exactly.
func storedText(record any, fields []dataobject.Field) map[string]string {
	text := map[string]string{}
	for _, field := range fields {
		if value, ok := fieldValue(record, field.ID); ok {
			if s, isText := value.(string); isText {
				text[field.ID] = s
			} else {
				text[field.ID] = fmt.Sprint(value)
			}
		}
	}
	return text
}

// toldAll shows and logs what the rules that followed each imported record's write
// said. A toast a rule shows is shown once however many rows set it off, saying how
// many more did, and a record a rule could not create is logged: the rows have landed
// whatever the rules did.
func (s *Source[T]) toldAll(told []datalogic.Effects) {
	var titles []string
	first, more := map[string]string{}, map[string]int{}
	defer func() {
		for _, title := range titles {
			body := first[title]
			if n := more[title]; n > 0 {
				body = strings.TrimSpace(fmt.Sprintf("%s (and %d more)", body, n))
			}
			s.showToast(view.Toast{Title: title, Description: body})
		}
	}()
	for _, effects := range told {
		for _, notice := range effects.Notices {
			if _, seen := first[notice.Title]; seen {
				more[notice.Title]++
				continue
			}
			titles, first[notice.Title] = append(titles, notice.Title), notice.Body
		}
		for _, line := range effects.Logs {
			log.Printf("%s: %s", line.Rule, line.Message)
		}
		for _, problem := range effects.Problems {
			log.Printf("imported into %s, but %v", s.label(), problem)
		}
	}
}
