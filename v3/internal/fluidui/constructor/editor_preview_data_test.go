package constructor

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// openPreviewTasks opens the tasks view of testdata/preview_tasks in a headless editor,
// in Preview. Its tasks have rules: a new one starts "To do", finishing one sets it
// Done, notes it in the history and says so, and a done task stays done. edits change
// the copy of the views folder before it opens.
func openPreviewTasks(t *testing.T, edits ...func(views string)) (*Editor, string) {
	t.Helper()
	views := copyFolder(t, filepath.Join("testdata", "preview_tasks", "views"))
	for _, edit := range edits {
		edit(views)
	}
	if _, err := viewgen.Sync(views); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix)
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(t.TempDir(), "recent.json")); err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	e.LoadViewManifest(views)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	pressWidget(t, e, "editor:preview")
	if !e.Preview || !e.previewRun.running() {
		t.Fatalf("Preview does not run the view's data; status %q", e.Status)
	}
	return e, views
}

func previewType(t *testing.T, e *Editor, node, text string) {
	t.Helper()
	w := e.previewControl(node)
	if w == nil {
		t.Fatalf("no control for %s", node)
	}
	w.Text = text
}

func previewClick(t *testing.T, e *Editor, id string) {
	t.Helper()
	if _, ok := e.UI.Lookup(id); !ok {
		t.Fatalf("no %s; status %q", id, e.Status)
	}
	e.UI.Dispatch(fluidui.Event{Type: fluidui.Click, ID: id})
	e.Tick()
}

func titles(e *Editor, table string) []string {
	var shown []string
	for _, row := range tableShown(e, table)[1:] {
		shown = append(shown, strings.Join(row, " | "))
	}
	return shown
}

// Preview runs a view's data: its form adds a record through the data file's rules,
// the table shows it at once, and what the rule set is in the row.
func TestPreviewAddsARecordThroughItsRules(t *testing.T) {
	e, views := openPreviewTasks(t)
	before := folderState(t, views)
	want := []string{"Book the venue | To do | No", "Send invites | To do | No"}
	if got := titles(e, "tasks_table"); !slices.Equal(got, want) {
		t.Fatalf("Preview starts on %v, want the samples %v", got, want)
	}
	previewType(t, e, "task_title", "Order flowers")
	previewType(t, e, "task_hours", "3")
	previewClick(t, e, viewdoc.WidgetID("save"))
	want = []string{"Book the venue | To do | No", "Order flowers | To do | No", "Send invites | To do | No"}
	if got := titles(e, "tasks_table"); !slices.Equal(got, want) {
		t.Fatalf("after Save the table shows %v, want %v; status %q", got, want, e.Status)
	}
	log := e.PreviewLog().Log
	if len(log) != 1 || log[0].Said != "Added Task Order flowers" || !slices.Equal(log[0].Rules, []string{"task: Start a new task"}) || !slices.Equal(log[0].Set, []string{"stage = To do"}) {
		t.Fatalf("log = %+v", log)
	}
	// The form now edits the record it added, as a data-source's does.
	if w := e.previewControl("task_title"); w == nil || w.Text != "Order flowers" {
		t.Fatalf("the form shows %+v", w)
	}
	after := folderState(t, views)
	if _, held := after["data/task.data.json"]; !held || !maps.Equal(after, before) {
		t.Fatal("Preview wrote to the views folder")
	}
}

// A field's checks and a rule's refusal show by the field, and nothing is stored.
func TestPreviewShowsARefusalByItsField(t *testing.T) {
	e, _ := openPreviewTasks(t)
	previewType(t, e, "task_title", "Plan")
	previewType(t, e, "task_hours", "80")
	previewClick(t, e, viewdoc.WidgetID("save"))
	if got := len(titles(e, "tasks_table")); got != 2 {
		t.Fatalf("a refused write added a row: %d rows", got)
	}
	log := e.PreviewLog().Log
	if len(log) != 1 || !strings.Contains(log[0].Refused, "Hours") {
		t.Fatalf("log = %+v", log)
	}
	if message, ok := e.UI.Lookup(viewdoc.WidgetID("task_hours") + "::error"); !ok || message.Hidden || !strings.Contains(message.Text, "40") {
		t.Fatalf("the refusal is not by Hours: %+v", message)
	}
	// What was typed stays to be put right.
	if w := e.previewControl("task_title"); w.Text != "Plan" {
		t.Fatalf("the title went: %q", w.Text)
	}
}

