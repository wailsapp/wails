package datasource_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The window-parity helper, for what a stat, a chart and a list bound to rows show.
// A test gives the node, which jobsWith puts in the jobs window beside a table of
// the jobs with a Delete button, and checks the app and the canvas show the same:
//
//	w := shownCase(t, files, "total", want)  // the app and the canvas show want
//	w.pressRow("stock", 2, "delete")         // a change the node follows

// jobsWith is the jobs window with nodes beside the table of jobs.
func jobsWith(nodes ...string) string {
	return strings.Replace(jobView(`{"columns": ["Name"], "rowDelete": true}`), `{"id": "toasts", "type": "toaster"}`,
		strings.Join(append(nodes, `{"id": "toasts", "type": "toaster"}`), ", "), 1)
}

// bound is a node of a type with props, whose rows are the jobs'.
func bound(id, typeName, props string) string {
	return fmt.Sprintf(`{"id": %q, "type": %q, "props": %s, "bindings": {"rows": {"source": "jobs.rows", "mode": "oneWay"}}}`, id, typeName, props)
}

// shown reads what a stat, chart or list shows, from its widgets by ID.
func shown(typeName, id string, lookup func(string) (*fluidui.Widget, bool)) string {
	widget := viewdoc.WidgetID(id)
	switch typeName {
	case "stat":
		var out strings.Builder
		for _, part := range []string{"label", "value", "delta"} {
			if found, ok := lookup(widget + "::" + part); ok {
				fmt.Fprintf(&out, "%s: %s\n", part, found.Text)
			}
		}
		if _, ok := lookup(widget + "::icon"); ok {
			out.WriteString("icon\n")
		}
		if found, ok := lookup(widget + "::delta"); ok && found.Accessibility != nil && found.Accessibility.Description != "" {
			fmt.Fprintf(&out, "trend: %s\n", found.Accessibility.Description)
		}
		return out.String()
	case "list":
		var out strings.Builder
		for i := 0; ; i++ {
			item, ok := lookup(fmt.Sprintf("%s::item%d", widget, i))
			if !ok {
				break
			}
			if group, grouped := lookup(fmt.Sprintf("%s::group%d::group", widget, i)); grouped {
				count, _ := lookup(fmt.Sprintf("%s::group%d::count", widget, i))
				fmt.Fprintf(&out, "## %s %s\n", group.Text, count.Text)
			}
			out.WriteString(item.Text + "\n")
		}
		if empty, ok := lookup(widget + "::empty"); ok {
			fmt.Fprintf(&out, "empty: %s\n", empty.Text)
		}
		return out.String()
	}
	var out strings.Builder
	chart, ok := lookup(widget + "::chart")
	if !ok {
		chart, _ = lookup(widget)
	}
	if chart == nil || chart.Chart == nil {
		return "no chart\n"
	}
	for _, series := range chart.Chart.Series {
		fmt.Fprintf(&out, "%s:", series.Label)
		for i, value := range series.Values {
			fmt.Fprintf(&out, " %s=%s", chart.Chart.Labels[i], strconv.FormatFloat(value, 'f', -1, 64))
		}
		out.WriteString("\n")
	}
	if len(chart.Chart.Series) > 0 && chart.Chart.TooltipFormat != nil {
		fmt.Fprintf(&out, "tooltip: %s\n", chart.Chart.TooltipFormat(chart.Chart.Series[0].Values[0]))
	}
	for row := 0; ; row++ {
		var cells []string
		for col := 0; ; col++ {
			cell, ok := lookup(fmt.Sprintf("%s::table::row%d::cell%d", widget, row, col))
			if !ok {
				break
			}
			cells = append(cells, cell.Text)
		}
		if len(cells) == 0 {
			break
		}
		fmt.Fprintf(&out, "| %s |\n", strings.Join(cells, " | "))
	}
	return out.String()
}

// shownInApp is what a running view shows of a node.
func (w *window) shown(typeName, id string) string {
	w.t.Helper()
	return shown(typeName, id, w.host.Lookup)
}

// shownOnCanvas is what Constructor's canvas shows of a node, over the samples.
func shownOnCanvas(t *testing.T, files fs.FS, typeName, id string, filters map[string]string) string {
	t.Helper()
	content, err := fs.ReadFile(files, "app.view.json")
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	window := project.Windows[0]
	options := viewdoc.RenderOptions{SampleRows: true, BoundRows: datalogic.PreviewRows(files, ".", window.Root),
		Expressions: datalogic.Expressions{}, TableFilters: filters, Now: time.Now}
	byID := canvasWidgets(t, window, options, id)
	return shown(typeName, id, func(id string) (*fluidui.Widget, bool) { found, ok := byID[id]; return found, ok })
}

