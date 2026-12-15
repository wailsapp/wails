package viewdoc

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// formDriver is a compiled window with nothing behind it but its own forms.
type formDriver struct {
	t     *testing.T
	view  *fluidui.UI
	input uitest.App
}

func newFormDriver(t *testing.T, children ...*Node) formDriver {
	t.Helper()
	view := fluidui.NewUI()
	view.MeasureWidget = measureFixed
	theme := fluidui.NeutralLight()
	root := &Node{ID: "page", Type: "page", Children: children}
	widgets, issues, err := BuildWidgetsWithOptions(&Window{Width: 600, Height: 500, Root: root}, "", RenderOptions{Theme: &theme, UI: view})
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range issues {
		t.Fatalf("issue: %+v", issue)
	}
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	return formDriver{t, view, uitest.App{Driver: uitest.Headless{UI: view, Settle: func() error { return view.Layout(fluidui.Rect{W: 600, H: 500}) }}}}
}

func measureFixed(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*8 + 20, 24 }

func (d formDriver) enter(id, text string) {
	d.t.Helper()
	if err := d.input.Type(context.Background(), WidgetID(id)+"::control", text); err != nil {
		d.t.Fatal(err)
	}
}

func (d formDriver) press(id string) {
	d.t.Helper()
	if err := d.input.Press(context.Background(), id); err != nil {
		d.t.Fatal(err)
	}
}

func (d formDriver) key(key string) {
	d.t.Helper()
	if err := d.input.Driver.Input(context.Background(), automation.InputEvent{Type: "key", Key: key}); err != nil {
		d.t.Fatal(err)
	}
}

func (d formDriver) message(id string) string {
	d.t.Helper()
	label, ok := d.view.Lookup(WidgetID(id) + "::error")
	if !ok {
		d.t.Fatalf("%s has no error", id)
	}
	if label.Hidden {
		return ""
	}
	return label.Text
}

func field(id, typeName string, props map[string]any) *Node {
	return &Node{ID: id, Type: typeName, Props: props}
}

func button(id, label string, props map[string]any) *Node {
	merged := map[string]any{"label": label}
	for key, value := range props {
		merged[key] = value
	}
	return &Node{ID: id, Type: "button", Props: merged}
}

func TestEveryFieldRuleRefusesAValue(t *testing.T) {
	for _, test := range []struct {
		key       string
		props     map[string]any
		bad, good string
		message   string
	}{
		{"input.required", map[string]any{"required": true}, "   ", "x", "This field is required."},
		{"input.requiredMessage", map[string]any{"required": true, "requiredMessage": "Name it."}, " ", "x", "Name it."},
		{"input.pattern", map[string]any{"pattern": "[a-z]+"}, "abc1", "abc", "expected format"},
		{"input.minlength", map[string]any{"minlength": 3.}, "ab", "abc", "at least 3"},
		{"input.maxlength", map[string]any{"maxlength": 2.}, "abc", "ab", "at most 2"},
		{"input.min", map[string]any{"min": "5"}, "4", "5", "5 or more"},
		{"input.max", map[string]any{"max": "5"}, "6", "5", "5 or less"},
		{"input.step", map[string]any{"step": "0.5"}, "1.2", "1.5", "steps of 0.5"},
		{"input.step from min", map[string]any{"step": "2", "min": "1"}, "2", "3", "from 1"},
		{"input.inputType email", map[string]any{"inputType": "email"}, "a@b@c", "a@b.c", "email"},
		{"input.inputType url", map[string]any{"inputType": "url"}, "example.com", "https://example.com", "full address"},
		{"input.inputType number", map[string]any{"inputType": "number"}, "0x10", "16", "number"},
		{"textarea.required", map[string]any{"required": true}, "\n", "x", "required"},
		{"textarea.requiredMessage", map[string]any{"required": true, "requiredMessage": "Say something."}, " ", "x", "Say something."},
		{"textarea.minlength", map[string]any{"minlength": 2.}, "a", "ab", "at least 2"},
		{"textarea.maxlength", map[string]any{"maxlength": 1.}, "ab", "a", "at most 1"},
	} {
		t.Run(test.key, func(t *testing.T) {
			typeName, _, _ := strings.Cut(test.key, ".")
			d := newFormDriver(t, field("f", typeName, test.props), button("other", "Other", nil))
			d.enter("f", test.bad)
			d.press(WidgetID("other"))
			if got := d.message("f"); !strings.Contains(got, test.message) {
				t.Fatalf("%q shows %q, want %q", test.bad, got, test.message)
			}
			control, _ := d.view.Lookup(WidgetID("f") + "::control")
			if !control.Invalid {
				t.Fatal("not marked invalid")
			}
			control.Text = ""
			d.enter("f", test.good)
			if got := d.message("f"); got != "" {
				t.Fatalf("%q still shows %q", test.good, got)
			}
			if control.Invalid {
				t.Fatal("still marked invalid")
			}
		})
	}
}

