package viewdoc

import (
	"image/color"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func toneTemplate() *Node {
	return &Node{ID: "row", Type: "row", Children: []*Node{
		{ID: "state", Type: "badge", Props: map[string]any{"text": "{row.status}", "variant": "{row.tone}"},
			Style: map[string]string{"background": "{row.ink}", "width": "{row.width}", "opacity": "{row.faded}"}},
		{ID: "count", Type: "slider", Props: map[string]any{"value": "{row.count}"}},
	}}
}

func TestRowNamesReadStyleToo(t *testing.T) {
	names := RowNames(toneTemplate())
	slices.Sort(names)
	if !reflect.DeepEqual(names, []string{"count", "faded", "ink", "status", "tone", "width"}) {
		t.Fatalf("%v", names)
	}
	fields := RowFieldsOf(toneTemplate().Children[0])
	if !reflect.DeepEqual(fields["variant"], []string{"tone"}) || !reflect.DeepEqual(fields["style.background"], []string{"ink"}) {
		t.Fatalf("%v", fields)
	}
}

func TestARowsValuesAreCheckedAsTheFilesAre(t *testing.T) {
	template := toneTemplate()
	values := map[string]string{"status": "New", "tone": "loud", "ink": "#ff0000", "width": "8 miles", "faded": "", "count": "40"}
	copied := rowCopy(template, "", func(name string) (string, bool) { value, ok := values[name]; return value, ok })
	issues := RowValueIssues(template, copied, func(string) bool { return false })
	badge, slider := copied.Children[0], copied.Children[1]
	if _, kept := badge.Props["variant"]; kept {
		t.Error("an unknown variant was kept")
	}
	if badge.Style["background"] != "#ff0000" || badge.Props["text"] != "New" {
		t.Errorf("good values went: %v %v", badge.Style, badge.Props)
	}
	if _, kept := badge.Style["width"]; kept {
		t.Error("a width that is not a length was kept")
	}
	if _, kept := badge.Style["opacity"]; kept {
		t.Error("an empty value was kept")
	}
	if slider.Props["value"] != 40. {
		t.Errorf("a number from a row is %#v", slider.Props["value"])
	}
	if template.Children[0].Style["background"] != "{row.ink}" {
		t.Fatal("the template was changed")
	}
	if len(issues) != 2 || issues[0].Property != "variant" || issues[1].Property != "width" || !issues[0].Note || issues[0].NodeID != "state" {
		t.Fatalf("issues: %+v", issues)
	}
	if !strings.Contains(issues[0].Message, `invalid value "loud"`) || !strings.Contains(issues[0].Message, "shows its default") {
		t.Fatalf("message: %s", issues[0].Message)
	}
	// Stand-ins say nothing.
	copied = rowCopy(template, "", func(name string) (string, bool) { return name + " 1", true })
	if issues := RowValueIssues(template, copied, func(string) bool { return true }); len(issues) != 0 {
		t.Fatalf("stand-ins said %v", issues)
	}
}

func TestARowTemplatesFieldsAreNotRejected(t *testing.T) {
	badge := toneTemplate().Children[0]
	if issues := ValidateRowNode(badge); len(issues) != 0 {
		t.Fatalf("in a row: %v", issues)
	}
	if issues := ValidateNode(badge); len(issues) == 0 {
		t.Fatal("outside a row, {row.tone} is no variant")
	}
	// What is not a row's field is still checked.
	wrong := &Node{ID: "b", Type: "badge", Props: map[string]any{"variant": "loud", "colour": "{row.x}"}, Style: map[string]string{"width": "8 miles"}}
	if issues := ValidateRowNode(wrong); len(issues) != 3 {
		t.Fatalf("issues: %v", issues)
	}
}

func TestTheCanvasChecksSampleRowsAndNotStandIns(t *testing.T) {
	list := &Node{ID: "orders", Type: "list", Props: map[string]any{"sampleRows": []any{
		map[string]any{"status": "New", "tone": "success", "ink": "#00ff00"},
		map[string]any{"status": "Old", "tone": "loud"},
		map[string]any{"status": "Lost", "tone": "loud"},
	}}, Children: []*Node{toneTemplate()}}
	theme := fluidui.NeutralLight()
	window := &Window{Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{list}}}
	widgets, issues, err := BuildWidgetsWithOptions(window, "", RenderOptions{Design: true, Theme: &theme, UI: fluidui.NewUI()})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Property != "variant" || !strings.Contains(issues[0].Message, `"loud"`) {
		t.Fatalf("issues: %+v", issues)
	}
	var first, second *fluidui.Widget
	for _, w := range widgets {
		switch w.ID {
		case WidgetID("state"):
			first = w
		case WidgetID("state#2"):
			second = w
		}
	}
	if first == nil || second == nil {
		t.Fatal("no sample rows")
	}
	if first.Variant != fluidui.Default || first.Tone != fluidui.ToneSuccess || first.Surface == nil || first.Surface.Fill.Color != (color.NRGBA{G: 255, A: 255}) {
		t.Fatalf("the first sample: %q %q %+v", first.Variant, first.Tone, first.Surface)
	}
	if second.Variant != fluidui.Secondary {
		t.Fatalf("an unknown sample variant shows %q", second.Variant)
	}
}