// A row button that sets a field writes it through the rules, which here finish the
// task, write its history and say so. Undo and Redo then step through Preview's
// changes, not the design's.
func TestPreviewRowButtonsRunTheRulesAndUndo(t *testing.T) {
	e, _ := openPreviewTasks(t)
	designUndo := e.Document.CanUndo()
	finish := viewdoc.WidgetID("tasks_table") + "::row1::button-finish"
	previewClick(t, e, finish)
	if got := titles(e, "tasks_table"); got[0] != "Book the venue | Done | Yes" {
		t.Fatalf("after Finish: %v; status %q", got, e.Status)
	}
	if got := titles(e, "history_table"); !slices.Equal(got, []string{"Book the venue is done"}) {
		t.Fatalf("history = %v", got)
	}
	entry := e.PreviewLog().Log[0]
	if !slices.Equal(entry.Notices, []string{"Task done: Book the venue is done."}) || !slices.Equal(entry.Created, []string{"History Book the venue is done"}) {
		t.Fatalf("entry = %+v", entry)
	}
	// Undo takes away the record the rules created as well, so it says so.
	if e.Status != "Finish: Task Book the venue and added History Book the venue is done" {
		t.Fatalf("Undo's words for Finish are %q", e.Status)
	}
	if !e.canUndo() || e.MenuStates()["undo"].Label != "Undo in Preview" {
		t.Fatalf("Undo is not Preview's: %v %+v", e.canUndo(), e.MenuStates()["undo"])
	}
	// Delete the second task, then undo both.
	previewClick(t, e, viewdoc.WidgetID("tasks_table")+"::row2::button-"+viewdoc.RowDelete)
	if got := titles(e, "tasks_table"); len(got) != 1 {
		t.Fatalf("after Delete: %v", got)
	}
	pressKey(t, e, fluidui.KeyZ, fluidui.Modifiers{Control: true})
	if got := titles(e, "tasks_table"); len(got) != 2 || e.Status != "Undo: Deleted Task Send invites" {
		t.Fatalf("after Undo: %v; status %q", got, e.Status)
	}
	if !e.undo() {
		t.Fatal("nothing more to undo")
	}
	e.Tick()
	if got := titles(e, "tasks_table"); got[0] != "Book the venue | To do | No" || len(titles(e, "history_table")) != 0 {
		t.Fatalf("after the second Undo: %v and %v", got, titles(e, "history_table"))
	}
	if !e.redo() {
		t.Fatal("nothing to redo")
	}
	e.Tick()
	if got := titles(e, "tasks_table"); got[0] != "Book the venue | Done | Yes" || len(titles(e, "history_table")) != 1 {
		t.Fatalf("after Redo: %v", got)
	}
	if e.Document.CanUndo() != designUndo {
		t.Fatal("Preview's changes went into the design's history")
	}
	// Leaving Preview throws its records away: the next one starts on the samples.
	pressWidget(t, e, "editor:preview")
	pressWidget(t, e, "editor:preview")
	if got := titles(e, "tasks_table"); got[0] != "Book the venue | To do | No" || len(e.PreviewLog().Log) != 0 {
		t.Fatalf("a new Preview starts on %v", got)
	}
}

