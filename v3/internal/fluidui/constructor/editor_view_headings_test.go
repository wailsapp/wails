package constructor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const headingTaskData = `{
  "version": 1, "name": "Task", "table": "task",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "title", "name": "Title", "type": "string"},
    {"id": "due", "name": "DueOn", "type": "time"},
    {"id": "status", "name": "Status", "type": "string", "choices": ["To do", "Doing", "Done"]},
    {"id": "project", "name": "Project", "type": "int"},
    {"id": "flagged", "name": "Flagged", "type": "bool"}
  ]
}`

const headingProjectData = `{
  "version": 1, "name": "Project", "table": "project",
  "fields": [{"id": "id", "name": "ID", "type": "int", "key": true}, {"id": "name", "name": "Name", "type": "string"}]
}`

// headingTaskView is a page of projects and the tasks of the one chosen, each table
// under a heading of its own, and an unheaded table of every task.
const headingTaskView = `{"version": 1, "name": "Work", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Work", "width": 900, "height": 640,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "title", "type": "heading", "props": {"text": "Work", "level": 1}},
    {"id": "projects", "type": "data-source", "props": {"object": "project"}},
    {"id": "tasks", "type": "data-source", "props": {"object": "task"}},
    {"id": "projectsHeading", "type": "heading", "props": {"text": "Projects", "level": 2}},
    {"id": "projectTable", "type": "table", "props": {"columns": ["Name"]}, "bindings": {"rows": {"source": "projects.rows", "mode": "oneWay"}}},
    {"id": "boardHeading", "type": "heading", "props": {"text": "Tasks", "level": 2}},
    {"id": "board", "type": "table", "props": {"columns": ["Title", "Due on", "Status"]}, "bindings": {"rows": {"source": "tasks.rows", "mode": "oneWay"}}},
    {"id": "all", "type": "table", "props": {"columns": ["Title"]}, "bindings": {"rows": {"source": "tasks.rows", "mode": "oneWay"}}}
  ]}}]}`

