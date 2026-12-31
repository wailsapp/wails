package fluidui

import (
	"strings"
	"testing"
)

// A table's value wider than its cell ends in "…": nothing is cut off
// mid-character with nothing to say so.
func TestATableNeverCutsAValueSilently(t *testing.T) {
	r, gpu := componentRenderer(t, NeutralLight())
	view := NewUI()
	view.SetRendererMeasurer(r)
	if _, err := view.AddTable(TableOptions{ID: "people", Flex: &FlexStyle{Width: Px(140), Height: Px(200)}, Columns: []TableColumn{{Label: "Email", Width: 80}, {Label: "Age", Width: 60, Right: true}},
		Rows: [][]string{{"katherine.johnson@example.com", "41"}}}); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 140, H: 300}); err != nil {
		t.Fatal(err)
	}
	gpu.labels = nil
	view.Draw(r)
	for _, label := range gpu.labels {
		if strings.HasPrefix(label.text, "kath") {
			if !strings.HasSuffix(label.text, "…") {
				t.Fatalf("painted %q in %+v, cut off", label.text, label.bounds)
			}
			if width, _ := r.Measure(label.text, 14, 400); width > 80-16+1e-6 {
				t.Fatalf("painted %q, %vpx in a 64px cell", label.text, width)
			}
			return
		}
	}
	t.Fatalf("the email was not painted: %v", drawn(gpu))
}