// Edit puts a row in the form, a done task stays done, and New starts a new one. An
// action only Go has says it runs in the built app.
func TestPreviewEditsARowInItsForm(t *testing.T) {
	e, _ := openPreviewTasks(t)
	previewClick(t, e, viewdoc.WidgetID("tasks_table")+"::row2::button-finish")
	previewClick(t, e, viewdoc.WidgetID("tasks_table")+"::row2::button-"+viewdoc.RowEdit)
	if w := e.previewControl("task_title"); w.Text != "Send invites" {
		t.Fatalf("Edit put %q in the form", w.Text)
	}
	if w := e.previewControl("task_done"); !w.Checked {
		t.Fatal("the done task shows not done")
	}
	e.previewControl("task_done").Checked = false
	previewClick(t, e, viewdoc.WidgetID("save"))
	log := e.PreviewLog().Log
	if last := log[len(log)-1]; last.Refused != "Send invites is done, and stays done." {
		t.Fatalf("log = %+v", log)
	}
	if message, ok := e.UI.Lookup(viewdoc.WidgetID("task_done") + "::error"); ok && !message.Hidden && message.Text != "Send invites is done, and stays done." {
		t.Fatalf("the refusal by Done says %q", message.Text)
	}
	previewClick(t, e, viewdoc.WidgetID("new_task"))
	if w := e.previewControl("task_title"); w.Text != "" {
		t.Fatalf("New left %q in the form", w.Text)
	}
	previewClick(t, e, viewdoc.WidgetID("sync"))
	if !strings.Contains(e.Status, "app.sync runs in the built app") {
		t.Fatalf("status %q", e.Status)
	}
}

// A rebuild of Preview, such as a write landing, keeps what is half typed elsewhere.
func TestPreviewKeepsWhatIsTypedWhenItRedraws(t *testing.T) {
	e, _ := openPreviewTasks(t)
	previewType(t, e, "task_title", "Half typed")
	previewClick(t, e, viewdoc.WidgetID("tasks_table")+"::row1::button-finish")
	if w := e.previewControl("task_title"); w.Text != "Half typed" {
		t.Fatalf("the redraw took what was typed: %q", w.Text)
	}
	if _, err := os.Stat(e.Path); err != nil {
		t.Fatal(err)
	}
}

// An agent reads what Preview's data did with editor_preview_log, after turning
// Preview on with editor_run_command as a person presses the button.
func TestAnAgentReadsPreviewsLog(t *testing.T) {
	e, _ := openPreviewTasks(t)
	pressWidget(t, e, "editor:preview")
	if data, err := invokeCommand(t, e, toolPreviewLog, `{}`); err != nil || data.(PreviewReport).Preview {
		t.Fatalf("with Preview off: %+v, %v", data, err)
	}
	if _, err := invokeCommand(t, e, toolRunCommand, `{"id": "preview"}`); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	previewClick(t, e, viewdoc.WidgetID("tasks_table")+"::row1::button-finish")
	data, err := invokeCommand(t, e, toolPreviewLog, `{}`)
	if err != nil {
		t.Fatal(err)
	}
	report := data.(PreviewReport)
	if !report.Running || len(report.Log) != 1 || report.Log[0].Said != "Finish: Task Book the venue and added History Book the venue is done" || !report.CanUndo || len(report.Rows["history.rows"]) != 1 {
		t.Fatalf("report = %+v", report)
	}
	if _, err := invokeCommand(t, e, toolPreviewLog, `{"extra": 1}`); err == nil {
		t.Fatal("an argument the tool does not take was accepted")
	}
}

