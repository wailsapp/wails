package datasource_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// conditionNodes are an empty state, a note of low stock, a count of open jobs, and a
// button a ticked box lets someone use.
var conditionNodes = []string{
	`{"id": "nothing", "type": "text", "props": {"text": "No jobs yet", "visibleWhen": {"source": "jobs", "count": "== 0"}}}`,
	`{"id": "low", "type": "badge", "props": {"text": "Low stock", "visibleWhen": {"source": "jobs", "where": "qty < reorder", "count": "> 0"}}}`,
	`{"id": "busy", "type": "text", "props": {"text": "Busy", "visibleWhen": {"source": "jobs.rows", "filterBy": "status", "filterValue": "Open", "count": ">= 3"}}}`,
	`{"id": "sure", "type": "checkbox", "props": {"label": "I am sure"}}`,
	`{"id": "clear", "type": "button", "props": {"label": "Clear", "enabledWhen": {"node": "sure", "checked": true}}}`,
	`{"id": "finding", "type": "text", "props": {"text": "Finding", "visibleWhen": {"node": "find", "value": "!= ''"}}}`,
}

// conditionsShown is which of the condition nodes show, and whether Clear can be used.
func conditionsShown(visible, enabled func(string) bool) string {
	var out strings.Builder
	for _, id := range []string{"nothing", "low", "busy", "finding"} {
		fmt.Fprintf(&out, "%s %v, ", id, visible(viewdoc.WidgetID(id)))
	}
	fmt.Fprintf(&out, "clear usable %v", enabled(viewdoc.WidgetID("clear")))
	return out.String()
}

func (w *window) conditions() string {
	return conditionsShown(w.host.Visible, func(id string) bool {
		if _, found := w.host.Lookup(id + "::control"); found {
			return w.host.Enabled(id + "::control")
		}
		return w.host.Enabled(id)
	})
}

// conditionsOnCanvas is what Constructor shows of the condition nodes, over the data
// files' samples: as Preview's first frame shows them, and as the design canvas does,
// which dims what a condition hides in place of hiding it.
func conditionsOnCanvas(t *testing.T, files fs.FS, design bool) string {
	t.Helper()
	content, err := fs.ReadFile(files, "app.view.json")
	must(t, err)
	var project viewdoc.Project
	must(t, json.Unmarshal(content, &project))
	window := project.Windows[0]
	options := viewdoc.RenderOptions{Design: design, SampleRows: true, BoundRows: datalogic.PreviewRows(files, ".", window.Root),
		Expressions: datalogic.Expressions{}, Now: time.Now}
	byID := canvasWidgets(t, window, options, "nothing")
	return conditionsShown(func(id string) bool {
		w := byID[id]
		return w != nil && !w.Hidden && (w.Opacity == nil || *w.Opacity > .5)
	}, func(id string) bool {
		w := byID[id+"::control"]
		if w == nil {
			w = byID[id]
		}
		return w != nil && !w.Disabled
	})
}

// TestConditionsShowAlikeOnTheCanvasInPreviewAndInTheApp: the same rows give the same
// components shown, and the app follows its rows and controls as they change.
func TestConditionsShowAlikeOnTheCanvasInPreviewAndInTheApp(t *testing.T) {
	files := viewFiles(jobsWith(conditionNodes...), map[string]string{"job": jobData})
	const first = "nothing false, low true, busy false, finding false, clear usable false"
	if got := conditionsOnCanvas(t, files, false); got != first {
		t.Errorf("Preview's first frame:\n%s\nwant\n%s", got, first)
	}
	// The design canvas dims the same components, and leaves Clear as it is drawn.
	if got, want := conditionsOnCanvas(t, files, true), strings.Replace(first, "clear usable false", "clear usable true", 1); got != want {
		t.Errorf("the canvas:\n%s\nwant\n%s", got, want)
	}
	w := tableInApp(t, files, "app.view.json")
	if got := w.conditions(); got != first {
		t.Errorf("the app:\n%s\nwant\n%s", got, first)
	}

	w.press("sure")
	w.choose("find", "ca")
	if got, want := w.conditions(), "nothing false, low true, busy false, finding true, clear usable true"; got != want {
		t.Errorf("ticked and searching:\n%s\nwant\n%s", got, want)
	}
	w.choose("find", "")

	// adapter, Cable and Hub are the low ones, Mouse is not.
	for _, name := range []string{"adapter", "Cable", "Hub"} {
		w.pressRow("stock", 0, "delete")
		w.until(name+" gone", func() bool {
			return len(w.table("stock").Cells) < 4 && !strings.Contains(w.table("stock").String(), name)
		})
	}
	w.until("no low stock", func() bool { return !w.host.Visible(viewdoc.WidgetID("low")) })
	if w.host.Visible(viewdoc.WidgetID("nothing")) {
		t.Errorf("the empty state shows with Mouse still there")
	}
	w.pressRow("stock", 0, "delete")
	w.until("the empty state", func() bool { return w.host.Visible(viewdoc.WidgetID("nothing")) })
}
