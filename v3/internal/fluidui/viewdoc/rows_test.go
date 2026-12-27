package viewdoc

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestRowTextIsAPlainSplit(t *testing.T) {
	field := func(name string) (string, bool) {
		value, ok := map[string]string{"title": "Note", "n": "3"}[name]
		return value, ok
	}
	for text, want := range map[string]string{
		"{row.title}":                "Note",
		"Open {row.title} ({row.n})": "Open Note (3)",
		"{row.nope} stays":           "{row.nope} stays",
		"{row.title":                 "{row.title",
		"{other}":                    "{other}",
		"":                           "",
	} {
		if got := RowText(text, field); got != want {
			t.Errorf("%q gives %q, want %q", text, got, want)
		}
	}
}

func TestRowFieldReadsAStruct(t *testing.T) {
	type note struct {
		ID    string
		Words float64
		Tags  []string
		quiet string
	}
	row := note{ID: "a", Words: 2.5, Tags: []string{"x", "y"}, quiet: "no"}
	for name, want := range map[string]string{"id": "a", "words": "2.5", "tags": "x, y"} {
		if got, ok := RowField(row, name); !ok || got != want {
			t.Errorf("%s: %q", name, got)
		}
	}
	if _, ok := RowField(row, "quiet"); ok {
		t.Error("an unexported field was read")
	}
	if got, ok := RowField(&row, "id"); !ok || got != "a" {
		t.Errorf("through a pointer: %q", got)
	}
	if _, ok := RowField("text", "id"); ok {
		t.Error("a string has no fields")
	}
}

func TestFieldNamesMatchHowViewsSpellThem(t *testing.T) {
	for name, want := range map[string]string{"Title": "title", "ID": "id", "URLPath": "urlPath", "A": "a", "CreatedAt": "createdAt"} {
		if got := FieldName(name); got != want {
			t.Errorf("%s is %s", name, got)
		}
	}
}

func TestRowNamesListWhatATemplateAsks(t *testing.T) {
	template := &Node{ID: "row", Type: "row", Children: []*Node{{ID: "a", Type: "text", Props: map[string]any{"text": "{row.title} {row.words}"}}, {ID: "b", Type: "select", Props: map[string]any{"options": []any{"{row.kind}"}}}}}
	names := RowNames(template)
	slices.Sort(names)
	if !reflect.DeepEqual(names, []string{"kind", "title", "words"}) {
		t.Fatalf("%v", names)
	}
}

func TestTheCanvasShowsSampleRows(t *testing.T) {
	list := &Node{ID: "notes", Type: "list", Children: []*Node{{ID: "row", Type: "text", Props: map[string]any{"text": "{row.title}"}}}}
	theme := fluidui.NeutralLight()
	window := &Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{list}}}
	widgets, issues, err := BuildWidgetsWithOptions(window, "", RenderOptions{Design: true, Theme: &theme, UI: fluidui.NewUI()})
	if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
	var shown []string
	for _, w := range widgets {
		if strings.HasPrefix(w.ID, WidgetID("row")) && w.Parent == WidgetID("notes") {
			shown = append(shown, w.Text)
		}
	}
	if !reflect.DeepEqual(shown, []string{"Title 1", "Title 2", "Title 3"}) {
		t.Fatalf("shows %v", shown)
	}
}

func TestSampleRowsCanSayWhatARealRowWould(t *testing.T) {
	list := &Node{ID: "notes", Type: "list", Props: map[string]any{"sampleRows": []any{map[string]any{"title": "Groceries"}, map[string]any{"title": "Ideas"}, "not a row", map[string]any{"title": "Trip"}}},
		Children: []*Node{{ID: "row", Type: "text", Props: map[string]any{"text": "{row.title}"}}}}
	theme := fluidui.NeutralLight()
	window := &Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{list}}}
	widgets, issues, err := BuildWidgetsWithOptions(window, "", RenderOptions{Design: true, Theme: &theme, UI: fluidui.NewUI()})
	if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
	var shown []string
	for _, w := range widgets {
		if strings.HasPrefix(w.ID, WidgetID("row")) && w.Parent == WidgetID("notes") {
			shown = append(shown, w.Text)
		}
	}
	if !reflect.DeepEqual(shown, []string{"Groceries", "Ideas", "Title 3", "Trip"}) {
		t.Fatalf("shows %v", shown)
	}
}