// shownCase checks that a node shows want both in the app and on the canvas.
func shownCase(t *testing.T, files fs.FS, typeName, id, want string) *window {
	t.Helper()
	w := tableInApp(t, files, "app.view.json")
	if got := w.shown(typeName, id); got != want {
		t.Errorf("%s %s, in the app:\n%s\nwant:\n%s", typeName, id, got, want)
	}
	if got := shownOnCanvas(t, files, typeName, id, nil); got != want {
		t.Errorf("%s %s, on the canvas:\n%s\nwant:\n%s", typeName, id, got, want)
	}
	return w
}

// statCase checks what a stat of the jobs shows, with props.
func statCase(t *testing.T, props, want string) *window {
	t.Helper()
	files := viewFiles(jobsWith(bound("total", "stat", props)), map[string]string{"job": jobData})
	return shownCase(t, files, "stat", "total", want)
}

func TestAStatAddsUpItsRowsAlikeEverywhere(t *testing.T) {
	statCase(t, `{"label": "Jobs"}`, "label: Jobs\nvalue: 4\n")
	statCase(t, `{"label": "Open", "aggregate": "count", "filterBy": "status", "filterValue": "open"}`, "label: Open\nvalue: 2\n")
	statCase(t, `{"label": "Low", "aggregate": "count", "where": "qty < reorder"}`, "label: Low\nvalue: 3\n")
	statCase(t, `{"label": "Stock", "aggregate": "sum", "column": "value", "format": "currency"}`, "label: Stock\nvalue: £5,412.00\n")
	statCase(t, `{"label": "Stock", "aggregate": "sum", "expression": "qty * price", "currency": "$", "decimals": 0}`, "label: Stock\nvalue: $5,412\n")
	statCase(t, `{"label": "Average", "aggregate": "avg", "column": "qty"}`, "label: Average\nvalue: 12.75\n")
	statCase(t, `{"label": "Least", "aggregate": "min", "column": "price"}`, "label: Least\nvalue: 4.5\n")
	statCase(t, `{"label": "Most", "aggregate": "max", "column": "price", "format": {"format": "currency", "prefix": "up to "}}`, "label: Most\nvalue: up to £1,234.50\n")
	statCase(t, `{"label": "None", "aggregate": "avg", "column": "qty", "where": "qty > 100"}`, "label: None\nvalue: —\n")
	statCase(t, `{"label": "None", "aggregate": "sum", "column": "qty", "where": "qty > 100"}`, "label: None\nvalue: 0\n")
	statCase(t, `{"label": "Share", "aggregate": "avg", "expression": "qty < reorder", "format": "percent"}`, "label: Share\nvalue: 75%\n")
}

func TestAStatShowsItsIconAndTrendAlikeEverywhere(t *testing.T) {
	statCase(t, `{"label": "Jobs", "icon": "briefcase", "delta": "+2 this week", "trend": "up"}`,
		"label: Jobs\nvalue: 4\ndelta: +2 this week\nicon\ntrend: Up\n")
	statCase(t, `{"label": "Jobs", "trend": "down"}`, "label: Jobs\nvalue: 4\ndelta: Down\ntrend: Down\n")
}

// TestAStatFollowsItsRows: a stat shows its rows' total again when they change.
func TestAStatFollowsItsRows(t *testing.T) {
	w := statCase(t, `{"label": "Stock", "aggregate": "sum", "column": "qty"}`, "label: Stock\nvalue: 51\n")
	w.pressRow("stock", 3, "delete") // Mouse
	w.until("Mouse gone from the total", func() bool { return w.shown("stat", "total") == "label: Stock\nvalue: 16\n" })
}

func TestAListShowsAFieldOfItsRowsAlikeEverywhere(t *testing.T) {
	list := func(props, want string) *window {
		t.Helper()
		files := viewFiles(jobsWith(bound("names", "list", props)), map[string]string{"job": jobData})
		return shownCase(t, files, "list", "names", want)
	}
	list(`{"itemColumn": "name"}`, "adapter\nCable\nHub\nMouse\n")
	list(`{"itemColumn": "Name", "sortBy": "qty", "sortDesc": true}`, "Mouse\nCable\nadapter\nHub\n")
	list(`{"itemColumn": "name", "where": "qty < reorder", "rowLimit": 2, "ordered": true}`, "1. adapter\n2. Cable\n")
	list(`{"itemColumn": "status", "filterBy": "status", "filterOp": "notEquals", "filterValue": "Open"}`, "Cancelled\nDone\n")
	list(`{"itemColumn": "name", "where": "qty > 100", "emptyText": "Nothing low"}`, "empty: Nothing low\n")
	w := list(`{"itemColumn": "name", "sortBy": "name"}`, "adapter\nCable\nHub\nMouse\n")
	w.pressRow("stock", 0, "delete")
	w.until("adapter gone from the list", func() bool { return w.shown("list", "names") == "Cable\nHub\nMouse\n" })
}

