package gallery

import (
	"reflect"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestRichTextToolbarLeavesRoomForDocument(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d, err := New(dark)
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		d.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) {
			if w.Kind == fluidui.SelectKind || w.Kind == fluidui.InputKind {
				return 240, 32
			}
			return float64(len(w.Text))*7 + 24, 32
		}
		editor := d.richText
		if err := editor.SetSelection(0, 6); err != nil {
			t.Fatal(err)
		}
		for _, width := range []float64{1440, 680, 412, 680} {
			if err := d.UI.Layout(fluidui.Rect{W: width, H: 960}); err != nil {
				t.Fatal(err)
			}
			panel, _ := d.UI.Bounds("rich-text")
			document, _ := d.UI.Bounds("rich-text-editor")
			if document.H < 220 || document.Y+document.H > panel.Y+panel.H-16+.01 {
				t.Fatalf("document loses usable space at width %g, dark=%t: document=%+v panel=%+v", width, dark, document, panel)
			}
			assertRichTextToolbarFits(t, d.UI, width)
			start, end := editor.Selection()
			if d.richText != editor || start != 0 || end != 6 {
				t.Fatalf("responsive layout replaced editor or selection: %d,%d", start, end)
			}
		}
	}
}

func TestRichTextFormattingSurvivesResponsiveLayout(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	editor := d.richText
	if err := editor.SetSelection(0, 6); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 680, H: 960}); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Focus("rich-text-font"); err != nil {
		t.Fatal(err)
	}
	d.UI.KeyDown(fluidui.KeyEnter, false)
	d.UI.KeyDown(fluidui.KeyDown, false)
	d.UI.KeyDown(fluidui.KeyEnter, false)
	formatted := editor.Document()
	if err := d.UI.Layout(fluidui.Rect{W: 412, H: 960}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(formatted, editor.Document()) {
		t.Fatal("responsive layout changed document formatting")
	}
	start, end := editor.Selection()
	if start != 0 || end != 6 || editor.Document().Blocks[0].Spans[0].Attributes.Family != fluidui.MonospaceFont {
		t.Fatal("compact font control did not format the retained selection")
	}
}

func assertRichTextToolbarFits(t *testing.T, view *fluidui.UI, width float64) {
	t.Helper()
	for _, group := range []string{"rich-text-styles", "rich-text-toolbar", "rich-text-links"} {
		bounds, _ := view.Bounds(group)
		inspection, err := view.InspectElement(group)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range inspection.Children {
			child, _ := view.Bounds(id)
			if child.W <= 0 || child.H <= 0 || child.X < bounds.X-.01 || child.Y < bounds.Y-.01 || child.X+child.W > bounds.X+bounds.W+.01 || child.Y+child.H > bounds.Y+bounds.H+.01 {
				t.Fatalf("toolbar control %s overflows at width %g: child=%+v group=%+v", id, width, child, bounds)
			}
		}
	}
}
