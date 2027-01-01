package fluidui

import "testing"

// TestNumberInputCommitAppliesTheDraft: an action beside the field can apply what was
// typed without the field losing the focus, clamped as Enter would; text that is not a
// number is refused and keeps the last value.
func TestNumberInputCommitAppliesTheDraft(t *testing.T) {
	low, high := -100., 100.
	got := 0.
	var field *NumberInput
	view := testUI(t, idNewNumberInput("amount", NumberInputOptions{Min: &low, Max: &high, OnChange: func(v NumberValue) { got = v.Number }}).Into(&field))
	if !field.Commit() {
		t.Fatal("a field that is not being edited refused to commit")
	}
	if err := view.Focus("amount::input"); err != nil {
		t.Fatal(err)
	}
	view.TextInput("-200")
	if !field.Commit() || got != -100 || field.Value().Number != -100 || field.Editing() {
		t.Fatalf("commit of -200: ok, got %v, value %v, editing %v", got, field.Value(), field.Editing())
	}
	if err := view.SetSelection("amount::input", 0, 4); err != nil {
		t.Fatal(err)
	}
	view.TextInput("lots")
	if field.Commit() || field.Value().Number != -100 {
		t.Fatalf("text that is not a number was applied: %v", field.Value())
	}
}
