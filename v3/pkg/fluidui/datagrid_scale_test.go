package fluidui

import (
	"testing"
)

func TestDataGridScaleAlignsRowsHeaderEditorAndLocale(t *testing.T) {
	app, g := newEditGrid(t, 100, 25, nil)
	if err := g.EditCell("r2", "name"); err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1.5, 2, 1} {
		_ = app.SetTextScale(scale)
		_ = app.Layout(Rect{W: 500, H: 400})
		g.step(app, g.root)
		row := g.list.RowBounds(2)
		editor, _ := app.Lookup(g.editing.widgetID)
		if row.H != 20*scale || editor.Bounds.H != row.H || editor.Bounds.Y != 40*scale || g.header.Bounds.H != 24*scale {
			t.Fatalf("scale%g geometry differs row%v editor%v header%v", scale, row, editor.Bounds, g.header.Bounds)
		}
	}
	fr, _ := NewLocale("fr-FR")
	app.SetLocale(fr)
	if g.prev.Text != "Page précédente" || g.sizeButton.Text != "25 / page" || g.summary.Text != "1–25 sur 100" {
		t.Fatalf("generated labels not localized: %s %s %s", g.prev.Text, g.sizeButton.Text, g.summary.Text)
	}
}