// The canvas's Undo and Redo buttons follow Preview's history while it runs, as the
// menu and the keys do: a design with changes to undo still shows Undo off in a
// Preview where nothing has been done, and a write in Preview turns it on. Their
// tooltips say so. Back in the design, they follow the design's history again.
func TestTheCanvasUndoButtonsFollowPreviewsHistory(t *testing.T) {
	e, _ := openPreviewTasks(t)
	pressWidget(t, e, "editor:preview") // back to the design, to change it
	if err := e.Document.Update("save", "Rename Save", func(n *viewdoc.Node) { n.Props["label"] = "Keep" }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if !e.Document.CanUndo() || e.widgets["editor:undo"].Disabled {
		t.Fatal("the design's change cannot be undone from the canvas")
	}
	pressWidget(t, e, "editor:preview")
	undo, redo := e.widgets["editor:undo"], e.widgets["editor:redo"]
	buttons := func(when string, undoOn, redoOn bool) {
		t.Helper()
		if undo.Disabled == undoOn || redo.Disabled == redoOn {
			t.Fatalf("%s: Undo is on %v and Redo %v, want %v and %v", when, !undo.Disabled, !redo.Disabled, undoOn, redoOn)
		}
		if !strings.HasPrefix(undo.Tooltip, "Undo in Preview") || redo.Tooltip != "Redo in Preview" {
			t.Fatalf("%s: the buttons say %q and %q", when, undo.Tooltip, redo.Tooltip)
		}
	}
	buttons("as Preview starts", false, false)

	previewClick(t, e, viewdoc.WidgetID("tasks_table")+"::row1::button-finish")
	buttons("after Finish", true, false)
	pressWidget(t, e, "editor:undo")
	if got := titles(e, "tasks_table"); got[0] != "Book the venue | To do | No" {
		t.Fatalf("the canvas's Undo left %v", got)
	}
	buttons("after Undo", false, true)
	pressWidget(t, e, "editor:redo")
	if got := titles(e, "tasks_table"); got[0] != "Book the venue | Done | Yes" {
		t.Fatalf("the canvas's Redo left %v", got)
	}
	buttons("after Redo", true, false)
	if e.Document.Node("save").Props["label"] != "Keep" {
		t.Fatal("the canvas's Undo undid the design")
	}

	pressWidget(t, e, "editor:preview")
	if undo.Disabled || !redo.Disabled || !strings.HasPrefix(undo.Tooltip, "Undo (") {
		t.Fatalf("back in the design, Undo is on %v, Redo %v, saying %q", !undo.Disabled, !redo.Disabled, undo.Tooltip)
	}
}

// Undo names every record a write's rules created, up to a few.
func TestUndoNamesTheRecordsTheRulesCreated(t *testing.T) {
	objects := map[string]*dataobject.Object{"history": {Name: "History", Fields: []dataobject.Field{{ID: "id", Name: "ID", Type: "int", Key: true}, {ID: "note", Name: "Note", Type: "string"}}}}
	made := func(notes ...string) []datalogic.Created {
		var created []datalogic.Created
		for _, note := range notes {
			created = append(created, datalogic.Created{Object: "history", Record: map[string]any{"note": note}})
		}
		return created
	}
	for _, c := range []struct {
		created []datalogic.Created
		want    string
	}{
		{nil, ""},
		{made("A"), " and added History A"},
		{made("A", "B"), " and added History A and History B"},
		{made("A", "B", "C"), " and added History A, History B and History C"},
		{made("A", "B", "C", "D"), " and added History A, History B and 2 more records"},
	} {
		if got := previewAdded(objects, c.created); got != c.want {
			t.Errorf("%d created: %q, want %q", len(c.created), got, c.want)
		}
	}
}

// replaceIn changes a file of a copied views folder, which must hold old.
func replaceIn(t *testing.T, file, old, new string) {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(content), old) {
		t.Fatalf("%s does not hold %q: %v", file, old, err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(content), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// An agent stands Preview's clock at another day, to try the view on it: a data-source
// whose where reads now shows that day's tasks, and a task added then takes that day
// as its default. Without the clock, Preview could only show today.
func TestPreviewRunsOnTheClockAnAgentSets(t *testing.T) {
	e, _ := openPreviewTasks(t, func(views string) {
		task := filepath.Join(views, "data", "task.data.json")
		replaceIn(t, task, `{"id": "hours", "name": "Hours", "type": "int", "max": 40}`,
			`{"id": "hours", "name": "Hours", "type": "int", "max": 40}, {"id": "added", "name": "Added", "type": "time", "default": "today"}`)
		replaceIn(t, task, `"hours": 2}`, `"hours": 2, "added": "2027-01-15"}`)
		replaceIn(t, task, `"hours": 1}`, `"hours": 1, "added": "2027-01-16"}`)
		replaceIn(t, filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix), `{"id": "history", "type": "data-source"`,
			`{"id": "today", "type": "data-source", "props": {"object": "task", "name": "today", "where": "added = now.date"}},
        {"id": "history", "type": "data-source"`)
	})
	clock := func(now string) PreviewReport {
		t.Helper()
		reply, err := invokeCommand(t, e, toolPreviewClock, `{"now": "`+now+`"}`)
		if err != nil {
			t.Fatal(err)
		}
		e.Tick() // the canvas redraws on the new day
		return reply.(PreviewReport)
	}
	today := func(report PreviewReport) []string {
		var shown []string
		for _, row := range report.Rows["today.rows"] {
			shown = append(shown, row["title"]+" "+row["added"])
		}
		return shown
	}
	report := clock("2027-01-15 09:30")
	if report.Now != "2027-01-15 09:30" || !slices.Equal(today(report), []string{"Book the venue 2027-01-15"}) {
		t.Fatalf("on the 15th, Preview's clock says %q and today's tasks are %v", report.Now, today(report))
	}
	if e.Status != "Preview's clock stands at 2027-01-15 09:30" {
		t.Fatalf("status %q", e.Status)
	}
	previewType(t, e, "task_title", "Order flowers")
	previewType(t, e, "task_hours", "3")
	previewClick(t, e, viewdoc.WidgetID("save"))
	if got := today(e.PreviewLog()); !slices.Equal(got, []string{"Book the venue 2027-01-15", "Order flowers 2027-01-15"}) {
		t.Fatalf("a task added on the 15th: today's tasks are %v; status %q; log %+v", got, e.Status, e.PreviewLog().Log)
	}
	if got := today(clock("2027-01-16")); !slices.Equal(got, []string{"Send invites 2027-01-16"}) {
		t.Fatalf("on the 16th today's tasks are %v", got)
	}
	if report := clock(""); report.Now != "" || e.Status != "Preview's clock is the time of day" {
		t.Fatalf("back to the time of day, the clock says %q; status %q", report.Now, e.Status)
	}
	if _, err := invokeCommand(t, e, toolPreviewClock, `{"now": "next Tuesday"}`); err == nil || !strings.Contains(err.Error(), "is not a time") {
		t.Fatalf("a clock that is not a time: %v", err)
	}
	pressWidget(t, e, "editor:preview")
	if _, err := invokeCommand(t, e, toolPreviewClock, `{"now": "2027-01-15"}`); err == nil || !strings.Contains(err.Error(), "Preview is not running") {
		t.Fatalf("a clock outside Preview: %v", err)
	}
}

// A date that starts on today shows today in Preview's form, as the built app's does,
// not an empty field; and the day picked there is the day Preview saves.
func TestPreviewShowsAndSavesTheDayADateFieldHolds(t *testing.T) {
	defer dataobject.SetClock(func() time.Time { return time.Date(2027, time.January, 15, 9, 30, 0, 0, time.Local) })()
	e, _ := openPreviewTasks(t, func(views string) {
		task := filepath.Join(views, "data", "task.data.json")
		replaceIn(t, task, `{"id": "hours", "name": "Hours", "type": "int", "max": 40}`,
			`{"id": "hours", "name": "Hours", "type": "int", "max": 40}, {"id": "due", "name": "Due", "type": "time", "default": "today"}`)
		replaceIn(t, filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix), `{"id": "task_done", "type": "checkbox"`,
			`{"id": "task_due", "type": "date", "props": {"label": "Due", "mode": "date"}, "bindings": {"value": {"source": "tasks.current.due", "mode": "twoWay"}}},
          {"id": "task_done", "type": "checkbox"`)
	})
	due := e.previewControl("task_due")
	if due == nil {
		t.Fatal("Preview finds no control for the due date")
	}
	if got := e.controlText(due); got != "2027-01-15" {
		t.Fatalf("a new task's due date shows %q, want today", got)
	}
	previewType(t, e, "task_title", "Order flowers")
	if err := e.UI.SetDatePickerSelection(due.ID, time.Date(2027, time.January, 20, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	previewClick(t, e, viewdoc.WidgetID("save"))
	for _, row := range e.previewRun.memory.Rows("task") {
		if row["title"] == "Order flowers" {
			if got := datalogic.Text(row["due"]); !strings.HasPrefix(got, "2027-01-20") {
				t.Fatalf("Preview saved the task due %q, want the day picked", got)
			}
			return
		}
	}
	t.Fatalf("Preview saved no task; status %q", e.Status)
}
