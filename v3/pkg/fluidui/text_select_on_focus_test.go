package fluidui

import "testing"

// A field that selects on focus is all selected when Tab or a press gives it focus,
// so that what is typed replaces what it showed: a form's 0 becomes 2, not 02.
func TestSelectOnFocusLetsTypingReplaceTheText(t *testing.T) {
	for name, focus := range map[string]func(ui *UI){
		"tab":   func(ui *UI) { ui.KeyDown(KeyTab, false) },
		"press": func(ui *UI) { press(ui, 30, 15) },
	} {
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			w := &Widget{ID: "edit", Kind: InputKind, Text: "0", SelectOnFocus: true, Bounds: Rect{0, 0, 240, 30}}
			addWidget(t, ui, w)
			ui.AnimationTime = 10
			focus(ui)
			if ui.Focused() != "edit" {
				t.Fatalf("focus is on %q", ui.Focused())
			}
			expectSelection(t, ui, 0, 1)
			ui.TextInput("2")
			if w.Text != "2" {
				t.Fatalf("typing 2 over the 0 gives %q", w.Text)
			}
		})
	}
}

// Only the press that gives a field focus selects it: a later press in the field
// places the caret, as in any other, so a person can still edit part of a number.
func TestSelectOnFocusLeavesLaterPressesAlone(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "edit", Kind: InputKind, Text: "15.25", SelectOnFocus: true, Bounds: Rect{0, 0, 240, 30}}
	addWidget(t, ui, w)
	ui.AnimationTime = 10
	press(ui, 200, 15)
	expectSelection(t, ui, 0, 5)
	ui.AnimationTime += 1 // too late to be a double-click
	press(ui, 200, 15)
	if a, c, _ := ui.Selection("edit"); a != c || c != 5 {
		t.Fatalf("a press in the focused field selected (%d, %d), want the caret at the end", a, c)
	}
	ui.TextInput("0")
	if w.Text != "15.250" {
		t.Fatalf("typing at the caret gives %q", w.Text)
	}
}

// A field that does not ask for it keeps its caret where the press put it.
func TestAPlainFieldDoesNotSelectOnFocus(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "edit", Kind: InputKind, Text: "0", Bounds: Rect{0, 0, 240, 30}}
	addWidget(t, ui, w)
	ui.AnimationTime = 10
	press(ui, 200, 15)
	if a, c, _ := ui.Selection("edit"); a != c {
		t.Fatalf("a plain field selected (%d, %d) on focus", a, c)
	}
	ui.TextInput("2")
	if w.Text != "02" {
		t.Fatalf("typing at the caret gives %q", w.Text)
	}
}
