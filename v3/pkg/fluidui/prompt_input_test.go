package fluidui

import (
	"math"
	"strings"
	"testing"
	"time"
)

// promptFixture mounts a composer at 480px wide, with a measurer when measured
// is set, and records what it submits, stops and changes.
type promptFixture struct {
	ui        *UI
	prompt    *PromptInput
	submitted []string
	changes   []string
	stops     int
}

func newPromptFixture(t *testing.T, props PromptInputProps, measured bool) *promptFixture {
	t.Helper()
	f := &promptFixture{ui: NewUI()}
	if measured {
		r, _ := newFillRecorder(t, NeutralLight())
		f.ui.MeasureWidget = r.MeasureWidget
	}
	props.OnSubmit = func(text string) { f.submitted = append(f.submitted, text) }
	props.OnStop = func() { f.stops++ }
	props.OnChange = func(text string) { f.changes = append(f.changes, text) }
	if err := f.ui.AddTree(idFlexColumn("page", idNewPromptInput("prompt", props).Into(&f.prompt)).Fluid().Height(Percent(100))); err != nil {
		t.Fatal(err)
	}
	f.layout(t)
	return f
}

func (f *promptFixture) layout(t *testing.T) {
	t.Helper()
	if err := f.ui.Layout(Rect{W: 480, H: 600}); err != nil {
		t.Fatal(err)
	}
}

func (f *promptFixture) fieldHeight() float64 {
	b, _ := f.ui.Bounds("prompt::input")
	return b.H
}

// lines is the height of n lines of the composer's field.
func (f *promptFixture) lines(n int) float64 {
	_, line := f.ui.editorTypography(f.prompt.field, f.ui.Viewport.W)
	return float64(n)*line*f.ui.TextScale() + promptInputInsets.Top + promptInputInsets.Bottom
}

