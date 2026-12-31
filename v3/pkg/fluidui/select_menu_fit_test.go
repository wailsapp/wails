package fluidui

import (
	"strings"
	"testing"
)

// TestSelectMenuFitsItsLabels: a select whose labels fit keeps the
// field's width; a longer label grows the menu to fit it, moved left at the
// viewport's edge, up to selectMenuMaxWidth; PopupBounds and a UI without a
// measurer keep the field's width.
func TestSelectMenuFitsItsLabels(t *testing.T) {
	ui, r, _ := drawerTestUI(t)
	short := []SelectOption{{Value: "every", Label: "Every row"}, {Value: "score", Label: "Rows where Score is …"}}
	w := &Widget{ID: "filter", Kind: SelectKind, Bounds: Rect{560, 20, 220, 32}, Options: short}
	addWidget(t, ui, w)
	if got := ui.selectBounds(w); got.W != 222 {
		t.Fatalf("labels that fit changed the menu's width: %+v", got)
	}
	long := "Rows where Enrolment ▸ Started on is …"
	w.Options = append(short, SelectOption{Value: "enrolment.started_on", Label: long})
	label, _ := r.MeasureWidget(&Widget{Kind: TextKind, Text: long, Size: ui.menuFontSize(w)})
	got := ui.selectBounds(w)
	if got.W < label+selectRowChrome || got.W > selectMenuMaxWidth {
		t.Fatalf("a long label's menu is %v wide; the label needs %v", got.W, label+selectRowChrome)
	}
	if got.X+got.W > ui.Viewport.X+ui.Viewport.W-8 {
		t.Fatalf("the grown menu runs off the viewport: %+v in %+v", got, ui.Viewport)
	}
	w.Options = append(short, SelectOption{Value: "huge", Label: strings.Repeat("A very long label ", 12)})
	if got := ui.selectBounds(w); got.W != selectMenuMaxWidth {
		t.Fatalf("a huge label grew the menu past its most: %+v", got)
	}
	w.PopupBounds = Rect{10, 70, 150, 90}
	if got := ui.selectBounds(w); got != w.PopupBounds {
		t.Fatalf("explicit popup bounds changed: %+v", got)
	}
	w.PopupBounds = Rect{}
	ui.MeasureWidget = nil
	if got := ui.selectBounds(w); got.W != 222 {
		t.Fatalf("without a measurer the menu grew: %+v", got)
	}
}

// TestSelectRowLabelsEllipsize: a label longer than its row is cut
// short with an ellipsis, not mid-word at the panel's edge; one that fits
// is kept whole.
func TestSelectRowLabelsEllipsize(t *testing.T) {
	_, r, _ := drawerTestUI(t)
	style := menuLabelStyle
	if got := r.fitSelectLabel("Every row", style, 200); got != "Every row" {
		t.Fatalf("a label that fits was changed: %q", got)
	}
	long := "Rows where Enrolment ▸ Started on is …"
	got := r.fitSelectLabel(long, style, 120)
	if got == long || !strings.HasSuffix(got, "…") || !strings.HasPrefix(long, strings.TrimSuffix(got, "…")) {
		t.Fatalf("a long label read %q", got)
	}
	if width, _ := r.Measure(got, style.fontSize, style.weight); width > 120 {
		t.Fatalf("the cut label is %v wide, past its 120", width)
	}
}
