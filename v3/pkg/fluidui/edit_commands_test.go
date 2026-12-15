package fluidui

import (
	"errors"
	"testing"
)

func TestEditCommandUsesExistingSelectionAndHistory(t *testing.T) {
	app, w := textEditFixture(t, InputKind, "Aurora")
	dispatch := func(c EditCommand) {
		t.Helper()
		if ok, err := app.DispatchEditCommand(app.CurrentEditTarget(), c); !ok || err != nil {
			t.Fatalf("command %v: %v %v", c, ok, err)
		}
	}
	dispatch(EditSelectAll)
	expectSelection(t, app, 0, 6)
	app.TextInput("你好")
	dispatch(EditUndo)
	if w.Text != "Aurora" {
		t.Fatal(w.Text)
	}
	dispatch(EditRedo)
	if w.Text != "你好" {
		t.Fatal(w.Text)
	}
}

func TestEditCommandRejectsStaleRegistrationFocusAndUI(t *testing.T) {
	for _, scenario := range []string{"same pointer", "same ID", "focus", "UI", "disabled", "hidden"} {
		t.Run(scenario, func(t *testing.T) {
			app, w := textEditFixture(t, InputKind, "Aurora")
			target := app.CurrentEditTarget()
			switch scenario {
			case "same pointer", "same ID":
				if err := app.Remove(w.ID); err != nil {
					t.Fatal(err)
				}
				if scenario == "same ID" {
					w = &Widget{ID: w.ID, Kind: InputKind, Text: "Replacement", Bounds: Rect{W: 200, H: 40}}
				}
				if err := app.Add(w); err != nil {
					t.Fatal(err)
				}
				if err := app.Focus(w.ID); err != nil {
					t.Fatal(err)
				}
			case "focus":
				app.Blur()
			case "UI":
				app, w = textEditFixture(t, InputKind, "Other")
			case "disabled":
				w.Disabled = true
			case "hidden":
				w.Hidden = true
			}
			if ok, err := app.DispatchEditCommand(target, EditSelectAll); ok || err != nil {
				t.Fatalf("stale command accepted: %v %v", ok, err)
			}
		})
	}
}

func TestEditCommandCapabilitiesAndClipboardFailure(t *testing.T) {
	app, w := textEditFixture(t, InputKind, "secret")
	app.SetSelection(w.ID, 0, 6)
	if app.CurrentEditTarget().Supports(EditCopy) {
		t.Fatal("copy without clipboard")
	}
	failure := errors.New("denied")
	app.Clipboard = &testTextClipboard{writeErr: failure}
	target := app.CurrentEditTarget()
	if ok, err := app.DispatchEditCommand(target, EditCut); !ok || !errors.Is(err, failure) {
		t.Fatalf("clipboard policy: %v %v", ok, err)
	}
	if w.Text != "secret" {
		t.Fatal("failed cut changed text")
	}
	w.Password = true
	if app.CurrentEditTarget().Supports(EditCopy) || app.CurrentEditTarget().Supports(EditCut) {
		t.Fatal("protected content exposed")
	}
	if app.CurrentEditTarget().Supports(EditCopy | EditPaste) {
		t.Fatal("mask accepted as one action")
	}
}

func TestEditCommandRichReadonlyAndCustomAvailability(t *testing.T) {
	app, e := richTextTestEditor(t, RichTextDocument{Blocks: []RichTextBlock{{Kind: RichTextParagraph, Spans: []RichTextSpan{{Text: "Hello"}}}}})
	app.Clipboard = &testTextClipboard{}
	e.SetReadOnly(true)
	target := app.CurrentEditTarget()
	if !target.Supports(EditSelectAll) || target.Supports(EditPaste) || target.Supports(EditUndo) {
		t.Fatal("readonly availability")
	}
	if ok, err := app.DispatchEditCommand(target, EditSelectAll); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if !app.CurrentEditTarget().Supports(EditCopy) || app.CurrentEditTarget().Supports(EditCut) {
		t.Fatal("readonly selection capabilities")
	}
	calls := 0
	e.content.EditCommands = func() EditCommand { calls++; return EditSelectAll }
	target = app.CurrentEditTarget()
	before := calls
	for range 100 {
		target.Supports(EditSelectAll)
	}
	if calls != before {
		t.Fatal("immutable native query called UI callback")
	}
	e.content.EditCommands = func() EditCommand { return 0 }
	if ok, _ := app.DispatchEditCommand(target, EditSelectAll); ok {
		t.Fatal("stale capability accepted")
	}
}
