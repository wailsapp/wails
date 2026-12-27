package constructor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const stagesDealData = `{
  "version": 1, "name": "Deal", "table": "deal",
  "fields": [
    {"id": "id", "name": "ID", "type": "int", "key": true},
    {"id": "name", "name": "Name", "type": "string", "required": true},
    {"id": "stage", "name": "Stage", "type": "string", "choices": ["Lead", "Qualified", "Proposal", "Won", "Lost"]}
  ],
  "samples": [{"id": 1, "name": "Acme", "stage": "Lead"}, {"id": 2, "name": "Brill", "stage": "Proposal"}]
}`

const stagesDealView = `{"version": 1, "name": "Deals", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Deals", "width": 900, "height": 560,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "deals", "type": "data-source", "props": {"object": "deal"}},
    {"id": "pipeline", "type": "table", "props": {"columns": ["Name", "Stage"]}, "bindings": {"rows": {"source": "deals.rows", "mode": "oneWay"}}}
  ]}}]}`

// openStagesEditor opens a view of deals, whose stage has choices, with its table selected.
func openStagesEditor(t *testing.T) *Editor {
	t.Helper()
	views := filepath.Join(t.TempDir(), "views")
	if err := os.MkdirAll(filepath.Join(views, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(views, "deals"+viewdoc.ViewFileSuffix)
	for name, content := range map[string]string{view: stagesDealView, filepath.Join(views, "data", "deal.data.json"): stagesDealData} {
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
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.Document.Selected = "pipeline"
	return e
}

func runStageCommand(t *testing.T, e *Editor, id string) {
	t.Helper()
	for _, command := range e.Commands() {
		if command.ID == id {
			if command.Disabled {
				t.Fatalf("%s is disabled: %s", id, command.DisabledReason)
			}
			command.Run()
			return
		}
	}
	var ids []string
	for _, command := range e.Commands() {
		ids = append(ids, command.ID)
	}
	t.Fatalf("no command %s among %v", id, ids)
}

// TestATableOffersAButtonPerStatusAsOneCommand: the table's status field gives one
// command that adds a button per choice, each hidden on the rows at it, outcomes last,
// and one that adds a Next stage button, both undone in one step.
func TestATableOffersAButtonPerStatusAsOneCommand(t *testing.T) {
	e := openStagesEditor(t)
	runStageCommand(t, e, "table-status-buttons:stage")
	props := e.Document.Node("pipeline").Props
	lines := viewdoc.RenderList(props["rowActions"])
	want := []string{"stageLead = Lead", "stageQualified = Qualified", "stageProposal = Proposal", "stageWon = Won", "stageLost = Lost"}
	if !slices.Equal(lines, want) {
		t.Fatalf("rowActions are %v, want %v", lines, want)
	}
	buttons, err := viewdoc.ParseRowButtons(viewdoc.Props(props))
	if err != nil {
		t.Fatal(err)
	}
	if got := buttons[3].Set["stage"]; got != "'Won'" || buttons[3].ShowWhen != "stage != 'Won'" {
		t.Fatalf("Won writes %q and shows when %q", got, buttons[3].ShowWhen)
	}
	runStageCommand(t, e, "table-status-buttons:stage")
	if again := viewdoc.RenderList(e.Document.Node("pipeline").Props["rowActions"]); len(again) != len(want) {
		t.Fatalf("running it again added buttons: %v", again)
	}
	runStageCommand(t, e, "table-next-stage:stage")
	sets := e.Document.Node("pipeline").Props["rowActionsSet"].(map[string]any)
	if next, _ := sets["next"].(map[string]any); next["stage"] != viewdoc.NextStage {
		t.Fatalf("the Next stage button writes %v", sets["next"])
	}
	if !e.Document.Undo() {
		t.Fatal("nothing to undo")
	}
	if _, has := e.Document.Node("pipeline").Props["rowActionsSet"].(map[string]any)["next"]; has {
		t.Fatal("undo kept the Next stage button")
	}
}

// TestNextStageIsNotOfferedWithoutTwoStages: a field whose choices are all outcomes
// has nothing to move along, and says so.
func TestNextStageIsNotOfferedWithoutTwoStages(t *testing.T) {
	e := openStagesEditor(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(e.Path), "data", "deal.data.json"),
		[]byte(strings.Replace(stagesDealData, `"Lead", "Qualified", "Proposal", "Won", "Lost"`, `"Won", "Lost"`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, command := range e.Commands() {
		if command.ID == "table-next-stage:stage" {
			if !command.Disabled || !strings.Contains(command.DisabledReason, "fewer than two stages") {
				t.Fatalf("Next stage is offered for Won and Lost: %+v", command)
			}
			return
		}
	}
	t.Fatal("no Next stage command")
}

// TestAStatusFieldCanOnlyMoveForward: the stage field's settings keep it moving
// forward with one toggle, which writes the data file's rules that refuse a step back,
// and takes them away again.
func TestAStatusFieldCanOnlyMoveForward(t *testing.T) {
	skipSlow(t)
	stages := openStagesEditor(t)
	e := openDataTab(t, stages.Path)
	const toggle = "data:object:deal:field:stage:flow:forward"
	pressWidget(t, e, "data:object:deal:field:stage")
	if _, ok := e.UI.Lookup("data:object:deal:field:name:flow:forward"); ok {
		t.Fatal("a field without choices offers a flow")
	}
	flip(t, e, toggle, true)
	object, err := viewgen.LoadObject(filepath.Dir(stages.Path), "deal")
	if err != nil {
		t.Fatal(err)
	}
	if !datalogic.IsForwardOnly(object, "stage") || len(object.Rules) != 4 {
		t.Fatalf("the deal's rules are %+v; status %q", object.Rules, e.Status)
	}
	flip(t, e, toggle, false)
	if object, _ = viewgen.LoadObject(filepath.Dir(stages.Path), "deal"); len(object.Rules) != 0 {
		t.Fatalf("the rules stayed: %+v", object.Rules)
	}
}

// TestATableKeepsAPeriodByOneChoice: a table of deals with a close date offers its
// periods as commands, and one takes the place of another.
func TestATableKeepsAPeriodByOneChoice(t *testing.T) {
	e := openStagesEditor(t)
	data := filepath.Join(filepath.Dir(e.Path), "data", "deal.data.json")
	if err := os.WriteFile(data, []byte(strings.Replace(stagesDealData, `{"id": "name",`, `{"id": "closes", "name": "ClosesOn", "type": "time"}, {"id": "name",`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	runStageCommand(t, e, "where-preset:closes:this-week")
	if got := e.Document.Node("pipeline").Props["where"]; got != "days(now.weekStart, closesOn) >= 0 and days(now.weekStart, closesOn) < 7" {
		t.Fatalf("This week's where is %v", got)
	}
	runStageCommand(t, e, "where-preset:closes:overdue")
	if got := e.Document.Node("pipeline").Props["where"]; got != "days(closesOn, now.date) > 0 and stage != 'Won' and stage != 'Lost'" {
		t.Fatalf("Overdue's where is %v", got)
	}
}

func TestATableMarksItsOverdueRowsByOneChoice(t *testing.T) {
	e := openStagesEditor(t)
	data := filepath.Join(filepath.Dir(e.Path), "data", "deal.data.json")
	if err := os.WriteFile(data, []byte(strings.Replace(stagesDealData, `{"id": "name",`, `{"id": "closes", "name": "ClosesOn", "type": "time"}, {"id": "name",`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	e.Document.Node("pipeline").Props["highlight"] = []any{map[string]any{"where": "amount > 1000", "tone": "success", "label": "Big"}}
	runStageCommand(t, e, "highlight-overdue:closes")
	runStageCommand(t, e, "highlight-overdue:closes") // a second time replaces the first
	rules, err := viewdoc.ParseHighlightRules(e.Document.Node("pipeline").Props["highlight"])
	if err != nil || len(rules) != 2 {
		t.Fatalf("highlights %v (%v), want Overdue then Big", rules, err)
	}
	if rules[0].Label != "Overdue" || rules[0].Tone != "danger" || rules[0].Where != "days(closesOn, now.date) > 0 and stage != 'Won' and stage != 'Lost'" || rules[1].Label != "Big" {
		t.Errorf("highlights %+v", rules)
	}
}
