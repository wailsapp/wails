package datasource_test

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// The window-parity helper. A test gives a view and its data files; tableInApp shows
// the view as a development run does, over a pkg/data store seeded from the files'
// samples, and tableOnCanvas compiles it as Constructor's canvas and Preview do over
// the same samples. Both answer with a shownTable, so a test says what a table shows
// once and checks that both show it:
//
//	files := viewFiles(view, data)
//	w := tableInApp(t, files, "app.view.json")
//	w.table("stock")                    // cells, buttons, highlights and empty text
//	w.pressRow("stock", 0, "markDone")  // a row button, on the first row shown
//	w.pressCell("stock", 0, 1)          // a cell, such as rowToggle's tick box
//	w.choose("pick", "Done")            // what a filter's control holds
//	w.toasts()                          // the toasts the toaster shows
//	tableOnCanvas(t, files, "app.view.json", "stock", map[string]string{"pick": "Done"})

// shownTable is what a table shows below its heading, row by row from the top.
type shownTable struct {
	// Cells are each row's cells, as they read.
	Cells [][]string
	// Buttons are the labels of the buttons each row shows.
	Buttons [][]string
	// Marked is what a screen reader hears of each row's highlight, "" for none.
	Marked []string
	// Empty is what the table says in place of rows, when it says anything.
	Empty string
	// Groups are the headings of a table that groups its rows, line by line with
	// Cells: a heading's label and count, or "" for a line that is a row.
	Groups []string
}

func (s shownTable) String() string {
	var out strings.Builder
	for i, cells := range s.Cells {
		if i < len(s.Groups) && s.Groups[i] != "" {
			fmt.Fprintf(&out, "## %s\n", s.Groups[i])
			continue
		}
		fmt.Fprintf(&out, "%s", strings.Join(cells, " | "))
		if len(s.Buttons[i]) > 0 {
			fmt.Fprintf(&out, " [%s]", strings.Join(s.Buttons[i], ", "))
		}
		if s.Marked[i] != "" {
			fmt.Fprintf(&out, " (%s)", s.Marked[i])
		}
		out.WriteString("\n")
	}
	if s.Empty != "" {
		fmt.Fprintf(&out, "empty: %s\n", s.Empty)
	}
	return out.String()
}

// viewFiles is a views folder holding a view, app.view.json, and data files by name.
func viewFiles(view string, data map[string]string) fstest.MapFS {
	files := fstest.MapFS{"app.view.json": {Data: []byte(view)}}
	for name, content := range data {
		files["data/"+name+".data.json"] = &fstest.MapFile{Data: []byte(content)}
	}
	return files
}

// tableInApp shows a view as a development run does, over a fresh store.
func tableInApp(t *testing.T, files fs.FS, name string) *window {
	t.Helper()
	b := view.NewBindings()
	datasource.Open(b, "parity", database(t, filepath.Join(t.TempDir(), "test.db")))
	v, err := view.LoadView(files, name, b)
	must(t, err)
	w := show(t, v)
	w.settle()
	return w
}

// table reads what a table of the running view shows.
func (w *window) table(id string) shownTable {
	w.t.Helper()
	list := viewdoc.WidgetID(id) + "::rows"
	type slot struct {
		y    float64
		read func(string) (*fluidui.Widget, bool)
	}
	var slots []slot
	for n := 0; ; n++ {
		prefix := fmt.Sprintf("%s:row:%d:", list, n)
		row, found := w.host.Lookup(prefix + "row")
		if !found {
			break
		}
		if !w.host.Visible(row.ID) {
			continue // a slot the list keeps for a row it no longer has
		}
		bounds, _ := w.host.Bounds(row.ID)
		slots = append(slots, slot{bounds.Y, func(leaf string) (*fluidui.Widget, bool) { return w.host.Lookup(prefix + leaf) }})
	}
	slices.SortStableFunc(slots, func(a, b slot) int { return cmp.Compare(a.y, b.y) })
	var shown shownTable
	for _, s := range slots {
		shown.add(s.read)
	}
	if empty, found := w.host.Lookup(viewdoc.WidgetID(id) + "::empty"); found && w.host.Visible(empty.ID) {
		shown.Empty = empty.Text
	}
	return shown
}

// add reads one row, whose widgets read finds by their IDs within it.
func (s *shownTable) add(read func(string) (*fluidui.Widget, bool)) {
	if group, found := read("group"); found {
		count, _ := read("count")
		s.Cells, s.Buttons, s.Marked = append(s.Cells, nil), append(s.Buttons, nil), append(s.Marked, "")
		s.Groups = append(s.Groups, group.Text+" "+count.Text)
		return
	}
	s.Groups = append(s.Groups, "")
	var cells, buttons []string
	for col := 0; ; col++ {
		cell, found := read(fmt.Sprintf("cell%d", col))
		if !found {
			break
		}
		text := cell.Text
		if cell.Kind == fluidui.CheckboxKind {
			text = map[bool]string{true: "[x]", false: "[ ]"}[cell.Checked]
		}
		cells = append(cells, text)
	}
	row, _ := read("row")
	marked := ""
	if row != nil && row.Accessibility != nil {
		marked = row.Accessibility.Description
	}
	for _, id := range rowButtonIDs {
		if button, found := read("button-" + id); found && button.Kind == fluidui.ButtonKind {
			buttons = append(buttons, button.Text)
		}
	}
	s.Cells, s.Buttons, s.Marked = append(s.Cells, cells), append(s.Buttons, buttons), append(s.Marked, marked)
}

