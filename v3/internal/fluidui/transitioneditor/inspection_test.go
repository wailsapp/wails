package transitioneditor

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"strings"
	"testing"
	"time"
)

func TestInspectorViewsUseLiveGeometrySourceAndHostCounters(t *testing.T) {
	e, app, _, input := attachedFixture(t)
	input.Widget.Source = fluidui.SourceLocation{File: "app/panel.go", Line: 42, Function: "app.build"}
	e.options.Performance = func() PerformanceSnapshot {
		return PerformanceSnapshot{Device: "test device", Draws: 10, Full: 2, Partial: 3, Retained: 5, DrawP50: 100 * time.Microsecond}
	}
	if !e.SetTarget(input.Widget.ID) || !e.SetView("computed") {
		t.Fatal("selection/view failed")
	}
	if e.sections["inspection-computed"].Hidden || !e.sections["properties"].Hidden || !e.sections["motion-panel"].Hidden {
		t.Fatal("pages overlap")
	}
	if !strings.Contains(e.controls["inspection-computed"].Text, "customer-filter") || !strings.Contains(e.controls["inspection-computed"].Text, "Screen") {
		t.Fatal("computed panel is not live")
	}
	e.SetView("source")
	if !strings.Contains(e.controls["inspection-source"].Text, "app/panel.go:42") {
		t.Fatal("source location missing")
	}
	e.SetView("performance")
	if !strings.Contains(e.controls["inspection-performance"].Text, "Retained without drawing  5") {
		t.Fatal("host counters missing")
	}
	e.SetView("hierarchy")
	if e.hierarchy == nil {
		t.Fatal("real hierarchy tree not mounted")
	}
	if e.hierarchy.State().Selected != input.Widget.ID {
		t.Fatal("tree did not follow picked element")
	}
	e.SetPropertiesVisible(true)
	if e.View() != "properties" || e.sections["properties"].Hidden {
		t.Fatal("legacy property API changed")
	}
	if err := app.RemoveTree(input.Widget.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Inspection(); err == nil {
		t.Fatal("stale inspected element accepted")
	}
}
func TestInspectorHierarchySearchPreservesExpansion(t *testing.T) {
	e, _, card, input := attachedFixture(t)
	e.SetView("hierarchy")
	if err := e.hierarchy.SetExpanded(card.Widget.ID, true); err != nil {
		t.Fatal(err)
	}
	e.FilterHierarchy("no match")
	e.FilterHierarchy("")
	state := e.hierarchy.State()
	found := false
	for _, id := range state.Expanded {
		found = found || id == card.Widget.ID
	}
	if !found {
		t.Fatal("clearing search collapsed a previously open branch")
	}
	if err := e.hierarchy.Select(input.Widget.ID); err != nil {
		t.Fatal("search lost live child")
	}
}