func TestAListFollowsItsSearchBox(t *testing.T) {
	files := viewFiles(jobsWith(bound("names", "list", `{"itemColumn": "name", "searchBox": "find"}`)), map[string]string{"job": jobData})
	w := tableInApp(t, files, "app.view.json")
	w.choose("find", "a")
	if got, canvas := w.shown("list", "names"), shownOnCanvas(t, files, "list", "names", map[string]string{"find": "a"}); got != "adapter\nCable\n" || canvas != got {
		t.Errorf("searched for a: the app shows\n%s\nand the canvas\n%s", got, canvas)
	}
}

// chartCase checks what a chart of the jobs shows, with props.
func chartCase(t *testing.T, props, want string) *window {
	t.Helper()
	files := viewFiles(jobsWith(bound("chart", "chart", props)), map[string]string{"job": jobData})
	return shownCase(t, files, "chart", "chart", want)
}

func TestAChartAddsUpItsRowsAlikeEverywhere(t *testing.T) {
	chartCase(t, `{"x": "status"}`, "Count: Cancelled=1 Done=1 Open=2\ntooltip: 1\n")
	chartCase(t, `{"x": "status", "series": ["qty", {"label": "Stock", "aggregate": "sum", "expression": "qty * price", "where": "qty > 0"}], "sort": "value"}`,
		"Qty: Done=35 Open=12 Cancelled=4\nStock: Done=420 Open=54 Cancelled=4938\ntooltip: 35\n")
	chartCase(t, `{"x": "urgent", "where": "status != 'Cancelled'", "series": [{"aggregate": "avg", "column": "price"}]}`,
		"Average price: No=15.995 Yes=4.5\ntooltip: 16\n")
	chartCase(t, `{"series": [{"label": "Value", "aggregate": "sum", "column": "value"}], "format": "currency"}`,
		"Value: All rows=5412\ntooltip: £5,412.00\n")
	chartCase(t, `{"x": "status", "series": ["value"], "format": "currency", "decimals": 0, "showTable": true, "sort": "none", "limit": 2}`,
		"Value: Cancelled=4938 Open=54\ntooltip: £4,938\n| Status | Value |\n| Cancelled | £4,938 |\n| Open | £54 |\n")
}

// TestAChartFollowsItsRows: a chart draws its rows again when they change.
func TestAChartFollowsItsRows(t *testing.T) {
	w := chartCase(t, `{"x": "status"}`, "Count: Cancelled=1 Done=1 Open=2\ntooltip: 1\n")
	w.pressRow("stock", 2, "delete") // Hub, which is open
	w.until("Hub gone from the chart", func() bool { return w.shown("chart", "chart") == "Count: Cancelled=1 Done=1 Open=1\ntooltip: 1\n" })
}

// The orders a shop took, on days a few months apart.
const orderData = `{
  "version": 1, "name": "Order", "table": "order",
  "fields": [
    {"id": "id", "name": "ID", "type": "string", "key": true},
    {"id": "placed", "name": "Placed", "type": "time"},
    {"id": "total", "name": "Total", "type": "float64"}
  ],
  "samples": [
    {"placed": "2026-10-30", "total": 10},
    {"placed": "2026-11-02", "total": 20},
    {"placed": "2026-11-03", "total": 5},
    {"placed": "2027-01-15", "total": 40},
    {"total": 1}
  ],
  "seed": true
}`

func TestAChartPutsDatesInBucketsAlikeEverywhere(t *testing.T) {
	orders := func(props, want string) {
		t.Helper()
		files := viewFiles(`{"version": 1, "name": "Orders", "requires": ["wails.native-views/1"], "windows": [{"id": "main", "name": "Orders", "width": 600, "height": 560,
  "root": {"id": "content", "type": "page", "children": [
    {"id": "orders", "type": "data-source", "props": {"object": "order", "order": "placed"}},
    {"id": "chart", "type": "chart", "props": `+props+`, "bindings": {"rows": {"source": "orders.rows", "mode": "oneWay"}}}
  ]}}]}`, map[string]string{"order": orderData})
		shownCase(t, files, "chart", "chart", want)
	}
	orders(`{"x": "placed", "bucket": "month", "series": ["total"]}`, "Total: Oct 2026=10 Nov 2026=25 Dec 2026=0 Jan 2027=40 None=1\ntooltip: 10\n")
	orders(`{"x": "placed", "bucket": "week", "series": ["total"], "where": "total > 1"}`,
		"Total: 26 Oct=10 2 Nov=25 9 Nov=0 16 Nov=0 23 Nov=0 30 Nov=0 7 Dec=0 14 Dec=0 21 Dec=0 28 Dec=0 4 Jan=0 11 Jan=40\ntooltip: 10\n")
	orders(`{"x": "placed", "bucket": "quarter", "series": ["total"], "where": "total > 1"}`, "Total: Q4 2026=35 Q1 2027=40\ntooltip: 35\n")
}
