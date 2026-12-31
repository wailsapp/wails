package fluidui

import (
	"encoding/json"
	"os"
	"testing"
)

func compositionFixture(t *testing.T, kind Kind) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "text", Kind: kind, Text: "hello world", Bounds: Rect{20, 20, 200, 76}}
	addWidget(t, ui, w)
	ui.setFocus(w, true)
	if err := ui.SetSelection(w.ID, 6, 11); err != nil {
		t.Fatal(err)
	}
	return ui, w
}

func TestTextCompositionMatchesBrowser(t *testing.T) {
	var fixtures []struct {
		Name, Text, Commit string
		Anchor, Caret      int
		Updates            []TextComposition
		Cancel             bool
	}
	data, err := os.ReadFile("testdata/text-composition.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	type state struct {
		Text          string
		Anchor, Caret int
	}
	var browser struct {
		States []struct {
			Kind         Kind
			Name         string
			Updates      []state
			Result, Undo state
		}
	}
	data, err = os.ReadFile("testdata/text-composition-browser.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &browser); err != nil {
		t.Fatal(err)
	}
	if len(browser.States) != 2*len(fixtures) {
		t.Fatal("incomplete browser fixtures")
	}
	for _, want := range browser.States {
		t.Run(string(want.Kind)+"/"+want.Name, func(t *testing.T) {
			ui, w := compositionFixture(t, want.Kind)
			index := -1
			for i, f := range fixtures {
				if f.Name == want.Name {
					index = i
					break
				}
			}
			if index < 0 {
				t.Fatal("unknown browser fixture")
			}
			f := fixtures[index]
			w.Text = f.Text
			if err := ui.SetSelection(w.ID, f.Anchor, f.Caret); err != nil {
				t.Fatal(err)
			}
			s := ui.BeginTextInput()
			context, ok := s.Context()
			if !ok {
				t.Fatal("no input session")
			}
			changes := 0
			ui.OnEvent = func(e Event) {
				if e.Type == Change {
					changes++
				}
			}
			for i, update := range f.Updates {
				if !s.Update(update) {
					t.Fatal("composition was ignored")
				}
				got := ui.textDisplay(w)
				expected := want.Updates[i]
				if got.Text != expected.Text || got.selectionAnchor != expected.Anchor || got.cursor != expected.Caret {
					t.Fatalf("preedit got %q %d:%d want %+v", got.Text, got.selectionAnchor, got.cursor, expected)
				}
				if w.Text != f.Text || changes != 0 {
					t.Fatal("preedit modified committed value")
				}
			}
			if f.Cancel {
				s.Cancel()
			} else if !s.Commit(TextInputCommit{Before: context.Before, Text: f.Commit, After: context.After}) {
				t.Fatal("commit ignored")
			}
			if w.Text != want.Result.Text || w.cursor != want.Result.Caret || w.selectionAnchor != want.Result.Anchor {
				t.Fatalf("result %q %d:%d want %+v", w.Text, w.selectionAnchor, w.cursor, want.Result)
			}
			if w.Text != f.Text {
				if changes != 1 || !ui.Undo(w.ID) {
					t.Fatal("commit was not exactly one undoable change")
				}
				if w.Text != want.Undo.Text || w.Text != f.Text || w.selectionAnchor != f.Anchor || w.cursor != f.Caret {
					t.Fatalf("undo did not restore original directional selection: %+v", editSnapshot(w))
				}
			}
			if s.Valid() {
				t.Fatal("finished session remained valid")
			}
		})
	}
}

func TestTextCompositionRejectsStaleTargets(t *testing.T) {
	for name, change := range map[string]func(*UI, *Widget){
		"value":     func(ui *UI, w *Widget) { w.Text = "external" },
		"selection": func(ui *UI, w *Widget) { _ = ui.SetSelection(w.ID, 0, 0) },
		"blur":      func(ui *UI, w *Widget) { ui.Blur() },
		"disabled":  func(ui *UI, w *Widget) { w.Disabled = true },
		"hidden":    func(ui *UI, w *Widget) { w.Hidden = true },
		"removed":   func(ui *UI, w *Widget) { _ = ui.Remove(w.ID) },
		"replaced": func(ui *UI, w *Widget) {
			_ = ui.Remove(w.ID)
			_ = ui.Add(&Widget{ID: w.ID, Kind: InputKind, Text: "replacement"})
			_ = ui.Focus(w.ID)
		},
	} {
		t.Run(name, func(t *testing.T) {
			ui, w := compositionFixture(t, InputKind)
			s := ui.BeginTextInput()
			s.Update(TextComposition{Text: "日本", SelectionStart: 2, SelectionEnd: 2})
			change(ui, w)
			before := w.Text
			if s.Valid() || s.Update(TextComposition{Text: "wrong"}) || s.Commit(TextInputCommit{Text: "wrong"}) {
				t.Fatal("stale session accepted input")
			}
			if w.Text != before {
				t.Fatal("stale session changed its old target")
			}
		})
	}
}

