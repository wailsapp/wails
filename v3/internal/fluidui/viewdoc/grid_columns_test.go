package viewdoc

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestParseColumnWidths(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  []float64
	}{
		{"2:3", []float64{2, 3}}, {"2 3", []float64{2, 3}}, {"2, 3", []float64{2, 3}}, {"2fr 3fr", []float64{2, 3}},
		{"1:2:1", []float64{1, 2, 1}}, {[]any{2., 3.}, []float64{2, 3}}, {"1.5:1", []float64{1.5, 1}},
		{"", nil}, {nil, nil}, {[]any{}, nil},
	} {
		got, err := ParseColumnWidths(tc.value)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%#v = %v, %v; want %v", tc.value, got, err, tc.want)
		}
	}
	for _, bad := range []any{"two:three", "2:0", "-1:2", "1:2:3:4:5:6:7:8:9:10:11:12:13", []any{"x"}} {
		if _, err := ParseColumnWidths(bad); err == nil {
			t.Errorf("%#v read; want an error", bad)
		}
	}
	if got := FormatColumnWidths([]float64{2, 3.5}); got != "2:3.5" {
		t.Errorf("FormatColumnWidths = %q", got)
	}
}

func gridOf(props map[string]any, cells int) *Node {
	grid := &Node{ID: "grid", Type: "grid", Props: props}
	for i := range cells {
		grid.Children = append(grid.Children, &Node{ID: "cell" + string(rune('a'+i)), Type: "text", Props: map[string]any{"text": "Cell"}})
	}
	return grid
}

// Column widths share a grid's row the way fr units do, and the grid has as many
// columns as there are widths, on the canvas and in the application.
func TestGridColumnWidthsWeighTheColumns(t *testing.T) {
	inBothPlaces(t, func(t *testing.T, design bool) {
		view, issues := layOutView(t, 524, 400, design, gridOf(map[string]any{"columns": 4., "columnWidths": "2:3", "gap": "24px"}, 3))
		if len(issues) > 0 {
			t.Fatalf("issues %+v", issues)
		}
		a, b, c := bounds(t, view, "cella"), bounds(t, view, "cellb"), bounds(t, view, "cellc")
		// 524 less the 24px gap is 500, shared 2:3.
		if math.Abs(a.W-200) > .5 || math.Abs(b.W-300) > .5 || b.X != a.X+a.W+24 {
			t.Fatalf("first row %+v, %+v; want 200 and 300 wide, 2:3", a, b)
		}
		// The third child starts the next row, in the first column's width.
		if c.Y <= a.Y || c.X != a.X || math.Abs(c.W-200) > .5 {
			t.Fatalf("third cell %+v; want it below the first, as wide", c)
		}
		// A list of numbers reads the same.
		view, _ = layOutView(t, 400, 400, design, gridOf(map[string]any{"columnWidths": []any{1., 2., 1.}, "gap": "0px"}, 3))
		if a, b := bounds(t, view, "cella"), bounds(t, view, "cellb"); a.W != 100 || b.W != 200 {
			t.Fatalf("1:2:1 gave %+v, %+v; want 100 and 200", a, b)
		}
	})
}

// Widths that do not read leave the columns equal, and say why.
func TestGridColumnWidthsThatDoNotReadGiveEqualColumnsAndAnIssue(t *testing.T) {
	view, issues := layOutView(t, 400, 400, false, gridOf(map[string]any{"columns": 2., "columnWidths": "wide:narrow", "gap": "0px"}, 2))
	if a, b := bounds(t, view, "cella"), bounds(t, view, "cellb"); a.W != 200 || b.W != 200 {
		t.Fatalf("cells %+v, %+v; want equal columns", a, b)
	}
	if len(issues) != 1 || issues[0].Property != GridColumnWidths || !strings.Contains(issues[0].Message, "equal columns") {
		t.Fatalf("issues %+v; want one on columnWidths", issues)
	}
}

// A view file may hold widths as text or a list, and validation refuses others.
func TestGridColumnWidthsAreValidated(t *testing.T) {
	spec, _ := Component("grid")
	if !slices.ContainsFunc(RuntimeProps(spec), func(field PropertySpec) bool { return field.Key == GridColumnWidths }) {
		t.Fatal("grid does not offer columnWidths")
	}
	field := spec.Props[slices.IndexFunc(spec.Props, func(field PropertySpec) bool { return field.Key == GridColumnWidths })]
	for _, good := range []any{"2:3", []any{2., 3.}, ""} {
		if message := valueProblem("grid", field, good); message != "" {
			t.Errorf("%#v: %s", good, message)
		}
	}
	if message := valueProblem("grid", field, "2:zero"); !strings.Contains(message, "positive number") {
		t.Errorf("2:zero: %q; want the reason", message)
	}
}
