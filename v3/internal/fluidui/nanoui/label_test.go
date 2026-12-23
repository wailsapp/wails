package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNewLabelMatchesNanoUIReference(t *testing.T) {
	e := NewLabel("label", "Supporting description")
	w := e.Widget
	if w == nil || w.Kind != fluidui.TextKind {
		t.Fatalf("label kind = %#v, want text", w)
	}
	if w.Text != "Supporting description" {
		t.Fatalf("text = %q", w.Text)
	}
	if w.Size != LabelSize || w.Weight != LabelWeight {
		t.Fatalf("metrics = %g/%d, want %g/%d", w.Size, w.Weight, LabelSize, LabelWeight)
	}
	if w.FontFamily != fluidui.SansFont {
		t.Fatalf("font family = %q, want system sans", w.FontFamily)
	}
	if w.PaintControl == nil {
		t.Fatal("label has no theme-aware painter")
	}
	if w.Flex == nil || w.Flex.Height != fluidui.Px(LabelSize*1.4) || !w.Flex.NoShrink {
		t.Fatalf("flex = %#v, want label line height and no shrink", w.Flex)
	}
}

func TestLabelExposesStaticAccessibilityText(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewLabel("label", "Secondary description")); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 80}); err != nil {
		t.Fatal(err)
	}
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID != "label" {
			continue
		}
		if node.Role != fluidui.AccessibilityText || node.Name != "Secondary description" {
			t.Fatalf("node = %#v", node)
		}
		if node.ValueText != "" {
			t.Fatalf("static label exposed an editable value: %q", node.ValueText)
		}
		return
	}
	t.Fatal("label is missing from the accessibility tree")
}

func TestShowcaseAndDemoIncludeLabelStates(t *testing.T) {
	showcase := fluidui.NewUI()
	if err := showcase.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := showcase.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"nanoui-label-subtitle",
		"nanoui-label-field::label",
		"nanoui-label-description::label",
		"nanoui-label-metadata::label",
		"nanoui-label-treatments::note",
		"nanoui-label-context::account::label",
		"nanoui-label-context::help",
	} {
		assertLabelState(t, showcase, id)
	}

	demo := fluidui.NewUI()
	if err := demo.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := demo.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"label-default", "label-metadata", "label-hint", "label-note",
		"label-row-name::label", "label-context-help",
	} {
		assertLabelState(t, demo, id)
	}
}

func assertLabelState(t *testing.T, view *fluidui.UI, id string) {
	t.Helper()
	widget, ok := view.Lookup(id)
	if !ok {
		t.Fatalf("%s is missing", id)
	}
	if widget.Kind != fluidui.TextKind || widget.Size != LabelSize || widget.Weight != LabelWeight || widget.PaintControl == nil {
		t.Fatalf("%s = kind %q size %g weight %d paint=%t", id, widget.Kind, widget.Size, widget.Weight, widget.PaintControl != nil)
	}
	if bounds, ok := view.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
		t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
	}
}
