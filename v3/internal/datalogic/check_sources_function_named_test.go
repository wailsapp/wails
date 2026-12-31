package datalogic

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A computed value named as a function is expanded where the where reads it,
// not where it calls the function: a chore's days, days(last_done, now.date),
// leaves the where's own days(…) as written, so its unguarded date is noted.
func TestAComputedValueNamedAsAFunctionLeavesTheCallAlone(t *testing.T) {
	file := strings.Replace(choreFile, `"id": "idle", "name": "Idle"`, `"id": "days", "name": "Days"`, 1)
	files := fstest.MapFS{"data/chore.data.json": {Data: []byte(file)}}
	for _, where := range []string{"days(last_done, now.date) > 30", "days > 30"} {
		var project viewdoc.Project
		props, _ := json.Marshal(map[string]any{"object": "chore", "where": where})
		if err := json.Unmarshal([]byte(`{"version": 1, "name": "Chores", "windows": [{"id": "main", "name": "Main", "title": "Chores", "width": 400, "height": 300,
		  "root": {"id": "page", "type": "page", "children": [{"id": "chores", "type": "data-source", "props": `+string(props)+`}]}}]}`), &project); err != nil {
			t.Fatal(err)
		}
		noted := 0
		for _, p := range viewdoc.CheckDesign(&project, viewdoc.DesignOptions{Views: true, Data: files}) {
			if p.Code == CodeUnguardedDate {
				noted++
			}
		}
		if noted != 1 {
			t.Errorf("%s: noted %d unguarded dates, want 1", where, noted)
		}
	}
}