func TestSampleRowIssues(t *testing.T) {
	list := &Node{ID: "orders", Type: "list", Props: map[string]any{"sampleRows": []any{
		map[string]any{"status": "New", "tone": "success", "ink": "#00ff00", "width": "10px", "faded": "0.5"},
		map[string]any{"status": "Old", "tone": "loud", "ink": "nope"},
	}}, Children: []*Node{toneTemplate()}}
	var said []string
	for _, issue := range SampleRowIssues(list) {
		said = append(said, issue.Property+": "+issue.Message)
	}
	all := strings.Join(said, "\n")
	for _, want := range []string{`sampleRows: no sample row has "count"`, `variant: sample row 2, invalid value "loud"`, `background: sample row 2, "nope"`} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in\n%s", want, all)
		}
	}
	if len(said) != 3 {
		t.Fatalf("said\n%s", all)
	}
	if issues := SampleRowIssues(&Node{ID: "l", Type: "list", Children: []*Node{toneTemplate()}}); len(issues) != 0 {
		t.Fatalf("a list with no sample rows: %v", issues)
	}
}

func TestAppearanceTargets(t *testing.T) {
	names := func(nodeType string) []string {
		var out []string
		for _, target := range BindingTargetsFor(nodeType) {
			out = append(out, target.Name)
		}
		return out
	}
	for _, want := range []string{"variant", "style.background", "style.color", "style.border-color", "style.width", "style.height", "style.opacity", "text"} {
		if !slices.Contains(names("badge"), want) {
			t.Errorf("a badge cannot bind %s: %v", want, names("badge"))
		}
	}
	if slices.Contains(names("text"), "variant") || !slices.Contains(names("text"), "style.color") {
		t.Errorf("text: %v", names("text"))
	}
	if !IsAppearanceTarget("variant", "button") || IsAppearanceTarget("text", "badge") || IsAppearanceTarget("style.margin", "badge") {
		t.Error("IsAppearanceTarget")
	}
	if len(AppearanceTargets("go-element")) != 0 {
		t.Error("a go-element's look is its Go's")
	}
}

func TestAppearanceValue(t *testing.T) {
	badge := &Node{ID: "b", Type: "badge", Props: map[string]any{"text": "x", "variant": "outline"}, Style: map[string]string{"background": "#0000ff"}}
	for _, test := range []struct {
		target, value string
		prop          any
		style         string
		problem       bool
	}{
		{"variant", "", "outline", "#0000ff", false},
		{"variant", "danger", "danger", "#0000ff", false},
		{"variant", "loud", nil, "#0000ff", true},
		{"style.background", "", "outline", "#0000ff", false},
		{"style.background", "#ff0000", "outline", "#ff0000", false},
		{"style.background", "nope", "outline", "", true},
	} {
		next, problem := AppearanceValue(badge, test.target, test.value)
		if next.Props["variant"] != test.prop || next.Style["background"] != test.style || (problem != "") != test.problem {
			t.Errorf("%s=%q: %v %v %q", test.target, test.value, next.Props["variant"], next.Style["background"], problem)
		}
	}
	if badge.Props["variant"] != "outline" || badge.Style["background"] != "#0000ff" {
		t.Fatal("the node was changed")
	}
}