// openHeadingEditor opens the work view with its task board selected.
func openHeadingEditor(t *testing.T) *Editor {
	t.Helper()
	views := filepath.Join(t.TempDir(), "views")
	if err := os.MkdirAll(filepath.Join(views, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(views, "work"+viewdoc.ViewFileSuffix)
	for name, content := range map[string]string{
		view: headingTaskView,
		filepath.Join(views, "data", "task.data.json"):    headingTaskData,
		filepath.Join(views, "data", "project.data.json"): headingProjectData,
	} {
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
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
	e.Document.Selected = "board"
	return e
}

func headingText(t *testing.T, e *Editor, id string) string {
	t.Helper()
	n := e.Document.Node(id)
	if n == nil {
		t.Fatalf("no %s", id)
	}
	return textOf(n)
}

func setViewProp(t *testing.T, e *Editor, id, key string, value any) {
	t.Helper()
	if err := e.Document.Update(id, "Set "+key, func(n *viewdoc.Node) {
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		if value == nil {
			delete(n.Props, key)
			return
		}
		n.Props[key] = value
	}); err != nil {
		t.Fatal(err)
	}
}

// A view's heading reads as what the view keeps whenever an edit changes it, from a
// preset chosen in the palette or a where typed in the Inspector, in the same step of
// history as the change, so one Undo takes both back.
func TestAViewsHeadingFollowsWhatItKeeps(t *testing.T) {
	e := openHeadingEditor(t)
	runStageCommand(t, e, "where-preset:due:this-week")
	if got := headingText(t, e, "boardHeading"); got != "Tasks due this week" {
		t.Fatalf("after This week the heading reads %q", got)
	}
	setViewProp(t, e, "board", "where", "status = 'Doing'")
	if got := headingText(t, e, "boardHeading"); got != "Doing tasks" {
		t.Fatalf("after a where of one status the heading reads %q", got)
	}
	setViewProp(t, e, "board", "filterBy", "project")
	setViewProp(t, e, "board", "filterValueFrom", "projectTable")
	if got := headingText(t, e, "boardHeading"); got != "Doing tasks for the chosen project" {
		t.Fatalf("following the projects table the heading reads %q", got)
	}
	if !e.Document.Undo() {
		t.Fatal("nothing to undo")
	}
	if got := headingText(t, e, "boardHeading"); got != "Doing tasks" {
		t.Fatalf("one Undo leaves the heading %q, want it back with the filter", got)
	}
	if from, _ := e.Document.Node("board").Props["filterValueFrom"].(string); from != "" {
		t.Fatalf("one Undo left filterValueFrom %q", from)
	}
	setViewProp(t, e, "board", "where", "status = 'Doing' or status = 'To do'")
	if got := headingText(t, e, "boardHeading"); got != "Doing tasks" {
		t.Fatalf("a where the words cannot say changed the heading to %q", got)
	}
	if got := headingText(t, e, "projectsHeading"); got != "Projects" {
		t.Fatalf("another view's heading moved to %q", got)
	}
}

// A heading typed over is the person's: a change to the view leaves it as typed. One
// taken away stays away, and one emptied fills again.
func TestATypedHeadingIsThePersons(t *testing.T) {
	e := openHeadingEditor(t)
	setViewProp(t, e, "boardHeading", "text", "My week")
	setViewProp(t, e, "board", "where", "status = 'Doing'")
	if got := headingText(t, e, "boardHeading"); got != "My week" {
		t.Fatalf("a typed heading became %q", got)
	}
	setViewProp(t, e, "boardHeading", "text", "")
	setViewProp(t, e, "board", "where", "status = 'Done'")
	if got := headingText(t, e, "boardHeading"); got != "Done tasks" {
		t.Fatalf("an emptied heading reads %q, want it filled", got)
	}
	if err := e.Document.Remove("boardHeading"); err != nil {
		t.Fatal(err)
	}
	setViewProp(t, e, "board", "where", "status = 'To do'")
	if parent := e.Document.Parent("board"); parent != nil {
		if i := childIndex(parent, "board"); i > 0 && parent.Children[i-1].Type == "heading" && parent.Children[i-1].ID != "projectsHeading" {
			t.Fatalf("a heading taken away came back as %s", parent.Children[i-1].ID)
		}
	}
}

// heading-fill heads a view with what it keeps: the heading before it, or a new one at
// the level after the section it sits in, so the outline has no gap.
func TestHeadingFillHeadsAView(t *testing.T) {
	e := openHeadingEditor(t)
	e.Document.Selected = "all"
	runStageCommand(t, e, "heading-fill:all")
	parent := e.Document.Parent("all")
	i := childIndex(parent, "all")
	heading := parent.Children[i-1]
	if heading.Type != "heading" || textOf(heading) != "Tasks" {
		t.Fatalf("before the table is %s %q, want the heading Tasks", heading.Type, textOf(heading))
	}
	if level, _ := heading.Props["level"].(float64); level != 2 {
		t.Fatalf("the heading is level %v, want 2 under the page's heading", level)
	}
	for _, problem := range viewdoc.CheckDesign(e.Document.Project, viewdoc.DesignOptions{}) {
		if problem.Code == viewdoc.CodeHeadings {
			t.Errorf("the outline has a problem: %s", problem.Message)
		}
	}
	setViewProp(t, e, "all", "where", "status = 'Done'")
	if got := headingText(t, e, heading.ID); got != "Done tasks" {
		t.Fatalf("the filled heading reads %q after a where, want it to follow", got)
	}
	e.Document.Selected = "board"
	runStageCommand(t, e, "heading-fill:board")
	if got := headingText(t, e, "boardHeading"); got != "Tasks" {
		t.Fatalf("heading-fill gave the board's heading %q", got)
	}
}

// A table bound to a data-source's rows does not offer its rows as text in the
// Inspector, which would show a field of sample names that does nothing; unbound, it
// offers them again.
func TestABoundViewHidesItsRowsAsText(t *testing.T) {
	e := openHeadingEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	shown := func() bool {
		e.inspectorDirty = true
		e.Tick()
		_, ok := e.UI.Lookup("property:rows")
		return ok
	}
	if shown() {
		t.Fatal("a bound table offers its rows as text")
	}
	if err := e.Document.Update("board", "Unbind", func(n *viewdoc.Node) { delete(n.Extra, "bindings") }); err != nil {
		t.Fatal(err)
	}
	if !shown() {
		t.Fatal("an unbound table does not offer its rows")
	}
}

// A yes or no field keeps a view's rows by one choice, its yes or its no in place of
// the other and beside a period, and the heading says which; a table tints the rows it
// holds for, first among its highlights.
func TestAYesOrNoKeepsAViewsRowsByOneChoice(t *testing.T) {
	e := openHeadingEditor(t)
	runStageCommand(t, e, "where-flag:flagged:no")
	if got := headingText(t, e, "boardHeading"); got != "Tasks not flagged" {
		t.Fatalf("after No the heading reads %q", got)
	}
	runStageCommand(t, e, "where-flag:flagged:yes")
	if where, _ := e.Document.Node("board").Props["where"].(string); where != "flagged" {
		t.Fatalf("Yes in place of No left the where %q", where)
	}
	runStageCommand(t, e, "where-preset:due:this-week")
	runStageCommand(t, e, "where-flag:flagged:no")
	if got := headingText(t, e, "boardHeading"); got != "Tasks due this week not flagged" {
		t.Fatalf("No beside This week reads %q", got)
	}
	runStageCommand(t, e, "highlight-flag:flagged")
	rules, _ := viewdoc.ParseHighlightRules(e.Document.Node("board").Props["highlight"])
	if len(rules) != 1 || rules[0].Where != "flagged" || rules[0].Label != "Flagged" {
		t.Fatalf("the highlight is %+v", rules)
	}
}

// A view that follows a select is headed by what the select's label names, and the
// heading follows when the label is changed.
func TestAHeadingFollowsTheLabelOfTheSelectItFollows(t *testing.T) {
	e := openHeadingEditor(t)
	if _, err := e.Document.Add("content", -1, "select"); err != nil {
		t.Fatal(err)
	}
	chooser := e.Document.Selected
	setViewProp(t, e, chooser, "label", "Choose a person:")
	setViewProp(t, e, "board", "filterBy", "title")
	setViewProp(t, e, "board", "filterValueFrom", chooser)
	if got := headingText(t, e, "boardHeading"); got != "Tasks for the chosen person" {
		t.Fatalf("following the select the heading reads %q", got)
	}
	setViewProp(t, e, chooser, "label", "Team member")
	if got := headingText(t, e, "boardHeading"); got != "Tasks for the chosen team member" {
		t.Fatalf("after the select's label changed the heading reads %q", got)
	}
}