func TestDateRulesRefuseAValue(t *testing.T) {
	for key, test := range map[string]struct {
		props   map[string]any
		pick    string
		message string
	}{
		"date.required":        {map[string]any{"required": true}, "", "required"},
		"date.requiredMessage": {map[string]any{"required": true, "requiredMessage": "When?"}, "", "When?"},
	} {
		t.Run(key, func(t *testing.T) {
			d := newFormDriver(t, &Node{ID: "form", Type: "form", Children: []*Node{field("f", "date", test.props), button("go", "Go", nil)}})
			d.press(WidgetID("go"))
			if got := d.message("f"); !strings.Contains(got, test.message) {
				t.Fatalf("shows %q, want %q", got, test.message)
			}
		})
	}
	// A value the calendar would refuse can still arrive from the file.
	rules := (&widgetCompiler{}).fieldRules(&Node{Type: "date"}, Props{"min": "2026-02-01", "max": "2026-03-01"})
	for value, want := range map[string]string{"2026-01-31": "or later", "2026-03-02": "or earlier", "2026-02-15": ""} {
		if got := rules.Problem(value); want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("%s: %q, want %q", value, got, want)
		}
	}
}

func TestDateLimitsReachTheCalendar(t *testing.T) {
	d := newFormDriver(t, field("f", "date", map[string]any{"min": "2026-02-01", "max": "2026-03-01"}))
	control, _ := d.view.Lookup(WidgetID("f") + "::control")
	calendar := control.DatePicker.Calendar
	if calendar.MinDate.IsZero() || calendar.MaxDate.IsZero() {
		t.Fatalf("limits did not reach the calendar: %+v", calendar)
	}
}

func TestBadRulesAreReported(t *testing.T) {
	for key, value := range map[string]string{"pattern": "(", "min": "low", "max": "0x10", "step": "0"} {
		window := &Window{Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{field("f", "input", map[string]any{key: value})}}}
		_, issues, err := BuildWidgets(window, "", false)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(issues, func(issue Issue) bool { return issue.Property == key && !issue.Note }) {
			t.Errorf("%s %q reported nothing: %v", key, value, issues)
		}
	}
}

func TestPlainFieldsKeepTheirShape(t *testing.T) {
	d := newFormDriver(t, field("plain", "input", nil), field("rule", "input", map[string]any{"required": true}))
	if control, ok := d.view.Lookup(WidgetID("plain")); !ok || control.Kind != fluidui.InputKind {
		t.Fatal("an input with no rules gained a wrapper")
	}
	if _, ok := d.view.Lookup(WidgetID("plain") + "::error"); ok {
		t.Fatal("an input with no rules gained an error")
	}
}

func TestRequiredIsStatedInTheLabel(t *testing.T) {
	d := newFormDriver(t, field("f", "input", map[string]any{"label": "Title", "required": true}))
	caption, _ := d.view.Lookup(WidgetID("f") + "::label")
	if caption.Text != "Title *" {
		t.Fatalf("caption %q", caption.Text)
	}
}

func TestAnInvalidFieldIsDescribedToAccessibility(t *testing.T) {
	d := newFormDriver(t, field("f", "input", map[string]any{"required": true, "requiredMessage": "Name it."}), button("other", "Other", nil))
	d.press(WidgetID("f") + "::control")
	d.press(WidgetID("other"))
	var found bool
	for _, node := range d.view.AccessibilityTree() {
		if node.WidgetID == WidgetID("f")+"::control" {
			found = true
			if !node.Invalid || node.Description != "Name it." {
				t.Fatalf("%+v", node)
			}
		}
	}
	if !found {
		t.Fatal("no accessibility node")
	}
}

