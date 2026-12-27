package constructor

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// forwardOnlyStages makes the tasks' stage a flow, To do then Done, that only moves
// forward, and with shown puts a select of it in the form.
func forwardOnlyStages(t *testing.T, views string, shown bool) {
	t.Helper()
	path := filepath.Join(views, dataobject.Folder, "task"+dataobject.Extension)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	task, err := dataobject.Parse("task", content)
	if err != nil {
		t.Fatal(err)
	}
	stage, _ := task.Field("stage")
	stage.Choices = []string{"To do", "Done"}
	if err := datalogic.SetForwardOnly(task, "stage", true); err != nil {
		t.Fatal(err)
	}
	if content, err = dataobject.Marshal(task); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	if shown {
		replaceIn(t, filepath.Join(views, "tasks"+viewdoc.ViewFileSuffix), `{"id": "task_hours"`,
			`{"id": "task_stage", "type": "select", "props": {"label": "Stage", "options": ["To do", "Done"]}, "bindings": {"value": {"source": "tasks.current.stage", "mode": "twoWay"}}},
          {"id": "task_hours"`)
	}
}

// A task that is done, whose stage only moves forward, is saved from its form with a
// new title and stays Done: Preview's form saves the record it edits, its stage with
// it, whether the form shows the stage or leaves it out.
func TestPreviewKeepsAForwardOnlyStageWhenOnlyTheTitleChanges(t *testing.T) {
	skipSlow(t)
	for _, c := range []struct {
		name  string
		shown bool
	}{{"the form leaves the stage out", false}, {"the form shows the stage", true}} {
		t.Run(c.name, func(t *testing.T) {
			e, _ := openPreviewTasks(t, func(views string) { forwardOnlyStages(t, views, c.shown) })
			previewClick(t, e, viewdoc.WidgetID("tasks_table")+"::row2::button-finish")
			previewClick(t, e, viewdoc.WidgetID("tasks_table")+"::row2::button-"+viewdoc.RowEdit)
			if c.shown {
				if w := e.previewControl("task_stage"); w == nil || w.Choice != "Done" {
					t.Fatalf("the form's stage shows %+v, want Done", w)
				}
			}
			previewType(t, e, "task_title", "Send the invites")
			previewClick(t, e, viewdoc.WidgetID("save"))
			log := e.PreviewLog().Log
			if last := log[len(log)-1]; last.Refused != "" {
				t.Fatalf("a new title for a done task was refused: %+v", last)
			}
			want := []string{"Book the venue | To do | No", "Send the invites | Done | Yes"}
			if got := titles(e, "tasks_table"); !slices.Equal(got, want) {
				t.Fatalf("after Save the table shows %v, want %v; status %q", got, want, e.Status)
			}
			if !c.shown {
				return
			}
			// The stage is held to its flow all the while: back to To do is refused.
			e.previewControl("task_stage").Choice = "To do"
			previewClick(t, e, viewdoc.WidgetID("save"))
			log = e.PreviewLog().Log
			if last := log[len(log)-1]; last.Refused == "" {
				t.Fatalf("a done task went back to To do: %+v", last)
			}
		})
	}
}
