package fluidui

import (
	"strings"
	"testing"
)

func chartNode(t *testing.T, ui *UI) AccessibilityNode {
	t.Helper()
	if err := ui.Layout(Rect{W: 500, H: 400}); err != nil {
		t.Fatal(err)
	}
	return accessibleNode(t, ui, "sales")
}

func chartUI(t *testing.T, options ChartOptions) *UI {
	t.Helper()
	ui := NewUI()
	if err := ui.AddTree(NewChart(ChartProps{Options: options}).ID("sales")); err != nil {
		t.Fatal(err)
	}
	return ui
}

// A chart is drawn as shapes, so its name and values are all a screen reader has.
func TestChartIsReadByScreenReaders(t *testing.T) {
	options := chartTestOptions()
	options.Title, options.Description = "Visitors", "First quarter"
	node := chartNode(t, chartUI(t, options))
	if node.Role != AccessibilityImage || node.Name != "Visitors" || node.Actions&AccessibilityFocus == 0 {
		t.Fatalf("role %q, name %q, actions %v", node.Role, node.Name, node.Actions)
	}
	want := "First quarter. Desktop: Jan 186, Feb 305, Mar 237. Mobile: Jan 80, Feb 200, Mar 120"
	if node.Description != want {
		t.Fatalf("description %q, want %q", node.Description, want)
	}
}

func TestChartKeyboardSelectionIsAnnounced(t *testing.T) {
	options := chartTestOptions()
	options.ValueFormat = func(v float64) string { return "$" + chartFormat(&ChartOptions{}, v) }
	ui := chartUI(t, options)
	chartNode(t, ui)
	ui.FocusWidget("sales")
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyRight, false)
	said := ui.AccessibilityAnnouncements(0)
	if len(said) != 2 || said[0].Text != "Jan, Desktop: $186" || said[1].Text != "Feb, Desktop: $305" {
		t.Fatalf("announcements %v", said)
	}
	if node := chartNode(t, ui); node.Name != "Chart" || !strings.HasPrefix(node.Description, "Feb, Desktop: $305. ") {
		t.Fatalf("name %q, description %q", node.Name, node.Description)
	}
	// A key that moves nothing says nothing.
	ui.KeyDown(KeyEnd, false)
	count := len(ui.AccessibilityAnnouncements(0))
	ui.KeyDown(KeyRight, false)
	if got := len(ui.AccessibilityAnnouncements(0)); got != count {
		t.Fatalf("%d announcements after a key that moved nothing, want %d", got, count)
	}
	// Selecting from code does not move the reader's attention, so is not spoken.
	if err := ui.SetChartSelection("sales", 0, 0); err != nil {
		t.Fatal(err)
	}
	if got := len(ui.AccessibilityAnnouncements(0)); got != count {
		t.Fatalf("a programmatic selection was announced")
	}
}

func TestLargeChartIsSummarised(t *testing.T) {
	options := ChartOptions{Series: []ChartSeries{{Key: "cpu", Values: make([]float64, 100)}}}
	for i := range options.Series[0].Values {
		options.Labels = append(options.Labels, "t")
		options.Series[0].Values[i] = float64(i + 1)
	}
	node := chartNode(t, chartUI(t, options))
	if want := "cpu: 100 values from 1 to 100"; node.Description != want {
		t.Fatalf("description %q, want %q", node.Description, want)
	}
}

func TestPieAndTreemapChartsAreRead(t *testing.T) {
	pie := ChartOptions{Type: ChartPie, Labels: []string{"Go", "C"}, Series: []ChartSeries{{Key: "share", Values: []float64{3, 1}}}}
	if got := chartNode(t, chartUI(t, pie)).Description; got != "share: Go 3, C 1" {
		t.Errorf("pie description %q", got)
	}
	treemap := ChartOptions{Type: ChartTreemap, Nodes: []ChartNode{
		{Key: "src", Children: []ChartNode{{Key: "ui", Value: 4}, {Key: "gpu", Value: 2}}},
		{Key: "docs", Value: 1},
	}}
	ui := chartUI(t, treemap)
	if got := chartNode(t, ui).Description; got != "src 6, docs 1" {
		t.Errorf("treemap description %q", got)
	}
	ui.FocusWidget("sales")
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyRight, false)
	said := ui.AccessibilityAnnouncements(0)
	if len(said) != 2 || said[1].Text != "src / ui: 4" {
		t.Errorf("announcements %v", said)
	}
}

func TestEmptyAndRelabelledCharts(t *testing.T) {
	ui := chartUI(t, ChartOptions{Title: "Errors"})
	if got := chartNode(t, ui).Description; got != "No data" {
		t.Errorf("empty chart description %q", got)
	}
	locale, err := NewLocale("fr-FR")
	if err != nil {
		t.Fatal(err)
	}
	ui.SetLocale(locale)
	if got := chartNode(t, ui).Description; got != "Aucune donnée" {
		t.Errorf("French description %q", got)
	}
	label, description := "Errors this week", "None"
	ui.byID["sales"].Accessibility = &AccessibilityOptions{Label: &label, Description: description}
	if node := chartNode(t, ui); node.Name != label || node.Description != description {
		t.Errorf("name %q, description %q", node.Name, node.Description)
	}
}