// rowButtonIDs are the row buttons the helper looks for, in a row's order.
var rowButtonIDs = []string{"edit", "delete", "markDone", "next", "cancel", "restock", "open", "stageQualified", "stageWon", "stageLost", "receive", "thank"}

// pressRow presses a row button on a row of a table, counted from the top.
func (w *window) pressRow(table string, row int, button string) {
	w.t.Helper()
	w.pressIn(table, row, "button-"+button)
}

// pressCell presses a cell of a row, such as rowToggle's tick box.
func (w *window) pressCell(table string, row, col int) {
	w.t.Helper()
	w.pressIn(table, row, fmt.Sprintf("cell%d", col))
}

func (w *window) pressIn(table string, row int, leaf string) {
	w.t.Helper()
	list := viewdoc.WidgetID(table) + "::rows"
	type slot struct {
		y  float64
		id string
	}
	var slots []slot
	for n := 0; ; n++ {
		prefix := fmt.Sprintf("%s:row:%d:", list, n)
		found, ok := w.host.Lookup(prefix + "row")
		if !ok {
			break
		}
		if !w.host.Visible(found.ID) {
			continue
		}
		bounds, _ := w.host.Bounds(found.ID)
		slots = append(slots, slot{bounds.Y, prefix + leaf})
	}
	slices.SortStableFunc(slots, func(a, b slot) int { return cmp.Compare(a.y, b.y) })
	if row >= len(slots) {
		w.t.Fatalf("%s has no row %d", table, row)
	}
	if _, found := w.host.Lookup(slots[row].id); !found {
		w.t.Fatalf("%s's row %d has no %s", table, row, leaf)
	}
	must(w.t, w.app.Press(context.Background(), slots[row].id))
	if !fluidui.SettleKeeps(uihost.Key{}, 10*time.Second) {
		w.t.Fatalf("%s on %s's row %d did not finish", leaf, table, row)
	}
	w.settle()
}

// choose puts a value in a control a table's filter follows, as a person does: it
// selects what the control holds and types over it.
func (w *window) choose(id, value string) {
	w.t.Helper()
	ctx := context.Background()
	must(w.t, w.app.Press(ctx, w.controlOf(id)))
	must(w.t, w.app.Driver.Input(ctx, automation.InputEvent{Type: "key", Key: "a", Control: true}))
	must(w.t, w.app.Driver.Input(ctx, automation.InputEvent{Type: "key", Key: "backspace"}))
	if value != "" {
		must(w.t, w.app.Driver.Input(ctx, automation.InputEvent{Type: "text", Text: value}))
	}
	w.settle()
}

// controlOf is the widget of a node that takes what a person types: its control,
// or the node's own widget.
func (w *window) controlOf(id string) string {
	if _, found := w.host.Lookup(control(id)); found {
		return control(id)
	}
	return viewdoc.WidgetID(id)
}

// text is what a control holds.
func (w *window) text(id string) string {
	found, _ := w.host.Lookup(w.controlOf(id))
	if found == nil {
		return ""
	}
	return found.Text
}

// tableOnCanvas is what Constructor's canvas shows of a table, over the data files'
// samples, with the controls holding what filters says.
func tableOnCanvas(t *testing.T, files fs.FS, name, id string, filters map[string]string) shownTable {
	t.Helper()
	content, err := fs.ReadFile(files, name)
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	window := project.Windows[0]
	options := viewdoc.RenderOptions{
		SampleRows: true, BoundRows: datalogic.PreviewRows(files, ".", window.Root), BoundLists: datalogic.PreviewChoices(files, ".", window.Root),
		Expressions: datalogic.Expressions{}, TableFilters: filters, Now: func() time.Time { return time.Now() },
	}
	byID := canvasWidgets(t, project.Windows[0], options, id)
	var shown shownTable
	table := viewdoc.WidgetID(id)
	for row := 1; byID[fmt.Sprintf("%s::row%d", table, row)] != nil; row++ {
		prefix := fmt.Sprintf("%s::row%d", table, row)
		shown.add(func(leaf string) (*fluidui.Widget, bool) {
			if leaf == "row" {
				return byID[prefix], true
			}
			w, ok := byID[prefix+"::"+leaf]
			return w, ok
		})
	}
	if empty := byID[table+"::empty"]; empty != nil {
		shown.Empty = empty.Text
	}
	return shown
}

// canvasWidgets compiles a window as the canvas does, by widget ID, failing the test
// on a problem with the node id.
func canvasWidgets(t *testing.T, window *viewdoc.Window, options viewdoc.RenderOptions, id string) map[string]*fluidui.Widget {
	t.Helper()
	widgets, issues, err := viewdoc.BuildWidgetsWithOptions(window, "", options)
	must(t, err)
	for _, issue := range issues {
		if issue.NodeID == id && !issue.Note {
			t.Errorf("canvas: %s", issue.Message)
		}
	}
	byID := map[string]*fluidui.Widget{}
	for _, w := range widgets {
		byID[w.ID] = w
	}
	return byID
}

// sameTable checks that the app and the canvas show a table alike, and as want says.
func sameTable(t *testing.T, where string, app, canvas shownTable, want string) {
	t.Helper()
	if got := app.String(); got != want {
		t.Errorf("%s, in the app:\n%s\nwant:\n%s", where, got, want)
	}
	if got := canvas.String(); got != want {
		t.Errorf("%s, on the canvas:\n%s\nwant:\n%s", where, got, want)
	}
}
