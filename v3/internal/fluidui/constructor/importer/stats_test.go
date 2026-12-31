package importer_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// sourceRecorded are what the source Constructor's apps' stats showed over
// their samples, in its Preview and in the app it generated, at the clock each run
// was recorded at (recordedAt).
var sourceRecorded = map[string]map[string]string{
	"dogfood18-helpdesk":    {"stat_1": "5", "stat_2": "2", "stat_3": "3"},
	"dogfood18-charity":     {"stat_1": "£3,485.00", "stat_2": "£246.25", "stat_3": "3"},
	"dogfood19-recruitment": {"stat_1": "2", "stat_2": "4", "stat_3": "0", "stat_4": "2"},
	"dogfood19-cafe":        {"stat_1": "£23.80", "stat_2": "4", "stat_3": "11", "stat_4": "2"},
	"dogfood20-hire":        {"stat_1": "4", "stat_2": "1", "stat_3": "£135.00", "stat_4": "£340.00"},
	"dogfood20-club":        {"stat_1": "7", "stat_2": "4", "stat_3": "1", "stat_4": "50%"},
	// The source's computed-parity fixture: on hand is a total of stock movements.
	"computed-parity": {"lowest": "0", "reorder_count": "2", "flagged": "2"},
}

// An imported stat adds up its data-source's rows as the project's stat added up its
// table: over the same samples, at the same clock, it shows what the source showed.
func TestImportedStatsShowWhatTheSourceRecorded(t *testing.T) {
	projects := corpus(t)
	for _, name := range slices.Sorted(maps.Keys(sourceRecorded)) {
		t.Run(name, func(t *testing.T) {
			clockFor(t, name)
			result, err := importer.Convert(projects[name], nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
			if err != nil {
				t.Fatal(err)
			}
			widgets, _ := drawn(t, viewFiles(result), result.Views[0])
			shown := map[string]string{}
			for _, widget := range widgets {
				shown[widget.ID] = widget.Text
			}
			for _, stat := range slices.Sorted(maps.Keys(sourceRecorded[name])) {
				want := sourceRecorded[name][stat]
				if got := shown[viewdoc.WidgetID(stat)+"::value"]; got != want {
					t.Errorf("%s shows %q; the source showed %q", stat, got, want)
					for _, note := range result.Notes {
						if note.Node == stat {
							t.Logf("  %s", note)
						}
					}
				}
			}
		})
	}
}
