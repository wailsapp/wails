package datasource_test

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"
)

// tasks is a Constructor database app whose data file's rules do the work: a new task
// starts To do, finishing one sets its stage and date and creates a history record,
// and a finished task stays finished.
const tasks = "testdata/tasks"

// taskRecord and historyRecord are views/task_gen.go's Task and views/history_gen.go's
// History, which a test cannot import from the tasks module.
type taskRecord struct {
	ID       string `data:"id,key"`
	Title    string `data:"title"`
	Stage    string `data:"stage"`
	Done     bool   `data:"done"`
	Finished string `data:"finished"`
}

type historyRecord struct {
	ID   string `data:"id,key"`
	Task string `data:"task"`
	Note string `data:"note"`
}

// TestTheTasksAppIsWhatSyncWrites keeps the app's generated files what wails3 edit
// sync writes. Rewrite them with -update.
func TestTheTasksAppIsWhatSyncWrites(t *testing.T) {
	root := filepath.Join(t.TempDir(), "tasks")
	dir := filepath.Join(root, "views")
	must(t, os.CopyFS(dir, os.DirFS(filepath.Join(tasks, "views"))))
	module, err := os.ReadFile(filepath.Join(tasks, "go.mod"))
	must(t, err)
	must(t, os.WriteFile(filepath.Join(root, "go.mod"), module, 0o644))
	generated := []string{"views_gen.go", "task_gen.go", "history_gen.go", "views.manifest.json"}
	for _, name := range generated {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	if _, err := viewgen.Sync(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range generated {
		written, err := os.ReadFile(filepath.Join(dir, name))
		must(t, err)
		path := filepath.Join(tasks, "views", name)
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

func tasksWindow(t *testing.T, db *data.DB, generated bool) *window {
	t.Helper()
	b := view.NewBindings()
	project := datasource.Open(b, "tasks", db)
	if generated {
		datasource.Define[taskRecord](project, "task", "task")
		datasource.Define[historyRecord](project, "history", "history")
	}
	project.Connect("tasks", "task", datasource.Options{Order: []string{"title"}})
	project.Connect("history", "history", datasource.Options{Order: []string{"note"}})
	v, err := view.LoadView(os.DirFS(filepath.Join(tasks, "views")), "tasks.view.json", b)
	must(t, err)
	return show(t, v)
}

// cells reads what a Table shows below its heading, columns wide.
func (w *window) cells(table string, columns int) [][]string {
	var rows [][]string
	for slot := 0; ; slot++ {
		var cells []string
		for col := range columns {
			cell, found := w.host.Lookup(fmt.Sprintf("%s::rows:row:%d:cell%d", viewdoc.WidgetID(table), slot, col))
			if !found {
				return rows
			}
			cells = append(cells, cell.Text)
		}
		rows = append(rows, cells)
	}
}

// shownRows reads what a Table shows, columns wide, from the top down: a table with a
// row key keeps each record in its slot, so its slots are not in the order it shows.
func (w *window) shownRows(table string, columns int) [][]string {
	type shown struct {
		y     float64
		cells []string
	}
	var rows []shown
	for slot := 0; ; slot++ {
		prefix := fmt.Sprintf("%s::rows:row:%d:", viewdoc.WidgetID(table), slot)
		row, found := w.host.Lookup(prefix + "row")
		if !found {
			break
		}
		if !w.host.Visible(row.ID) {
			continue
		}
		var cells []string
		for col := range columns {
			cell, _ := w.host.Lookup(fmt.Sprintf("%scell%d", prefix, col))
			if cell == nil {
				break
			}
			cells = append(cells, cell.Text)
		}
		bounds, _ := w.host.Bounds(row.ID)
		rows = append(rows, shown{bounds.Y, cells})
	}
	slices.SortStableFunc(rows, func(a, b shown) int { return cmp.Compare(a.y, b.y) })
	var cells [][]string
	for _, row := range rows {
		cells = append(cells, row.cells)
	}
	return cells
}

// What the tasks app does, step by step, as a person does it: what each Table shows
// and what the rules said after each step.
type tasksStep struct {
	tasks, history [][]string
	said           []string
	refused        string
}

// preview runs the same steps on the records Constructor's Preview holds, through the
// rules engine the app runs.
func previewTasks(t *testing.T) []tasksStep {
	t.Helper()
	var objects []*dataobject.Object
	for _, name := range []string{"task", "history"} {
		content, err := os.ReadFile(filepath.Join(tasks, "views", "data", name+dataobject.Extension))
		must(t, err)
		object, err := dataobject.Parse(name, content)
		must(t, err)
		objects = append(objects, object)
	}
	memory, err := datalogic.NewMemory(objects...)
	must(t, err)
	shown := func(effects datalogic.Effects, refused error) tasksStep {
		step := tasksStep{}
		for _, row := range memory.Rows("task") {
			step.tasks = append(step.tasks, []string{datalogic.Text(row["title"]), datalogic.Text(row["stage"]), datalogic.Text(row["finished"])})
		}
		for _, row := range memory.Rows("history") {
			step.history = append(step.history, []string{datalogic.Text(row["note"])})
		}
		for _, notice := range effects.Notices {
			step.said = append(step.said, notice.Title+": "+notice.Body)
		}
		for _, line := range effects.Logs {
			step.said = append(step.said, line.Rule+": "+line.Message)
		}
		if refused != nil {
			step.refused = refused.Error()
		}
		return step
	}
	var steps []tasksStep
	task, effects, err := memory.Save("task", map[string]any{"title": "Write docs", "done": false})
	must(t, err)
	steps = append(steps, shown(effects, nil))
	task["done"] = true
	task, effects, err = memory.Save("task", task)
	must(t, err)
	steps = append(steps, shown(effects, nil))
	task["done"] = false
	_, effects, err = memory.Save("task", task)
	steps = append(steps, shown(effects, err))
	return steps
}

// The tasks app and Constructor's Preview run one rules engine, so a person doing
// the same in each sees the same: a new task To do, a finished one Done today with its
// history, and a finished one that stays finished, whether the app runs on the
// generated structs or on types made from the files.
func TestTheTasksAppDoesWhatPreviewDoes(t *testing.T) {
	today := pinToday(t).Format(time.DateOnly)
	want := []tasksStep{
		{tasks: [][]string{{"Write docs", "To do", ""}}},
		{tasks: [][]string{{"Write docs", "Done", today}}, history: [][]string{{"Write docs is done"}},
			said: []string{"Task done: Write docs is done.", "Log the history: history: Write docs is done"}},
		{tasks: [][]string{{"Write docs", "Done", today}}, history: [][]string{{"Write docs is done"}}, refused: "Write docs is done, and stays done."},
	}
	preview := previewTasks(t)
	if fmt.Sprint(preview) != fmt.Sprint(want) {
		t.Fatalf("Preview does\n%v\nwant\n%v", preview, want)
	}
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated structs", false: "types made from the files"}[generated], func(t *testing.T) {
			var logged bytes.Buffer
			log.SetOutput(&logged)
			defer log.SetOutput(os.Stderr)
			w := tasksWindow(t, database(t, filepath.Join(t.TempDir(), "tasks.db")), generated)
			// A refused save is the action's error, which the window shows the person.
			// The rule names the done field, so its refusal is that field's message.
			var failures []string
			var mu sync.Mutex
			w.host.OnActionError = func(failure *fluidui.ActionError) bool {
				mu.Lock()
				defer mu.Unlock()
				said := failure.Err.Error()
				if refusal := (*fluidui.FieldError)(nil); errors.As(failure.Err, &refusal) {
					said = refusal.Message
				}
				failures = append(failures, said)
				return true
			}
			failed := func() []string {
				mu.Lock()
				defer mu.Unlock()
				return slices.Clone(failures)
			}
			shownToasts := 0
			step := func() tasksStep {
				shown := tasksStep{tasks: w.cells("tasks_table", 3), history: w.cells("history_table", 1)}
				toasts := w.toasts()
				shown.said = append(shown.said, toasts[shownToasts:]...)
				shownToasts = len(toasts)
				if failures := failed(); len(failures) > 0 {
					shown.refused = strings.Join(failures, "; ")
				}
				for _, line := range strings.Split(strings.TrimSpace(logged.String()), "\n") {
					if _, message, found := strings.Cut(line, " Log the history: "); found {
						shown.said = append(shown.said, "Log the history: "+message)
					}
				}
				logged.Reset()
				return shown
			}
			var app []tasksStep

			w.typeInto("task_title", "Write docs")
			w.press("save")
			w.until("the new task", func() bool { return len(w.cells("tasks_table", 3)) == 1 })
			app = append(app, step())

			w.press("done")
			w.press("save")
			w.until("the history", func() bool { return len(w.cells("history_table", 1)) == 1 })
			w.until("the toast", func() bool { return len(w.toasts()) > shownToasts })
			app = append(app, step())

			w.press("done")
			w.press("save")
			w.until("the refusal", func() bool { return len(failed()) > 0 })
			app = append(app, step())

			if fmt.Sprint(app) != fmt.Sprint(preview) {
				t.Fatalf("the app does\n%v\nand Preview\n%v", app, preview)
			}
		})
	}
}

// TestTheTasksAppBuildsAndRuns builds the tasks app as its own module and runs it
// until it has drawn its window: its rules are read from the embedded data files as
// it starts, so one it could not run would stop it.
func TestTheTasksAppBuildsAndRuns(t *testing.T) {
	db := buildAndRun(t, tasks)
	defer db.Close()
	for _, table := range []string{"task", "history"} {
		if has, err := db.Has(table); err != nil || !has {
			t.Errorf("the tasks app made no %s table (%v)", table, err)
		}
	}
}

// eachTasksWindow runs a test on the tasks app for each way it runs: on the generated
// structs and on types made from the files.
func eachTasksWindow(t *testing.T, test func(t *testing.T, path string, generated bool)) {
	for _, generated := range []bool{true, false} {
		t.Run(map[bool]string{true: "generated structs", false: "types made from the files"}[generated], func(t *testing.T) {
			test(t, filepath.Join(t.TempDir(), "tasks.db"), generated)
		})
	}
}

// After a save the form edits the task it saved, so the tasks app holds more than one
// task only through its New task button, which starts another.
func TestTheTasksAppAddsASecondTask(t *testing.T) {
	eachTasksWindow(t, func(t *testing.T, path string, generated bool) {
		w := tasksWindow(t, database(t, path), generated)
		w.typeInto("task_title", "Write docs")
		w.press("save")
		w.until("the first task", func() bool { return len(w.shownRows("tasks_table", 3)) == 1 })
		w.press("new_task")
		if title := w.value("task_title"); title != "" {
			t.Fatalf("New task leaves the form holding %q", title)
		}
		w.typeInto("task_title", "Test it")
		w.press("save")
		w.until("the second task", func() bool { return len(w.shownRows("tasks_table", 3)) == 2 })
		if shown, want := w.shownRows("tasks_table", 3), [][]string{{"Test it", "To do", ""}, {"Write docs", "To do", ""}}; fmt.Sprint(shown) != fmt.Sprint(want) {
			t.Fatalf("the tasks table shows %v, want %v", shown, want)
		}
	})
}

// A task the table shows opens in the form when its row is pressed, so the tasks app
// started again on its database can finish one it saved before.
func TestTheTasksAppOpensATaskItsTableShows(t *testing.T) {
	today := pinToday(t).Format(time.DateOnly)
	eachTasksWindow(t, func(t *testing.T, path string, generated bool) {
		db := database(t, path)
		w := tasksWindow(t, db, generated)
		for _, title := range []string{"Write docs", "Test it"} {
			w.press("new_task")
			w.typeInto("task_title", title)
			w.press("save")
		}
		w.until("the two tasks", func() bool { return len(w.shownRows("tasks_table", 3)) == 2 })
		// Started again on the same database: the form holds a new draft.
		w = tasksWindow(t, db, generated)
		w.until("the saved tasks", func() bool { return len(w.shownRows("tasks_table", 3)) == 2 })
		w.pressCell("tasks_table", 1, 0)
		if title := w.value("task_title"); title != "Write docs" {
			t.Fatalf("pressing Write docs's row leaves the form holding %q", title)
		}
		w.press("done")
		w.press("save")
		w.until("the history", func() bool { return len(w.cells("history_table", 1)) == 1 })
		if shown, want := w.shownRows("tasks_table", 3), [][]string{{"Test it", "To do", ""}, {"Write docs", "Done", today}}; fmt.Sprint(shown) != fmt.Sprint(want) {
			t.Fatalf("the tasks table shows %v, want %v", shown, want)
		}
	})
}

// A task ticked done before its first save is finished as one ticked later is: Done
// today, with its history, in the app and in Preview.
func TestATaskDoneWhenFirstSavedIsFinished(t *testing.T) {
	today := pinToday(t).Format(time.DateOnly)
	var objects []*dataobject.Object
	for _, name := range []string{"task", "history"} {
		content, err := os.ReadFile(filepath.Join(tasks, "views", "data", name+dataobject.Extension))
		must(t, err)
		object, err := dataobject.Parse(name, content)
		must(t, err)
		objects = append(objects, object)
	}
	memory, err := datalogic.NewMemory(objects...)
	must(t, err)
	task, _, err := memory.Save("task", map[string]any{"title": "Ship it", "done": true})
	must(t, err)
	if stage, finished, history := datalogic.Text(task["stage"]), datalogic.Text(task["finished"]), len(memory.Rows("history")); stage != "Done" || finished != today || history != 1 {
		t.Fatalf("Preview stores the task %s, finished %q, with %d history records", stage, finished, history)
	}
	if of := memory.Rows("history")[0]["task"]; of != task["id"] || of == "" {
		t.Fatalf("Preview's history is of task %q, not %q", of, task["id"])
	}
	eachTasksWindow(t, func(t *testing.T, path string, generated bool) {
		w := tasksWindow(t, database(t, path), generated)
		w.typeInto("task_title", "Ship it")
		w.press("done")
		w.press("save")
		w.until("the task", func() bool { return len(w.shownRows("tasks_table", 3)) == 1 })
		w.until("the history", func() bool { return len(w.cells("history_table", 1)) == 1 })
		if shown, want := w.shownRows("tasks_table", 3), [][]string{{"Ship it", "Done", today}}; fmt.Sprint(shown) != fmt.Sprint(want) {
			t.Fatalf("the tasks table shows %v, want %v", shown, want)
		}
		if shown := w.cells("history_table", 1); fmt.Sprint(shown) != "[[Ship it is done]]" {
			t.Fatalf("the history shows %v", shown)
		}
	})
}
