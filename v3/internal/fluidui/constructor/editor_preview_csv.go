package constructor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datacsv"
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A data-source's exportCSV and importCSV in Preview, on the records Preview holds, as
// the built app runs them (pkg/fluidui/view/datasource/csv.go): an export writes what
// the view's table of the rows shows, and an import is a save of each row, a row its
// own checks refuse skipped and a unique value that clashes refusing the lot. Preview
// shows no file chooser: an export writes a new file in Downloads, never replacing
// one, and an import reads the file uihost.ChooseFileEnv names, which a tool driving
// Preview sets; without one it runs in the built app.

// previewExportCSV writes what the view shows of a source's rows to a CSV file.
func (e *Editor) previewExportCSV(source string) {
	s := e.previewRun
	object := s.objects[s.sources[source].Object]
	root := e.Document.CurrentWindow().Root
	rows := s.memory.ViewRows(root)[source+".rows"]
	headers, fields := previewCSVColumns(object)
	indexes := make([]int, len(rows))
	for i := range indexes {
		indexes[i] = i
	}
	if table := previewTableOf(root, source); table != nil {
		headings := viewdoc.RenderList(viewdoc.NodeProps(table)["columns"])
		fields = viewdoc.TableFields(table)
		headers = make([]string, len(fields))
		for i := range fields {
			headers[i] = strings.TrimSpace(headings[i])
		}
		if view, _ := viewdoc.ReadTableView(table); view.Arranges() {
			indexes = view.Rows(len(rows), func(row int, name string) (string, bool) {
				text, ok := rows[row][name]
				return text, ok
			}, e.previewText(view.FilterFrom), e.previewText(view.SearchBox), datalogic.Expressions{})
		}
	}
	records := make([][]string, 0, len(indexes))
	for _, at := range indexes {
		record := make([]string, len(fields))
		for i, field := range fields {
			record[i] = rows[at][field]
		}
		records = append(records, record)
	}
	content := datacsv.Encode(headers, records)
	name := datacsv.SafeFileName("", previewSourceLabel(source)+".csv")
	path, chosen := uihost.ChosenFile()
	var err error
	if chosen {
		err = datacsv.WriteWhole(path, content)
	} else {
		var dir string
		if dir, err = datacsv.FallbackDir(); err == nil {
			path, err = datacsv.WriteNew(dir, name, content)
		}
	}
	if err != nil {
		e.previewRefused(source, "Export to CSV: "+err.Error(), "", nil)
		e.Status = "Export to CSV: " + err.Error()
		return
	}
	said := fmt.Sprintf("Exported %d rows to %s", len(records), path)
	if len(records) == 1 {
		said = "Exported 1 row to " + path
	}
	s.log = append(s.log, PreviewEntry{Said: said})
	e.Status = said
}

// previewImportCSV adds a row to a source's records for each record of a CSV file.
func (e *Editor) previewImportCSV(source string) {
	path, chosen := uihost.ChosenFile()
	if !chosen {
		e.previewNote(source + ".importCSV")
		return
	}
	content, err := os.ReadFile(path)
	if err == nil {
		var file datacsv.File
		if file, err = datacsv.Parse(content); err == nil {
			e.previewImportRows(source, filepath.Base(path), file)
			return
		}
	}
	e.previewRefused(source, "Import from CSV: "+err.Error(), "", nil)
	e.Status = "Import from CSV: " + err.Error()
}

// previewImportRows imports a file's records, and says what it imported and skipped,
// as one change Undo takes back.
func (e *Editor) previewImportRows(source, name string, file datacsv.File) {
	s := e.previewRun
	objectName := s.sources[source].Object
	if s.objects[objectName] == nil {
		e.previewNote(source + ".importCSV")
		return
	}
	before := s.memory.Snapshot()
	report, outcome, err := s.memory.ImportCSV(objectName, previewSourceLabel(source), file)
	if err != nil {
		e.previewNote(source + ".importCSV")
		return
	}
	if report.Imported == 0 {
		said := fmt.Sprintf("Nothing imported into %s from %s", report.Object, name)
		if len(report.Problems) > 0 {
			said += ": " + report.Problems[0].String()
		}
		s.log = append(s.log, PreviewEntry{Said: said, Refused: report.Details()})
		e.Status = said
		return
	}
	e.previewLanded(fmt.Sprintf("Imported %s from %s: %s", report.Object, name, report.Summary()), before, outcome)
	if len(report.Problems) > 0 {
		s.log[len(s.log)-1].Refused = report.Details()
	}
}

// previewCSVColumns are the headings and view names of an export with no table: every
// field but the key, then every computed value.
func previewCSVColumns(object *dataobject.Object) (headers, fields []string) {
	if object == nil {
		return nil, nil
	}
	for _, field := range object.Fields {
		if !field.Key {
			headers, fields = append(headers, field.Title()), append(fields, dataobject.ViewName(field.Name))
		}
	}
	for _, computed := range object.Computed {
		label := computed.Label
		if label == "" {
			label = computed.Name
		}
		headers, fields = append(headers, label), append(fields, dataobject.ViewName(computed.Name))
	}
	return headers, fields
}

// previewTableOf is the view's one table of a source's rows, or nil when it has none or
// several.
func previewTableOf(root *viewdoc.Node, source string) *viewdoc.Node {
	var found []*viewdoc.Node
	root.Walk(func(node *viewdoc.Node) bool {
		if node.Type == "table" {
			if bound, _ := node.Bindings(); bound["rows"].Source == source+".rows" {
				found = append(found, node)
			}
		}
		return true
	})
	if len(found) != 1 {
		return nil
	}
	return found[0]
}

// previewText is what a control of the canvas holds, by its node.
func (e *Editor) previewText(node string) string {
	if node == "" {
		return ""
	}
	if w := e.previewControl(node); w != nil {
		return e.controlText(w)
	}
	return ""
}

func previewSourceLabel(source string) string {
	if source == "" {
		return "Rows"
	}
	return strings.ToUpper(source[:1]) + source[1:]
}
