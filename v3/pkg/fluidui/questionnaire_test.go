package fluidui

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func questionnaireFixture(t *testing.T, options QuestionnaireOptions) (*UI, *Questionnaire) {
	t.Helper()
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 640, 720, 1, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	q, err := ui.AddQuestionnaire(options)
	if err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 640, 720)
	return ui, q
}

func TestQuestionnaireKeyboardValidationNavigationAndSubmit(t *testing.T) {
	submissions := 0
	ui, q := questionnaireFixture(t, QuestionnaireOptions{ID: "survey", Questions: []Question{
		{ID: "name", Title: "Name", Type: QuestionText, Required: true, Validate: func(a Answer) error {
			if len(strings.TrimSpace(a.Text)) < 3 {
				return fmt.Errorf("Use at least three characters")
			}
			return nil
		}},
		{ID: "plan", Title: "Plan", Required: true, Options: []Choice{{Value: "basic", Text: "Basic"}, {Value: "disabled", Text: "Disabled", Disabled: true}, {Value: "pro", Text: "Pro"}}},
		{ID: "note", Title: "Optional note", Type: QuestionLongText},
		{ID: "tools", Title: "Tools", Type: QuestionMultiple, Required: true, Options: []Choice{{Value: "go", Text: "Go"}, {Value: "gpu", Text: "GPU"}}},
	}, OnSubmit: func(answers map[string]Answer) { submissions++; answers["tools"].Values[0] = "changed" }})
	name := "survey::question:name::control"
	if err := ui.Focus(name); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if q.State().Errors["name"] == "" {
		t.Fatal("required text validation did not block keyboard continuation")
	}
	ui.TextInput("Al")
	ui.KeyDown(KeyEnter, false)
	if q.State().Index != 0 || q.State().Errors["name"] != "Use at least three characters" || !ui.byID[name].Invalid {
		t.Fatalf("custom validation not rendered: %+v", q.State())
	}
	if err := ui.SetSelection(name, 0, 2); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("Alice")
	ui.KeyDown(KeyEnter, false)
	layoutAt(t, ui, 640, 720)
	if q.State().Index != 1 || ui.Focused() != "survey::question:plan::control::basic" || ui.byID[name].Invalid {
		t.Fatalf("text continuation/focus failed: %+v focus=%s", q.State(), ui.Focused())
	}
	ui.KeyDown(KeyDown, false)
	if got := q.State().Answers["plan"].Values; !reflect.DeepEqual(got, []string{"pro"}) {
		t.Fatalf("radio keyboard failed to skip disabled choice: %v", got)
	}
	if err := ui.Focus("survey::next"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	layoutAt(t, ui, 640, 720)
	if err := ui.Focus("survey::skip"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	layoutAt(t, ui, 640, 720)
	if !q.State().Answers["note"].Skipped || q.State().Index != 3 {
		t.Fatalf("optional skip failed: %+v", q.State())
	}
	ui.KeyDown(KeySpace, false)
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeySpace, false)
	if got := q.State().Answers["tools"].Values; !reflect.DeepEqual(got, []string{"go", "gpu"}) {
		t.Fatalf("checkbox keyboard did not update answers: %v", got)
	}
	if err := ui.Focus("survey::next"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if !q.State().Complete || submissions != 1 || q.State().Answers["tools"].Values[0] != "go" {
		t.Fatalf("submit failed or leaked answers: %+v submissions=%d", q.State(), submissions)
	}
	if _, err := q.Submit(); err != nil || submissions != 1 {
		t.Fatal("repeated submit delivered duplicate callback")
	}
	q.Back()
	layoutAt(t, ui, 640, 720)
	if q.State().Complete || q.State().Index != 2 || q.State().Answers["plan"].Values[0] != "pro" {
		t.Fatal("back navigation lost retained answers")
	}
}

func TestQuestionnaireValidationCopyIsolationAndShowAll(t *testing.T) {
	questions := []Question{{ID: "choice", Title: "Choose", Type: QuestionMultiple, Required: true, Options: []Choice{{Value: "a", Text: "A"}, {Value: "b", Text: "B"}, {Value: "no", Text: "Disabled", Disabled: true}}, Validate: func(a Answer) error {
		if len(a.Values) < 2 {
			return fmt.Errorf("Choose two")
		}
		a.Values[0] = "validator mutation"
		return nil
	}}, {ID: "text", Title: "Details", Type: QuestionText, Required: true}}
	seed := map[string]Answer{"choice": {Values: []string{"a"}}}
	ui, q := questionnaireFixture(t, QuestionnaireOptions{ID: "all", Questions: questions, Answers: seed, ShowAll: true, OnChange: func(_ string, a Answer) {
		if len(a.Values) > 0 {
			a.Values[0] = "callback mutation"
		}
	}})
	seed["choice"].Values[0] = "changed"
	questions[0].Options[0].Value = "changed"
	if _, err := q.Submit(); err == nil || len(q.State().Errors) != 2 {
		t.Fatal("show-all did not validate every question")
	}
	if !ui.byID["all::back"].Hidden || !ui.byID["all::skip"].Hidden || ui.byID["all::question:text"].Hidden {
		t.Fatal("show-all navigation or visibility incorrect")
	}
	before := q.State()
	for _, value := range []Answer{{Values: []string{"no"}}, {Values: []string{"a", "a"}}, {Text: "wrong type"}, {Skipped: true}, {Skipped: true, Values: []string{"a"}}} {
		if err := q.SetAnswer("choice", value); err == nil {
			t.Fatalf("accepted malformed answer %+v", value)
		}
		if !reflect.DeepEqual(before, q.State()) {
			t.Fatal("invalid answer changed state")
		}
	}
	answer := Answer{Values: []string{"a", "b"}}
	if err := q.SetAnswer("choice", answer); err != nil {
		t.Fatal(err)
	}
	answer.Values[0] = "changed"
	if err := q.SetAnswer("text", Answer{Text: "Details"}); err != nil {
		t.Fatal(err)
	}
	result, err := q.Submit()
	if err != nil {
		t.Fatal(err)
	}
	result["choice"].Values[0] = "changed"
	snapshot := q.State()
	snapshot.Answers["choice"].Values[0] = "changed"
	snapshot.Errors["text"] = "changed"
	if got := q.State(); got.Answers["choice"].Values[0] != "a" || len(got.Errors) != 0 {
		t.Fatal("input, validator, callback or snapshot aliased retained answers")
	}
}

func TestQuestionnaireRejectsBrokenSchemasAndStaleController(t *testing.T) {
	for _, questions := range [][]Question{
		nil,
		{{ID: "q", Title: "Q"}},
		{{ID: "q", Title: "Q", Required: true, Options: []Choice{{Value: "a", Text: "A", Disabled: true}}}},
		{{ID: "q", Title: "Q", Type: QuestionText, Options: []Choice{{Value: "a", Text: "A"}}}},
		{{ID: "q", Title: "Q", Type: "unknown"}},
		{{ID: "q", Title: "Q", Type: QuestionText}, {ID: "q", Title: "Again", Type: QuestionText}},
	} {
		ui := NewUI()
		if _, err := ui.AddQuestionnaire(QuestionnaireOptions{ID: "bad", Questions: questions}); err == nil {
			t.Fatalf("accepted invalid questions: %+v", questions)
		}
		if len(ui.widgets) != 0 {
			t.Fatal("invalid schema left partial widgets")
		}
	}
	ui, old := questionnaireFixture(t, QuestionnaireOptions{ID: "survey", Questions: []Question{{ID: "q", Title: "Question", Type: QuestionText}}})
	if err := ui.Remove(old.Root().ID); err != nil {
		t.Fatal(err)
	}
	replacement, err := ui.AddQuestionnaire(QuestionnaireOptions{ID: "survey", Questions: []Question{{ID: "q", Title: "New question", Type: QuestionText}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []func() error{func() error { return old.SetAnswer("q", Answer{Text: "stale"}) }, old.Next, old.Skip, func() error { _, err := old.Submit(); return err }} {
		if err := action(); err == nil {
			t.Fatal("stale controller mutated a replacement questionnaire")
		}
	}
	old.Back()
	if len(replacement.State().Answers) != 0 {
		t.Fatal("replacement received stale controller updates")
	}
	if err := ui.Remove("survey::question:q::control"); err != nil {
		t.Fatal(err)
	}
	if err := replacement.Next(); err == nil {
		t.Fatal("missing retained control did not invalidate controller")
	}
}