func TestSubmitButtonRule(t *testing.T) {
	required := func() *Node { return field("f", "input", map[string]any{"required": true}) }
	form := func(children ...*Node) *Node { return &Node{ID: "form", Type: "form", Children: children} }
	outline := map[string]any{"variant": "outline"}
	for _, test := range []struct {
		name    string
		buttons []*Node
		sends   []string
		silent  []string
	}{
		{"last primary", []*Node{button("a", "A", nil), button("b", "B", nil), button("c", "C", outline)}, []string{"b"}, []string{"a", "c"}},
		{"explicit wins", []*Node{button("a", "A", map[string]any{"buttonType": "submit", "variant": "ghost"}), button("b", "B", nil)}, []string{"a"}, []string{"b"}},
		{"several explicit", []*Node{button("a", "A", map[string]any{"buttonType": "submit"}), button("b", "B", map[string]any{"buttonType": "submit"})}, []string{"a", "b"}, nil},
		{"none primary", []*Node{button("c", "C", outline)}, nil, []string{"c"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, id := range test.sends {
				d := newFormDriver(t, form(append([]*Node{required()}, test.buttons...)...))
				d.press(WidgetID(id))
				if d.message("f") == "" {
					t.Errorf("%s did not submit", id)
				}
			}
			for _, id := range test.silent {
				d := newFormDriver(t, form(append([]*Node{required()}, test.buttons...)...))
				d.press(WidgetID(id))
				if d.message("f") != "" {
					t.Errorf("%s submitted", id)
				}
			}
		})
	}
}

func TestEnterInASearchSubmits(t *testing.T) {
	d := newFormDriver(t, &Node{ID: "form", Type: "form", Children: []*Node{
		field("f", "input", map[string]any{"required": true}), field("find", "search", nil),
	}})
	d.press(WidgetID("find"))
	d.key("enter")
	if d.message("f") == "" {
		t.Fatal("Enter in a search did not submit its form")
	}
	if d.view.Focused() != WidgetID("f")+"::control" {
		t.Fatalf("focus on %q", d.view.Focused())
	}
}

func TestASubmitButtonOutsideAFormIsNoted(t *testing.T) {
	window := &Window{Width: 400, Height: 300, Root: &Node{ID: "page", Type: "page", Children: []*Node{button("b", "B", map[string]any{"buttonType": "submit"})}}}
	_, issues, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(issues, func(issue Issue) bool { return issue.Note && issue.Property == "buttonType" }) {
		t.Fatalf("no note: %v", issues)
	}
}

func TestSkippedFieldsPass(t *testing.T) {
	for name, props := range map[string]map[string]any{"disabled": {"disabled": true}, "readonly": {"readonly": true}} {
		t.Run(name, func(t *testing.T) {
			props["required"] = true
			d := newFormDriver(t, &Node{ID: "form", Type: "form", Children: []*Node{field("f", "input", props), button("go", "Go", nil)}})
			d.press(WidgetID("go"))
			if got := d.message("f"); got != "" {
				t.Fatalf("shows %q", got)
			}
		})
	}
	t.Run("hidden", func(t *testing.T) {
		hidden := field("f", "input", map[string]any{"required": true})
		hidden.Hidden = true
		d := newFormDriver(t, &Node{ID: "form", Type: "form", Children: []*Node{hidden, button("go", "Go", nil)}})
		d.press(WidgetID("go"))
		if got := d.message("f"); got != "" {
			t.Fatalf("shows %q", got)
		}
	})
}

func TestResetClearsTheForm(t *testing.T) {
	d := newFormDriver(t, &Node{ID: "form", Type: "form", Props: map[string]any{"reset": true}, Children: []*Node{
		field("title", "input", map[string]any{"required": true}), field("body", "textarea", map[string]any{"value": "words"}),
		button("go", "Go", nil),
	}})
	d.enter("title", "Hello")
	d.key("enter")
	title, _ := d.view.Lookup(WidgetID("title") + "::control")
	if title.Text != "" {
		t.Fatalf("title %q", title.Text)
	}
	if body, _ := d.view.Lookup(WidgetID("body")); body.Text != "" {
		t.Fatalf("body %q", body.Text)
	}
	// Enter left focus in the emptied field. Leaving it is not an attempt.
	d.key("tab")
	if got := d.message("title"); got != "" {
		t.Fatalf("leaving the emptied field showed %q", got)
	}
}

func TestAFormWithoutResetKeepsItsText(t *testing.T) {
	d := newFormDriver(t, &Node{ID: "form", Type: "form", Children: []*Node{field("title", "input", map[string]any{"required": true})}})
	d.enter("title", "Hello")
	d.key("enter")
	if title, _ := d.view.Lookup(WidgetID("title") + "::control"); title.Text != "Hello" {
		t.Fatalf("title %q", title.Text)
	}
}

func TestEventsAndBindingsAreOffered(t *testing.T) {
	if events := EventTargetsFor("form"); len(events) != 1 || events[0].Name != "submit" {
		t.Fatalf("form events %v", events)
	}
	for _, typeName := range validatedTypes {
		if target, ok := builtInTarget("error", typeName); !ok || target.Kind != KindString || target.TwoWay {
			t.Errorf("%s error target %+v", typeName, target)
		}
	}
}
