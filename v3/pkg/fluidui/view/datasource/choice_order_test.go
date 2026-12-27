package datasource_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const ticketData = `{
  "version": 1, "name": "Ticket", "table": "ticket",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "title", "name": "Title", "type": "string"},
    {"id": "priority", "name": "Priority", "type": "string", "choices": ["Urgent", "High", "Normal", "Low"]}
  ],
  "samples": [{"title": "Tidy", "priority": "Low"}, {"title": "Outage", "priority": "Urgent"}, {"title": "Report", "priority": "Normal"},
    {"title": "Bug", "priority": "High"}, {"title": "Idea"}],
  "seed": true
}`

// A field of choices is ordered by its choices, Urgent, High, Normal, Low, and not by
// their letters, which put High before Low before Normal before Urgent: in the app,
// whose database cannot know the choices' order, and on the canvas alike. A record
// with no priority comes first, as nothing does in any order.
func TestAFieldOfChoicesIsOrderedByItsChoicesEverywhere(t *testing.T) {
	for order, want := range map[string]string{
		"priority":  "Idea | \nOutage | Urgent\nBug | High\nReport | Normal\nTidy | Low\n",
		"-priority": "Tidy | Low\nReport | Normal\nBug | High\nOutage | Urgent\nIdea | \n",
	} {
		files := viewFiles(fmt.Sprintf(`{"version": 1, "name": "Tickets", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Tickets", "width": 600, "height": 560,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "tickets", "type": "data-source", "props": {"object": "ticket", "order": %q}},
    {"id": "list", "type": "table", "props": {"columns": ["Title", "Priority"]}, "bindings": {"rows": {"source": "tickets.rows", "mode": "oneWay"}}}
  ]}}]}`, order), map[string]string{"ticket": ticketData})
		app, canvas := tableInApp(t, files, "app.view.json").table("list"), tableOnCanvas(t, files, "app.view.json", "list", nil)
		sameTable(t, "order "+order, app, canvas, want)
	}
}

// A chart of a field of choices puts its bars in the choices' order too, in the app
// and on the canvas, which has the choices as Constructor's canvas gives them.
func TestAChartOfAFieldOfChoicesKeepsTheirOrderEverywhere(t *testing.T) {
	files := viewFiles(`{"version": 1, "name": "Tickets", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Tickets", "width": 600, "height": 560,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "tickets", "type": "data-source", "props": {"object": "ticket"}},
    {"id": "chart", "type": "chart", "props": {"x": "priority"}, "bindings": {"rows": {"source": "tickets.rows", "mode": "oneWay"}}}
  ]}}]}`, map[string]string{"ticket": ticketData})
	want := "Count: Urgent=1 High=1 Normal=1 Low=1 None=1\ntooltip: 1\n"
	if got := tableInApp(t, files, "app.view.json").shown("chart", "chart"); got != want {
		t.Errorf("in the app:\n%s\nwant:\n%s", got, want)
	}
	content, err := fs.ReadFile(files, "app.view.json")
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	root := project.Windows[0].Root
	options := viewdoc.RenderOptions{SampleRows: true, BoundRows: datalogic.PreviewRows(files, ".", root), BoundLists: datalogic.PreviewChoices(files, ".", root),
		Expressions: datalogic.Expressions{}, Now: time.Now}
	byID := canvasWidgets(t, project.Windows[0], options, "chart")
	if got := shown("chart", "chart", func(id string) (*fluidui.Widget, bool) { found, ok := byID[id]; return found, ok }); got != want {
		t.Errorf("on the canvas:\n%s\nwant:\n%s", got, want)
	}
}

// A record with no priority is not Low, so priority != 'Low' keeps it, and = keeps
// it out: alike in the app, whose empty field is "", and on the canvas, whose sample
// has no priority at all. An empty value equals only another empty one.
func TestAnEmptyChoiceComparesAlikeEverywhere(t *testing.T) {
	for where, want := range map[string]string{
		"priority != 'Low'":  "Outage | Urgent\nReport | Normal\nBug | High\nIdea | \n",
		"priority = 'Low'":   "Tidy | Low\n",
		"priority = ''":      "Idea | \n",
		"not priority":       "Idea | \n",
		"priority != ''":     "Tidy | Low\nOutage | Urgent\nReport | Normal\nBug | High\n",
		"priority < 'Zebra'": "Tidy | Low\nOutage | Urgent\nReport | Normal\nBug | High\n",
	} {
		files := viewFiles(fmt.Sprintf(`{"version": 1, "name": "Tickets", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Tickets", "width": 600, "height": 560,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "tickets", "type": "data-source", "props": {"object": "ticket", "where": %q}},
    {"id": "list", "type": "table", "props": {"columns": ["Title", "Priority"]}, "bindings": {"rows": {"source": "tickets.rows", "mode": "oneWay"}}}
  ]}}]}`, where), map[string]string{"ticket": ticketData})
		sameTable(t, "where "+where, tableInApp(t, files, "app.view.json").table("list"), tableOnCanvas(t, files, "app.view.json", "list", nil), want)
	}
}
