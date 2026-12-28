package fluidui

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func otpFixture(t *testing.T, text string, options *InputOTPOptions) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "otp", Kind: InputOTPKind, Text: text, InputOTP: options}
	width, height := inputOTPSize(w)
	w.Bounds = Rect{20, 20, width, height}
	addWidget(t, ui, w)
	return ui, w
}

func TestInputOTPSequentialTypingCompletionAndReplacement(t *testing.T) {
	ui, w := otpFixture(t, "", &InputOTPOptions{MaxLength: 6, Pattern: OTPDigits, Groups: []int{3, 3}})
	var completed []string
	var callbacks []string
	w.OnEvent = func(e Event) {
		if e.Type == Complete {
			completed = append(completed, e.Value.(string))
		}
	}
	w.InputOTP.OnComplete = func(value string) { callbacks = append(callbacks, value) }
	ui.KeyDown(KeyTab, false)
	for _, ch := range "12345" {
		ui.TextInput(string(ch))
	}
	if w.Text != "12345" || w.cursor != 5 || w.selectionAnchor != 5 || len(completed) != 0 {
		t.Fatalf("partial input text=%q selection=%d,%d complete=%v", w.Text, w.selectionAnchor, w.cursor, completed)
	}
	ui.TextInput("6")
	if w.Text != "123456" || w.selectionAnchor != 5 || w.cursor != 6 || !reflect.DeepEqual(completed, []string{"123456"}) || !reflect.DeepEqual(callbacks, completed) {
		t.Fatalf("full input text=%q selection=%d,%d complete=%v callbacks=%v", w.Text, w.selectionAnchor, w.cursor, completed, callbacks)
	}
	ui.TextInput("9")
	if w.Text != "123459" || len(completed) != 1 {
		t.Fatal("replacing final slot did not preserve one completion per incomplete-to-full transition")
	}
	ui.KeyDownWithModifiers(KeyA, Modifiers{Control: true})
	ui.KeyDown(KeyBackspace, false)
	ui.TextInput("654321")
	if len(completed) != 2 || completed[1] != "654321" {
		t.Fatal("clearing and refilling did not complete again")
	}
}

func TestInputOTPKeyboardSelectionAndHistory(t *testing.T) {
	ui, w := otpFixture(t, "123456", nil)
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyLeft, false)
	if start, end := selectionBounds(w); start != 4 || end != 5 {
		t.Fatalf("ArrowLeft selection=%d,%d", start, end)
	}
	ui.KeyDown(KeyHome, false)
	if start, end := selectionBounds(w); start != 0 || end != 1 {
		t.Fatalf("Home selection=%d,%d", start, end)
	}
	ui.TextInput("9")
	if w.Text != "923456" || w.selectionAnchor != 1 || w.cursor != 2 {
		t.Fatal("typing did not replace selected slot and advance")
	}
	ui.KeyDown(KeyRight, true)
	if ui.SelectedText(w.ID) != "23" {
		t.Fatalf("shift selection=%q", ui.SelectedText(w.ID))
	}
	ui.KeyDown(KeyDelete, false)
	if w.Text != "9456" {
		t.Fatalf("delete selected slots=%q", w.Text)
	}
	if !ui.Undo(w.ID) || w.Text != "923456" || ui.SelectedText(w.ID) != "23" {
		t.Fatal("undo did not restore selected slots")
	}
	if !ui.Undo(w.ID) || w.Text != "123456" {
		t.Fatal("undo did not restore original OTP")
	}
	if !ui.Redo(w.ID) || w.Text != "923456" {
		t.Fatal("redo did not restore replacement")
	}
	ui.KeyDown(KeyEnd, false)
	if start, end := selectionBounds(w); start != 5 || end != 6 {
		t.Fatal("End did not select final filled slot")
	}
	ui.KeyDown(KeyUp, false)
	ui.KeyDown(KeyDown, false)
	if start, end := selectionBounds(w); start != 5 || end != 6 {
		t.Fatal("vertical arrow cleared the active full-code slot")
	}
}