func TestTextCompositionSurroundingReplacementAndCallbacks(t *testing.T) {
	ui, w := compositionFixture(t, InputKind)
	s := ui.BeginTextInput()
	var eventSnapshot textEditSnapshot
	ui.OnEvent = func(e Event) {
		if e.Type == Change {
			eventSnapshot = editSnapshot(w)
		}
	}
	if !s.Commit(TextInputCommit{Before: "Hello ", Text: "earth", After: "!"}) {
		t.Fatal("replacement rejected")
	}
	if eventSnapshot != (textEditSnapshot{"Hello earth!", 11, 11}) {
		t.Fatalf("callback observed %+v", eventSnapshot)
	}
	if !ui.Undo(w.ID) || w.Text != "hello world" {
		t.Fatal("surrounding replacement lost undo")
	}
	s = ui.BeginTextInput()
	s.Update(TextComposition{Text: "candidate"})
	ui.OnEvent = func(e Event) {
		if e.Type == CompositionChange {
			w.Text = "external"
		}
	}
	if s.Commit(TextInputCommit{Text: "stale"}) || w.Text != "external" {
		t.Fatal("commit overwrote callback edit")
	}
}

func TestTextCompositionCallerEditAndOTPValidation(t *testing.T) {
	ui, w := compositionFixture(t, InputKind)
	s := ui.BeginTextInput()
	s.Update(TextComposition{Text: "日本"})
	ui.TextInput("earth")
	if w.Text != "hello earth" || s.Valid() || !ui.Undo(w.ID) || w.Text != "hello world" {
		t.Fatal("caller edit did not atomically replace the original selection")
	}
	ui, w = otpFixture(t, "12", &InputOTPOptions{MaxLength: 4, Pattern: OTPDigits})
	ui.KeyDown(KeyTab, false)
	s = ui.BeginTextInput()
	context, ok := s.Context()
	if !ok || context.CaretBounds.H <= 0 {
		t.Fatal("OTP has no input context")
	}
	s.Update(TextComposition{Text: "雪", SelectionStart: 1, SelectionEnd: 1})
	if ui.textDisplay(w).Text != "12雪" || w.Text != "12" {
		t.Fatal("OTP preedit did not preserve committed value")
	}
	if s.Commit(TextInputCommit{Before: context.Before, Text: "雪", After: context.After}) || w.Text != "12" || s.Valid() {
		t.Fatal("OTP accepted an invalid commit")
	}
	s = ui.BeginTextInput()
	context, _ = s.Context()
	if !s.Commit(TextInputCommit{Before: context.Before, Text: "3456", After: context.After}) || w.Text != "1234" {
		t.Fatal("OTP commit ignored capacity")
	}
	if !ui.Undo(w.ID) || w.Text != "12" {
		t.Fatal("OTP composition did not form one undo step")
	}
}

func TestTextCompositionCancelCallbackCannotEditReplacement(t *testing.T) {
	ui, w := compositionFixture(t, InputKind)
	s := ui.BeginTextInput()
	s.Update(TextComposition{Text: "candidate"})
	changes := 0
	ui.OnEvent = func(e Event) {
		if e.Type == CompositionChange {
			_ = ui.Remove(w.ID)
			_ = ui.Add(&Widget{ID: w.ID, Kind: InputKind, Text: "new field"})
			_ = ui.Focus(w.ID)
		}
		if e.Type == Change {
			changes++
		}
	}
	s.Cancel()
	current, _ := ui.Lookup(w.ID)
	if current.Text != "new field" || changes != 0 {
		t.Fatal("cancel changed a reused widget ID")
	}
	ui, w = compositionFixture(t, InputKind)
	s = ui.BeginTextInput()
	s.Update(TextComposition{Text: "candidate"})
	ui.OnEvent = func(e Event) {
		if e.Type == CompositionChange {
			w.Text = "x"
		}
	}
	ui.TextInput("stale")
	if w.Text != "x" {
		t.Fatal("caller edit overwrote a composition callback")
	}
}

func TestTextCompositionCaretFollowsWrappingScrollAndResize(t *testing.T) {
	ui, w := compositionFixture(t, TextareaKind)
	_ = ui.SetSelection(w.ID, 6, 6)
	s := ui.BeginTextInput()
	s.Update(TextComposition{Text: "a long preedit wraps across several lines", SelectionStart: 40, SelectionEnd: 40})
	before, _ := s.Context()
	w.Bounds.W = 90
	after, _ := s.Context()
	if !s.Valid() || before.Before != after.Before || before.After != after.After || before.CaretBounds == after.CaretBounds {
		t.Fatal("resize lost session or retained stale caret geometry")
	}
	ui.textDisplay(w).textPresentation.scrollY += 20
	scrolled, _ := s.Context()
	if scrolled.CaretBounds.Y != after.CaretBounds.Y-20 {
		t.Fatal("text scroll did not move candidate anchor")
	}
}
