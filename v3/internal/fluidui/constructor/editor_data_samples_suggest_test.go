package constructor

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// Suggest samples adds records that fit the object, ones its logic saves, as one
// step of history, and undo takes them out.
func TestTheDataTabSuggestsSamples(t *testing.T) {
	views := viewsProject(t)
	mustChange(t)(viewgen.NewObject(views, "task", []viewgen.FieldSpec{{Name: "Title", Type: "string"}, {Name: "DueDate", Type: "time"}, {Name: "Done", Type: "bool"}}))
	e := openDataTab(t, filepath.Join(views, "home"+viewdoc.ViewFileSuffix))
	pressWidget(t, e, "data:object:task:suggest")
	task := readObject(t, views, "task")
	if len(task.Samples) != suggestedSampleCount {
		t.Fatalf("suggested %d samples, want %d; status %q", len(task.Samples), suggestedSampleCount, e.Status)
	}
	logic, err := datalogic.Compile(task)
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range task.Samples {
		if title, _ := sample["Title"].(string); title == "" {
			t.Errorf("a suggested sample has no title: %v", sample)
		}
		if refusal := logic.Check(logic.Sample(sample)); refusal != nil {
			t.Errorf("%v is refused: %s", sample, refusal.Problem)
		}
	}
	undoStep(t, e)
	if task := readObject(t, views, "task"); len(task.Samples) != 0 {
		t.Fatalf("undo left %d samples", len(task.Samples))
	}
}