func TestInputOTPPasteValidationTransformationAndClipboard(t *testing.T) {
	ui, w := otpFixture(t, "", &InputOTPOptions{Pattern: OTPDigits, Groups: []int{3, 3}})
	clipboard := &testTextClipboard{text: "123456789"}
	ui.Clipboard = clipboard
	ui.KeyDown(KeyTab, false)
	if err := ui.Paste(w.ID); err != nil {
		t.Fatal(err)
	}
	if w.Text != "123456" {
		t.Fatalf("paste did not honour max length: %q", w.Text)
	}
	ui.SetSelection(w.ID, 0, 6)
	clipboard.text = "12x456"
	if err := ui.Paste(w.ID); err != nil {
		t.Fatal(err)
	}
	if w.Text != "123456" || ui.SelectedText(w.ID) != "123456" {
		t.Fatal("rejected paste changed value or selection")
	}
	w.InputOTP.PasteTransformer = func(s string) string { return strings.ReplaceAll(s, "-", "") }
	clipboard.text = "987-654"
	if err := ui.Paste(w.ID); err != nil {
		t.Fatal(err)
	}
	if w.Text != "987654" || ui.SelectedText(w.ID) != "4" {
		t.Fatal("paste transformer did not fill grouped code and select final slot")
	}
	ui.SetSelection(w.ID, 1, 4)
	if err := ui.Copy(w.ID); err != nil || clipboard.text != "876" {
		t.Fatalf("copy=%q err=%v", clipboard.text, err)
	}
	clipboard.writeErr = errors.New("denied")
	if err := ui.Cut(w.ID); err == nil || w.Text != "987654" {
		t.Fatal("failed clipboard write deleted OTP characters")
	}
	clipboard.writeErr = nil
	if err := ui.Cut(w.ID); err != nil || w.Text != "954" {
		t.Fatalf("cut=%q err=%v", w.Text, err)
	}
}

func TestInputOTPPasteTransformerGuardsReentrantMutation(t *testing.T) {
	ui, w := otpFixture(t, "12", &InputOTPOptions{Pattern: OTPDigits})
	ui.Clipboard = &testTextClipboard{text: "3456"}
	ui.KeyDown(KeyTab, false)
	w.InputOTP.PasteTransformer = func(value string) string { ui.SetInputOTPValue(w.ID, "99"); return value }
	if err := ui.Paste(w.ID); !errors.Is(err, ErrClipboardChanged) || w.Text != "99" {
		t.Fatalf("reentrant paste text=%q err=%v", w.Text, err)
	}
}

func TestInputOTPPatternsRejectWholeInvalidEdit(t *testing.T) {
	for _, sample := range []struct{ pattern, valid, invalid string }{
		{OTPDigits, "1234", "12a4"}, {OTPLetters, "AbCd", "Ab2d"}, {OTPAlphanumeric, "A7k3", "A-73"}, {`^[A-F0-9]+$`, "A0F3", "G0F3"},
	} {
		ui, w := otpFixture(t, "", &InputOTPOptions{MaxLength: 4, Pattern: sample.pattern})
		ui.KeyDown(KeyTab, false)
		ui.TextInput(sample.invalid)
		if w.Text != "" {
			t.Fatalf("pattern%s accepted%q", sample.pattern, w.Text)
		}
		ui.TextInput(sample.valid)
		if w.Text != sample.valid {
			t.Fatalf("pattern%s rejected%q", sample.pattern, sample.valid)
		}
	}
}

func TestInputOTPPointerSelectionAcrossGroupedSlots(t *testing.T) {
	ui, w := otpFixture(t, "123456", &InputOTPOptions{Groups: []int{3, 3}})
	slots := inputOTPSlots(w, w.Bounds)
	point := func(index int) (float64, float64) { return slots[index].X + 18, slots[index].Y + 18 }
	x, y := point(1)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if ui.focused != w.ID || ui.SelectedText(w.ID) != "2" {
		t.Fatal("click did not focus and select clicked slot")
	}
	x, y = point(1)
	ui.PointerDown(x, y)
	x, y = point(4)
	ui.PointerMove(x, y)
	ui.PointerUp(x, y)
	if ui.SelectedText(w.ID) != "2345" {
		t.Fatalf("cross-group selection=%q", ui.SelectedText(w.ID))
	}
	x, y = point(5)
	ui.PointerDown(x, y)
	x, y = point(2)
	ui.PointerMove(x, y)
	ui.PointerUp(x, y)
	if w.selectionAnchor != 6 || w.cursor != 2 || ui.SelectedText(w.ID) != "3456" {
		t.Fatal("reverse slot selection lost its anchor")
	}
	ui.TextInput("99")
	if w.Text != "1299" {
		t.Fatalf("selection replacement=%q", w.Text)
	}
	x, y = point(5)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if w.selectionAnchor != 4 || w.cursor != 4 {
		t.Fatal("empty-slot click did not clamp to insertion slot")
	}
}

