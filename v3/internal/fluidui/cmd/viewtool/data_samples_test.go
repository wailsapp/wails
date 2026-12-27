package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

const dataSamplesTask = `{
  "version": 1,
  "name": "Task",
  "table": "tasks",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "title", "name": "Title", "type": "string", "required": true, "unique": true},
    {"id": "status", "name": "Status", "type": "string", "choices": ["Open", "Done"]},
    {"id": "due", "name": "DueDate", "type": "time"},
    {"id": "hours", "name": "Hours", "type": "float64", "min": 1, "max": 8}
  ],
  "samples": [{"Title": "Buy milk", "Status": "Open"}]
}`

// -data-samples makes records that follow an object's samples, each one its logic
// saves, as the Data tab and wails3 edit data samples --suggest add them.
func TestDataSamplesMakesRecordsTheApplicationSaves(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "data", "task.data.json"), []byte(dataSamplesTask), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runDataSamples(folder, "task", 4, "Planner", &out); err != nil {
		t.Fatal(err)
	}
	var result dataSamplesResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Object != "task" || len(result.Samples) != 4 {
		t.Fatalf("result = %+v", result)
	}
	object, err := dataobject.Parse("task", []byte(dataSamplesTask))
	if err != nil {
		t.Fatal(err)
	}
	object.Samples = append(object.Samples, result.Samples...)
	if err := object.Validate(); err != nil {
		t.Fatalf("the object refuses the records: %v", err)
	}
	logic, err := datalogic.Compile(object)
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range result.Samples {
		if refusal := logic.Check(logic.Sample(sample)); refusal != nil {
			t.Errorf("%v is refused: %v", sample, refusal.Problem)
		}
	}
	if err := runDataSamples(folder, "task", 0, "", &out); err == nil {
		t.Fatal("no records to make is refused")
	}
	if err := runDataSamples(folder, "nothing", 2, "", &out); err == nil {
		t.Fatal("an object there is not is refused")
	}
}
