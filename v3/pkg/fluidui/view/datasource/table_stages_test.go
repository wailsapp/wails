package datasource_test

import (
	"strings"
	"testing"
)

// Deals move through stages, Lead to Proposal, and end Won or Lost.
const dealData = `{
  "version": 1, "name": "Deal", "table": "deal",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "name", "name": "Name", "type": "string", "required": true},
    {"id": "stage", "name": "Stage", "type": "string", "choices": ["Lead", "Qualified", "Proposal", "Won", "Lost"]}
  ],
  "samples": [
    {"name": "Acme", "stage": "Lead"},
    {"name": "Brill", "stage": "Qualified"},
    {"name": "Cobalt", "stage": "Proposal"},
    {"name": "Dune", "stage": "Won"}
  ],
  "seed": true
}`

func dealView(table string) string {
	return `{"version": 1, "name": "Deals", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Deals", "width": 900, "height": 560,
  "root": {"id": "content", "type": "page", "props": {"gap": "8px"}, "children": [
    {"id": "deals", "type": "data-source", "props": {"object": "deal", "order": "name"}},
    {"id": "pipeline", "type": "table", "props": ` + table + `, "bindings": {"rows": {"source": "deals.rows", "mode": "oneWay"}}},
    {"id": "toasts", "type": "toaster"}
  ]}}]}`
}

func dealCase(t *testing.T, table, want string) *window {
	t.Helper()
	files := viewFiles(dealView(table), map[string]string{"deal": dealData})
	w := tableInApp(t, files, "app.view.json")
	sameTable(t, table, w.table("pipeline"), tableOnCanvas(t, files, "app.view.json", "pipeline", nil), want)
	return w
}

// TestANextStageButtonNamesWhereItGoesAlikeEverywhere: a button that writes @next names
// the stage it moves each row to, and shows on no row at the last stage or an outcome.
func TestANextStageButtonNamesWhereItGoesAlikeEverywhere(t *testing.T) {
	dealCase(t, `{"columns": ["Name", "Stage"], "rowActions": ["next = @next"], "rowActionsSet": {"next": {"stage": "@next"}}}`,
		"Acme | Lead [Qualified →]\nBrill | Qualified [Proposal →]\nCobalt | Proposal\nDune | Won\n")
}

// TestANextStageButtonMovesTheRowThroughTheDataSource: pressing it writes the next
// stage through the data-source, and the button then names the one after.
func TestANextStageButtonMovesTheRowThroughTheDataSource(t *testing.T) {
	w := dealCase(t, `{"columns": ["Name", "Stage"], "rowActions": ["next = @next"], "rowActionsSet": {"next": {"stage": "@next"}}}`,
		"Acme | Lead [Qualified →]\nBrill | Qualified [Proposal →]\nCobalt | Proposal\nDune | Won\n")
	w.pressRow("pipeline", 0, "next")
	w.until("Acme qualified", func() bool {
		return strings.HasPrefix(w.table("pipeline").String(), "Acme | Qualified [Proposal →]\n")
	})
}

// TestStatusButtonsShowAlikeEverywhere: one button per stage, outcomes last, each
// hidden on the rows already at it.
func TestStatusButtonsShowAlikeEverywhere(t *testing.T) {
	dealCase(t, `{"columns": ["Name"], "rowActions": ["stageQualified = Qualified", "stageWon = Won", "stageLost = Lost"],
		"rowActionsSet": {"stageQualified": {"stage": "'Qualified'"}, "stageWon": {"stage": "'Won'"}, "stageLost": {"stage": "'Lost'"}},
		"rowActionsShowWhen": {"stageQualified": "stage != 'Qualified'", "stageWon": "stage != 'Won'", "stageLost": "stage != 'Lost'"}}`,
		"Acme [Qualified, Won, Lost]\nBrill [Won, Lost]\nCobalt [Qualified, Won, Lost]\nDune [Qualified, Lost]\n")
}