func TestInputOTPCompleteCallbacksDoNotUseStaleValues(t *testing.T) {
	ui, w := otpFixture(t, "12", &InputOTPOptions{MaxLength: 3})
	ui.KeyDown(KeyTab, false)
	completed := 0
	w.OnEvent = func(e Event) {
		if e.Type == Change && e.Value == "123" {
			ui.SetInputOTPValue(w.ID, "")
		}
		if e.Type == Complete {
			completed++
		}
	}
	ui.TextInput("3")
	if w.Text != "" || completed != 0 {
		t.Fatal("reset in Change callback received stale completion")
	}
	w.OnEvent = func(e Event) {
		if e.Type == Complete {
			ui.SetInputOTPValue(w.ID, "")
		}
	}
	w.InputOTP.OnComplete = func(string) { completed++ }
	ui.TextInput("123")
	if completed != 0 {
		t.Fatal("options completion callback received value invalidated by Complete event")
	}
}

func TestInputOTPDisabledHiddenAndModalFocus(t *testing.T) {
	ui, w := otpFixture(t, "12", nil)
	ui.KeyDown(KeyTab, false)
	w.Disabled = true
	ui.TextInput("3")
	if w.Text != "12" {
		t.Fatal("disabled OTP accepted input")
	}
	if err := ui.Paste(w.ID); err == nil {
		t.Fatal("disabled OTP accepted clipboard operation")
	}
	w.Disabled = false
	w.Hidden = true
	ui.TextInput("3")
	if w.Text != "12" {
		t.Fatal("hidden OTP accepted input")
	}
	w.Hidden = false
	addWidget(t, ui, &Widget{ID: "dialog", Kind: DialogKind, HideClose: true, Bounds: Rect{0, 0, 300, 200}})
	addWidget(t, ui, &Widget{ID: "dialog-input", Kind: InputKind, Parent: "dialog", Bounds: Rect{10, 10, 180, 36}})
	ui.OpenOverlay("dialog")
	ui.TextInput("3")
	if w.Text != "12" || ui.focused != "dialog-input" {
		t.Fatal("background OTP escaped modal focus")
	}
	ui.KeyDown(KeyEscape, false)
	if ui.focused != w.ID || w.cursor != 2 {
		t.Fatal("modal close did not restore OTP focus")
	}
}

func TestInputOTPValidationAndControlledValue(t *testing.T) {
	for _, w := range []*Widget{
		{Text: "1234567"}, {InputOTP: &InputOTPOptions{MaxLength: -1}}, {InputOTP: &InputOTPOptions{Groups: []int{2, 2}}},
		{InputOTP: &InputOTPOptions{Groups: []int{0, 6}}}, {InputOTP: &InputOTPOptions{Pattern: "["}}, {Text: "abc", InputOTP: &InputOTPOptions{Pattern: OTPDigits}},
	} {
		ui := NewUI()
		w.ID = "bad"
		w.Kind = InputOTPKind
		if err := ui.Add(w); err == nil || len(ui.widgets) != 0 {
			t.Fatalf("invalid OTP registered: %+v", w)
		}
	}
	ui, w := otpFixture(t, "", &InputOTPOptions{Groups: []int{2, 2, 2}, HideSeparators: true})
	if width, height := inputOTPSize(w); width != 232 || height != 36 {
		t.Fatalf("group gap dimensions=%g,%g", width, height)
	}
	ui.KeyDown(KeyTab, false)
	ui.TextInput("123")
	if err := ui.SetInputOTPValue(w.ID, "654321"); err != nil {
		t.Fatal(err)
	}
	if ui.Undo(w.ID) {
		t.Fatal("controlled replacement retained obsolete edit history")
	}
	if err := ui.SetInputOTPValue(w.ID, "1234567"); err == nil || w.Text != "654321" {
		t.Fatal("controlled invalid value was accepted")
	}
	if err := ui.SetInputOTPValue("missing", "1"); err == nil {
		t.Fatal("missing OTP accepted controlled value")
	}
}
