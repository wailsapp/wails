package transitioneditor

import (
	"errors"
	"go/parser"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

func fixture(t *testing.T, options Options) (*Editor, *fluidui.UI) {
	t.Helper()
	if options.Targets == nil {
		options.Targets = []Target{{ID: "navigation", Label: "Navigation", Transition: fluidui.Transition{Duration: .22}}, {ID: "panes", Label: "Workspace panes", Transition: fluidui.Transition{Duration: .26, Easing: fluidui.EaseInOut}}}
	}
	e := New("editor", options)
	app := fluidui.NewUI()
	app.SetSkin(borealis.Skin())
	app.MeasureWidget = func(w *fluidui.Widget) (float64, float64) {
		return float64(len(w.Text))*6 + 16, 32
	}
	if err := app.AddTree(e.Element()); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 300, H: 1000}); err != nil {
		t.Fatal(err)
	}
	return e, app
}

func activate(t *testing.T, app *fluidui.UI, id string) {
	t.Helper()
	if err := app.Focus(id); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(fluidui.KeySpace, false)
}

func draft(t *testing.T, app *fluidui.UI, id, text string) {
	t.Helper()
	if err := app.Focus(id); err != nil {
		t.Fatal(err)
	}
	w, _ := app.Lookup(id)
	if err := app.SetSelection(id, 0, len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	app.TextInput(text)
}

func TestNativeTimingEditTargetSwitchAndReset(t *testing.T) {
	var calls []Target
	e, app := fixture(t, Options{OnChange: func(id string, value fluidui.Transition) { calls = append(calls, Target{ID: id, Transition: value}) }})
	before := e.fields["duration"]
	draft(t, app, "editor-duration", "310")
	app.KeyDown(fluidui.KeyEnter, false)
	if got, _ := e.Settings("navigation"); got.Duration != .31 {
		t.Fatal("native editing did not apply duration", got)
	}
	if len(calls) == 0 || calls[len(calls)-1].ID != "navigation" || app.Focused() != "editor-duration" {
		t.Fatal("edit lost focus or changed the wrong scope", calls, app.Focused())
	}
	if err := app.OpenSelect("editor-target"); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(fluidui.KeyEnd, false)
	app.KeyDown(fluidui.KeyEnter, false)
	if e.selected != "panes" || e.fields["duration"].Text != "260" {
		t.Fatal("target picker did not load retained values", e.selected, e.fields["duration"].Text)
	}
	activate(t, app, "editor-duration-increase")
	if got, _ := e.Settings("panes"); got.Duration != .27 {
		t.Fatal("step used the previous target's value", got)
	}
	activate(t, app, "editor-reset")
	if got, _ := e.Settings("panes"); got.Duration != .26 {
		t.Fatal("reset did not restore the selected target", got)
	}
	e.SetTarget("navigation")
	if got, _ := e.Settings("navigation"); got.Duration != .31 || e.fields["duration"] != before {
		t.Fatal("target change replaced field or lost other target's settings", got)
	}
}

func TestSpringModeEditingCodeAndAliasing(t *testing.T) {
	var last fluidui.Transition
	e, app := fixture(t, Options{OnChange: func(_ string, value fluidui.Transition) { last = value }})
	if err := app.OpenSelect("editor-mode"); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(fluidui.KeyEnd, false)
	app.KeyDown(fluidui.KeyEnter, false)
	if e.values[e.selected].Spring == nil || app.Enabled("editor-duration") || !app.Enabled("editor-stiffness") {
		t.Fatal("spring mode did not switch relevant controls")
	}
	if app.Visible("editor-duration-row") || app.Visible("editor-ease-field") || !app.Visible("editor-stiffness-row") {
		t.Fatal("inspector retained irrelevant fields")
	}
	if err := app.Layout(fluidui.Rect{W: 300, H: 800}); err != nil {
		t.Fatal(err)
	}
	status, _ := app.Bounds("editor-status")
	if status.Y+status.H > 800 {
		t.Fatal("compact spring editor does not fit 800px", status)
	}
	draft(t, app, "editor-stiffness", "450")
	app.KeyDown(fluidui.KeyEnter, false)
	if last.Spring == nil || last.Spring.Stiffness != 450 {
		t.Fatal("spring edit was not delivered", last)
	}
	last.Spring.Stiffness = 999
	got, _ := e.Settings(e.selected)
	if got.Spring.Stiffness != 450 {
		t.Fatal("callback mutated editor state")
	}
	got.Spring.Damping = 99
	if e.values[e.selected].Spring.Damping == 99 {
		t.Fatal("getter exposes mutable spring")
	}
	code := e.Code()
	if _, err := parser.ParseExpr(code); err != nil || !strings.Contains(code, "Stiffness: 450") {
		t.Fatal("invalid or stale Go settings", code, err)
	}
	if e.controls["code"].Accessibility == nil || *e.controls["code"].Accessibility.Label != code {
		t.Fatal("code is not available to accessibility")
	}
}

func TestInvalidDraftKeepsSettingsAndControlsFit(t *testing.T) {
	e, app := fixture(t, Options{})
	for _, text := range []string{"NaN", "-1", "1201", "invalid"} {
		draft(t, app, "editor-duration", text)
		app.KeyDown(fluidui.KeyEnter, false)
		got, _ := e.Settings(e.selected)
		if !e.fields["duration"].Invalid || got.Duration != .22 {
			t.Fatal("invalid edit changed the transition", text, got)
		}
	}
	for _, id := range []string{"editor-duration", "editor-duration-increase", "editor-duration-decrease", "editor-mode", "editor-target", "editor-replay", "editor-reset"} {
		b, _ := app.Bounds(id)
		if b.X < 0 || b.X+b.W > 300.01 || b.W < 20 || b.H < 24 {
			t.Fatalf("control %s escapes 300px inspector: %+v", id, b)
		}
	}
}

func TestReplayAnimationsAndCopyUseHostCallbacks(t *testing.T) {
	var replayed, copied string
	var animationsOn bool
	e, app := fixture(t, Options{OnReplay: func(id string) { replayed = id }, OnAnimations: func(on bool) { animationsOn = on }, OnCopy: func(code string) error { copied = code; return nil }})
	activate(t, app, "editor-replay")
	activate(t, app, "editor-animations")
	activate(t, app, "editor-copy")
	if replayed != "navigation" || !animationsOn || copied != e.Code() {
		t.Fatal("host callbacks not delivered", replayed, animationsOn, copied)
	}
	e.SetAnimations(false)
	if e.controls["animations"].Checked {
		t.Fatal("host animation gate was not reflected")
	}
	e.options.OnCopy = func(string) error { return errors.New("clipboard is unavailable") }
	activate(t, app, "editor-copy")
	if !strings.Contains(e.controls["status"].Text, "failed") {
		t.Fatal("clipboard failure was hidden")
	}
}

func TestExportPreservesSpringFieldsAndPreview(t *testing.T) {
	spring := animations.Spring{Stiffness: 250, Damping: 32, Mass: 1, Velocity: 2, RestDelta: .001, RestSpeed: .02}
	e, _ := fixture(t, Options{Targets: []Target{{ID: "custom", Label: "Custom", Transition: fluidui.Transition{Spring: &spring}}}})
	spring.Damping = 99
	code := e.Code()
	for _, want := range []string{"Damping: 32", "Velocity: 2", "RestDelta: 0.001", "RestSpeed: 0.02"} {
		if !strings.Contains(code, want) {
			t.Fatal("export dropped spring setting", want, code)
		}
	}
	if _, err := parser.ParseExpr(code); err != nil {
		t.Fatal(err)
	}
	points, duration := response(e.values[e.selected])
	if len(points) != 65 || duration <= 0 || points[0][1] != 0 || points[len(points)-1][1] < .99 {
		t.Fatal("curve does not describe the transition", duration, points)
	}
}

func TestModeSwitchKeepsTuningUntilExplicitReset(t *testing.T) {
	e, _ := fixture(t, Options{})
	e.setSpring(true)
	e.change(func(t *fluidui.Transition) { t.Spring.Stiffness = 450 })
	e.setSpring(false)
	e.change(func(t *fluidui.Transition) { t.Duration = .34 })
	e.SetTarget("panes")
	e.setSpring(true)
	if got, _ := e.Settings("panes"); got.Spring.Stiffness != 380 {
		t.Fatal("one scope inherited another's spring tuning", got)
	}
	e.SetTarget("navigation")
	e.setSpring(true)
	got, _ := e.Settings("navigation")
	if got.Spring.Stiffness != 450 || got.Duration != .34 {
		t.Fatal("switching motion kind lost tuning", got)
	}
	e.reset()
	e.setSpring(true)
	got, _ = e.Settings("navigation")
	if got.Spring.Stiffness != 380 || got.Duration != .22 {
		t.Fatal("explicit reset did not discard tuning", got)
	}
}

func TestCommitAndBlurNotifyOnlyChangedSettings(t *testing.T) {
	calls := 0
	e, app := fixture(t, Options{OnChange: func(string, fluidui.Transition) { calls++ }})
	if err := app.Focus("editor-duration"); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(fluidui.KeyTab, false)
	if calls != 0 {
		t.Fatal("tabbing through an unedited field notified the host", calls)
	}
	draft(t, app, "editor-duration", "310")
	app.KeyDown(fluidui.KeyEnter, false)
	app.KeyDown(fluidui.KeyTab, false)
	if calls != 1 {
		t.Fatal("Enter followed by blur should notify once", calls)
	}
	draft(t, app, "editor-duration", "invalid")
	app.KeyDown(fluidui.KeyEnter, false)
	if !e.fields["duration"].Invalid {
		t.Fatal("invalid draft did not mark the field")
	}
	draft(t, app, "editor-duration", "310")
	app.KeyDown(fluidui.KeyEnter, false)
	if calls != 1 || e.fields["duration"].Invalid {
		t.Fatal("valid identical value must clear invalid state without notifying", calls)
	}
	e.setSpring(true)
	calls = 0
	draft(t, app, "editor-stiffness", "380")
	app.KeyDown(fluidui.KeyEnter, false)
	app.KeyDown(fluidui.KeyTab, false)
	if calls != 0 {
		t.Fatal("identical spring settings compared pointers instead of values", calls)
	}
}
