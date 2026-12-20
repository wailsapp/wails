package nanoui

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type recordedIcon struct {
	bounds fluidui.Rect
	glyph  lucide.Icon
	width  float64
	ink    color.NRGBA
}

type iconRecordingGPU struct {
	recordingGPU
	icons []recordedIcon
}

func (g *iconRecordingGPU) DrawIcon(bounds fluidui.Rect, glyph lucide.Icon, width float64, ink color.NRGBA) {
	g.icons = append(g.icons, recordedIcon{bounds: bounds, glyph: glyph, width: width, ink: ink})
}

func TestIconOptionalLabelAddsSemantics(t *testing.T) {
	icon := NewIcon("icon", lucide.Search, IconProps{Label: "Search"})
	options := icon.Widget.Accessibility
	if options == nil || options.Role != fluidui.AccessibilityText || options.Label == nil || *options.Label != "Search" {
		t.Fatalf("labelled icon accessibility = %#v", options)
	}
	if icon.Widget.Kind == fluidui.ButtonKind {
		t.Fatal("a standalone icon must not become an interactive control")
	}
}

func TestIconDemoIncludesDefaultAndFramedStates(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"icon-demo-search", "icon-demo-bell", "icon-demo-star", "icon-demo-framed"} {
		w, ok := view.Lookup(id)
		if !ok || w.Kind != fluidui.CustomKind || w.Paint == nil {
			t.Fatalf("%s missing or not a painted icon", id)
		}
	}
	if w, ok := view.Lookup("nanoui-demo-icon-title"); !ok || w.Text != "Icon" {
		t.Fatalf("icon demo section title = %#v, present=%t", w, ok)
	}
}