func TestPromptInputValidation(t *testing.T) {
	for name, props := range map[string]PromptInputProps{
		"min above max": {MinRows: 5, MaxRows: 3},
		"negative min":  {MinRows: -1},
	} {
		if idNewPromptInput("prompt", props).Err() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if idNewPromptInput("", PromptInputProps{}).Err() == nil {
		t.Error("an empty ID was accepted")
	}
	if err := idNewPromptInput("prompt", PromptInputProps{MinRows: 12}).Err(); err != nil {
		t.Error("MinRows above the default MaxRows should raise MaxRows", err)
	}
}

func TestPromptInputDefaults(t *testing.T) {
	f := newPromptFixture(t, PromptInputProps{Placeholder: "Ask Claude"}, false)
	submit, _ := f.ui.Lookup("prompt::submit")
	stop, _ := f.ui.Lookup("prompt::stop")
	if submit.Text != "Send" || stop.Text != "Stop" || !f.ui.Visible("prompt::submit") || f.ui.Visible("prompt::stop") {
		t.Fatal("the buttons are Send, shown, and Stop, hidden")
	}
	if !submit.Disabled {
		t.Fatal("Send is enabled with nothing to send")
	}
	if math.Abs(f.fieldHeight()-f.lines(2)) > .01 {
		t.Fatalf("the empty field is %v tall, want two lines (%v)", f.fieldHeight(), f.lines(2))
	}
	node := accessibleNode(t, f.ui, "prompt::input")
	if node.Role != AccessibilityTextArea || node.Name != "Ask Claude" {
		t.Fatalf("field node %+v", node)
	}
}

func TestPromptInputGrowsWithItsLinesThenScrolls(t *testing.T) {
	f := newPromptFixture(t, PromptInputProps{MinRows: 2, MaxRows: 4}, false)
	f.prompt.SetValue("one\ntwo\nthree")
	f.layout(t)
	if math.Abs(f.fieldHeight()-f.lines(3)) > .01 {
		t.Fatalf("three lines: %v tall, want %v", f.fieldHeight(), f.lines(3))
	}
	footer, _ := f.ui.Bounds("prompt::footer")
	field, _ := f.ui.Bounds("prompt::input")
	if footer.Y < field.Y+field.H {
		t.Fatal("the buttons did not move down with the field")
	}
	f.prompt.SetValue(strings.Repeat("line\n", 20))
	f.layout(t)
	if math.Abs(f.fieldHeight()-f.lines(4)) > .01 {
		t.Fatalf("twenty lines: %v tall, want MaxRows (%v)", f.fieldHeight(), f.lines(4))
	}
	if node := accessibleNode(t, f.ui, "prompt::input"); node.Scroll == nil || node.Scroll.MaxY <= 0 {
		t.Fatal("beyond MaxRows the field does not scroll")
	}
}

func TestPromptInputGrowsWhenItsTextWraps(t *testing.T) {
	f := newPromptFixture(t, PromptInputProps{MinRows: 1}, true)
	if math.Abs(f.fieldHeight()-f.lines(1)) > .01 {
		t.Fatalf("one line: %v", f.fieldHeight())
	}
	f.prompt.SetValue(strings.Repeat("a long sentence that wraps ", 12))
	f.layout(t)
	if f.fieldHeight() < f.lines(3)-.01 {
		t.Fatalf("a wrapping paragraph is %v tall, want several lines", f.fieldHeight())
	}
	wide := f.fieldHeight()
	if err := f.ui.Layout(Rect{W: 240, H: 600}); err != nil {
		t.Fatal(err)
	}
	if f.fieldHeight() <= wide {
		t.Fatal("a narrower composer did not grow")
	}
}

func TestPromptInputMeasuresAgainWhenAMeasurerArrives(t *testing.T) {
	f := newPromptFixture(t, PromptInputProps{MinRows: 1, Value: strings.Repeat("wrapping words ", 30)}, false)
	headless := f.fieldHeight()
	// A wide font, so the measured count differs from the headless estimate.
	f.ui.MeasureWidget = func(w *Widget) (float64, float64) { return float64(len([]rune(w.Text))) * 14, 20 }
	f.layout(t)
	measured := f.fieldHeight()
	size, _ := f.ui.editorTypography(f.prompt.field, f.ui.Viewport.W)
	want := len(wrapMeasuredText(f.prompt.Value(), 480-16-promptInputInsets.Left-promptInputInsets.Right,
		componentTextMeasurer(f.ui, f.prompt.field, size, 400)))
	if math.Abs(measured-f.lines(min(want, 10))) > .01 || measured == headless {
		t.Fatalf("with a measurer the field is %v tall (headless %v), want %d lines", measured, headless, want)
	}
}

func TestPromptInputEnterSubmitsAndShiftEnterBreaksTheLine(t *testing.T) {
	f := newPromptFixture(t, PromptInputProps{}, true)
	if err := f.prompt.Focus(); err != nil {
		t.Fatal(err)
	}
	f.ui.TextInput("  fix the tests")
	f.ui.KeyDownWithModifiers(KeyEnter, Modifiers{Shift: true})
	f.ui.TextInput("then commit  ")
	if f.prompt.Value() != "  fix the tests\nthen commit  " || len(f.submitted) != 0 {
		t.Fatalf("Shift+Enter: value %q, submitted %v", f.prompt.Value(), f.submitted)
	}
	f.ui.KeyDown(KeyEnter, false)
	if len(f.submitted) != 1 || f.submitted[0] != "fix the tests\nthen commit" {
		t.Fatalf("submitted %q", f.submitted)
	}
	if f.prompt.Value() != "" || f.changes[len(f.changes)-1] != "" {
		t.Fatal("submitting did not clear the field through OnChange", f.changes)
	}
	f.ui.TextInput("   ")
	f.ui.KeyDown(KeyEnter, false)
	if len(f.submitted) != 1 || f.prompt.Value() != "   " {
		t.Fatal("white space was submitted, or Enter added a line to it")
	}
	f.prompt.SetValue("")
	f.ui.TextInput("sent by the button")
	f.layout(t)
	submit, _ := f.ui.Bounds("prompt::submit")
	f.ui.PointerDown(submit.X+submit.W/2, submit.Y+submit.H/2)
	f.ui.PointerUp(submit.X+submit.W/2, submit.Y+submit.H/2)
	if len(f.submitted) != 2 || f.submitted[1] != "sent by the button" {
		t.Fatal("the Send button did not submit", f.submitted)
	}
	if f.ui.Focused() != "prompt::input" {
		t.Fatalf("after Send, the keyboard is on %q, not the field", f.ui.Focused())
	}
	f.ui.TextInput("next")
	if f.prompt.Value() != "next" {
		t.Fatal("typing after Send went nowhere")
	}
}

func TestPromptInputBusyShowsStop(t *testing.T) {
	f := newPromptFixture(t, PromptInputProps{Value: "next question", Busy: true}, true)
	if f.ui.Visible("prompt::submit") || !f.ui.Visible("prompt::stop") || !accessibleNode(t, f.ui, "prompt").Busy {
		t.Fatal("busy, the composer shows Stop instead of Send")
	}
	if err := f.prompt.Focus(); err != nil {
		t.Fatal(err)
	}
	f.ui.KeyDown(KeyEnter, false)
	if len(f.submitted) != 0 || f.prompt.Value() != "next question" {
		t.Fatalf("busy, Enter submitted or broke the line: %q", f.prompt.Value())
	}
	f.ui.TextInput("!")
	if f.prompt.Value() != "next question!" {
		t.Fatal("busy, the draft cannot be edited")
	}
	stop, _ := f.ui.Bounds("prompt::stop")
	f.ui.PointerDown(stop.X+stop.W/2, stop.Y+stop.H/2)
	f.ui.PointerUp(stop.X+stop.W/2, stop.Y+stop.H/2)
	if f.stops != 1 {
		t.Fatal("Stop did not call OnStop")
	}
	if f.ui.Focused() != "prompt::stop" {
		t.Fatal("clicking Stop should focus it")
	}
	f.prompt.SetBusy(false)
	if f.ui.Focused() != "prompt::input" {
		t.Fatal("when Stop goes, the keyboard returns to the field, not to a hidden button")
	}
	if f.prompt.Busy() || !f.ui.Visible("prompt::submit") || f.ui.Visible("prompt::stop") {
		t.Fatal("SetBusy(false) did not bring Send back")
	}
	f.ui.KeyDown(KeyEnter, false)
	if len(f.submitted) != 1 || f.submitted[0] != "next question!" {
		t.Fatal("after the agent finished, Enter did not submit", f.submitted)
	}
}

func TestPromptInputEnterDuringCompositionOnlyComposes(t *testing.T) {
	f := newPromptFixture(t, PromptInputProps{}, false)
	if err := f.prompt.Focus(); err != nil {
		t.Fatal(err)
	}
	session := f.ui.BeginTextInput()
	context, _ := session.Context()
	session.Update(TextComposition{Text: "にほん", SelectionStart: 0, SelectionEnd: 3})
	f.ui.KeyDown(KeyEnter, false)
	if len(f.submitted) != 0 || strings.Contains(f.prompt.Value(), "\n") {
		t.Fatalf("Enter during a composition submitted or broke the line: %q", f.prompt.Value())
	}
	session.Commit(TextInputCommit{Before: context.Before, Text: "日本", After: context.After})
	if f.prompt.Value() != "日本" {
		t.Fatalf("value %q", f.prompt.Value())
	}
	f.ui.KeyDown(KeyEnter, false)
	if len(f.submitted) != 1 || f.submitted[0] != "日本" {
		t.Fatal("Enter after the composition did not submit", f.submitted)
	}
}

func TestPromptInputDisabledAndBindEnabled(t *testing.T) {
	f := newPromptFixture(t, PromptInputProps{Value: "hello", Disabled: true}, false)
	if f.prompt.Focus() == nil || f.prompt.Submit() || len(f.submitted) != 0 {
		t.Fatal("a disabled composer took focus or submitted")
	}
	enabled := NewProperty(false)
	ui := NewUI()
	var prompt *PromptInput
	if err := ui.AddTree(idNewPromptInput("p", PromptInputProps{Value: "hi"}).Into(&prompt).BindEnabled(enabled)); err != nil {
		t.Fatal(err)
	}
	ui.Flush()
	if prompt.Submit() {
		t.Fatal("BindEnabled(false) left the composer enabled")
	}
	enabled.Set(true)
	ui.Flush()
	if err := prompt.Focus(); err != nil {
		t.Fatal("BindEnabled(true) did not enable the field", err)
	}
}

func TestPromptInputBindValue(t *testing.T) {
	draft := NewProperty("from the app")
	ui := NewUI()
	var prompt *PromptInput
	submitted := ""
	if err := ui.AddTree(idNewPromptInput("p", PromptInputProps{OnSubmit: func(text string) { submitted = text }}).Into(&prompt).BindValue(draft)); err != nil {
		t.Fatal(err)
	}
	ui.Flush()
	if prompt.Value() != "from the app" {
		t.Fatalf("the Ref did not reach the field: %q", prompt.Value())
	}
	if err := prompt.Focus(); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("!")
	if draft.Get() != "from the app!" {
		t.Fatalf("typing did not reach the Ref: %q", draft.Get())
	}
	ui.KeyDown(KeyEnter, false)
	ui.Flush()
	if submitted != "from the app!" || draft.Get() != "" {
		t.Fatalf("submit: %q, Ref %q", submitted, draft.Get())
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if submit, _ := ui.Lookup("p::submit"); !submit.Disabled {
		t.Fatal("Send stays enabled after the Ref emptied the field")
	}
	if idNewPromptInput("p", PromptInputProps{}).BindChecked(NewProperty(true)).Err() == nil {
		t.Fatal("a composer has no checked state to bind")
	}
}

func TestPromptInputFooterSitsLeftOfTheButtons(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("page", idNewPromptInput("p", PromptInputProps{Footer: []Element{
		idText("p-hint", "Enter to send"), idSelect("p-model").Options([]SelectOption{{Value: "opus", Label: "Opus"}}).Value("opus"),
	}})).Size(600, 400)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	hint, _ := ui.Bounds("p-hint")
	model, _ := ui.Bounds("p-model")
	submit, _ := ui.Bounds("p::submit")
	root, _ := ui.Bounds("p")
	if hint.X >= model.X || model.X+model.W > submit.X || submit.X+submit.W > root.X+root.W-7 {
		t.Fatalf("hint %+v model %+v submit %+v root %+v", hint, model, submit, root)
	}
}

func TestPromptInputGrowsAtOnceUnderLayoutMotion(t *testing.T) {
	ui := NewUI()
	ui.Motion = &MotionTheme{Layout: Transition{Duration: .3, Easing: EaseLinear}}
	var prompt *PromptInput
	if err := ui.AddTree(idFlexColumn("page", idNewPromptInput("p", PromptInputProps{}).Into(&prompt), idText("below", "below")).Fluid().Height(Percent(100))); err != nil {
		t.Fatal(err)
	}
	view := Rect{W: 480, H: 600}
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	ui.Update(time.Second)
	if err := prompt.Focus(); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("one")
	for i := 0; i < 4; i++ {
		ui.KeyDownWithModifiers(KeyEnter, Modifiers{Shift: true})
		ui.TextInput("more")
	}
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	ui.Update(time.Second + 50*time.Millisecond)
	for _, id := range []string{"p::input", "p::footer", "p"} {
		w := ui.byID[id]
		if shown := ui.presentationBounds(w); shown != w.Bounds {
			t.Fatalf("%s is drawn at %+v while laid out at %+v: growth trails the caret", id, shown, w.Bounds)
		}
	}
}
