package fluidui

import (
	"regexp"
	"strings"
	"testing"
)

func TestAFormBuiltInGoValidatesAndSubmits(t *testing.T) {
	view := NewUI()
	view.Viewport = Rect{W: 480, H: 400}
	view.MeasureWidget = func(w *Widget) (float64, float64) { return float64(len(w.Text))*8 + 20, 24 }
	forms := NewForms(view)
	var submitted []string
	forms.Submit = func(id string, done func(ok bool) (reset bool)) {
		submitted = append(submitted, id)
		done(true)
	}
	form := forms.Form("note", true)
	title := idInput("title")
	body := idTextarea("body")
	save := idButton("save", "Save")
	clicks := 0
	save = save.OnClick(func() { clicks++ })
	forms.Field(form, title.Widget, "title-field::error", FieldRules{Required: true, MinLength: 3})
	forms.Field(form, body.Widget, "", FieldRules{})
	form.Button(save.Widget)
	if err := view.AddTree(idFlexColumn("page", idField("title-field", title).Label("Title"), body, save)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, view, 480, 400)

	clickElement(t, view, "save")
	if clicks != 1 {
		t.Fatal("the button's own handler did not run")
	}
	if len(submitted) != 0 {
		t.Fatal("an invalid form submitted")
	}
	message, _ := view.Lookup("title-field::error")
	input, _ := view.Lookup("title")
	if message.Hidden || message.Text != "This field is required." || !input.Invalid || view.Focused() != "title" {
		t.Fatalf("%q hidden %v invalid %v focus %q", message.Text, message.Hidden, input.Invalid, view.Focused())
	}
	view.TextInput("Ab")
	if !strings.Contains(message.Text, "at least 3") {
		t.Fatalf("message %q", message.Text)
	}
	view.TextInput("c")
	if !message.Hidden || input.Invalid {
		t.Fatalf("fixing it left %q", message.Text)
	}
	clickElement(t, view, "title")
	if err := view.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if len(submitted) != 1 || submitted[0] != "note" {
		t.Fatalf("submitted %v", submitted)
	}
	if input.Text != "" {
		t.Fatalf("reset left %q", input.Text)
	}
	clickElement(t, view, "body")
	view.TextInput("words")
	if err := view.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if len(submitted) != 1 {
		t.Fatal("Enter in a textarea submitted")
	}
}

func TestSubmittingHoldsTheButtons(t *testing.T) {
	view := NewUI()
	view.MeasureWidget = func(w *Widget) (float64, float64) { return float64(len(w.Text))*8 + 20, 24 }
	forms := NewForms(view)
	var finish func(ok bool) (reset bool)
	calls := 0
	forms.Submit = func(_ string, done func(ok bool) (reset bool)) {
		calls++
		finish = done
	}
	form := forms.Form("note", false)
	title := idInput("title")
	save := idButton("save", "Save")
	forms.Field(form, title.Widget, "", FieldRules{})
	form.Button(save.Widget)
	if err := view.AddTree(idFlexColumn("page", title, save)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, view, 480, 400)
	clickElement(t, view, "save")
	if view.Enabled("save") {
		t.Fatal("the button is enabled while submitting")
	}
	clickElement(t, view, "title")
	_ = view.KeyDownWithModifiers(KeyEnter, Modifiers{})
	if calls != 1 {
		t.Fatalf("submitted %d times", calls)
	}
	finish(true)
	if !view.Enabled("save") {
		t.Fatal("the button stayed disabled")
	}
}

func TestFieldRulesProblem(t *testing.T) {
	number := func(value float64) *float64 { return &value }
	for _, test := range []struct {
		rules     FieldRules
		bad, good string
		message   string
	}{
		{FieldRules{Required: true}, " \n", "x", "This field is required."},
		{FieldRules{Required: true, RequiredMessage: "Name it."}, "", "x", "Name it."},
		{FieldRules{Pattern: regexp.MustCompile(`^[a-z]+$`)}, "abc1", "abc", "expected format"},
		{FieldRules{MinLength: 2}, "é", "éa", "at least 2"},
		{FieldRules{MaxLength: 1}, "ab", "é", "at most 1"},
		{FieldRules{Format: "email"}, "a@b@c", "a@b.c", "email"},
		{FieldRules{Format: "url"}, "example.com", "https://example.com", "full address"},
		{FieldRules{Number: true}, "0x10", "16", "number"},
		{FieldRules{Number: true}, "inf", "1e3", "number"},
		{FieldRules{Number: true, Min: number(5)}, "4", "5", "5 or more"},
		{FieldRules{Number: true, Max: number(5)}, "6", "5", "5 or less"},
		{FieldRules{Number: true, Step: number(.5)}, "1.2", "1.5", "steps of 0.5"},
		{FieldRules{Number: true, Step: number(.1)}, "0.35", "0.3", "steps of 0.1"},
		{FieldRules{Number: true, Step: number(2), Min: number(1)}, "2", "3", "from 1"},
		{FieldRules{Earliest: "2026-02-01"}, "2026-01-31", "2026-02-01", "or later"},
		{FieldRules{Latest: "2026-02-01"}, "2026-02-02", "2026-02-01", "or earlier"},
	} {
		if got := test.rules.Problem(test.bad); !strings.Contains(got, test.message) {
			t.Errorf("%+v %q: %q", test.rules, test.bad, got)
		}
		if got := test.rules.Problem(test.good); got != "" {
			t.Errorf("%+v %q: %q", test.rules, test.good, got)
		}
		if !test.rules.Required {
			if got := test.rules.Problem(""); got != "" {
				t.Errorf("%+v empty: %q", test.rules, got)
			}
		}
	}
}