func TestAPreviewShowsSampleRowsToo(t *testing.T) {
	list := &Node{ID: "notes", Type: "list", Children: []*Node{{ID: "row", Type: "text", Props: map[string]any{"text": "{row.title}"}}}}
	theme := fluidui.NeutralLight()
	window := &Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{list}}}
	widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{SampleRows: true, Theme: &theme, UI: fluidui.NewUI()})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(widgets, func(w *fluidui.Widget) bool { return w.Text == "Title 2" }) {
		t.Fatal("a preview with no application shows no rows")
	}
}

func TestARunningListLeavesItsRowsToTheView(t *testing.T) {
	list := &Node{ID: "notes", Type: "list", Children: []*Node{{ID: "row", Type: "text", Props: map[string]any{"text": "{row.title}"}}}}
	theme := fluidui.NeutralLight()
	window := &Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{list}}}
	widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{Theme: &theme, UI: fluidui.NewUI()})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range widgets {
		if w.ID == WidgetID("row") {
			t.Fatal("the template was compiled into the page")
		}
	}
}

func TestListsAcceptARowInTheEditor(t *testing.T) {
	if !CanContain("list", "row") || !CanContain("list", "text") {
		t.Fatal("a list cannot hold its row")
	}
	if !KindFits(KindRows, "[]Note") || KindFits(KindRows, "[]string") || KindFits(KindRows, "Note") {
		t.Error("rows take a slice of a struct")
	}
	if !KindFits(KindRow, "Note") || KindFits(KindRow, "string") || KindFits(KindRow, "[]Note") {
		t.Error("a row is a struct")
	}
	if !KindFits(KindString, "string") || KindFits(KindString, "bool") {
		t.Error("plain kinds match exactly")
	}
}

func TestTwinRow(t *testing.T) {
	if got := TwinRow([]string{"a", "b", "a"}); got != "a" {
		t.Fatalf("got %q", got)
	}
	if got := TwinRow([]string{"a", "b"}); got != "" {
		t.Fatalf("got %q", got)
	}
}

// TestARowsYesOrNoFieldTicksABox: a struct's bool field reads Yes or No, and a row
// template's box or button bound to it follows it rather than losing the property.
func TestARowsYesOrNoFieldTicksABox(t *testing.T) {
	type task struct {
		Title  string
		Done   bool
		Locked bool
	}
	template := &Node{ID: "row", Type: "row", Children: []*Node{
		{ID: "done", Type: "checkbox", Props: map[string]any{"label": "{row.title}", "checked": "{row.done}"}},
		{ID: "open", Type: "button", Props: map[string]any{"label": "Open", "disabled": "{row.locked}"}},
	}}
	theme := fluidui.NeutralLight()
	for _, row := range []task{{Title: "Milk", Done: true, Locked: true}, {Title: "Eggs"}} {
		compiled, issues, err := CompileRow(template, func(name string) (string, bool) { return RowField(row, name) },
			RenderOptions{Theme: &theme, UI: fluidui.NewUI()})
		if err != nil {
			t.Fatal(err)
		}
		if len(issues) > 0 {
			t.Errorf("%s: %v", row.Title, issues)
		}
		if box := compiled.Control("done").Widget; box.Checked != row.Done {
			t.Errorf("%s: the box is ticked %v, the row is done %v", row.Title, box.Checked, row.Done)
		}
		if button := compiled.Control("open").Widget; button.Disabled != row.Locked {
			t.Errorf("%s: the button is disabled %v, the row is locked %v", row.Title, button.Disabled, row.Locked)
		}
	}
}
